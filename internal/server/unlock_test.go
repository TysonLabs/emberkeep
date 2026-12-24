package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// bare gives a server where new keepers start with no weapon, and Ann.
func bare(t *testing.T) (*Server, *client, *player) {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: 4, Lessons: true})
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, s, "Ann")
	return s, ann, s.at(ann.who)
}

func weapons(k gear.Kit) (n int) {
	for _, p := range k.Pieces {
		if p.Slot == gear.Weapon {
			n++
		}
	}
	return n
}

// The switch keeps today's start until the lessons are there.
func TestTheSwitchOfTheLessons(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	if s.lessonsFirst() != LessonsFirst {
		t.Fatal("the switch does nothing")
	}
	if !LessonsFirst && (p.char != progress.New() || weapons(p.kit) != progress.Basics) {
		t.Errorf("a new keeper has %+v", p.char)
	}
	_, _, q := bare(t)
	if q.char.Hand != progress.NoWeapon || weapons(q.kit) != 0 || q.kit.Worn[gear.Weapon] != 0 || q.kit.Worn[gear.Head] == 0 || q.char.Has(progress.SwordShield) {
		t.Errorf("a new keeper of the lessons has %+v and %+v", q.char, q.kit)
	}
}

// A type that is not unlocked is not held, worn or made.
func TestTheServerRefusesALockedType(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	if _, ok := s.giveWeapon(p, progress.Bow); !ok {
		t.Fatal("no bow")
	}
	p.kit.Essence, p.kit.Fragments = 1000, 100
	p.kit.Materials = map[string]int{"root_fibre": 100}
	p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: p.kit.Next, Slot: gear.Weapon, Line: gear.Magic, Type: progress.FireStaff})
	staff := p.kit.Next
	p.kit.Next++
	s.Events(ann.who)
	was := p.kit
	for _, r := range []proto.Request{
		proto.SetWeapon{Family: progress.FireStaff}, proto.SetWeapon{Family: progress.NoWeapon}, proto.SetWeapon{Family: progress.GreatAxe},
		proto.Equip{Piece: staff},
		proto.Craft{Slot: gear.Weapon, Line: gear.Magic, Weapon: progress.FireStaff},
		proto.Craft{Slot: gear.Weapon, Line: gear.Magic, Weapon: progress.Bow}, // is made as a Fire Staff
		proto.Forge{Slot: gear.Weapon, Line: gear.Melee},
	} {
		s.Handle(ann.who, r)
		if p.char.Hand != progress.Bow || !p.kit.Equal(was) {
			t.Fatalf("%T%+v was kept", r, r)
		}
	}
	for _, e := range events[proto.Gear](s, ann.who) {
		if e.Refused != proto.NotThat {
			t.Errorf("answered %v", e.Refused)
		}
	}
	s.Handle(ann.who, proto.Craft{Slot: gear.Weapon, Line: gear.Ranged, Weapon: progress.Bow})
	s.Handle(ann.who, proto.Craft{Slot: gear.Head, Line: gear.Magic})
	if len(p.kit.Pieces) != len(was.Pieces)+2 {
		t.Error("a bow and a hood were not made")
	}
}

// Bare hands strike nothing, hold nothing and stop no server.
func TestBareHandsStrikeNothing(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	bob := join(t, s, "Bob")
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Events(bob.who)
	for n := range 6 {
		s.Handle(ann.who, proto.Strike{Skill: n})
		s.Handle(ann.who, proto.Hold{Skill: n, On: true})
	}
	s.Handle(ann.who, proto.PickLoadout{Family: progress.NoWeapon})
	s.Handle(ann.who, proto.PickPerk{Family: progress.NoWeapon, Choice: 1})
	pass(s, 1)
	if len(p.blows) != 0 || len(events[proto.Blow](s, bob.who)) != 0 {
		t.Error("bare hands struck")
	}
	s.gained(p, p.char.Gain(s.tuning(), 50), xpFrom{})
	if p.char.XP != 50 {
		t.Errorf("gained %+v", p.char)
	}
}

// A dungeon or Sparring with bare hands offers the lesson, and says whose
// hands are bare. It starts nothing.
func TestADungeonWithBareHandsOffersTheLesson(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	bob := join(t, s, "Bob")
	s.giveWeapon(p, progress.Bow)
	s.Handle(ann.who, proto.PartyAct{Act: proto.PartyInvite, Who: bob.who})
	s.Handle(bob.who, proto.PartyAct{Act: proto.PartyJoin, Who: ann.who})
	id := s.tier().Dungeons[0].ID
	for who, want := range map[int]int{ann.who: bob.who, bob.who: 0} {
		s.Events(who)
		s.Handle(who, proto.DungeonAct{Act: proto.DungeonGo, ID: id})
		got := events[proto.QuestNote](s, who)
		if len(got) != 1 || got[0].Note != proto.NoteQuestRefused || got[0].Who != want {
			t.Errorf("keeper %d was told %+v, want Who %d", who, got, want)
		}
	}
	if s.Dungeons() != 0 {
		t.Fatal("a dungeon started")
	}
	s.Handle(bob.who, proto.QuestAct{Act: proto.QuestKnowAll})
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonGo, ID: id})
	if s.Dungeons() != 1 {
		t.Error("no dungeon started when both had a weapon")
	}

	cy := join(t, s, "Cy")
	s.Handle(cy.who, proto.Travel{To: proto.Grounds})
	s.at(cy.who).pos = [3]float64{proto.SparX, s.at(cy.who).pos[1], proto.SparZ}
	s.at(cy.who).settling = false
	s.Events(cy.who)
	s.Handle(cy.who, proto.Spar{Act: proto.SparStart})
	if s.spar != nil || len(events[proto.QuestNote](s, cy.who)) != 1 {
		t.Error("Sparring started with bare hands")
	}
}

// Two weapon types of one family may not go together, and two of different
// families may: the rule is the family's. The Great Axe is not built yet, so
// it is only put in a hand here.
func TestThePartyRuleIsTheFamilys(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	id := s.tier().Dungeons[0].ID
	s.at(who[0]).char.Hand = progress.SwordShield
	for f, starts := range map[progress.Type]bool{progress.SwordShield: false, progress.Bow: true} {
		s.at(who[1]).char.Hand = f
		if _, ok := s.partyStart(s.at(who[0])); ok != starts {
			t.Errorf("a sword and a %s: start %v in %s", f.ID(), ok, id)
		}
	}
	if gear.LineOf(progress.GreatAxe) != gear.LineOf(progress.SwordShield) {
		t.Error("the Great Axe is not melee")
	}
}

// "I know all this!" gives the four basic weapons, once, and lasts.
func TestIKnowAllThis(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	p.char.Level = 7
	s.giveWeapon(p, progress.EmberCenser)
	s.Events(ann.who)
	for range 2 {
		s.Handle(ann.who, proto.QuestAct{Act: proto.QuestKnowAll})
	}
	if weapons(p.kit) != progress.Basics || !p.journal.KnowsAll || p.char.Hand != progress.EmberCenser {
		t.Fatalf("%d weapons, %+v, hand %v", weapons(p.kit), p.journal, p.char.Hand)
	}
	for f := range progress.Type(progress.Basics) {
		if !p.char.Has(f) || p.char.Weapons[f].Level != 3 {
			t.Errorf("%s: %+v", f.ID(), p.char.Weapons[f])
		}
	}
	var journal bool
	for _, e := range s.Events(ann.who) {
		if j, ok := e.(proto.Journal); ok && j.Journal.KnowsAll {
			journal = true
		}
	}
	if !journal {
		t.Error("Ann was not told")
	}
	s.Handle(ann.who, proto.SetWeapon{Family: progress.SwordShield})
	if w, _ := p.kit.WornIn(gear.Weapon); p.char.Hand != progress.SwordShield || w.Type != progress.SwordShield || w.ID == 0 {
		t.Errorf("holds %v, wears %+v", p.char.Hand, w)
	}
	// Not in a dungeon.
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonGo, ID: s.tier().Dungeons[0].ID})
	s.Events(ann.who)
	s.Handle(ann.who, proto.QuestAct{Act: proto.QuestKnowAll})
	if got := events[proto.QuestNote](s, ann.who); len(got) != 1 || got[0].Note != proto.NoteQuestRefused {
		t.Errorf("in a dungeon: %+v", got)
	}
}

// The first weapon is in the hand at once, with others told, and the next
// one waits in the pack.
func TestAQuestGivesAWeapon(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	bob := join(t, s, "Bob")
	s.Events(ann.who)
	id, ok := s.giveWeapon(p, progress.Bow)
	if !ok || p.char.Hand != progress.Bow || p.kit.Worn[gear.Weapon] != id {
		t.Fatalf("%v: %+v", ok, p.char)
	}
	if got := events[proto.Wielded](s, bob.who); len(got) != 1 || got[0].Family != progress.Bow {
		t.Errorf("Bob was told %+v", got)
	}
	second, ok := s.giveWeapon(p, progress.SwordShield)
	if !ok || second == id || p.char.Hand != progress.Bow {
		t.Errorf("the second: %d, %v, hand %v", second, ok, p.char.Hand)
	}
	if _, ok := s.giveWeapon(p, progress.Bow); ok || weapons(p.kit) != 2 {
		t.Error("the bow was given twice")
	}
	if _, ok := s.giveWeapon(p, progress.Spear); ok != progress.Spear.Built() {
		t.Error("a weapon that is not built was given")
	}
	if _, ok := s.giveKeepsake(p, "night_light"); !ok {
		t.Error("no keepsake")
	}
	if _, ok := s.giveKeepsake(p, "night_light"); ok {
		t.Error("the keepsake was given twice")
	}
}

// A lent weapon strikes, gains nothing, cannot be put down, and goes back:
// also when the keeper leaves with it.
func TestALentWeaponGoesBack(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	s.takeBack(p) // nothing to take
	s.lend(p, progress.FireStaff)
	s.lend(p, progress.FireStaff)
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Handle(ann.who, proto.Strike{})
	if len(p.blows) != 1 {
		t.Error("a lent staff does nothing")
	}
	p.char.Gain(s.tuning(), 1000)
	if w := p.char.Weapons[progress.FireStaff]; w.Level != 1 || w.XP != 0 || w.Unlocked {
		t.Errorf("it gained %+v", w)
	}
	pass(s, 2)
	s.lend(p, progress.Bow)
	s.takeBack(p)
	if p.char.Hand != progress.NoWeapon {
		t.Errorf("holds %v", p.char.Hand)
	}
	// Given the weapon lent, it is theirs; given another, that is held after.
	s.lend(p, progress.Bow)
	s.Handle(ann.who, proto.Stance{})
	s.giveWeapon(p, progress.SwordShield)
	s.Handle(ann.who, proto.SetWeapon{Family: progress.SwordShield})
	if p.char.Hand != progress.Bow {
		t.Error("a lent bow was put down")
	}
	s.Leave(ann.who)
	if _, err := s.Join(hello("Ann")); err != nil {
		t.Fatal(err)
	}
	if p.char.Hand != progress.SwordShield || p.lent {
		t.Errorf("came back with %v", p.char.Hand)
	}
	s.lend(p, progress.FireStaff)
	s.giveWeapon(p, progress.FireStaff)
	s.takeBack(p)
	if p.char.Hand != progress.FireStaff || !p.char.Has(progress.FireStaff) {
		t.Errorf("the staff was taken: %v", p.char.Hand)
	}
	// Saved with a lent weapon in hand, the world gives it back on joining.
	p.char.Hand, p.char.Weapons[progress.Bow].Unlocked, p.lent = progress.Bow, false, false
	p.ownHands()
	if w, _ := p.kit.WornIn(gear.Weapon); p.char.Hand != w.Type {
		t.Errorf("holds %v and wears %v", p.char.Hand, w.Type)
	}
}
