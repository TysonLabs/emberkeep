package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// fpMotions are the first-person movements the shield and upper-arm rules
// of #275 are checked in.
var fpMotions = []string{"ready", "block", "slash", "slam", "combo", "combo-broken"}

// fpThrough calls see with Ironbound's viewmodel, as the game places it
// with the shipped viewmodel file, at moments through one playing of a
// movement, every frame of 1/30 s, from its start to its end.
func fpThrough(t *testing.T, motion string, see func(ms float64, f *FirstPerson)) {
	t.Helper()
	m, ok := pose.Motions[motion]
	if !ok {
		t.Fatalf("no movement %q", motion)
	}
	model := newModel("test", "", gearSets[1].sculpt(), false) // Ironbound: sword and shield
	var a pose.Animator
	a.Settle(m)
	if m.Act != nil {
		a.Start(m.Act)
	}
	period := m.Period()
	const dt = 1.0 / 30
	for clock := 0.0; clock < period; clock += dt {
		p, off := a.FirstPerson()
		f := &FirstPerson{
			Model: &model, Pose: p, Main: model.Weapon, Off: model.Shield,
			Eye:  [3]float64{0, physics.EyeHeight, 0},
			View: viewmodel.Tuned().Placed(off, a.Gait(), false),
		}
		see(clock*1000, f)
		a.Play(m, clock, dt)
	}
}

// shieldFacing gives the dot of the shield's outward face (Item.Outward)
// with the way from the face's middle to the eye: above 0 the outward
// face turns to the player.
func shieldFacing(f *FirstPerson) float64 {
	mid, way, _ := f.ShieldOutward()
	var e [3]float64
	for k := range 3 {
		e[k] = f.Eye[k] - mid[k]
	}
	return dot(way, e) / math.Sqrt(dot(e, e))
}

func dot(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// The shield's outward face points away from the player, toward the
// enemy, all through each first-person movement (#275): the player sees
// its back, as third person holds it.
func TestTheShieldFacesAwayInFirstPerson(t *testing.T) {
	for _, motion := range fpMotions {
		most, at := -2.0, 0.0
		fpThrough(t, motion, func(ms float64, f *FirstPerson) {
			if d := shieldFacing(f); d > most {
				most, at = d, ms
			}
		})
		t.Logf("%s: dot(outward, to eye) at most %.3f (%.0f ms)", motion, most, at)
		if !(most < -0.3) {
			t.Errorf("%s: the shield's outward face turns to the player: dot(outward, to eye) %.3f at %.0f ms, want below -0.3", motion, most, at)
		}
	}
}

// inFrame reports whether a point in the world lands inside the game's
// first-person frame: 70 degrees up and down at 16:9, from the eye looking
// along +X (yaw and pitch 0).
func inFrame(f *FirstPerson, p [3]float64) bool {
	ahead, up, side := p[0]-f.Eye[0], p[1]-f.Eye[1], p[2]-f.Eye[2]
	if ahead <= 0 {
		return false
	}
	half := math.Tan(35 * math.Pi / 180)
	return math.Abs(up/ahead) < half && math.Abs(side/ahead) < half*16/9
}

// upperArmInFrame reports whether a corner of either upper arm's part, as
// Ironbound is sculpted, lands inside the first-person frame.
func upperArmInFrame(f *FirstPerson) bool {
	parts := gearSets[1].sculpt().parts()
	placed := f.place()
	for _, bone := range []int{pose.BoneUpperArmR, pose.BoneUpperArmL} {
		lo, hi := boxOf(parts[bone])
		for i := range 8 {
			p := lo
			for k := range 3 {
				if i&(1<<k) != 0 {
					p[k] = hi[k]
				}
			}
			if inFrame(f, placed[bone].Apply(p)) {
				return true
			}
		}
	}
	return false
}

// The viewmodel draws no upper arm, so no shoulder piece shows at the
// screen's edges, all through each first-person movement (#275); the
// forearms and the fists are drawn. Drawn, they would come into the frame.
func TestNoUpperArmInTheFirstPersonView(t *testing.T) {
	if !viewmodel.Tuned().HideUpperArms {
		t.Fatal("the shipped viewmodel draws the upper arms")
	}
	wouldShow := false
	for _, motion := range fpMotions {
		fpThrough(t, motion, func(ms float64, f *FirstPerson) {
			for _, bone := range []int{pose.BoneUpperArmR, pose.BoneUpperArmL} {
				if f.Drawn(bone) {
					t.Fatalf("%s at %.0f ms: the upper arm %d is drawn", motion, ms, bone)
				}
			}
			for _, bone := range []int{pose.BoneForearmR, pose.BoneForearmL, pose.BoneHandR, pose.BoneHandL} {
				if !f.Drawn(bone) {
					t.Fatalf("%s at %.0f ms: bone %d is not drawn", motion, ms, bone)
				}
			}
			if f.Drawn(pose.BoneChest) || f.Drawn(pose.BoneHead) {
				t.Fatalf("%s: the body is drawn", motion)
			}
			wouldShow = wouldShow || upperArmInFrame(f)
		})
	}
	if !wouldShow {
		t.Error("no upper arm would come into the frame even if drawn: the test proves nothing")
	}
	f := firstPerson(t)
	f.View.HideUpperArms = false
	if !f.Drawn(pose.BoneUpperArmL) || !f.Drawn(pose.BoneUpperArmR) {
		t.Error("with hide_upper_arms off the upper arms are not drawn")
	}
}
