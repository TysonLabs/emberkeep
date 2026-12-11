package world

import "testing"

func TestZeroChunkIsAir(t *testing.T) {
	var c Chunk
	for _, p := range [][3]int{{0, 0, 0}, {31, 31, 31}, {5, 17, 9}} {
		if got := c.At(p[0], p[1], p[2]); got != Air {
			t.Errorf("At(%v) = %v, want air", p, got)
		}
	}
}

func TestSetAndAt(t *testing.T) {
	var c Chunk
	if !c.Set(1, 2, 3, Stone) {
		t.Fatal("Set inside the chunk reported false")
	}
	if got := c.At(1, 2, 3); got != Stone {
		t.Errorf("At(1,2,3) = %v, want stone", got)
	}
	// Each axis must address a different cell.
	for _, p := range [][3]int{{2, 1, 3}, {3, 2, 1}, {1, 3, 2}} {
		if got := c.At(p[0], p[1], p[2]); got != Air {
			t.Errorf("At(%v) = %v, want air", p, got)
		}
	}
}

func TestOutOfRange(t *testing.T) {
	var c Chunk
	for _, p := range [][3]int{{-1, 0, 0}, {0, -1, 0}, {0, 0, -1}, {ChunkSize, 0, 0}, {0, ChunkSize, 0}, {0, 0, ChunkSize}} {
		if c.Set(p[0], p[1], p[2], Stone) {
			t.Errorf("Set(%v) reported true outside the chunk", p)
		}
		if got := c.At(p[0], p[1], p[2]); got != Air {
			t.Errorf("At(%v) = %v, want air", p, got)
		}
	}
	// A rejected Set must not have written into a neighbouring cell.
	for x := 0; x < ChunkSize; x++ {
		for y := 0; y < ChunkSize; y++ {
			for z := 0; z < ChunkSize; z++ {
				if c.At(x, y, z) != Air {
					t.Fatalf("cell (%d,%d,%d) was written by an out-of-range Set", x, y, z)
				}
			}
		}
	}
}

func TestBlockRegistry(t *testing.T) {
	if Air.Solid() {
		t.Error("air is solid")
	}
	for b := Grass; b < blockCount; b++ {
		if !b.Solid() {
			t.Errorf("%v is not solid", b)
		}
		for f := FaceTop; f <= FaceBottom; f++ {
			if tile := b.Tile(f); tile == TileMissing || tile >= TileCount {
				t.Errorf("%v face %d has tile %d", b, f, tile)
			}
		}
	}
	if Grass.Tile(FaceTop) == Grass.Tile(FaceSide) || Grass.Tile(FaceBottom) != TileDirt {
		t.Error("grass faces are not top/side/dirt")
	}
}

func TestUnknownBlock(t *testing.T) {
	bad := BlockID(200)
	if bad.Known() {
		t.Fatal("ID 200 is known")
	}
	if !bad.Solid() {
		t.Error("unknown block is not solid, so it would not be drawn")
	}
	if got := bad.Tile(FaceTop); got != TileMissing {
		t.Errorf("unknown block tile = %d, want TileMissing", got)
	}
	if got := Grass.Tile(Face(9)); got != TileMissing {
		t.Errorf("bad face tile = %d, want TileMissing", got)
	}
	if bad.String() != "unknown" {
		t.Errorf("String() = %q", bad.String())
	}
}
