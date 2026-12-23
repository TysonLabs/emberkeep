package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
)

// Drawing the land's meshes with few and cheap calls (#459).
//
// A view of the land is one to two thousand meshes, and the frame thread
// waits on its own calls to the graphics card long before the card has
// too much to draw (docs/detail.md, "What detail costs a frame"). Three
// things keep that down:
//
//   - A chunk's solid faces are one mesh (solidMesh): Opaque, then each
//     cell's part of Dressed and of Near. What is drawn of it is a list of
//     runs of its vertices, and runs that touch are one call. A chunk with
//     no cell in detail is one call, as it is with detail off.
//   - A meshPass sets the shader, its textures and its colour once for all
//     the meshes of one material. rl.DrawMesh sets them, and puts them all
//     back, for every mesh.
//   - Solid faces are drawn without blending (startSolid). With blending
//     on, the card shades every face at a point, hidden ones too.
//
// The faces, their order and the numbers the shader gets are those of
// rl.DrawMesh on each part by itself, and every solid face has an alpha
// of 1, so the picture is the same.

// meshRun is a run of the vertices of a chunk's solid mesh. The field has
// the name it has in rl.Mesh: a run with none has nothing to draw.
type meshRun struct{ first, VertexCount int32 }

// solidMesh gives the solid faces of a chunk as one mesh, in the order
// they are drawn, with the run each part has in it. It is empty for a
// chunk with none.
func solidMesh(m *mesh.ChunkMesh) (all mesh.Mesh, opaque meshRun, dressed, near [mesh.DressedParts]meshRun) {
	parts := make([]*mesh.Mesh, 0, 1+2*mesh.DressedParts)
	at := int32(0)
	add := func(p *mesh.Mesh) meshRun {
		r := meshRun{at, int32(p.VertexCount())}
		if r.VertexCount > 0 {
			parts = append(parts, p)
			at += r.VertexCount
		}
		return r
	}
	opaque = add(&m.Opaque)
	if m.Split {
		for k := range dressed {
			dressed[k], near[k] = add(&m.Dressed[k]), add(&m.Near[k])
		}
	}
	if len(parts) == 0 {
		return all, opaque, dressed, near
	}
	if len(parts) == 1 {
		return *parts[0], opaque, dressed, near
	}
	n := int(at)
	all.Positions = make([]float32, 0, 3*n)
	all.UVs = make([]float32, 0, 2*n)
	all.Colors = make([]uint8, 0, 4*n)
	repeats := false
	for _, p := range parts {
		all.Positions = append(all.Positions, p.Positions...)
		all.UVs = append(all.UVs, p.UVs...)
		all.Colors = append(all.Colors, p.Colors...)
		repeats = repeats || len(p.Repeats) > 0
	}
	if repeats {
		// A part without them has 0 for each, as the card gives a mesh
		// that has none.
		all.Repeats = make([]float32, 2*n)
		i := 0
		for _, p := range parts {
			copy(all.Repeats[i:], p.Repeats)
			i += 2 * p.VertexCount()
		}
	}
	return all, opaque, dressed, near
}

// addRun puts a run on the end of a list of runs to draw: onto the last
// one if they touch, so that they are one call.
func addRun(runs []meshRun, r meshRun) []meshRun {
	if r.VertexCount == 0 {
		return runs
	}
	if n := len(runs); n > 0 && runs[n-1].first+runs[n-1].VertexCount == r.first {
		runs[n-1].VertexCount += r.VertexCount
		return runs
	}
	return append(runs, r)
}

// plainRuns puts the runs of the chunk's solid mesh to draw now into out,
// which it empties first: the blocks without detail, and of each cell
// that has dressed blocks its part of Dressed, today's drawing, unless
// the cell holds detail, which v then draws in its place. The blocks that
// are in detail only at 6 cm and finer are drawn plain under a coarse
// cell too. hidden counts the plain faces left out.
func (d *drawn) plainRuns(out []meshRun, v *detailView) (runs []meshRun, hidden int) {
	runs = addRun(out[:0], d.opaque)
	for k := range d.dressed {
		far, near := d.dressed[k].VertexCount > 0, d.near[k].VertexCount > 0
		if !far && !near {
			continue
		}
		if c := d.cells[k]; c.shown() {
			v.show(c)
			hidden += d.partFaces[k]
			if !near {
				continue
			}
			if c.level != detail.Coarse {
				hidden += d.nearFaces[k]
				continue
			}
			far = false
		}
		if far {
			runs = addRun(runs, d.dressed[k])
		}
		if near {
			runs = addRun(runs, d.near[k])
		}
	}
	return runs, hidden
}

// meshPass draws many meshes with one material: rl.DrawMesh, with what
// does not change from mesh to mesh set once. Between startMeshes and end
// nothing else may be drawn, and only shader values may be changed.
type meshPass struct {
	view, proj rl.Matrix
	model, mvp int32 // where the shader keeps its matrices
	maps       [rl.MaxMaterialMaps]bool
	solid      bool
}

// startMeshes begins drawing meshes with a material. The 3D view must
// have begun.
func startMeshes(m *rl.Material) meshPass {
	sh := m.Shader
	p := meshPass{
		view: rl.GetMatrixModelview(), proj: rl.GetMatrixProjection(),
		model: sh.GetLocation(rl.ShaderLocMatrixModel), mvp: sh.GetLocation(rl.ShaderLocMatrixMvp),
	}
	rl.EnableShader(sh.ID)
	c := m.GetMap(rl.MapDiffuse).Color
	rl.SetUniform(sh.GetLocation(rl.ShaderLocColorDiffuse), []float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}, int32(rl.ShaderUniformVec4), 1)
	for i := range p.maps {
		if id := m.GetMap(int32(i)).Texture.ID; id > 0 {
			p.maps[i] = true
			rl.ActiveTextureSlot(int32(i))
			rl.EnableTexture(id)
			rl.SetUniform(sh.GetLocation(rl.ShaderLocMapAlbedo+int32(i)), []int32{int32(i)}, int32(rl.ShaderUniformInt), 1)
		}
	}
	return p
}

// startSolid is startMeshes for faces that all have an alpha of 1: they
// are drawn without blending until end.
func startSolid(m *rl.Material) meshPass {
	p := startMeshes(m)
	p.solid = true
	rl.DisableColorBlend()
	return p
}

// draw draws runs of a mesh's vertices, the mesh moved by at.
func (p *meshPass) draw(m *rl.Mesh, at rl.Matrix, runs ...meshRun) {
	rl.SetUniformMatrix(p.model, at)
	rl.SetUniformMatrix(p.mvp, rl.MatrixMultiply(rl.MatrixMultiply(at, p.view), p.proj))
	rl.EnableVertexArray(m.VaoID)
	for _, r := range runs {
		rl.DrawVertexArray(r.first, r.VertexCount)
	}
}

// whole draws all of a mesh.
func (p *meshPass) whole(m *rl.Mesh, at rl.Matrix) {
	p.draw(m, at, meshRun{0, m.VertexCount})
}

// end puts the card back as rl.DrawMesh leaves it.
func (p *meshPass) end() {
	if p.solid {
		rl.EnableColorBlend()
	}
	for i, on := range p.maps {
		if on {
			rl.ActiveTextureSlot(int32(i))
			rl.DisableTexture()
		}
	}
	rl.DisableVertexArray()
	rl.DisableShader()
}
