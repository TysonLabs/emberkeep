package build

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func fill(w *world.World, x0, y0, z0, x1, y1, z1 int, b world.BlockID) {
	for y := y0; y < y1; y++ {
		for z := z0; z < z1; z++ {
			for x := x0; x < x1; x++ {
				w.Set(x, y, z, b)
			}
		}
	}
}

func count(w *world.World, x0, y0, z0, x1, y1, z1 int, b world.BlockID) int {
	n := 0
	for y := y0; y < y1; y++ {
		for z := z0; z < z1; z++ {
			for x := x0; x < x1; x++ {
				if w.At(x, y, z) == b {
					n++
				}
			}
		}
	}
	return n
}

func TestGroupLinesUpOnAGrid(t *testing.T) {
	for _, c := range []struct {
		cell [3]int
		size int
		want [3]int
	}{
		{[3]int{10, 11, 12}, 1, [3]int{10, 11, 12}},
		{[3]int{10, 11, 12}, 2, [3]int{10, 10, 12}},
		{[3]int{11, 11, 13}, 2, [3]int{10, 10, 12}},
		{[3]int{7, 8, 9}, 4, [3]int{4, 8, 8}},
		{[3]int{-1, -2, -3}, 2, [3]int{-2, -2, -4}},
		{[3]int{10, 11, 12}, 0, [3]int{10, 11, 12}},  // a bad size counts as 1
		{[3]int{10, 11, 12}, 99, [3]int{10, 11, 12}}, // and so does one too large
	} {
		if got := Group(c.cell, c.size); got != c.want {
			t.Errorf("Group(%v, %d) = %v, want %v", c.cell, c.size, got, c.want)
		}
	}
}

func TestBreakClearsTheWholeGroupAndOnlyThat(t *testing.T) {
	w := &world.World{}
	fill(w, 40, 40, 40, 50, 50, 50, world.Stone)
	e := Break(w, [3]int{45, 45, 45}, 2) // the group is 44..45 on each axis
	if e.Changed != 8 {
		t.Errorf("changed %d blocks, want 8", e.Changed)
	}
	if got := count(w, 44, 44, 44, 46, 46, 46, world.Air); got != 8 {
		t.Errorf("%d of the group's 8 cells are air", got)
	}
	if got := count(w, 40, 40, 40, 50, 50, 50, world.Stone); got != 1000-8 {
		t.Errorf("%d stone blocks left, want %d", got, 1000-8)
	}
	if want := [][3]int{{1, 1, 1}}; !reflect.DeepEqual(e.Chunks, want) {
		t.Errorf("chunks %v, want %v", e.Chunks, want)
	}
	// Breaking it again changes nothing.
	if e := Break(w, [3]int{45, 45, 45}, 2); e.Changed != 0 || e.Chunks != nil {
		t.Errorf("breaking empty air gave %+v, want nothing", e)
	}
}

func TestBreakLeavesWaterAndCountsOnlyRealBlocks(t *testing.T) {
	w := &world.World{}
	w.Set(44, 44, 44, world.Dirt)
	w.Set(45, 44, 44, world.Water)
	e := Break(w, [3]int{44, 44, 44}, 2)
	if e.Changed != 1 || w.At(44, 44, 44) != world.Air || w.At(45, 44, 44) != world.Water {
		t.Errorf("changed %d; dirt is now %v, water is now %v", e.Changed, w.At(44, 44, 44), w.At(45, 44, 44))
	}
}

func TestPlaceFillsOnlyEmptyCells(t *testing.T) {
	w := &world.World{}
	w.Set(44, 44, 44, world.Stone)
	w.Set(45, 44, 44, world.Water)
	e := Place(w, [3]int{45, 45, 45}, 2, world.Planks)
	if e.Changed != 7 {
		t.Errorf("changed %d blocks, want 7: the stone is kept and the water is replaced", e.Changed)
	}
	if w.At(44, 44, 44) != world.Stone {
		t.Errorf("the stone block became %v", w.At(44, 44, 44))
	}
	if got := count(w, 44, 44, 44, 46, 46, 46, world.Planks); got != 7 {
		t.Errorf("%d planks in the group, want 7", got)
	}
	if got := count(w, 40, 40, 40, 50, 50, 50, world.Planks); got != 7 {
		t.Errorf("%d planks in all, want 7: nothing outside the group", got)
	}
}

func TestPlaceRefusesBadBlocksAndFullGroups(t *testing.T) {
	w := &world.World{}
	for _, b := range []world.BlockID{world.Air, world.Water, 200} {
		if e := Place(w, [3]int{45, 45, 45}, 2, b); e.Changed != 0 {
			t.Errorf("placing %v changed %d blocks, want 0", b, e.Changed)
		}
	}
	fill(w, 44, 44, 44, 46, 46, 46, world.Stone)
	if e := Place(w, [3]int{45, 45, 45}, 2, world.Brick); e.Changed != 0 || e.Chunks != nil {
		t.Errorf("placing into a full group gave %+v, want nothing", e)
	}
}

func TestPlaceKeepsOutOfAPlayer(t *testing.T) {
	body := Box{Min: [3]float64{44.9, 40, 44.4}, Max: [3]float64{46.1, 43.6, 45.6}}
	w := &world.World{}
	// The group 44..45 overlaps the body in x, z and y.
	if e := Place(w, [3]int{44, 42, 44}, 2, world.Brick, body); e.Changed != 0 {
		t.Errorf("placed %d blocks inside a player", e.Changed)
	}
	if got := count(w, 40, 40, 40, 50, 50, 50, world.Brick); got != 0 {
		t.Errorf("%d bricks placed, want none when any cell is refused", got)
	}
	// Under the feet and beside the body only touch it.
	if e := Place(w, [3]int{44, 39, 44}, 2, world.Brick, body); e.Changed != 8 {
		t.Errorf("placed %d blocks under the feet, want 8", e.Changed)
	}
	if e := Place(w, [3]int{42, 42, 44}, 2, world.Brick, body); e.Changed != 8 {
		t.Errorf("placed %d blocks beside the body, want 8", e.Changed)
	}
	// Above the head, 0.4 clear of it.
	if e := Place(w, [3]int{44, 44, 44}, 2, world.Brick, body); e.Changed != 8 {
		t.Errorf("placed %d blocks above the head, want 8", e.Changed)
	}
	// A cell already filled inside the body does not block the rest.
	w2 := &world.World{}
	fill(w2, 44, 42, 44, 46, 44, 46, world.Stone)
	w2.Set(44, 42, 44, world.Air) // x 44..45 does overlap the body's 44.9
	if e := Place(w2, [3]int{44, 42, 44}, 2, world.Brick, body); e.Changed != 0 {
		t.Errorf("placed %d blocks into a gap that overlaps a player", e.Changed)
	}
}

func TestPlaceAtTheWorldEdgeFillsOnlyCellsInside(t *testing.T) {
	w := &world.World{}
	top := world.WorldSizeY - 1
	e := Place(w, [3]int{0, top, 0}, 2, world.Brick) // the group is y = top-1..top
	if e.Changed != 8 {
		t.Errorf("changed %d at the top corner, want 8", e.Changed)
	}
	e = Place(w, [3]int{-1, 10, 10}, 2, world.Brick) // the group is x = -2..-1: all outside
	if e.Changed != 0 {
		t.Errorf("changed %d outside the world, want 0", e.Changed)
	}
	if e := Break(w, [3]int{-1, 10, 10}, 2); e.Changed != 0 {
		t.Errorf("broke %d blocks outside the world", e.Changed)
	}
}

func TestAnEditOnAChunkBorderRedrawsTheNeighbours(t *testing.T) {
	c := world.ChunkSize
	for _, tc := range []struct {
		name string
		cell [3]int
		size int
		want [][3]int
	}{
		{"inside a chunk", [3]int{c + 5, c + 5, c + 5}, 1, [][3]int{{1, 1, 1}}},
		{"on the low x face", [3]int{c, c + 5, c + 5}, 1, [][3]int{{0, 1, 1}, {1, 1, 1}}},
		{"on the high x face", [3]int{2*c - 1, c + 5, c + 5}, 1, [][3]int{{1, 1, 1}, {2, 1, 1}}},
		{"on the low y face", [3]int{c + 5, c, c + 5}, 1, [][3]int{{1, 0, 1}, {1, 1, 1}}},
		{"on the low z face", [3]int{c + 5, c + 5, c}, 1, [][3]int{{1, 1, 0}, {1, 1, 1}}},
		{"at a chunk corner", [3]int{c, c, c}, 1, [][3]int{{1, 0, 1}, {1, 1, 0}, {0, 1, 1}, {1, 1, 1}}},
		{"a group across a border", [3]int{c - 1, c + 5, c + 5}, 4, [][3]int{{0, 1, 1}, {1, 1, 1}}},
		{"at the world's corner", [3]int{0, 0, 0}, 1, [][3]int{{0, 0, 0}}},
	} {
		w := &world.World{}
		e := Place(w, tc.cell, tc.size, world.Stone)
		if !reflect.DeepEqual(e.Chunks, tc.want) {
			t.Errorf("%s: chunks %v, want %v", tc.name, e.Chunks, tc.want)
		}
		if b := Break(w, tc.cell, tc.size); !reflect.DeepEqual(b.Chunks, tc.want) {
			t.Errorf("%s: breaking gave chunks %v, want %v", tc.name, b.Chunks, tc.want)
		}
	}
}

func TestPlaceable(t *testing.T) {
	for b, want := range map[world.BlockID]bool{
		world.Air: false, world.Water: false, world.Grass: true, world.Planks: true, world.Brick: true, 250: false,
	} {
		if got := Placeable(b); got != want {
			t.Errorf("Placeable(%v) = %v, want %v", b, got, want)
		}
	}
}

func TestChangingAGlowingBlockRedrawsEveryChunkItsLightReaches(t *testing.T) {
	w := new(world.World)
	at := [3]int{world.ChunkSize - 2, world.ChunkSize / 2, world.ChunkSize + world.ChunkSize/2}
	beside := [3]int{1, 0, 1}
	has := func(chunks [][3]int, want [3]int) bool {
		return slices.Contains(chunks, want)
	}
	placed := Place(w, at, 1, world.EmberOre)
	if !placed.GlowChanged || !has(placed.Chunks, beside) {
		t.Fatalf("placing ember ore gave %+v; want the chunk beside it redrawn", placed)
	}
	broken := Break(w, at, 1)
	if !broken.GlowChanged || !has(broken.Chunks, beside) {
		t.Fatalf("breaking ember ore gave %+v; want the chunk beside it redrawn", broken)
	}
	stone := Place(w, at, 1, world.Stone)
	if stone.GlowChanged || has(stone.Chunks, beside) {
		t.Fatalf("placing ordinary stone gave %+v; want no distant redraw", stone)
	}

	// A wall put up near a torch changes where its light goes (#400): the
	// chunks the light reaches are drawn again too.
	torch := [3]int{at[0] - 3, at[1], at[2]}
	Place(w, torch, 1, world.Torch)
	Break(w, at, 1)
	wall := Place(w, at, 1, world.Stone)
	if wall.GlowChanged || !has(wall.Chunks, beside) {
		t.Fatalf("a wall by a torch gave %+v; want the chunk beside it redrawn", wall)
	}
}

func TestPaletteHoldsOnlyPlaceableBlocksOnce(t *testing.T) {
	seen := map[world.BlockID]bool{}
	for _, b := range Palette {
		if !Placeable(b) {
			t.Errorf("%v is in the palette but cannot be placed", b)
		}
		if seen[b] {
			t.Errorf("%v is in the palette twice", b)
		}
		seen[b] = true
	}
	if len(Palette) < 8 {
		t.Errorf("the palette has %d blocks, want at least the 8 of a new player's bar", len(Palette))
	}
	for _, b := range []world.BlockID{world.Torch, world.Lantern, world.LitWindow} {
		if !slices.Contains(Palette, b) {
			t.Errorf("%v is not in the palette (#400)", b)
		}
	}
}

func TestTheBrushesGoFromSmallestToLargest(t *testing.T) {
	want := []string{"1/8", "1/4", "1/2", "1", "2", "3", "4", "6", "8"}
	if len(Brushes) != len(want) {
		t.Fatalf("%d brushes, want %d", len(Brushes), len(want))
	}
	for i, b := range Brushes {
		if BrushName(b) != want[i] {
			t.Errorf("brush %d is named %q, want %q", i, BrushName(b), want[i])
		}
		if got, ok := ParseBrush(want[i]); !ok || got != b {
			t.Errorf("%q reads as %d %v", want[i], got, ok)
		}
		if i > 0 && Brushes[i-1] >= b {
			t.Errorf("brush %d is not bigger than the one before", i)
		}
		if n := BrushBlocks(b); (b >= Tiny) != (n > 0) || n > MaxSize || (n > 0 && usable(n) != n) {
			t.Errorf("brush %s is %d blocks", BrushName(b), n)
		}
		if n := BrushBlocks(b); n == 0 && !PieceSize(b) {
			t.Errorf("brush %s is neither blocks nor pieces", BrushName(b))
		}
	}
	if BiggerBrush(Brushes[len(Brushes)-1]) != Brushes[0] || SmallerBrush(Brushes[0]) != Brushes[len(Brushes)-1] {
		t.Error("the brushes do not wrap round")
	}
	if BiggerBrush(Tiny) != 2*Tiny || SmallerBrush(Tiny) != Tiny/2 || BiggerBrush(5) != DefaultBrush {
		t.Error("bigger and smaller do not step one brush")
	}
	if BrushBlocks(DefaultBrush) != DefaultSize {
		t.Errorf("the default brush is %s", BrushName(DefaultBrush))
	}
	for _, bad := range []string{"", "0", "5", "16", "1/3", "x"} {
		if _, ok := ParseBrush(bad); ok {
			t.Errorf("%q is a brush", bad)
		}
	}
}

func TestTurnWrapsRound(t *testing.T) {
	n := len(Palette)
	for _, c := range [][3]int{{0, 1, 1}, {n - 1, 1, 0}, {0, -1, n - 1}, {2, -2, 0}, {0, -3 * n, 0}, {1, 2*n + 1, 2}} {
		if got := Turn(c[0], c[1]); got != c[2] {
			t.Errorf("Turn(%d, %d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}

func chipWorld() *world.World {
	w := new(world.World)
	for x := 30; x < 50; x++ {
		for z := 30; z < 50; z++ {
			w.Set(x, 10, z, world.Stone)
			w.Set(x, 9, z, world.Stone)
		}
	}
	return w
}

func TestChipTakesAPieceAndGoesDeeperEachTime(t *testing.T) {
	w := chipWorld()
	from, down := [3]float64{40.5, 14, 40.5}, [3]float64{0, -3, 0} // any length of direction will do
	e := Chip(w, from, down, 12, 0.3)
	p := w.PartAt(40, 10, 40)
	if p == nil || e.Changed != 1 || len(e.Chunks) != 1 || e.Chunks[0] != [3]int{1, 0, 1} {
		t.Fatalf("first chip: grid %v, edit %+v", p, e)
	}
	// The piece comes off the top, in the middle, and not from the corners.
	half := world.Parts / 2
	if p.Has(half, world.Parts-1, half) || !p.Has(0, world.Parts-1, 0) || !p.Has(half, 0, half) {
		t.Error("the first chip took the wrong small cubes")
	}
	// The piece is a ball of the size asked for: three small cubes out from
	// the middle is outside it.
	if !p.Has(half-3, world.Parts-1, half) || !p.Has(half, world.Parts-1, half+2) || p.Has(half-2, world.Parts-1, half) {
		t.Error("the first chip is not the size asked for")
	}
	left := p.Left()
	if w.At(40, 10, 40) != world.Stone || w.PartAt(41, 10, 40) != nil {
		t.Error("a small chip changed more than the one block")
	}

	// Each further chip along the same line starts where the last one
	// stopped, so it digs on down, into the block below in the end.
	for i := 0; i < 12 && w.PartAt(40, 9, 40) == nil; i++ {
		if e := Chip(w, from, down, 12, 0.3); e.Changed == 0 {
			t.Fatalf("chip %d changed nothing", i+2)
		}
	}
	if w.PartAt(40, 9, 40) == nil {
		t.Fatal("twelve more chips did not reach the block below")
	}
	if q := w.PartAt(40, 10, 40); q == nil || q.Left() >= left {
		t.Errorf("the top block has %v small cubes left, want fewer than %d and some", q, left)
	}
}

func TestABigChipReachesNeighboursAndLeavesAir(t *testing.T) {
	w := chipWorld()
	e := Chip(w, [3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, 12, 1.2)
	if e.Changed < 5 {
		t.Fatalf("a chip wider than a block changed %d blocks", e.Changed)
	}
	if w.PartAt(41, 10, 40) == nil || w.PartAt(40, 10, 41) == nil {
		t.Error("the blocks beside the hit lost nothing")
	}
	if w.At(40, 10, 40) != world.Air || w.PartAt(40, 10, 40) != nil {
		t.Error("the block at the middle of a big chip is not plain air")
	}
	// A chip on a chunk border asks for the chunk next door as well.
	w = new(world.World)
	w.Set(32, 10, 40, world.Stone)
	e = Chip(w, [3]float64{32.5, 14, 40.5}, [3]float64{0, -1, 0}, 12, 0.3)
	if len(e.Chunks) != 2 {
		t.Errorf("a chip on a chunk border drew %v again, want two chunks", e.Chunks)
	}
}

func TestChipThatDoesNothing(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for name, c := range map[string]struct {
		from, dir     [3]float64
		reach, radius float64
	}{
		"misses":             {[3]float64{40.5, 14, 40.5}, [3]float64{0, 1, 0}, 12, 0.3},
		"too far":            {[3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, 2.9, 0.3},
		"starts inside":      {[3]float64{40.5, 10.5, 40.5}, [3]float64{0, -1, 0}, 12, 0.3},
		"no direction":       {[3]float64{40.5, 14, 40.5}, [3]float64{0, 0, 0}, 12, 0.3},
		"direction not real": {[3]float64{40.5, 14, 40.5}, [3]float64{0, nan, 0}, 12, 0.3},
		"endless direction":  {[3]float64{40.5, 14, 40.5}, [3]float64{0, -inf, 0}, 12, 0.3},
		"start not real":     {[3]float64{nan, 14, 40.5}, [3]float64{0, -1, 0}, 12, 0.3},
		"no reach":           {[3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, 0, 0.3},
		"endless reach":      {[3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, inf, 0.3},
		"reach not real":     {[3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, nan, 0.3},
		"no size":            {[3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, 12, 0},
		"size not real":      {[3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, 12, nan},
		"too big":            {[3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, 12, 4.5},
	} {
		w := chipWorld()
		if e := Chip(w, c.from, c.dir, c.reach, c.radius); e.Changed != 0 || len(e.Chunks) != 0 {
			t.Errorf("%s: changed %+v", name, e)
		}
		if !w.Same(chipWorld()) {
			t.Errorf("%s: the world changed", name)
		}
	}
}

func TestChipPassesThroughWater(t *testing.T) {
	w := chipWorld()
	w.Set(40, 11, 40, world.Water)
	w.Set(40, 12, 40, world.Water)
	if e := Chip(w, [3]float64{40.5, 14, 40.5}, [3]float64{0, -1, 0}, 12, 0.3); e.Changed != 1 {
		t.Fatalf("a chip through water changed %d blocks, want the stone under it", e.Changed)
	}
	if w.At(40, 11, 40) != world.Water || w.At(40, 12, 40) != world.Water || w.PartAt(40, 10, 40) == nil {
		t.Error("the water was taken, or the stone was not")
	}
}

func TestEditsStopAtWhatMayNotBeChanged(t *testing.T) {
	// The player may change blocks where x is under 10.
	may := func(x, y, z int) bool { return x < 10 }
	solid := func() *world.World {
		w := new(world.World)
		for x := 0; x < 20; x++ {
			for y := 0; y < 8; y++ {
				for z := 0; z < 8; z++ {
					w.Set(x, y, z, world.Stone)
				}
			}
		}
		return w
	}

	// A group of four that lies across the border, from x = 8 to 11.
	w := solid()
	e := BreakIf(w, [3]int{9, 4, 4}, 4, may)
	if e.Changed != 2*4*4 {
		t.Errorf("breaking across the border changed %d blocks, want %d", e.Changed, 2*4*4)
	}
	if w.At(8, 4, 4) != world.Air || w.At(9, 4, 4) != world.Air || w.At(10, 4, 4) != world.Stone || w.At(11, 4, 4) != world.Stone {
		t.Error("breaking did not stop at the border")
	}
	// Wholly on the far side nothing happens, and no chunk is listed.
	if e := BreakIf(w, [3]int{14, 4, 4}, 2, may); e.Changed != 0 || len(e.Chunks) != 0 {
		t.Errorf("breaking what may not be changed gave %+v", e)
	}

	// Placing fills only the cells that may be changed.
	w = new(world.World)
	e = PlaceIf(w, [3]int{9, 4, 4}, 4, world.Brick, may)
	if e.Changed != 2*4*4 || w.At(9, 4, 4) != world.Brick || w.At(10, 4, 4) != world.Air {
		t.Errorf("placing across the border changed %d blocks", e.Changed)
	}
	if e := PlaceIf(w, [3]int{14, 4, 4}, 2, world.Brick, may); e.Changed != 0 || w.At(14, 4, 4) != world.Air {
		t.Errorf("placing where it is not allowed gave %+v", e)
	}
	// A body in the way still stops the whole group.
	body := Box{Min: [3]float64{8.2, 4, 4}, Max: [3]float64{8.8, 6, 5}}
	if e := PlaceIf(new(world.World), [3]int{9, 4, 4}, 4, world.Brick, may, body); e.Changed != 0 {
		t.Errorf("placing over a body changed %d blocks", e.Changed)
	}

	// A chip on the border takes pieces from one side only.
	w = solid()
	e = ChipIf(w, [3]float64{10, 12, 4.5}, [3]float64{0, -1, 0}, 10, 0.9, may)
	if e.Changed == 0 || w.PartAt(9, 7, 4) == nil {
		t.Fatal("the chip took nothing from the block that may be changed")
	}
	for x := 10; x < 13; x++ {
		for y := 5; y < 8; y++ {
			if w.PartAt(x, y, 4) != nil || w.At(x, y, 4) != world.Stone {
				t.Fatalf("the chip took from (%d,%d,4), which may not be changed", x, y)
			}
		}
	}

	// With no rule, the plain functions change everything, as before.
	w = solid()
	if Break(w, [3]int{9, 4, 4}, 4).Changed != 4*4*4 {
		t.Error("Break with no rule did not break the whole group")
	}
}
