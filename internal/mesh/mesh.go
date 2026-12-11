// Package mesh turns a chunk into triangles. It draws only the faces that
// border a non-solid block, and it does not depend on a graphics library.
package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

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

type vec [3]float32

// side describes one of the six faces of a block. right × up = normal, so the
// corners (0,0) (1,0) (1,1) (0,1) in (right, up) order run counter-clockwise
// when seen from outside.
type side struct {
	normal, right, up vec
	offset            [3]int // neighbour cell in the direction of the normal
	face              world.Face
	shade             uint8 // brightness; a stand-in until real lighting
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

// Build meshes a chunk. Blocks outside the chunk count as air, so faces on
// the chunk's boundary are drawn.
func Build(c *world.Chunk) *Mesh {
	m := new(Mesh)
	for y := 0; y < world.ChunkSize; y++ {
		for z := 0; z < world.ChunkSize; z++ {
			for x := 0; x < world.ChunkSize; x++ {
				b := c.At(x, y, z)
				if !b.Solid() {
					continue
				}
				for i := range sides {
					s := &sides[i]
					if c.At(x+s.offset[0], y+s.offset[1], z+s.offset[2]).Solid() {
						continue
					}
					m.addFace(x, y, z, s, b.Tile(s.face))
				}
			}
		}
	}
	return m
}

func (m *Mesh) addFace(x, y, z int, s *side, tile world.Tile) {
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
		m.Colors = append(m.Colors, s.shade, s.shade, s.shade, 255)
	}
}
