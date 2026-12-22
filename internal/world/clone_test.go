package world

import "testing"

func TestACloneSharesNothing(t *testing.T) {
	w := new(World)
	w.Set(1, 2, 3, Stone)
	w.Set(40, 10, 40, Dirt)
	w.Set(5, 5, 5, CustomBase+7)
	w.FillChunk(3, 0, 3, Stone)
	w.Carve(40, 10, 40, func(_, sy, _ int) bool { return sy >= Parts/2 })
	c := w.Clone()
	if !c.Same(w) || c.PartAt(40, 10, 40) == nil || c.Chunks() != w.Chunks() {
		t.Fatal("the clone does not hold the same blocks and pieces")
	}
	// A change to the clone leaves the world as it was, and the other way.
	c.Set(1, 2, 3, Air)
	c.Set(5, 5, 5, CustomBase+8)
	c.Set(3*ChunkSize, 0, 3*ChunkSize, Dirt)
	c.Carve(40, 10, 40, func(_, _, _ int) bool { return true })
	if w.At(1, 2, 3) != Stone || w.At(5, 5, 5) != CustomBase+7 || w.At(3*ChunkSize, 0, 3*ChunkSize) != Stone {
		t.Error("a change to the clone changed the world's blocks")
	}
	if p := w.PartAt(40, 10, 40); p == nil || p.Left() != Parts*Parts*Parts/2 {
		t.Error("carving the clone changed the world's pieces")
	}
	w.Set(7, 7, 7, Dirt)
	if c.At(7, 7, 7) != Air {
		t.Error("a change to the world changed the clone")
	}
	// The clone is told of nothing the world's watcher would be.
	told := 0
	w.Watch(func(_, _, _ int) { told++ })
	w.Clone().Set(9, 9, 9, Stone)
	if told != 0 {
		t.Error("the clone tells the world's watcher")
	}
}
