package dress

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestPlasterKeepsARecipesRules(t *testing.T) { checkRecipe(t, world.Plaster) }

// Plaster is set back one small cube on each side of a wall that can be
// seen, and nowhere else: timber beside it stands proud, and a floor of
// it is walked on as before.
func TestPlasterIsSetBackOnAWallsSides(t *testing.T) {
	w := new(world.World)
	// A wall along x, one thick, between two timbers; and a floor.
	for x := 900; x < 905; x++ {
		for y := 70; y < 73; y++ {
			b := world.Plaster
			if x == 900 || x == 904 {
				b = world.Timber
			}
			w.Set(x, y, 900, b)
		}
	}
	out := detail.NewBlock(902, 71, 900)
	plaster{}.Dress(detail.NewContext(w, 902, 71, 900), out)
	for y := 0; y < detail.Cubes; y++ {
		for x := 0; x < detail.Cubes; x++ {
			if out.Grid.At(x, y, 0) != detail.Empty || out.Grid.At(x, y, 7) != detail.Empty {
				t.Fatalf("the wall's plaster is not set back at %d, %d", x, y)
			}
			for z := 1; z < 7; z++ {
				if m := out.Grid.At(x, y, z); m != detail.Plaster && m != detail.PlasterWorn {
					t.Fatalf("the wall's plaster has %v at %d, %d, %d", m.Def().Name, x, y, z)
				}
			}
		}
	}
	// Against the timber the plaster is whole in every layer but the two
	// faces: nothing is taken from a side that cannot be seen.
	side := detail.NewBlock(901, 71, 900)
	plaster{}.Dress(detail.NewContext(w, 901, 71, 900), side)
	if side.Grid.At(0, 4, 4) == detail.Empty {
		t.Error("plaster is set back against the timber beside it")
	}
	if len(out.Places()) != 0 {
		t.Errorf("plaster places %d pieces", len(out.Places()))
	}

	floor := new(world.World)
	for x := 899; x < 902; x++ {
		for z := 899; z < 902; z++ {
			floor.Set(x, 70, z, world.Plaster)
		}
	}
	f := detail.NewBlock(900, 70, 900)
	plaster{}.Dress(detail.NewContext(floor, 900, 70, 900), f)
	if f.Grid.Count() != detail.Cubes*detail.Cubes*detail.Cubes {
		t.Error("a floor of plaster is not full blocks: its top must stay where it is")
	}
}
