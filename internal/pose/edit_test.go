package pose

import (
	"math"
	"strings"
	"testing"
)

// fresh gives a copy of an action that tests may change.
func fresh(t *testing.T, a *Action) *Action {
	t.Helper()
	c := *a
	c.SetState(a.State())
	return &c
}

// underWalk gives a pose of the movement under an action, part way through a
// walk, so joints left to it are not all zero.
func underWalk() Pose {
	var an Animator
	an.Settle(Motions["walk"])
	an.Advance(Motions["walk"].Loop(0.3), 0.3)
	return an.Pose()
}

// stillValid checks an edited action still reads back from its own file.
func stillValid(t *testing.T, a *Action) {
	t.Helper()
	if _, err := ReadClip(a.Name+".json", WriteClip(a)); err != nil {
		t.Fatalf("the edited clip is not one a file can hold: %v", err)
	}
}

func TestAddingAKeyKeepsThePose(t *testing.T) {
	under := underWalk()
	for _, name := range []string{"slash", "slam", "cast", "block"} {
		a := fresh(t, Actions[name])
		for _, at := range []float64{0.05, a.WindUp + a.Strike/2, a.Length() - 0.05} {
			at = toMS(at)
			if a.KeyAt(at) >= 0 {
				continue
			}
			before := a.Laid(at, under)
			i, err := a.AddKey(at, under)
			if err != nil {
				t.Fatalf("%s at %v: %v", name, at, err)
			}
			if a.Keys[i].At != at {
				t.Errorf("%s: the key is at %v, want %v", name, a.Keys[i].At, at)
			}
			after := a.Laid(at, under)
			for j := range Joints {
				if d := math.Abs(*Joints[j].Field(&after) - *Joints[j].Field(&before)); d > 1e-9 {
					t.Errorf("%s at %v: %s moved by %v when a key was added", name, at, Joints[j].Name, d)
				}
			}
			stillValid(t, a)
		}
	}
}

func TestAddingAKeyKeepsEveryChannelOfATurn(t *testing.T) {
	a, err := ReadClip("turn.json", []byte(`{
  "$schema_version": 1,
  "action": "turn",
  "layer": "upper",
  "keys": [
    {"ms": 0, "ease": "linear", "joints": {"WristRoll": -30, "WristBend": -35}},
    {"ms": 100, "joints": {"WristRoll": 0, "WristBend": 0}}
  ]
}`))
	if err != nil {
		t.Fatal(err)
	}
	before := a.Laid(0.05, Pose{})
	if got := Joints[JointNamed("WristSide")].Value(&before); math.Abs(got) < 1 {
		t.Fatalf("the test midpoint has WristSide %v, want a coupled turn", got)
	}
	i, err := a.AddKey(0.05, Pose{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := a.Keys[i].Value(JointNamed("WristSide")); !ok {
		t.Error("the added key omitted WristSide from the wrist's turn")
	}
	after := a.Laid(0.05, Pose{})
	for _, name := range []string{"WristRoll", "WristBend", "WristSide"} {
		j := JointNamed(name)
		if d := math.Abs(*Joints[j].Field(&after) - *Joints[j].Field(&before)); d > 1e-12 {
			t.Errorf("%s moved by %v when the key was added", name, d)
		}
	}
}

func TestAddingAKeyRefusesATurnOutsideTheJointRanges(t *testing.T) {
	a, err := ReadClip("turn.json", []byte(`{
  "$schema_version": 1,
  "action": "turn",
  "layer": "upper",
  "keys": [
    {"ms": 0, "ease": "linear", "joints": {"WristRoll": -30, "WristBend": -35, "WristSide": 25}},
    {"ms": 100, "joints": {"WristRoll": 0, "WristBend": 0, "WristSide": 25}}
  ]
}`))
	if err != nil {
		t.Fatal(err)
	}
	// Both file keys are valid, but their shortest-turn midpoint needs a
	// WristSide beyond its file range and cannot itself be a valid key.
	mid := a.Laid(0.05, Pose{})
	if got := Joints[JointNamed("WristSide")].Value(&mid); got <= 25 {
		t.Fatalf("the test midpoint is %v, want it beyond WristSide's range", got)
	}
	was := string(WriteClip(a))
	if _, err := a.AddKey(0.05, Pose{}); err == nil || !strings.Contains(err.Error(), "WristSide") {
		t.Errorf("adding the impossible key returned %v", err)
	}
	if got := string(WriteClip(a)); got != was {
		t.Error("the clip changed though the key was refused")
	}
}

func TestAKeyCannotLeaveItsPlace(t *testing.T) {
	a := fresh(t, Slash)
	n := len(a.Keys)
	for _, c := range []struct {
		name string
		do   func() error
		says string
	}{
		{"delete the first", func() error { return a.DeleteKey(0) }, "first key"},
		{"delete the last", func() error { return a.DeleteKey(n - 1) }, "last key"},
		{"move the first", func() error { return a.MoveKey(0, 0.1) }, "first key"},
		{"move past the next", func() error { return a.MoveKey(1, a.Keys[2].At+0.01) }, "between"},
		{"move onto the one before", func() error { return a.MoveKey(1, a.Keys[0].At) }, "between"},
		{"add at the start", func() error { _, err := a.AddKey(0, Pose{}); return err }, "between the start and the end"},
		{"add on a key", func() error { _, err := a.AddKey(a.Keys[1].At, Pose{}); return err }, "already"},
		{"ease the last", func() error { return a.SetEase(n-1, Linear) }, "no easing"},
		{"a hit before the strike", func() error { return a.SetHit(a.WindUp - 0.01) }, "in the strike"},
		{"a wind-up past the strike", func() error { return a.EndWindUp(a.WindUp + a.Strike) }, "before the strike ends"},
		{"an end before the last key but one", func() error { return a.EndAt(a.Keys[n-2].At) }, "or later"},
	} {
		was := a.State()
		err := c.do()
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
		if now := a.State(); now.WindUp != was.WindUp || now.Hit != was.Hit || len(now.Keys) != len(was.Keys) || now.Keys[1] != was.Keys[1] {
			t.Errorf("%s: the clip changed though the change was refused", c.name)
		}
	}
}

func TestEditsMakeAClipAFileCanHold(t *testing.T) {
	under := underWalk()
	a := fresh(t, Slash)
	i, err := a.AddKey(0.3, under)
	if err != nil {
		t.Fatal(err)
	}
	steps := []func() error{
		func() error { return a.KeyJoint(i, JointNamed("ArmR"), 95, under) },
		func() error { return a.KeyJoint(i, JointNamed("Lean"), 20, under) },
		func() error { return a.UnsetJoint(i, JointNamed("Twist")) },
		func() error { return a.SetEase(i, Hold) },
		func() error { return a.MoveKey(i, 0.31) },
		func() error { return a.SetHit(0.3) },
		func() error { return a.EndWindUp(0.2) },
		func() error { return a.EndStrike(0.4) },
		func() error { return a.EndAt(0.7) },
		func() error { // the slash shifts the legs: clear them first (U)
			for k := range a.Keys {
				for j := range Joints {
					if Joints[j].Leg && a.Keys[k].has[j] {
						if err := a.UnsetJoint(k, j); err != nil {
							return err
						}
					}
				}
			}
			return nil
		},
		func() error { return a.SetFull(true) },
		func() error { return a.KeyJoint(i, JointNamed("KneeR"), 40, under) },
	}
	for n, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("step %d: %v", n+1, err)
		}
		stillValid(t, a)
	}
	// The key shows what was set: Lean adds to the walk's lean.
	p := a.Laid(0.31, under)
	if got := Joints[JointNamed("Lean")].Value(&p); math.Abs(got-20) > 1e-9 {
		t.Errorf("Lean shows %v, want 20", got)
	}
	if got := Joints[JointNamed("ArmR")].Value(&p); math.Abs(got-95) > 1e-9 {
		t.Errorf("ArmR shows %v, want 95", got)
	}
	if a.WindUp != 0.2 || a.Length() != 0.7 || a.Keys[len(a.Keys)-1].At != 0.7 || a.Hit != 0.3 {
		t.Errorf("timing %v %v %v %v", a.WindUp, a.Length(), a.Keys[len(a.Keys)-1].At, a.Hit)
	}
	if err := a.SetFull(false); err == nil {
		t.Error("the full layer was left with a knee keyed")
	}
	// The hit follows a phase that passes it.
	if err := a.EndStrike(0.25); err != nil || a.Hit != 0.25 {
		t.Errorf("after the strike ends before the hit: %v, hit %v", err, a.Hit)
	}
}

func TestStateGivesBackTheClip(t *testing.T) {
	a := fresh(t, Slash)
	was := a.State()
	if _, err := a.AddKey(0.3, Pose{}); err != nil {
		t.Fatal(err)
	}
	if err := a.KeyJoint(1, JointNamed("ArmR"), 10, Pose{}); err != nil {
		t.Fatal(err)
	}
	a.SetState(was)
	if string(WriteClip(a)) != string(WriteClip(Slash)) {
		t.Error("SetState did not give back the clip")
	}
	// The state shares nothing with the action.
	a.Keys[1].At = 0.123
	if was.Keys[1].At == 0.123 {
		t.Error("the state shares its keys with the action")
	}
}

func TestArmsFollowTheKeys(t *testing.T) {
	a := fresh(t, Block)
	right := a.Arms[0]
	for i := range a.Keys {
		for _, n := range armJoints[0] {
			_ = a.UnsetJoint(i, JointNamed(n))
		}
	}
	if a.Arms[0] {
		t.Errorf("the right arm is still taken over with no key setting it (was %v)", right)
	}
	if err := a.KeyJoint(1, JointNamed("ElbowR"), 30, Pose{}); err != nil || !a.Arms[0] {
		t.Errorf("keying the right elbow did not take over the right arm: %v", err)
	}
}

func TestTimingEditsKeepWholeMilliseconds(t *testing.T) {
	for _, c := range []struct {
		name string
		do   func(*Action) error
	}{
		{"wind-up end", func(a *Action) error { return a.EndWindUp(0.2) }},
		{"strike end", func(a *Action) error { return a.EndStrike(0.4) }},
		{"action end", func(a *Action) error { return a.EndAt(0.7) }},
	} {
		a := fresh(t, Slash)
		if err := c.do(a); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		for name, got := range map[string]float64{
			"wind-up":  a.WindUp,
			"strike":   a.Strike,
			"recovery": a.Recover,
		} {
			if got != toMS(got) {
				t.Errorf("%s made the %s %v ms, not a whole millisecond", c.name, name, got*1000)
			}
		}
	}
}
