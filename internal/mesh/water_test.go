package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// facesTowards gives the vertices of the faces of m whose normal is n, as
// positions relative to the chunk, and their texture coordinates.
func facesTowards(m *Mesh, n vec) (pos []vec, uv [][2]float32) {
	for i := 0; i < m.VertexCount(); i++ {
		if (vec{m.Normals[i*3], m.Normals[i*3+1], m.Normals[i*3+2]}) == n {
			pos = append(pos, vertex(m, i))
			uv = append(uv, [2]float32{m.UVs[i*2], m.UVs[i*2+1]})
		}
	}
	return pos, uv
}

// Flowing water is drawn as deep as it is (#388): its surface is lower the
// shallower it is, and its sides reach only that high.
func TestFlowingWaterIsDrawnAsDeepAsItIs(t *testing.T) {
	a := [3]int{40, 40, 40}
	m := build(t, worldWith(t, map[[3]int]world.BlockID{a: world.Flow3, {40, 39, 40}: world.Stone}), a)
	ly := float32(a[1] % cs)
	top, _ := facesTowards(&m.Water, vec{0, 1, 0})
	if len(top) != vertsPerFace {
		t.Fatalf("%d top vertices, want one face", len(top))
	}
	for _, p := range top {
		if p[1] != ly+3.0/8 {
			t.Fatalf("the surface of water 3 deep is at %v, want %v", p[1]-ly, 3.0/8)
		}
	}
	side, uv := facesTowards(&m.Water, vec{1, 0, 0})
	if len(side) != vertsPerFace {
		t.Fatalf("%d side vertices, want one face", len(side))
	}
	_, v0, _, v1 := atlas.UV(world.TileFlowDown)
	for i, p := range side {
		if p[1] != ly && p[1] != ly+3.0/8 {
			t.Errorf("a side of water 3 deep reaches %v up the block", p[1]-ly)
		}
		// The tile is cut, not squeezed: the top of the face is 3/8 of
		// the way up the tile.
		want := v1 + (v0-v1)*(p[1]-ly)
		if d := uv[i][1] - want; d > 1e-6 || d < -1e-6 {
			t.Errorf("a side's v at %v up is %v, want %v", p[1]-ly, uv[i][1], want)
		}
	}
	// Still water is a whole block, as before.
	still := build(t, worldWith(t, map[[3]int]world.BlockID{a: world.Water}), a)
	top, _ = facesTowards(&still.Water, vec{0, 1, 0})
	for _, p := range top {
		if p[1] != ly+1 {
			t.Fatalf("still water's surface is at %v, want 1", p[1]-ly)
		}
	}
}

// Beside shallower water, only the band between the two surfaces shows;
// beside water as deep or deeper, nothing does.
func TestWaterShowsTheStepToShallowerWater(t *testing.T) {
	a, east := [3]int{40, 40, 40}, [3]int{41, 40, 40}
	m := build(t, worldWith(t, map[[3]int]world.BlockID{a: world.Flow7, east: world.Flow4}), a)
	ly := float32(a[1] % cs)
	band := facesTowards2(&m.Water, vec{1, 0, 0}, float32(a[0]%cs)+1)
	if len(band) != vertsPerFace {
		t.Fatalf("%d vertices between the two, want one face", len(band))
	}
	for _, p := range band {
		if p[1] != ly+4.0/8 && p[1] != ly+7.0/8 {
			t.Errorf("the step reaches %v up the block, want 4/8 to 7/8", p[1]-ly)
		}
	}
	for _, p := range facesTowards2(&m.Water, vec{-1, 0, 0}, float32(east[0]%cs)) {
		t.Errorf("the shallower water shows a face towards the deeper at %v", p)
	}
}

// facesTowards2 is facesTowards for the faces in the plane x = at.
func facesTowards2(m *Mesh, n vec, at float32) []vec {
	var out []vec
	pos, _ := facesTowards(m, n)
	for _, p := range pos {
		if p[0] == at {
			out = append(out, p)
		}
	}
	return out
}

// The top of flowing water shows the way it runs: towards the side where
// it is lowest.
func TestFlowingWaterShowsTheWayItRuns(t *testing.T) {
	a := [3]int{40, 40, 40}
	for _, c := range []struct {
		lower [3]int
		tile  world.Tile
	}{
		{[3]int{41, 40, 40}, world.TileFlowRight},
		{[3]int{39, 40, 40}, world.TileFlowLeft},
		{[3]int{40, 40, 41}, world.TileFlowDown},
		{[3]int{40, 40, 39}, world.TileFlowUp},
	} {
		blocks := map[[3]int]world.BlockID{}
		for _, d := range [][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}} {
			blocks[[3]int{a[0] + d[0], a[1], a[2] + d[2]}] = world.Flow5
		}
		blocks[a], blocks[c.lower] = world.Flow5, world.Flow2
		m := build(t, worldWith(t, blocks), a)
		u0, v0, u1, v1 := atlas.UV(c.tile)
		_, uv := facesTowards(&m.Water, vec{0, 1, 0})
		found := false
		for _, p := range uv {
			found = found || (p[0] >= u0 && p[0] <= u1 && p[1] >= v0 && p[1] <= v1)
		}
		if !found {
			t.Errorf("water running towards %v has no top with tile %d", c.lower, c.tile)
		}
	}
}

// A parted neighbour reveals only water that is really present: no side
// appears through a hole above a shallow flow, and a hole above it reveals
// the surface at the flow's height rather than at the top of the block.
func TestShallowWaterShowsAtItsHeightThroughAPartedNeighbour(t *testing.T) {
	a := [3]int{40, 40, 40}
	t.Run("side", func(t *testing.T) {
		east := [3]int{a[0] + 1, a[1], a[2]}
		w := worldWith(t, map[[3]int]world.BlockID{a: world.Flow3, east: world.Stone})
		w.Carve(east[0], east[1], east[2], func(_, sy, _ int) bool { return sy >= world.Parts/2 })
		m := build(t, w, a)
		if got := facesTowards2(&m.Water, vec{1, 0, 0}, float32(a[0]%cs)+1); len(got) != 0 {
			t.Fatalf("water has %d vertices through holes above its surface, want none", len(got))
		}
	})
	t.Run("top", func(t *testing.T) {
		above := [3]int{a[0], a[1] + 1, a[2]}
		w := worldWith(t, map[[3]int]world.BlockID{a: world.Flow3, above: world.Stone})
		w.Carve(above[0], above[1], above[2], func(_, sy, _ int) bool { return sy == 0 })
		m := build(t, w, a)
		top, _ := facesTowards(&m.Water, vec{0, 1, 0})
		if len(top) != world.Parts*world.Parts*vertsPerFace {
			t.Fatalf("%d surface vertices through the chipped block, want %d", len(top), world.Parts*world.Parts*vertsPerFace)
		}
		want := float32(a[1]%cs) + 3.0/8
		for _, p := range top {
			if p[1] != want {
				t.Fatalf("the surface through the chipped block is at %v, want %v", p[1], want)
			}
		}
	})
}
