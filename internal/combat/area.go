package combat

import "math"

// The forms of an Area. They are the same numbers as proto.Circle,
// proto.Strip, proto.Sector and proto.Ring, so a server and a game can
// pass them on as they are. They are five of the six shapes the
// skill-shot rules allow (docs/design.md, rule 2); the sixth, a
// projectile, is a shot, not an area.
const (
	Circle = 0 // a disc of Radius around At
	Strip  = 1 // a rectangle from At, Length along Facing and Width across
	// Sector is a fan (a cone on the ground) from At, Radius long, Arc
	// radians wide, its middle along Facing (#325).
	Sector = 2
	// Ring is a donut round At: from Inner out to Radius, with a safe
	// middle (#325).
	Ring = 3
	// Triangle is the ground between three corners, At, B and C (#480:
	// Join the Stars). A game is not told of one yet: proto has no number
	// for it.
	Triangle = 4
)

// Area is the ground a creature's attack covers: a circle, or a strip that
// starts at At and runs Length along Facing. It is fixed when the attack's
// wind-up starts, and the server judges the hit with it. Sizes are in
// blocks.
type Area struct {
	Form   int        // Circle or Strip
	At     [3]float64 // the middle of a circle, or the middle of a strip's near end, on the ground
	Radius float64    // of a circle
	Length float64    // of a strip, along Facing
	Width  float64    // of a strip, across Facing: half of it to each side
	// Facing is the way a strip runs, as a yaw: 0 is +X, and it grows
	// towards +Z, as the yaw of a player's blow does (see Turn). A
	// sector's middle points along it.
	Facing float64
	Arc    float64 // of a sector, its whole width, in radians: at most 2π
	Inner  float64 // of a ring, the radius of its safe middle: below Radius
	// B and C are a triangle's second and third corners, x and z; At is
	// its first.
	B, C [2]float64
}

// Inside says whether a body is in the area. The body's feet are at pos and
// it is as wide as twice its girth: it is in if any part of it is, so a
// body that only touches the edge is in. A body more than Tall above or
// below At is not in. An area with a size that is not a number, or below
// zero, holds nothing, and neither does a form it does not know.
func (a Area) Inside(pos [3]float64, girth float64) bool {
	if !(girth >= 0) || !(math.Abs(pos[1]-a.At[1]) <= Tall) {
		return false
	}
	dx, dz := pos[0]-a.At[0], pos[2]-a.At[2]
	switch a.Form {
	case Circle:
		return a.Radius >= 0 && math.Hypot(dx, dz) <= a.Radius+girth
	case Strip:
		if !(a.Length >= 0) || !(a.Width >= 0) || math.IsInf(a.Length, 0) || math.IsInf(a.Width, 0) {
			return false
		}
		sin, cos := math.Sincos(a.Facing)
		return offRect(dx*cos+dz*sin, -dx*sin+dz*cos, a.Length, a.Width) <= girth
	case Ring:
		if !(a.Inner >= 0 && a.Radius > a.Inner) || math.IsInf(a.Radius, 0) {
			return false
		}
		d := math.Hypot(dx, dz)
		// In when any part of the body is between the two circles.
		return d <= a.Radius+girth && d >= a.Inner-girth
	case Triangle:
		return offTriangle([2]float64{a.B[0] - a.At[0], a.B[1] - a.At[2]}, [2]float64{a.C[0] - a.At[0], a.C[1] - a.At[2]}, dx, dz) <= girth
	case Sector:
		if !(a.Radius >= 0) || !(a.Arc > 0) || math.IsInf(a.Radius, 0) {
			return false
		}
		return offSector(dx, dz, a.Facing, a.Radius, math.Min(a.Arc, 2*math.Pi)) <= girth
	}
	return false
}

// offTriangle gives how far the point x, z is from the triangle with its
// corners at 0, b and c: 0 for a point on it or in it.
func offTriangle(b, c [2]float64, x, z float64) float64 {
	corners := [3][2]float64{{}, b, c}
	off := math.Inf(1)
	var left, right bool
	for i, p := range corners {
		q := corners[(i+1)%3]
		ex, ez, px, pz := q[0]-p[0], q[1]-p[1], x-p[0], z-p[1]
		side := ex*pz - ez*px
		left, right = left || side > 0, right || side < 0
		along := 0.0
		if l := ex*ex + ez*ez; l > 0 {
			along = max(0, min(1, (px*ex+pz*ez)/l))
		}
		off = min(off, math.Hypot(px-ex*along, pz-ez*along))
	}
	if left != right { // on the same side of all three edges
		return 0
	}
	return off
}

// offSector gives how far a point, dx and dz from a sector's tip, is from
// the sector: 0 for a point on it or in it. The sector is radius long and
// arc radians wide about facing.
func offSector(dx, dz, facing, radius, arc float64) float64 {
	d := math.Hypot(dx, dz)
	if d == 0 {
		return 0
	}
	off := math.Remainder(math.Atan2(dz, dx)-facing, 2*math.Pi)
	half := arc / 2
	if math.Abs(off) <= half {
		return math.Max(0, d-radius)
	}
	// Outside the angle: the nearest point is on the nearer straight edge.
	edge := facing + math.Copysign(half, off)
	ex, ez := math.Cos(edge), math.Sin(edge)
	along := max(0, min(radius, dx*ex+dz*ez))
	return math.Hypot(dx-ex*along, dz-ez*along)
}

// offRect gives how far a point is from a rectangle that runs from 0 to
// length forward and is width wide, half of it to each side: 0 for a point
// on it or in it. forward and right are the point in the rectangle's own
// directions.
func offRect(forward, right, length, width float64) float64 {
	half := width / 2
	return math.Hypot(forward-max(0, min(forward, length)), right-max(-half, min(right, half)))
}
