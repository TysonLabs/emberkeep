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
	still := a // stays in Ready, whose loop goes on under the slash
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
	still.Advance(fight, 1e-4)
	settle(&still, fight, Slash.Length())
	ready = still.Pose()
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
	if err := r.EndAt(2.0); err != nil || r.Length() != 2.0 {
		t.Errorf("ending the loop at 2000 ms: %v, length %v", err, r.Length())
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

// Ready's tilt of the blade plays only while the body stands still
// (#232). On foot (a walk, a run or a sprint) the body holds the loop's
// first key, the still Ready, in third and first person alike. The change
// takes the blending file's crossfade between Ready and walking, a frame
// at a time with no jump, and standing still again plays the loop from
// its first key.
func TestReadyTiltsOnlyStandingStill(t *testing.T) {
	first := func(fp bool, name string) float64 {
		keys := Ready.Keys
		if fp {
			keys = Ready.FP
		}
		v, ok := keys[0].Value(JointNamed(name))
		if !ok {
			t.Fatalf("Ready's first key does not set %s (first person %v)", name, fp)
		}
		return v
	}
	tilt := []string{"WristBend", "WristRoll", "ForearmRoll", "ElbowR"}
	fight := Input{Ground: true, Ready: true}
	// Standing, the loop plays: half way round the blade is tilted in.
	var a Animator
	settle(&a, fight, Ready.Length()/2)
	if p := a.Pose(); math.Abs(deg(p, "WristBend")-first(false, "WristBend")) < 3 {
		t.Fatalf("standing half way round the loop, WristBend is %v: the loop does not play", deg(p, "WristBend"))
	}
	if fp, _ := a.FirstPerson(); math.Abs(deg(fp, "WristBend")-first(true, "WristBend")) < 3 {
		t.Fatalf("first person standing half way round the loop, WristBend is %v", deg(fp, "WristBend"))
	}
	for _, speed := range []float64{3, 9, 14} { // walk, run, sprint
		b := a
		on := Input{Forward: speed, Ground: true, Ready: true}
		fade := b.crossfade(Ready.Name, FadeWalk)
		was := deg(b.Pose(), "WristBend")
		for n := 0; n < int(math.Ceil(fade/StrikeFrame))+1; n++ {
			b.Advance(on, StrikeFrame)
			now := deg(b.Pose(), "WristBend")
			if math.Abs(now-was) > 1 { // 7° eased over 18 frames at 120 a second, not at once
				t.Fatalf("speed %v: WristBend jumps from %v to %v in a frame", speed, was, now)
			}
			was = now
		}
		// Held at the first key, however long the body moves.
		for _, after := range []float64{0, 0.4, 1.1, 1.9} {
			settle(&b, on, after)
			p := b.Pose()
			fp, _ := b.FirstPerson()
			for _, j := range tilt {
				if got, want := deg(p, j), first(false, j); math.Abs(got-want) > 1e-6 {
					t.Errorf("speed %v, %v s later: %s is %v, want the still Ready's %v", speed, after, j, got, want)
				}
			}
			for _, j := range []string{"WristBend", "WristRoll"} {
				if got, want := deg(fp, j), first(true, j); math.Abs(got-want) > 1e-6 {
					t.Errorf("speed %v, %v s later, first person: %s is %v, want %v", speed, after, j, got, want)
				}
			}
		}
		// Standing still again, the loop starts from its first key, smoothly.
		stand := fight
		was = deg(b.Pose(), "WristBend")
		for n := 0; n < int(0.6/StrikeFrame); n++ {
			b.Advance(stand, StrikeFrame)
			now := deg(b.Pose(), "WristBend")
			if math.Abs(now-was) > 1 {
				t.Fatalf("speed %v: stopping, WristBend jumps from %v to %v in a frame", speed, was, now)
			}
			was = now
		}
		if _, at := b.Stance(); math.Abs(at-0.6) > 2*StrikeFrame {
			t.Errorf("speed %v: 0.6 s after stopping the loop is at %v s, want it to have started from its first key on stopping", speed, at)
		}
	}
}

// The left hand gets no wrist in the melee v2 clips (#232): no key of the
// slash or Ready turns the left wrist or forearm, so the shield
// stays square to the forearm. The slam left this rule in #478: it holds the
// shield up flat like a lid and drives its edge into the ground.
func TestTheShieldHandHasNoWrist(t *testing.T) {
	for _, a := range []*Action{Slash, Ready} {
		for _, keys := range [][]Key{a.Keys, a.FP} {
			for i := range keys {
				for _, j := range []string{"WristBendL", "WristSideL", "WristRollL", "ForearmRollL"} {
					if v, ok := keys[i].Value(JointNamed(j)); ok {
						t.Errorf("%s key %d at %v s sets %s to %v", a.Name, i+1, keys[i].At, j, v)
					}
				}
			}
		}
	}
	// And the pose's left wrist stays at 0 through each, in both views.
	for _, a := range []*Action{Slash} {
		var an Animator
		in := Input{Ground: true, Ready: true}
		settle(&an, in, 0.5)
		an.Start(a)
		for range int(a.Length()/StrikeFrame) + 1 {
			an.Advance(in, StrikeFrame)
			p := an.Pose()
			fp, _ := an.FirstPerson()
			for _, q := range []Pose{p, fp} {
				if q.WristBend[Left] != 0 || q.WristSide[Left] != 0 || q.WristRoll[Left] != 0 || q.ForearmRoll[Left] != 0 {
					t.Fatalf("%s: the left wrist turns: %v %v %v %v", a.Name, q.WristBend[Left], q.WristSide[Left], q.WristRoll[Left], q.ForearmRoll[Left])
				}
			}
		}
	}
}
