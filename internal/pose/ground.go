package pose

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// A clip of the full layer that keys the legs, such as a kneel (#478),
// stands on the ground by itself: the hips sit where the lowest foot or
// knee just touches it, at every moment between the keys too. A clip that
// keys Hips places them itself.

// ownLegs says whether a clip sets the legs and leaves the hips to find
// the ground.
func (a *Action) ownLegs() bool {
	if a == nil || !a.Full {
		return false
	}
	legs := false
	for i := range a.Keys {
		k := &a.Keys[i]
		if k.has[jointHips] {
			return false
		}
		legs = legs || k.has[jointThighR] || k.has[jointThighL]
	}
	return legs
}

var jointHips, jointThighR, jointThighL = JointNamed("Hips"), JointNamed("HipR"), JointNamed("HipL")

// Where the leg meets the ground: the foot block's heel and toe from the
// ankle, and the front of the knee.
const (
	heelBack  = 2.0 / 16
	toeFront  = 4.5 / 16
	kneeThick = 2.0 / 16
	groundIn  = 0.08 // seconds for the hips to come under the clip's own legs, and back
)

// standing gives how high the hips are when the lowest part of the legs
// just touches the ground.
func (p *Pose) standing() float64 {
	at := rigOf(p.Body).Place(p.Stance(nil), rig.Identity, nil)
	low := 0.0
	for side := range 2 {
		shin, foot := BoneShinR, BoneFootR
		if side == Left {
			shin, foot = BoneShinL, BoneFootL
		}
		low = math.Min(low, at[shin].Origin()[1]-kneeThick)
		for _, x := range [2]float64{-heelBack, toeFront} {
			low = math.Min(low, at[foot].Apply([3]float64{x, -p.Body.Foot, 0})[1])
		}
	}
	return -low
}

// ground puts the hips where the clip's own legs stand. move is how far
// the body moves: then the stride has the legs back, and the hips.
func (a *Animator) ground(p *Pose, move float64) {
	w := 0.0
	if a.act.ownLegs() {
		w = clamp(math.Min(a.actAt, a.act.Length()-a.actAt)/groundIn, 0, 1)
	}
	if a.fade.on && a.fade.from.ownLegs() && a.fade.at < a.fade.from.Length() {
		w = 1 // cut short: the legs are still on their way back
	}
	if w *= 1 - clamp(move, 0, 1); w > 0 {
		p.Hips += (p.standing() - p.Hips) * ease(w)
	}
}
