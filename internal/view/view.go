// Package view holds the maths for looking at the player from outside: how
// far the camera can sit from the player, what a line of sight
// points at, and how the controls steer. It does not depend on a graphics
// library.
package view

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// margin keeps the camera this far in front of whatever stopped it, so the
// view does not cut into the block's face.
const margin = 0.5

// open reports whether a camera may be in a cell: inside the world on X and
// Z, above its floor, and not a block that stops a body (world.Firm). Above
// the world is open.
func open(w *world.World, x, y, z int) bool {
	if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
		return false
	}
	return !w.Firm(x, y, z)
}

// cells walks the line from a point along a direction and calls visit for
// each cell the line enters after the one it starts in, in order, with the
// distance at which it enters. It stops when visit returns false or the next
// cell is at limit or further. All the numbers must be finite.
//
// It visits every cell the line passes through, so a block that the line
// only clips at a corner is not missed.
func cells(from, dir [3]float64, limit float64, visit func(cell [3]int, at float64) bool) {
	var cell, step [3]int
	var next, each [3]float64 // distance to the next cell border on each axis, and between borders
	for a := range cell {
		cell[a] = int(math.Floor(from[a]))
		switch {
		case dir[a] > 0:
			step[a], each[a] = 1, 1/dir[a]
			next[a] = (float64(cell[a]+1) - from[a]) * each[a]
		case dir[a] < 0:
			step[a], each[a] = -1, -1/dir[a]
			next[a] = (from[a] - float64(cell[a])) * each[a]
		default:
			next[a] = math.Inf(1) // the line never leaves this cell on this axis
		}
	}
	for {
		// Cross the nearest border.
		a := 0
		if next[1] < next[a] {
			a = 1
		}
		if next[2] < next[a] {
			a = 2
		}
		at := next[a]
		if at >= limit {
			return
		}
		cell[a] += step[a]
		if !visit(cell, at) {
			return
		}
		next[a] += each[a]
	}
}

func finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func cellOf(p [3]float64) [3]int {
	return [3]int{int(math.Floor(p[0])), int(math.Floor(p[1])), int(math.Floor(p[2]))}
}

// Reach returns how far a camera can go from a point along a direction, up
// to length, and stay half a block clear of anything solid on that line. The
// direction must be a unit vector. The result is 0 when there is no room at
// all, or when an argument is not a finite number.
func Reach(w *world.World, from, dir [3]float64, length float64) float64 {
	if !finite(from[0], from[1], from[2], dir[0], dir[1], dir[2], length) {
		return 0
	}
	start := cellOf(from)
	if length <= 0 || !open(w, start[0], start[1], start[2]) {
		return 0
	}
	reach := length // nothing solid on the line, or within the margin past its end
	cells(from, dir, length+margin, func(c [3]int, at float64) bool {
		if open(w, c[0], c[1], c[2]) {
			return true
		}
		reach = math.Max(0, math.Min(length, at-margin))
		return false
	})
	return reach
}

// bodyRoom is half the width of the box that is kept clear round the camera,
// in blocks. It is wider than the view's near plane, so a wall that the line
// only grazes does not cut into the picture.
const bodyRoom = 0.2

// thinWall is how many pieces a block that is not whole must hold to stop the
// camera: one full layer, so that a thin wall does and a post does not.
const thinWall = world.Parts * world.Parts

// Boom returns how far a camera can go from a point along a direction, up to
// length. It is Reach, and besides that the box round the camera stays clear
// of every whole block, and the camera stays before a wall thinner than half
// a block. The direction must be a unit vector.
func Boom(w *world.World, from, dir [3]float64, length float64) float64 {
	reach := Reach(w, from, dir, length)
	if reach <= 0 {
		return 0
	}
	// The box is narrower than a block, so each block it meets holds one of
	// its corners. A corner that starts in a block has no say: the point is
	// closer to that block than the box is wide.
	for i := range 8 {
		c := from
		for a := range c {
			c[a] += bodyRoom * float64(i>>a&1*2-1)
		}
		if at := cellOf(c); !open(w, at[0], at[1], at[2]) {
			continue
		}
		cells(c, dir, reach, func(at [3]int, d float64) bool {
			if open(w, at[0], at[1], at[2]) {
				return true
			}
			reach = math.Max(0, d-0.01)
			return false
		})
	}
	return thinReach(w, from, dir, reach)
}

// thinReach shortens reach to stay a margin before the first piece on the line
// that is of a thin wall: a block with too few pieces to be whole.
func thinReach(w *world.World, from, dir [3]float64, reach float64) float64 {
	for a := range from {
		from[a] *= world.Parts
	}
	cells(from, dir, (reach+margin)*world.Parts, func(c [3]int, d float64) bool {
		var at, sub [3]int
		for a := range c {
			at[a] = int(math.Floor(float64(c[a]) / world.Parts))
			sub[a] = c[a] - at[a]*world.Parts
		}
		p := w.PartAt(at[0], at[1], at[2])
		if p == nil || p.Left() < thinWall || w.Firm(at[0], at[1], at[2]) || !w.HasPiece(at[0], at[1], at[2], sub[0], sub[1], sub[2]) {
			return true
		}
		reach = math.Max(0, math.Min(reach, d/world.Parts-margin))
		return false
	})
	return reach
}

// nearBy are the rings of lines looked along round the camera's own, by their
// angle in radians, and how much of the way each brings the camera in.
var nearBy = []struct{ angle, share float64 }{{0.1, 0.9}, {0.2, 0.5}, {0.33, 0.2}}

// SoftBoom returns how far the camera should be, which is never more than
// Boom. A wall near the camera's line brings it part of the way in, and more
// the nearer it is, so the camera is on its way before the wall is reached.
func SoftBoom(w *world.World, from, dir [3]float64, length float64) float64 {
	soft := Boom(w, from, dir, length)
	if soft == 0 {
		return 0
	}
	// Two directions across the line.
	flat := math.Hypot(dir[0], dir[2])
	side := [3]float64{1, 0, 0}
	if flat > 1e-6 {
		side = [3]float64{-dir[2] / flat, 0, dir[0] / flat}
	}
	up := [3]float64{side[1]*dir[2] - side[2]*dir[1], side[2]*dir[0] - side[0]*dir[2], side[0]*dir[1] - side[1]*dir[0]}
	for _, ring := range nearBy {
		out, along := math.Sincos(ring.angle)
		for i := range 8 {
			sin, cos := math.Sincos(float64(i) * math.Pi / 4)
			var d [3]float64
			for a := range d {
				d[a] = along*dir[a] + out*(cos*side[a]+sin*up[a])
			}
			reach := Reach(w, from, d, length)
			reach = thinReach(w, from, d, reach)
			if reach < length {
				soft = math.Min(soft, length+(reach-length)*ring.share)
			}
		}
	}
	return math.Max(0, soft)
}

// Sight gives how far a line gets from a point along a direction before it
// comes to anything solid, up to length: 0 when it starts in something solid.
// The direction must be a unit vector.
func Sight(w *world.World, from, dir [3]float64, length float64) float64 {
	if !finite(from[0], from[1], from[2], dir[0], dir[1], dir[2], length) {
		return 0
	}
	start := cellOf(from)
	if length <= 0 || !open(w, start[0], start[1], start[2]) {
		return 0
	}
	far := length
	cells(from, dir, length, func(c [3]int, at float64) bool {
		if open(w, c[0], c[1], c[2]) {
			return true
		}
		far = at
		return false
	})
	return far
}

// Pick finds the block a line points at: the first block on it that is not
// air or water, and that the line enters before it has gone length. hit is that block's cell, and
// before is the cell the line was in just before it, which is where a new
// block would go. The direction must be a unit vector.
//
// ok is false when there is no such block in range, when the line starts
// inside a block, when it leaves the world first, or when an argument is not
// a finite number.
func Pick(w *world.World, from, dir [3]float64, length float64) (hit, before [3]int, ok bool) {
	hit, before, _, ok = PickPoint(w, from, dir, length)
	return hit, before, ok
}

// PickPoint is Pick, and also gives the point where the line enters the hit
// block: a point on the face between before and hit (#280).
func PickPoint(w *world.World, from, dir [3]float64, length float64) (hit, before [3]int, at [3]float64, ok bool) {
	if !finite(from[0], from[1], from[2], dir[0], dir[1], dir[2], length) {
		return hit, before, at, false
	}
	before = cellOf(from)
	if !world.InWorld(before[0], before[1], before[2]) || pickable(w, before) {
		return hit, before, at, false
	}
	cells(from, dir, length, func(c [3]int, d float64) bool {
		if !world.InWorld(c[0], c[1], c[2]) {
			return false
		}
		if pickable(w, c) {
			hit, ok = c, true
			at = [3]float64{from[0] + dir[0]*d, from[1] + dir[1]*d, from[2] + dir[2]*d}
			return false
		}
		before = c
		return true
	})
	return hit, before, at, ok
}

func pickable(w *world.World, c [3]int) bool {
	b := w.At(c[0], c[1], c[2])
	return b != world.Air && !b.Liquid()
}

// PastCell returns the first point on a line whose cell holds nothing that
// can be picked, up to length away. The camera can be in the cell of a post
// or a thin wall, and Pick finds nothing from there. With no such point it
// returns from.
func PastCell(w *world.World, from, dir [3]float64, length float64) [3]float64 {
	if !finite(from[0], from[1], from[2], dir[0], dir[1], dir[2], length) || !pickable(w, cellOf(from)) {
		return from
	}
	out := from
	cells(from, dir, length, func(c [3]int, d float64) bool {
		if pickable(w, c) {
			return true
		}
		for a := range out {
			out[a] = from[a] + dir[a]*(d+1e-6)
		}
		return false
	})
	return out
}

// ScreenRay returns the unit direction of the line of sight through a point
// on the screen. forward is the unit vector the camera looks along, fovY is
// the vertical field of view in radians, and aspect is the screen's width
// over its height. x and y give the point: 0, 0 is the middle of the screen,
// x is 1 at the right edge and y is 1 at the top edge.
//
// It returns forward when the camera looks straight up or down, or when an
// argument is not a finite number.
func ScreenRay(forward [3]float64, fovY, aspect, x, y float64) [3]float64 {
	if !finite(forward[0], forward[1], forward[2], fovY, aspect, x, y) {
		return forward
	}
	// right is level and at a right angle to forward; up completes the set.
	level := math.Hypot(forward[0], forward[2])
	if level < 1e-9 {
		return forward
	}
	right := [3]float64{-forward[2] / level, 0, forward[0] / level}
	up := [3]float64{
		right[1]*forward[2] - right[2]*forward[1],
		right[2]*forward[0] - right[0]*forward[2],
		right[0]*forward[1] - right[1]*forward[0],
	}
	half := math.Tan(fovY / 2)
	var d [3]float64
	for a := range d {
		d[a] = forward[a] + right[a]*x*half*aspect + up[a]*y*half
	}
	n := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	if !(n > 1e-9) || math.IsInf(n, 0) {
		return forward
	}
	return [3]float64{d[0] / n, d[1] / n, d[2] / n}
}

// Wrap returns an angle in radians brought into the range from -π to π. A
// value that is not a finite number becomes 0.
func Wrap(a float64) float64 {
	if math.IsNaN(a) || math.IsInf(a, 0) {
		return 0
	}
	a = math.Mod(a, 2*math.Pi)
	switch {
	case a > math.Pi:
		a -= 2 * math.Pi
	case a < -math.Pi:
		a += 2 * math.Pi
	}
	return a
}

// MouseDelta returns the mouse movement to apply to the view. The first
// frame after capturing the cursor is ignored because locking a free cursor
// recentres it, and that synthetic movement is not a turn by the player.
func MouseDelta(wasCaptured bool, x, y float32) (float32, float32) {
	if !wasCaptured {
		return 0, 0
	}
	return x, y
}

// Controls is what the player is pressing. Each axis is -1,
// 0 or 1.
type Controls struct {
	Forward     float64 // forward key less back key
	Turn        float64 // turn-right key less turn-left key
	Strafe      float64 // strafe-right key less strafe-left key
	LeftButton  bool    // mouse buttons held
	RightButton bool
}

// Steering is what those controls mean.
type Steering struct {
	Forward, Right float64 // how the character walks, each from -1 to 1
	KeyTurn        float64 // the character and camera turn together: 1 right, -1 left
	// MouseCaptured: the cursor is hidden and the mouse turns the view.
	MouseCaptured bool
	// MouseTurnsCharacter: the character turns with the camera. When false
	// and the mouse is captured, only the camera turns.
	MouseTurnsCharacter bool
}

// Steer works out the steering. Its rules are the usual ones for
// this kind of game:
//
//   - With no mouse button held the cursor is free and the mouse turns nothing.
//   - The right button makes the mouse turn the character, and the camera
//     with it. It also makes the turn keys strafe.
//   - The left button alone makes the mouse turn only the camera.
//   - Both buttons together walk forward.
//   - Without the right button, the turn keys turn the character.
//
// The game holds no button for it since the mouse is captured in both
// modes (#280, #284): it passes RightButton as "the mouse is captured",
// and LeftButton as false.
func Steer(c Controls) Steering {
	s := Steering{
		Forward:             c.Forward,
		Right:               c.Strafe,
		MouseCaptured:       c.LeftButton || c.RightButton,
		MouseTurnsCharacter: c.RightButton,
	}
	if c.LeftButton && c.RightButton {
		s.Forward++
	}
	if c.RightButton {
		s.Right += c.Turn
	} else {
		s.KeyTurn = unit(c.Turn)
	}
	s.Forward, s.Right = unit(s.Forward), unit(s.Right)
	return s
}

// unit holds a value between -1 and 1. A value that is not a number is 0.
func unit(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Max(-1, math.Min(1, v))
}

// Near reports whether any part of a cell is within reach of a point.
func Near(from [3]float64, cell [3]int, reach float64) bool {
	sum := 0.0
	for a := range from {
		lo := float64(cell[a])
		d := math.Max(0, math.Max(lo-from[a], from[a]-(lo+1))) // 0 when from is level with the cell
		sum += d * d
	}
	return sum <= reach*reach // false when anything is not a number
}

// Travel turns the movement keys into "turn and run": the character
// faces the way it goes and runs forwards, and does not step backwards or
// sideways. forward and right are the keys, -1 to 1 each, relative to the
// heading, an angle in radians. aim is the way the body looks now, and
// turned says the heading changed this frame.
//
// It returns the movement to give the physics (always forwards, along yaw)
// and the new way for the body to look: the way it runs while moving, the
// heading when the player turned on the spot, and unchanged otherwise.
// Values that are not finite numbers count as no movement.
func Travel(forward, right, heading, aim float64, turned bool) (f, r, yaw, newAim float64) {
	if !finite(forward, right, heading, aim) {
		if !finite(heading) {
			heading = 0
		}
		return 0, 0, heading, heading
	}
	push := math.Min(1, math.Hypot(forward, right))
	switch {
	case push > 0:
		yaw = Wrap(heading + math.Atan2(right, forward))
		return push, 0, yaw, yaw
	case turned:
		return 0, 0, heading, heading
	default:
		// Standing still: a dodge roll goes the way the body looks.
		return 0, 0, aim, aim
	}
}

// InView reports whether a ball might be seen by a camera: one at eye that
// looks along forward (of any length but none), with a vertical view angle
// of fovY radians and a picture aspect times as wide as it is high. It is for
// leaving out what is behind or beside the camera, so it errs towards true:
// it tests against the cone that just holds the picture's corners. Values
// that are not finite numbers give true.
func InView(eye, forward [3]float64, fovY, aspect float64, centre [3]float64, radius float64) bool {
	d := [3]float64{centre[0] - eye[0], centre[1] - eye[1], centre[2] - eye[2]}
	dist := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	along := d[0]*forward[0] + d[1]*forward[1] + d[2]*forward[2]
	forwardLength := math.Sqrt(forward[0]*forward[0] + forward[1]*forward[1] + forward[2]*forward[2])
	if !finite(dist, along, forwardLength, fovY, aspect, radius) || dist <= radius || forwardLength == 0 {
		return true
	}
	// The half angle of the cone through the picture's corners.
	corner := math.Atan(math.Tan(fovY/2) * math.Sqrt(1+aspect*aspect))
	// The angle from the line of sight to the ball's middle, less the angle
	// the ball itself covers.
	off := math.Acos(min(1, max(-1, along/(dist*forwardLength)))) - math.Asin(radius/dist)
	return off <= corner
}
