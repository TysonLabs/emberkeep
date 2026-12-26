package physics

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Edge is the ground a keeper may not leave while a boss's arena is sealed
// (#670), as proto.Arena has it: a circle round At, or with no Radius a box
// that goes Half along x and z to each side. It has no top and no floor, so
// there is no way over or under it. The game keeps its body inside after each
// tick, and the server what the game says: the same edge, and the same answer.
type Edge struct {
	At, Half [2]float64
	Radius   float64
}

// edgeSlip is what rounding may put a body past an edge it stands at.
const edgeSlip = 1e-6

// edgePull is how far a body that is outside already comes in a tick, in
// blocks: its game heard of the edge a moment after it closed.
const edgePull = 0.12

// edgeReach is how far outside, in blocks, a body still belongs inside. One
// further away was put there, by a warp say, and its game has not heard yet
// that it is free.
const edgeReach = 4

// Holds says whether a body at a place is inside, all of it and in blocks more.
func (e Edge) Holds(x, z, in float64) bool {
	in += HalfWidth - edgeSlip
	dx, dz := x-e.At[0], z-e.At[1]
	if e.Radius > 0 {
		return math.Hypot(dx, dz) <= e.Radius-in
	}
	return math.Abs(dx) <= e.Half[0]-in && math.Abs(dz) <= e.Half[1]-in
}

// Keep gives a place, or the nearest to it where a body is inside.
func (e Edge) Keep(pos [3]float64) [3]float64 {
	if e.Holds(pos[0], pos[2], 0) {
		return pos
	}
	dx, dz := pos[0]-e.At[0], pos[2]-e.At[1]
	if e.Radius > 0 {
		k := max(0, e.Radius-HalfWidth) / math.Hypot(dx, dz)
		return [3]float64{e.At[0] + dx*k, pos[1], e.At[1] + dz*k}
	}
	w, d := max(0, e.Half[0]-HalfWidth), max(0, e.Half[1]-HalfWidth)
	return [3]float64{e.At[0] + clamp(dx, -w, w), pos[1], e.At[1] + clamp(dz, -d, d)}
}

// Enclose keeps a body that was at before a tick inside an edge after it,
// whatever moved it. It slides along the edge: only the speed outward goes. A
// body that was outside before is drawn in, and never gets further out.
func (p *Player) Enclose(w *world.World, before [3]float64, e Edge) {
	to := e.Keep(p.Pos)
	if to == p.Pos {
		return
	}
	out := [2]float64{p.Pos[0] - to[0], p.Pos[2] - to[2]}
	far := math.Hypot(out[0], out[1])
	out[0], out[1] = out[0]/far, out[1]/far
	if !e.Holds(before[0], before[2], 0) {
		from := e.Keep(before)
		off := math.Hypot(before[0]-from[0], before[2]-from[2])
		if off > edgeReach {
			return
		}
		far = max(0, min(far, off)-edgePull)
		to[0] += out[0] * far
		to[2] += out[1] * far
	}
	if v := p.Vel[0]*out[0] + p.Vel[2]*out[1]; v > 0 {
		p.Vel[0] -= v * out[0]
		p.Vel[2] -= v * out[1]
	}
	p.Pos = to
	if blocked(w, p.Pos) {
		// The ground is not the same height there: go back altogether.
		p.Pos, p.Vel = before, [3]float64{}
	}
}
