package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// lentTo puts a keeper of a server on a step of the land that wants a fight,
// which puts a sword in hands that own none. (The lessons lend theirs in their
// own ground only.)
func lentTo(t *testing.T, s *Server, c *client) *player {
	t.Helper()
	s.Leave(c.who)
	s.quests = testBook(t)
	if _, err := s.SkipToStep(c.who, s.quests, "grand_tour", s.quests.Quest("grand_tour").Step("t_defeat")+1); err != nil {
		t.Fatal(err)
	}
	p := s.players[c.who-1]
	x, z := s.home(p.number)
	p.pos = physics.Spawn(s.world, x, z).Pos // on their land, and not in the fight
	if who, err := s.Join(hello(s.players[c.who-1].name)); err != nil || who != c.who {
		t.Fatal(who, err)
	}
	pass(s, 0.5)
	p = s.at(c.who)
	if !p.lent || p.char.Hand != progress.SwordShield || p.char.Has(progress.SwordShield) {
		t.Fatalf("no sword was lent: %+v", p.char)
	}
	s.Events(c.who)
	return p
}

// A weapon a lesson lends is no weapon of one's own: a dungeon and Sparring
// take it back, so a keeper who has no other is offered the lesson instead of
// going in with bare hands.
func TestALentWeaponStartsNothing(t *testing.T) {
	t.Parallel()
	// The made quests' places are the giant Keep's.
	s, err := New(Config{Seed: 7, Capacity: 4, OldLayout: true})
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, s, "Ann")
	bob := join(t, s, "Bob")
	id := s.tier().Dungeons[0].ID
	p := lentTo(t, s, ann)
	refused := func(what string, who, bare int) {
		t.Helper()
		if got := events[proto.QuestNote](s, who); len(got) != 1 || got[0].Note != proto.NoteQuestRefused || got[0].Who != bare {
			t.Errorf("%s: keeper %d was told %+v, want Who %d", what, who, got, bare)
		}
	}
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonGo, ID: id})
	if s.Dungeons() != 0 {
		t.Fatal("a dungeon started alone, with a lent sword")
	}
	refused("alone", ann.who, 0)

	s.giveWeapon(s.at(bob.who), progress.Bow)
	s.Handle(ann.who, proto.PartyAct{Act: proto.PartyInvite, Who: bob.who})
	s.Handle(bob.who, proto.PartyAct{Act: proto.PartyJoin, Who: ann.who})
	s.Events(bob.who)
	s.Handle(bob.who, proto.DungeonAct{Act: proto.DungeonGo, ID: id})
	if s.Dungeons() != 0 {
		t.Fatal("a friend started a dungeon for a keeper with a lent sword")
	}
	refused("a friend's", bob.who, ann.who)

	for _, c := range []*client{ann, bob} {
		s.Handle(c.who, proto.Travel{To: proto.Grounds})
		o := s.at(c.who)
		o.pos, o.settling = [3]float64{proto.SparX, o.pos[1], proto.SparZ}, false
	}
	pass(s, 0.5)
	if !p.lent || p.in != proto.Grounds {
		t.Fatalf("Ann is in %d, lent %v", p.in, p.lent)
	}
	s.Events(ann.who)
	s.Handle(ann.who, proto.Spar{Act: proto.SparStart})
	if s.spar != nil {
		t.Fatal("Sparring started with a lent sword")
	}
	refused("Sparring", ann.who, 0)
	s.Handle(bob.who, proto.Spar{Act: proto.SparStart})
	if s.spar == nil || s.sparring(p) || !s.sparring(s.at(bob.who)) {
		t.Error("Bob does not spar alone")
	}
}

// Two of one family is told by what each keeper owns, not by what a lesson
// put in a hand.
func TestTheFamilyRuleLooksPastALentWeapon(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	ann, bob := s.at(who[0]), s.at(who[1])
	ann.char.Hand, bob.char.Hand = progress.SwordShield, progress.Bow
	s.lend(bob, progress.SwordShield)
	if _, ok := s.partyStart(ann); !ok {
		t.Error("a sword and a bow under a lent sword may not go")
	}
	s.takeBack(bob)
	bob.char.Hand = progress.SwordShield
	s.lend(bob, progress.Bow)
	if _, ok := s.partyStart(ann); ok {
		t.Error("two swords may go, one under a lent bow")
	}
}
