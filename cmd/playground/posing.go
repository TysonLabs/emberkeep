package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/creature"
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
	share  bool    // a share from 0 to 1, not an angle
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
		out[i] = joint{name: j.Name, bone: j.Bone, lo: j.Lo, hi: j.Hi, blocks: j.Blocks, share: j.Share, field: j.Field, of: j}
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
// length, and of the whole for a share.
func (j joint) step(fine, coarse bool) float64 {
	s := 1.0
	if j.blocks || j.share {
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
// hundredth of a block, and a share to a hundredth.
func (j joint) shown(p *pose.Pose) string {
	v := j.value(p)
	if j.blocks || j.share {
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
// or, when k is set, a joint of a creature (j is -1; ch is its place in
// k.Joints).
type row struct {
	j, ch int
	k     *creature.Kind
}

func (r row) joint() *joint {
	if r.j < 0 {
		return nil
	}
	return &joints[r.j]
}

func (r row) isScale() bool {
	return r.k != nil && r.beast().Move == creature.MoveSquash
}

// name gives the row's name as the panel shows it.
func (r row) name() string {
	if j := r.joint(); j != nil {
		return j.name
	}
	return r.beast().Name
}

// bone gives the bone a row turns.
func (r row) bone() string {
	if j := r.joint(); j != nil {
		return j.bone
	}
	return r.k.Rig.Bones[r.beast().Bone].Name
}

func (r row) blocks() bool {
	if j := r.joint(); j != nil {
		return j.blocks
	}
	m := r.beast().Move
	return m != 0 && m != creature.MoveSquash
}

func (r row) bounds() (lo, hi float64) {
	if j := r.joint(); j != nil {
		return j.lo, j.hi
	}
	return r.beast().Lo, r.beast().Hi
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

// shownNumber writes a row's value: a length or a scale to a hundredth,
// an angle to a tenth of a degree.
func shownNumber(v float64, hundredths bool) string {
	if hundredths {
		return strconv.FormatFloat(v, 'f', 2, 64)
	}
	v = math.Round(v*10) / 10
	if v == 0 {
		v = 0 // no "-0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// posing is a pose held to be set by hand: a person's, or with kind set
// a creature's, whose joints are vals.
type posing struct {
	on     bool
	kind   *creature.Kind
	vals   []float64 // a creature's joints shown and set, as its clips write them
	valsAt []float64 // and where they started
	pose   pose.Pose // the pose shown and set
	from   pose.Pose // the pose it started from, to put a joint back
	what   string    // what it started from: the character, the movement and the time
	joint  int       // the row chosen
	top    int       // the first row the panel shows, when not every row fits
	paused bool      // whether the movement was stopped before posing
	typing bool      // a number is being typed for the chosen row
	text   string    // what has been typed
	drag   bool      // a slider is being dragged
}

// start holds a pose to be set by hand.
func (s *posing) start(p pose.Pose, what string) {
	*s = posing{on: true, pose: p, from: p, what: what, joint: s.joint, top: s.top}
	s.joint = min(s.joint, len(s.rows())-1)
}

// startBeast holds a creature's joints to be set by hand. The joint chosen
// is kept when it is the same creature.
func (s *posing) startBeast(k *creature.Kind, vals []float64, what string) {
	joint := 0
	if s.kind == k {
		joint = s.joint
	}
	*s = posing{on: true, kind: k, vals: slices.Clone(vals), valsAt: slices.Clone(vals), what: what, joint: joint}
	s.joint = min(s.joint, len(s.rows())-1)
}

// rows gives the panel's rows: every joint.
func (s *posing) rows() []row {
	var out []row
	if s.kind != nil {
		for i := range s.kind.Joints {
			out = append(out, row{j: -1, ch: i, k: s.kind})
		}
		return out
	}
	for j := range joints {
		out = append(out, row{j: j})
	}
	return out
}

// row gives the row chosen.
func (s *posing) row() row { return s.rows()[s.joint] }

// changed reports whether a row was set by hand.
func (s *posing) changed(r row) bool {
	if r.k != nil {
		return s.vals[r.ch] != s.valsAt[r.ch]
	}
	return r.joint().value(&s.pose) != r.joint().value(&s.from)
}

// setByHand reports whether anything was set by hand.
func (s *posing) setByHand() bool {
	return s.pose != s.from || !slices.Equal(s.vals, s.valsAt)
}

// value gives a row's value as it is set now.
func (s *posing) value(r row) float64 {
	if r.k != nil {
		return s.vals[r.ch]
	}
	return r.joint().value(&s.pose)
}

// set sets a row's value, kept within its bounds.
func (s *posing) set(r row, v float64) {
	if r.k != nil {
		if math.IsNaN(v) {
			return
		}
		lo, hi := r.bounds()
		s.vals[r.ch] = max(lo, min(hi, v))
		return
	}
	r.joint().set(&s.pose, v)
}

// shown gives a row's value as the panel writes it.
func (s *posing) shown(r row) string {
	if r.k != nil {
		return shownNumber(s.vals[r.ch], r.blocks() || r.isScale())
	}
	return r.joint().shown(&s.pose)
}

// share gives how far along its slider a row's value is.
func (s *posing) share(r row) float32 {
	if r.k != nil {
		lo, hi := r.sliderBounds()
		return float32((s.vals[r.ch] - lo) / (hi - lo))
	}
	return r.joint().sliderShare(&s.pose)
}

// slide sets a row to the value at a place along its slider.
func (s *posing) slide(r row, x, left, wide float32) {
	if r.k != nil {
		lo, hi := r.sliderBounds()
		share := float64((x - left) / wide)
		s.set(r, lo+max(0, min(share, 1))*(hi-lo))
		return
	}
	r.joint().set(&s.pose, r.joint().sliderValue(x, left, wide))
}

// putBack puts the chosen row back where it started, or every row when
// all is set.
func (s *posing) putBack(all bool) {
	if all {
		s.pose = s.from
		copy(s.vals, s.valsAt)
		return
	}
	r := s.row()
	if r.k != nil {
		s.vals[r.ch] = s.valsAt[r.ch]
		return
	}
	r.joint().set(&s.pose, r.joint().value(&s.from))
}

// choose moves the choice of row on by one, round the end.
func (s *posing) choose(by int) { s.joint = turn(s.joint, by, len(s.rows())) }

// inView moves the first row shown, for a panel that shows a number of
// rows, so the row chosen is among them and no room is left empty.
func (s *posing) inView(shown int) {
	n := len(s.rows())
	s.joint = max(0, min(s.joint, n-1))
	if s.joint < s.top {
		s.top = s.joint
	}
	if s.joint >= s.top+shown {
		s.top = s.joint - shown + 1
	}
	s.top = max(0, min(s.top, n-shown))
}

// nudge moves the chosen row by a number of steps.
func (s *posing) nudge(steps int, fine, coarse bool) {
	r := s.row()
	s.set(r, s.value(r)+float64(steps)*r.step(fine, coarse))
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
		s.set(s.row(), v)
	}
	return ok
}
