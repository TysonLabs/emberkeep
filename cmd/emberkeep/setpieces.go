package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// setPiece is one piece (data/pieces) that the game stands somewhere by
// itself, and no recipe: its anchor is at at, turned turn quarters.
type setPiece struct {
	name string
	at   [3]float64
	turn int
	// middle stands the middle of the piece at at, not its anchor.
	middle bool
	// out says what glows in it is put out.
	out bool
}

// setPieces draws such pieces as one mesh, in the light of the place each
// stands in. It is made again only when the pieces, or the blocks near
// them, change. nil draws nothing.
type setPieces struct {
	w     *world.World
	lib   *detail.Library
	made  []setPiece
	mesh  rl.Mesh
	stale bool
	// least is the least lamp light a piece is drawn in, from 0 to 1.
	least float32
}

func (s *setPieces) draw(pieces []setPiece) {
	if s == nil {
		return
	}
	if s.stale || !slices.Equal(pieces, s.made) {
		s.unload()
		s.made = slices.Clone(pieces)
		if pos, col := s.sculpt(pieces); len(pos) > 0 {
			// Uploaded by itself, not as a field of s: cgo looks through all
			// of the value a mesh lies in, and panics at s's Go pointers.
			m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Colors: &col[0]}
			gpumesh.Upload(&m)
			s.mesh = m
		}
	}
	if s.mesh.VertexCount > 0 {
		rl.DrawMesh(s.mesh, propMaterial, identity)
	}
}

func (s *setPieces) sculpt(pieces []setPiece) (pos []float32, col []uint8) {
	for _, t := range pieces {
		p := s.lib.Piece(t.name)
		if p == nil {
			continue // TestTheSetPiecesAreThere
		}
		x, y, z := int(math.Floor(t.at[0])), int(math.Floor(t.at[1]+0.01)), int(math.Floor(t.at[2]))
		lamps := mesh.LampsNear(s.w, x/world.ChunkSize, y/world.ChunkSize, z/world.ChunkSize)
		at := [3]float32{float32(t.at[0]), float32(t.at[1]), float32(t.at[2])}
		if t.middle {
			dx, dz := (float32(p.Anchor[0])+0.5-float32(p.Size[0])/2)*propVoxel, (float32(p.Anchor[2])+0.5-float32(p.Size[2])/2)*propVoxel
			for range t.turn {
				dx, dz = -dz, dx
			}
			at[0], at[2] = at[0]+dx, at[2]+dz
		}
		pos, col = addPiece(pos, col, p, at, t.turn, topLight(s.w, x, y-1, z), propAlpha(max(lamps.At(x, y, z), s.least)), 1, t.out)
	}
	return pos, col
}

// forget has the pieces near the given chunks made again, in the light as
// it now is.
func (s *setPieces) forget(chunks [][3]int) {
	if s == nil {
		return
	}
	for _, c := range chunks {
		for _, t := range s.made {
			dx, dz := int(t.at[0])/world.ChunkSize-c[0], int(t.at[2])/world.ChunkSize-c[2]
			s.stale = s.stale || abs(dx) <= 1 && abs(dz) <= 1
		}
	}
}

func (s *setPieces) unload() {
	if s == nil {
		return
	}
	if s.mesh.VertexCount > 0 {
		gpumesh.Free(&s.mesh)
	}
	s.mesh, s.made, s.stale = rl.Mesh{}, nil, false
}
