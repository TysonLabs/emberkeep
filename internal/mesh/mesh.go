// Package mesh turns chunks into triangles. It draws only the faces that can
// be seen, and it does not depend on a graphics library.
package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// waterAlpha is how see-through water is: 0 is invisible, 255 is solid.
const waterAlpha = 190

// Mesh is a list of triangles, three vertices each, wound counter-clockwise
// when seen from outside the block. Positions are in blocks, relative to the
// chunk's origin.
type Mesh struct {
	Positions []float32 // 3 per vertex
	UVs       []float32 // 2 per vertex
	Normals   []float32 // 3 per vertex
	Colors    []uint8   // 4 per vertex (RGBA); carries the per-face shading
}

// VertexCount returns the number of vertices in the mesh.
func (m *Mesh) VertexCount() int { return len(m.Positions) / 3 }

// ChunkMesh is the two meshes of one chunk. Draw every chunk's Opaque mesh
// first, then every Water mesh with alpha blending.
type ChunkMesh struct {
	Opaque Mesh
	Water  Mesh
}

type vec [3]float32

// side describes one of the six faces of a block. right × up = normal, so the
// corners (0,0) (1,0) (1,1) (0,1) in (right, up) order run counter-clockwise
// when seen from outside.
type side struct {
	normal, right, up vec
	offset            [3]int // neighbour cell in the direction of the normal
	face              world.Face
	shade             uint8 // brightness in the plain look; BuildLit works out its own
}

var sides = [6]side{
	{normal: vec{1, 0, 0}, right: vec{0, 0, -1}, up: vec{0, 1, 0}, offset: [3]int{1, 0, 0}, face: world.FaceSide, shade: 205},
	{normal: vec{-1, 0, 0}, right: vec{0, 0, 1}, up: vec{0, 1, 0}, offset: [3]int{-1, 0, 0}, face: world.FaceSide, shade: 165},
	{normal: vec{0, 1, 0}, right: vec{1, 0, 0}, up: vec{0, 0, -1}, offset: [3]int{0, 1, 0}, face: world.FaceTop, shade: 255},
	{normal: vec{0, -1, 0}, right: vec{1, 0, 0}, up: vec{0, 0, 1}, offset: [3]int{0, -1, 0}, face: world.FaceBottom, shade: 120},
	{normal: vec{0, 0, 1}, right: vec{1, 0, 0}, up: vec{0, 1, 0}, offset: [3]int{0, 0, 1}, face: world.FaceSide, shade: 185},
	{normal: vec{0, 0, -1}, right: vec{-1, 0, 0}, up: vec{0, 1, 0}, offset: [3]int{0, 0, -1}, face: world.FaceSide, shade: 225},
}

// corners of a face in (right, up) units, as two counter-clockwise triangles.
var corners = [6][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 0}, {1, 1}, {0, 1}}

// faceVisible reports whether block b shows the face that points at the
// neighbour cell (x, y, z), given in world coordinates.
//
// The world's bottom and its four outer walls are never drawn: nobody is meant
// to see the world from below or from outside. The top is open sky.
func faceVisible(w *world.World, b world.BlockID, x, y, z int) bool {
	if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
		return false
	}
	neighbour := w.At(x, y, z)
	if b.Opaque() {
		// A block that has lost pieces no longer hides its neighbours.
		return !neighbour.Opaque() || w.PartAt(x, y, z) != nil
	}
	// Water shows a face only against air, so the inside of a lake has none.
	return neighbour == world.Air
}

// faceTile gives the tile of a whole block's face that shows towards the
// neighbour cell (x, y, z): its own tile, or, where the neighbour is an
// opaque block that lost pieces, the tile of what the block is made of
// (world.BlockID.Exposed). Such a face shows only through what a carve or a
// chip took, so it is a face laid bare.
func faceTile(w *world.World, b world.BlockID, s *side, x, y, z int) world.Tile {
	if b.Opaque() && w.At(x, y, z).Opaque() {
		return b.Exposed()
	}
	return b.Tile(s.face)
}

// Build meshes the chunk at chunk coordinates (cx, cy, cz). It reads the
// neighbouring chunks, so faces hidden by a block across a chunk border are
// left out. A chunk outside the world gives an empty mesh.
//
// Build only reads the world. Several Builds may run at once, as long as
// nothing writes to the world while they do.
func Build(w *world.World, cx, cy, cz int) *ChunkMesh {
	out := new(ChunkMesh)
	c := w.Chunk(cx, cy, cz)
	if c == nil {
		return out
	}
	ox, oy, oz := cx*world.ChunkSize, cy*world.ChunkSize, cz*world.ChunkSize
	for y := 0; y < world.ChunkSize; y++ {
		for z := 0; z < world.ChunkSize; z++ {
			for x := 0; x < world.ChunkSize; x++ {
				b := c.At(x, y, z)
				if b == world.Air {
					continue
				}
				m, alpha := &out.Opaque, uint8(255)
				if !b.Opaque() {
					m, alpha = &out.Water, waterAlpha
				} else if p := w.PartAt(ox+x, oy+y, oz+z); p != nil {
					m.addPart(w, b, p, [3]int{x, y, z}, [3]int{ox, oy, oz}, plainShade)
					continue
				}
				for i := range sides {
					s := &sides[i]
					if !b.Opaque() {
						nx, ny, nz := ox+x+s.offset[0], oy+y+s.offset[1], oz+z+s.offset[2]
						if p := w.PartAt(nx, ny, nz); p != nil {
							m.addPartGapFace(b, p, [3]int{x, y, z}, s, alpha)
							continue
						}
					}
					if nx, ny, nz := ox+x+s.offset[0], oy+y+s.offset[1], oz+z+s.offset[2]; faceVisible(w, b, nx, ny, nz) {
						m.addFace(x, y, z, s, faceTile(w, b, s, nx, ny, nz), alpha)
					}
				}
			}
		}
	}
	return out
}

func (m *Mesh) addFace(x, y, z int, s *side, tile world.Tile, alpha uint8) {
	u0, v0, u1, v1 := atlas.UV(tile)
	centre := vec{float32(x) + 0.5, float32(y) + 0.5, float32(z) + 0.5}
	for _, c := range corners {
		for axis := 0; axis < 3; axis++ {
			m.Positions = append(m.Positions,
				centre[axis]+s.normal[axis]*0.5+s.right[axis]*(c[0]-0.5)+s.up[axis]*(c[1]-0.5))
		}
		// Corners are 0 or 1, so pick the tile's own corner values exactly.
		// The top of the tile image (v0) goes to the top of the face.
		u, v := u0, v1
		if c[0] == 1 {
			u = u1
		}
		if c[1] == 1 {
			v = v0
		}
		m.UVs = append(m.UVs, u, v)
		m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
		m.Colors = append(m.Colors, s.shade, s.shade, s.shade, alpha)
	}
}

// PlainShade gives the brightness the plain look (Build) gives a face that
// points along normal, one of the six directions; 0 for any other.
func PlainShade(normal [3]float32) uint8 {
	for i := range sides {
		if vec(normal) == sides[i].normal {
			return sides[i].shade
		}
	}
	return 0
}
