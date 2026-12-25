package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// heard gives what the server has said to a player of the kinds a fight
// makes, and forgets all it had to say.
func heard(s *Server, who int) (out []proto.Event) {
	for _, e := range s.Events(who) {
		switch e.(type) {
		case proto.Stanced, proto.Blow, proto.Thing, proto.Hurt:
			out = append(out, e)
		}
	}
	return out
}

// fight gives a server with two players and a dummy 2 blocks in front of
// the first, who faces +X with the weapon out.
func fight(t *testing.T) (s *Server, ann, bob *client, dummy int) {
	t.Helper()
	s = newServer(t, 2)
	// A level lane east of where Ann starts, the way she faces, longer
	// than a shot's range, so the hills of the seed never stop a blow or
	// an arrow. It is made before anyone joins, so their copies have it.
	hx, hz := s.home(1)
	x0, z0 := int(math.Floor(hx)), int(math.Floor(hz))
	y0 := s.land.Ground(x0, z0)
	for x := x0 - 4; x <= x0+40; x++ {
		for z := z0 - 4; z <= z0+4; z++ {
			s.world.Set(x, y0-1, z, world.Stone)
			for y := y0; y < y0+40; y++ {
				s.world.Set(x, y, z, world.Air)
			}
		}
	}
	ann, bob = join(t, s, "Ann"), join(t, s, "Bob")
	at := ann.welcome.At
	s.Handle(ann.who, proto.Moved{Pos: at, Yaw: 0})
	dummy = s.Spawn(proto.Dummy, [3]float64{at[0] + 2, at[1], at[2]}, math.Pi)
	if dummy == 0 {
		t.Fatal("no dummy was made")
	}
	s.Handle(ann.who, proto.Stance{Fighting: true})
	heard(s, ann.who)
	heard(s, bob.who)
	return s, ann, bob, dummy
}

func TestAThingIsToldToEveryone(t *testing.T) {
	t.Parallel()
	s := newServer(t, 3)
	ann := join(t, s, "Ann")
	for _, bad := range []int{0, 99} {
		if s.Spawn(bad, ann.welcome.At, 0) != 0 {
			t.Errorf("a thing of kind %d was made", bad)
		}
	}
	if s.Spawn(proto.Dummy, [3]float64{math.NaN(), 0, 0}, 0) != 0 {
		t.Error("a thing was put in no place")
	}
	at := [3]float64{ann.welcome.At[0] + 3, ann.welcome.At[1], ann.welcome.At[2]}
	id := s.Spawn(proto.Dummy, at, 1.5)
	want := proto.Thing{ID: id, Kind: proto.Dummy, Pos: at, Yaw: 1.5, Health: dummyHealth, Most: dummyHealth}
	if got := heard(s, ann.who); len(got) != 1 || got[0] != want {
		t.Errorf("the player who was here heard %v", got)
	}
	// One who comes later is told too, and a second thing has its own ID.
	if s.Spawn(proto.Dummy, at, 0) != id+1 {
		t.Error("the second thing has the first one's ID")
	}
	bob, err := s.Join(hello("Bob"))
	if err != nil {
		t.Fatal(err)
	}
	if got := heard(s, bob); len(got) != 2 || got[0] != want {
		t.Errorf("a player who came later was told %v", got)
	}
}

func TestTheOthersSeeAStanceAndABlow(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := fight(t)
	// Bob was told of the stance when it changed: fight() took it. Told
	// again, nothing is said.
	s.Handle(ann.who, proto.Stance{Fighting: true})
	if got := heard(s, bob.who); len(got) != 0 {
		t.Errorf("a stance that did not change was told: %v", got)
	}
	// The striker's seed is passed on, so both games throw the same pieces.
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0, Seed: 123456789})
	if got := heard(s, bob.who); len(got) != 1 || got[0] != (proto.Blow{Who: ann.who, Skill: 1, Seed: 123456789}) {
		t.Errorf("Bob heard %v", got)
	}
	if got := heard(s, ann.who); len(got) != 0 {
		t.Errorf("Ann was told of her own blow: %v", got)
	}
	// What is no blow is not passed on.
	for name, r := range map[string]proto.Strike{
		"a skill the weapon has not": {Skill: 9}, "a skill below the first": {Skill: -1},
		"no way to face": {Yaw: math.NaN()}, "a way to face without end": {Yaw: math.Inf(1)},
	} {
		s.Handle(ann.who, r)
		if got := heard(s, bob.who); len(got) != 0 {
			t.Errorf("%s was passed on: %v", name, got)
		}
	}
	// Nor is a blow with the weapon away.
	s.Handle(bob.who, proto.Strike{})
	if got := heard(s, ann.who); len(got) != 0 {
		t.Errorf("a blow with the weapon away was passed on: %v", got)
	}
	// One who joins is told who has a weapon out.
	s.Leave(bob.who)
	s.Handle(bob.who, proto.Stance{Fighting: true})
	s.Leave(bob.who)
	again, err := s.Join(hello("Bob"))
	if err != nil {
		t.Fatal(err)
	}
	told := false
	for _, e := range heard(s, again) {
		told = told || e == proto.Event(proto.Stanced{Who: ann.who, Fighting: true})
	}
	// Bob left with his weapon out, and comes back with it away.
	if !told || s.players[again-1].fighting {
		t.Errorf("a player who joined: told of Ann's stance %v, own weapon out %v", told, s.players[again-1].fighting)
	}
	// The weapon put away is told.
	heard(s, again)
	s.Handle(ann.who, proto.Stance{})
	if got := heard(s, again); len(got) != 1 || got[0] != (proto.Stanced{Who: ann.who}) {
		t.Errorf("the weapon put away: %v", got)
	}
}

func TestABlowLandsAtItsMoment(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := fight(t)
	swing := combat.SwordAndShield.Basic
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	heard(s, bob.who)
	// Before the hit moment nothing has landed.
	s.Tick(swing.Act.HitTime() - 0.05)
	if got := heard(s, ann.who); len(got) != 0 {
		t.Fatalf("before the hit moment: %v", got)
	}
	s.Tick(0.1)
	want := proto.Hurt{ID: dummy, By: ann.who, Harm: swing.Harm, Health: dummyHealth - swing.Harm}
	for name, who := range map[string]int{"the striker": ann.who, "the other player": bob.who} {
		if got := heard(s, who); len(got) != 1 || got[0] != want {
			t.Errorf("%s heard %v, want %v", name, got, want)
		}
	}
	// It lands once.
	s.Tick(5)
	if got := heard(s, ann.who); len(got) != 0 {
		t.Errorf("the blow landed again: %v", got)
	}
	// Time that is no time moves nothing.
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	for _, dt := range []float64{0, -1, math.NaN()} {
		s.Tick(dt)
	}
	if got := heard(s, ann.who); len(got) != 0 {
		t.Errorf("a blow landed in no time: %v", got)
	}
	// A server that stood still does not make up more than a second,
	// which is still past the hit moment.
	before := s.now
	s.Tick(3600)
	if s.now-before != MaxTick {
		t.Errorf("an hour's stand counted %v s", s.now-before)
	}
	if got := heard(s, ann.who); len(got) != 1 {
		t.Errorf("after the stand: %v", got)
	}
}

func TestWhatABlowLandsOnIsWhereThePlayerIsThen(t *testing.T) {
	t.Parallel()
	s, ann, _, dummy := fight(t)
	at := ann.welcome.At
	land := func() []proto.Event {
		heard(s, ann.who)
		s.Tick(pose.Slam.Length())
		return heard(s, ann.who)
	}
	// Facing away, the blow misses.
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: math.Pi})
	if got := land(); len(got) != 0 {
		t.Errorf("a blow away from the dummy landed: %v", got)
	}
	// Having walked out of reach before the hit moment, it misses.
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	s.Handle(ann.who, proto.Moved{Pos: [3]float64{at[0] - 6, at[1], at[2]}, Yaw: 0})
	if got := land(); len(got) != 0 {
		t.Errorf("a blow from out of reach landed: %v", got)
	}
	// The slam does more, from where she now stands again.
	s.Handle(ann.who, proto.Moved{Pos: at, Yaw: 0})
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
	slam := combat.SwordAndShield.Skills[0]
	if got := land(); len(got) != 1 || got[0] != (proto.Hurt{ID: dummy, By: ann.who, Harm: slam.Harm, Health: dummyHealth - slam.Harm}) {
		t.Errorf("the slam: %v", got)
	}
	// A blow given up with the weapon, or by leaving, does not land.
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	s.Handle(ann.who, proto.Stance{})
	s.Handle(ann.who, proto.Stance{Fighting: true})
	if got := land(); len(got) != 0 {
		t.Errorf("a blow given up landed: %v", got)
	}
	// A strange game cannot pile up blows without end.
	for i := 0; i < 50; i++ {
		s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	}
	if n := len(s.players[ann.who-1].blows); n != maxBlows {
		t.Errorf("%d blows are on their way", n)
	}
}

// The server judges each blow by its shape: the swing a sector 4.5 blocks
// long and 65 degrees to each side, the slam a strip 6 long and 3 wide.
// The dummy is hit if any of its girth (0.6) is in the shape. Each case
// puts the dummy's middle at forward, right from the striker, who faces +X.
func TestTheEdgesOfEachBlow(t *testing.T) {
	t.Parallel()
	s, ann, _, dummy := fight(t)
	var it *thing
	for _, t := range s.things {
		if t.id == dummy {
			it = t
		}
	}
	// 3 blocks away, at an angle in degrees from straight ahead.
	inF, inR := 3*math.Cos(64*math.Pi/180), 3*math.Sin(64*math.Pi/180)
	outF, outR := 3*math.Cos(66*math.Pi/180), 3*math.Sin(66*math.Pi/180)
	for _, c := range []struct {
		name           string
		skill          int
		forward, right float64
		want           bool
	}{
		{"a swing, its middle just past the reach, within girth", 0, 5.0, 0, true},
		{"a swing, beyond the reach and girth", 0, 5.2, 0, false},
		{"a swing, just inside the arc", 0, inF, inR, true},
		{"a swing, just outside the arc", 0, outF, outR, false},
		{"a swing, just inside the arc on the left", 0, inF, -inR, true},
		{"a slam, its middle just past the end, within girth", 1, 6.5, 0, true},
		{"a slam, beyond the end and girth", 1, 6.7, 0, false},
		{"a slam, its middle just past the right side, within girth", 1, 3, 2.0, true},
		{"a slam, beyond the right side and girth", 1, 3, 2.2, false},
		{"a slam, its middle just past the left side, within girth", 1, 3, -2.0, true},
		{"a slam, beyond the left side and girth", 1, 3, -2.2, false},
		{"a slam, behind the body", 1, -1, 0, false},
	} {
		at := [3]float64{it.pos[0] - c.forward, it.pos[1], it.pos[2] - c.right}
		s.Handle(ann.who, proto.Moved{Pos: at, Yaw: 0})
		heard(s, ann.who)
		s.Handle(ann.who, proto.Strike{Skill: c.skill, Yaw: 0})
		s.Tick(pose.Slam.Length())
		hurt := false
		for _, e := range heard(s, ann.who) {
			if h, ok := e.(proto.Hurt); ok && h.ID == dummy {
				hurt = true
			}
		}
		if hurt != c.want {
			t.Errorf("%s: hit %v, want %v", c.name, hurt, c.want)
		}
	}
}

func TestADummyIsWholeAgain(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := fight(t)
	swing := combat.SwordAndShield.Basic
	var last []proto.Event
	for health := dummyHealth; health > 0; health -= swing.Harm {
		s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
		s.Tick(swing.Act.Length())
		last = heard(s, ann.who)
	}
	// The last blow takes it to nothing, and then it is whole.
	it := s.things[len(s.things)-1]
	whole := proto.Thing{ID: dummy, Kind: proto.Dummy, Pos: it.pos, Yaw: math.Pi, Health: dummyHealth, Most: dummyHealth}
	if len(last) != 2 || last[0] != (proto.Hurt{ID: dummy, By: ann.who, Harm: swing.Harm, Health: 0}) || last[1] != whole {
		t.Fatalf("the last blow: %v", last)
	}
	if it.health != dummyHealth {
		t.Errorf("the dummy has %d health", it.health)
	}
	// A blow never takes more than is there.
	it.health = 3
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
	s.Tick(1)
	got := heard(s, ann.who)
	if len(got) != 2 || got[0] != (proto.Hurt{ID: dummy, By: ann.who, Harm: 3, Health: 0}) {
		t.Errorf("a blow on 3 health: %v", got)
	}
	// Fighting does not make the world need saving.
	s.Snapshot()
	s.Handle(bob.who, proto.Stance{Fighting: true})
	s.Handle(bob.who, proto.Strike{})
	s.Tick(1)
	if s.Changed() {
		t.Error("a blow made the world need saving")
	}
}

// The combo's steps (#235, #243) land at their moment on the combo's
// clock, counted from where it was as the step started (Strike.At): on
// time, slash up 332 ms after its Strike at 500 ms, the finisher 410 ms
// after its Strike at 1000 ms; late, that much sooner. Others are told
// the step and the time. Slash up has the swing's harm; the finisher the
// finisher block's.
func TestTheComboStepsLandAtTheirMomentOnTheCombo(t *testing.T) {
	t.Parallel()
	swing, fin := combat.SwordAndShield.Basic.Harm, fluidity.Tuned().Finisher.Damage
	for _, c := range []struct {
		name  string
		step  int
		at    int
		after float64 // seconds from the Strike to the hit
		harm  int
	}{
		{"slash down", 0, 0, 0.332, swing},
		{"slash up on time", 1, 500, 0.332, swing},
		{"slash up late", 1, 600, 0.232, swing},
		{"slash up after its hit", 1, 900, 0, swing},
		{"the finisher on time", 2, 1000, 0.410, fin},
		{"the finisher late", 2, 1100, 0.310, fin},
		{"the finisher from before the combo", 2, -50, 1.410, fin},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, ann, bob, dummy := fight(t)
			s.Handle(ann.who, proto.Strike{Skill: 0, Combo: c.step, At: c.at, Yaw: 0, Seed: 5})
			if got := heard(s, bob.who); len(got) != 1 || got[0] != (proto.Blow{Who: ann.who, Skill: 0, Combo: c.step, At: c.at, Seed: 5}) {
				t.Fatalf("Bob heard %v", got)
			}
			if c.after > 0.01 {
				for left := c.after - 0.005; left > 0; left -= 0.5 { // a Tick is at most MaxTick
					s.Tick(math.Min(left, 0.5))
				}
				if got := heard(s, ann.who); len(got) != 0 {
					t.Fatalf("landed 5 ms early: %v", got)
				}
			}
			s.Tick(0.01)
			want := proto.Hurt{ID: dummy, By: ann.who, Harm: c.harm, Health: dummyHealth - c.harm}
			if got := heard(s, ann.who); len(got) != 1 || got[0] != want {
				t.Errorf("landed %v, want %v", got, want)
			}
		})
	}
	s, ann, bob, _ := fight(t)
	for name, r := range map[string]proto.Strike{
		"a skill at step 1": {Skill: 1, Combo: 1}, "a skill at step 2": {Skill: 1, Combo: 2}, "step 3": {Combo: 3}, "step -1": {Combo: -1},
	} {
		s.Handle(ann.who, r)
		if got := heard(s, bob.who); len(got) != 0 {
			t.Errorf("%s was passed on: %v", name, got)
		}
	}
}

// The finisher's harm and ground are the data's: the shipped one, 3 blocks
// long, lands 10 on a dummy 2 blocks away and nothing on one 5 blocks
// away; one of 25 harm and 6 blocks lands 25 on both.
//
// It runs alone (not t.Parallel): fluidity.Use changes the finisher for the
// whole process, so a test beside it would fight with the changed one.
func TestTheFinisherIsReadFromData(t *testing.T) {
	t.Cleanup(func() { fluidity.Use(nil) })
	for _, c := range []struct {
		harm   int
		length float64
		both   bool
	}{{10, 3, false}, {25, 6, true}} {
		f := *fluidity.MustBuiltIn()
		f.Finisher.Damage, f.Finisher.LengthBlocks = c.harm, c.length
		fluidity.Use(&f)
		s, ann, _, near := fight(t)
		at := ann.welcome.At
		far := s.Spawn(proto.Dummy, [3]float64{at[0] + 5, at[1], at[2]}, math.Pi)
		heard(s, ann.who)
		s.Handle(ann.who, proto.Strike{Combo: 2, At: 1000})
		s.Tick(0.5)
		want := []proto.Event{proto.Hurt{ID: near, By: ann.who, Harm: c.harm, Health: dummyHealth - c.harm}}
		if c.both {
			want = append(want, proto.Hurt{ID: far, By: ann.who, Harm: c.harm, Health: dummyHealth - c.harm})
		}
		if got := heard(s, ann.who); !slices.Equal(got, want) {
			t.Errorf("a finisher of %d harm, %v blocks: landed %v, want %v", c.harm, c.length, got, want)
		}
		fluidity.Use(nil)
	}
}

// The aim (protocol 6) is passed on with where a player is; an aim that
// is no number is refused with the rest of the Moved.
func TestTheAimIsPassedOn(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := fight(t)
	at := ann.welcome.At
	s.Handle(ann.who, proto.Moved{Pos: at, Yaw: 1, Aim: 1.5})
	got := s.Events(bob.who)
	if len(got) != 1 || got[0] != (proto.Player{Who: ann.who, Name: "Ann", Pos: at, Yaw: 1, Aim: 1.5}) {
		t.Errorf("Bob heard %v", got)
	}
	s.Handle(ann.who, proto.Moved{Pos: at, Yaw: 1, Aim: math.NaN()})
	if got := s.Events(bob.who); len(got) != 0 {
		t.Errorf("an aim that is no number was passed on: %v", got)
	}
}
