package world

import "testing"

// A chunk counts its glowing blocks (#368), so a mesher looks for light only
// where there is some, through every way a chunk changes.
func TestAChunkCountsItsGlowingBlocks(t *testing.T) {
	if !EmberOre.Glows() || Stone.Glows() || Air.Glows() || CustomBase.Glows() || BlockID(blockCount).Glows() {
		t.Fatal("ember ore glows, stone, air and others do not")
	}
	for _, b := range []BlockID{Torch, Lantern, LitWindow, Embers} {
		if !b.Glows() {
			t.Errorf("%v gives no light (#400)", b)
		}
	}
	if Torch.Shape() == nil || Lantern.Shape() == nil || Stone.Shape() != nil || CustomBase.Shape() != nil {
		t.Error("a torch and a lantern have shapes, whole blocks none")
	}
	if n := Torch.Shape().Left(); n != 2*2*Parts {
		t.Errorf("a torch is %d small cubes, want a stick 2 square and %d tall", n, Parts)
	}
	w := new(World)
	w.FillChunk(0, 0, 0, Stone)
	c := w.Chunk(0, 0, 0)
	if c.Glowing() != 0 {
		t.Fatalf("a chunk of stone has %d glowing blocks", c.Glowing())
	}
	w.Set(1, 2, 3, EmberOre)
	w.Set(4, 5, 6, EmberOre)
	w.Set(4, 5, 6, EmberOre) // again: no change
	if c.Glowing() != 2 {
		t.Fatalf("after two blocks of ember ore the chunk has %d glowing", c.Glowing())
	}
	w.Set(1, 2, 3, Air)
	w.Set(7, 7, 7, CustomBase)
	if c.Glowing() != 1 {
		t.Fatalf("after one is dug out the chunk has %d glowing, want 1", c.Glowing())
	}

	// Saved and loaded, filled and settled, it keeps the count.
	l := new(World)
	if err := l.LoadChunk(0, 0, 0, w.AppendChunk(nil, 0, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if got := l.Chunk(0, 0, 0).Glowing(); got != 1 {
		t.Errorf("a loaded chunk has %d glowing blocks, want 1", got)
	}
	w.FillChunk(1, 0, 0, EmberOre)
	if got := w.Chunk(1, 0, 0).Glowing(); got != ChunkSize*ChunkSize*ChunkSize {
		t.Errorf("a chunk of ember ore alone has %d glowing blocks", got)
	}
	w.Set(32, 0, 0, Stone)
	if got := w.Chunk(1, 0, 0).Glowing(); got != ChunkSize*ChunkSize*ChunkSize-1 {
		t.Errorf("a chunk of ember ore with one stone has %d glowing blocks", got)
	}
	w.Set(32, 0, 0, EmberOre)
	w.Settle(1, 0, 2, 1)
	if _, one := w.Chunk(1, 0, 0).Uniform(); !one || w.Chunk(1, 0, 0).Glowing() != ChunkSize*ChunkSize*ChunkSize {
		t.Error("a settled chunk of ember ore does not count every block")
	}
	w.Set(33, 0, 0, Air)
	if got := w.Chunk(1, 0, 0).Glowing(); got != ChunkSize*ChunkSize*ChunkSize-1 {
		t.Errorf("after a settled chunk is changed it has %d glowing blocks", got)
	}
}
