package pose

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The bones of a person, in the order of the rig that Body.Rig makes.
// Right comes before left, as in the pose. A bone comes after its parent.
const (
	BoneRoot = iota // at the hips, turning with nothing
	BonePelvis
	BoneThighR
	BoneShinR
	BoneThighL
	BoneShinL
	BoneTorso // the belly: the torso below the chest
	BoneChest
	BoneShoulderR // the shoulder blade: a hidden pivot inside the chest
	BoneUpperArmR
	BoneForearmR
	BoneHandR // the fist, turning at the wrist
	BoneGripR // where a held thing is gripped, inside the fist
	BoneShoulderL
	BoneUpperArmL
	BoneForearmL
	BoneHandL
	BoneGripL
	BoneNeck // between the chest and the head: a hidden pivot (#202)
	BoneHead
	// The feet and the toes (#202): each foot is cut from its shin at the
	// ankle, and each toe from its foot at ToeAhead.
	BoneFootR
	BoneToeR
	BoneFootL
	BoneToeL
	BoneCount
)

// Where the joints of a person are that the sizes of the Body do not give,
// in blocks.
const (
	hipApart      = 3.5 / 16 // each hip joint from the middle
	shoulderApart = 8.0 / 16 // each shoulder joint from the middle
	shoulderDrop  = 2.0 / 16 // the shoulder joints below the top of the torso
	handUp        = 1.5 / 16 // the grip above the end of the forearm
	// ChestUp is the chest's joint above the hips, about the middle of the
	// torso, where the chest of the built-in characters gets wider. The
	// torso part is cut there: below is the belly, above the chest.
	ChestUp = 8.0 / 16
	// bladeIn is how far from the middle each shoulder blade turns, at the
	// height of the shoulder joints: near the inner top of the chest.
	bladeIn = 2.0 / 16
	// WristUp is the wrist above the end of the forearm: the top of the
	// fist. The forearm part is cut there, Forearm-WristUp below the
	// elbow: the fist below the line turns with the hand.
	WristUp = 3.0 / 16
	// ToeAhead is the toe's joint in front of the ankle, at the sole: the
	// line between the back two thirds of each foot block and the front
	// third (#202). The foot part is cut there.
	ToeAhead = 2.5 / 16
)

// How the wrist keeps what is held level: past wristFree radians of bend in
// the elbow, it takes up wristGive of the rest. A runner's bent arm then
// does not point a sword at the sky. It turns what is held about the grip,
// as Wrist does, not the fist; AutoBendOff turns it off.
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
	set(BoneChest, "chest", BoneTorso, 0, ChestUp, 0)
	shoulder := b.Torso - shoulderDrop - ChestUp // the shoulder joints above the chest's
	for i, side := range [2]float64{1, -1} {
		blade, upper, fore, hand, grip := BoneShoulderR, BoneUpperArmR, BoneForearmR, BoneHandR, BoneGripR
		suffix := "_r"
		if i == Left {
			blade, upper, fore, hand, grip = BoneShoulderL, BoneUpperArmL, BoneForearmL, BoneHandL, BoneGripL
			suffix = "_l"
		}
		set(blade, "shoulder"+suffix, BoneChest, 0, shoulder, side*bladeIn)
		set(upper, "upper_arm"+suffix, blade, 0, 0, side*(shoulderApart-bladeIn))
		set(fore, "forearm"+suffix, upper, 0, -b.UpperArm, 0)
		set(hand, "hand"+suffix, fore, 0, -b.Forearm+WristUp, 0)
		set(grip, "grip"+suffix, hand, 0, handUp-WristUp, 0)
	}
	set(BoneNeck, "neck", BoneChest, 0, b.Torso-ChestUp, 0)
	set(BoneHead, "head", BoneNeck, 0, b.Neck, 0)
	for i := range 2 {
		shin, foot, toe, suffix := BoneShinR, BoneFootR, BoneToeR, "_r"
		if i == Left {
			shin, foot, toe, suffix = BoneShinL, BoneFootL, BoneToeL, "_l"
		}
		set(foot, "foot"+suffix, shin, 0, -b.Shin, 0)
		set(toe, "toe"+suffix, foot, ToeAhead, -b.Foot, 0)
	}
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
	s[BoneChest] = chestTurns(p.ChestLean, p.ChestRoll, p.ChestTwist)
	s[BoneNeck] = rig.Turns{{Axis: rig.Yaw, Angle: p.NeckTwist}, {Axis: rig.Pitch, Angle: -p.NeckNod}}
	s[BoneHead] = rig.Turns{{Axis: rig.Yaw, Angle: p.HeadYaw}, {Axis: rig.Pitch, Angle: p.HeadPitch}}
	for i, side := range [2]float64{1, -1} {
		thigh, shin, blade, upper, fore, hand := BoneThighR, BoneShinR, BoneShoulderR, BoneUpperArmR, BoneForearmR, BoneHandR
		if i == Left {
			thigh, shin, blade, upper, fore, hand = BoneThighL, BoneShinL, BoneShoulderL, BoneUpperArmL, BoneForearmL, BoneHandL
		}
		s[thigh] = rig.Turns{{Axis: rig.Tilt, Angle: -side * p.HipOut[i]}, {Axis: rig.Pitch, Angle: p.Hip[i]}}
		s[shin] = rig.Turns{{Axis: rig.Pitch, Angle: -p.Knee[i]}}
		s[blade] = rig.Turns{{Axis: rig.Tilt, Angle: -side * p.ShoulderUp[i]}, {Axis: rig.Yaw, Angle: -side * p.ShoulderFwd[i]}}
		s[upper] = rig.Turns{{Axis: rig.Tilt, Angle: -side * p.ArmOut[i]}, {Axis: rig.Pitch, Angle: p.Arm[i]}}
		// The forearm rolls about its own length, as the elbow has bent it.
		s[fore] = rig.Turns{{Axis: rig.Pitch, Angle: p.Elbow[i]}, {Axis: rig.Yaw, Angle: side * p.ForearmRoll[i]}}
		s[hand] = handTurns(i, p.WristRoll[i], p.WristBend[i], p.WristSide[i])
		foot, toe := BoneFootR, BoneToeR
		if i == Left {
			foot, toe = BoneFootL, BoneToeL
		}
		s[foot] = rig.Turns{{Axis: rig.Pitch, Angle: p.Ankle[i]}}
		s[toe] = rig.Turns{{Axis: rig.Pitch, Angle: p.Toe[i]}}
	}
	// What the weapon hand holds turns in the fist, about the grip.
	give := wristGive * math.Max(0, p.Elbow[Right]-wristFree) * (1 - clamp(p.AutoBendOff, 0, 1))
	s[BoneGripR] = rig.Turns{{Axis: rig.Pitch, Angle: p.Wrist - give}, {Axis: rig.Yaw, Angle: p.GripTwist[Right]}}
	s[BoneGripL] = rig.Turns{{Axis: rig.Pitch, Angle: p.GripL}, {Axis: rig.Yaw, Angle: -p.GripTwist[Left]}}
	return s
}

// chestTurns are the chest's turns, in the torso's order.
func chestTurns(lean, roll, twist float64) rig.Turns {
	return rig.Turns{{Axis: rig.Pitch, Angle: -lean}, {Axis: rig.Tilt, Angle: roll}, {Axis: rig.Yaw, Angle: twist}}
}

// handTurns are a fist's turns at the wrist: the roll first, then the
// bend, then the bend to the side.
func handTurns(side int, roll, bend, aside float64) rig.Turns {
	out := 1.0 - 2*float64(side) // 1 for the right, -1 for the left
	return rig.Turns{{Axis: rig.Yaw, Angle: out * roll}, {Axis: rig.Pitch, Angle: bend}, {Axis: rig.Tilt, Angle: -out * aside}}
}
