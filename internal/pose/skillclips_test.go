package pose

import (
	"math"
	"testing"
)

// The two skills that carry the body along, Leap Back and Shield Charge,
// keep their own legs while it moves (#478): the blending file gives them
// the legs, which every other clip leaves to the stride.
func TestSkillsThatMoveTheBodyKeepTheirLegs(t *testing.T) {
	at := func(act *Action, speed float64) Pose {
		var a Animator
		in := Input{Ground: true, Ready: true}
		settle(&a, in, 0.5)
		a.Start(act)
		in.Forward = speed
		for range int(math.Round(act.HitTime() / StrikeFrame)) {
			a.Advance(in, StrikeFrame)
		}
		return a.Pose()
	}
	apart := func(act *Action, speed float64) float64 {
		still, moving := at(act, 0), at(act, speed)
		return math.Abs(still.Hip[Left]-moving.Hip[Left]) + math.Abs(still.Hip[Right]-moving.Hip[Right]) + math.Abs(still.Hips-moving.Hips)
	}
	if d := apart(BowLeap, -17); d > 0.02 {
		t.Errorf("Leap Back's legs are %.2f from the clip's while the body flies back", d)
	}
	if d := apart(ShieldCharge, 17); d > 0.02 {
		t.Errorf("Shield Charge's legs are %.2f from the clip's while the body runs", d)
	}
	if d := apart(Slam, 5); d < 0.1 {
		t.Errorf("the slam's legs do not follow the stride: %.2f apart", d)
	}
}

// A clip of the whole body stands where its keys say: the feet are not
// planted under it (#478).
func TestAWholeBodyClipPlacesItsOwnFeet(t *testing.T) {
	var a Animator
	settle(&a, Input{Ground: true, Ready: true}, 0.5)
	a.Start(BowSnare)
	for a.act == BowSnare && a.Pose().StringDraw < 0.99 {
		a.Advance(Input{Ground: true, Ready: true}, StrikeFrame)
	}
	for range 30 {
		a.Advance(Input{Ground: true, Ready: true}, StrikeFrame)
	}
	p := a.Pose()
	if got := p.Hip[Left] * 180 / math.Pi; math.Abs(got-90) > 1 {
		t.Errorf("kneeling, the front thigh is at %.0f degrees, want the clip's 90", got)
	}
}
