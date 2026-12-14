package worldgen

import (
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

const testSeed = 7

// The world is about 32 MB and takes a moment to build, so the tests share one.
var valley = sync.OnceValue(func() *world.World { return Generate(testSeed) })

func isTree(b world.BlockID) bool { return b == world.Log || b == world.Leaves }

func TestGenerateIsDeterministic(t *testing.T) {
	if !Generate(testSeed).Same(valley()) {
		t.Error("the same seed gave two different worlds")
	}
	if Generate(testSeed + 1).Same(valley()) {
		t.Error("two different seeds gave the same world")
	}
}

func TestHeightRange(t *testing.T) {
	for x := 0; x < world.WorldSizeX; x += 3 {
		for z := 0; z < world.WorldSizeZ; z += 3 {
			if h := Height(testSeed, x, z); h < 1 || h > maxHeight {
				t.Fatalf("Height(%d,%d) = %d, want 1..%d", x, z, h, maxHeight)
			}
		}
	}
}

func TestLayers(t *testing.T) {
	cases := []struct {
		top       world.BlockID
		height, y int
		want      world.BlockID
	}{
		{world.Grass, 40, 45, world.Air},
		{world.Grass, 40, 40, world.Air},
		{world.Grass, 40, 39, world.Grass},
		{world.Grass, 40, 38, world.Dirt},
		{world.Grass, 40, 33, world.Dirt},
		{world.Grass, 40, 32, world.Stone},
		{world.Grass, 40, 0, world.Stone},
		{world.Sand, 20, 19, world.Sand},
		{world.Sand, 20, 13, world.Sand},
		{world.Sand, 20, 12, world.Stone},
		{world.Sand, 20, 20, world.Water},
		{world.Sand, 20, WaterLevel - 1, world.Water},
		{world.Sand, 20, WaterLevel, world.Air},
		{world.Stone, 90, 89, world.Stone},
		{world.Stone, 90, 88, world.Stone},
	}
	for _, tc := range cases {
		if got := blockAt(tc.top, tc.height, tc.y); got != tc.want {
			t.Errorf("blockAt(%v, height %d, y %d) = %v, want %v", tc.top, tc.height, tc.y, got, tc.want)
		}
	}
}

// Every column must match Height: ground below it, then water up to the lake
// surface, then only air or trees.
func TestColumnsMatchHeight(t *testing.T) {
	w := valley()
	tops := map[world.BlockID]int{}
	for x := 0; x < world.WorldSizeX; x += 2 {
		for z := 0; z < world.WorldSizeZ; z += 2 {
			h := Height(testSeed, x, z)
			top := w.At(x, h-1, z)
			tops[top]++
			if top != world.Grass && top != world.Sand && top != world.Stone {
				t.Fatalf("column (%d,%d): surface block is %v", x, z, top)
			}
			if (top == world.Sand) != (h <= WaterLevel+beachHeight) {
				t.Fatalf("column (%d,%d) height %d: surface is %v", x, z, h, top)
			}
			for y := 0; y < world.WorldSizeY; y++ {
				b := w.At(x, y, z)
				switch {
				case y < h:
					if !b.Opaque() || isTree(b) {
						t.Fatalf("column (%d,%d) height %d: ground block at y=%d is %v", x, z, h, y, b)
					}
				case y < WaterLevel:
					if b != world.Water {
						t.Fatalf("column (%d,%d) height %d: block at y=%d is %v, want water", x, z, h, y, b)
					}
				default:
					if b != world.Air && !isTree(b) {
						t.Fatalf("column (%d,%d) height %d: block at y=%d is %v, want air or tree", x, z, h, y, b)
					}
				}
			}
		}
	}
	for _, b := range []world.BlockID{world.Grass, world.Sand, world.Stone} {
		if tops[b] == 0 {
			t.Errorf("no column has a %v surface", b)
		}
	}
}

func meanHeight(x0, z0, x1, z1 int) float64 {
	sum, n := 0, 0
	for x := x0; x < x1; x += 2 {
		for z := z0; z < z1; z += 2 {
			sum += Height(testSeed, x, z)
			n++
		}
	}
	return float64(sum) / float64(n)
}

// along returns the block a fraction of the way across a world axis.
func along(fraction float64, size int) int { return int(fraction * float64(size)) }

func TestValleyShape(t *testing.T) {
	const X, Z = world.WorldSizeX, world.WorldSizeZ
	lakeX, lakeZBlock := X/2, along(0.5+lakeZ, Z)
	peakX, peakZBlock := X/2, along(0.5+peakZ, Z)

	if h := Height(testSeed, lakeX, lakeZBlock); h >= WaterLevel-4 {
		t.Errorf("lake centre height %d: want a basin well below the water level %d", h, WaterLevel)
	}
	if got := valley().At(lakeX, WaterLevel-1, lakeZBlock); got != world.Water {
		t.Errorf("block at the lake surface = %v, want water", got)
	}
	if got := valley().At(lakeX, WaterLevel, lakeZBlock); got != world.Air {
		t.Errorf("block above the lake surface = %v, want air", got)
	}

	floor := meanHeight(X/2-60, Z/2-60, X/2+60, Z/2+60)
	for name, edge := range map[string]float64{
		"west":  meanHeight(0, 0, 24, Z),
		"east":  meanHeight(X-24, 0, X, Z),
		"south": meanHeight(0, 0, X, 24),
		"north": meanHeight(0, Z-24, X, Z),
	} {
		if edge < floor+25 {
			t.Errorf("%s edge mean height %.1f is not a mountain ring above the valley floor %.1f", name, edge, floor)
		}
	}

	peak := Height(testSeed, peakX, peakZBlock)
	if peak < rockLine+10 {
		t.Errorf("peak height %d: want well above the rock line %d", peak, rockLine)
	}
	if got := valley().At(peakX, peak-1, peakZBlock); got != world.Stone {
		t.Errorf("peak surface = %v, want stone", got)
	}
	// The peak stands above the valley floor on its own side and the far side.
	if south := Height(testSeed, peakX, along(0.5-peakZ, Z)); peak < south+20 {
		t.Errorf("peak height %d is not well above the opposite end's %d", peak, south)
	}
}

func TestTrees(t *testing.T) {
	w := valley()
	trunks, leaves := 0, 0
	for x := 0; x < world.WorldSizeX; x++ {
		for z := 0; z < world.WorldSizeZ; z++ {
			h := Height(testSeed, x, z)
			for y := h; y < world.WorldSizeY; y++ {
				switch w.At(x, y, z) {
				case world.Leaves:
					leaves++
				case world.Log:
					if y != h {
						continue
					}
					trunks++
					if below := w.At(x, h-1, z); below != world.Grass {
						t.Fatalf("trunk at (%d,%d) stands on %v, want grass", x, z, below)
					}
					if h <= WaterLevel {
						t.Fatalf("trunk at (%d,%d) starts under water", x, z)
					}
					// A trunk is one unbroken column, at least 8 blocks tall.
					for dy := 0; dy < 8; dy++ {
						if got := w.At(x, h+dy, z); got != world.Log {
							t.Fatalf("trunk at (%d,%d) has %v at height +%d", x, z, got, dy)
						}
					}
				}
			}
		}
	}
	if trunks < 100 {
		t.Errorf("%d trees in the valley, want at least 100", trunks)
	}
	if leaves < trunks*50 {
		t.Errorf("%d leaf blocks for %d trees: canopies are missing", leaves, trunks)
	}
}

// TestLeavesLeaveHeadroom checks that no canopy hangs low enough to stop a
// player walking under it, including where the ground rises under the tree.
func TestLeavesLeaveHeadroom(t *testing.T) {
	const seed = 3
	w := Generate(seed)
	leaves := 0
	for z := 0; z < world.WorldSizeZ; z++ {
		for x := 0; x < world.WorldSizeX; x++ {
			h := Height(seed, x, z)
			for y := h; y < world.WorldSizeY; y++ {
				if w.At(x, y, z) != world.Leaves {
					continue
				}
				leaves++
				if y < h+LeafClearance {
					t.Fatalf("leaves at (%d,%d,%d) are %d blocks above the ground, want at least %d", x, y, z, y-h, LeafClearance)
				}
			}
		}
	}
	if leaves == 0 {
		t.Fatal("the valley has no leaves, so the test checked nothing")
	}
}
