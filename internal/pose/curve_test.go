package pose

import (
	"math"
	"strings"
	"testing"
)

// A key's own curve (#202): a cubic bezier with two handles, read from
// the clip file, written back the same, and laid between keys.
func TestACurveEasesByItsHandles(t *testing.T) {
	for _, x := range []float64{0, 0.1, 0.25, 0.5, 0.8, 1} {
		if got := bezier([4]float64{1.0 / 3, 1.0 / 3, 2.0 / 3, 2.0 / 3}, x); math.Abs(got-x) > 1e-9 {
			t.Errorf("straight handles at %v give %v", x, got)
		}
	}
	if got := bezier(DefaultCurve, 0.5); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("the default curve is at %v half way", got)
	}
	if bezier(DefaultCurve, 0.1) >= 0.1 || bezier(DefaultCurve, 0.9) <= 0.9 {
		t.Error("the default curve is not slow at both ends")
	}
	if got := bezier([4]float64{0.3, 1.6, 0.6, 1.4}, 0.6); got <= 1 {
		t.Errorf("a handle above 1 does not overshoot: %v", got)
	}
}

// A curve may go past the next key. The chest and wrists are blended as
// whole turns, but must still follow that share beyond the endpoint just as
// the other joints do.
func TestACurveOvershootsAGroupedTurn(t *testing.T) {
	h := [4]float64{0.3, 1.6, 0.6, 1.4}
	keys := []Key{{At: 0, Ease: Curve, Handles: h}, {At: 1}}
	j := JointNamed("ChestLean")
	keys[0].Set(j, 0)
	keys[1].Set(j, 20)

	var p Pose
	lay(keys, 0.6, &p, false, false)
	want := 20 * bezier(h, 0.6)
	if got := Joints[j].Value(&p); math.Abs(got-want) > 1e-9 || got <= 20 {
		t.Errorf("the chest reached %v degrees, want the curve's overshoot, %v", got, want)
	}
}

func curveClip(curve string) string {
	return `{
  "$schema_version": 1,
  "action": "wave",
  "layer": "upper",
  "keys": [
    {"ms": 0, "ease": "curve", ` + curve + `"joints": {"ArmR": 0}},
    {"ms": 1000, "joints": {"ArmR": 100}}
  ]
}`
}

func TestACurveKeyIsReadLaidAndWritten(t *testing.T) {
	a, err := ReadClip("wave.json", []byte(curveClip(`"curve": [0.1, 0.9, 0.2, 1], `)))
	if err != nil {
		t.Fatal(err)
	}
	if k := a.Keys[0]; k.Ease != Curve || k.Handles != [4]float64{0.1, 0.9, 0.2, 1} {
		t.Fatalf("the key is %v %v", k.Ease, k.Handles)
	}
	p := Pose{}
	lay(a.Keys, 0.25, &p, false, false)
	want := 100 * bezier([4]float64{0.1, 0.9, 0.2, 1}, 0.25) * math.Pi / 180
	if math.Abs(p.Arm[Right]-want) > 1e-12 || p.Arm[Right] <= 25*math.Pi/180 {
		t.Errorf("a quarter of the way the arm is %v, want %v", p.Arm[Right], want)
	}
	back, err := ReadClip("wave.json", WriteClip(a))
	if err != nil {
		t.Fatal(err)
	}
	if back.Keys[0].Handles != a.Keys[0].Handles || string(WriteClip(back)) != string(WriteClip(a)) {
		t.Errorf("written and read back, the curve is %v", back.Keys[0].Handles)
	}
	if !strings.Contains(string(WriteClip(a)), `"curve": [0.1, 0.9, 0.2, 1]`) {
		t.Errorf("the file does not hold the curve:\n%s", WriteClip(a))
	}
	for _, c := range []struct{ curve, want string }{
		{``, "needs \"curve\""},
		{`"curve": [0.1, 0.9], `, "needs \"curve\""},
		{`"curve": [1.5, 0, 0.5, 1], `, "x1 is 1.5"},
		{`"curve": [0.5, 3, 0.5, 1], `, "y1 is 3"},
	} {
		if _, err := ReadClip("wave.json", []byte(curveClip(c.curve))); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: got %v, want %q", c.curve, err, c.want)
		}
	}
	bad := strings.Replace(curveClip(`"curve": [0.1, 0.9, 0.2, 1], `), `"ease": "curve"`, `"ease": "linear"`, 1)
	if _, err := ReadClip("wave.json", []byte(bad)); err == nil || !strings.Contains(err.Error(), "only with") {
		t.Errorf("a curve with a linear easing: %v", err)
	}
	// A creature's keys have no curve.
	if _, ok := EaseNamed("curve"); ok {
		t.Error("EaseNamed takes curve")
	}
	if NextEase(Hold) != InOut || NextKeyEase(Hold) != Curve {
		t.Error("the easings go round wrongly")
	}
}

// Turning a key's easing to curve gives it the default handles, and the
// editor can set its own.
func TestTheEditorSetsACurve(t *testing.T) {
	a := NewMove("wave", 1)
	if err := a.SetEase(0, Curve); err != nil || a.Keys[0].Handles != DefaultCurve {
		t.Fatalf("%v %v", err, a.Keys[0].Handles)
	}
	if err := a.Track(false).SetHandles(0, [4]float64{0.2, 0, 0.8, 1}); err != nil || a.Keys[0].Handles[0] != 0.2 {
		t.Fatalf("%v %v", err, a.Keys[0].Handles)
	}
	if err := a.Track(false).SetHandles(0, [4]float64{2, 0, 0.8, 1}); err == nil {
		t.Error("a handle at x 2 was set")
	}
}
