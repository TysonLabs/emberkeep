package turntable

import (
	"math"
	"sort"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Face is one of the six sides of the cube, in the order internal/mesh has
// them.
type Face int

const (
	East  Face = iota // +X
	West              // -X
	Up                // +Y
	Down              // -Y
	South             // +Z, the front
	North             // -Z
	Faces
)

// side is how a picture lies on a side of the cube: the way out of it, the
// way to the picture's right and the way to its top. It is as internal/mesh
// draws a block in the world; a test holds the two together.
type side struct {
	out, right, up Vec
	picture        world.Face
}

var sides = [Faces]side{
	East:  {Vec{1, 0, 0}, Vec{0, 0, -1}, Vec{0, 1, 0}, world.FaceSide},
	West:  {Vec{-1, 0, 0}, Vec{0, 0, 1}, Vec{0, 1, 0}, world.FaceSide},
	Up:    {Vec{0, 1, 0}, Vec{1, 0, 0}, Vec{0, 0, -1}, world.FaceTop},
	Down:  {Vec{0, -1, 0}, Vec{1, 0, 0}, Vec{0, 0, 1}, world.FaceBottom},
	South: {Vec{0, 0, 1}, Vec{1, 0, 0}, Vec{0, 1, 0}, world.FaceSide},
	North: {Vec{0, 0, -1}, Vec{-1, 0, 0}, Vec{0, 1, 0}, world.FaceSide},
}

// Picture gives which of a block's pictures a side shows: the top, the one
// the four sides share, or the bottom.
func (f Face) Picture() world.Face { return sides[f].picture }

// Out gives the way out of a side.
func (f Face) Out() Vec { return sides[f].out }

// At gives the point of the cube at a place in a side's picture: u from its
// left edge and v from its top edge, each 0 to 1.
func (f Face) At(u, v float64) Vec {
	s := sides[f]
	return s.out.times(0.5).add(s.right.times(u - 0.5)).add(s.up.times(0.5 - v))
}

// Spot is a place on a side of the cube, as At takes it.
type Spot struct {
	Face Face
	U, V float64
}

// Cell gives the pixel a spot is on, for a picture size pixels a side: from
// the left and from the top.
func (s Spot) Cell(size int) [2]int {
	n := float64(size)
	return [2]int{int(between(math.Floor(s.U*n), 0, n-1)), int(between(math.Floor(s.V*n), 0, n-1))}
}

// on gives where a line of sight meets the plane of a side. ok is false
// when it does not from outside.
func (r Ray) on(f Face) (u, v float64, ok bool) {
	s := sides[f]
	toward, high := r.Way.dot(s.out), r.From.dot(s.out)-0.5
	if toward >= -1e-12 || high <= 0 {
		return 0, 0, false
	}
	at := r.From.add(r.Way.times(-high / toward))
	return at.dot(s.right) + 0.5, 0.5 - at.dot(s.up), true
}

// Cube gives the spot of the cube that a line of sight sees first.
func (r Ray) Cube() (Spot, bool) {
	for f := Face(0); f < Faces; f++ {
		if u, v, ok := r.on(f); ok && u >= 0 && u <= 1 && v >= 0 && v <= 1 {
			return Spot{f, u, v}, true // of a cube, at most one is seen
		}
	}
	return Spot{}, false
}

// Side gives the spot of one side nearest to a line of sight, for a drag
// that stays on the side it began on. ok is false when the side is not seen
// from there at all.
func (r Ray) Side(f Face) (Spot, bool) {
	u, v, ok := r.on(f)
	return Spot{f, between(u, 0, 1), between(v, 0, 1)}, ok
}

// Stretch is a straight piece of a stroke on one side.
type Stretch struct{ From, To Spot }

// Across gives what the pointer went over on the cube, in order, when it
// went in a straight line between two lines of sight of one camera. Every
// side it crossed is there, however fast it went; where it was off the cube
// there is nothing.
func Across(a, b Ray) []Stretch {
	type piece struct {
		from, to float64
		Stretch
	}
	var pieces []piece
	along := b.Way.sub(a.Way)
	for f := Face(0); f < Faces; f++ {
		s := sides[f]
		high := a.From.dot(s.out) - 0.5
		if high <= 0 {
			continue // the camera does not see this side
		}
		// Along the way, a point of sight is inside an edge of the side while
		// a sum that goes evenly with t is not negative.
		lo, hi := 0.0, 1.0
		keep := func(edge Vec) {
			p, q := a.Way.dot(edge), along.dot(edge)
			switch {
			case q == 0:
				if p < 0 {
					hi = -1
				}
			case q > 0:
				lo = math.Max(lo, -p/q)
			default:
				hi = math.Min(hi, -p/q)
			}
		}
		keep(s.out.times(-1))
		for _, across := range []Vec{s.right, s.up} {
			at := a.From.dot(across)
			// |at - high*(way.across)/(way.out)| <= 1/2, with way.out below 0.
			keep(s.out.times(at - 0.5).sub(across.times(high)))
			keep(across.times(high).sub(s.out.times(at + 0.5)))
		}
		if hi < lo {
			continue
		}
		from, ok := Ray{a.From, mix(a.Way, b.Way, lo)}.Side(f)
		to, ok2 := Ray{a.From, mix(a.Way, b.Way, hi)}.Side(f)
		if ok && ok2 {
			pieces = append(pieces, piece{lo, hi, Stretch{from, to}})
		}
	}
	sort.SliceStable(pieces, func(i, j int) bool { return pieces[i].from+pieces[i].to < pieces[j].from+pieces[j].to })
	out := make([]Stretch, len(pieces))
	for i, p := range pieces {
		out[i] = p.Stretch
	}
	return out
}
