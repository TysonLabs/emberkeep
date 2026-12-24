package server

import (
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/footing"
)

// Heights on uneven ground (#506). A shape on the ground follows its
// slopes and steps (internal/footing), as the game draws it: whether it
// reaches a body is judged over the ground under the body, not from the
// height of the shape's middle. Every shape that harms, mends or holds a
// body asks inside; raised things (parts_solids.go) and what catches a
// shot in the air have heights of their own.

// inside says whether an area in a world reaches a body.
func (s *Server) inside(in int, a combat.Area, pos [3]float64, girth float64) bool {
	return footing.Inside(s.blocksOf(in), a, pos, girth)
}

// blowLands says whether a player's blow, struck the way yaw, reaches a thing
// (combat.Lands).
func (s *Server) blowLands(p *player, b blow, yaw float64, t *thing) bool {
	flat := [3]float64{t.pos[0], p.pos[1], t.pos[2]}
	return combat.Lands(b.skill.Shape(), b.far(), p.pos, yaw, flat, t.girth) &&
		combat.Lands(b.skill.Shape(), b.far(), p.pos, yaw, footing.Over(s.blocksOf(p.in), p.pos, t.pos, t.girth), t.girth)
}

// onGround puts the point of a player's placed skill on the ground there.
// The game says how high it is; one that is not at any ground, as on the
// far side of a slope, is put where a shape round the player finds it.
func (s *Server) onGround(p *player, point [3]float64) [3]float64 {
	w := s.blocksOf(p.in)
	if at, ok := footing.Put(w, point, point[0], point[2]); ok && at[1] >= point[1]-footing.Step {
		return at
	}
	if at, ok := footing.Put(w, p.pos, point[0], point[2]); ok {
		return at
	}
	return point
}

// settle puts the circles of a creature's attack on the ground: they are
// aimed at a keeper, who may stand higher or lower than it.
func (s *Server) settle(t *thing, areas []combat.Area) {
	w := s.blocksOf(t.in)
	for i := range areas {
		if a := &areas[i]; a.Form == combat.Circle && a.At != t.pos {
			if at, ok := footing.Put(w, t.pos, a.At[0], a.At[2]); ok {
				a.At = at
			}
		}
	}
}
