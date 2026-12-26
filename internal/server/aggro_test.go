package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// nearest gives how near a keeper stands to the nearest of a site's creatures.
func nearest(pk *pocket, at [3]float64) float64 {
	best := 1e9
	for _, sl := range pk.slots {
		if sl.thing != nil {
			best = min(best, flat(sl.thing.pos, at))
		}
	}
	return best
}

func after(pk *pocket) (n int) {
	for _, sl := range pk.slots {
		if sl.thing != nil && sl.thing.brain.target != nil {
			n++
		}
	}
	return n
}

// A pack leaves a keeper alone who is within its leash and not near one of
// it, goes for them all together once one notices them, goes after them past
// where it noticed them, and gives up past the leash.
func TestAPackNoticesChasesAndGivesUp(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 3, "pocket")
	ann := join(t, s, "Ann")
	pk := s.packs.pockets[0]
	tune := pk.zone.tune
	approach(t, s, ann, pk)
	p := s.at(ann.who)
	p.safeUntil = 1e9
	far := offEdge(s, pk, tune.Leash-1)
	if d := nearest(pk, far); d <= tune.Notice {
		t.Skipf("a creature stands %.1f blocks from there", d)
	}
	stepTo(s, ann, far)
	pass(s, 1)
	if pk.roused || after(pk) != 0 {
		t.Fatalf("%d go for a keeper none of them is near", after(pk))
	}
	for away := tune.Leash - 2; !pk.roused && away > 0; away-- {
		stepTo(s, ann, offEdge(s, pk, away))
		pass(s, 0.1)
	}
	pass(s, 0.6)
	if !pk.roused || after(pk) != out(pk) {
		t.Fatalf("roused %v, and %d of %d go for them", pk.roused, after(pk), out(pk))
	}
	stepTo(s, ann, far) // it did not notice them here, and still comes
	pass(s, 3)
	if after(pk) != out(pk) {
		t.Errorf("%d of %d go after them within the leash", after(pk), out(pk))
	}
	stepTo(s, ann, offEdge(s, pk, tune.Leash+2))
	pass(s, tune.GiveUp+0.5)
	if pk.roused || after(pk) != 0 {
		t.Errorf("past the leash: roused %v, %d still after them", pk.roused, after(pk))
	}
	stepTo(s, ann, far)
	pass(s, 0.2)
	if d := nearest(pk, far); d > tune.Notice && pk.roused {
		t.Errorf("it goes for them again from %.1f blocks", d)
	}
}

// A blow from where nobody noticed the keeper rouses the whole pack, and
// still counts: the fight does not begin with the creature whole.
func TestABlowRousesThePack(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 3, "pocket")
	ann := join(t, s, "Ann")
	pk := s.packs.pockets[0]
	approach(t, s, ann, pk)
	p := s.at(ann.who)
	p.safeUntil = 1e9
	stepTo(s, ann, offEdge(s, pk, pk.zone.tune.Leash-1))
	pass(s, 0.5)
	foe := pk.slots[0].thing
	pk.roused, pk.fought = false, false
	s.hurtBy(p, foe, 5, s.now, proto.CauseBlow)
	left := foe.health
	pass(s, 0.6)
	if after(pk) != out(pk) {
		t.Errorf("%d of %d go for who hit one of them", after(pk), out(pk))
	}
	if left >= foe.most || foe.health != left {
		t.Errorf("its health is %d of %d, and was %d after the blow", foe.health, foe.most, left)
	}
}

// One with an attack under way as its pack gives up does not take up the
// chase again after it.
func TestAnAttackDoesNotKeepTheChaseAlive(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 3, "pocket")
	ann := join(t, s, "Ann")
	pk := s.packs.pockets[0]
	tune := pk.zone.tune
	approach(t, s, ann, pk)
	p := s.at(ann.who)
	p.safeUntil = 1e9
	for away := tune.Leash - 2; !pk.roused && away > 0; away-- {
		stepTo(s, ann, offEdge(s, pk, away))
		pass(s, 0.1)
	}
	pass(s, 0.6)
	foe := first(pk)
	if !pk.roused || foe.brain.target == nil {
		t.Fatal("the pack does not go for them")
	}
	stepTo(s, ann, offEdge(s, pk, tune.Leash+4))
	foe.brain.attack = nil
	s.windUp(foe, manners[foe.kind].attack, p)
	foe.brain.start = s.now + tune.GiveUp // it lasts longer than the chase
	pass(s, tune.GiveUp+0.2)
	if pk.roused || foe.brain.attack == nil || foe.brain.target != nil {
		t.Errorf("roused %v, attack %v, target %v", pk.roused, foe.brain.attack != nil, foe.brain.target != nil)
	}
}
