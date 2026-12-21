package world

import (
	"bytes"
	"testing"
)

// A chunk that is all one block is stored as that block alone (#368), and
// reads, writes and changes as a chunk of 32 KB would.

func TestAFilledChunkIsStoredAsOneBlock(t *testing.T) {
	w := new(World)
	if !w.FillChunk(1, 2, 3, Stone) {
		t.Fatal("FillChunk refused a chunk in the world")
	}
	c := w.Chunk(1, 2, 3)
	if b, one := c.Uniform(); !one || b != Stone || c.blocks != nil {
		t.Fatalf("the chunk is not stored as Stone alone: %v %v", b, one)
	}
	if !w.Solid(1, 2, 3) {
		t.Error("a chunk of Stone alone is not solid")
	}
	for _, p := range [][3]int{{32, 64, 96}, {63, 95, 127}, {40, 70, 100}} {
		if got := w.At(p[0], p[1], p[2]); got != Stone {
			t.Errorf("block %v is %v, want Stone", p, got)
		}
	}
	// A change keeps every other block.
	w.Set(40, 70, 100, Air)
	if _, one := c.Uniform(); one {
		t.Error("the chunk is still one block after a change")
	}
	if w.At(40, 70, 100) != Air || w.At(41, 70, 100) != Stone || w.At(63, 95, 127) != Stone {
		t.Error("changing one block of a filled chunk changed others")
	}
	if w.Solid(1, 2, 3) {
		t.Error("a chunk with a hole is solid")
	}
	// Setting the block it is all of changes nothing and keeps it small.
	w.FillChunk(0, 0, 0, Dirt)
	w.Set(5, 5, 5, Dirt)
	if _, one := w.Chunk(0, 0, 0).Uniform(); !one {
		t.Error("setting the same block made the chunk keep every block")
	}
	// Outside the world, or a player's own block, is refused.
	if w.FillChunk(-1, 0, 0, Stone) || w.FillChunk(0, WorldChunksY, 0, Stone) || w.FillChunk(0, 0, 0, CustomBase) {
		t.Error("FillChunk took a chunk outside the world or a player's own block")
	}
	// Air forgets the chunk.
	w.FillChunk(1, 2, 3, Air)
	if w.Chunk(1, 2, 3) != nil {
		t.Error("a chunk filled with Air is still stored")
	}
}

func TestFillChunkForgetsLostPieces(t *testing.T) {
	w := new(World)
	w.Set(3, 3, 3, Stone)
	if w.Carve(3, 3, 3, func(sx, sy, sz int) bool { return sy > 3 }) == 0 {
		t.Fatal("could not chip the block")
	}
	w.FillChunk(0, 0, 0, Stone)
	if w.PartAt(3, 3, 3) != nil || !w.Solid(0, 0, 0) {
		t.Error("a filled chunk kept a block's lost pieces")
	}
	// A solid chunk with a chipped block is not solid: the chip shows.
	w.Carve(4, 4, 4, func(sx, sy, sz int) bool { return sy > 3 })
	if w.Solid(0, 0, 0) {
		t.Error("a chunk with a chipped block is solid")
	}
}

func TestSettleStoresChunksOfOneBlockAlone(t *testing.T) {
	w := new(World)
	for x := 0; x < ChunkSize; x++ {
		for y := 0; y < ChunkSize; y++ {
			for z := 0; z < ChunkSize; z++ {
				w.Set(x, y, z, Stone)         // chunk (0, 0, 0): all Stone
				w.Set(x+32, y, z, Dirt)       // chunk (1, 0, 0): Dirt but one block
				w.Set(x, y+32, z, Grass)      // chunk (0, 1, 0): Grass, then Air again
				w.Set(x, y+32, z, Air)        //
				w.Set(x+64, y, z, Stone)      // chunk (2, 0, 0): outside the settled box
				w.Set(x, y, z+32, CustomBase) // chunk (0, 0, 1): a player's own block
			}
		}
	}
	w.Set(40, 5, 5, Brick)
	var data [][]byte
	for _, c := range w.StoredChunks() {
		data = append(data, w.AppendChunk(nil, c[0], c[1], c[2]))
	}
	w.Settle(0, 0, 2, 2)
	if _, one := w.Chunk(0, 0, 0).Uniform(); !one {
		t.Error("a chunk of Stone was not settled")
	}
	if _, one := w.Chunk(1, 0, 0).Uniform(); one {
		t.Error("a chunk of two blocks was settled")
	}
	if w.Chunk(0, 1, 0) != nil {
		t.Error("a chunk of Air is still stored")
	}
	if _, one := w.Chunk(2, 0, 0).Uniform(); one {
		t.Error("a chunk outside the box was settled")
	}
	if _, one := w.Chunk(0, 0, 1).Uniform(); one {
		t.Error("a chunk of a player's own block was settled")
	}
	// The blocks, and the bytes written, are the same.
	for i, c := range w.StoredChunks() {
		if got := w.AppendChunk(nil, c[0], c[1], c[2]); !bytes.Equal(got, data[i]) {
			t.Errorf("chunk %v is written differently once settled", c)
		}
	}
	if w.At(40, 5, 5) != Brick || w.At(5, 5, 5) != Stone || w.At(5, 40, 5) != Air || w.At(5, 5, 40) != CustomBase {
		t.Error("settling changed blocks")
	}
}

func TestAChunkOfOneBlockIsReadAsOneBlock(t *testing.T) {
	w := new(World)
	w.FillChunk(2, 2, 2, Sand)
	data := w.AppendChunk(nil, 2, 2, 2)
	if len(data) > 8 {
		t.Errorf("a chunk of Sand alone takes %d bytes", len(data))
	}
	r := new(World)
	if err := r.LoadChunk(5, 1, 5, data); err != nil {
		t.Fatal(err)
	}
	if b, one := r.Chunk(5, 1, 5).Uniform(); !one || b != Sand {
		t.Errorf("the chunk read is not stored as Sand alone: %v %v", b, one)
	}
	// The same chunk written out block by block reads the same.
	full := new(World)
	for x := 0; x < ChunkSize; x++ {
		for y := 0; y < ChunkSize; y++ {
			for z := 0; z < ChunkSize; z++ {
				full.Set(64+x, 64+y, 64+z, Sand)
			}
		}
	}
	if !bytes.Equal(full.AppendChunk(nil, 2, 2, 2), data) {
		t.Error("a chunk of Sand stored block by block is written differently")
	}
	// A chunk of one block with lost pieces keeps them.
	w.Carve(70, 70, 70, func(sx, sy, sz int) bool { return sy > 3 })
	data = w.AppendChunk(nil, 2, 2, 2)
	r = new(World)
	if err := r.LoadChunk(2, 2, 2, data); err != nil {
		t.Fatal(err)
	}
	if r.PartAt(70, 70, 70) == nil || r.Solid(2, 2, 2) || !r.Same(w) {
		t.Error("a chunk of one block lost its chipped block on the way")
	}
}

func TestWorldsAreTheSameHoweverTheirChunksAreStored(t *testing.T) {
	a, b := new(World), new(World)
	a.FillChunk(0, 0, 0, Stone)
	for x := 0; x < ChunkSize; x++ {
		for y := 0; y < ChunkSize; y++ {
			for z := 0; z < ChunkSize; z++ {
				b.Set(x, y, z, Stone)
			}
		}
	}
	if !a.Same(b) || !b.Same(a) {
		t.Error("a chunk of Stone alone is not the same as one stored block by block")
	}
	b.Set(1, 2, 3, Dirt)
	if a.Same(b) || b.Same(a) {
		t.Error("worlds that differ in one block are the same")
	}
}

func TestCeiling(t *testing.T) {
	w := new(World)
	if w.Ceiling(10, 10) != 0 || w.Ceiling(-1, 0) != 0 || w.Ceiling(WorldSizeX, 0) != 0 {
		t.Error("an empty column has a ceiling")
	}
	w.Set(10, 200, 10, Stone)
	w.Set(10, 3, 10, Stone)
	if got := w.Ceiling(10, 10); got != 224 {
		t.Errorf("Ceiling = %d, want 224, the top of the chunk that holds block 200", got)
	}
	// A column in the same chunk column shares it.
	if got := w.Ceiling(31, 0); got != 224 {
		t.Errorf("Ceiling of a column beside it = %d, want 224", got)
	}
	if got := w.Ceiling(32, 10); got != 0 {
		t.Errorf("Ceiling of the next chunk column = %d, want 0", got)
	}
}
