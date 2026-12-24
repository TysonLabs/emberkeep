package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// wear gives a keeper a keepsake and puts it on.
func wear(t *testing.T, s *Server, who int, id string) {
	t.Helper()
	p := s.at(who)
	piece, _ := s.giveKeepsake(p, id)
	s.Handle(who, proto.Equip{Piece: piece})
	if _, on := p.wearing(id); !on {
		t.Fatalf("%s is not worn", id)
	}
}

// Every keepsake worn is told to the others, and a charm used is seen by
// them all, for its time, by one who comes later too.
func TestTheOthersSeeACharmUsed(t *testing.T) {
	t.Parallel()
	s := newServer(t, 4)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	s.Handle(ann.who, proto.UseCharm{Keepsake: "lullaby"})
	wear(t, s, ann.who, "gardeners_boots")
	wear(t, s, ann.who, "lullaby")
	s.Handle(ann.who, proto.UseCharm{Keepsake: "night_light"})
	s.Handle(ann.who, proto.UseCharm{Keepsake: "borrowed_boo"})
	s.Handle(ann.who, proto.UseCharm{Keepsake: "gardeners_boots"})
	pass(s, 0.1)
	var outfit proto.Outfit
	for _, e := range s.Events(bob.who) {
		switch e := e.(type) {
		case proto.Outfit:
			outfit = e
		case proto.CharmUsed:
			t.Errorf("a charm not worn, or not one to use: %+v", e)
		}
	}
	if len(outfit.Keepsakes) != 2 {
		t.Errorf("Bob sees %+v", outfit)
	}
	s.Events(ann.who)
	for range 2 { // the second comes too soon
		s.Handle(ann.who, proto.UseCharm{Keepsake: "lullaby", At: [3]float64{1, 2, 3}})
	}
	for _, who := range []int{ann.who, bob.who} {
		got := events[proto.CharmUsed](s, who)
		if len(got) != 1 || got[0].Who != ann.who || got[0].At != s.at(ann.who).pos || got[0].Until-got[0].From != 10 {
			t.Errorf("keeper %d heard %+v", who, got)
		}
	}
	cy, err := s.Join(hello("Cy"))
	if err != nil {
		t.Fatal(err)
	}
	if got := events[proto.CharmUsed](s, cy); len(got) != 1 {
		t.Errorf("Cy, come later, heard %+v", got)
	}
	// Taken off, it is over at once.
	wear(t, s, ann.who, "borrowed_boo")
	pass(s, 0.1)
	if got := events[proto.CharmUsed](s, bob.who); len(got) != 1 || got[0].Until > s.now {
		t.Errorf("taken off, Bob heard %+v", got)
	}
	s.Handle(ann.who, proto.UseCharm{Keepsake: "borrowed_boo"})
	if got := events[proto.CharmUsed](s, bob.who); len(got) != 1 {
		t.Errorf("Boo: %+v", got)
	}
}

// The whistle marks a place within reach, for the party alone.
func TestTheWhistleIsForTheParty(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	cy := join(t, s, "Cy")
	wear(t, s, who[0], "captains_whistle")
	at := s.at(who[0]).pos
	for _, bad := range [][3]float64{{at[0] + 100, at[1], at[2]}, {math.NaN(), 0, 0}, {at[0], math.Inf(1), at[2]}} {
		s.Handle(who[0], proto.UseCharm{Keepsake: "captains_whistle", At: bad})
	}
	at[0] += 20
	s.Handle(who[0], proto.UseCharm{Keepsake: "captains_whistle", At: at})
	for _, w := range who {
		if got := events[proto.CharmUsed](s, w); len(got) != 1 || got[0].At != at {
			t.Errorf("keeper %d heard %+v", w, got)
		}
	}
	if got := events[proto.CharmUsed](s, cy.who); len(got) != 0 {
		t.Errorf("Cy heard %+v", got)
	}
}

// A party member who was in another world when the whistle was used sees
// its still-live mark when they come back. A keeper outside the party does
// not.
func TestPartyMemberArrivingSeesTheWhistle(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	cy := join(t, s, "Cy")
	wear(t, s, who[0], "captains_whistle")
	s.Handle(who[1], proto.Travel{To: proto.Workshop})
	s.Events(who[0])
	s.Events(who[1])
	s.Events(cy.who)

	at := s.at(who[0]).pos
	at[0] += 20
	s.Handle(who[0], proto.UseCharm{Keepsake: "captains_whistle", At: at})
	s.Events(who[0])
	s.Handle(who[1], proto.Travel{To: proto.Land})

	if got := events[proto.CharmUsed](s, who[1]); len(got) != 1 || got[0].At != at || got[0].Until <= s.now {
		t.Errorf("party member arriving heard %+v", got)
	}
	if got := events[proto.CharmUsed](s, cy.who); len(got) != 0 {
		t.Errorf("keeper outside the party heard %+v", got)
	}
}

// The Egg-Warmer mends friends near, slowly, not its wearer, and nobody in
// a fight.
func TestTheEggWarmerMendsFriendsOutsideAFight(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 3, Config{})
	ann, bo, cy := s.at(who[0]), s.at(who[1]), s.at(who[2])
	wear(t, s, who[0], "egg_warmer")
	s.Handle(who[0], proto.DungeonAct{Act: proto.DungeonGo, ID: s.tier().Dungeons[0].ID})
	r := s.runOf(ann)
	if r == nil {
		t.Fatal("no run")
	}
	near := ann.pos
	place := func() {
		ann.pos, bo.pos, cy.pos = near, near, [3]float64{near[0] + 20, near[1], near[2]}
		ann.health, bo.health, cy.health = 50, 50, 50
	}
	place()
	pass(s, 1.9) // the banner: no foes yet
	if ann.health != 50 || cy.health != 50 || bo.health <= 50 || bo.health > 54 {
		t.Errorf("health %d, %d, %d", ann.health, bo.health, cy.health)
	}
	r.foes = []*thing{{in: r.in, id: 999, health: 1, most: 1}}
	bo.health = 50
	s.now += 5
	s.tickCharms()
	if bo.health != 50 {
		t.Error("Bo was mended in a fight")
	}
	r.foes = nil
	s.now += 5
	s.tickCharms()
	if bo.health != 52 {
		t.Errorf("Bo has %d", bo.health)
	}
	got := events[proto.Mended](s, who[2])
	if len(got) == 0 || got[len(got)-1].By != who[0] || got[len(got)-1].Who != who[1] {
		t.Errorf("Cy sees %+v", got)
	}
}
