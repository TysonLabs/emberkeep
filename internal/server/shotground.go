package server

import "github.com/TysonLabs/emberkeep/internal/proto"

// The ground under a shot that stopped (#506). Shot aim (#505) has the same
// two functions in shotaim.go: with both, this file goes.

// ground gives the place on the ground under a shot that stopped, at most so
// far down. One that stopped on a creature has its ground under that one's
// feet, and one on a wall a little before the wall.
func (f *shot) ground(s *Server, most float64) [3]float64 {
	at := f.pos
	if f.hitOn.Hit == proto.HitBlock {
		for i := range at {
			at[i] -= f.dir[i] * 0.05
		}
	}
	if f.hitOn.Hit == proto.HitThing && f.on != nil {
		at[1] = max(f.on.pos[1], min(at[1], f.on.pos[1]+shotRise))
	}
	return s.groundUnder(f.in, at, most)
}

// groundUnder gives the place on the ground under a place, at most so far
// down. With no ground there it is as far down as a shot flies over it.
func (s *Server) groundUnder(in int, at [3]float64, most float64) [3]float64 {
	if down, _, ok := solidBetween(s.blocksOf(in), at, [3]float64{at[0], at[1] - most, at[2]}); ok {
		return down
	}
	return [3]float64{at[0], at[1] - shotRise, at[2]}
}
