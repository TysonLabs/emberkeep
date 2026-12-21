package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The deep rock is chunks of Stone alone (#368). A chunk of it with rock
// on every side has nothing to draw, and is not looked at block by block.

// rock fills a box of chunks with Stone, each stored as Stone alone.
func rock(w *world.World, cx0, cy0, cz0, cx1, cy1, cz1 int) {
	for cx := cx0; cx < cx1; cx++ {
		for cy := cy0; cy < cy1; cy++ {
			for cz := cz0; cz < cz1; cz++ {
				w.FillChunk(cx, cy, cz, world.Stone)
			}
		}
	}
}

func TestABuriedChunkHasNoFaces(t *testing.T) {
	for _, build := range []struct {
		name string
		b    Builder
	}{{"blocky", Build}, {"lit", BuildLit}} {
		w := new(world.World)
		rock(w, 4, 0, 4, 7, 3, 7)
		// The middle chunk has rock on all six sides.
		if !buried(w, 5, 1, 5) {
			t.Fatalf("%s: the middle of the rock is not buried", build.name)
		}
		if m := build.b(w, 5, 1, 5); faces(&m.Opaque) != 0 || faces(&m.Water) != 0 {
			t.Errorf("%s: a buried chunk has faces", build.name)
		}
		// At the bottom of the world the floor is not drawn either.
		if m := build.b(w, 5, 0, 5); !buried(w, 5, 0, 5) || faces(&m.Opaque) != 0 {
			t.Errorf("%s: a chunk of rock on the world's floor has faces", build.name)
		}
		// The top of the rock is open sky: its top faces are drawn.
		if m := build.b(w, 5, 2, 5); buried(w, 5, 2, 5) || faces(&m.Opaque) == 0 {
			t.Errorf("%s: the top of the rock has no faces", build.name)
		}
		// A hole in a neighbour shows the chunk's side.
		w.Set(5*32+16, 32+16, 6*32, world.Air)
		if m := build.b(w, 5, 1, 5); buried(w, 5, 1, 5) || faces(&m.Opaque) != 1 {
			t.Errorf("%s: a chunk beside a hole has %d faces, want 1", build.name, faces(&m.Opaque))
		}
		// So does a chipped block in a neighbour.
		w.Set(5*32+16, 32+16, 6*32, world.Stone)
		w.Carve(5*32+16, 32+16, 6*32, func(sx, sy, sz int) bool { return sy > 3 })
		if buried(w, 5, 1, 5) {
			t.Errorf("%s: a chunk beside a chipped block is buried", build.name)
		}
	}
}

// The side of the rock that faces a column of chunks with nothing at all
// in it is the foot of the land, seen only from outside the world, like
// the world's outer walls: it is not drawn. A side that faces air above
// land is.
func TestTheFootOfTheLandIsNotDrawn(t *testing.T) {
	w := new(world.World)
	rock(w, 4, 0, 4, 7, 3, 7)
	// Column (7, 5) is empty: (6, 1, 5) has nothing to draw.
	if m := BuildLit(w, 6, 1, 5); !buried(w, 6, 1, 5) || faces(&m.Opaque) != 0 {
		t.Errorf("the rock's side towards an empty column has %d faces", faces(&m.Opaque))
	}
	// With a block high up in that column, the side is drawn.
	w.Set(7*32+3, 300, 5*32+3, world.Stone)
	if m := BuildLit(w, 6, 1, 5); buried(w, 6, 1, 5) || faces(&m.Opaque) == 0 {
		t.Error("the rock's side towards air above land is not drawn")
	}
	// A chunk of the rock that is not all Stone is never skipped.
	w2 := new(world.World)
	rock(w2, 4, 0, 4, 7, 3, 7)
	w2.Set(6*32+31, 40, 5*32+3, world.Dirt)
	if m := BuildLit(w2, 6, 1, 5); buried(w2, 6, 1, 5) || faces(&m.Opaque) == 0 {
		t.Error("a chunk of two blocks at the land's foot has no faces")
	}
}
