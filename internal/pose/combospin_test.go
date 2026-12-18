package pose

import (
	"math"
	"testing"
)

// The combo's third hit spins the body a full turn clockwise on Twist and
// HipTwist (#243). While the body moves, the shipped blending file lets
// the combo's pelvis take the clip (#274), so the hips and the legs turn
// with the torso and the legs keep the stride's swing.

// comboWithoutOwnMask is the shipped blending file with the default mask
// for every clip: as it was before #274.
func comboWithoutOwnMask(t *testing.T) *Blending {
	t.Helper()
	shipped := blending
	if shipped.masks[maskDefault] == nil {
		t.Fatal("the shipped blending file has no default mask")
	}
	return &Blending{masks: map[string][]float64{maskDefault: shipped.masks[maskDefault]}, fades: shipped.fades}
}

// comboRests are the ways the third-person body rests in fighting mode:
// the Ready guard as tools show it, and the relaxed rest of #270 as the
// game plays it.
var comboRests = map[string]Rest{"guard": RestGuard, "relaxed": RestRelaxed}

// clipMoving moves with an input for a second, starts a clip, and moves on
// for ms milliseconds of it.
func clipMoving(in Input, clip *Action, ms float64) *Animator {
	var a Animator
	run(&a, in, 1)
	a.Start(clip)
	run(&a, in, ms/1000)
	return &a
}

// Moving, the combo's HipTwist follows the clip through the spin: near
// its half turn at 1100 ms the hips are turned round, not facing ahead
// over the stride.
func TestTheCombosSpinTurnsTheHipsWhileMoving(t *testing.T) {
	for rest, r := range comboRests {
		for _, speed := range []float64{3, 9, 14} {
			in := Input{Forward: speed, Ground: true, Ready: true, Rest: r}
			for _, ms := range []float64{1080, 1100, 1120} {
				p := clipMoving(in, Combo, ms).Pose()
				if got := math.Abs(p.HipTwist) * 180 / math.Pi; got < 150 {
					t.Errorf("%s rest, %v blocks a second, %v ms: HipTwist is %.1f°, want the spin's half turn (150° and more)", rest, speed, ms, got)
				}
			}
		}
	}
}

// The combo's own mask changes only the hips' turn while moving: the
// stride's leg swing and the upper body are as they were with the default
// mask, through the whole combo.
func TestTheCombosMaskKeepsTheStride(t *testing.T) {
	old := comboWithoutOwnMask(t)
	shipped := blending
	t.Cleanup(func() { UseBlending(shipped) })
	for rest, r := range comboRests {
		for _, speed := range []float64{3, 9} {
			in := Input{Forward: speed, Ground: true, Ready: true, Rest: r}
			turned := false
			for ms := 50.0; ms < Combo.Length()*1000; ms += 50 {
				a := clipMoving(in, Combo, ms)
				p := a.Pose()
				UseBlending(old)
				before := a.Pose()
				UseBlending(shipped)
				if !same(legSwing(&p), legSwing(&before), 1e-12) {
					t.Errorf("%s rest, %v blocks a second, %v ms: the legs swing %v, before %v", rest, speed, ms, legSwing(&p), legSwing(&before))
				}
				if !same(upper(&p), upper(&before), 1e-12) {
					t.Errorf("%s rest, %v blocks a second, %v ms: the upper body is %v, before %v", rest, speed, ms, upper(&p), upper(&before))
				}
				if math.Abs(p.HipTwist-before.HipTwist) > 1e-6 {
					turned = true
				}
			}
			if !turned {
				t.Errorf("%s rest, %v blocks a second: the combo's mask turns the hips no differently", rest, speed)
			}
		}
	}
}

// legSwing gives the joints of the legs, without the hips' turn.
func legSwing(p *Pose) []float64 {
	return []float64{p.Hips, p.Hip[0], p.Hip[1], p.HipOut[0], p.HipOut[1], p.Knee[0], p.Knee[1]}
}

// Standing, and for every other clip while moving, the combo's own mask
// changes nothing.
func TestTheCombosMaskChangesNothingElse(t *testing.T) {
	old := comboWithoutOwnMask(t)
	shipped := blending
	t.Cleanup(func() { UseBlending(shipped) })
	check := func(name string, in Input, clip *Action) {
		for ms := 50.0; ms < clip.Length()*1000; ms += 50 {
			a := clipMoving(in, clip, ms)
			p := a.Pose()
			UseBlending(old)
			before := a.Pose()
			UseBlending(shipped)
			if !same(each(p), each(before), 0) {
				t.Errorf("%s, %v at %v ms: the pose differs with the combo's mask", name, clip.Name, ms)
				return
			}
		}
	}
	for rest, r := range comboRests {
		check(rest+" standing", Input{Ground: true, Ready: true, Rest: r}, Combo)
		for _, clip := range []*Action{Slash, Chop, Thrust, Slam, ComboBroken} {
			check(rest+" running", Input{Forward: 9, Ground: true, Ready: true, Rest: r}, clip)
		}
	}
}
