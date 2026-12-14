package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const small = world.Parts

func topHalfGone(_, sy, _ int) bool { return sy >= small/2 }

func TestAPartedBlockIsDrawnAsItsSmallCubes(t *testing.T) {
	for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
		w := worldWith(t, map[[3]int]world.BlockID{{40, 10, 40}: world.Stone})
		w.Carve(40, 10, 40, topHalfGone)
		m := build(w, 1, 0, 1).Opaque
		// Half a block, in the open: a top and a bottom of 8 by 8 small
		// squares, and four sides of 8 by 4.
		if want := 2*small*small + 4*small*small/2; faces(&m) != want {
			t.Errorf("%s: %d small faces, want %d", name, faces(&m), want)
		}
		u0, v0, u1, v1 := atlas.UV(world.TileStone)
		for i := 0; i < m.VertexCount(); i++ {
			v := vertex(&m, i)
			if v[0] < 8 || v[0] > 9 || v[1] < 10 || v[1] > 10.5 || v[2] < 8 || v[2] > 9 {
				t.Fatalf("%s: vertex %d at %v is outside the half block that is left", name, i, v)
			}
			if u, vv := m.UVs[i*2], m.UVs[i*2+1]; u < u0 || u > u1 || vv < v0 || vv > v1 {
				t.Fatalf("%s: vertex %d has its texture outside the stone tile", name, i)
			}
		}
		checkShape(t, &m)
	}
}

func TestSmallCubesAreHiddenAndShownLikeBlocks(t *testing.T) {
	// A parted block with a whole block on its east side and under it.
	w := worldWith(t, map[[3]int]world.BlockID{
		{40, 10, 40}: world.Stone, {41, 10, 40}: world.Brick, {40, 9, 40}: world.Dirt,
	})
	alone := func() int {
		m := Build(w, 1, 0, 1).Opaque
		return faces(&m)
	}
	whole := alone() // three whole blocks: 6*3 faces less the 4 that touch
	if whole != 14 {
		t.Fatalf("three whole blocks give %d faces, want 14", whole)
	}
	w.Carve(40, 10, 40, topHalfGone)
	// The stone now has: a top of 64, no bottom (the dirt covers it), an
	// east side hidden by the brick, and three open sides of 32. The brick
	// and the dirt each show all six faces now: the one against the stone
	// is no longer hidden.
	if got, want := alone(), small*small+3*small*small/2+6+6; got != want {
		t.Errorf("%d faces, want %d", got, want)
	}

	// Two parted blocks side by side hide each other where both have a
	// small cube, and not where only one has.
	w = worldWith(t, map[[3]int]world.BlockID{{40, 10, 40}: world.Stone, {41, 10, 40}: world.Stone})
	w.Carve(40, 10, 40, topHalfGone)
	w.Carve(41, 10, 40, func(_, sy, _ int) bool { return sy >= small/4 })
	// West: top 64, bottom 64, three open sides of 32, and on the east the
	// 16 small squares that stand above the east block's quarter height.
	// East: top 64, bottom 64, three open sides of 16, nothing on the west.
	if got, want := alone(), (64+64+3*32+16)+(64+64+3*16); got != want {
		t.Errorf("two parted blocks give %d faces, want %d", got, want)
	}

	// What counts is the small cube on the far side of the join: the west
	// half of the east block hides the west block's east side, though the
	// east block's own east half is gone.
	w = worldWith(t, map[[3]int]world.BlockID{{40, 10, 40}: world.Stone, {41, 10, 40}: world.Stone})
	w.Carve(40, 10, 40, topHalfGone)
	w.Carve(41, 10, 40, func(sx, _, _ int) bool { return sx >= small/2 })
	// West: top 64, bottom 64, three open sides of 32, nothing on the east.
	// East: a half block standing on end: two ends of 64, top, bottom and
	// two sides of 32, less the 32 of its west end that the west block hides.
	if got, want := alone(), (64+64+3*32)+(2*64+4*32-32); got != want {
		t.Errorf("a half block beside a half block gives %d faces, want %d", got, want)
	}
}

func TestWaterShowsThroughHolesInAPartedNeighbour(t *testing.T) {
	for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
		w := worldWith(t, map[[3]int]world.BlockID{
			{40, 10, 40}: world.Water,
			{41, 10, 40}: world.Stone,
		})
		w.Carve(41, 10, 40, topHalfGone)
		m := build(w, 1, 0, 1).Water
		seen := 0
		for i := 0; i < m.VertexCount(); i += vertsPerFace {
			if m.Normals[i*3] != 1 {
				continue
			}
			seen++
			for j := 0; j < vertsPerFace; j++ {
				v := vertex(&m, i+j)
				if v[0] != 9 || v[1] < 10.5 || v[1] > 11 || v[2] < 8 || v[2] > 9 {
					t.Fatalf("%s: water face through the chipped block is at %v", name, v)
				}
				if m.Colors[(i+j)*4+3] != waterAlpha {
					t.Fatalf("%s: water face through the chipped block has alpha %d", name, m.Colors[(i+j)*4+3])
				}
			}
		}
		if seen != small*small/2 {
			t.Errorf("%s: found %d water faces through the chipped half, want %d", name, seen, small*small/2)
		}
		checkShape(t, &m)
	}
}

func TestTheInsideOfAGrassBlockIsEarth(t *testing.T) {
	w := worldWith(t, map[[3]int]world.BlockID{{40, 10, 40}: world.Grass})
	w.Carve(40, 10, 40, topHalfGone)
	m := Build(w, 1, 0, 1).Opaque
	du0, dv0, du1, dv1 := atlas.UV(world.TileDirt)
	tops, earth := 0, 0
	for i := 0; i < m.VertexCount(); i += vertsPerFace {
		if m.Normals[i*3+1] != 1 {
			continue
		}
		tops++
		if u, v := m.UVs[i*2], m.UVs[i*2+1]; u >= du0 && u <= du1 && v >= dv0 && v <= dv1 {
			earth++
		}
	}
	if tops != small*small || earth != tops {
		t.Errorf("%d top faces, %d of them earth: want all %d to be earth", tops, earth, small*small)
	}
}

func TestAHollowIsNotBlackInTheLitLook(t *testing.T) {
	w := ground(t, world.Stone, 10)
	for y := 5; y < 10; y++ {
		for x := 100; x < 125; x++ {
			for z := 100; z < 125; z++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	// A pit in the middle of the top of a thick slab.
	w.Carve(112, 10, 112, func(sx, sy, sz int) bool { return sx > 1 && sx < 6 && sz > 1 && sz < 6 && sy > 2 })
	for name, build := range map[string]Builder{"lit": BuildLit} {
		m := build(w, 3, 0, 3).Opaque
		checked := 0
		for i := 0; i < m.VertexCount(); i++ {
			v := vertex(&m, i)
			if v[0] > 16 && v[0] < 17 && v[2] > 16 && v[2] < 17 && v[1] > 10 && v[1] < 11 {
				checked++
				if m.Colors[i*4+2] < 70 {
					t.Fatalf("%s: a face inside the pit has blue %d: too dark to see", name, m.Colors[i*4+2])
				}
			}
		}
		if checked == 0 {
			t.Fatalf("%s: found no faces inside the pit", name)
		}
	}
}
