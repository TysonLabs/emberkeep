// Package view holds the maths for looking at the player from outside: how
// far a third-person camera can sit from the player, and how the character's
// limbs swing. It does not depend on a graphics library.
package view

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	// probe is the distance between the points tested along the camera's
	// line. It is well under one block, so no block is skipped.
	probe = 0.2
	// margin keeps the camera this far in front of whatever stopped it, so
	// the view does not cut into the block's face.
	margin = 0.5
)

// open reports whether a camera may be at a point: inside the world on X and
// Z, above its floor, and not in a solid block. Above the world is open.
func open(w *world.World, p [3]float64) bool {
	x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1])), int(math.Floor(p[2]))
	if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
		return false
	}
	return !w.At(x, y, z).Solid()
}

// Reach returns how far a camera can go from a point along a direction before
// something solid is in the way, up to length. The direction must be a unit
// vector. The result is 0 when there is no room at all, or when an argument
// is not a finite number.
func Reach(w *world.World, from, dir [3]float64, length float64) float64 {
	for _, v := range [...]float64{from[0], from[1], from[2], dir[0], dir[1], dir[2], length} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0
		}
	}
	if length <= 0 || !open(w, from) {
		return 0
	}
	for d := probe; ; d += probe {
		at := math.Min(d, length)
		p := [3]float64{from[0] + dir[0]*at, from[1] + dir[1]*at, from[2] + dir[2]*at}
		if !open(w, p) {
			return math.Max(0, d-probe-margin)
		}
		if at == length {
			return length
		}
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
