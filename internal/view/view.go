// Package view holds the maths for looking at the player from outside: how
// far a third-person camera can sit from the player, and how the character's
// limbs swing. It does not depend on a graphics library.
package view

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// margin keeps the camera this far in front of whatever stopped it, so the
// view does not cut into the block's face.
const margin = 0.5

// open reports whether a camera may be in a cell: inside the world on X and
// Z, above its floor, and not a solid block. Above the world is open.
func open(w *world.World, x, y, z int) bool {
	if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
		return false
	}
	return !w.At(x, y, z).Solid()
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

// Pick finds the block a line points at: the first block on it that is not
// air or water, and that the line enters before it has gone length. hit is that block's cell, and
// before is the cell the line was in just before it, which is where a new
// block would go. The direction must be a unit vector.
//
// ok is false when there is no such block in range, when the line starts
// inside a block, when it leaves the world first, or when an argument is not
// a finite number.
func Pick(w *world.World, from, dir [3]float64, length float64) (hit, before [3]int, ok bool) {
	if !finite(from[0], from[1], from[2], dir[0], dir[1], dir[2], length) {
		return hit, before, false
	}
	before = cellOf(from)
	if !world.InWorld(before[0], before[1], before[2]) || pickable(w, before) {
		return hit, before, false
	}
	cells(from, dir, length, func(c [3]int, at float64) bool {
		if !world.InWorld(c[0], c[1], c[2]) {
			return false
		}
		if pickable(w, c) {
			hit, ok = c, true
			return false
		}
		before = c
		return true
	})
	return hit, before, ok
}

func pickable(w *world.World, c [3]int) bool {
	b := w.At(c[0], c[1], c[2])
	return b != world.Air && b != world.Water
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

// Gait tuning.
const (
	strideLength = 5.0  // blocks walked for one full swing of the legs
	fullSwing    = 0.75 // the widest limb angle, in radians
	swingAt      = 9.0  // the speed, in blocks a second, that gives the widest swing
	settle       = 10.0 // how fast the swing follows a change of speed, per second
)

// Gait is the walking animation of a character: how far through a stride it
// is, and how wide the limbs swing.
type Gait struct {
	phase float64 // radians through the stride
	width float64 // 0 standing still, 1 at full swing
}

// Advance moves the gait on by dt seconds at a sideways speed in blocks a
// second. Values that are not finite numbers are ignored.
func (g *Gait) Advance(speed, dt float64) {
	if math.IsNaN(speed) || math.IsInf(speed, 0) || !(dt > 0) || math.IsInf(dt, 0) {
		return
	}
	speed = math.Abs(speed)
	g.phase = math.Mod(g.phase+speed*dt/strideLength*2*math.Pi, 2*math.Pi)
	want := math.Min(1, speed/swingAt)
	g.width += (want - g.width) * math.Min(1, settle*dt)
	if want == 0 && g.width < 0.01 {
		// Standing still: come to rest with the limbs straight, ready to
		// start the next walk from the middle of a stride.
		g.width, g.phase = 0, 0
	}
}

// Swing returns the angle of the right leg and left arm in radians, positive
// forwards. The other leg and arm take the opposite angle.
func (g *Gait) Swing() float64 {
	return math.Sin(g.phase) * g.width * fullSwing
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

// Controls is what the player is pressing in third person. Each axis is -1,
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

// Steer works out third-person steering. Its rules are the usual ones for
// this kind of game:
//
//   - With no mouse button held the cursor is free and the mouse turns nothing.
//   - The right button makes the mouse turn the character, and the camera
//     with it. It also makes the turn keys strafe.
//   - The left button alone makes the mouse turn only the camera.
//   - Both buttons together walk forward.
//   - Without the right button, the turn keys turn the character.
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

// Click limits: a press counts as a click when the button comes up again
// within tapTime seconds and the mouse moved less than tapTravel pixels.
const (
	tapTime   = 0.3
	tapTravel = 6.0
)

// Tap tells a click from a drag for one mouse button. In third person a
// drag turns the view, so only a click may act on the world.
type Tap struct {
	down    bool
	spoiled bool    // this press can no longer be a click
	held    float64 // seconds since the press
	moved   float64 // pixels the mouse has travelled since the press
}

// Update takes one frame: whether the button is down, whether something else
// rules a click out (the other button is down), the mouse movement in pixels
// and the frame time in seconds. It reports true on the frame the button
// comes up, if the press was a click.
func (t *Tap) Update(down, spoil bool, dx, dy, dt float64) bool {
	if !down {
		// The button was still down during the interval since the previous
		// frame. Count that last interval and its movement before deciding
		// whether the release completes a click.
		if t.down {
			t.held += dt
			t.moved += math.Hypot(dx, dy)
			if !(t.held <= tapTime) || !(t.moved <= tapTravel) {
				t.spoiled = true
			}
		}
		clicked := t.down && !t.spoiled && !spoil
		*t = Tap{}
		return clicked
	}
	if !t.down {
		*t = Tap{down: true, spoiled: spoil}
		return false
	}
	t.held += dt
	t.moved += math.Hypot(dx, dy)
	// Written so that a value that is not a number spoils the click.
	if spoil || !(t.held <= tapTime) || !(t.moved <= tapTravel) {
		t.spoiled = true
	}
	return false
}
