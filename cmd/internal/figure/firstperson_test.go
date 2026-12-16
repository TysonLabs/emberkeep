package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

func nearAt(a, b [3]float64) bool {
	return math.Abs(a[0]-b[0]) < 1e-9 && math.Abs(a[1]-b[1]) < 1e-9 && math.Abs(a[2]-b[2]) < 1e-9
}

func firstPerson(t *testing.T) *FirstPerson {
	t.Helper()
	m := newModel("test", "", gearSets[1].sculpt(), false) // Ironbound: sword and shield
	var a pose.Animator
	a.Settle(pose.Motions["stand"])
	return &FirstPerson{Model: &m, Pose: a.Pose(), Main: m.Weapon, Off: m.Shield, Eye: [3]float64{4, 2, -3}, View: viewmodel.Tuned()}
}

// Each shoulder is where the viewmodel file puts it, in the camera's
// frame, whichever way the camera looks; the left mirrors the right.
func TestTheShouldersArePlacedInTheView(t *testing.T) {
	f := firstPerson(t)
	f.View.Right = viewmodel.Place{Forward: 0.5, Up: -0.2, Out: 0.6, Scale: 1}
	f.View.Left = f.View.Right
	for _, look := range [][2]float64{{0, 0}, {1.2, 0}, {-2, 0.5}, {0.4, -0.7}} {
		f.Yaw, f.Pitch = look[0], look[1]
		placed := f.place()
		cam := f.Camera()
		if got, want := placed[pose.BoneUpperArmR].Origin(), cam.Apply([3]float64{0.5, -0.2, 0.6}); !nearAt(got, want) {
			t.Errorf("look %v: right shoulder at %v, want %v", look, got, want)
		}
		if got, want := placed[pose.BoneUpperArmL].Origin(), cam.Apply([3]float64{0.5, -0.2, -0.6}); !nearAt(got, want) {
			t.Errorf("look %v: left shoulder at %v, want %v", look, got, want)
		}
	}
}

// The arm keeps its own bend: the hand is as far from the shoulder as in
// the body, times the scale; and yaw turns it in toward the middle.
func TestTheArmKeepsItsBendAndTurnsIn(t *testing.T) {
	f := firstPerson(t)
	f.View.Right = viewmodel.Place{Forward: 0.5, Out: 0.6, Scale: 1}
	body := f.Model.Rig.Place(f.Pose.Stance(nil), rig.Shift(0, f.Pose.Hips, 0), nil)
	reach := dist(body[pose.BoneUpperArmR].Origin(), body[pose.BoneHandR].Origin())
	placed := f.place()
	if got := dist(placed[pose.BoneUpperArmR].Origin(), placed[pose.BoneHandR].Origin()); math.Abs(got-reach) > 1e-9 {
		t.Errorf("shoulder to hand %v, want the body's %v", got, reach)
	}
	f.View.Right.Scale = 2
	placed = f.place()
	if got := dist(placed[pose.BoneUpperArmR].Origin(), placed[pose.BoneHandR].Origin()); math.Abs(got-2*reach) > 1e-9 {
		t.Errorf("scaled 2: shoulder to hand %v, want %v", got, 2*reach)
	}
	f.View.Right.Scale = 1
	sideOf := func() float64 { return f.place()[pose.BoneHandR].Origin()[2] - f.Eye[2] }
	straight := sideOf()
	f.View.Right.Yaw = 30
	if turned := sideOf(); !(turned < straight) {
		t.Errorf("yaw 30 moves the right hand from %v to %v to the side, not in", straight, turned)
	}
}

// The shield's box is held in the left hand, in the view.
func TestTheShieldBoxIsInTheLeftHand(t *testing.T) {
	f := firstPerson(t)
	c, ok := f.ItemCorners(OffHand)
	if !ok {
		t.Fatal("no shield")
	}
	hand := f.place()[pose.BoneHandL].Origin()
	var mid [3]float64
	for _, p := range c {
		for k := range 3 {
			mid[k] += p[k] / 8
		}
	}
	if d := dist(mid, hand); d > 1 {
		t.Errorf("the shield's middle is %v blocks from the left hand", d)
	}
	f.Off = nil
	if _, ok := f.ItemCorners(OffHand); ok {
		t.Error("an empty hand has a box")
	}
}

func dist(a, b [3]float64) float64 { return math.Sqrt(sq(a[0]-b[0]) + sq(a[1]-b[1]) + sq(a[2]-b[2])) }
func sq(v float64) float64         { return v * v }
