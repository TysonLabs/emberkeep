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

// Reach returns how far a camera can go from a point along a direction, up
// to length, and stay half a block clear of anything solid on that line. The
// direction must be a unit vector. The result is 0 when there is no room at
// all, or when an argument is not a finite number.
//
// It visits every cell the line passes through, in order, so a block that
// the line only clips at a corner still stops it.
func Reach(w *world.World, from, dir [3]float64, length float64) float64 {
	for _, v := range [...]float64{from[0], from[1], from[2], dir[0], dir[1], dir[2], length} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0
		}
	}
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
	if length <= 0 || !open(w, cell[0], cell[1], cell[2]) {
		return 0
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
		if at >= length+margin {
			return length // nothing solid on the line, or within the margin past its end
		}
		cell[a] += step[a]
		if !open(w, cell[0], cell[1], cell[2]) {
			return math.Max(0, math.Min(length, at-margin))
		}
		next[a] += each[a]
	}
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

const (
	settleRate = 3.5   // how fast a turned camera comes back, per second
	settled    = 0.002 // an angle this small, in radians, counts as straight behind
)

// Settle returns a camera's swing away from straight behind the character,
// dt seconds nearer to zero. It goes the short way round, and the result does
// not depend on the frame rate.
func Settle(swing, dt float64) float64 {
	swing = Wrap(swing)
	if !(dt > 0) || math.IsInf(dt, 0) {
		return swing
	}
	swing *= math.Exp(-settleRate * dt)
	if math.Abs(swing) < settled {
		return 0
	}
	return swing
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
