package server

import (
	"bytes"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// atHearth stands a player beside their own hearth.
func atHearth(s *Server, who int) [3]float64 {
	x, z := s.land.Grid().Centre(hexgrid.Place(who))
	at := [3]float64{x + 6, s.players[who-1].pos[1], z}
	s.Handle(who, proto.Moved{Pos: at, Yaw: 1})
	return at
}

// entered gives what a player was told on coming into a world: the
// Entered, how many chunks came after it, and the rest.
func entered(t *testing.T, s *Server, who int, into *world.World) (e proto.Entered, rest []proto.Event) {
	t.Helper()
	events := s.Events(who)
	if len(events) == 0 {
		t.Fatal("the player was told nothing")
	}
	e, ok := events[0].(proto.Entered)
	if !ok {
		t.Fatalf("the first event is %T", events[0])
	}
	copy := new(world.World)
	chunks := 0
	for _, ev := range events[1:] {
		if c, ok := ev.(proto.Chunk); ok {
			chunks++
			if err := copy.LoadChunk(c.At[0], c.At[1], c.At[2], c.Data); err != nil {
				t.Fatal(err)
			}
			continue
		}
		rest = append(rest, ev)
	}
	if chunks != e.Chunks || !copy.Same(into) {
		t.Fatalf("%d chunks came, the Entered said %d; the copy is the world: %v", chunks, e.Chunks, copy.Same(into))
	}
	return e, rest
}

func TestTheTrainingGrounds(t *testing.T) {
	t.Parallel()
	w := buildGrounds()
	// A floor to stand on where a player arrives and where the target
	// stands, air above, and a wall all the way round.
	for name, at := range map[string][3]float64{"the start": GroundsStart, "the target": groundsDummy} {
		x, y, z := int(at[0]), int(at[1]), int(at[2])
		if !w.At(x, y-1, z).Solid() || w.At(x, y, z).Solid() || w.At(x, y+1, z).Solid() || w.At(x, y+3, z).Solid() {
			t.Errorf("%s is not on a floor in the open", name)
		}
	}
	if got := physics.Spawn(w, GroundsStart[0], GroundsStart[2]).Pos; got != GroundsStart {
		t.Errorf("a body put down at the start stands at %v, not %v", got, GroundsStart)
	}
	for a := 0.0; a < 2*math.Pi; a += 0.01 {
		x := groundsX + int(math.Round((groundsRadius-1)*math.Cos(a)))
		z := groundsZ + int(math.Round((groundsRadius-1)*math.Sin(a)))
		for y := groundsFloor; y < groundsFloor+groundsWall; y++ {
			if !w.At(x, y, z).Solid() {
				t.Fatalf("the wall has a gap at %d, %d, %d", x, y, z)
			}
		}
	}
	// The target is in reach of a few steps from the start, and not of
	// the start itself.
	if far := groundsDummy[2] - GroundsStart[2]; far < 6 || far > groundsRing {
		t.Errorf("the target is %v blocks from the start", far)
	}
	if n := len(w.StoredChunks()); n < 1 || n > 16 {
		t.Errorf("the grounds are %d chunks", n)
	}
}

func TestGoingToTheGroundsAndBack(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	s.Events(ann.who)
	s.Events(bob.who)
	p := s.players[ann.who-1]

	// Not to a world there is none of, and not to where she is.
	for _, to := range []int{7, -1, proto.Land} {
		s.Handle(ann.who, proto.Travel{To: to})
	}
	if p.in != proto.Land || len(s.Events(ann.who)) != 0 {
		t.Fatal("she travelled")
	}

	stood := atHearth(s, ann.who)
	s.Events(ann.who)
	s.Events(bob.who)
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Handle(ann.who, proto.Strike{})
	s.Events(bob.who)
	s.Handle(ann.who, proto.Travel{To: proto.Grounds})
	e, rest := entered(t, s, ann.who, s.Grounds())
	if e.World != proto.Grounds || e.At != GroundsStart || e.Yaw != GroundsStartYaw || p.pos != GroundsStart || len(p.blows) != 0 {
		t.Errorf("she entered %+v, and stands at %v with %d blows on their way", e, p.pos, len(p.blows))
	}
	// She is told of the target there, and of nobody: Bob is on the land.
	// The straw keepers stand there too (#484).
	rest = slices.DeleteFunc(rest, func(e proto.Event) bool { _, ok := e.(proto.Laid); return ok })
	if len(rest) != 1 {
		t.Fatalf("after the chunks she was told %v", rest)
	}
	dummy, ok := rest[0].(proto.Thing)
	if !ok || dummy.Kind != proto.Dummy || dummy.Pos != groundsDummy || dummy.Health != dummyHealth {
		t.Errorf("the target is %+v", rest[0])
	}
	// Bob sees her go, and hears no more of her.
	if got := s.Events(bob.who); len(got) != 1 || got[0] != (proto.Gone{Who: ann.who}) {
		t.Errorf("Bob was told %v", got)
	}
	walked := [3]float64{GroundsStart[0], GroundsStart[1], GroundsStart[2] + 5}
	s.Handle(ann.who, proto.Moved{Pos: walked, Yaw: GroundsStartYaw})
	s.Handle(bob.who, proto.Moved{Pos: s.players[bob.who-1].pos, Yaw: 2})
	if a, b := s.Events(ann.who), s.Events(bob.who); len(a) != 0 || len(b) != 0 {
		t.Errorf("players in two worlds heard of each other: %v, %v", a, b)
	}

	// A blow carves the sand under the blade's tip and lands on the
	// target, and only she hears.
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: GroundsStartYaw, Seed: 9})
	s.Tick(1)
	swing := combat.SwordAndShield.Basic.Harm
	got := s.Events(ann.who)
	carved, _ := got[0].(proto.Carved)
	if len(got) != 2 || carved.World != proto.Grounds || carved.Seed != 9 || len(carved.Cells) == 0 ||
		got[1] != (proto.Hurt{ID: dummy.ID, By: ann.who, Harm: swing, Health: dummyHealth - swing}) {
		t.Errorf("her blow: %v", got)
	}
	made := buildGrounds()
	carve.Apply(made, carved.Cells)
	// Bob is told where Pip stands on the land (#462), and nothing of the blow.
	got = slices.DeleteFunc(s.Events(bob.who), func(e proto.Event) bool { c, ok := e.(proto.CastAt); return ok && c.Who == firstAwake })
	if len(got) != 0 {
		t.Errorf("Bob heard of a blow in another world: %v", got)
	}

	// Nothing is built or broken there, and nothing of the land is sent.
	floor := [3]int{int(walked[0]), groundsFloor - 1, int(walked[2]) + 2}
	for _, r := range []proto.Request{
		proto.Break{Cell: floor, Size: 1},
		proto.Place{Cell: [3]int{floor[0], floor[1] + 1, floor[2]}, Size: 1, Block: world.Brick},
		proto.Chip{From: [3]float64{walked[0], walked[1] + 1.5, walked[2]}, Dir: [3]float64{0, -1, 0}, Reach: 5, Radius: 1},
	} {
		if n := s.Handle(ann.who, r); n != 0 {
			t.Errorf("%T changed %d blocks", r, n)
		}
	}
	if got := s.Events(ann.who); len(got) != 0 || !s.Grounds().Same(made) {
		t.Errorf("building in the grounds: told %v; the grounds are as made and carved: %v", got, s.Grounds().Same(made))
	}

	// Bob comes too: each is told of the other, and of her weapon.
	atHearth(s, bob.who)
	s.Events(bob.who)
	s.Handle(bob.who, proto.Travel{To: proto.Grounds})
	_, rest = entered(t, s, bob.who, s.Grounds())
	rest = slices.DeleteFunc(rest, func(e proto.Event) bool { _, ok := e.(proto.Laid); return ok })
	if len(rest) != 3 || rest[0] != (proto.Player{Who: ann.who, Name: "Ann", Pos: walked, Yaw: GroundsStartYaw}) || rest[1] != (proto.Stanced{Who: ann.who, Fighting: true}) {
		t.Errorf("Bob in the grounds was told %v", rest)
	}
	if got := s.Events(ann.who); len(got) != 1 || got[0] != (proto.Player{Who: bob.who, Name: "Bob", Pos: GroundsStart, Yaw: GroundsStartYaw, Aim: GroundsStartYaw}) {
		t.Errorf("Ann was told %v", got)
	}

	// What is saved while she is away is where she stood on the land.
	snap := s.Snapshot()
	if got := snap.players[ann.who-1].pos; got != stood {
		t.Errorf("away, her saved place is %v, not %v", got, stood)
	}

	// Home again: where she stood, with the land as it is.
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	e, rest = entered(t, s, ann.who, s.World())
	if e.World != proto.Land || e.At != stood || e.Yaw != 1 || p.pos != stood || len(rest) != 0 {
		t.Errorf("home: %+v, at %v, then %v", e, p.pos, rest)
	}
	if got := s.Events(bob.who); len(got) != 1 || got[0] != (proto.Gone{Who: ann.who}) {
		t.Errorf("Bob in the grounds was told %v", got)
	}

	// Bob leaves the server from the grounds, and comes back on the land.
	left := s.players[bob.who-1].left
	s.Leave(bob.who)
	// She hears only that Bob is no longer here to invite (#326).
	if got := withoutParty(s.Events(ann.who)); len(got) != 0 {
		t.Errorf("Ann on the land heard of Bob leaving the grounds: %v", got)
	}
	again, err := s.Join(hello("Bob"))
	if err != nil {
		t.Fatal(err)
	}
	if b := s.players[again-1]; b.in != proto.Land || b.pos != left {
		t.Errorf("Bob came back in world %d at %v, not on the land at %v", b.in, b.pos, left)
	}
}

func TestALoadedServerMakesNewTrainingGrounds(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, loaded, "Ann")
	loaded.Events(ann.who)
	atHearth(loaded, ann.who)
	loaded.Events(ann.who)
	loaded.Handle(ann.who, proto.Travel{To: proto.Grounds})
	e, rest := entered(t, loaded, ann.who, loaded.Grounds())
	straws := of[proto.Laid](rest) // the straw keepers stand there too (#484)
	rest = slices.DeleteFunc(rest, func(e proto.Event) bool { _, ok := e.(proto.Laid); return ok })
	if e.World != proto.Grounds || len(rest) != 1 || len(straws) == 0 {
		t.Fatalf("after loading, she entered %+v and was told %v", e, rest)
	}
	if target, ok := rest[0].(proto.Thing); !ok || target.Kind != proto.Dummy {
		t.Errorf("the loaded server's new grounds have no target: %v", rest[0])
	}
}
