package dress

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestKeepStoneKeepsARecipesRules(t *testing.T)     { checkRecipe(t, world.KeepStone) }
func TestKeepStoneDarkKeepsARecipesRules(t *testing.T) { checkRecipe(t, world.KeepStoneDark) }
func TestKeepStonePaleKeepsARecipesRules(t *testing.T) { checkRecipe(t, world.KeepStonePale) }
func TestLitWindowKeepsARecipesRules(t *testing.T)     { checkRecipe(t, world.LitWindow) }

// Stone is the Keep's walls and towers, nearly all there is to dress: it
// must cost far less than the budget (docs/detail.md, rule 8), stay full
// blocks, and be one flat colour at 12 cm.
func TestStoneIsCheapFullAndFlatFromAfar(t *testing.T) {
	for _, b := range []world.BlockID{world.KeepStone, world.KeepStoneDark, world.KeepStonePale} {
		w, cell := wallCorner(b)
		in := detail.Inputs{Set: detail.NewSet(nil)}
		fine, coarse := detail.Build(w, in, cell, detail.Fine), detail.Build(w, in, cell, detail.Coarse)
		if n := joined(fine.Shell); 2*n > detail.ShellBudget[detail.Fine]*fine.Faces {
			t.Errorf("%v: %d quads joined for %d sides at 6 cm: stone must stay under half the budget", b, n, fine.Faces)
		}
		body, _, _ := stoneTones(b)
		for _, q := range coarse.Shell {
			if q.Mat != body {
				t.Fatalf("%v at 12 cm has a face of %s: want one flat %s", b, q.Mat.Def().Name, body.Def().Name)
			}
		}
		o := cell.Origin()
		mortar := 0
		for a := 0; a < detail.CellSize; a++ {
			out := detail.NewBlock(o[0]+a, o[1]+4, o[2]+8)
			stone{}.Dress(detail.NewContext(w, o[0]+a, o[1]+4, o[2]+8), out)
			if out.Grid.Count() != detail.Cubes*detail.Cubes*detail.Cubes {
				t.Fatalf("%v: the stone at %d along the wall is not a full block", b, a)
			}
			for i := 0; i < detail.Cubes*detail.Cubes; i++ {
				if out.Grid.At(i&7, i>>3, 0) == detail.Mortar {
					mortar++
				}
			}
		}
		if mortar == 0 {
			t.Errorf("%v: the wall has no mortar joint", b)
		}
	}
}

// A lit window in a wall has a dark frame against the wall, and its lit
// glass set back on both sides of the wall.
func TestALitWindowIsFramedAndSetBack(t *testing.T) {
	w := new(world.World)
	for x := 899; x < 902; x++ {
		for y := 69; y < 73; y++ {
			w.Set(x, y, 900, world.Plaster)
		}
	}
	w.Set(900, 70, 900, world.LitWindow)
	w.Set(900, 71, 900, world.LitWindow)
	out := detail.NewBlock(900, 70, 900)
	stone{}.Dress(detail.NewContext(w, 900, 70, 900), out)
	g := &out.Grid
	for z := 0; z < detail.Cubes; z++ {
		for i := 0; i < detail.Cubes; i++ {
			if g.At(0, i, z) != detail.TimberDark || g.At(7, i, z) != detail.TimberDark || g.At(i, 0, z) != detail.TimberDark {
				t.Fatalf("the window's frame is not whole against the wall, at depth %d", z)
			}
		}
		// The window goes on into the block over it: no frame between.
		if g.At(3, 7, z) == detail.TimberDark {
			t.Fatal("the window has a frame between its two blocks")
		}
	}
	for y := 1; y < detail.Cubes; y++ {
		for x := 1; x < 7; x++ {
			if g.At(x, y, 0) != detail.Empty || g.At(x, y, 7) != detail.Empty {
				t.Fatalf("the glass is not set back at %d, %d", x, y)
			}
			if m := g.At(x, y, 1); m != detail.GlassLit || !m.Def().Glow {
				t.Fatalf("behind the gap at %d, %d is %s, want lit glass that glows", x, y, m.Def().Name)
			}
		}
	}
}
