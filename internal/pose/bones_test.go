package pose

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

func placed(t *testing.T, p Pose) (*rig.Rig, []rig.Mat) {
	t.Helper()
	r := p.Body.Rig()
	return r, r.Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil)
}

func TestThePersonsRigHasEveryBoneInItsPlace(t *testing.T) {
	b := Standard
	r := b.Rig()
	if len(r.Bones) != BoneCount {
		t.Fatalf("%d bones, want %d", len(r.Bones), BoneCount)
	}
	for name, want := range map[string]int{"root": BoneRoot, "pelvis": BonePelvis, "thigh_r": BoneThighR, "shin_l": BoneShinL,
		"torso": BoneTorso, "forearm_r": BoneForearmR, "hand_r": BoneHandR, "hand_l": BoneHandL, "head": BoneHead} {
		if got, ok := r.Find(name); !ok || got != want {
			t.Errorf("%s is bone %d, %v; want %d", name, got, ok, want)
		}
	}
}

// Standing straight, the joints are where the sizes of the body put them.
func TestAStandingPersonsJointsAreWhereTheBodySays(t *testing.T) {
	b := Standard
	p := Pose{Body: b, Hips: b.HipHeight()}
	_, at := placed(t, p)
	close := func(name string, got [3]float64, x, y, z float64) {
		t.Helper()
		if math.Abs(got[0]-x) > 1e-9 || math.Abs(got[1]-y) > 1e-9 || math.Abs(got[2]-z) > 1e-9 {
			t.Errorf("%s is at %v, want %v %v %v", name, got, x, y, z)
		}
	}
	hips := b.HipHeight()
	close("the right knee", at[BoneShinR].Origin(), 0, hips-b.Thigh, hipApart)
	close("the left knee", at[BoneShinL].Origin(), 0, hips-b.Thigh, -hipApart)
	close("the neck", at[BoneHead].Origin(), 0, hips+b.Torso+b.Neck, 0)
	close("the right elbow", at[BoneForearmR].Origin(), 0, hips+b.Torso-shoulderDrop-b.UpperArm, shoulderApart)
	close("the left wrist", at[BoneHandL].Origin(), 0, hips+b.Torso-shoulderDrop-b.UpperArm-b.Forearm+WristUp, -shoulderApart)
	close("the left grip", at[BoneGripL].Origin(), 0, hips+b.Torso-shoulderDrop-b.UpperArm-b.Forearm+handUp, -shoulderApart)
	close("the right grip", at[BoneGripR].Origin(), 0, hips+b.Torso-shoulderDrop-b.UpperArm-b.Forearm+handUp, shoulderApart)
	close("the chest", at[BoneChest].Origin(), 0, hips+ChestUp, 0)
	close("the right shoulder blade", at[BoneShoulderR].Origin(), 0, hips+b.Torso-shoulderDrop, bladeIn)
	close("the right shoulder", at[BoneUpperArmR].Origin(), 0, hips+b.Torso-shoulderDrop, shoulderApart)
	// The sole of the foot is on the ground.
	sole := at[BoneShinR].Apply([3]float64{0, -b.Shin - b.Foot, 0})
	close("the right sole", sole, 0, 0, hipApart)
}

// Each joint of the pose turns its bone the way its name says.
func TestEachJointTurnsItsBone(t *testing.T) {
	b := Standard
	stand := Pose{Body: b, Hips: b.HipHeight()}
	_, was := placed(t, stand)
	moved := func(change func(*Pose), bone int) [3]float64 {
		p := stand
		change(&p)
		_, at := placed(t, p)
		o, w := at[bone].Origin(), was[bone].Origin()
		return [3]float64{o[0] - w[0], o[1] - w[1], o[2] - w[2]}
	}
	for name, c := range map[string]struct {
		change func(*Pose)
		bone   int
		axis   int
		sign   float64
	}{
		"the right thigh forwards takes the knee forwards": {func(p *Pose) { p.Hip[Right] = 0.5 }, BoneShinR, 0, 1},
		"the left thigh out takes the knee left":           {func(p *Pose) { p.HipOut[Left] = 0.5 }, BoneShinL, 2, -1},
		"the right thigh out takes the knee right":         {func(p *Pose) { p.HipOut[Right] = 0.5 }, BoneShinR, 2, 1},
		"a lean takes the head forwards":                   {func(p *Pose) { p.Lean = 0.3 }, BoneHead, 0, 1},
		"a roll takes the head right":                      {func(p *Pose) { p.Roll = 0.3 }, BoneHead, 2, 1},
		"a twist right takes the right shoulder back":      {func(p *Pose) { p.Twist = 0.4 }, BoneUpperArmR, 0, -1},
		"a hip twist right takes the right hip back":       {func(p *Pose) { p.HipTwist = 0.4 }, BoneThighR, 0, -1},
		"the right arm forwards takes the elbow forwards":  {func(p *Pose) { p.Arm[Right] = 0.6 }, BoneForearmR, 0, 1},
		"the left arm out takes the elbow left":            {func(p *Pose) { p.ArmOut[Left] = 0.6 }, BoneForearmL, 2, -1},
		"a bent elbow takes the hand forwards":             {func(p *Pose) { p.Elbow[Left] = 0.8 }, BoneHandL, 0, 1},
	} {
		d := moved(c.change, c.bone)
		if d[c.axis]*c.sign < 0.01 {
			t.Errorf("%s: it moved by %v", name, d)
		}
	}
	// A bent knee takes the foot back, not the knee.
	p := stand
	p.Knee[Right] = 1
	_, at := placed(t, p)
	if foot := at[BoneShinR].Apply([3]float64{0, -b.Shin, 0}); foot[0] > -0.3 {
		t.Errorf("with the knee bent the ankle is at %v", foot)
	}
	// The head turns about its own joint: the joint stays, what is in
	// front of the face moves right.
	p = stand
	p.HeadYaw = 0.5
	_, at = placed(t, p)
	if nose := at[BoneHead].Apply([3]float64{1, 0, 0}); nose[2] < 0.3 {
		t.Errorf("with the head turned right, a point in front of the face is at %v", nose)
	}
}

// Only what the weapon hand holds gives at the grip, and only once the
// elbow is bent past the free part; AutoBendOff takes the give away. The
// fists do not turn with it.
func TestTheWeaponHandGivesAtTheGrip(t *testing.T) {
	p := Pose{Body: Standard}
	p.Elbow = [2]float64{1.2, 1.2}
	s := p.Stance(nil)
	if got, want := s[BoneGripR][0], (rig.Turn{Axis: rig.Pitch, Angle: -wristGive * (1.2 - wristFree)}); got != want {
		t.Errorf("the right grip is turned %+v, want %+v", got, want)
	}
	for _, b := range []int{BoneHandR, BoneHandL, BoneGripL} {
		for _, turn := range s[b] {
			if turn.Angle != 0 {
				t.Errorf("bone %d is turned %+v", b, s[b])
			}
		}
	}
	p.AutoBendOff = 0.5
	if s = p.Stance(s); math.Abs(s[BoneGripR][0].Angle+0.5*wristGive*(1.2-wristFree)) > 1e-15 {
		t.Errorf("half off, the grip is turned %v", s[BoneGripR][0].Angle)
	}
	p.AutoBendOff, p.Wrist = 1, 0.3
	if s = p.Stance(s); s[BoneGripR][0].Angle != 0.3 {
		t.Errorf("with the auto-bend off the grip is turned %v, want the Wrist alone", s[BoneGripR][0].Angle)
	}
	p.AutoBendOff, p.Wrist = 0, 0
	p.Elbow = [2]float64{0.2, 0.2}
	if s = p.Stance(s); s[BoneGripR][0].Angle != 0 {
		t.Errorf("with the elbow nearly straight the grip is turned %v", s[BoneGripR][0].Angle)
	}
	// The stance is written into the room given.
	buf := make(rig.Stance, 0, BoneCount)
	if got := p.Stance(buf); len(got) != BoneCount || &got[0] != &buf[:1][0] {
		t.Error("Stance did not use the room it was given")
	}
}
