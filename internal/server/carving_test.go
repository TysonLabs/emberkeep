package server

import (
	"math"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wire"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// game is a player's copy of the grounds, as a game keeps it: the chunks
// it was sent, then every Carved and Healed.
type game struct {
	w      *world.World
	carved []proto.Carved
	healed []proto.Healed
}

func (g *game) take(evs []proto.Event) {
	for _, e := range evs {
		switch e := e.(type) {
		case proto.Entered:
			g.w = new(world.World)
		case proto.Chunk:
			if g.w != nil {
				_ = g.w.LoadChunk(e.At[0], e.At[1], e.At[2], e.Data)
			}
		case proto.Carved:
			g.carved = append(g.carved, e)
			carve.Apply(g.w, e.Cells)
		case proto.Healed:
			g.healed = append(g.healed, e)
			carve.Heal(g.w, e.Blocks)
		}
	}
}

// slamFrom has a player slam, facing yaw, from a place.
func slamFrom(s *Server, who int, at [3]float64, yaw float64, seed uint32) {
	s.Handle(who, proto.Moved{Pos: at, Yaw: yaw})
	s.Handle(who, proto.Strike{Skill: 1, Yaw: yaw, Seed: seed})
}

func TestBlowsCarveTheGroundsForEveryoneThere(t *testing.T) {
	t.Parallel()
	s := newServer(t, 3)
	ann, bob, cy := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cy")
	games := map[int]*game{ann.who: {}, bob.who: {}}
	for _, who := range []int{ann.who, bob.who} {
		toGrounds(s, who, GroundsStart)
		s.Handle(who, proto.Stance{Fighting: true})
	}
	for who, g := range games {
		g.take(s.Events(who))
	}
	s.Events(cy.who)
	// A slam towards the side, on the sand, away from the target.
	slamFrom(s, ann.who, [3]float64{90.5, groundsFloor, 92.5}, math.Pi, 77)
	pass(s, 1)
	for who, g := range games {
		g.take(s.Events(who))
		if len(g.carved) != 1 || g.carved[0].Seed != 77 || g.carved[0].World != proto.Grounds {
			t.Fatalf("player %d was told %+v", who, g.carved)
		}
		if !g.w.Same(s.Grounds()) {
			t.Errorf("player %d's grounds differ from the server's", who)
		}
	}
	if games[ann.who].carved[0].Cells == nil || len(games[ann.who].carved[0].Cells) != len(games[bob.who].carved[0].Cells) {
		t.Error("the two players were told different carves")
	}
	for _, e := range s.Events(cy.who) {
		if _, ok := e.(proto.Carved); ok {
			t.Error("a player on the land was told of a carve in the grounds")
		}
	}
	// Two centre layers and a one-layer ring.
	var one, two int
	for _, c := range games[ann.who].carved[0].Cells {
		if c.Second&^c.Top != 0 {
			t.Errorf("a column is gone in the second layer and not the top: %+v", c)
		}
		two += popcount(c.Second)
		one += popcount(c.Top &^ c.Second)
	}
	if two == 0 || one == 0 {
		t.Errorf("the slam carved %d columns two deep and %d one deep", two, one)
	}
	// The shield finisher (#243) carves nothing yet.
	s.Handle(ann.who, proto.Moved{Pos: [3]float64{90.5, groundsFloor, 92.5}, Yaw: math.Pi})
	s.Handle(ann.who, proto.Strike{Combo: 2, At: 1000, Yaw: math.Pi, Seed: 78})
	pass(s, 1)
	g := games[ann.who]
	g.take(s.Events(ann.who))
	if len(g.carved) != 1 {
		t.Errorf("the finisher carved: %+v", g.carved[1:])
	}
	// A blow on the land carves nothing.
	s.Handle(cy.who, proto.Stance{Fighting: true})
	s.Handle(cy.who, proto.Strike{Skill: 1, Yaw: 0})
	pass(s, 1)
	for _, e := range s.Events(cy.who) {
		if _, ok := e.(proto.Carved); ok {
			t.Error("a blow on the land carved")
		}
	}
}

func popcount(v uint64) int {
	n := 0
	for ; v != 0; v &= v - 1 {
		n++
	}
	return n
}

// TestAPlayerWhoComesLaterSeesTheCarves: a player who comes into the grounds
// mid-run gets the carved floor with its chunks, and from then on the same
// events as the others: both copies are the server's.
func TestAPlayerWhoComesLaterSeesTheCarves(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner+sparCue)
	freeze(s)
	first := &game{w: new(world.World)}
	for _, c := range s.Grounds().StoredChunks() {
		_ = first.w.LoadChunk(c[0], c[1], c[2], s.Grounds().AppendChunk(nil, c[0], c[1], c[2]))
	}
	s.Events(ann)
	for i := 0; i < 3; i++ {
		slamFrom(s, ann, [3]float64{92.5 + float64(i), groundsFloor, 100.5}, math.Pi/2, uint32(i))
		pass(s, pose.Slam.Length())
	}
	first.take(s.Events(ann))
	if s.carving.Carved() == 0 {
		t.Fatal("nothing was carved")
	}
	bob := join(t, s, "Bob")
	toGrounds(s, bob.who, GroundsStart)
	s.Handle(bob.who, proto.Stance{Fighting: true})
	late := &game{}
	late.take(s.Events(bob.who))
	if !late.w.Same(s.Grounds()) {
		t.Fatal("the player who came later does not see the carves")
	}
	// From now on both are told the same.
	slamFrom(s, ann, [3]float64{100.5, groundsFloor, 92.5}, 0, 9)
	pass(s, 1)
	slamFrom(s, bob.who, [3]float64{92.5, groundsFloor, 92.5}, math.Pi, 10)
	pass(s, 1)
	first.take(s.Events(ann))
	late.take(s.Events(bob.who))
	if !first.w.Same(s.Grounds()) || !late.w.Same(s.Grounds()) {
		t.Errorf("after more carves the copies differ: first %v, late %v", first.w.Same(s.Grounds()), late.w.Same(s.Grounds()))
	}
}

// TestTheGroundsGrowBack: after 20 s, at the end of a run, and when the
// grounds empty.
func TestTheGroundsGrowBack(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	g := &game{w: new(world.World)}
	for _, c := range s.Grounds().StoredChunks() {
		_ = g.w.LoadChunk(c[0], c[1], c[2], s.Grounds().AppendChunk(nil, c[0], c[1], c[2]))
	}
	slamFrom(s, ann, [3]float64{90.5, groundsFloor, 96.5}, math.Pi, 1)
	pass(s, 1)
	g.take(s.Events(ann))
	at := s.now
	pass(s, 18)
	g.take(s.Events(ann))
	if len(g.healed) != 0 {
		t.Fatalf("the ground grew back %.1f s after the carve", s.now-at)
	}
	pass(s, 3)
	g.take(s.Events(ann))
	if len(g.healed) == 0 || !s.Grounds().Same(buildGrounds()) || !g.w.Same(s.Grounds()) {
		t.Fatal("the ground did not grow back after 20 s")
	}
	// A run's end: everything grows back at once.
	s.Handle(ann, proto.Moved{Pos: ringSpot(0)})
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner+sparCue)
	freeze(s)
	slamFrom(s, ann, [3]float64{90.5, groundsFloor, 96.5}, math.Pi, 2)
	pass(s, 1)
	g.take(s.Events(ann))
	if s.Grounds().Same(buildGrounds()) {
		t.Fatal("nothing was carved")
	}
	s.Handle(ann, proto.Spar{Act: proto.SparLeave})
	g.take(s.Events(ann))
	if !s.Grounds().Same(buildGrounds()) || !g.w.Same(s.Grounds()) {
		t.Error("the run ended and the ground did not grow back")
	}
	// The grounds empty: everything grows back.
	slamFrom(s, ann, [3]float64{90.5, groundsFloor, 96.5}, math.Pi, 3)
	pass(s, 1)
	s.Handle(ann, proto.Travel{To: proto.Land}) // not by the hearth: from the grounds anywhere
	if !s.Grounds().Same(buildGrounds()) {
		t.Error("the grounds emptied and the ground did not grow back")
	}
}

// TestCreaturesCarve: a Sproutling's landing as it hits; a Cinderhound's
// furrow in steps over its skid, from its hit to 300 ms later, each step
// further along; each whether or not it hits anyone.
func TestCreaturesCarve(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		kind  int
		move  string
		steps int
	}{
		{proto.Sproutling, carve.SproutlingLand, 1},
		{proto.Cinderhound, carve.CinderhoundSkid, 4},
	} {
		s, who, it := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ + 6})
		it.kind = c.kind
		f := foes[c.kind]
		it.health, it.most, it.girth = f.health, f.health, f.girth
		// The player stands to the side, so the attack ends away from the
		// target's protected place.
		s.Handle(who[0], proto.Moved{Pos: [3]float64{proto.SparX + 4.5, groundsFloor, proto.SparZ + 6}})
		w := untilWindUp(t, s, who[0], it.id)
		a := creature.AttackNumbered(w.Attack)
		times := s.carveTimes(a)
		if len(times) != c.steps {
			t.Fatalf("%s carves at %v: %d steps, want %d", c.move, times, len(times), c.steps)
		}
		if times[0] != a.WindUp {
			t.Errorf("%s starts carving at %.3f s, not at its hit %.3f s", c.move, times[0], a.WindUp)
		}
		if c.steps > 1 {
			if last := times[len(times)-1]; math.Abs(last-(a.WindUp+0.3)) > 1e-9 {
				t.Errorf("%s ends carving at %.3f s, want 300 ms after its hit", c.move, last)
			}
			if a.RecoverEnd < times[len(times)-1] {
				t.Errorf("%s's attack ends at %.3f s, before its last carve", c.move, a.RecoverEnd)
			}
			// The steps are made while the attack is under way: the longest
			// growth carve.json may give must end before the recovery does.
			if a.RecoverEnd < a.WindUp+carve.MostGrowMs/1000 {
				t.Errorf("%s recovers at %.3f s, before a growth of %d ms from its hit would end", c.move, a.RecoverEnd, carve.MostGrowMs)
			}
		}
		g := &game{w: new(world.World)}
		for _, ch := range s.Grounds().StoredChunks() {
			_ = g.w.LoadChunk(ch[0], ch[1], ch[2], s.Grounds().AppendChunk(nil, ch[0], ch[1], ch[2]))
		}
		var furthest float64 // the furrow's far end along the skid, so far
		for i, at := range times {
			passTo(s, w.Start+at-0.01)
			evs := s.Events(who[0])
			for _, e := range evs {
				if _, ok := e.(proto.Carved); ok {
					t.Errorf("%s carved step %d before %.2f s", c.move, i+1, at)
				}
			}
			g.take(evs)
			passTo(s, w.Start+at)
			var got []proto.Carved
			evs = s.Events(who[0])
			for _, e := range evs {
				if cv, ok := e.(proto.Carved); ok {
					got = append(got, cv)
				}
			}
			g.take(evs)
			if len(got) != 1 {
				t.Errorf("%s step %d: %d Carved events, want 1", c.move, i+1, len(got))
				continue
			}
			if want := creatureSeed(proto.Grounds, it.id, a.ID, w.Start+at); got[0].Seed != want {
				t.Errorf("%s step %d: seed %d, want %d", c.move, i+1, got[0].Seed, want)
			}
			// Where: within the attack's ground, or for the skid at its far
			// end; each step reaches further than the last.
			reach := 0.0
			for _, cell := range got[0].Cells {
				mid := [3]float64{float64(cell.Block[0]) + 0.5, groundsFloor, float64(cell.Block[2]) + 0.5}
				area := combat.Area{Form: w.Form, At: w.At, Radius: w.Radius, Length: w.Length, Width: w.Width, Facing: w.Facing}
				if a.Form == combat.Strip {
					area.Length = a.Forward(carveAt(a), 0) + 1
				}
				if !area.Inside(mid, math.Sqrt2/2) {
					t.Errorf("%s carved block %v outside its ground %+v", c.move, cell.Block, area)
				}
				for col := 0; col < world.Parts*world.Parts; col++ {
					if cell.Top&(1<<col) == 0 {
						continue
					}
					x := float64(cell.Block[0]) + (float64(col%world.Parts)+0.5)/world.Parts
					z := float64(cell.Block[2]) + (float64(col/world.Parts)+0.5)/world.Parts
					reach = max(reach, (x-w.At[0])*math.Cos(w.Facing)+(z-w.At[2])*math.Sin(w.Facing))
				}
			}
			if i > 0 && reach <= furthest+0.1 {
				t.Errorf("%s step %d reaches %.2f, no further than %.2f before", c.move, i+1, reach, furthest)
			}
			furthest = reach
		}
		if !g.w.Same(s.Grounds()) {
			t.Errorf("%s: the game's copy differs from the server's", c.move)
		}
		if c.steps > 1 {
			// All the steps together are the whole furrow, as one hit makes it.
			whole := buildGrounds()
			r := s.carving.Rules()
			ground := carve.NewGround(r, r.Grounds, proto.Grounds, whole, carve.Spots{Arrival: [2]float64{GroundsStart[0], GroundsStart[2]}, Target: [2]float64{groundsDummy[0], groundsDummy[2]}}, nil)
			h := carve.Hit{Move: c.move, Facing: math.Atan2(it.brain.way[1], it.brain.way[0]),
				Origin: [3]float64{it.brain.from[0], groundsFloor, it.brain.from[2]}, Travel: a.Forward(carveAt(a), it.brain.toArea)}
			ground.Carve(0, h, 1)
			if !whole.Same(s.Grounds()) {
				t.Errorf("%s: the steps together are not the whole furrow", c.move)
			}
		}
	}
}

// TestCarvedGroundIsWalkedAtItsHeight walks a body over carved sand and
// over sand that was never carved: on the carved sand the feet go down into
// the furrows, at most their depth (2/8 of a block), and the body still
// gets as far.
func TestCarvedGroundIsWalkedAtItsHeight(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	for i := 0; i < 12; i++ {
		at := [3]float64{88.5 + float64(i%4)*3, groundsFloor, 90.5 + float64(i/4)*4}
		slamFrom(s, ann, at, float64(i), uint32(i))
		pass(s, pose.Slam.Length())
	}
	if s.carving.Carved() < 20 {
		t.Fatalf("only %d blocks were carved", s.carving.Carved())
	}
	walk := func(w *world.World) []physics.Player {
		p := physics.Player{Pos: [3]float64{87.5, groundsFloor, 89.5}, OnGround: true}
		var out []physics.Player
		for k := 0; k < 600; k++ {
			p.Step(w, physics.Input{Forward: 1, Yaw: 0.35 + 0.002*float64(k), Jump: k%90 == 0, Roll: k%140 == 7})
			out = append(out, p)
		}
		return out
	}
	carved, plain := walk(s.Grounds()), walk(buildGrounds())
	lower := false
	for k := range carved {
		if d := plain[k].Pos[1] - carved[k].Pos[1]; d < -1e-9 || d > 2.0/world.Parts+1e-9 {
			t.Fatalf("step %d: on carved ground the feet are %.3f under those on plain ground", k, d)
		} else if d > 0 {
			lower = true
		}
	}
	if !lower {
		t.Error("the feet never went down into a furrow")
	}
	end := func(p physics.Player) float64 { return math.Hypot(p.Pos[0]-87.5, p.Pos[2]-89.5) }
	if c, p := end(carved[len(carved)-1]), end(plain[len(plain)-1]); c < 0.9*p {
		t.Errorf("on carved ground the body got %.1f blocks, on plain ground %.1f", c, p)
	}
	for _, b := range [][3]float64{{90.25, 8.0, 92.7}, {93.1, 7.95, 90.6}} {
		if physics.Spawn(s.Grounds(), b[0], b[2]) != physics.Spawn(buildGrounds(), b[0], b[2]) {
			t.Errorf("a body stands differently at %v", b)
		}
	}
}

// TestFourPlayersSpammingSlams: four players in a run slam and swing as
// fast as the server takes it, with the creatures attacking, for 20 s.
// Carving stays within the budget, no column goes deeper than two layers,
// the protected ground never changes, creatures stay on the floor, and
// every player's copy of the grounds is the server's.
func TestFourPlayersSpammingSlams(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 4)
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	games := make([]*game, len(who))
	for i := range games {
		games[i] = &game{w: new(world.World)}
		for _, c := range s.Grounds().StoredChunks() {
			_ = games[i].w.LoadChunk(c[0], c[1], c[2], s.Grounds().AppendChunk(nil, c[0], c[1], c[2]))
		}
	}
	type sent struct {
		at     float64
		bytes  int
		carved bool
	}
	var log []sent
	const dt = 1.0 / 30
	var carveTime time.Duration
	for k := 0; k < 20*30; k++ {
		for i, w := range who {
			p := s.players[w-1]
			if p.down {
				continue
			}
			yaw := float64(k)*0.21 + float64(i)*1.7
			at := [3]float64{proto.SparX + 7*math.Cos(yaw*0.3+float64(i)), groundsFloor, proto.SparZ + 7*math.Sin(yaw*0.3+float64(i))}
			s.Handle(w, proto.Moved{Pos: at, Yaw: yaw})
			// The basic attack every tick and the slam when it may: the
			// server takes a player's word for when a blow may start.
			s.Handle(w, proto.Strike{Skill: k % 2, Yaw: yaw, Seed: uint32(k)})
		}
		start := time.Now()
		s.Tick(dt)
		carveTime += time.Since(start)
		for i, w := range who {
			evs := s.Events(w)
			games[i].take(evs)
			if i == 0 {
				for _, e := range evs {
					switch e.(type) {
					case proto.Carved, proto.Healed:
						b, _ := wire.Append(nil, e)
						_, isCarve := e.(proto.Carved)
						log = append(log, sent{s.now, len(b), isCarve})
					}
				}
			}
		}
		for _, t2 := range s.things {
			if t2.pos[1] != groundsFloor {
				t.Fatalf("a creature left the floor: %v", t2.pos)
			}
		}
	}
	most, mostBytes, carves := 0, 0, 0
	for i := range log {
		if log[i].carved {
			carves++
		}
		n, b := 0, 0
		for j := i; j < len(log) && log[j].at < log[i].at+1; j++ {
			b += log[j].bytes
			if log[j].carved {
				n++
			}
		}
		most, mostBytes = max(most, n), max(mostBytes, b)
	}
	r := s.carving.Rules()
	if most > r.Budget.CarvedPerS || mostBytes > r.Budget.BytesPerS {
		t.Errorf("in one second the grounds sent %d Carved and %d bytes", most, mostBytes)
	}
	if carves < 100 {
		t.Errorf("only %d carves in 20 s of spam", carves)
	}
	for i, g := range games {
		if !g.w.Same(s.Grounds()) {
			t.Errorf("player %d's grounds differ from the server's", i+1)
		}
	}
	made := buildGrounds()
	for x := groundsX - groundsRadius; x <= groundsX+groundsRadius; x++ {
		for z := groundsZ - groundsRadius; z <= groundsZ+groundsRadius; z++ {
			for y := 0; y < groundsFloor+groundsWall; y++ {
				if s.Grounds().At(x, y, z) != made.At(x, y, z) {
					t.Fatalf("block %d, %d, %d changed", x, y, z)
				}
				if s.Grounds().PartAt(x, y, z) == nil {
					continue
				}
				if y != groundsFloor-1 {
					t.Fatalf("block %d, %d, %d under the floor's top was carved", x, y, z)
				}
				if s.carving.Protected(x, y, z) {
					t.Fatalf("protected block %d, %d, %d was carved", x, y, z)
				}
				top, second := s.Grounds().TopLayers(x, y, z)
				if p := s.Grounds().PartAt(x, y, z); p.Left() != world.Parts*world.Parts*world.Parts-popcount(top)-popcount(second) || second&^top != 0 {
					t.Fatalf("block %d, %d, %d is carved deeper than two layers", x, y, z)
				}
			}
		}
	}
	t.Logf("20 s of 4 players spamming: %d Carved, busiest second %d Carved and %d bytes; the server's ticks took %v",
		carves, most, mostBytes, carveTime)
}

// TestCarvedGroundWaitsForATelegraph: ground whose 20 s are over while a
// creature's telegraph covers it grows back only after the telegraph's
// flash and fade.
func TestCarvedGroundWaitsForATelegraph(t *testing.T) {
	t.Parallel()
	s, who, it := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ + 4})
	w := untilWindUp(t, s, who[0], it.id)
	// A carve under the middle of its circle, made 19.9 s ago.
	at := [3]float64{w.At[0], groundsFloor, w.At[2]}
	evs := s.carving.Carve(s.now-19.9, carve.Hit{Move: carve.SproutlingLand, Origin: at}, 0)
	if len(evs) == 0 {
		t.Fatalf("nothing carved under the telegraph at %v", at)
	}
	b := evs[0].(proto.Carved).Cells[0].Block
	over := w.Start + w.WindUp + s.carving.Rules().Regrow.TelegraphAfterHitMs/1000
	for s.now < over-0.06 {
		s.Tick(0.05)
		if s.Grounds().PartAt(b[0], b[1], b[2]) == nil {
			t.Fatalf("block %v grew back at %.2f, under a telegraph shown until %.2f", b, s.now, over)
		}
	}
	pass(s, 0.3)
	if s.Grounds().PartAt(b[0], b[1], b[2]) != nil && s.carving.Carved() > 0 {
		// The landing itself may have carved it again: then it waits 20 s
		// from that carve, as it should.
		landed := false
		for _, e := range s.Events(who[0]) {
			if c, ok := e.(proto.Carved); ok {
				for _, cell := range c.Cells {
					landed = landed || cell.Block == b
				}
			}
		}
		if !landed {
			t.Errorf("block %v did not grow back after the telegraph", b)
		}
	}
}

// TestARunStartsOnCleanGround: starting a run, from the start screen or
// with Again, grows back every carve in the grounds, practice carves made
// outside a run too. Every game hears it as a Healed of those blocks, so
// it plays the regrow, and its copy of the grounds is whole again.
func TestARunStartsOnCleanGround(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	g := &game{w: new(world.World)}
	for _, c := range s.Grounds().StoredChunks() {
		_ = g.w.LoadChunk(c[0], c[1], c[2], s.Grounds().AppendChunk(nil, c[0], c[1], c[2]))
	}
	// carvedNow gives the blocks of the grounds' floor carved now.
	carvedNow := func() map[[3]int]bool {
		out := map[[3]int]bool{}
		y := int(groundsFloor) - 1
		for x := int(groundsX - groundsRadius); x <= int(groundsX+groundsRadius); x++ {
			for z := int(groundsZ - groundsRadius); z <= int(groundsZ+groundsRadius); z++ {
				if top, _ := s.Grounds().TopLayers(x, y, z); top != 0 {
					out[[3]int{x, y, z}] = true
				}
			}
		}
		return out
	}
	healedAll := func(when string, want map[[3]int]bool) {
		t.Helper()
		g.carved, g.healed = nil, nil
		g.take(s.Events(ann))
		got := map[[3]int]bool{}
		for _, h := range g.healed {
			for _, b := range h.Blocks {
				got[b] = true
			}
		}
		for b := range want {
			if !got[b] {
				t.Errorf("%s: carved block %v was not in a Healed", when, b)
			}
		}
		if !s.Grounds().Same(buildGrounds()) || !g.w.Same(s.Grounds()) {
			t.Errorf("%s: the grounds are not whole", when)
		}
	}
	// Practice outside a run, then the start screen.
	slamFrom(s, ann, [3]float64{90.5, groundsFloor, 96.5}, math.Pi, 1)
	pass(s, 1)
	g.take(s.Events(ann))
	practice := carvedNow()
	if len(practice) == 0 {
		t.Fatal("the practice slam carved nothing")
	}
	s.Handle(ann, proto.Moved{Pos: ringSpot(0)})
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	if s.spar == nil {
		t.Fatal("the run did not start")
	}
	healedAll("a run from the start screen", practice)

	// Carves of the run, then Again from the end screen.
	passTo(s, sparBanner+sparCue)
	for s.spar.phase != proto.SparDone {
		if s.spar.phase == proto.SparFight {
			beatWave(t, s, ann)
			continue
		}
		passTo(s, s.spar.until)
	}
	g.carved, g.healed = nil, nil
	g.take(s.Events(ann))
	slamFrom(s, ann, [3]float64{90.5, groundsFloor, 96.5}, math.Pi, 2)
	pass(s, 0.5)
	g.take(s.Events(ann))
	again := carvedNow()
	if len(again) == 0 {
		t.Fatal("the slam on the end screen carved nothing")
	}
	s.Handle(ann, proto.Spar{Act: proto.SparAgain})
	if s.spar == nil || s.spar.phase == proto.SparDone {
		t.Fatal("Again did not start a run")
	}
	healedAll("Again", again)
}
