package main

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The ghost of a copy before it is placed (#296): the copy's own blocks,
// in their own colours and see-through, where a place would put them.
// Cells the place would not fill show in danger orange (preview.go). The
// ghost is meshed when the copy, or how it is placed, changes.

// ghostAlpha is how solid the ghost's blocks are, of 255.
const ghostAlpha = 150

// copyGhost is the copy a preview shows: the shape, where and how it is
// placed, and the cells it fills there.
type copyGhost struct {
	shape *build.Shape
	copy  build.Copy
	cells [][3]int
}

// ghostKey says when a ghost must be meshed again.
type ghostKey struct {
	shape *build.Shape
	copy  build.Copy
	cells int
}

// ghost is the meshed ghost on the graphics card: one mesh per chunk it
// touches.
type ghost struct {
	key    ghostKey
	cells  [][3]int
	meshes []rl.Mesh
	at     []rl.Matrix
	// things are the copy's small things, which are drawn with the palette
	// of fine detail (showThings).
	things   []rl.Mesh
	thingsAt []rl.Matrix
}

// matches reports whether the cached mesh has exactly the cells the next
// preview fills. Another player's edits can change those cells without
// changing their count.
func (g *ghost) matches(c *copyGhost) bool {
	key := ghostKey{c.shape, c.copy, len(c.cells)}
	return key == g.key && slices.Equal(c.cells, g.cells)
}

// ghostWorld gives the blocks and the small things of a copy that a place
// would put down: the copy stamped into a world of its own,
// with only the cells given kept.
func ghostWorld(c *copyGhost) (*world.World, [][3]int) {
	w := new(world.World)
	build.Stamp(w, c.shape, c.copy, build.Rules{})
	keep := make(map[[3]int]bool, len(c.cells))
	chunks := map[[3]int]bool{}
	for _, cell := range c.cells {
		keep[cell] = true
		chunks[[3]int{cell[0] / world.ChunkSize, cell[1] / world.ChunkSize, cell[2] / world.ChunkSize}] = true
	}
	// Cells it would not fill (a block is there, or a body) are left out.
	var out [][3]int
	for ch := range chunks {
		out = append(out, ch)
	}
	for _, ch := range out {
		base := [3]int{ch[0] * world.ChunkSize, ch[1] * world.ChunkSize, ch[2] * world.ChunkSize}
		for y := base[1]; y < base[1]+world.ChunkSize; y++ {
			for z := base[2]; z < base[2]+world.ChunkSize; z++ {
				for x := base[0]; x < base[0]+world.ChunkSize; x++ {
					if keep[[3]int{x, y, z}] {
						continue
					}
					w.ClearFittings(x, y, z)
					if w.At(x, y, z) != world.Air {
						w.Set(x, y, z, world.Air)
					}
				}
			}
		}
	}
	return w, out
}

// chunkAt gives the place of a chunk's meshes.
func chunkAt(ch [3]int) rl.Matrix {
	return rl.MatrixTranslate(float32(ch[0]*world.ChunkSize), float32(ch[1]*world.ChunkSize), float32(ch[2]*world.ChunkSize))
}

// see makes a mesh see-through.
func see(m *mesh.Mesh) {
	for i := 3; i < len(m.Colors); i += 4 {
		m.Colors[i] = min(m.Colors[i], ghostAlpha)
	}
}

// drawGhost draws the ghost of a copy, meshing it again when it changed.
// It must be called inside the 3D view, after the world.
func (s *scene) drawGhost(c *copyGhost) {
	if !s.thumbs.ready {
		return // the plain shader the thumbnails use draws the ghost too
	}
	key := ghostKey{c.shape, c.copy, len(c.cells)}
	if !s.ghost.matches(c) {
		s.freeGhost()
		s.ghost.key = key
		s.ghost.cells = slices.Clone(c.cells)
		w, chunks := ghostWorld(c)
		for _, ch := range chunks {
			m := mesh.Build(w, ch[0], ch[1], ch[2])
			see(&m.Opaque)
			if gpu := upload(&m.Opaque); gpu.VertexCount > 0 {
				s.ghost.meshes = append(s.ghost.meshes, gpu)
				s.ghost.at = append(s.ghost.at, chunkAt(ch))
			}
			for _, m := range s.showThings(w, ch, ghostAlpha) {
				s.ghost.things = append(s.ghost.things, m)
				s.ghost.thingsAt = append(s.ghost.thingsAt, chunkAt(ch))
			}
		}
	}
	for i, m := range s.ghost.meshes {
		rl.DrawMesh(m, s.thumbs.material, s.ghost.at[i])
	}
	for i, m := range s.ghost.things {
		rl.DrawMesh(m, s.thumbs.pieces, s.ghost.thingsAt[i])
	}
	rl.DrawRenderBatchActive()
}

// freeGhost takes the ghost off the graphics card.
func (s *scene) freeGhost() {
	for i := range s.ghost.meshes {
		gpumesh.Free(&s.ghost.meshes[i])
	}
	for i := range s.ghost.things {
		gpumesh.Free(&s.ghost.things[i])
	}
	s.ghost = ghost{}
}

// fittingGhost is a small thing where a click would put it. The preview has
// it (game.preview), and run puts it in scene.placing in each frame, or nil.
type fittingGhost struct {
	Home    [3]int
	Fitting world.Fitting
	Refused bool // it cannot go there: it is all orange
}

// fittingGhostMesh is the last one drawn, on the graphics card.
type fittingGhostMesh struct {
	of     fittingGhost
	meshes []rl.Mesh
}

// drawFittingGhost draws a small thing see-through, in its own colours made
// warm with cream, or in danger orange. It must be called inside the 3D view, after the world.
func (s *scene) drawFittingGhost(g fittingGhost) {
	if !s.thumbs.ready || s.detail == nil {
		return
	}
	cell := detail.CellOf(g.Home[0], g.Home[1], g.Home[2])
	m := &s.placingAt
	if m.of != g {
		for i := range m.meshes {
			gpumesh.Free(&m.meshes[i])
		}
		quads, _ := detail.MeshFittings(s.detail.in.Pieces, detail.FlatLight{}, cell, []detail.Fitted{{Home: g.Home, Fitting: g.Fitting}}, false)
		tint := ghostCream
		if g.Refused {
			tint = refusedOrange
		}
		*m = fittingGhostMesh{of: g, meshes: sendShown(shownThings(quads, s.detail.in.PaletteRows, tint, ghostAlpha))}
	}
	material := s.thumbs.pieces
	if g.Refused {
		material = s.thumbs.blank
	}
	o := cell.Origin()
	for i := range m.meshes {
		rl.DrawMesh(m.meshes[i], material, rl.MatrixTranslate(float32(o[0]), float32(o[1]), float32(o[2])))
	}
	rl.DrawRenderBatchActive()
}

// showThings gives the small things of a chunk of w for a ghost or a
// picture: whole, in the plain look's light, and as solid as alpha says. The
// meshes are placed from the chunk's lowest corner.
func (s *scene) showThings(w *world.World, chunk [3]int, alpha uint8) []rl.Mesh {
	if s.detail == nil || !s.thumbs.ready {
		return nil
	}
	const n = world.ChunkSize
	lo := [3]int{chunk[0] * n, chunk[1] * n, chunk[2] * n}
	list := detail.FittingsInBox(w, lo, [3]int{lo[0] + n, lo[1] + n, lo[2] + n})
	if len(list) == 0 {
		return nil
	}
	quads, _ := detail.MeshFittings(s.detail.in.Pieces, detail.FlatLight{}, detail.CellsOf(chunk)[0], list, len(list) > freshMost)
	return sendShown(shownThings(quads, s.detail.in.PaletteRows, rl.White, alpha))
}

// shownThings gives the vertex arrays of pieces for the thumbnails' plain
// shader: the colour of a vertex is the plain look's light on its side, and
// not a code of the light of the day. What glows is at full light.
func shownThings(quads []detail.Quad, rows int, tint rl.Color, alpha uint8) []detail.Arrays {
	for i := range quads {
		q := &quads[i]
		n := detail.Sides[q.Side].Normal
		shade := int(mesh.PlainShade([3]float32{float32(n[0]), float32(n[1]), float32(n[2])}))
		if q.Mat.Def().Glow {
			shade = 255
		}
		c := detail.Code{uint8(int(tint.R) * shade / 255), uint8(int(tint.G) * shade / 255), uint8(int(tint.B) * shade / 255)}
		q.Light = [4]detail.Code{c, c, c, c}
	}
	out := detail.Vertices(quads, rows)
	for i := range out {
		for k := 3; k < len(out[i].Colours); k += 4 {
			out[i].Colours[k] = alpha
		}
	}
	return out
}

func sendShown(list []detail.Arrays) []rl.Mesh {
	var out []rl.Mesh
	for i := range list {
		out = append(out, sendArrays(&list[i]))
	}
	return out
}
