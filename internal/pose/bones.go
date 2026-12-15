package pose

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The bones of a person, in the order of the rig that Body.Rig makes.
// Right comes before left, as in the pose.
const (
	BoneRoot = iota // at the hips, turning with nothing
	BonePelvis
	BoneThighR
	BoneShinR
	BoneThighL
	BoneShinL
	BoneTorso
	BoneUpperArmR
	BoneForearmR
	BoneHandR
	BoneUpperArmL
	BoneForearmL
	BoneHandL
	BoneHead
	BoneCount
)

// Where the joints of a person are that the sizes of the Body do not give,
// in blocks.
const (
	hipApart      = 3.5 / 16 // each hip joint from the middle
	shoulderApart = 8.0 / 16 // each shoulder joint from the middle
	shoulderDrop  = 2.0 / 16 // the shoulder joints below the top of the torso
	handUp        = 1.5 / 16 // the grip above the end of the forearm
)

// How the wrist keeps what is held level: past wristFree radians of bend in
// the elbow, it takes up wristGive of the rest. A runner's bent arm then
// does not point a sword at the sky.
const (
	wristFree = 0.35
	wristGive = 0.8
)

// Rig makes the skeleton of a person with this body. Its root is at the
// height of the hips.
func (b Body) Rig() *rig.Rig {
	bones := make([]rig.Bone, BoneCount)
	set := func(i int, name string, parent int, x, y, z float64) {
		bones[i] = rig.Bone{Name: name, Parent: parent, At: [3]float64{x, y, z}}
	}
	set(BoneRoot, "root", -1, 0, 0, 0)
	set(BonePelvis, "pelvis", BoneRoot, 0, 0, 0)
	set(BoneThighR, "thigh_r", BonePelvis, 0, 0, hipApart)
	set(BoneShinR, "shin_r", BoneThighR, 0, -b.Thigh, 0)
	set(BoneThighL, "thigh_l", BonePelvis, 0, 0, -hipApart)
	set(BoneShinL, "shin_l", BoneThighL, 0, -b.Thigh, 0)
	set(BoneTorso, "torso", BoneRoot, 0, 0, 0)
	set(BoneUpperArmR, "upper_arm_r", BoneTorso, 0, b.Torso-shoulderDrop, shoulderApart)
	set(BoneForearmR, "forearm_r", BoneUpperArmR, 0, -b.UpperArm, 0)
	set(BoneHandR, "hand_r", BoneForearmR, 0, -b.Forearm+handUp, 0)
	set(BoneUpperArmL, "upper_arm_l", BoneTorso, 0, b.Torso-shoulderDrop, -shoulderApart)
	set(BoneForearmL, "forearm_l", BoneUpperArmL, 0, -b.UpperArm, 0)
	set(BoneHandL, "hand_l", BoneForearmL, 0, -b.Forearm+handUp, 0)
	set(BoneHead, "head", BoneTorso, 0, b.Torso+b.Neck, 0)
	r, err := rig.New(bones)
	if err != nil {
		panic("pose: the person's rig is wrong: " + err.Error()) // a mistake in this file
	}
	return r
}

// Stance gives how far each bone of the person's rig is turned in this
// pose. It writes into s, which is made longer if it is too short, and
// gives it back.
func (p *Pose) Stance(s rig.Stance) rig.Stance {
	if cap(s) < BoneCount {
		s = make(rig.Stance, BoneCount)
	}
	s = s[:BoneCount]
	clear(s)
	// The hips, and the legs with them, turn against the shoulders.
	s[BonePelvis] = rig.Turns{{Axis: rig.Yaw, Angle: p.HipTwist}}
	s[BoneTorso] = rig.Turns{{Axis: rig.Pitch, Angle: -p.Lean}, {Axis: rig.Tilt, Angle: p.Roll}, {Axis: rig.Yaw, Angle: p.Twist}}
	s[BoneHead] = rig.Turns{{Axis: rig.Yaw, Angle: p.HeadYaw}, {Axis: rig.Pitch, Angle: p.HeadPitch}}
	for i, side := range [2]float64{1, -1} {
		thigh, shin, upper, fore, hand := BoneThighR, BoneShinR, BoneUpperArmR, BoneForearmR, BoneHandR
		if i == Left {
			thigh, shin, upper, fore, hand = BoneThighL, BoneShinL, BoneUpperArmL, BoneForearmL, BoneHandL
		}
		s[thigh] = rig.Turns{{Axis: rig.Tilt, Angle: -side * p.HipOut[i]}, {Axis: rig.Pitch, Angle: p.Hip[i]}}
		s[shin] = rig.Turns{{Axis: rig.Pitch, Angle: -p.Knee[i]}}
		s[upper] = rig.Turns{{Axis: rig.Tilt, Angle: -side * p.ArmOut[i]}, {Axis: rig.Pitch, Angle: p.Arm[i]}}
		s[fore] = rig.Turns{{Axis: rig.Pitch, Angle: p.Elbow[i]}}
		if i == Right { // the hand that holds the weapon
			s[hand] = rig.Turns{{Axis: rig.Pitch, Angle: p.Wrist - wristGive*math.Max(0, p.Elbow[i]-wristFree)}}
		}
	}
	return s
}
