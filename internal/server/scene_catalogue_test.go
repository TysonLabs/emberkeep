package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/playtest/catalogue"
)

// Every scene of the catalogue starts on one server, one after the other, and
// a scene at a site has its creatures out.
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
		}
	}
}
