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
// tiles of three colours, a good share of them the lighter and the
// darker; some tiles are a cube longer, so the courses' ends are not one
// ruled line. A block of the roof that another lies on is whole, and no
// groove is cut where the wall under the roof would show. The roof's end
// over a gable shows the courses and has nothing cut from it.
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
		// Of the top's 64 cubes about one in a course's length is cut:
		// each tile has one groove under it, at the course's first row
		// or, under a long tile, at the next. The column x = 0 is the
		// riser's layer too.
		cut := 0
		for x := 1; x < detail.Cubes; x++ {
			for z := 0; z < detail.Cubes; z++ {
				m := out.Grid.At(x, 7, z)
				if m == detail.Empty {
					cut++
					if x+1 < detail.Cubes && out.Grid.At(x+1, 7, z) == detail.Empty {
						t.Errorf("%v: a groove is two cubes wide at %d, %d", b, x, z)
					}
				}
				seen[m] = true
			}
		}
		if want := 7 * detail.Cubes / tl.course; cut < want-detail.Cubes || cut > want+detail.Cubes {
			t.Errorf("%v: %d cubes of a block's top are cut, want about %d", b, cut, want)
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
		// The tiles' share: of 36 blocks' tops, between a quarter and a
		// half are not the roof's own colour, and some tiles are long.
		other, all, long := 0, 0, 0
		for z := 900; z < 906; z++ {
			for i := 0; i < 6; i++ {
				o := detail.NewBlock(900+i, 71+i, z)
				rooftile{}.Dress(detail.NewContext(w, 900+i, 71+i, z), o)
				for k := 0; k < detail.Cubes*detail.Cubes; k++ {
					switch m := o.Grid.At(k&7, 7, k>>3); m {
					case detail.Empty:
						if s := (900+i)*detail.Cubes + k&7; fmod(s, tl.course) == 1 {
							long++
						}
					case tl.light, tl.dark:
						other++
						all++
					default:
						all++
					}
				}
			}
		}
		if other*4 < all || other*2 > all {
			t.Errorf("%v: %d of %d cubes of tile are lighter or darker, want between a quarter and a half", b, other, all)
		}
		if long == 0 {
			t.Errorf("%v: no tile is longer than its course: the courses' ends are ruled lines", b)
		}
		// The end of the roof, over the gable at z = 900, faces north:
		// it is whole, with a dark line under each course.
		end := detail.NewBlock(903, 74, 900)
		rooftile{}.Dress(detail.NewContext(w, 903, 74, 900), end)
		lines := 0
		for y := 0; y < detail.Cubes-1; y++ {
			for x := 1; x < detail.Cubes-1; x++ {
				if end.Grid.At(x, y, 0) == detail.Empty {
					t.Fatalf("%v: the roof's end is cut at %d, %d", b, x, y)
				}
			}
			if end.Grid.At(3, y, 0) == tl.dark && end.Grid.At(4, y, 0) == tl.dark && end.Grid.At(5, y, 0) == tl.dark {
				lines++
			}
		}
		if lines < 1 {
			t.Errorf("%v: the roof's end shows no course", b)
		}
	}
}
