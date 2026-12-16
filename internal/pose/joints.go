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
	Adds  bool
	Field func(p *Pose) *float64
}

// Joints are the joints in the order the design's tables and the editor
// list them: the body, the head, the weapon arm, the shield arm, the legs,
// then the whole body. The least and the most follow Pose: a knee and an
// elbow are never below 0; an arm out to the side goes to −90, across the body.
var Joints = []Joint{
	{Name: "Twist", Bone: "torso", Lo: -180, Hi: 180, Field: func(p *Pose) *float64 { return &p.Twist }},
	{Name: "Lean", Bone: "torso", Lo: -180, Hi: 180, Adds: true, Field: func(p *Pose) *float64 { return &p.Lean }},
	{Name: "Roll", Bone: "torso", Lo: -180, Hi: 180, Field: func(p *Pose) *float64 { return &p.Roll }},
	{Name: "HipTwist", Bone: "pelvis", Lo: -180, Hi: 180, Leg: true, Shift: true, Field: func(p *Pose) *float64 { return &p.HipTwist }},
	{Name: "HeadYaw", Bone: "head", Lo: -180, Hi: 180, Field: func(p *Pose) *float64 { return &p.HeadYaw }},
	{Name: "HeadPitch", Bone: "head", Lo: -180, Hi: 180, Field: func(p *Pose) *float64 { return &p.HeadPitch }},
	{Name: "ArmR", Bone: "upper_arm_r", Lo: -180, Hi: 180, Field: func(p *Pose) *float64 { return &p.Arm[Right] }},
	{Name: "ArmOutR", Bone: "upper_arm_r", Lo: -90, Hi: 180, Field: func(p *Pose) *float64 { return &p.ArmOut[Right] }},
	{Name: "ElbowR", Bone: "forearm_r", Lo: 0, Hi: 180, Field: func(p *Pose) *float64 { return &p.Elbow[Right] }},
	{Name: "Wrist", Bone: "hand_r", Lo: -180, Hi: 180, Field: func(p *Pose) *float64 { return &p.Wrist }},
	{Name: "ArmL", Bone: "upper_arm_l", Lo: -180, Hi: 180, Field: func(p *Pose) *float64 { return &p.Arm[Left] }},
	{Name: "ArmOutL", Bone: "upper_arm_l", Lo: -90, Hi: 180, Field: func(p *Pose) *float64 { return &p.ArmOut[Left] }},
	{Name: "ElbowL", Bone: "forearm_l", Lo: 0, Hi: 180, Field: func(p *Pose) *float64 { return &p.Elbow[Left] }},
	{Name: "HipR", Bone: "thigh_r", Lo: -180, Hi: 180, Leg: true, Shift: true, Field: func(p *Pose) *float64 { return &p.Hip[Right] }},
	{Name: "HipOutR", Bone: "thigh_r", Lo: -90, Hi: 90, Leg: true, Shift: true, Field: func(p *Pose) *float64 { return &p.HipOut[Right] }},
	{Name: "KneeR", Bone: "shin_r", Lo: 0, Hi: 180, Leg: true, Shift: true, Field: func(p *Pose) *float64 { return &p.Knee[Right] }},
	{Name: "HipL", Bone: "thigh_l", Lo: -180, Hi: 180, Leg: true, Shift: true, Field: func(p *Pose) *float64 { return &p.Hip[Left] }},
	{Name: "HipOutL", Bone: "thigh_l", Lo: -90, Hi: 90, Leg: true, Shift: true, Field: func(p *Pose) *float64 { return &p.HipOut[Left] }},
	{Name: "KneeL", Bone: "shin_l", Lo: 0, Hi: 180, Leg: true, Shift: true, Field: func(p *Pose) *float64 { return &p.Knee[Left] }},
	{Name: "Tumble", Bone: "root", Lo: -360, Hi: 360, Leg: true, Field: func(p *Pose) *float64 { return &p.Tumble }},
	{Name: "Hips", Bone: "pelvis", Lo: 0, Hi: 2.5, Blocks: true, Leg: true, Field: func(p *Pose) *float64 { return &p.Hips }},
}

// jointCount is how many joints there are.
const jointCount = 21

// The arms' joints, by side, for which arms an action takes over.
var armJoints = [2][3]string{{"ArmR", "ArmOutR", "ElbowR"}, {"ArmL", "ArmOutL", "ElbowL"}}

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
	if j.Blocks {
		return v
	}
	return v * math.Pi / 180
}

// FromInner turns a value in the pose's own unit into degrees or blocks.
func (j *Joint) FromInner(v float64) float64 {
	if j.Blocks {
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
