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
	if Air.Solid() || Air.Opaque() {
		t.Error("air is solid or opaque")
	}
	for b := Grass; b < blockCount; b++ {
		shaped := b.Shape() != nil
		if b.Liquid() && (b.Solid() || b.Opaque()) {
			t.Errorf("%v %d deep is solid or opaque", b, b.Depth())
		}
		// The bog's pools hide their bed but are waded through (#567).
		if b == BogPool && (b.Solid() || !b.Opaque() || !b.Glows()) {
			t.Errorf("%v: want it opaque, lit and not solid", b)
		}
		if b != BogPool && !b.Liquid() && !shaped && (!b.Solid() || !b.Opaque()) {
			t.Errorf("%v is not solid and opaque", b)
		}
		bars := b == IronBars || b == IronBarsZ
		if hangs := b == HangingVine || b == LilyPad || b >= MeadowGrass && b <= Reeds || b == CragScrub || b == StakeTip || b == LeafPile || b == AmberFern || b == AshTuft; hangs && (!shaped || b.Solid() || b.Opaque() || b.Glows()) {
			t.Errorf("%v: want a shape, not solid, not opaque and unlit", b)
		} else if shaped && !bars && !hangs && (b.Solid() || b.Opaque() || !b.Glows()) {
			t.Errorf("%v has a shape: want it neither solid nor opaque, and lit (#400)", b)
		}
		// Iron bars are seen through but not walked through (#429).
		if bars && (!shaped || !b.Solid() || b.Opaque() || b.Glows()) {
			t.Errorf("%v: want a shape, solid, not opaque and unlit", b)
		}
		if b.Light() > GlowReach {
			t.Errorf("%v's light reaches %d, past GlowReach", b, b.Light())
		}
		if b.String() == "" || b.String() == "unknown" {
			t.Errorf("block %d has no name", b)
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
	if !bad.Solid() || !bad.Opaque() {
		t.Error("unknown block is not solid and opaque, so it would not be drawn as a full block")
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

func TestWorldSetAndAt(t *testing.T) {
	w := new(World)
	// One block in each of two neighbouring chunks, either side of a border.
	if !w.Set(ChunkSize-1, 40, 70, Stone) || !w.Set(ChunkSize, 40, 70, Sand) {
		t.Fatal("Set inside the world reported false")
	}
	if got := w.At(ChunkSize-1, 40, 70); got != Stone {
		t.Errorf("block west of the border = %v, want stone", got)
	}
	if got := w.At(ChunkSize, 40, 70); got != Sand {
		t.Errorf("block east of the border = %v, want sand", got)
	}
	// The same blocks through their chunks: chunk (0,1,2) and chunk (1,1,2).
	if got := w.Chunk(0, 1, 2).At(ChunkSize-1, 8, 6); got != Stone {
		t.Errorf("chunk (0,1,2) local block = %v, want stone", got)
	}
	if got := w.Chunk(1, 1, 2).At(0, 8, 6); got != Sand {
		t.Errorf("chunk (1,1,2) local block = %v, want sand", got)
	}
	// Axes must not be swapped.
	if w.At(70, 40, ChunkSize) != Air || w.At(40, ChunkSize, 70) != Air {
		t.Error("a block showed up at swapped coordinates")
	}
}

func TestWorldCorners(t *testing.T) {
	w := new(World)
	last := [3]int{WorldSizeX - 1, WorldSizeY - 1, WorldSizeZ - 1}
	if !w.Set(0, 0, 0, Dirt) || !w.Set(last[0], last[1], last[2], Grass) {
		t.Fatal("Set at a world corner reported false")
	}
	if w.At(0, 0, 0) != Dirt || w.At(last[0], last[1], last[2]) != Grass {
		t.Error("world corners did not read back")
	}
	if got := w.Chunk(WorldChunksX-1, WorldChunksY-1, WorldChunksZ-1).At(ChunkSize-1, ChunkSize-1, ChunkSize-1); got != Grass {
		t.Errorf("last chunk's last block = %v, want grass", got)
	}
}

func TestWorldOutOfRange(t *testing.T) {
	w := new(World)
	outside := [][3]int{
		{-1, 0, 0}, {0, -1, 0}, {0, 0, -1},
		{WorldSizeX, 0, 0}, {0, WorldSizeY, 0}, {0, 0, WorldSizeZ},
	}
	for _, p := range outside {
		if w.Set(p[0], p[1], p[2], Stone) {
			t.Errorf("Set(%v) reported true outside the world", p)
		}
		if got := w.At(p[0], p[1], p[2]); got != Air {
			t.Errorf("At(%v) = %v, want air", p, got)
		}
	}
	if w.Chunks() != 0 || partsOf(w) != 0 {
		t.Error("an out-of-range Set wrote into the world")
	}
	for _, c := range [][3]int{{-1, 0, 0}, {0, -1, 0}, {0, 0, -1}, {WorldChunksX, 0, 0}, {0, WorldChunksY, 0}, {0, 0, WorldChunksZ}} {
		if w.Chunk(c[0], c[1], c[2]) != nil {
			t.Errorf("Chunk(%v) is not nil outside the world", c)
		}
	}
}

func TestChunksTakeMemoryOnlyWhenTheyHoldBlocks(t *testing.T) {
	w := new(World)
	if w.Chunks() != 0 || w.Chunk(0, 0, 0) != nil {
		t.Fatal("a new world has chunks")
	}
	// Storing Air where there is nothing stores nothing, and is not an error.
	if !w.Set(5, 5, 5, Air) {
		t.Fatal("Set(Air) inside the world reported false")
	}
	if w.Chunks() != 0 {
		t.Fatal("storing Air made a chunk")
	}
	if !w.Set(5, 5, 5, Stone) || w.Chunks() != 1 || w.Chunk(0, 0, 0) == nil {
		t.Fatal("storing a block did not make its chunk")
	}
	if w.Chunk(1, 0, 0) != nil || w.Chunk(0, 1, 0) != nil || w.Chunk(0, 0, 1) != nil {
		t.Fatal("storing a block made a neighbouring chunk")
	}
	if w.At(5, 5, 5) != Stone || w.At(6, 5, 5) != Air || w.At(5+ChunkSize, 5, 5) != Air {
		t.Fatal("blocks read back wrong")
	}
	// Air can be stored in a chunk that exists.
	if !w.Set(5, 5, 5, Air) || w.At(5, 5, 5) != Air {
		t.Fatal("a block could not be cleared")
	}
}

func TestSameTreatsAnEmptyChunkAndNoChunkAlike(t *testing.T) {
	a, b := new(World), new(World)
	if !a.Same(b) {
		t.Fatal("two new worlds differ")
	}
	a.Set(40, 3, 9, Stone)
	if a.Same(b) || b.Same(a) {
		t.Fatal("a world with a block is the same as an empty one")
	}
	a.Set(40, 3, 9, Air) // the chunk stays, holding only Air
	if a.Chunks() != 1 || !a.Same(b) || !b.Same(a) {
		t.Fatal("a chunk of Air differs from no chunk")
	}
	a.Set(40, 3, 9, Dirt)
	b.Set(40, 3, 9, Dirt)
	if !a.Same(b) {
		t.Fatal("worlds with the same block differ")
	}
	b.Set(40, 3, 9, Sand)
	if a.Same(b) {
		t.Fatal("worlds with different blocks are the same")
	}
}

// TestExposedTiles: a face laid bare shows what the block is made of:
// earth for grass, a tile of its own for sand, dirt and stone (painted
// from theirs), and the bottom tile for anything else.
func TestExposedTiles(t *testing.T) {
	for b, want := range map[BlockID]Tile{Grass: TileDirt, Sand: TileSandExposed, Dirt: TileDirtExposed, Stone: TileStoneExposed, Brick: TileBrick, Log: TileLogTop} {
		if got := b.Exposed(); got != want {
			t.Errorf("%v shows tile %d where cut, want %d", b, got, want)
		}
	}
	for t2, want := range map[Tile]Tile{TileSandExposed: TileSand, TileDirtExposed: TileDirt, TileStoneExposed: TileStone} {
		if got, ok := t2.MadeFrom(); !ok || got != want {
			t.Errorf("tile %d is made from %d (%v), want %d", t2, got, ok, want)
		}
	}
	if got, ok := TileSand.MadeFrom(); ok || got != TileSand {
		t.Errorf("the sand tile is made from %d (%v)", got, ok)
	}
	if BlockID(200).Exposed() != TileMissing {
		t.Error("an unknown block shows a tile where cut")
	}
}
