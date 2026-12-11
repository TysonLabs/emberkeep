package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const vertsPerFace = 6

func faces(m *Mesh) int { return m.VertexCount() / vertsPerFace }

func checkShape(t *testing.T, m *Mesh) {
	t.Helper()
	n := m.VertexCount()
	if len(m.Positions) != n*3 || len(m.UVs) != n*2 || len(m.Normals) != n*3 || len(m.Colors) != n*4 || n%vertsPerFace != 0 {
		t.Fatalf("inconsistent mesh: %d positions, %d uvs, %d normals, %d colours",
			len(m.Positions), len(m.UVs), len(m.Normals), len(m.Colors))
	}
}

func TestEmptyChunkHasNoFaces(t *testing.T) {
	m := Build(new(world.Chunk))
	checkShape(t, m)
	if m.VertexCount() != 0 {
		t.Errorf("empty chunk gave %d vertices", m.VertexCount())
	}
}

func TestFaceCounts(t *testing.T) {
	single := new(world.Chunk)
	single.Set(5, 5, 5, world.Stone)

	pair := new(world.Chunk)
	pair.Set(5, 5, 5, world.Stone)
	pair.Set(6, 5, 5, world.Stone)

	corner := new(world.Chunk) // on the chunk boundary: all six faces still drawn
	corner.Set(0, 0, 0, world.Stone)

	full := new(world.Chunk)
	for x := 0; x < world.ChunkSize; x++ {
		for y := 0; y < world.ChunkSize; y++ {
			for z := 0; z < world.ChunkSize; z++ {
				full.Set(x, y, z, world.Stone)
			}
		}
	}

	cases := []struct {
		name  string
		chunk *world.Chunk
		want  int
	}{
		{"single block", single, 6},
		{"two touching blocks hide the shared faces", pair, 10},
		{"block in the chunk corner", corner, 6},
		{"full chunk draws only its shell", full, 6 * world.ChunkSize * world.ChunkSize},
	}
	for _, tc := range cases {
		m := Build(tc.chunk)
		checkShape(t, m)
		if got := faces(m); got != tc.want {
			t.Errorf("%s: %d faces, want %d", tc.name, got, tc.want)
		}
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
// stored normal, and it lies on the matching side of the block.
func TestTrianglesFaceOutwards(t *testing.T) {
	c := new(world.Chunk)
	c.Set(3, 4, 5, world.Stone)
	m := Build(c)
	checkShape(t, m)
	if faces(m) != 6 {
		t.Fatalf("%d faces, want 6", faces(m))
	}
	centre := vec{3.5, 4.5, 5.5}
	seen := map[vec]bool{}
	for tri := 0; tri < m.VertexCount()/3; tri++ {
		a, b, cc := vertex(m, tri*3), vertex(m, tri*3+1), vertex(m, tri*3+2)
		n := vec{m.Normals[tri*9], m.Normals[tri*9+1], m.Normals[tri*9+2]}
		seen[n] = true
		// Each triangle is half a unit square, so its cross product is the
		// unit normal exactly.
		if got := cross(sub(b, a), sub(cc, a)); got != n {
			t.Errorf("triangle %d: winding normal %v, stored normal %v", tri, got, n)
		}
		for _, p := range []vec{a, b, cc} {
			d := sub(p, centre)
			if along := d[0]*n[0] + d[1]*n[1] + d[2]*n[2]; along != 0.5 {
				t.Errorf("triangle %d: vertex %v is %v along the normal, want 0.5", tri, p, along)
			}
			for axis := 0; axis < 3; axis++ {
				if d[axis] != 0.5 && d[axis] != -0.5 {
					t.Errorf("triangle %d: vertex %v is not a block corner", tri, p)
				}
			}
		}
	}
	if len(seen) != 6 {
		t.Errorf("%d distinct face normals, want 6", len(seen))
	}
}

func TestGrassBlockTextures(t *testing.T) {
	c := new(world.Chunk)
	c.Set(1, 1, 1, world.Grass)
	m := Build(c)
	checkShape(t, m)
	counts := map[world.Tile]int{}
	for f := 0; f < faces(m); f++ {
		first := f * vertsPerFace
		ny := m.Normals[first*3+1]
		want := world.TileGrassSide
		switch ny {
		case 1:
			want = world.TileGrassTop
		case -1:
			want = world.TileDirt
		}
		counts[want]++
		u0, v0, u1, v1 := atlas.UV(want)
		usedU, usedV := map[float32]bool{}, map[float32]bool{}
		for i := first; i < first+vertsPerFace; i++ {
			u, v := m.UVs[i*2], m.UVs[i*2+1]
			if (u != u0 && u != u1) || (v != v0 && v != v1) {
				t.Fatalf("face %d: uv (%v,%v) is not a corner of tile %d", f, u, v, want)
			}
			usedU[u], usedV[v] = true, true
			// On a side face the top of the image must be at the top of the block.
			if ny == 0 {
				high := m.Positions[i*3+1] == 2
				if high != (v == v0) {
					t.Errorf("face %d: vertex at y=%v has v=%v; the texture is upside down", f, m.Positions[i*3+1], v)
				}
			}
		}
		if len(usedU) != 2 || len(usedV) != 2 {
			t.Errorf("face %d does not span its whole tile", f)
		}
	}
	if counts[world.TileGrassTop] != 1 || counts[world.TileDirt] != 1 || counts[world.TileGrassSide] != 4 {
		t.Errorf("face textures = %v, want 1 top, 1 dirt, 4 sides", counts)
	}
}

func TestUnknownBlockIsDrawnAsMissing(t *testing.T) {
	c := new(world.Chunk)
	c.Set(1, 1, 1, world.BlockID(200))
	m := Build(c)
	checkShape(t, m)
	if faces(m) != 6 {
		t.Fatalf("unknown block gave %d faces, want 6", faces(m))
	}
	u0, v0, u1, v1 := atlas.UV(world.TileMissing)
	for i := 0; i < m.VertexCount(); i++ {
		u, v := m.UVs[i*2], m.UVs[i*2+1]
		if u < u0 || u > u1 || v < v0 || v > v1 {
			t.Fatalf("vertex %d uv (%v,%v) is outside the missing tile", i, u, v)
		}
	}
}

func TestFacesAreShadedByDirection(t *testing.T) {
	c := new(world.Chunk)
	c.Set(1, 1, 1, world.Stone)
	m := Build(c)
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
