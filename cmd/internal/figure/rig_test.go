package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Where a bone is in the world follows the character's place, the way it
// faces, and its pose. No window is needed to ask.
func TestWhereFollowsTheCharacter(t *testing.T) {
	m := newModel("test", "", nil, false)
	b := m.Body
	f := Figure{Model: &m, X: 10, Y: 4, Z: -3, Pose: pose.Pose{Body: b, Hips: b.HipHeight()}}
	hand, ok := f.Where("hand_r")
	if !ok {
		t.Fatal("the character has no right hand")
	}
	if math.Abs(hand[0]-10) > 1e-6 || hand[2] <= -3 || hand[1] <= 4 || hand[1] >= 4+b.Height() {
		t.Errorf("facing +X, the right hand is at %v", hand)
	}
	out := hand[2] + 3 // how far the hand is to the right of the middle
	// Turned a quarter turn to the right, the character faces +Z and its
	// right is -X.
	f.Yaw = math.Pi / 2
	turned, _ := f.Where("hand_r")
	if math.Abs(turned[0]-(10-out)) > 1e-6 || math.Abs(turned[2]+3) > 1e-6 || math.Abs(turned[1]-hand[1]) > 1e-9 {
		t.Errorf("facing +Z, the right hand is at %v; it was %v out", turned, out)
	}
	// Half way through a dodge roll the body is upside down: the head is
	// below where the hips would be.
	f.Yaw = 0
	head, _ := f.Where("head")
	f.Pose.Tumble = math.Pi
	over, _ := f.Where("head")
	if !(over[1] < head[1]-1) {
		t.Errorf("upside down, the head is at height %v; upright it was %v", over[1], head[1])
	}
	if _, ok := f.Where("tail"); ok {
		t.Error("a person has a tail")
	}
}

// The matrix handed to the graphics library moves a point as the placing does.
func TestMatrixKeepsThePlacing(t *testing.T) {
	m := rig.Shift(1, 2, 3).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: 0.7})).Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -0.4}))
	g := matrix(m)
	p := [3]float64{0.5, -1.5, 2}
	want := m.Apply(p)
	x, y, z := float32(p[0]), float32(p[1]), float32(p[2])
	got := [3]float32{
		g.M0*x + g.M4*y + g.M8*z + g.M12,
		g.M1*x + g.M5*y + g.M9*z + g.M13,
		g.M2*x + g.M6*y + g.M10*z + g.M14,
	}
	for i := range got {
		if math.Abs(float64(got[i])-want[i]) > 1e-5 {
			t.Fatalf("the point went to %v, want %v", got, want)
		}
	}
	if g.M3 != 0 || g.M7 != 0 || g.M11 != 0 || g.M15 != 1 {
		t.Errorf("the last row is %v %v %v %v", g.M3, g.M7, g.M11, g.M15)
	}
}

// Every bone with a part is drawn, once.
func TestEveryPartIsDrawnOnce(t *testing.T) {
	seen := map[int]bool{}
	for _, b := range drawOrder {
		if seen[b] {
			t.Errorf("bone %d is drawn twice", b)
		}
		seen[b] = true
	}
	for _, b := range []int{pose.BonePelvis, pose.BoneTorso, pose.BoneHead, pose.BoneThighR, pose.BoneThighL, pose.BoneShinR,
		pose.BoneShinL, pose.BoneUpperArmR, pose.BoneUpperArmL, pose.BoneForearmR, pose.BoneForearmL} {
		if !seen[b] {
			t.Errorf("bone %d has a part and is not drawn", b)
		}
	}
}
