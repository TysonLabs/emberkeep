package dress

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTimberKeepsARecipesRules(t *testing.T) { checkRecipe(t, world.Timber) }

// Timber stays a full block, in two browns; its grain runs up a post and
// along a beam, and on from block to block.
func TestTimberIsFullAndItsGrainFollowsIt(t *testing.T) {
	w := new(world.World)
	// A post, x 900, and a beam along x at its top.
	for y := 70; y < 76; y++ {
		w.Set(900, y, 900, world.Timber)
	}
	for x := 901; x < 907; x++ {
		w.Set(x, 75, 900, world.Timber)
	}
	seen := map[detail.Material]bool{}
	dress := func(x, y, z int) *detail.Block {
		c := detail.NewContext(w, x, y, z)
		out := detail.NewBlock(x, y, z)
		timber{}.Dress(c, out)
		if out.Grid.Count() != detail.Cubes*detail.Cubes*detail.Cubes {
			t.Fatalf("the timber at %d, %d, %d is not a full block", x, y, z)
		}
		if len(out.Places()) != 0 {
			t.Fatalf("timber places %d pieces", len(out.Places()))
		}
		for i := 0; i < detail.Cubes*detail.Cubes*detail.Cubes; i++ {
			seen[out.Grid.At(i&7, i>>3&7, i>>6)] = true
		}
		return out
	}
	if g := timberGrain(detail.NewContext(w, 900, 72, 900)); g != 1 {
		t.Errorf("a post's grain runs along axis %d, want 1 (up)", g)
	}
	if g := timberGrain(detail.NewContext(w, 903, 75, 900)); g != 0 {
		t.Errorf("a beam's grain runs along axis %d, want 0 (east)", g)
	}
	// Up the post every level of a block is the same, and the next block
	// goes on as this one ends.
	a, b := dress(900, 72, 900), dress(900, 73, 900)
	for z := 0; z < detail.Cubes; z++ {
		for x := 0; x < detail.Cubes; x++ {
			for y := 1; y < detail.Cubes; y++ {
				if a.Grid.At(x, y, z) != a.Grid.At(x, 0, z) {
					t.Fatalf("the post's grain changes up the block at %d, %d", x, z)
				}
			}
			if a.Grid.At(x, 7, z) != b.Grid.At(x, 0, z) {
				t.Fatalf("the post's grain does not run on into the block over it at %d, %d", x, z)
			}
		}
	}
	for x := 901; x < 907; x++ {
		dress(x, 75, 900)
	}
	// The post is of timber whose fine grain runs up, the beam of timber
	// whose fine grain runs east.
	if !seen[detail.Timber] || !seen[detail.TimberEast] || !seen[detail.TimberDark] || len(seen) != 3 {
		t.Errorf("timber's materials: %v, want timber, timber_east and timber_dark", seen)
	}
	if m := dress(900, 72, 900).Grid.At(0, 0, 0); m != detail.Timber && m != detail.TimberDark {
		t.Errorf("a post is of %s, want timber", m.Def().Name)
	}
	if m := dress(903, 75, 900).Grid.At(0, 0, 0); m != detail.TimberEast && m != detail.TimberDark {
		t.Errorf("a beam along east is of %s, want timber_east", m.Def().Name)
	}
}
