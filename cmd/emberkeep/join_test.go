package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Where the detail of the world's places and what players build meet (#459).

// TestNothingGrowsThroughASmallThing: a tuft or a flower does not stand in
// the column of a small thing a player put on the grass.
func TestNothingGrowsThroughASmallThing(t *testing.T) {
	w := new(world.World)
	w.Set(40, 60, 40, world.Grass)
	if _, _, ok := ground(w, 40, 40); !ok {
		t.Fatal("nothing can grow on open grass")
	}
	w.AddFitting(40, 61, 40, hungLamp)
	if _, _, ok := ground(w, 40, 40); ok {
		t.Error("grass grows through a small thing")
	}
}

// TestUltraReachesWhatPlayersBuild: as far as Ultra draws the world's own
// detail, it draws every small cube of a mixed block and every voxel of a
// small thing.
func TestUltraReachesWhatPlayersBuild(t *testing.T) {
	const far = 190
	f := newDetailFixture(t, detail.Ultra)
	if got := f.s.cubesReach(); got < far {
		t.Errorf("every small cube is drawn to %g blocks, want %d", got, far)
	}
	dc := &detailCell{fits: new(cellFits)}
	if l := f.v.fitLevel(dc, far); l != detail.Full {
		t.Errorf("a small thing %d blocks away is %v, want full", far, l)
	}
}
