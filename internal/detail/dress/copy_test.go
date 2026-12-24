package dress

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// TestACopyIsDressedAsTheKeep holds that a quest's set piece, which is a copy
// of a corner of the Keep, has the very detail of that corner (#468): the same
// recipes, the same small cubes and the same pieces, block by block.
func TestACopyIsDressedAsTheKeep(t *testing.T) {
	w, in, plan := stampedKeep(t)
	size := [3]int{80, 48, 80} // data/quests/scenes/weed_garden.json
	from := [3]int{keepMid - 200, plan.Base() - 8, keepMid - 30}
	c := new(world.World)
	for x := range size[0] {
		for y := range size[1] {
			for z := range size[2] {
				c.CopyCell([3]int{x, y, z}, w, [3]int{from[0] + x, from[1] + y, from[2] + z}, 0, world.NoMirror)
			}
		}
	}
	set := detail.NewSetCopy(detail.RealmLand, keepSite(plan), from)
	names := map[string]int{}
	pieces := 0
	// A block at the copy's edge has other neighbours than in the Keep.
	const edge = 2
	for x := edge; x < size[0]-edge; x++ {
		for y := edge; y < size[1]-edge; y++ {
			for z := edge; z < size[2]-edge; z++ {
				ox, oy, oz := from[0]+x, from[1]+y, from[2]+z
				want, wc := in.Set.For(w, ox, oy, oz)
				got, gc := set.For(c, x, y, z)
				if (want == nil) != (got == nil) || want != nil && want.Name() != got.Name() {
					t.Fatalf("block %d,%d,%d: %v in the copy, %v in the Keep", x, y, z, got, want)
				}
				if want == nil {
					continue
				}
				a, b := detail.NewBlock(ox, oy, oz), detail.NewBlock(x, y, z)
				want.Dress(wc, a)
				got.Dress(gc, b)
				if a.Grid != b.Grid {
					t.Fatalf("block %d,%d,%d (%s) has other cubes in the copy", x, y, z, want.Name())
				}
				moved := append([]detail.Placement(nil), b.Places()...)
				for i := range moved {
					for k := range 3 {
						moved[i].At[k] += int32(from[k] * detail.Voxels)
					}
				}
				if len(moved) != len(a.Places()) || len(moved) > 0 && !reflect.DeepEqual(moved, a.Places()) {
					t.Fatalf("block %d,%d,%d (%s) has other pieces in the copy", x, y, z, want.Name())
				}
				names[want.Name()]++
				pieces += len(moved)
			}
		}
	}
	if names["house"] == 0 || names["roads"]+names["hearthyard"] == 0 || pieces == 0 {
		t.Errorf("the corner has hardly any detail: %v, %d pieces", names, pieces)
	}
}
