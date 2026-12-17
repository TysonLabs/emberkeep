package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/pose"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Each joint sets its own part of the pose, and marks a bone the rig has.
func TestEachJointSetsItsOwnPartOfThePose(t *testing.T) {
	m := figure.Model{Body: pose.Standard, Rig: pose.Standard.Rig()}
	seen := map[*float64]string{}
	var p pose.Pose
	for _, j := range joints {
		f := j.field(&p)
		if other, ok := seen[f]; ok {
			t.Errorf("%s and %s set the same part of the pose", j.name, other)
		}
		seen[f] = j.name
		if _, ok := m.Rig.Find(j.bone); !ok {
			t.Errorf("%s marks the bone %q, which the rig does not have", j.name, j.bone)
		}
		if !(j.lo < j.hi) {
			t.Errorf("%s goes from %v to %v", j.name, j.lo, j.hi)
		}
	}
}

// Setting a joint by hand moves the character as the game draws it: the
// bones below the joint move, and the ones elsewhere stay.
func TestAJointSetByHandMovesTheCharacterAsTheGameDrawsIt(t *testing.T) {
	m := figure.Model{Body: pose.Standard, Rig: pose.Standard.Rig()}
	still := pose.Pose{Body: pose.Standard, Hips: pose.Standard.HipHeight()}
	before := (&figure.Figure{Model: &m, Pose: still}).Joints()
	moves := map[string]string{ // a joint, and a bone it must move
		"ArmR": "hand_r", "ArmOutR": "hand_r", "ElbowR": "hand_r", "ArmL": "hand_l",
		"ArmOutL": "hand_l", "ElbowL": "hand_l", "HipR": "shin_r", "HipOutR": "shin_r",
		"HipL": "shin_l", "HipOutL": "shin_l", "Twist": "upper_arm_r", "Lean": "head",
		"Roll": "head", "HipTwist": "shin_r", "Tumble": "head", "Hips": "pelvis",
	}
	where := func(js []figure.Joint, name string) [3]float64 {
		for _, j := range js {
			if j.Name == name {
				return j.At
			}
		}
		t.Fatalf("no bone %s", name)
		return [3]float64{}
	}
	for _, j := range joints {
		bone, ok := moves[j.name]
		if !ok {
			continue // a head, a knee or the wrist turns only what is past its last joint
		}
		p := still
		if j.blocks {
			j.set(&p, j.value(&p)-0.3)
		} else {
			j.set(&p, 40)
		}
		after := (&figure.Figure{Model: &m, Pose: p}).Joints()
		a, b := where(before, bone), where(after, bone)
		if math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2]) < 0.01 {
			t.Errorf("setting %s did not move %s", j.name, bone)
		}
		if j.name == "ArmR" && where(after, "hand_l") != where(before, "hand_l") {
			t.Error("setting the right arm moved the left hand")
		}
	}
}

// A joint is kept within the pose's limits, and its value is in degrees.
func TestAJointIsKeptWithinItsLimits(t *testing.T) {
	var p pose.Pose
	byName := func(n string) joint {
		for _, j := range joints {
			if j.name == n {
				return j
			}
		}
		t.Fatalf("no joint %s", n)
		return joint{}
	}
	out := byName("ArmOutR")
	out.set(&p, -80) // the melee spec's slash follow-through, across the body
	if math.Abs(p.ArmOut[pose.Right]+80*math.Pi/180) > 1e-12 {
		t.Errorf("ArmOutR set to -80 is %v rad", p.ArmOut[pose.Right])
	}
	out.set(&p, -100)
	if math.Abs(p.ArmOut[pose.Right]+90*math.Pi/180) > 1e-12 {
		t.Errorf("ArmOutR set to -100 is %v rad, want the least, -90", p.ArmOut[pose.Right])
	}
	arm := byName("ArmR")
	arm.set(&p, 30)
	if math.Abs(p.Arm[pose.Right]-30*math.Pi/180) > 1e-12 || arm.shown(&p) != "30" {
		t.Errorf("ArmR set to 30 is %v rad, shown %q", p.Arm[pose.Right], arm.shown(&p))
	}
	arm.set(&p, 500)
	if arm.value(&p) != 180 {
		t.Errorf("ArmR set to 500 is %v", arm.value(&p))
	}
	arm.set(&p, math.NaN())
	if arm.value(&p) != 180 {
		t.Error("a joint set to NaN changed")
	}
	arm.set(&p, -0.04)
	if arm.shown(&p) != "0" {
		t.Errorf("a joint at -0.04 shows %q", arm.shown(&p))
	}
	hips := byName("Hips")
	hips.set(&p, 1.234)
	if hips.shown(&p) != "1.23" || p.Hips != 1.234 {
		t.Errorf("the hips at 1.234 blocks show %q", hips.shown(&p))
	}
	if s := byName("Wrist").step(false, false); s != 1 {
		t.Errorf("a step of the wrist is %v degrees", s)
	}
	if s := hips.step(true, false); math.Abs(s-0.001) > 1e-12 {
		t.Errorf("a fine step of the hips is %v blocks", s)
	}
	if v := arm.sliderValue(0, 10, 100); v != -180 {
		t.Errorf("the left end of ArmR's slider is %v", v)
	}
	if v := arm.sliderValue(60, 10, 100); v != 0 {
		t.Errorf("the middle of ArmR's slider is %v", v)
	}
}

// Posing holds a pose, sets it, puts joints back, and takes typed values.
func TestPosingByHand(t *testing.T) {
	var s posing
	start := pose.Pose{Body: pose.Standard, Arm: [2]float64{0.5, 0.2}}
	s.start(start, pose.NoOffsets, "Wayfarer, slash at 332 ms (hit)")
	s.joint = pose.JointNamed("ArmR")
	if joints[s.joint].name != "ArmR" {
		t.Fatalf("joint %d is %s", s.joint, joints[s.joint].name)
	}
	s.nudge(3, false, true) // thirty degrees on
	want := 0.5 + 30*math.Pi/180
	if math.Abs(s.pose.Arm[pose.Right]-want) > 1e-12 {
		t.Errorf("three coarse steps put ArmR at %v rad, want %v", s.pose.Arm[pose.Right], want)
	}
	s.choose(1)
	s.text = "45.5"
	if !s.enter() || math.Abs(joints[s.joint].value(&s.pose)-45.5) > 1e-9 {
		t.Errorf("typing 45.5 for %s gives %v", joints[s.joint].name, joints[s.joint].value(&s.pose))
	}
	s.typing, s.text = true, "4-5"
	if s.enter() || s.typing || math.Abs(joints[s.joint].value(&s.pose)-45.5) > 1e-9 {
		t.Error("typing 4-5 changed the joint, or the typing did not end")
	}
	s.putBack(false) // ArmOutR, back to where it started
	if s.pose.ArmOut[pose.Right] != 0 || s.pose.Arm[pose.Right] == start.Arm[pose.Right] {
		t.Error("putting back one joint did not put back just that one")
	}
	s.putBack(true)
	if s.pose != start {
		t.Error("putting back every joint did not give the pose it started from")
	}
	s.choose(-len(joints))
	if s.joint != pose.JointNamed("ArmOutR") {
		t.Errorf("going round the whole list moved the choice to %d", s.joint)
	}
	// Starting again keeps the chosen joint.
	s.start(start, pose.NoOffsets, "again")
	if s.joint != pose.JointNamed("ArmOutR") || !s.on {
		t.Error("starting to pose again lost the chosen joint")
	}
}

func TestLeavingPoseModeRestoresPlayback(t *testing.T) {
	for _, paused := range []bool{false, true} {
		clip := newClip(pose.Motions["stand"], pose.Standard)
		v := viewer{
			models:  []figure.Model{{Name: "Wayfarer", Body: pose.Standard}},
			motions: []string{"stand"},
			clip:    clip,
			anim:    clip.at(0).anim,
			paused:  paused,
		}
		v.togglePose()
		if !v.posed.on || !v.paused {
			t.Fatalf("starting from paused=%v did not hold the movement", paused)
		}
		v.togglePose()
		if v.posed.on || v.paused != paused {
			t.Errorf("starting from paused=%v, leaving pose mode set paused=%v", paused, v.paused)
		}
	}
}

func TestATypedNumberIsANumber(t *testing.T) {
	for in, want := range map[string]bool{
		"12": true, "-3": true, "4.5": true, " 7 ": true, ".5": true, "-0.25": true,
		"": false, "-": false, ".": false, "4-5": false, "1e5": false, "abc": false, "1.2.3": false, "+3": false,
	} {
		if _, ok := typed(in); ok != want {
			t.Errorf("typed(%q) ok = %v, want %v", in, ok, want)
		}
	}
	if v, _ := typed("-12.5"); v != -12.5 {
		t.Errorf("typed(-12.5) = %v", v)
	}
}

func TestAForbiddenTypedCharacterLeavesTheJointUnchanged(t *testing.T) {
	start := pose.Pose{Arm: [2]float64{0.5, 0.2}}
	s := posing{on: true, pose: start, from: start, joint: 6, typing: true}
	for _, r := range "4x5" {
		s.typeRune(r)
	}
	if s.enter() {
		t.Fatal("typing 4x5 was accepted as a number")
	}
	if s.pose.Arm[pose.Right] != start.Arm[pose.Right] {
		t.Errorf("typing 4x5 changed ArmR to %v", s.pose.Arm[pose.Right])
	}
	// What is typed shows as typed, up to typedMost characters, and
	// Backspace takes back a whole character.
	s.typing = true
	for _, r := range "1é" {
		s.typeRune(r)
	}
	if s.text != "1é" {
		t.Errorf("typing 1é shows %q", s.text)
	}
	s.unType()
	if s.text != "1" {
		t.Errorf("Backspace after 1é leaves %q", s.text)
	}
	for range typedMost + 5 {
		s.typeRune('9')
	}
	if n := len([]rune(s.text)); n != typedMost {
		t.Errorf("typing on and on keeps %d characters", n)
	}
}

// The table is the design's: a line saying what it is, then a row for each
// joint, in degrees.
func TestTheJointsAreCopiedAsTheDesignsTable(t *testing.T) {
	p := pose.Pose{Body: pose.Standard, Hips: 1.1}
	joints[pose.JointNamed("ArmR")].set(&p, 30)
	joints[pose.JointNamed("Wrist")].set(&p, -70)
	got := poseTable(&p, "Wayfarer, slash at 332 ms (hit)")
	for _, line := range []string{
		"Wayfarer, slash at 332 ms (hit)\n\n| Joint | Value |\n|---|---|\n",
		"| ArmR | 30 |\n", "| Wrist | -70 |\n", "| Twist | 0 |\n", "| Hips | 1.10 blocks |\n",
	} {
		if !strings.Contains(got, line) {
			t.Errorf("the table has no %q:\n%s", line, got)
		}
	}
	if rows := strings.Count(got, "\n| "); rows != len(joints)+1 {
		t.Errorf("the table has %d rows, want a header and %d joints", rows, len(joints))
	}
}

// A press on the panel finds the row under it.
func TestThePanelFindsTheRowUnderThePointer(t *testing.T) {
	panel := panelRect(1100, len(joints))
	r := rowRect(panel, 4)
	if got := rowAt(panel, r.X+10, r.Y+r.Height/2); got != 4 {
		t.Errorf("the middle of row 4 is row %d", got)
	}
	if got := rowAt(panel, panel.X-5, r.Y+5); got != -1 {
		t.Errorf("left of the panel is row %d", got)
	}
	if got := rowAt(panel, r.X+10, panel.Y+5); got != -1 {
		t.Errorf("the panel's title is row %d", got)
	}
	if got := rowAt(panel, r.X+10, panel.Y+panel.Height-2); got != -1 && got != len(joints)-1 {
		t.Errorf("the bottom of the panel is row %d", got)
	}
}

func TestThePanelOwnsAPressWhereItOverlapsTheTimeline(t *testing.T) {
	const w, h = 1100, 500
	panel, bar := panelRect(w, len(joints)), barRect(w, h)
	at := rl.NewVector2(panel.X+panelPad, bar.Y)
	if !rl.CheckCollisionPointRec(at, panel) || !rl.CheckCollisionPointRec(at, bar) {
		t.Fatal("test point does not overlap the panel and timeline")
	}
	if got := mouseTargetAt(w, h, at, len(joints), true); got != mousePosePanel {
		t.Errorf("overlapping press went to target %d, want the pose panel", got)
	}
	if got := mouseTargetAt(w, h, at, 0, true); got != mouseTimeline {
		t.Errorf("press without a pose panel went to target %d, want the timeline", got)
	}
}

// Every joint of rig v2 is a row of the posing panel, with its sign and
// its range, and the first-person panel has the arms' new joints too.
func TestTheRigV2JointsArePosed(t *testing.T) {
	var s posing
	s.start(pose.Pose{Body: pose.Standard}, pose.NoOffsets, "test")
	names := map[string]row{}
	for _, r := range s.rows() {
		names[r.name()] = r
	}
	for _, n := range []string{"ChestTwist", "ChestLean", "ChestRoll", "ShoulderUpR", "ShoulderFwdR", "ShoulderUpL", "ShoulderFwdL",
		"ForearmRoll", "ForearmRollL", "WristBend", "WristBendL", "WristSide", "WristSideL", "WristRoll", "WristRollL", "AutoBendOff"} {
		r, ok := names[n]
		if !ok {
			t.Errorf("%s is not a row", n)
			continue
		}
		if sign := r.sign(); !strings.HasPrefix(sign, "+ ") && !strings.HasPrefix(sign, "1 ") || !strings.Contains(sign, " to ") {
			t.Errorf("%s: the sign reads %q", n, sign)
		}
	}
	if got := names["WristRoll"].sign(); got != "+ rolls the fist: the tip goes right; -90 to 90" {
		t.Errorf("WristRoll's sign reads %q", got)
	}
	// A share moves a hundredth at a time and is written to a hundredth.
	off := names["AutoBendOff"]
	if off.step(false, false) != 0.01 {
		t.Errorf("AutoBendOff moves %v a step", off.step(false, false))
	}
	off.set(&s.pose, &s.off, 0.5)
	if got := off.shown(&s.pose, &s.off); got != "0.50" || s.pose.AutoBendOff != 0.5 {
		t.Errorf("AutoBendOff at a half is shown %q, held %v", got, s.pose.AutoBendOff)
	}
	s.fp = true
	var fp []string
	for _, r := range s.rows() {
		fp = append(fp, r.name())
	}
	for _, n := range []string{"WristRoll", "ForearmRoll", "WristBendL", "ChestTwist"} {
		if !slices.Contains(fp, n) {
			t.Errorf("%s is not a first-person row", n)
		}
	}
}

// When not every row fits, the panel shows the rows round the one chosen,
// and only as many as fit in the window.
func TestThePanelScrollsToTheRowChosen(t *testing.T) {
	var s posing
	s.start(pose.Pose{Body: pose.Standard}, pose.NoOffsets, "test")
	n := len(s.rows())
	shown := panelShown(600, n)
	if shown >= n || shown < 10 {
		t.Fatalf("a window 600 high shows %d of %d rows", shown, n)
	}
	if panelShown(5000, n) != n {
		t.Error("a tall window does not show every row")
	}
	if r := panelRect(1100, shown); r.Y+r.Height > 600 {
		t.Errorf("the panel runs to %v, below the window", r.Y+r.Height)
	}
	s.joint = n - 1
	s.inView(shown)
	if s.top != n-shown {
		t.Errorf("the last row chosen: the panel starts at %d, want %d", s.top, n-shown)
	}
	s.joint = 2
	s.inView(shown)
	if s.top != 2 {
		t.Errorf("row 2 chosen after the last: the panel starts at %d", s.top)
	}
	s.joint, s.top = 5, 0
	s.inView(shown)
	if s.top != 0 {
		t.Errorf("a row in view moved the panel to %d", s.top)
	}
}

// macOS precise trackpads send fractional wheel movement. A turn over
// the pose panel must still choose a row instead of only consuming zoom.
func TestThePosePanelWheelTakesFractionalTrackpadScroll(t *testing.T) {
	row, used := tuneWheel(5, 0.1, true, len(joints))
	if row != 4 || !used {
		t.Errorf("fractional wheel up from row 5 chose %d, used %v", row, used)
	}
	row, used = tuneWheel(row, -0.1, true, len(joints))
	if row != 5 || !used {
		t.Errorf("fractional wheel down from row 4 chose %d, used %v", row, used)
	}
}
