package physics

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// A whole grounded lean is the change of speed of a walk's first tick
// from standing (#235): pose.FullAccel must follow the movement's tuning.
// The script previews' ticks and the scripts' grips are these too.
func TestAWholeLeanIsAWalksFirstTick(t *testing.T) {
	if got := walkSpeed * groundGrip / Tick; math.Abs(got-pose.FullAccel) > 1e-9 {
		t.Errorf("a walk's first tick changes the speed by %v a second, pose.FullAccel is %v", got, pose.FullAccel)
	}
	w := arena()
	p := Player{Pos: [3]float64{64, ground, 64}}
	p.Step(w, Input{})
	before := p.Vel
	p.Step(w, Input{Forward: 1})
	if got := math.Hypot(p.Vel[0]-before[0], p.Vel[2]-before[2]) / Tick; math.Abs(got-pose.FullAccel) > 1e-9 {
		t.Errorf("the first tick of a walk changes the speed by %v a second, want %v", got, pose.FullAccel)
	}
}
