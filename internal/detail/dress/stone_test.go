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
// blocks, have its joints, and be the plain block at 12 cm, where its
// joints cannot be seen and its tile shows more.
func TestStoneIsCheapFullAndPlainFromAfar(t *testing.T) {
	for _, b := range []world.BlockID{world.KeepStone, world.KeepStoneDark, world.KeepStonePale} {
		w, cell := wallCorner(b)
		in := detail.Inputs{Set: detail.NewSet(nil)}
		fine, coarse := detail.Build(w, in, cell, detail.Fine), detail.Build(w, in, cell, detail.Coarse)
		if n := joined(fine.Shell); 2*n > detail.ShellBudget[detail.Fine]*fine.Faces {
			t.Errorf("%v: %d quads joined for %d sides at 6 cm: stone must stay under half the budget", b, n, fine.Faces)
		}
		if coarse.Blocks != 0 || coarse.Quads() != 0 {
			t.Errorf("%v at 12 cm: %d blocks dressed in %d quads, want the plain block and none", b, coarse.Blocks, coarse.Quads())
		}
		k := stoneTones(b)
		o := cell.Origin()
		mortar := 0
		for a := 0; a < detail.CellSize; a++ {
			out := detail.NewBlock(o[0]+a, o[1]+4, o[2]+8)
			stone{}.Dress(detail.NewContext(w, o[0]+a, o[1]+4, o[2]+8), out)
			if out.Grid.Count() != detail.Cubes*detail.Cubes*detail.Cubes {
				t.Fatalf("%v: the stone at %d along the wall is not a full block", b, a)
			}
			for i := 0; i < detail.Cubes*detail.Cubes; i++ {
				if out.Grid.At(i&7, i>>3, 0) == k.mortar {
					mortar++
				}
			}
		}
		if mortar == 0 {
			t.Errorf("%v: the wall has no mortar joint", b)
		}
		// A wall of detail has the colour of its tile, within a little:
		// it does not change where detail ends.
		tile := detail.BaseOf(b).Def().RGB
		for i, c := range k.body.Def().RGB {
			if d := int(c) - int(tile[i]); d < 0 || d > 12 {
				t.Errorf("%v: the stone's colour %v is not a little lighter than its tile's %v", b, k.body.Def().RGB, tile)
				break
			}
		}
	}
}

// A top of stone that can be seen is paved: setts in rows with joints
// between them, in three shades, on one grid over the whole floor, and
// the block stays full so it is walked on as before. A top with a block
// on it is not paved.
func TestAStoneTopIsPaved(t *testing.T) {
	for _, b := range []world.BlockID{world.KeepStone, world.KeepStoneDark, world.KeepStonePale} {
		w := new(world.World)
		cell := detail.Cell{56, 4, 56}
		o := cell.Origin()
		for x := -1; x <= detail.CellSize; x++ {
			for z := -1; z <= detail.CellSize; z++ {
				w.Set(o[0]+x, o[1]+3, o[2]+z, b)
			}
		}
		w.Set(o[0]+2, o[1]+4, o[2]+2, b) // a block stands on the floor
		k := stoneTones(b)
		seen := map[detail.Material]int{}
		top := func(x, z int) *detail.Block {
			out := detail.NewBlock(o[0]+x, o[1]+3, o[2]+z)
			stone{}.Dress(detail.NewContext(w, o[0]+x, o[1]+3, o[2]+z), out)
			if out.Grid.Count() != detail.Cubes*detail.Cubes*detail.Cubes {
				t.Fatalf("%v: the paving at %d, %d is not a full block", b, x, z)
			}
			return out
		}
		for x := 4; x < 12; x++ {
			for z := 4; z < 12; z++ {
				out := top(x, z)
				for i := 0; i < detail.Cubes*detail.Cubes; i++ {
					seen[out.Grid.At(i&7, 7, i>>3)]++
					if out.Grid.At(i&7, 6, i>>3) != k.body {
						t.Fatalf("%v: the paving is more than one small cube deep", b)
					}
				}
			}
		}
		all := 64 * detail.Cubes * detail.Cubes
		if j := seen[k.mortar]; j*100 < all*20 || j*100 > all*35 {
			t.Errorf("%v: %d of %d cubes of the paving are joints, want between a fifth and a third", b, j, all)
		}
		for _, m := range []detail.Material{k.body, k.warm, k.cool} {
			if seen[m]*100 < all*8 {
				t.Errorf("%v: only %d of %d cubes of the paving are %s: want setts of three shades", b, seen[m], all, m.Def().Name)
			}
		}
		// The joint along a row runs on from block to block.
		a, next := top(5, 5), top(6, 5)
		for z := 0; z < detail.Cubes; z++ {
			if (a.Grid.At(3, 7, z) == k.mortar && a.Grid.At(4, 7, z) == k.mortar) != (next.Grid.At(3, 7, z) == k.mortar && next.Grid.At(4, 7, z) == k.mortar) {
				t.Fatalf("%v: the paving's rows do not run on into the next block at %d", b, z)
			}
		}
		under := top(2, 2)
		for i := 0; i < detail.Cubes*detail.Cubes; i++ {
			if under.Grid.At(i&7, 7, i>>3) != k.body {
				t.Fatalf("%v: a top with a block on it is paved", b)
			}
		}
		// And it is in the budget.
		m := detail.Build(w, detail.Inputs{Set: detail.NewSet(nil)}, cell, detail.Fine)
		n := joined(m.Shell)
		t.Logf("%v: a floor of %d sides is %d quads joined (%.2f a side)", b, m.Faces, n, float64(n)/float64(m.Faces))
		if n > detail.ShellBudget[detail.Fine]*m.Faces {
			t.Errorf("%v: a paved floor is %d quads for %d sides: over the budget of %d a side", b, n, m.Faces, detail.ShellBudget[detail.Fine])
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
