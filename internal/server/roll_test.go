package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// cancels gives the BlowCancelled the server has told a player, and
// forgets all it had to say.
func cancels(s *Server, who int) (hurts []proto.Hurt, cancelled []proto.BlowCancelled) {
	for _, e := range s.Events(who) {
		switch e := e.(type) {
		case proto.Hurt:
			hurts = append(hurts, e)
		case proto.BlowCancelled:
			cancelled = append(cancelled, e)
		}
	}
	return hurts, cancelled
}

// A dodge roll that starts before a blow's hit cancels it (#202): it
// harms nothing, and the others are told, so no game shows its hit. The
// striker's own game cancelled it itself and is not told.
func TestARollBeforeTheHitCancelsTheBlow(t *testing.T) {
	t.Parallel()
	for _, skill := range []int{0, 1} { // the swing (hit at 332 ms) and the slam (362 ms)
		s, ann, bob, dummy := fight(t)
		hit := combat.SwordAndShield.Pick(skill).Act.HitTime()
		s.Handle(ann.who, proto.Strike{Skill: skill, Yaw: 0, Seed: 41})
		s.Tick(hit - 0.02)
		cancels(s, ann.who)
		cancels(s, bob.who)
		s.Handle(ann.who, proto.Roll{})
		s.Tick(1)
		if hurts, cancelled := cancels(s, ann.who); len(hurts) != 0 || len(cancelled) != 0 {
			t.Errorf("skill %d: the striker heard %v and %v", skill, hurts, cancelled)
		}
		hurts, cancelled := cancels(s, bob.who)
		if want := (proto.BlowCancelled{Who: ann.who, Seed: 41}); len(hurts) != 0 || len(cancelled) != 1 || cancelled[0] != want {
			t.Errorf("skill %d: the other player heard %v and %v, want only %v", skill, hurts, cancelled, want)
		}
		for _, th := range s.things {
			if th.id == dummy && th.health != dummyHealth {
				t.Errorf("skill %d: the dummy is at %d after a cancelled blow", skill, th.health)
			}
		}
	}
}

// A roll that starts after the hit changes nothing: the blow has landed,
// and nobody is told of a cancel.
func TestARollAfterTheHitChangesNothing(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := fight(t)
	swing := combat.SwordAndShield.Basic
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0, Seed: 9})
	s.Tick(swing.Act.HitTime() + 0.01)
	s.Handle(ann.who, proto.Roll{})
	s.Tick(1)
	want := proto.Hurt{ID: dummy, By: ann.who, Harm: swing.Harm, Health: dummyHealth - swing.Harm}
	for name, who := range map[string]int{"the striker": ann.who, "the other player": bob.who} {
		if hurts, cancelled := cancels(s, who); len(hurts) != 1 || hurts[0] != want || len(cancelled) != 0 {
			t.Errorf("%s heard %v and %v, want only %v", name, hurts, cancelled, want)
		}
	}
	// A roll with no blow on its way says nothing.
	s.Handle(ann.who, proto.Roll{})
	s.Tick(1)
	if _, cancelled := cancels(s, bob.who); len(cancelled) != 0 {
		t.Errorf("a roll with no blow cancelled %v", cancelled)
	}
}

// A slam a roll cancels before its hit carves nothing; the same slam not
// cancelled carves the ground (#202, #203).
func TestARollBeforeTheHitCarvesNothing(t *testing.T) {
	t.Parallel()
	for _, roll := range []bool{true, false} {
		s := newServer(t, 2)
		ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
		for _, who := range []int{ann.who, bob.who} {
			toGrounds(s, who, GroundsStart)
			s.Handle(who, proto.Stance{Fighting: true})
			s.Events(who)
		}
		slamFrom(s, ann.who, [3]float64{90.5, groundsFloor, 92.5}, math.Pi, 77)
		pass(s, 0.2)
		if roll {
			s.Handle(ann.who, proto.Roll{})
		}
		pass(s, 1)
		carved := 0
		for _, e := range s.Events(bob.who) {
			if _, ok := e.(proto.Carved); ok {
				carved++
			}
		}
		switch {
		case roll && carved != 0:
			t.Errorf("a cancelled slam carved the ground %d times", carved)
		case !roll && carved != 1:
			t.Errorf("a slam carved the ground %d times, want 1", carved)
		}
	}
}
