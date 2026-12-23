package pose

import "math"

// Joint is one joint of a person that a clip or the playground's pose
// editor can set, with the name, the sign and the unit the design uses in
// its tables: degrees for an angle, blocks for a length. See issue #131
// and docs/animation.md.
type Joint struct {
	Name   string  // as the design names it
	Bone   string  // the bone it turns, from bones.go
	Lo, Hi float64 // the least and the most it may be, in degrees, or blocks for a length
	Blocks bool    // a length in blocks, not an angle
	// Leg says the joint moves the legs or the hips. An action laid over
	// the upper body leaves these to the movement under it unless Shift is
	// set, in which case a key may add a shift to it.
	Leg bool
	// Shift says an upper-layer key may add this leg joint to the movement.
	// Whole-body placement (Tumble and Hips) remains full-layer only.
	Shift bool
	// Adds says a clip adds the joint to the movement under it rather than
	// setting it: the lean, so that an action leans on top of a run.
	Adds bool
	// Share says the joint is a share from 0 to 1, not an angle.
	Share bool
	// Wraps says the joint is a turn about the body's upright that a clip
	// may key through half a turn (#243): a key at +180 with the ease
	// hold, then one at -180, the same way round. Playback, blends and
	// crossfades go on through it the same way, never back the long way
	// (layFrom).
	Wraps bool
	// Sign says what a positive value does, for the editor.
	Sign  string
	Field func(p *Pose) *float64
}

// Joints are the joints in the order the design's tables and the editor
// list them: the body, the head, the weapon arm, the shield arm, the legs,
// then the whole body. The least and the most follow Pose: a knee and an
// elbow are never below 0; an arm out to the side goes to −90, across the
// body. The joints of rig v2 (#201) have the ranges design suggested, and
// a blend of their own between keys (blend.go).
var Joints = []Joint{
	{Name: "Twist", Bone: "torso", Lo: -180, Hi: 180, Wraps: true, Sign: "+ turns the shoulders right", Field: func(p *Pose) *float64 { return &p.Twist }},
	{Name: "Lean", Bone: "torso", Lo: -180, Hi: 180, Adds: true, Sign: "+ tips the body forwards", Field: func(p *Pose) *float64 { return &p.Lean }},
	{Name: "Roll", Bone: "torso", Lo: -180, Hi: 180, Sign: "+ tips the body to its right", Field: func(p *Pose) *float64 { return &p.Roll }},
	{Name: "ChestTwist", Bone: "chest", Lo: -35, Hi: 35, Sign: "+ turns the chest right of the belly", Field: func(p *Pose) *float64 { return &p.ChestTwist }},
	{Name: "ChestLean", Bone: "chest", Lo: -35, Hi: 35, Sign: "+ tips the chest forwards over the belly", Field: func(p *Pose) *float64 { return &p.ChestLean }},
	{Name: "ChestRoll", Bone: "chest", Lo: -35, Hi: 35, Sign: "+ tips the chest to its right", Field: func(p *Pose) *float64 { return &p.ChestRoll }},
	{Name: "HipTwist", Bone: "pelvis", Lo: -180, Hi: 180, Leg: true, Shift: true, Wraps: true, Sign: "+ turns the hips right", Field: func(p *Pose) *float64 { return &p.HipTwist }},
	{Name: "NeckTwist", Bone: "neck", Lo: -40, Hi: 40, Sign: "+ turns the neck, and the head, right", Field: func(p *Pose) *float64 { return &p.NeckTwist }},
	{Name: "NeckNod", Bone: "neck", Lo: -25, Hi: 25, Sign: "+ nods the head down at the neck", Field: func(p *Pose) *float64 { return &p.NeckNod }},
	{Name: "HeadYaw", Bone: "head", Lo: -180, Hi: 180, Sign: "+ turns the head right", Field: func(p *Pose) *float64 { return &p.HeadYaw }},
	{Name: "HeadPitch", Bone: "head", Lo: -180, Hi: 180, Sign: "+ tips the head up", Field: func(p *Pose) *float64 { return &p.HeadPitch }},
	{Name: "ShoulderUpR", Bone: "shoulder_r", Lo: -10, Hi: 20, Sign: "+ lifts the shoulder", Field: func(p *Pose) *float64 { return &p.ShoulderUp[Right] }},
	{Name: "ShoulderFwdR", Bone: "shoulder_r", Lo: -15, Hi: 25, Sign: "+ takes the shoulder forwards", Field: func(p *Pose) *float64 { return &p.ShoulderFwd[Right] }},
	{Name: "ArmR", Bone: "upper_arm_r", Lo: -180, Hi: 180, Sign: "+ swings the arm forwards", Field: func(p *Pose) *float64 { return &p.Arm[Right] }},
	{Name: "ArmOutR", Bone: "upper_arm_r", Lo: -90, Hi: 180, Sign: "+ lifts the arm out to its side", Field: func(p *Pose) *float64 { return &p.ArmOut[Right] }},
	{Name: "ElbowR", Bone: "forearm_r", Lo: 0, Hi: 180, Sign: "+ folds the forearm forwards", Field: func(p *Pose) *float64 { return &p.Elbow[Right] }},
	{Name: "ForearmRoll", Bone: "forearm_r", Lo: -60, Hi: 60, Sign: "+ twists the forearm, thumb out", Field: func(p *Pose) *float64 { return &p.ForearmRoll[Right] }},
	{Name: "WristBend", Bone: "hand_r", Lo: -70, Hi: 70, Sign: "+ tips the fist up: the blade rises", Field: func(p *Pose) *float64 { return &p.WristBend[Right] }},
	{Name: "WristSide", Bone: "hand_r", Lo: -25, Hi: 25, Sign: "+ bends the fist out to its side", Field: func(p *Pose) *float64 { return &p.WristSide[Right] }},
	{Name: "WristRoll", Bone: "hand_r", Lo: -90, Hi: 90, Sign: "+ rolls the fist: the tip goes right", Field: func(p *Pose) *float64 { return &p.WristRoll[Right] }},
	{Name: "Wrist", Bone: "grip_r", Lo: -180, Hi: 180, Sign: "+ turns the blade up in the fist", Field: func(p *Pose) *float64 { return &p.Wrist }},
	{Name: "GripTwistR", Bone: "grip_r", Lo: -90, Hi: 90, Sign: "+ turns the held edge out", Field: func(p *Pose) *float64 { return &p.GripTwist[Right] }},
	{Name: "BladeEdgeR", Bone: "grip_r", Lo: -180, Hi: 180, Sign: "+ spins the blade on its length: edge out", Field: func(p *Pose) *float64 { return &p.BladeEdge }},
	{Name: "AutoBendOff", Bone: "grip_r", Lo: 0, Hi: 1, Share: true, Sign: "1 turns off the grip's auto-bend", Field: func(p *Pose) *float64 { return &p.AutoBendOff }},
	{Name: "ShoulderUpL", Bone: "shoulder_l", Lo: -10, Hi: 20, Sign: "+ lifts the shoulder", Field: func(p *Pose) *float64 { return &p.ShoulderUp[Left] }},
	{Name: "ShoulderFwdL", Bone: "shoulder_l", Lo: -15, Hi: 25, Sign: "+ takes the shoulder forwards", Field: func(p *Pose) *float64 { return &p.ShoulderFwd[Left] }},
	{Name: "ArmL", Bone: "upper_arm_l", Lo: -180, Hi: 180, Sign: "+ swings the arm forwards", Field: func(p *Pose) *float64 { return &p.Arm[Left] }},
	{Name: "ArmOutL", Bone: "upper_arm_l", Lo: -90, Hi: 180, Sign: "+ lifts the arm out to its side", Field: func(p *Pose) *float64 { return &p.ArmOut[Left] }},
	{Name: "ElbowL", Bone: "forearm_l", Lo: 0, Hi: 180, Sign: "+ folds the forearm forwards", Field: func(p *Pose) *float64 { return &p.Elbow[Left] }},
	{Name: "ForearmRollL", Bone: "forearm_l", Lo: -60, Hi: 60, Sign: "+ twists the forearm, thumb out", Field: func(p *Pose) *float64 { return &p.ForearmRoll[Left] }},
	{Name: "WristBendL", Bone: "hand_l", Lo: -70, Hi: 70, Sign: "+ tips the fist up", Field: func(p *Pose) *float64 { return &p.WristBend[Left] }},
	{Name: "WristSideL", Bone: "hand_l", Lo: -25, Hi: 25, Sign: "+ bends the fist out to its side", Field: func(p *Pose) *float64 { return &p.WristSide[Left] }},
	{Name: "WristRollL", Bone: "hand_l", Lo: -90, Hi: 90, Sign: "+ rolls the fist, thumb out", Field: func(p *Pose) *float64 { return &p.WristRoll[Left] }},
	{Name: "GripL", Bone: "grip_l", Lo: -90, Hi: 90, Sign: "+ turns the held shield up", Field: func(p *Pose) *float64 { return &p.GripL }},
	{Name: "GripTwistL", Bone: "grip_l", Lo: -90, Hi: 90, Sign: "+ turns the held shield out", Field: func(p *Pose) *float64 { return &p.GripTwist[Left] }},
	{Name: "HipR", Bone: "thigh_r", Lo: -180, Hi: 180, Leg: true, Shift: true, Sign: "+ swings the thigh forwards", Field: func(p *Pose) *float64 { return &p.Hip[Right] }},
	{Name: "HipOutR", Bone: "thigh_r", Lo: -90, Hi: 90, Leg: true, Shift: true, Sign: "+ swings the thigh out to its side", Field: func(p *Pose) *float64 { return &p.HipOut[Right] }},
	{Name: "KneeR", Bone: "shin_r", Lo: 0, Hi: 180, Leg: true, Shift: true, Sign: "+ folds the shin back", Field: func(p *Pose) *float64 { return &p.Knee[Right] }},
	{Name: "AnkleR", Bone: "foot_r", Lo: -30, Hi: 30, Leg: true, Shift: true, Sign: "+ lifts the toes at the ankle", Field: func(p *Pose) *float64 { return &p.Ankle[Right] }},
	{Name: "ToeR", Bone: "toe_r", Lo: -20, Hi: 50, Leg: true, Shift: true, Sign: "+ bends the toe up", Field: func(p *Pose) *float64 { return &p.Toe[Right] }},
	{Name: "HipL", Bone: "thigh_l", Lo: -180, Hi: 180, Leg: true, Shift: true, Sign: "+ swings the thigh forwards", Field: func(p *Pose) *float64 { return &p.Hip[Left] }},
	{Name: "HipOutL", Bone: "thigh_l", Lo: -90, Hi: 90, Leg: true, Shift: true, Sign: "+ swings the thigh out to its side", Field: func(p *Pose) *float64 { return &p.HipOut[Left] }},
	{Name: "KneeL", Bone: "shin_l", Lo: 0, Hi: 180, Leg: true, Shift: true, Sign: "+ folds the shin back", Field: func(p *Pose) *float64 { return &p.Knee[Left] }},
	{Name: "AnkleL", Bone: "foot_l", Lo: -30, Hi: 30, Leg: true, Shift: true, Sign: "+ lifts the toes at the ankle", Field: func(p *Pose) *float64 { return &p.Ankle[Left] }},
	{Name: "ToeL", Bone: "toe_l", Lo: -20, Hi: 50, Leg: true, Shift: true, Sign: "+ bends the toe up", Field: func(p *Pose) *float64 { return &p.Toe[Left] }},
	{Name: "Tumble", Bone: "root", Lo: -360, Hi: 360, Leg: true, Sign: "+ turns the body over forwards", Field: func(p *Pose) *float64 { return &p.Tumble }},
	{Name: "Hips", Bone: "pelvis", Lo: 0, Hi: 2.5, Blocks: true, Leg: true, Sign: "+ raises the hips, in blocks", Field: func(p *Pose) *float64 { return &p.Hips }},
	// A bow's string (#478): the bow bends as far as the string is drawn
	// (cmd/internal/figure, bow.go). With no bow held they do nothing.
	{Name: "StringDraw", Bone: "hand_r", Lo: 0, Hi: 1, Share: true, Sign: "1 puts a bow's string in the string hand; 0 lets it go", Field: func(p *Pose) *float64 { return &p.StringDraw }},
	{Name: "ArrowFan", Bone: "hand_r", Lo: 0, Hi: 30, Sign: "above 0 lays three arrows on the string, this far apart", Field: func(p *Pose) *float64 { return &p.ArrowFan }},
}

// jointCount is how many joints there are.
const jointCount = 49

// The arms' joints, by side, for which arms an action takes over.
var armJoints = [2][]string{
	{"ShoulderUpR", "ShoulderFwdR", "ArmR", "ArmOutR", "ElbowR", "ForearmRoll", "WristBend", "WristSide", "WristRoll", "GripTwistR", "BladeEdgeR"},
	{"ShoulderUpL", "ShoulderFwdL", "ArmL", "ArmOutL", "ElbowL", "ForearmRollL", "WristBendL", "WristSideL", "WristRollL", "GripL", "GripTwistL"},
}

// JointNamed gives a joint's place in Joints by its name, or -1.
func JointNamed(name string) int {
	for i := range Joints {
		if Joints[i].Name == name {
			return i
		}
	}
	return -1
}

// Value gives the joint's value in a pose, in degrees or blocks.
func (j *Joint) Value(p *Pose) float64 { return j.FromInner(*j.Field(p)) }

// Set sets the joint in a pose to a value in degrees or blocks, kept
// between its least and its most. A value that is not a number changes
// nothing.
func (j *Joint) Set(p *Pose, v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	*j.Field(p) = j.ToInner(max(j.Lo, min(j.Hi, v)))
}

// ToInner turns a value in degrees or blocks into the pose's own unit:
// radians for an angle.
func (j *Joint) ToInner(v float64) float64 {
	if j.Blocks || j.Share {
		return v
	}
	return v * math.Pi / 180
}

// FromInner turns a value in the pose's own unit into degrees or blocks.
func (j *Joint) FromInner(v float64) float64 {
	if j.Blocks || j.Share {
		return v
	}
	return v * 180 / math.Pi
}

// adds reports whether a key's value for a joint is added to the movement
// under the action rather than put in its place: Lean always, and the legs
// in an upper layer, where they are small shifts of weight on top of the
// walk (design's #124 tables).
func (j *Joint) adds(full bool) bool { return j.Adds || (j.Shift && !full) }

// Range gives the least and the most a key may set a joint to, in degrees
// or blocks. A joint that adds to the movement may go either way: as far
// as the joint's own range is wide.
func (j *Joint) Range(full bool) (lo, hi float64) {
	if j.adds(full) && !j.Adds {
		w := math.Max(math.Abs(j.Lo), math.Abs(j.Hi))
		return -w, w
	}
	return j.Lo, j.Hi
}
