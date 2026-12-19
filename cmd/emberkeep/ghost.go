package main

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The ghost of a copy before it is placed (#296): the copy's own blocks,
// in their own colours and see-through, where a place would put them.
// Cells the place would not fill show in danger orange (preview.go). The
// ghost is meshed when the copy, its place or its turn change.

// ghostAlpha is how solid the ghost's blocks are, of 255.
const ghostAlpha = 150

// copyGhost is the copy a preview shows: the shape, where, turned how,
// and the cells it fills there.
type copyGhost struct {
	shape *build.Shape
	at    [3]int
	turn  int
	cells [][3]int
}

// ghostKey says when a ghost must be meshed again.
type ghostKey struct {
	shape *build.Shape
	at    [3]int
	turn  int
	cells int
}

// ghost is the meshed ghost on the graphics card: one mesh per chunk it
// touches.
type ghost struct {
	key    ghostKey
	cells  [][3]int
	meshes []rl.Mesh
	at     []rl.Matrix
}

// matches reports whether the cached mesh has exactly the cells the next
// preview fills. Another player's edits can change those cells without
// changing their count.
func (g *ghost) matches(c *copyGhost) bool {
	key := ghostKey{c.shape, c.at, c.turn, len(c.cells)}
	return key == g.key && slices.Equal(c.cells, g.cells)
}

// ghostWorld gives the blocks of a copy that a place would put down: the
// copy stamped into a world of its own, with only the cells given kept.
func ghostWorld(c *copyGhost) (*world.World, [][3]int) {
	w := new(world.World)
	build.Stamp(w, c.shape, c.at, c.turn, nil)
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
					if w.At(x, y, z) != world.Air && !keep[[3]int{x, y, z}] {
						w.Set(x, y, z, world.Air)
					}
				}
			}
		}
	}
	return w, out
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
	key := ghostKey{c.shape, c.at, c.turn, len(c.cells)}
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
				s.ghost.at = append(s.ghost.at, rl.MatrixTranslate(float32(ch[0]*world.ChunkSize), float32(ch[1]*world.ChunkSize), float32(ch[2]*world.ChunkSize)))
			}
		}
	}
	for i, m := range s.ghost.meshes {
		rl.DrawMesh(m, s.thumbs.material, s.ghost.at[i])
	}
	rl.DrawRenderBatchActive()
}

// freeGhost takes the ghost off the graphics card.
func (s *scene) freeGhost() {
	for i := range s.ghost.meshes {
		gpumesh.Free(&s.ghost.meshes[i])
	}
	s.ghost = ghost{}
}
