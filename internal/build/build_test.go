package build

import (
	"reflect"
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
	if len(Palette) == 0 || len(Palette) > 9 {
		t.Errorf("the palette has %d blocks, want 1 to 9 so the number keys reach them all", len(Palette))
	}
}

func TestNextSizeCycles(t *testing.T) {
	for from, want := range map[int]int{2: 4, 4: 1, 1: 2, 0: 2, 3: 2, -1: 2} {
		if got := NextSize(from); got != want {
			t.Errorf("NextSize(%d) = %d, want %d", from, got, want)
		}
	}
	if usable(DefaultSize) != DefaultSize {
		t.Errorf("the default size %d is not a usable brush", DefaultSize)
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
