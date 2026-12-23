package world

import "testing"

// partsOf counts the blocks of a world that have a Part.
func partsOf(w *World) int {
	n := 0
	for _, c := range w.chunks {
		if c != nil {
			n += len(c.parts)
		}
	}
	return n
}

func TestCarveTakesPiecesAndSetMakesWhole(t *testing.T) {
	w := new(World)
	w.Set(40, 10, 40, Stone)
	if w.PartAt(40, 10, 40) != nil || !w.Covers(40, 10, 40) {
		t.Fatal("a new block is not whole")
	}

	// Take the top half.
	took := w.Carve(40, 10, 40, func(_, sy, _ int) bool { return sy >= Parts/2 })
	p := w.PartAt(40, 10, 40)
	if took != Parts*Parts*Parts/2 || p == nil || p.Left() != Parts*Parts*Parts/2 {
		t.Fatalf("took %d, grid %v", took, p)
	}
	if p.Has(0, Parts-1, 0) || !p.Has(0, 0, 0) || p.Has(-1, 0, 0) || p.Has(0, 0, Parts) {
		t.Error("the wrong small cubes are left")
	}
	if w.Covers(40, 10, 40) || w.At(40, 10, 40) != Stone {
		t.Error("a parted block must stay its block and must not cover what is behind it")
	}
	// Taking the same half again takes nothing.
	if again := w.Carve(40, 10, 40, func(_, sy, _ int) bool { return sy >= Parts/2 }); again != 0 {
		t.Errorf("took %d more from what was already gone", again)
	}

	// Placing a block there makes it whole.
	w.Set(40, 10, 40, Brick)
	if w.PartAt(40, 10, 40) != nil || !w.Covers(40, 10, 40) {
		t.Error("a block set over a parted one is not whole")
	}

	// Taking everything leaves air, and no grid.
	if took := w.Carve(40, 10, 40, func(_, _, _ int) bool { return true }); took != Parts*Parts*Parts {
		t.Errorf("took %d, want all", took)
	}
	if w.At(40, 10, 40) != Air || w.PartAt(40, 10, 40) != nil || partsOf(w) != 0 {
		t.Error("a block with nothing left is not plain air")
	}
	// The same when the last pieces go from a block that had lost some.
	w.Set(40, 10, 40, Stone)
	w.Carve(40, 10, 40, func(sx, _, _ int) bool { return sx == 0 })
	w.Carve(40, 10, 40, func(_, _, _ int) bool { return true })
	if w.At(40, 10, 40) != Air || w.PartAt(40, 10, 40) != nil || partsOf(w) != 0 {
		t.Error("a parted block with nothing left is not plain air")
	}
}

func TestCarveLeavesAirWaterAndOutsideAlone(t *testing.T) {
	w := new(World)
	w.Set(5, 5, 5, Water)
	all := func(_, _, _ int) bool { return true }
	for _, p := range [][3]int{{5, 5, 5}, {6, 5, 5}, {-1, 5, 5}, {5, WorldSizeY, 5}} {
		if took := w.Carve(p[0], p[1], p[2], all); took != 0 {
			t.Errorf("carved %d out of %v", took, p)
		}
		if w.PartAt(p[0], p[1], p[2]) != nil || w.Covers(p[0], p[1], p[2]) {
			t.Errorf("%v has a grid or covers", p)
		}
	}
	if w.At(5, 5, 5) != Water {
		t.Error("the water changed")
	}
}

func TestSame(t *testing.T) {
	a, b := new(World), new(World)
	a.Set(3, 3, 3, Stone)
	b.Set(3, 3, 3, Stone)
	if !a.Same(b) {
		t.Fatal("two equal worlds are not the same")
	}
	half := func(sx, _, _ int) bool { return sx < Parts/2 }
	a.Carve(3, 3, 3, half)
	if a.Same(b) || b.Same(a) {
		t.Error("a carved world is the same as an uncarved one")
	}
	b.Carve(3, 3, 3, func(sx, _, _ int) bool { return sx >= Parts/2 })
	if a.Same(b) {
		t.Error("worlds with different pieces missing are the same")
	}
	b.Set(3, 3, 3, Stone)
	b.Carve(3, 3, 3, half)
	if !a.Same(b) {
		t.Error("worlds with the same pieces missing are not the same")
	}
	b.Set(4, 3, 3, Dirt)
	if a.Same(b) {
		t.Error("worlds with different blocks are the same")
	}
}
