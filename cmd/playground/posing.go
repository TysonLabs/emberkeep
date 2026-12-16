package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Posing a character by hand: the window holds the pose it shows, and each
// joint can be set, in the joints and the signs the game uses, with the
// names the design uses in its tables. What is drawn is the game's own
// figure in that pose. See issue #131 and "Posing by hand" in
// docs/playground.md.

// joint is one joint of a person that can be set by hand.
type joint struct {
	name   string  // as the design names it in its tables
	bone   string  // the bone it turns, to mark on the skeleton
	lo, hi float64 // the least and the most it may be, in degrees, or blocks for a length
	blocks bool    // a length in blocks, not an angle
	field  func(p *pose.Pose) *float64
}

// joints are the joints in the order the window lists them: the body,
// the head, the weapon arm, the shield arm, the legs, then the whole
// body. The least and the most follow pose.Pose: a knee, an elbow and an
// arm out to the side are never below 0.
var joints = []joint{
	{"Twist", "torso", -180, 180, false, func(p *pose.Pose) *float64 { return &p.Twist }},
	{"Lean", "torso", -180, 180, false, func(p *pose.Pose) *float64 { return &p.Lean }},
	{"Roll", "torso", -180, 180, false, func(p *pose.Pose) *float64 { return &p.Roll }},
	{"HipTwist", "pelvis", -180, 180, false, func(p *pose.Pose) *float64 { return &p.HipTwist }},
	{"HeadYaw", "head", -180, 180, false, func(p *pose.Pose) *float64 { return &p.HeadYaw }},
	{"HeadPitch", "head", -180, 180, false, func(p *pose.Pose) *float64 { return &p.HeadPitch }},
	{"ArmR", "upper_arm_r", -180, 180, false, func(p *pose.Pose) *float64 { return &p.Arm[pose.Right] }},
	{"ArmOutR", "upper_arm_r", 0, 180, false, func(p *pose.Pose) *float64 { return &p.ArmOut[pose.Right] }},
	{"ElbowR", "forearm_r", 0, 180, false, func(p *pose.Pose) *float64 { return &p.Elbow[pose.Right] }},
	{"Wrist", "hand_r", -180, 180, false, func(p *pose.Pose) *float64 { return &p.Wrist }},
	{"ArmL", "upper_arm_l", -180, 180, false, func(p *pose.Pose) *float64 { return &p.Arm[pose.Left] }},
	{"ArmOutL", "upper_arm_l", 0, 180, false, func(p *pose.Pose) *float64 { return &p.ArmOut[pose.Left] }},
	{"ElbowL", "forearm_l", 0, 180, false, func(p *pose.Pose) *float64 { return &p.Elbow[pose.Left] }},
	{"HipR", "thigh_r", -180, 180, false, func(p *pose.Pose) *float64 { return &p.Hip[pose.Right] }},
	{"HipOutR", "thigh_r", -90, 90, false, func(p *pose.Pose) *float64 { return &p.HipOut[pose.Right] }},
	{"KneeR", "shin_r", 0, 180, false, func(p *pose.Pose) *float64 { return &p.Knee[pose.Right] }},
	{"HipL", "thigh_l", -180, 180, false, func(p *pose.Pose) *float64 { return &p.Hip[pose.Left] }},
	{"HipOutL", "thigh_l", -90, 90, false, func(p *pose.Pose) *float64 { return &p.HipOut[pose.Left] }},
	{"KneeL", "shin_l", 0, 180, false, func(p *pose.Pose) *float64 { return &p.Knee[pose.Left] }},
	{"Tumble", "root", -360, 360, false, func(p *pose.Pose) *float64 { return &p.Tumble }},
	{"Hips", "pelvis", 0, 2.5, true, func(p *pose.Pose) *float64 { return &p.Hips }},
}

// value gives a joint's value in a pose, in degrees or blocks.
func (j joint) value(p *pose.Pose) float64 {
	v := *j.field(p)
	if !j.blocks {
		v *= 180 / math.Pi
	}
	return v
}

// set sets a joint in a pose to a value in degrees or blocks, kept
// between its least and its most.
func (j joint) set(p *pose.Pose, v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	v = max(j.lo, min(j.hi, v))
	if !j.blocks {
		v *= math.Pi / 180
	}
	*j.field(p) = v
}

// step is how far one press of Left or Right moves a joint: a degree, a
// tenth with Shift, ten with Control; a hundredth of a block for a
// length.
func (j joint) step(fine, coarse bool) float64 {
	s := 1.0
	if j.blocks {
		s = 0.01
	}
	switch {
	case fine:
		return s / 10
	case coarse:
		return s * 10
	}
	return s
}

// shown gives a joint's value as the window and the table write it: a
// whole number of degrees when it is one, or to a tenth; a length to a
// hundredth of a block.
func (j joint) shown(p *pose.Pose) string {
	v := j.value(p)
	if j.blocks {
		return strconv.FormatFloat(v, 'f', 2, 64)
	}
	v = math.Round(v*10) / 10
	if v == 0 {
		v = 0 // no "-0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// poseTable writes a pose as the design's table of joints, with a line
// before it saying what it is: ready to go into a spec. Angles are in
// degrees.
func poseTable(p *pose.Pose, what string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n| Joint | Value |\n|---|---|\n", what)
	for _, j := range joints {
		v := j.shown(p)
		if j.blocks {
			v += " blocks"
		}
		fmt.Fprintf(&b, "| %s | %s |\n", j.name, v)
	}
	return b.String()
}

// typed reads a number typed for a joint. Only digits, one point and a
// sign at the start are taken; anything else is not a number.
func typed(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "." || s == "-." {
		return 0, false
	}
	for i, r := range s {
		switch {
		case r >= '0' && r <= '9', r == '.':
		case r == '-' && i == 0:
		default:
			return 0, false
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

// sliderValue gives the value at a place along a joint's slider.
func (j joint) sliderValue(x, left, wide float32) float64 {
	share := float64((x - left) / wide)
	share = max(0, min(share, 1))
	return j.lo + share*(j.hi-j.lo)
}

// sliderShare gives how far along its slider a joint's value is.
func (j joint) sliderShare(p *pose.Pose) float32 {
	return float32((j.value(p) - j.lo) / (j.hi - j.lo))
}

// posing is a pose held to be set by hand.
type posing struct {
	on     bool
	pose   pose.Pose // the pose shown and set
	from   pose.Pose // the pose it started from, to put a joint back
	what   string    // what it started from: the character, the movement and the time
	joint  int       // the joint chosen
	paused bool      // whether the movement was stopped before posing
	typing bool      // a number is being typed for the chosen joint
	text   string    // what has been typed
	drag   bool      // a slider is being dragged
}

// start holds a pose to be set by hand.
func (s *posing) start(p pose.Pose, what string) {
	*s = posing{on: true, pose: p, from: p, what: what, joint: s.joint}
}

// putBack puts the chosen joint back where it started, or every joint
// when all is set.
func (s *posing) putBack(all bool) {
	if all {
		s.pose = s.from
		return
	}
	j := joints[s.joint]
	*j.field(&s.pose) = *j.field(&s.from)
}

// choose moves the choice of joint on by one, round the end.
func (s *posing) choose(by int) { s.joint = turn(s.joint, by, len(joints)) }

// nudge moves the chosen joint by a number of steps.
func (s *posing) nudge(steps int, fine, coarse bool) {
	j := joints[s.joint]
	j.set(&s.pose, j.value(&s.pose)+float64(steps)*j.step(fine, coarse))
}

// typedMost is the most characters a typed value can have.
const typedMost = 12

// typeRune takes one character typed for a joint. Every character shows,
// even one no number has, so that Enter turns 4x5 down rather than
// setting 45.
func (s *posing) typeRune(r rune) {
	if r >= ' ' && len([]rune(s.text)) < typedMost {
		s.text += string(r)
	}
}

// unType takes back the last character typed.
func (s *posing) unType() {
	if r := []rune(s.text); len(r) > 0 {
		s.text = string(r[:len(r)-1])
	}
}

// enter takes what was typed for the chosen joint. It says no, and keeps
// the joint as it was, when it is not a number.
func (s *posing) enter() bool {
	v, ok := typed(s.text)
	s.typing, s.text = false, ""
	if ok {
		joints[s.joint].set(&s.pose, v)
	}
	return ok
}
