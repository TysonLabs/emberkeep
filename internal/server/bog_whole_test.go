package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// wholeBog is a server whose land has the bog on two hexagons, as the
// generator lays it out, with the game's own tuning and creatures (#567).
func wholeBog(t *testing.T) *Server {
	t.Helper()
	s := oldServer(t, 1) // a new world has the other zones' sites too (#549)
	s.day = daytime.Built().Phase(12)
	s.land = s.land.WithBog(hexgrid.Hex{Q: 2, R: 2}, hexgrid.Hex{Q: 3, R: 1})
	s.world = s.land.Generate()
	s.makePockets()
	if s.packs == nil || len(s.packs.pockets) != len(s.land.Bog().Sites) {
		t.Fatal("not every site of the bog was placed")
	}
	return s
}

// Every site of the generated bog has ground for its creatures: 5 to 10
// Barf Blobs and 1 or 2 mages, a bear, or the hound in its arena.
func TestEverySiteOfTheBogIsFilled(t *testing.T) {
	t.Parallel()
	s := wholeBog(t)
	ann := join(t, s, "Ann")
	for _, pk := range s.packs.pockets {
		stepTo(s, ann, offEdge(s, pk, 500))
		pass(s, s.packs.pockets[0].zone.tune.SleepAfter+0.2)
		stepTo(s, ann, offEdge(s, pk, s.packs.pockets[0].zone.tune.WakeReach-2))
		pass(s, 0.2)
		n := map[string]int{}
		for _, sl := range pk.slots {
			if sl.thing != nil {
				n[sl.kindID]++
			}
		}
		ok := false
		switch pk.Role {
		case encounter.Pocket:
			ok = n["barf_blob"] >= 5 && n["barf_blob"] <= 10 && n["bog_goblin_mage"] >= 1 && n["bog_goblin_mage"] <= 2
		case encounter.Roam:
			ok = n["swamp_bear"] == 1
		case encounter.Arena:
			ok = n["barf_hound"] == 1
		}
		if !ok {
			t.Errorf("%s has %v", pk.ID, n)
		}
	}
}

// A cleared site comes back while a keeper is in the middle of any other
// one: the sites are far enough apart for the game's reaches.
func TestASiteComesBackWhileAKeeperIsAtTheNextOne(t *testing.T) {
	t.Parallel()
	s := wholeBog(t)
	for _, pk := range s.packs.pockets {
		for _, other := range s.packs.pockets {
			if away := pk.away([3]float64{other.X, other.y, other.Z}); other != pk && away <= s.packs.pockets[0].zone.tune.ClearReach {
				t.Errorf("a keeper in the middle of %s is %.0f blocks from %s, in its clear reach", other.ID, away, pk.ID)
			}
		}
	}
	ann := join(t, s, "Ann")
	pk, next := s.packs.pockets[1], s.packs.pockets[2]
	approach(t, s, ann, pk)
	clearOut(s, pk)
	pass(s, 0.1)
	if !pk.cleared {
		t.Fatal("the site is not cleared")
	}
	stepTo(s, ann, [3]float64{next.X, next.y, next.Z})
	for range int(s.packs.pockets[0].zone.tune.Respawn[1]) + 1 {
		s.at(ann.who).health = 1e6
		pass(s, 1)
	}
	if pk.cleared {
		t.Error("the site did not come back with a keeper at the next one")
	}
}

// A pack that healed starts a new fight with its ordinary attack, as any
// creature does: it does not remember the attack of the fight before.
func TestAHealedPackOpensWithItsAttack(t *testing.T) {
	t.Parallel()
	s := wholeBog(t)
	pk := s.packs.pockets[1]
	ann := join(t, s, "Ann")
	s.at(ann.who).safeUntil = math.Inf(1)
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, 0))
	foe := first(pk)
	s.alarm(s.at(ann.who), foe)
	pass(s, 0.1)
	foe.brain.attacked = true
	stepTo(s, ann, offEdge(s, pk, s.packs.pockets[0].zone.tune.ClearReach-2))
	pass(s, pk.zone.tune.Aggro.Sight+pk.zone.tune.HealAfter+20) // and the way home
	if pk.fought || first(pk) != foe {
		t.Fatal("the pack did not heal and stay")
	}
	if b := foe.brain; b.pickSpecial(manners[foe.kind], 1, s.now) != nil {
		t.Error("a healed creature opens the new fight with its special")
	}
}
