package figure

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// How the War Drum rides on its straps (docs/storyboards/war-drum.md): it
// must never pass through a raised knee, so it goes up on the chest as a
// thigh comes up, and lies flatter there. It follows from the pose alone,
// so it is right in every clip and in a run.
const (
	drumFrom = 40 * math.Pi / 180 // how far a thigh comes up before the drum goes with it
	drumFull = 80 * math.Pi / 180 // and where the drum is as high as it goes
	drumUp   = 0.42               // blocks up, at the most
	drumOut  = 0.08               // and out
	drumFlat = 8 * math.Pi / 180  // how much flatter it lies there
)

// atIn gives where a worn thing is in its bone's frame with the body in a
// pose. Only the drum moves on its straps.
func (w *WornItem) atIn(p *pose.Pose) rig.Mat {
	if w.Name != WarDrumName {
		return w.at
	}
	// A thigh that is turned out passes beside the drum.
	knee := math.Max(p.Hip[pose.Right]*math.Cos(p.HipOut[pose.Right]), p.Hip[pose.Left]*math.Cos(p.HipOut[pose.Left]))
	x := math.Max(0, math.Min(1, (knee-drumFrom)/(drumFull-drumFrom)))
	x = x * x * (3 - 2*x)
	return rig.Shift(drumOut*x, drumUp*x, 0).Then(w.at).Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: drumFlat * x}))
}
