package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func withShapes(t *testing.T) {
	was, wasStarters := models, starters
	models, starters = figure.Shapes(), figure.StarterItems(false)
	t.Cleanup(func() { models, starters = was, wasStarters })
}

// Nothing shades a glow, so a large pale one is a blank patch by day and at
// night. A later weapon's pale glows have more than one tone.
func TestPaleGlowsKeepTheirDrawing(t *testing.T) {
	withShapes(t)
	const blankMost = 3 // voxels
	for _, f := range progress.AllBuilt() {
		if f < progress.Basics {
			continue
		}
		for _, level := range []int{1, 5, 10} {
			made, _ := madeFor(f, level)
			check := func(what string, side int) {
				t.Logf("%-14s %2d %-6s %d", f.ID(), level, what, side)
				if side > blankMost {
					t.Errorf("%s at level %d: a square of %d voxels of its %s is one pale glow", f.ID(), level, side, what)
				}
			}
			if made.main != nil {
				check("main", made.main.Blank())
			}
			if made.off != nil {
				check("off", made.off.Blank())
			}
			if made.worn != nil {
				for _, w := range made.worn.Worn {
					check(w.Name, w.Blank())
				}
			}
		}
	}
}
