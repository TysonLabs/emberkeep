package combat

import "math"

// The forms of an Area. They are the same numbers as proto.Circle and
// proto.Strip, so a server and a game can pass them on as they are.
const (
	Circle = 0 // a disc of Radius around At
	Strip  = 1 // a rectangle from At, Length along Facing and Width across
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
	// towards +Z, as the yaw of a player's blow does (see Turn).
	Facing float64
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
	}
	return false
}

// offRect gives how far a point is from a rectangle that runs from 0 to
// length forward and is width wide, half of it to each side: 0 for a point
// on it or in it. forward and right are the point in the rectangle's own
// directions.
func offRect(forward, right, length, width float64) float64 {
	half := width / 2
	return math.Hypot(forward-max(0, min(forward, length)), right-max(-half, min(right, half)))
}
