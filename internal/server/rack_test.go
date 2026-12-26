package server

import (
	"bytes"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/rack"
)

// atRack stands a keeper before the rack and forgets what they heard.
func atRack(t *testing.T, s *Server, c *client) *player {
	t.Helper()
	at, ok := s.land.StarterRack()
	if !ok {
		t.Fatal("the land has no rack")
	}
	at[2]++
	return putWarp(s, c, at)
}

func take(f progress.Type) proto.ArrivalAct {
	return proto.ArrivalAct{Act: proto.ArrivalTake, Type: f}
}

// Each weapon of the rack is a new keeper's first: unlocked, one piece of it,
// and in their hand, with the others told, and in the save. It is given once.
func TestTheRackGivesTheFirstWeapon(t *testing.T) {
	t.Parallel()
	for f := range progress.Type(progress.Basics) {
		s, ann, _ := bare(t)
		bob := join(t, s, "Bob")
		p := atRack(t, s, ann)
		s.Events(bob.who)
		s.dirty = false
		s.Handle(ann.who, take(f))
		if !p.char.Has(f) || p.char.Hand != f || weapons(p.kit) != 1 || !s.Changed() {
			t.Fatalf("%v: %+v and %d weapons", f, p.char, weapons(p.kit))
		}
		if g, ok := p.kit.WornIn(loot.MainHand); !ok || g.Slot != loot.MainHand {
			t.Errorf("%v: worn is %+v", f, g)
		}
		if got := events[proto.Wielded](s, bob.who); len(got) != 1 || got[0].Family != f {
			t.Errorf("%v: Bob was told %+v", f, got)
		}
		heard := s.Events(ann.who)
		var kit, char bool
		for _, e := range heard {
			switch e.(type) {
			case proto.Gear:
				kit = true
			case proto.Progress:
				char = true
			}
		}
		if !kit || !char {
			t.Errorf("%v: Ann was told %+v", f, heard)
		}
		was, kitWas := p.char, p.kit
		s.dirty = false
		for other := range progress.Type(progress.Basics) {
			s.Handle(ann.who, take(other))
		}
		if p.char != was || !p.kit.Equal(kitWas) || s.Changed() || len(s.Events(ann.who)) != 0 {
			t.Errorf("%v: a second one was taken: %+v", f, p.char)
		}
		var file bytes.Buffer
		if _, err := s.Snapshot().WriteTo(&file); err != nil {
			t.Fatal(err)
		}
		back, err := Load(&file, 0)
		if err != nil {
			t.Fatal(err)
		}
		again := back.at(join(t, back, "Ann").who)
		if !again.char.Has(f) || again.char.Hand != f || weapons(again.kit) != 1 {
			t.Errorf("%v: loaded as %+v", f, again.char)
		}
	}
}

// The game only asks: what is wrong, from too far or from another place does
// nothing and tells nobody.
func TestTheRackRefuses(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	bob := join(t, s, "Bob")
	at, _ := s.land.StarterRack()
	refused := func(name string, r proto.ArrivalAct) {
		t.Helper()
		s.Events(ann.who)
		s.Events(bob.who)
		s.dirty = false
		kit := p.kit
		s.Handle(ann.who, r)
		if p.char != progress.Newcomer() || !p.kit.Equal(kit) || s.Changed() {
			t.Errorf("%s: %+v", name, p.char)
		}
		if a, b := s.Events(ann.who), s.Events(bob.who); len(a)+len(b) != 0 {
			t.Errorf("%s told %v and %v", name, a, b)
		}
	}
	for name, pos := range map[string][3]float64{
		"a step too far": {at[0] + RackNear + 0.1, at[1], at[2]},
		"too high":       {at[0], at[1] + RackHigh + 0.1, at[2]},
		"too low":        {at[0], at[1] - RackHigh - 0.1, at[2]},
	} {
		putWarp(s, ann, pos)
		refused(name, take(progress.Bow))
	}
	atRack(t, s, ann)
	for _, f := range []progress.Type{progress.NoWeapon, progress.Spear, progress.Types, -99, 1 << 40} {
		refused("a type that is not there", take(f))
	}
	for _, act := range []int{-1, proto.ArrivalSkip, proto.ArrivalLight, proto.ArrivalActs, math.MaxInt} {
		refused("another act", proto.ArrivalAct{Act: act, Type: progress.Bow})
	}
	p.down = true
	refused("lying down", take(progress.Bow))
	p.down = false
	for _, in := range []int{proto.Grounds, 1} {
		p.in = in
		refused("in another place", take(progress.Bow))
	}
	p.in = proto.Land
	if s.Handle(ann.who, take(progress.Bow)); !p.char.Has(progress.Bow) {
		t.Error("and then it gave nothing")
	}
}

// Each keeper chooses for themselves: two at once may take the same one, and
// a late joiner finds the rack as full as ever.
func TestEachKeeperTakesTheirOwn(t *testing.T) {
	t.Parallel()
	s, ann, _ := bare(t)
	bob := join(t, s, "Bob")
	a, b := atRack(t, s, ann), atRack(t, s, bob)
	s.Handle(ann.who, take(progress.Bow))
	s.Handle(bob.who, take(progress.Bow))
	cat := join(t, s, "Cat")
	c := atRack(t, s, cat)
	s.Handle(cat.who, take(progress.EmberCenser))
	if a.char.Hand != progress.Bow || b.char.Hand != progress.Bow || c.char.Hand != progress.EmberCenser {
		t.Errorf("they hold %v, %v and %v", a.char.Hand, b.char.Hand, c.char.Hand)
	}
	for _, p := range []*player{a, b, c} {
		if weapons(p.kit) != 1 {
			t.Errorf("%d weapons", weapons(p.kit))
		}
	}
}

// A keeper of a world from before the rack loses nothing by it, whatever they
// have unlocked, and also with bare hands.
func TestTheRackChangesNoKeeperWhoHasAWeapon(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	s.giveWeapon(p, progress.GreatAxe)
	p.char.Weapons[progress.GreatAxe].Level = 9
	p.char.XP = 77
	p.journal.KnowsAll = true
	for _, hand := range []progress.Type{progress.GreatAxe, progress.NoWeapon} {
		p.char.Hand = hand
		atRack(t, s, ann)
		was, kit := p.char, p.kit
		s.dirty = false
		s.Handle(ann.who, take(progress.Bow))
		if p.char != was || !p.kit.Equal(kit) || s.Changed() {
			t.Errorf("holding %v: %+v", hand, p.char)
		}
	}
}

// A weapon a keeper found, and may hold but has not unlocked, is no first
// weapon. It stays in the pack, and the rack's is in the hand.
func TestTheRackKeepsAFoundWeapon(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	kit, found := p.kit.FirstWeapon(s.gearTuning(), progress.Bow)
	p.kit = kit
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if p.char.Hand != progress.Bow || p.char.Has(progress.Bow) {
		t.Fatalf("%+v", p.char)
	}
	atRack(t, s, ann)
	s.Handle(ann.who, take(progress.SwordShield))
	if !p.char.Has(progress.SwordShield) || p.char.Hand != progress.SwordShield || weapons(p.kit) != 2 {
		t.Errorf("%+v and %d weapons", p.char, weapons(p.kit))
	}
	if _, ok := p.kit.Piece(found.ID); !ok {
		t.Error("the bow is gone")
	}
	if g, _ := p.kit.WornIn(loot.MainHand); g.ID == found.ID {
		t.Error("the bow is still worn")
	}
	if last := events[proto.Gear](s, ann.who); len(last) == 0 || !last[len(last)-1].Kit.Equal(p.kit) {
		t.Error("Ann was not told what she wears")
	}
}

// During a lesson the lent weapon stays in the hand, and the rack's is there
// when the lesson takes its own back.
func TestTheRackDuringALesson(t *testing.T) {
	t.Parallel()
	for _, f := range []progress.Type{progress.Bow, progress.SwordShield} {
		s, ann, p := bare(t)
		s.lend(p, progress.SwordShield)
		atRack(t, s, ann)
		s.Handle(ann.who, take(f))
		if !p.char.Has(f) || p.char.Hand != progress.SwordShield {
			t.Fatalf("%v: %+v", f, p.char)
		}
		s.takeBack(p)
		if p.char.Hand != f || weapons(p.kit) != 1 {
			t.Errorf("%v: afterwards %+v", f, p.char)
		}
	}
}

// The lesson of the weapon from the rack can still be done. It gives its XP
// and that weapon no second time; the other lessons give theirs.
func TestALessonAfterTheRackGivesNoSecondWeapon(t *testing.T) {
	t.Parallel()
	for _, q := range quest.Built().Quests {
		f, ok := progress.TypeByID(q.Rewards.Weapon)
		if !ok || !rack.Has(f) {
			continue
		}
		for own := range progress.Type(progress.Basics) {
			s, ann, _ := bare(t)
			p := atRack(t, s, ann)
			s.Handle(ann.who, take(own))
			got := s.questGive(p, q)
			want := 2
			if own == f {
				want = 1
			}
			if got.Type != f || (got.Piece == 0) != (own == f) || weapons(p.kit) != want || p.char.Hand != own || !p.char.Has(f) {
				t.Errorf("%s after %v: %+v, %d weapons, hand %v", q.ID, own, got, weapons(p.kit), p.char.Hand)
			}
		}
	}
}
