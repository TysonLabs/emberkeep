package physics

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the server knows of a body it does not move (#635): a keeper's game
// moves the keeper and tells the server where they are. With these the
// server judges a dodge roll and a jump by the numbers the body moves by.

const (
	// RollGap is the time from the start of one dodge roll to the next, in
	// seconds.
	RollGap = rollWait
	// StepHeight is the tallest ledge a body walks up without a jump.
	StepHeight = stepHeight
	// JumpRise is how long a jump goes up, in seconds.
	JumpRise = jumpSpeed / gravity
)

// JumpHeight gives how far over the place it left the ground a body is, so
// many seconds into a jump: below 0 once it falls past that place.
func JumpHeight(t float64) float64 {
	t = math.Max(0, t)
	if most := JumpRise + maxFall/gravity; t > most { // it falls no faster
		return JumpHeight(most) - maxFall*(t-most)
	}
	return jumpSpeed*t - gravity*t*t/2
}

// standGap is how far over the ground told feet may be and still stand on
// it, in blocks.
const standGap = 0.05

// standIn is how much narrower than the body the ground is looked for, so
// that a wall the body leans on in the air is no ground.
const standIn = 0.01

// Stands says whether a body with its feet at a place stands on a world's
// blocks, or is in its water. Off the world there is nothing to stand on.
func Stands(w *world.World, pos [3]float64) (ground, water bool) {
	const wide = HalfWidth - standIn
	if !inWorld(pos) {
		return false, false
	}
	// As waterAt looks for wading, a little over the feet.
	p := Player{Pos: pos}
	water = p.waterAt(w, 0.2)
	return filled(w, [3]float64{pos[0] - wide, pos[1] - standGap, pos[2] - wide}, [3]float64{pos[0] + wide, pos[1], pos[2] + wide}), water
}

// CanRoll checks the support and swimming rules of Step at the reported start.
func CanRoll(w *world.World, pos [3]float64, onSolid bool) bool {
	p := Player{Pos: pos}
	return inWorld(pos) && (onSolid || supported(w, pos)) && !p.waterAt(w, Height/2)
}

func inWorld(pos [3]float64) bool {
	for a, size := range [3]float64{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ} {
		if !(pos[a] >= 0 && pos[a] < size) {
			return false
		}
	}
	return true
}
