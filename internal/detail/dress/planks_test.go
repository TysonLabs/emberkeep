package dress

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Every recipe file has these two tests: the same every time, and a face
// budget.

func plankFloor() (*world.World, detail.Cell) {
	w := new(world.World)
	cell := detail.Cell{56, 4, 56}
	o := cell.Origin()
	for z := 0; z < detail.CellSize; z++ {
		for x := 0; x < detail.CellSize; x++ {
			w.Set(o[0]+x, o[1], o[2]+z, world.Planks)
		}
	}
	return w, cell
}

func TestPlanksAreTheSameEveryTime(t *testing.T) {
	w, cell := plankFloor()
	in := detail.Inputs{Set: detail.NewSet(nil)}
	a, b := detail.Build(w, in, cell, detail.Full), detail.Build(w, in, cell, detail.Full)
	if a.Blocks != detail.CellSize*detail.CellSize {
		t.Fatalf("%d blocks dressed, want the whole floor", a.Blocks)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("two builds of the same floor differ")
	}
}

// Planks stay a full block (what you see is what you bump into), in two
// browns, and no block costs more than its outside: 6 sides of 8 x 8.
func TestPlanksStayFullAndInBudget(t *testing.T) {
	w, cell := plankFloor()
	o := cell.Origin()
	seen := map[detail.Material]bool{}
	for z := 0; z < detail.CellSize; z++ {
		for x := 0; x < detail.CellSize; x++ {
			out := detail.NewBlock(o[0]+x, o[1], o[2]+z)
			planks{}.Dress(detail.NewContext(w, o[0]+x, o[1], o[2]+z), out)
			if out.Grid.Count() != detail.Cubes*detail.Cubes*detail.Cubes {
				t.Fatalf("the planks at %d, %d are not a full block", x, z)
			}
			seen[out.Grid.At(0, 0, 0)] = true
			if len(out.Places()) != 0 {
				t.Fatalf("planks place %d pieces", len(out.Places()))
			}
		}
	}
	if !seen[detail.Plank] || !seen[detail.PlankDark] || len(seen) != 2 {
		t.Errorf("the boards' materials: %v, want plank and plank_dark", seen)
	}
	in := detail.Inputs{Set: detail.NewSet(nil)}
	m := detail.Build(w, in, cell, detail.Full)
	if most := m.Blocks * 6 * detail.Cubes * detail.Cubes; m.Quads() > most {
		t.Errorf("%d quads for %d blocks: over the budget of %d", m.Quads(), m.Blocks, most)
	}
}
