package world

import "testing"

func TestCustomBlocksHaveFixedIDsAndTiles(t *testing.T) {
	b, ok := Custom(3, 41)
	if !ok || b != CustomBase+3*CustomSlots+41 {
		t.Fatalf("owner 3's slot 41 is %d", b)
	}
	if o, s, ok := b.CustomOf(); !ok || o != 3 || s != 41 {
		t.Errorf("it is owner %d's slot %d (%v)", o, s, ok)
	}
	if !b.Known() || !b.Solid() || !b.Opaque() || b.String() != "my block" {
		t.Error("a custom block is not known, solid and opaque")
	}
	tiles, _ := b.CustomTiles()
	if tiles[0] != b.Tile(FaceTop) || tiles[1] != b.Tile(FaceSide) || tiles[2] != b.Tile(FaceBottom) || tiles[0] < TileCount {
		t.Errorf("its tiles are %v", tiles)
	}
	last, _ := Custom(CustomOwners-1, CustomSlots-1)
	if lt, _ := last.CustomTiles(); lt[2] != TileTotal-1 {
		t.Errorf("the last custom tile is %d, want %d", lt[2], TileTotal-1)
	}
	for _, bad := range [][2]int{{-1, 0}, {CustomOwners, 0}, {0, -1}, {0, CustomSlots}} {
		if _, ok := Custom(bad[0], bad[1]); ok {
			t.Errorf("owner %d slot %d is a custom block", bad[0], bad[1])
		}
	}
	if (last + 1).Known() || BlockID(blockCount).Known() || BlockID(200).Known() {
		t.Error("an ID past the custom range, or between the ranges, is known")
	}
	if _, _, ok := Brick.CustomOf(); ok {
		t.Error("brick is custom")
	}
}

func TestACustomBlockIsStoredAndSentInOneChunk(t *testing.T) {
	w := new(World)
	mine, _ := Custom(17, 99)
	w.Set(1, 2, 3, mine)
	w.Set(4, 2, 3, Brick)
	w.Set(5, 2, 3, mine)
	w.PutPieces(6, 2, 3, mine, func(x, y, z int) bool { return x == 0 })
	if w.At(1, 2, 3) != mine || w.At(4, 2, 3) != Brick || w.At(6, 2, 3) != mine || w.PartAt(6, 2, 3) == nil {
		t.Fatal("the custom block is not stored")
	}
	data := w.AppendChunk(nil, 0, 0, 0)
	back := new(World)
	if err := back.LoadChunk(0, 0, 0, data); err != nil {
		t.Fatal(err)
	}
	if !back.Same(w) {
		t.Error("the chunk read back is not the same")
	}
	w.Set(1, 2, 3, Stone) // a custom block replaced by a built-in one
	if w.At(1, 2, 3) != Stone || w.Chunk(0, 0, 0).custom[uint16(index(1, 2, 3))] != Air {
		t.Error("replacing a custom block left it behind")
	}
}

func TestAChunkInTheFirstFormStillLoads(t *testing.T) {
	// Form 1: one byte a block. A chunk of air but one run of brick.
	data := []byte{1, byte(Brick), 2, byte(Air)}
	data = appendUvarint(data, chunkBlocks-2)
	data = append(data, 0) // no blocks have lost pieces
	w := new(World)
	if err := w.LoadChunk(0, 0, 0, data); err != nil {
		t.Fatal(err)
	}
	if w.At(0, 0, 0) != Brick || w.At(1, 0, 0) != Brick || w.At(2, 0, 0) != Air {
		t.Error("a form 1 chunk read wrongly")
	}
	if err := w.LoadChunk(0, 0, 0, []byte{3}); err == nil {
		t.Error("a form from the future loaded")
	}
}

func appendUvarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}
