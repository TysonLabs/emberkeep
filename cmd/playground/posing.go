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

// joint is one joint of a person that can be set by hand: pose.Joints,
// the table clip files use too, with the window's names for its parts.
type joint struct {
	name   string  // as the design names it in its tables
	bone   string  // the bone it turns, to mark on the skeleton
	lo, hi float64 // the least and the most it may be, in degrees, or blocks for a length
	blocks bool    // a length in blocks, not an angle
	field  func(p *pose.Pose) *float64
	of     *pose.Joint
}

// joints are the joints in the order the window lists them, which is the
// order of pose.Joints: the body, the head, the weapon arm, the shield
// arm, the legs, then the whole body.
var joints = func() []joint {
	out := make([]joint, len(pose.Joints))
	for i := range pose.Joints {
		j := &pose.Joints[i]
		out[i] = joint{name: j.Name, bone: j.Bone, lo: j.Lo, hi: j.Hi, blocks: j.Blocks, field: j.Field, of: j}
	}
	return out
}()

// value gives a joint's value in a pose, in degrees or blocks.
func (j joint) value(p *pose.Pose) float64 { return j.of.Value(p) }

// set sets a joint in a pose to a value in degrees or blocks, kept
// between its least and its most.
func (j joint) set(p *pose.Pose, v float64) { j.of.Set(p, v) }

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

// row is a row of the joints' panel: a joint (j, its place in joints),
// or, when the first-person keys are posed, a placement channel of an arm
// (j is -1; side 0 is the right arm, 1 the left; ch is the place in
// pose.PlaceChannels).
type row struct{ j, side, ch int }

// placeRows are the placement rows, the right arm's then the left's.
var placeRows = func() []row {
	var out []row
	for side := range 2 {
		for ch := range pose.PlaceChannels {
			out = append(out, row{j: -1, side: side, ch: ch})
		}
	}
	return out
}()

// placeRange is how far a placement row's slider goes: as the clip files
// allow.
var placeRange = [...][2]float64{{-3, 3}, {-3, 3}, {-3, 3}, {-180, 180}, {-180, 180}, {-180, 180}, {0.25, 3}}

func (r row) joint() *joint {
	if r.j < 0 {
		return nil
	}
	return &joints[r.j]
}

func (r row) isScale() bool { return r.j < 0 && pose.PlaceChannels[r.ch] == "scale" }

// name gives the row's name as the panel shows it.
func (r row) name() string {
	if j := r.joint(); j != nil {
		return j.name
	}
	return [2]string{"R ", "L "}[r.side] + pose.PlaceChannels[r.ch]
}

// bone gives the bone a joint row turns, or "".
func (r row) bone() string {
	if j := r.joint(); j != nil {
		return j.bone
	}
	return ""
}

func (r row) blocks() bool {
	if j := r.joint(); j != nil {
		return j.blocks
	}
	return r.ch < 3
}

func (r row) bounds() (lo, hi float64) {
	if j := r.joint(); j != nil {
		return j.lo, j.hi
	}
	return placeRange[r.ch][0], placeRange[r.ch][1]
}

// value gives the row's value in a pose and placement offsets.
func (r row) value(p *pose.Pose, o *pose.Offsets) float64 {
	if j := r.joint(); j != nil {
		return j.value(p)
	}
	return o[r.side][r.ch]
}

// set sets the row's value, kept within its bounds.
func (r row) set(p *pose.Pose, o *pose.Offsets, v float64) {
	if j := r.joint(); j != nil {
		j.set(p, v)
		return
	}
	lo, hi := r.bounds()
	o[r.side][r.ch] = max(lo, min(hi, v))
}

func (r row) step(fine, coarse bool) float64 {
	if j := r.joint(); j != nil {
		return j.step(fine, coarse)
	}
	s := 1.0
	if r.blocks() || r.isScale() {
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

func (r row) shown(p *pose.Pose, o *pose.Offsets) string {
	if j := r.joint(); j != nil {
		return j.shown(p)
	}
	v := r.value(p, o)
	if r.blocks() || r.isScale() {
		return strconv.FormatFloat(v, 'f', 2, 64)
	}
	v = math.Round(v*10) / 10
	if v == 0 {
		v = 0
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func (r row) sliderValue(x, left, wide float32) float64 {
	lo, hi := r.bounds()
	share := float64((x - left) / wide)
	return lo + max(0, min(share, 1))*(hi-lo)
}

func (r row) sliderShare(p *pose.Pose, o *pose.Offsets) float32 {
	lo, hi := r.bounds()
	return float32((r.value(p, o) - lo) / (hi - lo))
}

// posing is a pose held to be set by hand.
type posing struct {
	on     bool
	fp     bool         // the first-person keys are posed: the first-person pose, and the placement
	pose   pose.Pose    // the pose shown and set
	from   pose.Pose    // the pose it started from, to put a joint back
	off    pose.Offsets // with fp: the placement offsets shown and set
	offAt  pose.Offsets // and where they started
	what   string       // what it started from: the character, the movement and the time
	joint  int          // the row chosen
	paused bool         // whether the movement was stopped before posing
	typing bool         // a number is being typed for the chosen row
	text   string       // what has been typed
	drag   bool         // a slider is being dragged
}

// start holds a pose, and the placement offsets, to be set by hand.
func (s *posing) start(p pose.Pose, off pose.Offsets, what string) {
	*s = posing{on: true, fp: s.fp, pose: p, from: p, off: off, offAt: off, what: what, joint: s.joint}
	s.joint = min(s.joint, len(s.rows())-1)
}

// rows gives the panel's rows: every joint; or, with fp, the joints that
// are not the legs (first person does not show them), then the placement.
func (s *posing) rows() []row {
	var out []row
	for j := range joints {
		if !s.fp || !joints[j].of.Leg {
			out = append(out, row{j: j})
		}
	}
	if s.fp {
		out = append(out, placeRows...)
	}
	return out
}

// row gives the row chosen.
func (s *posing) row() row { return s.rows()[s.joint] }

// changed reports whether a row was set by hand.
func (s *posing) changed(r row) bool {
	return r.value(&s.pose, &s.off) != r.value(&s.from, &s.offAt)
}

// setByHand reports whether anything was set by hand.
func (s *posing) setByHand() bool { return s.pose != s.from || s.off != s.offAt }

// putBack puts the chosen row back where it started, or every row when
// all is set.
func (s *posing) putBack(all bool) {
	if all {
		s.pose, s.off = s.from, s.offAt
		return
	}
	r := s.row()
	r.set(&s.pose, &s.off, r.value(&s.from, &s.offAt))
}

// choose moves the choice of row on by one, round the end.
func (s *posing) choose(by int) { s.joint = turn(s.joint, by, len(s.rows())) }

// nudge moves the chosen row by a number of steps.
func (s *posing) nudge(steps int, fine, coarse bool) {
	r := s.row()
	r.set(&s.pose, &s.off, r.value(&s.pose, &s.off)+float64(steps)*r.step(fine, coarse))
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
		s.row().set(&s.pose, &s.off, v)
	}
	return ok
}
