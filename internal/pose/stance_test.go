package pose

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

// deg gives a joint of a pose in degrees or blocks.
func deg(p Pose, name string) float64 { return Joints[JointNamed(name)].Value(&p) }

// readyValue gives what ready.json's first key sets a joint to.
func readyValue(t *testing.T, name string) float64 {
	t.Helper()
	v, ok := Ready.Keys[0].Value(JointNamed(name))
	if !ok {
		t.Fatalf("Ready does not set %s", name)
	}
	return v
}

// settle runs an animator for a time with an input.
func settle(a *Animator, in Input, seconds float64) {
	for t := 0.0; t < seconds-1e-9; t += StrikeFrame {
		a.Advance(in, StrikeFrame)
	}
}

func TestTheBodyGoesIntoReadyOverItsBlend(t *testing.T) {
	if !Ready.Loop || !(Ready.Blend > 0) {
		t.Fatalf("Ready: loop %v, blend %v", Ready.Loop, Ready.Blend)
	}
	stand := Input{Ground: true}
	fight := Input{Ground: true, Ready: true}
	var a Animator
	settle(&a, stand, 1)
	under := a.Pose()
	settle(&a, fight, Ready.Blend/2)
	if w, _ := a.Stance(); !(w > 0 && w < 1) {
		t.Errorf("half way through the blend the body is %v into Ready", w)
	}
	settle(&a, fight, Ready.Blend)
	if w, _ := a.Stance(); w != 1 {
		t.Fatalf("after the blend the body is %v into Ready, want 1", w)
	}
	p := a.Pose()
	// The arms take Ready's values; the legs shift on top of the stand.
	if got, want := deg(p, "ArmR"), readyValue(t, "ArmR"); math.Abs(got-want) > 1e-9 {
		t.Errorf("ArmR %v, want Ready's %v", got, want)
	}
	if got, want := deg(p, "HipR"), deg(under, "HipR")+readyValue(t, "HipR"); math.Abs(got-want) > 1e-6 {
		t.Errorf("HipR %v, want the stand's plus Ready's shift, %v", got, want)
	}
	if got, want := deg(p, "Lean"), deg(under, "Lean")+readyValue(t, "Lean"); math.Abs(got-want) > 1e-6 {
		t.Errorf("Lean %v, want %v", got, want)
	}
	// And out again.
	settle(&a, stand, Ready.Blend+StrikeFrame)
	if w, _ := a.Stance(); w != 0 {
		t.Errorf("after leaving fighting mode the body is %v into Ready", w)
	}
	if got, want := deg(a.Pose(), "ArmR"), deg(under, "ArmR"); math.Abs(got-want) > 1e-6 {
		t.Errorf("ArmR %v after leaving Ready, want the stand's %v", got, want)
	}
}

func TestAnAttackStartsFromReadyAndGoesBackToIt(t *testing.T) {
	fight := Input{Ground: true, Ready: true}
	var a Animator
	settle(&a, fight, 1)
	ready := a.Pose()
	a.Start(Slash)
	a.Advance(fight, 1e-4)
	start := a.Pose()
	if math.Abs(deg(start, "ArmOutR")-deg(ready, "ArmOutR")) > 0.5 {
		t.Errorf("the slash starts with ArmOutR %v, not from Ready's %v", deg(start, "ArmOutR"), deg(ready, "ArmOutR"))
	}
	settle(&a, fight, Slash.Length())
	if act, _, _, _ := a.Acting(); act != nil {
		t.Fatal("the slash did not end")
	}
	end := a.Pose()
	for _, j := range []string{"ArmR", "ArmOutR", "ElbowR", "Wrist"} {
		if math.Abs(deg(end, j)-deg(ready, j)) > 1e-6 {
			t.Errorf("after the slash %s is %v, not back at Ready's %v", j, deg(end, j), deg(ready, j))
		}
	}
}

func TestLegsShiftOnTopOfTheWalkInAnUpperLayer(t *testing.T) {
	a := fresh(t, Slash)
	under := underWalk()
	if err := a.KeyJoint(1, JointNamed("KneeR"), deg(under, "KneeR")+12, under); err != nil {
		t.Fatal(err)
	}
	v, _ := a.Keys[1].Value(JointNamed("KneeR"))
	if math.Abs(v-12) > 1e-9 {
		t.Errorf("the key holds %v, want the shift, 12", v)
	}
	// Over another moment of the walk the knee keeps the same shift.
	var other Animator
	other.Settle(Motions["walk"])
	other.Advance(Motions["walk"].Loop(0.6), 0.6)
	o := other.Under()
	p := a.Laid(a.Keys[1].At, o)
	if got := deg(p, "KneeR") - deg(o, "KneeR"); math.Abs(got-12) > 1e-9 {
		t.Errorf("the knee shifts by %v over another step, want 12", got)
	}
	stillValid(t, a)
}

func TestWholeBodyJointsNeedAFullLayer(t *testing.T) {
	slash, err := data.Animation.ReadFile("animation/slash.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Tumble", "Hips"} {
		file := strings.Replace(string(slash), `"Twist":`, fmt.Sprintf("%q: 1, \"Twist\":", name), 1)
		if _, err := ReadClip("slash.json", []byte(file)); err == nil || !strings.Contains(err.Error(), "only a full layer") {
			t.Errorf("an upper-layer %s in a clip: %v", name, err)
		}
		a := fresh(t, Slash)
		if err := a.KeyJoint(1, JointNamed(name), 1, Pose{}); err == nil || !strings.Contains(err.Error(), "full layer") {
			t.Errorf("keying upper-layer %s in the editor: %v", name, err)
		}
	}
}

func TestAWrongLoopIsRefused(t *testing.T) {
	ready, _ := data.Animation.ReadFile("animation/ready.json")
	slash, _ := data.Animation.ReadFile("animation/slash.json")
	for _, c := range []struct{ name, file, from, to, says string }{
		{"phases in a loop", "ready.json", `"blend_ms": 150,`, `"blend_ms": 150, "phases": {"windup_ms": 1, "strike_ms": 1, "recover_ms": 1},`, "no phases"},
		{"a hit in a loop", "ready.json", `"blend_ms": 150,`, `"blend_ms": 150, "hit_ms": 1,`, "no hit_ms"},
		{"no blend", "ready.json", `"blend_ms": 150,`, ``, "no blend_ms"},
		{"a long blend", "ready.json", `"blend_ms": 150,`, `"blend_ms": 5000,`, "from 0 to 2000"},
		{"loop false", "ready.json", `"loop": true,`, `"loop": false,`, "only for a stance"},
		{"a blend on an action", "slash.json", `"hit_ms": 332,`, `"hit_ms": 332, "blend_ms": 100,`, "not an action"},
	} {
		b := ready
		if c.file == "slash.json" {
			b = slash
		}
		f := strings.Replace(string(b), c.from, c.to, 1)
		if f == string(b) {
			t.Fatalf("%s: the change did not apply", c.name)
		}
		if _, err := ReadClip(c.file, []byte(f)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
	// Ready must loop, and an action must not.
	sub := map[string][]byte{}
	for n := range Clips() {
		b, _ := data.Animation.ReadFile("animation/" + n + ".json")
		sub[n+".json"] = b
	}
	sub["ready.json"] = []byte(strings.Replace(strings.Replace(string(slash), `"action": "slash"`, `"action": "ready"`, 1), "", "", 0))
	if _, err := LoadClips(mapFS(sub)); err == nil || !strings.Contains(err.Error(), "is a stance") {
		t.Errorf("ready without a loop: %v", err)
	}
}

func TestAStanceHasNoHitOrPhasesToEdit(t *testing.T) {
	r := fresh(t, Ready)
	for _, err := range []error{r.SetHit(0.1), r.EndWindUp(0.1), r.EndStrike(0.1)} {
		if err == nil || !strings.Contains(err.Error(), "stance") {
			t.Errorf("got %v, want a stance to refuse", err)
		}
	}
	if err := r.EndAt(0.8); err != nil || r.Length() != 0.8 {
		t.Errorf("ending the loop at 800 ms: %v, length %v", err, r.Length())
	}
	stillValid(t, r)
}

func TestReadyGivesWayInTheWaterAndInARoll(t *testing.T) {
	var swim, roll, stand Animator
	settle(&stand, Input{Ground: true}, 1)
	settle(&swim, Input{Swim: true, Ready: true}, 2)
	settle(&roll, Input{Ground: true, Ready: true}, 1)
	settle(&roll, Input{Ground: true, Ready: true, Roll: 0.5}, Ready.Blend+StrikeFrame)
	if w, _ := roll.Stance(); w != 0 {
		t.Errorf("in a roll the body is %v into Ready", w)
	}
	var swimOnly Animator
	settle(&swimOnly, Input{Swim: true}, 2)
	if got, want := deg(swim.Pose(), "ArmR"), deg(swimOnly.Pose(), "ArmR"); math.Abs(got-want) > 0.5 {
		t.Errorf("swimming in fighting mode ArmR is %v, want the stroke's %v", got, want)
	}
}
