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

// The viewmodel's shield grip moves the shield on the hand, along its own
// frame and by the arm's scale, in first person only: the hand and the
// sword stay, and the item keeps where third person holds it.
func TestTheShieldGripMovesTheShieldOnly(t *testing.T) {
	f := firstPerson(t)
	f.View.ShieldGrip = viewmodel.Grip{} // from no grip, whatever ships
	shieldWas, _ := f.ItemCorners(OffHand)
	swordWas, _ := f.ItemCorners(MainHand)
	hand := f.place()[pose.BoneHandL]
	heldWas := f.Off.at
	f.View.ShieldGrip = viewmodel.Grip{Out: 7, Up: 1, Side: -2}
	shield, _ := f.ItemCorners(OffHand)
	sword, _ := f.ItemCorners(MainHand)
	want := hand.Then(f.Off.at).Then(rig.Shift(-2*vox, 1*vox, 7*vox))
	for i := range shield {
		lo := f.Off.Lo
		for k := range 3 {
			if i&(1<<k) != 0 {
				lo[k] = f.Off.Hi[k]
			}
		}
		if d := dist(shield[i], want.Apply(lo)); d > 1e-9 {
			t.Fatalf("corner %d is %v blocks from where the grip puts it", i, d)
		}
	}
	if d := dist(shield[0], shieldWas[0]); !(d > 7*vox*f.View.Left.Scale*0.99) {
		t.Errorf("the shield moved %v blocks, want 7 voxels and more at scale %v", d, f.View.Left.Scale)
	}
	if sword != swordWas || f.place()[pose.BoneHandL] != hand {
		t.Error("the grip moved the sword or the hand")
	}
	if f.Off.at != heldWas {
		t.Error("the grip changed how third person holds the shield")
	}
}

// With the shipped grip (#161) the shield hides the fist from the eye, as
// design's rule says (#131). With the shield moved well out of the way, the
// fist shows. An empty left hand has no fist rule.
func TestTheShieldHidesTheFist(t *testing.T) {
	f := firstPerson(t)
	seen, tried, ok := f.FistSight()
	if !ok || tried == 0 || len(seen) != 0 {
		t.Errorf("with the shipped grip: %d of %d fist points seen, ok %v", len(seen), tried, ok)
	}
	f.View.ShieldGrip = viewmodel.Grip{Out: 0, Up: 40, Side: 0}
	if seen, tried, _ := f.FistSight(); len(seen) == 0 {
		t.Errorf("with the shield lifted away: none of %d fist points seen", tried)
	}
	f.Off = nil
	if _, _, ok := f.FistSight(); ok {
		t.Error("an empty hand has a fist rule")
	}
}

// A face is turned toward the eye only when the eye is beyond that face's
// plane. When it is between a pair of planes, neither face in the pair is
// visible; the fist itself hides both of them.
func TestOnlyFacesTurnedTowardTheEyeAreTried(t *testing.T) {
	f := firstPerson(t)
	// These are valid values accepted by the playground's tuning panel. They
	// put the eye between one pair of the fist's face planes.
	f.View.Left.Forward, f.View.Left.Up, f.View.Left.Out = 0.25, 0.5, -0.25
	seen, tried, ok := f.FistSight()
	want := 2 * fistSteps * fistSteps
	if !ok || tried != want || len(seen) != want {
		t.Errorf("%d of %d fist points seen, ok %v; want %d eye-facing points", len(seen), tried, ok, want)
	}
}

// boxBlocks finds a box on the way between two points, and a point inside
// the box counts as hidden.
func TestABoxBlocksTheWay(t *testing.T) {
	at := rig.Shift(1, 0, 0).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: 0.7})).Then(rig.Mat{2, 0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0})
	lo, hi := [3]float64{-0.1, -0.1, -0.1}, [3]float64{0.1, 0.1, 0.1}
	for _, c := range []struct {
		a, b [3]float64
		want bool
	}{
		{[3]float64{-2, 0, 0}, [3]float64{4, 0, 0}, true},    // straight through
		{[3]float64{-2, 0, 0}, [3]float64{0, 0, 0}, false},   // stops short
		{[3]float64{-2, 1, 0}, [3]float64{4, 1, 0}, false},   // passes above
		{[3]float64{-2, 0, 0}, [3]float64{1, 0.05, 0}, true}, // ends inside
		{[3]float64{4, 0, 0}, [3]float64{-2, 0, 0}, true},    // the other way
	} {
		if got := boxBlocks(at, lo, hi, c.a, c.b); got != c.want {
			t.Errorf("%v to %v: %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
