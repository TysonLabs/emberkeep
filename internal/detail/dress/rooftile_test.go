package dress

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestRoofTileKeepsARecipesRules(t *testing.T) { checkRecipe(t, world.RoofTile) }
func TestSlateKeepsARecipesRules(t *testing.T)    { checkRecipe(t, world.Slate) }

// A stepped roof has its tiles laid in courses across the slope: grooves
// that run along the ridge, on the top of each step and up its riser, and
// tiles of three colours. A block of the roof that another lies on is
// whole, and no groove is cut where the wall under the roof would show.
func TestARoofIsLaidInCourses(t *testing.T) {
	for _, b := range []world.BlockID{world.RoofTile, world.Slate} {
		w := new(world.World)
		// A roof that climbs east, one block up for each block along, two
		// blocks thick, with plaster under it; its ridge runs north to
		// south.
		for i := 0; i < 6; i++ {
			for z := 900; z < 906; z++ {
				w.Set(900+i, 70+i, z, b)
				w.Set(900+i, 71+i, z, b)
				w.Set(900+i, 69+i, z, world.Plaster)
			}
		}
		c := detail.NewContext(w, 903, 74, 902)
		if a := rooftileSlope(c); a != 0 {
			t.Fatalf("%v: the roof climbs along axis %d, want 0 (east)", b, a)
		}
		out := detail.NewBlock(903, 74, 902)
		rooftile{}.Dress(c, out)
		tl := rooftileTilingOf(b)
		seen := map[detail.Material]bool{}
		grooves := 0
		for x := 0; x < detail.Cubes; x++ {
			empty := 0
			for z := 0; z < detail.Cubes; z++ {
				m := out.Grid.At(x, 7, z)
				if m == detail.Empty {
					empty++
				}
				seen[m] = true
			}
			// The column x = 0 is the riser's layer too.
			if x > 0 && empty != 0 && empty != detail.Cubes {
				t.Errorf("%v: the top's row %d is cut in %d of 8 cubes: a groove runs the whole way along the ridge", b, x, empty)
			}
			if empty == detail.Cubes {
				grooves++
			}
		}
		if want := detail.Cubes / tl.course; grooves < want-1 || grooves > want+1 {
			t.Errorf("%v: %d grooves on a block's top, want about %d", b, grooves, want)
		}
		// Under the top layer and behind the riser the block is whole.
		for i := 0; i < detail.Cubes*detail.Cubes*detail.Cubes; i++ {
			x, y, z := i&7, i>>3&7, i>>6
			if x > 0 && y < 7 && out.Grid.At(x, y, z) == detail.Empty {
				t.Fatalf("%v: the roof has lost the cube %d, %d, %d inside it", b, x, y, z)
			}
		}
		// The lower block of the two has roof on it: nothing is cut from
		// its top, and the lowest row of its riser stands on plaster and
		// is not cut either.
		under := detail.NewBlock(903, 73, 902)
		rooftile{}.Dress(detail.NewContext(w, 903, 73, 902), under)
		for i := 0; i < detail.Cubes*detail.Cubes; i++ {
			if under.Grid.At(i&7, 7, i>>3) == detail.Empty && i&7 > 0 {
				t.Fatalf("%v: a block under another has a groove in its top", b)
			}
			if under.Grid.At(0, 0, i>>3) == detail.Empty {
				t.Fatalf("%v: the riser's lowest row is cut, over plaster: the wall would show", b)
			}
		}
		// Many blocks along the ridge show all three colours.
		for z := 900; z < 906; z++ {
			for i := 0; i < 6; i++ {
				o := detail.NewBlock(900+i, 71+i, z)
				rooftile{}.Dress(detail.NewContext(w, 900+i, 71+i, z), o)
				for k := 0; k < detail.Cubes*detail.Cubes; k++ {
					seen[o.Grid.At(k&7, 7, k>>3)] = true
				}
			}
		}
		for _, m := range []detail.Material{tl.body, tl.light, tl.dark} {
			if !seen[m] {
				t.Errorf("%v: no tile of %s on the roof", b, m.Def().Name)
			}
		}
	}
}
