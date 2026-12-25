package worldgen

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The game's own land is never dressed, and the look of a picture changes
// only the players' hexagons, never where a keeper stands or the hearth.
func TestHomesAreDressedForPicturesOnly(t *testing.T) {
	t.Parallel()
	plain := New(testSeed, 1)
	if plain.homes {
		t.Fatal("a new land has its homes dressed")
	}
	dressed := plain
	dressed.homes = true
	a, b := plain.Generate(), dressed.Generate()
	g := plain.Grid()
	home := hexgrid.Old.Place(1)
	seen := map[world.BlockID]int{}
	x0, z0, x1, z1 := bounds(g, plain.Hexes())
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			for y := Lift; y < max(a.Ceiling(x, z), b.Ceiling(x, z)); y++ {
				was, is := a.At(x, y, z), b.At(x, y, z)
				if was == is {
					continue
				}
				if h := g.At(float64(x)+0.5, float64(z)+0.5); h != home {
					t.Fatalf("%v at %d,%d,%d is %v and was %v", h, x, y, z, is, was)
				}
				if was.Solid() != is.Solid() && was != world.Air {
					t.Fatalf("the ground at %d,%d,%d went from %v to %v", x, y, z, was, is)
				}
				seen[is]++
			}
		}
	}
	for _, want := range []world.BlockID{world.Flagstone, world.KeepStonePale, world.Leaves, world.Timber, world.Lantern} {
		if seen[want] < 4 {
			t.Errorf("%d of %v", seen[want], want)
		}
	}
	cx, cz := g.Centre(home)
	if y := plain.Ground(int(cx), int(cz)); b.At(int(cx), y, int(cz)) != world.Embers {
		t.Error("the hearth is gone")
	}
}
