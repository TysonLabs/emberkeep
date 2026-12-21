package mesh

import (
	"context"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	vertsPerFace = 6
	cs           = world.ChunkSize
)

func faces(m *Mesh) int { return m.VertexCount() / vertsPerFace }

func checkShape(t *testing.T, m *Mesh) {
	t.Helper()
	n := m.VertexCount()
	if len(m.Positions) != n*3 || len(m.UVs) != n*2 || len(m.Repeats) != n*2 || len(m.Normals) != n*3 || len(m.Colors) != n*4 || n%vertsPerFace != 0 {
		t.Fatalf("inconsistent mesh: %d positions, %d uvs, %d normals, %d colours",
			len(m.Positions), len(m.UVs), len(m.Normals), len(m.Colors))
	}
}

// worldWith returns a world holding the given blocks at world coordinates.
func worldWith(t *testing.T, blocks map[[3]int]world.BlockID) *world.World {
	t.Helper()
	w := new(world.World)
	for p, b := range blocks {
		if !w.Set(p[0], p[1], p[2], b) {
			t.Fatalf("test block %v is outside the world", p)
		}
	}
	return w
}

// build meshes the chunk that holds world position p.
func build(t *testing.T, w *world.World, p [3]int) *ChunkMesh {
	t.Helper()
	m := Build(w, p[0]/cs, p[1]/cs, p[2]/cs)
	checkShape(t, &m.Opaque)
	checkShape(t, &m.Water)
	return m
}

func TestEmptyChunkHasNoFaces(t *testing.T) {
	m := build(t, new(world.World), [3]int{40, 40, 40})
	if m.Opaque.VertexCount() != 0 || m.Water.VertexCount() != 0 {
		t.Errorf("empty chunk gave %d opaque and %d water vertices", m.Opaque.VertexCount(), m.Water.VertexCount())
	}
}

func TestChunkOutsideWorldIsEmpty(t *testing.T) {
	w := worldWith(t, map[[3]int]world.BlockID{{0, 0, 0}: world.Stone})
	for _, c := range [][3]int{{-1, 0, 0}, {0, world.WorldChunksY, 0}, {0, 0, world.WorldChunksZ}} {
		m := Build(w, c[0], c[1], c[2])
		if m == nil || m.Opaque.VertexCount() != 0 || m.Water.VertexCount() != 0 {
			t.Errorf("chunk %v outside the world is not an empty mesh", c)
		}
	}
}

func TestFaceCounts(t *testing.T) {
	unjoined(t) // counts each block's faces

	a := [3]int{40, 40, 40} // well inside the world and inside one chunk
	lastY := world.WorldSizeY - 1
	cases := []struct {
		name   string
		blocks map[[3]int]world.BlockID
		at     [3]int
		want   int
	}{
		{"single block", map[[3]int]world.BlockID{a: world.Stone}, a, 6},
		{"two touching blocks hide the shared faces",
			map[[3]int]world.BlockID{a: world.Stone, {41, 40, 40}: world.Stone}, a, 10},
		{"a neighbour across a chunk border in x hides the face",
			map[[3]int]world.BlockID{{cs - 1, 40, 40}: world.Stone, {cs, 40, 40}: world.Stone}, [3]int{cs - 1, 40, 40}, 5},
		{"and on the other side of that border",
			map[[3]int]world.BlockID{{cs - 1, 40, 40}: world.Stone, {cs, 40, 40}: world.Stone}, [3]int{cs, 40, 40}, 5},
		{"a neighbour across a chunk border in y hides the face",
			map[[3]int]world.BlockID{{40, cs - 1, 40}: world.Stone, {40, cs, 40}: world.Stone}, [3]int{40, cs, 40}, 5},
		{"a neighbour across a chunk border in z hides the face",
			map[[3]int]world.BlockID{{40, 40, cs - 1}: world.Stone, {40, 40, cs}: world.Stone}, [3]int{40, 40, cs - 1}, 5},
		{"the world's bottom face is not drawn", map[[3]int]world.BlockID{{40, 0, 40}: world.Stone}, [3]int{40, 0, 40}, 5},
		{"the world's outer wall is not drawn", map[[3]int]world.BlockID{{0, 40, 40}: world.Stone}, [3]int{0, 40, 40}, 5},
		{"nor the wall on the far side",
			map[[3]int]world.BlockID{{40, 40, world.WorldSizeZ - 1}: world.Stone}, [3]int{40, 40, world.WorldSizeZ - 1}, 5},
		{"a bottom corner hides three faces", map[[3]int]world.BlockID{{0, 0, 0}: world.Stone}, [3]int{0, 0, 0}, 3},
		{"the world's top face is drawn", map[[3]int]world.BlockID{{40, lastY, 40}: world.Stone}, [3]int{40, lastY, 40}, 6},
	}
	for _, tc := range cases {
		m := build(t, worldWith(t, tc.blocks), tc.at)
		if got := faces(&m.Opaque); got != tc.want {
			t.Errorf("%s: %d faces, want %d", tc.name, got, tc.want)
		}
		if m.Water.VertexCount() != 0 {
			t.Errorf("%s: stone produced water faces", tc.name)
		}
	}
}

func TestFullChunkInsideSolidGroundHasNoFaces(t *testing.T) {
	unjoined(t) // counts each block's faces
	w := new(world.World)
	// Fill a 3×3×3 block of chunks; the middle one is buried on every side.
	for x := 0; x < 3*cs; x++ {
		for y := 0; y < 3*cs; y++ {
			for z := 0; z < 3*cs; z++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	if got := faces(&Build(w, 1, 1, 1).Opaque); got != 0 {
		t.Errorf("buried chunk has %d faces, want 0", got)
	}
	// The chunk above it has only its top surface exposed.
	if got := faces(&Build(w, 1, 2, 1).Opaque); got != cs*cs {
		t.Errorf("top chunk has %d faces, want %d", got, cs*cs)
	}
}

func TestWater(t *testing.T) {
	unjoined(t) // counts each block's faces
	a, east, up := [3]int{40, 40, 40}, [3]int{41, 40, 40}, [3]int{40, 41, 40}

	alone := build(t, worldWith(t, map[[3]int]world.BlockID{a: world.Water}), a)
	if faces(&alone.Water) != 6 || alone.Opaque.VertexCount() != 0 {
		t.Fatalf("lone water block: %d water faces and %d opaque vertices, want 6 and 0",
			faces(&alone.Water), alone.Opaque.VertexCount())
	}
	for i := 0; i < alone.Water.VertexCount(); i++ {
		if got := alone.Water.Colors[i*4+3]; got != waterAlpha {
			t.Fatalf("water vertex %d has alpha %d, want %d", i, got, waterAlpha)
		}
	}
	u0, v0, u1, v1 := atlas.UV(world.TileWater)
	for i := 0; i < alone.Water.VertexCount(); i++ {
		if u, v := alone.Water.UVs[i*2], alone.Water.UVs[i*2+1]; u < u0 || u > u1 || v < v0 || v > v1 {
			t.Fatalf("water vertex %d uv (%v,%v) is outside the water tile", i, u, v)
		}
	}

	// Two water blocks: no face between them.
	pair := build(t, worldWith(t, map[[3]int]world.BlockID{a: world.Water, east: world.Water}), a)
	if got := faces(&pair.Water); got != 10 {
		t.Errorf("two water blocks: %d faces, want 10", got)
	}

	// Water beside stone: the stone face shows through the water, and the
	// water has no face against the stone.
	shore := build(t, worldWith(t, map[[3]int]world.BlockID{a: world.Water, east: world.Stone}), a)
	if got := faces(&shore.Water); got != 5 {
		t.Errorf("water beside stone: %d water faces, want 5", got)
	}
	if got := faces(&shore.Opaque); got != 6 {
		t.Errorf("stone beside water: %d stone faces, want 6", got)
	}

	// Water under water: only the upper block has a top face.
	deep := build(t, worldWith(t, map[[3]int]world.BlockID{a: world.Water, up: world.Water}), a)
	tops := 0
	for i := 0; i < deep.Water.VertexCount(); i += vertsPerFace {
		if deep.Water.Normals[i*3+1] == 1 {
			tops++
			if y := deep.Water.Positions[i*3+1]; y != float32(up[1]%cs+1) {
				t.Errorf("water top face at local y=%v, want the upper block's top", y)
			}
		}
	}
	if tops != 1 {
		t.Errorf("stacked water has %d top faces, want 1", tops)
	}
}

func vertex(m *Mesh, i int) vec {
	return vec{m.Positions[i*3], m.Positions[i*3+1], m.Positions[i*3+2]}
}

func sub(a, b vec) vec { return vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }

func cross(a, b vec) vec {
	return vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// Every triangle must face outwards: its counter-clockwise normal equals the
// stored normal, and it lies on the matching side of the block. Positions are
// relative to the chunk, not the world.
func TestTrianglesFaceOutwards(t *testing.T) {
	p := [3]int{cs + 3, 2*cs + 4, 3*cs + 5} // local (3,4,5) in chunk (1,2,3)
	m := &build(t, worldWith(t, map[[3]int]world.BlockID{p: world.Stone}), p).Opaque
	if faces(m) != 6 {
		t.Fatalf("%d faces, want 6", faces(m))
	}
	centre := vec{3.5, 4.5, 5.5}
	seen := map[vec]bool{}
	for tri := 0; tri < m.VertexCount()/3; tri++ {
		a, b, c := vertex(m, tri*3), vertex(m, tri*3+1), vertex(m, tri*3+2)
		n := vec{m.Normals[tri*9], m.Normals[tri*9+1], m.Normals[tri*9+2]}
		seen[n] = true
		// Each triangle is half a unit square, so its cross product is the
		// unit normal exactly.
		if got := cross(sub(b, a), sub(c, a)); got != n {
			t.Errorf("triangle %d: winding normal %v, stored normal %v", tri, got, n)
		}
		for _, v := range []vec{a, b, c} {
			d := sub(v, centre)
			if along := d[0]*n[0] + d[1]*n[1] + d[2]*n[2]; along != 0.5 {
				t.Errorf("triangle %d: vertex %v is %v along the normal, want 0.5", tri, v, along)
			}
			for axis := 0; axis < 3; axis++ {
				if d[axis] != 0.5 && d[axis] != -0.5 {
					t.Errorf("triangle %d: vertex %v is not a corner of the block at chunk-local (3,4,5)", tri, v)
				}
			}
		}
	}
	if len(seen) != 6 {
		t.Errorf("%d distinct face normals, want 6", len(seen))
	}
}

func TestBlockTextures(t *testing.T) {
	cases := []struct {
		block             world.BlockID
		top, side, bottom world.Tile
	}{
		{world.Grass, world.TileGrassTop, world.TileGrassSide, world.TileDirt},
		{world.Log, world.TileLogTop, world.TileLogSide, world.TileLogTop},
		{world.Leaves, world.TileLeaves, world.TileLeaves, world.TileLeaves},
	}
	p := [3]int{33, 33, 33} // local (1,1,1)
	for _, tc := range cases {
		m := &build(t, worldWith(t, map[[3]int]world.BlockID{p: tc.block}), p).Opaque
		if faces(m) != 6 {
			t.Fatalf("%v: %d faces, want 6", tc.block, faces(m))
		}
		for f := 0; f < faces(m); f++ {
			first := f * vertsPerFace
			ny := m.Normals[first*3+1]
			want := tc.side
			switch ny {
			case 1:
				want = tc.top
			case -1:
				want = tc.bottom
			}
			u0, v0, u1, v1 := atlas.UV(want)
			usedU, usedV := map[float32]bool{}, map[float32]bool{}
			for i := first; i < first+vertsPerFace; i++ {
				u, v := m.UVs[i*2], m.UVs[i*2+1]
				if (u != u0 && u != u1) || (v != v0 && v != v1) {
					t.Fatalf("%v face %d: uv (%v,%v) is not a corner of tile %d", tc.block, f, u, v, want)
				}
				usedU[u], usedV[v] = true, true
				// On a side face the top of the image must be at the top of the block.
				if ny == 0 {
					high := m.Positions[i*3+1] == 2
					if high != (v == v0) {
						t.Errorf("%v face %d: vertex at y=%v has v=%v; the texture is upside down", tc.block, f, m.Positions[i*3+1], v)
					}
				}
			}
			if len(usedU) != 2 || len(usedV) != 2 {
				t.Errorf("%v face %d does not span its whole tile", tc.block, f)
			}
		}
	}
}

func TestUnknownBlockIsDrawnAsMissing(t *testing.T) {
	p := [3]int{33, 33, 33}
	m := build(t, worldWith(t, map[[3]int]world.BlockID{p: world.BlockID(200)}), p)
	if faces(&m.Opaque) != 6 || m.Water.VertexCount() != 0 {
		t.Fatalf("unknown block gave %d opaque faces and %d water vertices, want 6 and 0",
			faces(&m.Opaque), m.Water.VertexCount())
	}
	u0, v0, u1, v1 := atlas.UV(world.TileMissing)
	for i := 0; i < m.Opaque.VertexCount(); i++ {
		u, v := m.Opaque.UVs[i*2], m.Opaque.UVs[i*2+1]
		if u < u0 || u > u1 || v < v0 || v > v1 {
			t.Fatalf("vertex %d uv (%v,%v) is outside the missing tile", i, u, v)
		}
	}
}

func TestFacesAreShadedByDirection(t *testing.T) {
	p := [3]int{33, 33, 33}
	m := &build(t, worldWith(t, map[[3]int]world.BlockID{p: world.Stone}), p).Opaque
	shade := map[float32]uint8{}
	for i := 0; i < m.VertexCount(); i++ {
		if m.Colors[i*4+3] != 255 {
			t.Fatalf("vertex %d is not opaque", i)
		}
		if ny := m.Normals[i*3+1]; ny != 0 {
			shade[ny] = m.Colors[i*4]
		}
	}
	if shade[1] <= shade[-1] {
		t.Errorf("top shade %d is not brighter than bottom shade %d", shade[1], shade[-1])
	}
}

// asyncWorld is a small scene spread over several chunks.
func asyncWorld(t *testing.T) (*world.World, [][3]int) {
	w := worldWith(t, map[[3]int]world.BlockID{
		{5, 5, 5}: world.Stone, {cs - 1, 5, 5}: world.Grass, {cs, 5, 5}: world.Dirt,
		{cs + 9, 5, 5}: world.Water, {5, cs + 2, 5}: world.Leaves, {5, 5, 2*cs + 1}: world.Log,
	})
	var chunks [][3]int
	for cx := 0; cx < 3; cx++ {
		for cy := 0; cy < 2; cy++ {
			for cz := 0; cz < 3; cz++ {
				chunks = append(chunks, [3]int{cx, cy, cz})
			}
		}
	}
	return w, chunks
}

func TestBuildAsyncMatchesBuild(t *testing.T) {
	w, chunks := asyncWorld(t)
	for _, workers := range []int{0, 1, 4, 64} {
		got := map[[3]int]*ChunkMesh{}
		for r := range BuildAsync(context.Background(), w, chunks, workers) {
			key := [3]int{r.CX, r.CY, r.CZ}
			if got[key] != nil {
				t.Fatalf("%d workers: chunk %v was meshed twice", workers, key)
			}
			got[key] = r.Mesh
		}
		if len(got) != len(chunks) {
			t.Fatalf("%d workers: %d results, want %d", workers, len(got), len(chunks))
		}
		withFaces := 0
		for _, c := range chunks {
			want := Build(w, c[0], c[1], c[2])
			if !reflect.DeepEqual(got[c], want) {
				t.Errorf("%d workers: chunk %v differs from Build", workers, c)
			}
			if want.Opaque.VertexCount()+want.Water.VertexCount() > 0 {
				withFaces++
			}
		}
		if withFaces < 4 {
			t.Fatalf("only %d chunks have faces, so the comparison proves little", withFaces)
		}
	}
}

func TestBuildAsyncKeepsOrderWithOneWorker(t *testing.T) {
	w, chunks := asyncWorld(t)
	i := 0
	for r := range BuildAsync(context.Background(), w, chunks, 1) {
		if got := [3]int{r.CX, r.CY, r.CZ}; got != chunks[i] {
			t.Fatalf("result %d is chunk %v, want %v", i, got, chunks[i])
		}
		i++
	}
}

func TestBuildAsyncStopsWhenCancelled(t *testing.T) {
	w, chunks := asyncWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	n := 0
	for range BuildAsync(ctx, w, chunks, 4) {
		n++
	}
	if n != 0 {
		t.Errorf("%d chunks were meshed after the context was cancelled, want 0", n)
	}
	if n := len(BuildAsync(context.Background(), w, nil, 4)); n != 0 {
		t.Errorf("no chunks gave %d results", n)
	}
}

// A banner's faces carry mesh.BannerAlpha, for the wind in the block
// shader (#369 K11), and are never joined: a wall of banner blocks gives
// a face for each block, while the stone beside it joins.
func TestABannersFacesSwayOnTheirOwn(t *testing.T) {
	blocks := map[[3]int]world.BlockID{}
	for y := range 3 {
		for x := range 2 {
			// Away from the world's edges, where faces are not drawn.
			blocks[[3]int{x + 1, y + 1, 1}] = world.Banner
			blocks[[3]int{x + 5, y + 1, 1}] = world.Stone
		}
	}
	m := Build(worldWith(t, blocks), 0, 0, 0)
	banner, stone := 0, 0
	for i := 0; i < m.Opaque.VertexCount(); i += vertsPerFace {
		alpha := m.Opaque.Colors[i*4+3]
		if m.Opaque.Positions[i*3] < 5 {
			banner++
			if alpha != BannerAlpha {
				t.Errorf("a banner face has alpha %d, want %d", alpha, BannerAlpha)
			}
		} else {
			stone++
			if alpha != 255 {
				t.Errorf("a stone face has alpha %d, want 255", alpha)
			}
		}
	}
	// A 2 by 3 by 1 wall has 2*(2*3) + 2*(3*1) + 2*(2*1) = 22 block faces.
	if banner != 22 {
		t.Errorf("the banners have %d faces, want one for each of their 22 block faces", banner)
	}
	if stone >= 22 {
		t.Errorf("the stone has %d faces: its faces should join", stone)
	}
}

// Blue cloth hangs in the wind too (the yard's banners, K5), while cloth
// laid on stone, as the Great Hall's aisle (K6), lies still.
func TestOnlyClothThatHangsFreeSways(t *testing.T) {
	blocks := map[[3]int]world.BlockID{}
	for x := range 2 {
		blocks[[3]int{x + 1, 3, 1}] = world.BannerBlue // hanging over air
		blocks[[3]int{x + 1, 2, 1}] = world.BannerBlue
		blocks[[3]int{x + 5, 1, 1}] = world.Stone // a floor and cloth on it
		blocks[[3]int{x + 5, 2, 1}] = world.Banner
	}
	m := Build(worldWith(t, blocks), 0, 0, 0)
	for i := 0; i < m.Opaque.VertexCount(); i += vertsPerFace {
		x, y := m.Opaque.Positions[i*3], m.Opaque.Positions[i*3+1]
		alpha := m.Opaque.Colors[i*4+3]
		switch {
		case x < 4 && alpha != BannerAlpha:
			t.Errorf("hanging blue cloth at %g, %g has alpha %d, want %d", x, y, alpha, BannerAlpha)
		case x > 4 && alpha != 255:
			t.Errorf("cloth or stone on the floor at %g, %g has alpha %d, want 255", x, y, alpha)
		}
	}
}
