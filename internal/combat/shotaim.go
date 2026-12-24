package combat

import "math"

// The geometry of a shot in all three dimensions (#505). The server flies
// shots by it, and the game finds what is under the reticle by it.

// MeetsBody gives where the line from-to first meets a body, and where it
// leaves it, as shares of the line. The body is a round post: its feet are at
// foot, and it is tall blocks high and as wide as twice girth. The line is
// width blocks thick. ok is false when they do not meet.
func MeetsBody(from, to, foot [3]float64, girth, tall, width float64) (enter, leave float64, ok bool) {
	radius := girth + width/2
	dx, dz := to[0]-from[0], to[2]-from[2]
	x, z := from[0]-foot[0], from[2]-foot[2]
	enter, leave = 0, 1
	if a := dx*dx + dz*dz; a == 0 {
		if x*x+z*z > radius*radius {
			return 0, 0, false
		}
	} else {
		b, c := 2*(x*dx+z*dz), x*x+z*z-radius*radius
		disc := b*b - 4*a*c
		if disc < 0 {
			return 0, 0, false
		}
		root := math.Sqrt(disc)
		enter, leave = max(enter, (-b-root)/(2*a)), min(leave, (-b+root)/(2*a))
	}
	dy := to[1] - from[1]
	low, high := foot[1]-width/2, foot[1]+tall+width/2
	if dy == 0 {
		if from[1] < low || from[1] > high {
			return 0, 0, false
		}
	} else {
		a, b := (low-from[1])/dy, (high-from[1])/dy
		if a > b {
			a, b = b, a
		}
		enter, leave = max(enter, a), min(leave, b)
	}
	return enter, leave, enter <= leave
}

// WayTo gives the unit vector that faces yaw and rises by rise, both in
// radians.
func WayTo(yaw, rise float64) [3]float64 {
	sin, cos := math.Sincos(yaw)
	up, level := math.Sincos(rise)
	return [3]float64{cos * level, up, sin * level}
}

// across gives the level unit vector to the right of a way, as a yaw grows.
// A way straight up or down has none of its own: +Z stands in.
func across(way [3]float64) [3]float64 {
	if level := math.Hypot(way[0], way[2]); level > 1e-9 {
		return [3]float64{-way[2] / level, 0, way[0] / level}
	}
	return [3]float64{0, 0, 1}
}

// Aside turns a way by an angle to its right, in the flat sheet a fan of shots
// makes. For a level way it is a turn of the yaw.
func Aside(way [3]float64, by float64) [3]float64 {
	side := across(way)
	sin, cos := math.Sincos(by)
	for i := range way {
		way[i] = way[i]*cos + side[i]*sin
	}
	return way
}

// overEases is how much less it counts that something is above a way than that
// it is beside it: a child looks at the ground in front of an enemy.
const overEases = 0.5

// OffWay gives how far a way to something is from the way aimed, as the aim
// help judges it, in radians: the angle between them, and half of that for
// what lies straight above. Behind is infinitely far. Both are unit vectors.
func OffWay(way, to [3]float64) float64 {
	side := across(way)
	var up [3]float64
	up[0] = side[1]*way[2] - side[2]*way[1]
	up[1] = side[2]*way[0] - side[0]*way[2]
	up[2] = side[0]*way[1] - side[1]*way[0]
	dot := func(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
	ahead, right, over := dot(way, to), dot(side, to), dot(up, to)
	if ahead <= 1e-9 {
		return math.Inf(1)
	}
	if over > 0 {
		over *= overEases
	}
	return math.Atan(math.Hypot(right, over) / ahead)
}
