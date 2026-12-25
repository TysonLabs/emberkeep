package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Putting the weapon away before a blow's hit gives the blow up (#246):
// it harms nothing, and the others are told with BlowCancelled, as for a
// roll, so no game goes on showing it. The striker's own game ended it
// itself and is not told. Put away after the hit, the blow stays landed
// and nobody hears of a cancel.
func TestPuttingTheWeaponAwayBeforeTheHitCancelsTheBlow(t *testing.T) {
	t.Parallel()
	for _, skill := range []int{0, 1} {
		s, ann, bob, dummy := fight(t)
		hit := combat.SwordAndShield.Pick(skill).Act.HitTime()
		s.Handle(ann.who, proto.Strike{Skill: skill, Yaw: 0, Seed: 41})
		s.Tick(hit - 0.02)
		cancels(s, ann.who)
		cancels(s, bob.who)
		s.Handle(ann.who, proto.Stance{Fighting: false})
		s.Tick(1)
		if hurts, cancelled := cancels(s, ann.who); len(hurts) != 0 || len(cancelled) != 0 {
			t.Errorf("skill %d: the striker heard %v and %v", skill, hurts, cancelled)
		}
		hurts, cancelled := cancels(s, bob.who)
		if want := (proto.BlowCancelled{Who: ann.who, Seed: 41}); len(hurts) != 0 || len(cancelled) != 1 || cancelled[0] != want {
			t.Errorf("skill %d: the other player heard %v and %v, want only %v", skill, hurts, cancelled, want)
		}
		if th := thingOf(s, dummy); th.health != dummyHealth {
			t.Errorf("skill %d: the dummy is at %d after a blow given up", skill, th.health)
		}
	}

	s, ann, bob, _ := fight(t)
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0, Seed: 7})
	s.Tick(combat.SwordAndShield.Basic.Act.HitTime() + 0.01)
	s.Handle(ann.who, proto.Stance{Fighting: false})
	s.Tick(1)
	if hurts, cancelled := cancels(s, bob.who); len(hurts) != 1 || len(cancelled) != 0 {
		t.Errorf("put away after the hit: the other player heard %v and %v", hurts, cancelled)
	}
}

// Going down in Sparring before a blow's hit gives the blow up (#246): the
// others are told with BlowCancelled before Downed, and the striker is
// not told.
func TestGoingDownBeforeTheHitCancelsTheBlow(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann, bob := who[0], who[1]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	foe := s.spar.foes[0]
	p := s.players[ann-1]
	s.Events(ann)
	s.Events(bob)

	s.Handle(ann, proto.Strike{Skill: 0, Yaw: 0, Seed: 23})
	s.harm(p, foe, p.health, s.now)
	if !p.down || len(p.blows) != 0 {
		t.Fatalf("down %v with %d blows", p.down, len(p.blows))
	}
	var order []string
	for _, e := range s.Events(bob) {
		switch e := e.(type) {
		case proto.BlowCancelled:
			if want := (proto.BlowCancelled{Who: ann, Seed: 23}); e != want {
				t.Errorf("Bob heard %v, want %v", e, want)
			}
			order = append(order, "cancelled")
		case proto.Downed:
			order = append(order, "downed")
		}
	}
	if len(order) != 2 || order[0] != "cancelled" || order[1] != "downed" {
		t.Errorf("Bob heard %v, want the cancel and then the fall", order)
	}
	for _, e := range s.Events(ann) {
		if _, ok := e.(proto.BlowCancelled); ok {
			t.Errorf("Ann was told of her own cancel: %v", e)
		}
	}
	// Going down with no blow on its way cancels nothing.
	s2, who2 := sparGrounds(t, 2)
	s2.Handle(who2[0], proto.Spar{Act: proto.SparStart})
	passTo(s2, sparBanner)
	freeze(s2)
	passTo(s2, sparBanner+sparCue)
	p2 := s2.players[who2[0]-1]
	s2.Events(who2[1])
	s2.harm(p2, s2.spar.foes[0], p2.health, s2.now)
	for _, e := range s2.Events(who2[1]) {
		if _, ok := e.(proto.BlowCancelled); ok {
			t.Errorf("a fall with no blow cancelled %v", e)
		}
	}
}
