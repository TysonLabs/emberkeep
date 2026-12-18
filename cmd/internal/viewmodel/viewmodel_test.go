package viewmodel

import (
	"encoding/json"
	"math"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"regexp"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

func TestTheBuiltInFileReadsAndWritesBackTheSame(t *testing.T) {
	b, err := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Read("viewmodel.json", b)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Read("viewmodel.json", Write(s))
	if err != nil || again != s {
		t.Errorf("written and read again: %+v, %v", again, err)
	}
	if s.Side(false) != &s.Right || s.Side(true) != &s.Left {
		t.Error("Side gives the wrong arm")
	}
}

func TestAWrongFileIsRefused(t *testing.T) {
	b, _ := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	good := string(b)
	// Each change is made to a field by its name, in the right or the left
	// block, whatever design's numbers are.
	for _, c := range []struct{ name, side, from, to, says string }{
		{"another version", "", `"\$schema_version": 1`, `"$$schema_version": 2`, "version 1"},
		{"a scale too small", "right", `"scale": [-0-9.]+`, `"scale": 0.1`, "right.scale is 0.1"},
		{"a turn too far", "left", `"yaw": [-0-9.]+`, `"yaw": -200`, "left.yaw is -200"},
		{"an unknown field", "left", `"forward": ([-0-9.]+),`, `"forward": $1, "fov": 90,`, "fov"},
		{"a missing field", "left", `"forward": [-0-9.]+,`, ``, "forward"},
	} {
		at := 0
		if c.side != "" {
			at = strings.Index(good, `"`+c.side+`"`)
		}
		re := regexp.MustCompile(c.from)
		loc := re.FindStringIndex(good[at:])
		f := good
		if loc != nil {
			f = good[:at+loc[0]] + re.ReplaceAllString(good[at+loc[0]:at+loc[1]], c.to) + good[at+loc[1]:]
		}
		if f == good {
			t.Fatalf("%s: the change did not apply", c.name)
		}
		if _, err := Read("viewmodel.json", []byte(f)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
}

func TestAFileWithNoMotionGetsTheSpecs(t *testing.T) {
	s, err := Read("v.json", []byte(`{"$schema_version": 1,
		"right": {"forward": 1, "up": 0, "out": 1, "yaw": 0, "pitch": 0, "roll": 0, "scale": 0.5},
		"left": {"forward": 1, "up": 0, "out": 1, "yaw": 0, "pitch": 0, "roll": 0, "scale": 0.5}}`))
	if err != nil || s.Motion != DefaultMotion {
		t.Errorf("read %+v, %v", s.Motion, err)
	}
	b, _ := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	bad := strings.Replace(string(b), `"sprint_bob": 1.5`, `"sprint_bob": 5`, 1)
	if _, err := Read("v.json", []byte(bad)); err == nil || !strings.Contains(err.Error(), "motion.sprint_bob is 5") {
		t.Errorf("a sprint bob of 5: %v", err)
	}
}

func TestTheBobFollowsTheStride(t *testing.T) {
	m := DefaultMotion
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if x, y := m.Bob(pose.Gait{Phase: 1, Settled: 1}, false); x != 0 || y != 0 {
		t.Errorf("standing: %v %v", x, y)
	}
	walk := pose.Gait{Phase: math.Pi / 2, Moving: 1, Speed: 9, Settled: 1}
	if x, y := m.Bob(walk, false); !near(x, 4) || !near(y, -6) {
		t.Errorf("a walk's step: %v %v, want 4 and -6", x, y)
	}
	run := walk
	run.Speed = 14
	if _, y := m.Bob(run, false); !near(y, -9) {
		t.Errorf("a sprint's step: %v, want 1.5 times the walk's", y)
	}
	big := m
	big.BobYPX = 8
	if _, y := big.Bob(run, false); y < -10 {
		t.Errorf("the bob at a run is %v px: it stays under 10", y)
	}
	if x, y := m.Bob(run, true); math.Abs(x) > 2 || math.Abs(y) > 2 {
		t.Errorf("Reduced motion: %v %v, want at most 2", x, y)
	}
	walk.Settled = 0
	if x, y := m.Bob(walk, false); x != 0 || y != 0 {
		t.Errorf("in an action's strike: %v %v", x, y)
	}
}

func TestTheSwayIsAFigureEightWhileStanding(t *testing.T) {
	m := DefaultMotion
	quarter := pose.Gait{Clock: 1, Grounded: 1, Settled: 1} // a quarter of 4 s
	if x, y := m.Sway(quarter); math.Abs(x-4) > 1e-9 || math.Abs(y) > 1e-9 {
		t.Errorf("a quarter round: %v %v, want 4 and 0", x, y)
	}
	if x, _ := m.Sway(pose.Gait{Clock: 0.5, Settled: 1}); math.Abs(x) >= 4 {
		t.Errorf("an eighth round: %v", x)
	}
	quarter.Moving = 1
	if x, y := m.Sway(quarter); x != 0 || y != 0 {
		t.Errorf("striding: %v %v", x, y)
	}
}

func TestTheSwayFadesOutInTheAir(t *testing.T) {
	var a pose.Animator
	for range 10 {
		a.Advance(pose.Input{Ground: true}, 0.1)
	}
	for range 5 {
		a.Advance(pose.Input{}, 0.1)
	}
	x, y := DefaultMotion.Sway(a.Gait())
	if math.Abs(x) > 0.01 || math.Abs(y) > 0.01 {
		t.Errorf("half a second into a jump the idle sway is %v %v px, want it faded out", x, y)
	}
}

func TestPlacedTurnsPixelsIntoBlocksAndKeepsReducedLimits(t *testing.T) {
	s, _ := BuiltIn()
	walk := pose.Gait{Phase: math.Pi / 2, Moving: 1, Speed: 9, Settled: 1}
	p := s.Placed(pose.NoOffsets, walk, false)
	for side, was := range []Place{s.Right, s.Left} {
		got := []Place{p.Right, p.Left}[side]
		per := 2 * was.Forward * math.Tan(35*math.Pi/180) / 720
		if math.Abs(got.Up-(was.Up-6*per)) > 1e-9 || math.Abs(got.Out-(was.Out+4*per)) > 1e-9 {
			t.Errorf("side %d: up %v out %v, want %v %v", side, got.Up, got.Out, was.Up-6*per, was.Out+4*per)
		}
	}
	grow := pose.NoOffsets
	grow[1][6] = 1.18
	if got := s.Placed(grow, pose.Gait{}, true).Left.Scale; math.Abs(got-s.Left.Scale*1.1) > 1e-9 {
		t.Errorf("Reduced motion: the shield grows to %v, want at most 10%%", got/s.Left.Scale)
	}
	if got := s.Placed(grow, pose.Gait{}, false).Left.Scale; math.Abs(got-s.Left.Scale*1.18) > 1e-9 {
		t.Errorf("full motion: the shield grows to %v, want 18%%", got/s.Left.Scale)
	}
}

// "shield_grip" may be left out, moving nothing; when it is there it is
// read, kept to its range and written back.
func TestTheShieldGripIsReadAndChecked(t *testing.T) {
	b, _ := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	delete(f, "shield_grip")
	without, _ := json.Marshal(f)
	s, err := Read("viewmodel.json", without)
	if err != nil || s.ShieldGrip != (Grip{}) {
		t.Fatalf("without a grip: %+v, %v", s.ShieldGrip, err)
	}
	s.ShieldGrip = Grip{Out: 7, Up: -1.5, Side: 0.5}
	again, err := Read("viewmodel.json", Write(s))
	if err != nil || again.ShieldGrip != s.ShieldGrip {
		t.Errorf("written and read again: %+v, %v", again.ShieldGrip, err)
	}
	s.ShieldGrip.Out = 9
	if _, err := Read("viewmodel.json", Write(s)); err == nil || !strings.Contains(err.Error(), "shield_grip.out is 9") {
		t.Errorf("a grip too far: %v", err)
	}
}

// The shield grip's turns (#275) are read, kept to their range and written
// back; a "shield_grip" written before them, with no turns, turns nothing.
func TestTheShieldGripTurnsAreReadAndChecked(t *testing.T) {
	b, _ := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	f["shield_grip"] = json.RawMessage(`{"out": 7, "up": -5, "side": 0}`)
	old, _ := json.Marshal(f)
	s, err := Read("viewmodel.json", old)
	if err != nil || s.ShieldGrip != (Grip{Out: 7, Up: -5}) {
		t.Fatalf("a grip with no turns: %+v, %v", s.ShieldGrip, err)
	}
	s.ShieldGrip = Grip{Out: 1, Yaw: 180, Pitch: -12.5, Roll: 30}
	again, err := Read("viewmodel.json", Write(s))
	if err != nil || again.ShieldGrip != s.ShieldGrip {
		t.Errorf("written and read again: %+v, %v", again.ShieldGrip, err)
	}
	for _, c := range []struct {
		g    Grip
		says string
	}{
		{Grip{Yaw: 181}, "shield_grip.yaw is 181"},
		{Grip{Pitch: -190}, "shield_grip.pitch is -190"},
		{Grip{Roll: math.NaN()}, "shield_grip.roll is NaN"},
	} {
		s.ShieldGrip = c.g
		if err := s.check(); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%+v: got %v, want %q", c.g, err, c.says)
		}
	}
	f["shield_grip"] = json.RawMessage(`{"out": 0, "up": 0, "side": 0, "twist": 3}`)
	bad, _ := json.Marshal(f)
	if _, err := Read("viewmodel.json", bad); err == nil || !strings.Contains(err.Error(), "twist") {
		t.Errorf("an unknown grip field: %v", err)
	}
}

// "hide_upper_arms" (#275) hides the upper arms when it is left out; false
// shows them, and it is written back.
func TestHideUpperArmsIsReadAndWrittenBack(t *testing.T) {
	b, _ := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	delete(f, "hide_upper_arms")
	without, _ := json.Marshal(f)
	s, err := Read("viewmodel.json", without)
	if err != nil || !s.HideUpperArms {
		t.Fatalf("left out: %v, %v; want the upper arms hidden", s.HideUpperArms, err)
	}
	f["hide_upper_arms"] = json.RawMessage(`false`)
	shown, _ := json.Marshal(f)
	if s, err = Read("viewmodel.json", shown); err != nil || s.HideUpperArms {
		t.Fatalf("false: %v, %v", s.HideUpperArms, err)
	}
	if again, err := Read("viewmodel.json", Write(s)); err != nil || again.HideUpperArms {
		t.Errorf("written and read again: %v, %v", again.HideUpperArms, err)
	}
	f["hide_upper_arms"] = json.RawMessage(`"yes"`)
	bad, _ := json.Marshal(f)
	if _, err := Read("viewmodel.json", bad); err == nil {
		t.Error("a word for hide_upper_arms is read")
	}
	if s, _ := BuiltIn(); !s.HideUpperArms || s.ShieldGrip.Yaw != 0 {
		t.Errorf("the shipped file: hide_upper_arms %v, grip %+v", s.HideUpperArms, s.ShieldGrip)
	}
}

// "build_hand" (#280) may be left out, getting DefaultBuildHand; when it is
// there it is read, kept to the same ranges as the arms and written back.
// ForBuild puts it in the right arm's place and moves nothing else.
func TestTheBuildHandIsReadAndChecked(t *testing.T) {
	b, _ := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	shipped, err := Read("viewmodel.json", b)
	if err != nil || shipped.BuildHand != DefaultBuildHand {
		t.Fatalf("the shipped build_hand is %+v (%v), want the default %+v", shipped.BuildHand, err, DefaultBuildHand)
	}
	delete(f, "build_hand")
	without, _ := json.Marshal(f)
	s, err := Read("viewmodel.json", without)
	if err != nil || s.BuildHand != DefaultBuildHand {
		t.Fatalf("without a build hand: %+v, %v", s.BuildHand, err)
	}
	s.BuildHand.Forward = 0.3
	again, err := Read("viewmodel.json", Write(s))
	if err != nil || again.BuildHand != s.BuildHand {
		t.Errorf("written and read again: %+v, %v", again.BuildHand, err)
	}
	built := s.ForBuild()
	if built.Right != s.BuildHand || built.Left != s.Left || built.Motion != s.Motion || built.HideUpperArms != s.HideUpperArms {
		t.Errorf("ForBuild moved more than the right arm: %+v", built)
	}
	s.BuildHand.Scale = 50
	if _, err := Read("viewmodel.json", Write(s)); err == nil || !strings.Contains(err.Error(), "build_hand") {
		t.Errorf("a build hand out of range: %v", err)
	}
}
