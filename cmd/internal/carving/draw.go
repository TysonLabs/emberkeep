package carving

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/mesh"
)

// Overlay holds the rising parts on the graphics card for one frame. The
// window must be open to use it.
type Overlay struct {
	gpu rl.Mesh
}

// Show sends a frame's rising parts to the graphics card, in place of the
// last frame's.
func (o *Overlay) Show(m *mesh.Mesh) {
	o.Unload()
	if m.VertexCount() == 0 {
		return
	}
	// Built in a variable of its own: the library may not be handed a
	// pointer into a Go value that holds other Go pointers.
	gpu := rl.Mesh{
		VertexCount:   int32(m.VertexCount()),
		TriangleCount: int32(m.VertexCount() / 3),
		Vertices:      &m.Positions[0],
		Texcoords:     &m.UVs[0],
		Colors:        &m.Colors[0],
	}
	rl.UploadMesh(&gpu, false)
	// The graphics card has its own copy now.
	gpu.Vertices, gpu.Texcoords, gpu.Colors = nil, nil, nil
	o.gpu = gpu
}

// Draw draws the rising parts with the world's material, moved by at,
// inside the 3D view, after the world's opaque chunks.
func (o *Overlay) Draw(material rl.Material, at rl.Matrix) {
	if o.gpu.VertexCount > 0 {
		rl.DrawMesh(o.gpu, material, at)
	}
}

// Unload lets go of what is on the graphics card.
func (o *Overlay) Unload() {
	if o.gpu.VertexCount > 0 {
		rl.UnloadMesh(&o.gpu)
	}
	o.gpu = rl.Mesh{}
}

// DrawShimmer draws the mend shimmer, inside the 3D view, after the
// rising parts and before anything see-through that should lie over it.
// It draws any mesh of untextured, see-through triangles.
func DrawShimmer(m *mesh.Mesh) {
	if m.VertexCount() == 0 {
		return
	}
	rl.Begin(rl.Triangles)
	for i := 0; i < m.VertexCount(); i++ {
		rl.Color4ub(m.Colors[i*4], m.Colors[i*4+1], m.Colors[i*4+2], m.Colors[i*4+3])
		rl.Normal3f(0, 1, 0)
		rl.Vertex3f(m.Positions[i*3], m.Positions[i*3+1], m.Positions[i*3+2])
	}
	rl.End()
}
