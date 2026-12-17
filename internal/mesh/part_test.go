package mesh

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const small = world.Parts

func topHalfGone(_, sy, _ int) bool { return sy >= small/2 }

// unmerged has addPart give each small face on its own until the test
// ends, so faces can be counted.
func unmerged(t *testing.T) {
	t.Helper()
	mergeParts = false
	t.Cleanup(func() { mergeParts = true })
}

// smallFaces counts the faces of small cubes a mesh of parted blocks
// covers: the area of its squares, in small faces.
func smallFaces(m *Mesh) int {
	total := 0.0
	for i := 0; i < m.VertexCount(); i += vertsPerFace {
		a, b, c := vertex(m, i), vertex(m, i+1), vertex(m, i+2)
		total += length(sub(b, a)) * length(sub(c, b)) * small * small
	}
	return int(math.Round(total))
}

func length(v vec) float64 {
	return math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2]))
}

func TestAPartedBlockIsDrawnAsItsSmallCubes(t *testing.T) {
	for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
		w := worldWith(t, map[[3]int]world.BlockID{{40, 10, 40}: world.Stone})
		w.Carve(40, 10, 40, topHalfGone)
		m := build(w, 1, 0, 1).Opaque
		// Half a block, in the open: a top and a bottom of 8 by 8 small
		// squares, and four sides of 8 by 4.
		if want := 2*small*small + 4*small*small/2; smallFaces(&m) != want {
			t.Errorf("%s: %d small faces, want %d", name, smallFaces(&m), want)
		}
		for i := 0; i < m.VertexCount(); i++ {
			v := vertex(&m, i)
			if v[0] < 8 || v[0] > 9 || v[1] < 10 || v[1] > 10.5 || v[2] < 8 || v[2] > 9 {
				t.Fatalf("%s: vertex %d at %v is outside the half block that is left", name, i, v)
			}
			// The cut top shows the inside of the stone; the rest its own
			// tile.
			want := world.TileStone
			if m.Normals[i*3+1] > 0.5 {
				want = world.TileStoneExposed
			}
			u0, v0, u1, v1 := atlas.UV(want)
			if u, vv := m.UVs[i*2], m.UVs[i*2+1]; u < u0 || u > u1 || vv < v0 || vv > v1 {
				t.Fatalf("%s: vertex %d has its texture outside tile %d", name, i, want)
			}
		}
		checkShape(t, &m)
	}
}

func TestSmallCubesAreHiddenAndShownLikeBlocks(t *testing.T) {
	unmerged(t)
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
		area := smallFaces(&Mesh{Positions: m.Positions[i*3 : (i+vertsPerFace)*3]})
		tops += area
		if u, v := m.UVs[i*2], m.UVs[i*2+1]; u >= du0 && u <= du1 && v >= dv0 && v <= dv1 {
			earth += area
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

// covered lists the small faces a mesh covers, each with the place on the
// texture and the colour at its middle, so two meshes can be compared
// face by face however their squares are cut.
func covered(t *testing.T, m *Mesh) map[string]int {
	t.Helper()
	out := map[string]int{}
	for i := 0; i < m.VertexCount(); i += vertsPerFace {
		p0, p1, p2 := vertex(m, i), vertex(m, i+1), vertex(m, i+2)
		e1, e2 := sub(p1, p0), sub(p2, p1)
		uv := func(k int) [2]float32 { return [2]float32{m.UVs[(i+k)*2], m.UVs[(i+k)*2+1]} }
		t0, t1, t2 := uv(0), uv(1), uv(2)
		steps := func(e vec) int { return int(math.Round(length(e) * small)) }
		na, nb := steps(e1), steps(e2)
		for a := 0; a < na; a++ {
			for b := 0; b < nb; b++ {
				fa, fb := (float32(a)+0.5)/float32(na), (float32(b)+0.5)/float32(nb)
				var at vec
				for k := 0; k < 3; k++ {
					at[k] = p0[k] + e1[k]*fa + e2[k]*fb
				}
				u := t0[0] + (t1[0]-t0[0])*fa + (t2[0]-t1[0])*fb
				v := t0[1] + (t1[1]-t0[1])*fa + (t2[1]-t1[1])*fb
				key := fmt.Sprintf("%.4f %.4f %.4f n%v,%v,%v uv %.5f %.5f c%v",
					at[0], at[1], at[2], m.Normals[i*3], m.Normals[i*3+1], m.Normals[i*3+2], u, v, m.Colors[i*4:i*4+4])
				out[key]++
			}
		}
	}
	return out
}

// TestJoinedSmallFacesLookTheSame: joining the faces of small cubes side by
// side covers the same small faces, with the same piece of texture and the
// same colour, as drawing each on its own, in both looks; and a carved top
// takes far fewer vertices.
func TestJoinedSmallFacesLookTheSame(t *testing.T) {
	for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
		w := ground(t, world.Grass, 10)
		whole := build(w, 3, 0, 3).Opaque.VertexCount()
		// A carved top as the shield slam leaves it: an ellipse of one
		// layer over 4 by 3 blocks, two layers in its middle.
		for x := 100; x < 104; x++ {
			for z := 100; z < 103; z++ {
				var top, second uint64
				for c := 0; c < 64; c++ {
					ex := (float64(x-100) + (float64(c%8)+0.5)/8 - 2) / 1.75
					ez := (float64(z-100) + (float64(c/8)+0.5)/8 - 1.5) / 1.25
					if r := ex*ex + ez*ez; r < 1 {
						top |= 1 << c
						if r < 0.4 {
							second |= 1 << c
						}
					}
				}
				w.SetTopLayers(x, 10, z, top, second)
			}
		}
		joined := build(w, 3, 0, 3).Opaque
		mergeParts = false
		each := build(w, 3, 0, 3).Opaque
		mergeParts = true
		a, b := covered(t, &joined), covered(t, &each)
		if len(a) != len(b) {
			t.Fatalf("%s: joined faces cover %d small faces, each on its own %d", name, len(a), len(b))
		}
		for k, n := range b {
			if a[k] != n {
				t.Fatalf("%s: small face %s: joined %d, each on its own %d", name, k, a[k], n)
			}
		}
		checkShape(t, &joined)
		// The vertices the carve adds to the chunk.
		j, e := joined.VertexCount()-whole, each.VertexCount()-whole
		if j*3 > e {
			t.Errorf("%s: the carve adds %d vertices joined, %d each on its own: want under a third", name, j, e)
		}
		t.Logf("%s: the carve adds %d vertices joined, %d each on its own", name, j, e)
	}
}

// tilesOf gives the tiles a mesh's faces show, by the place of each face's
// middle, rounded to 1/16 block, and its normal.
func tilesOf(m *Mesh) map[[6]float32]world.Tile {
	out := map[[6]float32]world.Tile{}
	for i := 0; i < m.VertexCount(); i += vertsPerFace {
		var mid vec
		for k := 0; k < vertsPerFace; k++ {
			v := vertex(m, i+k)
			for a := range mid {
				mid[a] += v[a] / vertsPerFace
			}
		}
		var u, v float32
		for k := 0; k < vertsPerFace; k++ {
			u += m.UVs[(i+k)*2] / vertsPerFace
			v += m.UVs[(i+k)*2+1] / vertsPerFace
		}
		tile := world.TileMissing
		for t := world.Tile(0); t < world.TileCount; t++ {
			if u0, v0, u1, v1 := atlas.UV(t); u >= u0 && u <= u1 && v >= v0 && v <= v1 {
				tile = t
			}
		}
		r := func(f float32) float32 { return float32(math.Round(float64(f)*16)) / 16 }
		out[[6]float32{r(mid[0]), r(mid[1]), r(mid[2]), m.Normals[i*3], m.Normals[i*3+1], m.Normals[i*3+2]}] = tile
	}
	return out
}

// TestLaidBareFacesShowTheInside: the faces a carve lays bare show what
// the block is made of: the exposed tile of sand, dirt and stone, earth
// for grass. That is the cut floor, the cut's walls inside the block, the
// walls where it meets the block beside it, and the face of a whole block
// beside the cut. A face that meets the air as it always did keeps the
// block's own tile.
func TestLaidBareFacesShowTheInside(t *testing.T) {
	for _, c := range []struct {
		block world.BlockID
		top   world.Tile // the tile of the top that was never cut
		side  world.Tile // the tile of an outer side in the open
		cut   world.Tile
	}{
		{world.Sand, world.TileSand, world.TileSand, world.TileSandExposed},
		{world.Dirt, world.TileDirt, world.TileDirt, world.TileDirtExposed},
		{world.Stone, world.TileStone, world.TileStone, world.TileStoneExposed},
		{world.Grass, world.TileGrassTop, world.TileGrassSide, world.TileDirt},
		{world.Brick, world.TileBrick, world.TileBrick, world.TileBrick},
	} {
		for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
			unmerged(t)
			// Two blocks side by side along X, and a third beside the
			// first along Z. The west block loses its top layer's east
			// half: a step down to the east block, which stays whole.
			w := worldWith(t, map[[3]int]world.BlockID{{40, 10, 40}: c.block, {41, 10, 40}: c.block, {40, 10, 41}: c.block})
			w.Carve(40, 10, 40, func(sx, sy, _ int) bool { return sy == small-1 && sx >= small/2 })
			m := build(w, 1, 0, 1).Opaque
			got := tilesOf(&m)
			const s = 1.0 / small
			check := func(what string, at [6]float32, want world.Tile) {
				t.Helper()
				if tile, ok := got[at]; !ok {
					t.Errorf("%v %s: no face %s at %v", c.block, name, what, at)
				} else if tile != want {
					t.Errorf("%v %s: %s shows tile %d, want %d", c.block, name, what, tile, want)
				}
			}
			// In chunk (1, 0, 1), block (40, 10, 40) is at (8, 10, 8).
			check("the cut floor", [6]float32{8 + 5*s - s/2, 11 - s, 8 + s/2, 0, 1, 0}, c.cut)
			check("the old top", [6]float32{8 + s/2, 11, 8 + s/2, 0, 1, 0}, c.top)
			check("the cut's wall inside the block", [6]float32{8 + 0.5, 11 - s/2, 8 + s/2, 1, 0, 0}, c.cut)
			check("the whole block's face beside the cut", [6]float32{9, 10.5, 8.5, -1, 0, 0}, c.cut)
			check("an outer side in the open", [6]float32{8 + s/2, 11 - s/2, 8, 0, 0, -1}, c.side)
		}
	}
}
