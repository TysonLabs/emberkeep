package worldgen

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestChunkIsDeterministic(t *testing.T) {
	a, b := Chunk(7, 0, 0, 0), Chunk(7, 0, 0, 0)
	if *a != *b {
		t.Error("the same seed gave two different chunks")
	}
	if other := Chunk(8, 0, 0, 0); *a == *other {
		t.Error("two different seeds gave the same chunk")
	}
}

func TestColumnsMatchHeight(t *testing.T) {
	const seed = 7
	c := Chunk(seed, 0, 0, 0)
	sawSurface := false
	for x := 0; x < world.ChunkSize; x++ {
		for z := 0; z < world.ChunkSize; z++ {
			h := Height(seed, x, z)
			if h < 1 {
				t.Fatalf("Height(%d,%d) = %d, want at least 1", x, z, h)
			}
			for y := 0; y < world.ChunkSize; y++ {
				solid := c.At(x, y, z).Solid()
				if solid != (y < h) {
					t.Fatalf("column (%d,%d) height %d: block at y=%d is %v", x, z, h, y, c.At(x, y, z))
				}
			}
			if h <= world.ChunkSize {
				sawSurface = true
				top := c.At(x, h-1, z)
				if top != world.Grass && top != world.Sand {
					t.Fatalf("column (%d,%d): surface block is %v", x, z, top)
				}
			}
		}
	}
	if !sawSurface {
		t.Fatal("no column had its surface inside the chunk, so the surface check never ran")
	}
}

func TestLayers(t *testing.T) {
	cases := []struct {
		height, y int
		want      world.BlockID
	}{
		{20, 25, world.Air},
		{20, 20, world.Air},
		{20, 19, world.Grass},
		{20, 18, world.Dirt},
		{20, 13, world.Dirt},
		{20, 12, world.Stone},
		{20, 0, world.Stone},
		{sandLevel, sandLevel - 1, world.Sand},
		{sandLevel, sandLevel - 1 - soilDepth, world.Sand},
		{sandLevel, sandLevel - 2 - soilDepth, world.Stone},
		{sandLevel + 1, sandLevel, world.Grass},
	}
	for _, tc := range cases {
		if got := blockAt(tc.height, tc.y); got != tc.want {
			t.Errorf("blockAt(height %d, y %d) = %v, want %v", tc.height, tc.y, got, tc.want)
		}
	}
}

func TestChunksJoinAcrossBoundaries(t *testing.T) {
	const seed = 7
	// The chunk above continues the same columns: a block at local y in chunk
	// cy=1 is the block at world y+ChunkSize.
	upper := Chunk(seed, 0, 1, 0)
	for x := 0; x < world.ChunkSize; x += 5 {
		for z := 0; z < world.ChunkSize; z += 5 {
			h := Height(seed, x, z)
			for y := 0; y < world.ChunkSize; y++ {
				if got, want := upper.At(x, y, z), blockAt(h, y+world.ChunkSize); got != want {
					t.Fatalf("upper chunk (%d,%d,%d) = %v, want %v", x, y, z, got, want)
				}
			}
		}
	}
	// A neighbour in x reads the world columns next door, including negatives.
	west := Chunk(seed, -1, 0, 0)
	for z := 0; z < world.ChunkSize; z += 5 {
		h := Height(seed, -1, z)
		if got := west.At(world.ChunkSize-1, 0, z); got != blockAt(h, 0) {
			t.Fatalf("west chunk edge column z=%d = %v, want %v", z, got, blockAt(h, 0))
		}
	}
}
