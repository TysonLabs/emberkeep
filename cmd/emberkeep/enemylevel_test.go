package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A creature's level is kept from its Thing and shown by its bar as
// "Lv 9", in danger red above the keeper's level (#367 part 2).
func TestAnEnemyShowsItsLevel(t *testing.T) {
	g := fighter()
	g.sees(proto.Thing{ID: 3, Kind: proto.Brambleback, Pos: [3]float64{1, 2, 3}, Health: 40, Most: 40, Level: 7})
	if got := g.things[3]; got == nil || got.level != 7 {
		t.Fatalf("seen %+v", got)
	}
	g.sees(proto.Thing{ID: 4, Kind: proto.Brambleback, Pos: [3]float64{1, 2, 3}, Health: 40, Most: 40, Level: 99})
	if got := g.things[4]; got == nil || got.level != 10 {
		t.Errorf("a level past the cap is kept as %+v", got)
	}
	for _, c := range []struct {
		level, keeper int
		words         string
		danger        bool
	}{{0, 1, "", false}, {3, 3, "Lv 3", false}, {3, 5, "Lv 3", false}, {9, 4, "Lv 9", true}} {
		words, ink := levelWords(c.level, c.keeper)
		if words != c.words || (ink == ui.Danger) != c.danger {
			t.Errorf("level %d for keeper %d: %q in %v", c.level, c.keeper, words, ink)
		}
	}
}
