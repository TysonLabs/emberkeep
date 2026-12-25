package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/playtest/catalogue"
)

// Every scene of the catalogue starts on one server, one after the other, and
// a scene at a site has a creature out that winds up an attack on a keeper who
// walks to it.
func TestEverySceneOfTheCatalogueStarts(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	all, err := catalogue.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range all {
		scene := e.Scene.Clone()
		if err := s.ApplyScene(p.number, scene); err != nil {
			t.Errorf("%s: %v", scene.ID, err)
			continue
		}
		if p.char.Level != scene.Level {
			t.Errorf("%s: level %d, want %d", scene.ID, p.char.Level, scene.Level)
		}
		if len(scene.Weapons) > 0 && p.char.Hand.ID() != scene.Weapons[0].ID {
			t.Errorf("%s: %s in hand, want %s", scene.ID, p.char.Hand.ID(), scene.Weapons[0].ID)
		}
		if at := scene.Place; at == nil || at.Site == "" || scene.NoCreatures {
			continue
		}
		if _, out := sceneOut(t, s, scene); len(out) == 0 {
			t.Errorf("%s: no creature is out", scene.ID)
		} else if !attacksWhoWalksUp(s, p, out) {
			t.Errorf("%s: no creature attacks a keeper who walks to it", scene.ID)
		}
	}
}

// attacksWhoWalksUp walks a keeper to the nearest of some creatures, for half
// a minute at most, and says whether one of them winds up an attack.
func attacksWhoWalksUp(s *Server, p *player, out []*thing) bool {
	k := &simKeeper{p: p, who: p.number}
	for until := s.now + 30; s.now < until; {
		foe := nearestThing(out, p.pos)
		if flat(foe.pos, p.pos) > foe.girth+physics.HalfWidth+0.5 {
			walkToward(s, k, foe.pos, foe)
		}
		s.Tick(simStep)
		for _, t := range out {
			if t.brain.winding() {
				return true
			}
		}
	}
	return false
}
