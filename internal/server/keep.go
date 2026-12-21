package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// restampKeep makes the heart again with the game's Keep (docs/keep.md,
// #383), for a saved world whose Keep is another or none. A player who was
// standing in or overlapping the heart would be in the Keep's stone, so
// they are moved to where they first stood on their own land.
func (s *Server) restampKeep() {
	s.land.Restamp(s.world)
	for _, p := range s.players {
		if s.overlapsHeart(p.pos) {
			x, z := s.home(p.number)
			p.pos = physics.Spawn(s.world, x, z).Pos
		}
	}
	s.dirty = true
}

// overlapsHeart reports whether any block column under a keeper's body is
// in the heart. A keeper can stand just over its border with their middle in
// a plot; the Crag would otherwise be stamped through the side of their body.
func (s *Server) overlapsHeart(pos [3]float64) bool {
	x0 := int(math.Floor(pos[0] - physics.HalfWidth))
	x1 := int(math.Ceil(pos[0]+physics.HalfWidth)) - 1
	z0 := int(math.Floor(pos[2] - physics.HalfWidth))
	z1 := int(math.Ceil(pos[2]+physics.HalfWidth)) - 1
	for x := x0; x <= x1; x++ {
		for z := z0; z <= z1; z++ {
			if s.land.KindAt(x, z) == worldgen.Heart {
				return true
			}
		}
	}
	return false
}
