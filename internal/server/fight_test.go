package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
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
	ann, bob = join(t, s, "Ann"), join(t, s, "Bob")
	at := ann.welcome.At
	s.Handle(ann.who, proto.Moved{Pos: at, Yaw: 0})
	dummy = s.Spawn(proto.Dummy, [3]float64{at[0] + 2, at[1], at[2]}, math.Pi)
	if dummy != 1 {
		t.Fatalf("the dummy is thing %d", dummy)
	}
	s.Handle(ann.who, proto.Stance{Fighting: true})
	heard(s, ann.who)
	heard(s, bob.who)
	return s, ann, bob, dummy
}

func TestAThingIsToldToEveryone(t *testing.T) {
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
	s, ann, bob, _ := fight(t)
	// Bob was told of the stance when it changed: fight() took it. Told
	// again, nothing is said.
	s.Handle(ann.who, proto.Stance{Fighting: true})
	if got := heard(s, bob.who); len(got) != 0 {
		t.Errorf("a stance that did not change was told: %v", got)
	}
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
	if got := heard(s, bob.who); len(got) != 1 || got[0] != (proto.Blow{Who: ann.who, Skill: 1}) {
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
	if s.now-before != maxTick {
		t.Errorf("an hour's stand counted %v s", s.now-before)
	}
	if got := heard(s, ann.who); len(got) != 1 {
		t.Errorf("after the stand: %v", got)
	}
}

func TestWhatABlowLandsOnIsWhereThePlayerIsThen(t *testing.T) {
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

func TestADummyIsWholeAgain(t *testing.T) {
	s, ann, bob, dummy := fight(t)
	swing := combat.SwordAndShield.Basic
	var last []proto.Event
	for health := dummyHealth; health > 0; health -= swing.Harm {
		s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
		s.Tick(swing.Act.Length())
		last = heard(s, ann.who)
	}
	// The last blow takes it to nothing, and then it is whole.
	whole := proto.Thing{ID: dummy, Kind: proto.Dummy, Pos: s.things[0].pos, Yaw: math.Pi, Health: dummyHealth, Most: dummyHealth}
	if len(last) != 2 || last[0] != (proto.Hurt{ID: dummy, By: ann.who, Harm: swing.Harm, Health: 0}) || last[1] != whole {
		t.Fatalf("the last blow: %v", last)
	}
	if s.things[0].health != dummyHealth {
		t.Errorf("the dummy has %d health", s.things[0].health)
	}
	// A blow never takes more than is there.
	s.things[0].health = 3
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
