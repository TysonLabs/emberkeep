package pose

import (
	"math"
	"testing"
)

// shippedRelaxed are the relaxed values data/movement/fluidity.json ships
// (internal/fluidity checks they stay the same).
var shippedRelaxed = Relaxed{
	BreathMS: 3600, BreathShoulderDeg: 2.5, BreathChestDeg: 1.5, BreathArmDeg: 1.5,
	BladeDropDeg: 75, BladeSteady: 0.8,
	WeaponOutDeg: 6, ShieldOutDeg: 10, ShieldTurnDeg: 0,
	BlowInMS: 100, BlowHoldMS: 250, BlowOutMS: 200,
}

// useRelaxed puts relaxed values in use for a test.
func useRelaxed(t *testing.T, r Relaxed) {
	t.Helper()
	RelaxedFrom(func() Relaxed { return r })
	t.Cleanup(func() { RelaxedFrom(nil) })
}

// step is one ms, for the samples around a change.
const step = 0.001

// jointsOf gives every joint of a pose, and the height of the hips.
func jointsOf(p *Pose) []float64 {
	out := make([]float64, 0, len(Joints)+1)
	for j := range Joints {
		out = append(out, *Joints[j].Field(p))
	}
	return append(out, p.Hips)
}

// largestStep gives the largest change of any joint from one pose to the
// next, and the joint's name.
func largestStep(poses []Pose) (most float64, joint string) {
	for i := 1; i < len(poses); i++ {
		a, b := jointsOf(&poses[i-1]), jointsOf(&poses[i])
		for j := range a {
			if d := math.Abs(b[j] - a[j]); d > most {
				most, joint = d, "Hips"
				if j < len(Joints) {
					joint = Joints[j].Name
				}
			}
		}
	}
	return most, joint
}

// advanceFor advances an animator by a time at one input, in steps of dt, and
// gives the pose after each step.
func advanceFor(a *Animator, in Input, seconds, dt float64) []Pose {
	var out []Pose
	for t := 0.0; t < seconds-1e-9; t += dt {
		a.Advance(in, dt)
		out = append(out, a.Pose())
	}
	return out
}

// Standing in Build Mode the body breathes: the shoulders rise and settle
// within the data's amount, the feet stay planted, the hips do not bob,
// and the head stays steady.
func TestTheRelaxedStandBreathes(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	var a Animator
	advanceFor(&a, buildStanding, 2, frame)
	poses := advanceFor(&a, buildStanding, 2*shippedRelaxed.BreathMS/1000, frame)
	deg := math.Pi / 180
	var lo, hi float64
	hips := poses[0].Hips
	for i := range poses {
		p := &poses[i]
		lo, hi = math.Min(lo, p.ShoulderUp[Right]), math.Max(hi, p.ShoulderUp[Right])
		if s := p.Soles(); math.Abs(s[Right]) > 1e-9 || math.Abs(s[Left]) > 1e-9 {
			t.Fatalf("frame %d: the soles are at %v, want on the ground", i, s)
		}
		if math.Abs(p.Hips-hips) > 1e-9 {
			t.Fatalf("frame %d: the hips moved from %v to %v: a bounce", i, hips, p.Hips)
		}
		// The neck takes the chest's tip back: the head keeps its angle.
		if d := p.ChestLean + p.NeckNod; math.Abs(d) > 1e-12 {
			t.Fatalf("frame %d: the head tips by %v", i, d)
		}
	}
	most := shippedRelaxed.BreathShoulderDeg * deg
	if hi > most+1e-9 || lo < -most-1e-9 {
		t.Errorf("the shoulders go from %v to %v rad, beyond ±%v", lo, hi, most)
	}
	if hi < 0.9*most || lo > -0.9*most {
		t.Errorf("the shoulders go from %v to %v rad: the breath does not show (±%v)", lo, hi, most)
	}
	// Without the relaxed rest, the stand is as it was: no breath drawn.
	var g Animator
	for _, p := range advanceFor(&g, Input{Ground: true}, 4, frame) {
		if p.ShoulderUp != ([2]float64{}) || p.ChestLean != 0 {
			t.Fatal("the guard rest's stand breathes")
		}
	}
}

// The breath fades out as the stride takes over, and back in on stopping.
func TestTheBreathFadesWithTheStride(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	var a Animator
	advanceFor(&a, buildStanding, 1, frame)
	for _, p := range advanceFor(&a, buildRunning, 1, frame)[60:] {
		if math.Abs(p.ShoulderUp[Right]) > 1e-3 {
			t.Fatalf("running, the shoulders still breathe by %v", p.ShoulderUp[Right])
		}
	}
	shown := 0.0
	for _, p := range advanceFor(&a, buildStanding, 4, frame) {
		shown = math.Max(shown, math.Abs(p.ShoulderUp[Right]))
	}
	if shown < 0.9*shippedRelaxed.BreathShoulderDeg*math.Pi/180 {
		t.Errorf("stopped again, the breath reaches only %v rad", shown)
	}
}

// The relaxed rest leaves the run as the stride draws it in Build Mode,
// and in Fighting Mode only the hands' carry changes: no Ready guard, no
// combat-run lean or knee bend.
func TestTheFightingRunIsTheBuildRun(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	useLeans(t, shippedLeans)
	var b, f, g Animator
	build := advanceFor(&b, buildRunning, 2, frame)
	fight := advanceFor(&f, fightRunning, 2, frame)
	plain := advanceFor(&g, Input{Forward: 9, Ground: true}, 2, frame)
	for i := range build {
		if build[i].Arm != plain[i].Arm || build[i].Elbow != plain[i].Elbow || build[i].Knee != plain[i].Knee {
			t.Fatalf("frame %d: the build run is not the stride's run", i)
		}
		if fight[i].Arm != build[i].Arm || fight[i].Elbow != build[i].Elbow || fight[i].Knee != build[i].Knee ||
			fight[i].Hip != build[i].Hip || fight[i].Lean != build[i].Lean || fight[i].Hips != build[i].Hips {
			t.Fatalf("frame %d: the fighting run's legs, arms or lean differ from the build run's", i)
		}
	}
	if w := f.GuardShown(); w != 0 {
		t.Errorf("the fighting run shows %v of the Ready guard", w)
	}
}

// Fighting Mode standing still shows no Ready guard: the arms hang as in
// Build Mode, and only the carry joints differ.
func TestTheFightingIdleHasNoGuard(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	var b, f Animator
	build := advanceFor(&b, buildStanding, 2, frame)
	fight := advanceFor(&f, fightStanding, 2, frame)
	last := len(fight) - 1
	if f.GuardShown() != 0 {
		t.Fatalf("the fighting idle shows %v of the Ready guard", f.GuardShown())
	}
	if fight[last].Arm != build[last].Arm || fight[last].Elbow != build[last].Elbow || fight[last].Twist != build[last].Twist {
		t.Errorf("the fighting idle's arms are not the build idle's: %v %v, want %v %v", fight[last].Arm, fight[last].Elbow, build[last].Arm, build[last].Elbow)
	}
	// With the guard rest, Fighting Mode holds Ready, as before.
	var g Animator
	advanceFor(&g, readyStanding, 2, frame)
	if g.GuardShown() != 1 {
		t.Errorf("the guard rest shows %v of Ready, want 1", g.GuardShown())
	}
}

// A mode switch crossfades: sampled every ms, no joint jumps.
func TestTheModeSwitchHasNoSnap(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	for _, c := range []struct {
		name     string
		from, to Input
	}{
		{"standing", buildStanding, fightStanding},
		{"running", buildRunning, fightRunning},
	} {
		var a Animator
		advanceFor(&a, c.from, 1.5, frame)
		poses := []Pose{a.Pose()}
		poses = append(poses, advanceFor(&a, c.to, 0.4, step)...)
		poses = append(poses, advanceFor(&a, c.from, 0.4, step)...)
		// The stride itself moves the running arms about 0.01 rad a ms;
		// a snap would move a joint by the carry's whole turn.
		const most = 0.03
		if d, j := largestStep(poses); d > most {
			t.Errorf("%s: %s changes by %v rad in one ms at the switch, want at most %v", c.name, j, d, most)
		}
	}
}

// A player may release the mouse as B enters Fighting Mode, then click on
// the next frame. The blow must still rise over blow_in_ms: it must not use
// the unfinished mode crossfade as a reason to show the clip at once.
func TestABlowDuringTheModeSwitchHasNoSnap(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	var a Animator
	advanceFor(&a, buildStanding, 1.5, frame)
	poses := []Pose{a.Pose()}
	if !a.Start(Slash) {
		t.Fatal("the blow did not start")
	}
	poses = append(poses, advanceFor(&a, fightStanding, step, step)...)
	if d, j := largestStep(poses); d > 0.03 {
		t.Errorf("%s changes by %v rad in the first ms of the blow, want at most 0.03", j, d)
	}
}

// A dodge roll leaves Fighting Mode selected. At its end the weapon must
// still have the fighting carry, rather than spending another Ready blend
// returning from the plain stand while the item is already visible.
func TestTheFightingCarrySurvivesADodgeRoll(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	var a Animator
	advanceFor(&a, fightRunning, 1.5, frame)
	const frames = 50
	for i := 1; i <= frames; i++ {
		in := fightRunning
		in.Forward = 19
		in.Roll = float64(i) / (frames + 1)
		a.Advance(in, RollTime/frames)
	}
	in := fightRunning
	in.Forward = 19
	a.Advance(in, frame)
	p := a.Pose()
	if p.Armed < 0.99 || p.EmptyHanded() {
		t.Errorf("after a fighting roll the mode is armed by %v, empty handed %v; want the fighting items throughout", p.Armed, p.EmptyHanded())
	}
	if p.Wrist > -45*math.Pi/180 {
		t.Errorf("after a fighting roll the weapon wrist is %v rad, want the hanging carry", p.Wrist)
	}
}

// The relaxed pose crossfades into a blow's start and out of its end: the
// joints change no faster than the approved clip itself moves them from
// Ready, and the blow lands at its own hit.
func TestABlowBlendsFromTheRelaxedPose(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	useLeans(t, shippedLeans)
	for _, blow := range []*Action{Slash, Slam, Combo, ComboBroken, Block, Cast} {
		for _, c := range []struct {
			name           string
			relaxed, guard Input
		}{
			{"standing", fightStanding, readyStanding},
			{"running", fightRunning, Input{Forward: 9, Ground: true, Ready: true}},
		} {
			// The approved clip from Ready: how fast it moves the joints.
			var g Animator
			advanceFor(&g, c.guard, 1.5, frame)
			g.Start(blow)
			own := []Pose{g.Pose()}
			own = append(own, advanceFor(&g, c.guard, blow.Length()+0.6, step)...)
			clipMost, _ := largestStep(own)

			var a Animator
			advanceFor(&a, c.relaxed, 1.5, frame)
			poses := []Pose{a.Pose()}
			if !a.Start(blow) {
				t.Fatalf("%s %s: the blow did not start", blow.Name, c.name)
			}
			hit := -1.0
			for at := 0.0; at < blow.Length()+0.6; at += step {
				_, _, _, was := a.Acting()
				acting := a.act != nil
				a.Advance(c.relaxed, step)
				if _, _, _, now := a.Acting(); acting && blow.Lands(was, now) && a.act == blow {
					hit = now
				}
				poses = append(poses, a.Pose())
			}
			// The clip's own speed, and the rise into the guard: at most a
			// half turn of a joint over the blow-in time. A snap moves a
			// joint by its whole change in one ms.
			rise := math.Pi / shippedRelaxed.BlowInMS
			if d, j := largestStep(poses); d > 1.25*clipMost+rise {
				t.Errorf("%s %s: %s changes by %v rad in one ms, the clip from Ready at most %v", blow.Name, c.name, j, d, clipMost)
			}
			if blow.Reach > 0 && math.Abs(hit-blow.HitTime()) > step {
				t.Errorf("%s %s: the hit landed at %v s, the clip's is %v", blow.Name, c.name, hit, blow.HitTime())
			}
			if a.GuardShown() != 0 {
				t.Errorf("%s %s: %v of the Ready guard is left after the blow", blow.Name, c.name, a.GuardShown())
			}
		}
	}
}

// In the middle of a blow the body is in the Ready guard the clip was
// made from: the relaxed pose shows only at its ends.
func TestABlowPlaysFromReady(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	var a, g Animator
	advanceFor(&a, fightStanding, 1.5, frame)
	advanceFor(&g, readyStanding, 1.5, frame)
	a.Start(Slash)
	g.Start(Slash)
	in := shippedRelaxed.BlowInMS / 1000
	for at := 0.0; at < Slash.Length()-0.02; at += frame {
		a.Advance(fightStanding, frame)
		g.Advance(readyStanding, frame)
		if at < in+frame {
			continue
		}
		pa, pg := a.Pose(), g.Pose()
		for _, j := range []string{"ArmR", "ElbowR", "Wrist", "ArmL", "ElbowL", "GripTwistL"} {
			k := JointNamed(j)
			if d := math.Abs(*Joints[k].Field(&pa) - *Joints[k].Field(&pg)); d > 0.02 {
				t.Fatalf("at %.3f s %s is %v from the clip from Ready", at, j, d)
			}
		}
	}
}

// First person is as it was (#270 leaves it): the first-person pose and
// the placement of the arms are the same with the relaxed rest as with
// the guard, through idle, run, a blow and the mode switch.
func TestTheRelaxedRestLeavesFirstPerson(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	useLeans(t, shippedLeans)
	var r, g Animator
	script := []struct {
		in    Input
		secs  float64
		start *Action
	}{
		{buildStanding, 1, nil}, {fightStanding, 1, nil}, {fightRunning, 1, Slash},
		{fightStanding, 1, Combo}, {fightSprint, 0.5, nil}, {buildStanding, 0.5, nil},
	}
	for _, s := range script {
		guard := s.in
		guard.Rest = RestGuard
		if s.start != nil {
			r.Start(s.start)
			g.Start(s.start)
		}
		for t0 := 0.0; t0 < s.secs; t0 += frame {
			r.Advance(s.in, frame)
			g.Advance(guard, frame)
			pr, or := r.FirstPerson()
			pg, og := g.FirstPerson()
			a, b := jointsOf(&pr), jointsOf(&pg)
			for j := range a {
				if a[j] != b[j] {
					t.Fatalf("first person differs at %v", j)
				}
			}
			if or != og {
				t.Fatalf("the first-person placement differs")
			}
			if r.Gait() != g.Gait() {
				t.Fatalf("the first-person bob differs")
			}
		}
	}
}

// FirstPerson and FirstPersonTravel return the same complete values for a
// relaxed input as for RestGuard. In particular the third-person breath
// period and pose metadata must not leak into the viewmodel.
func TestFirstPersonValuesAreExactlyUnchanged(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	var r, g Animator
	for _, in := range []Input{buildStanding, fightStanding, fightRunning, fightSprint, buildStanding} {
		guard := in
		guard.Rest = RestGuard
		for i := 0; i < 30; i++ {
			r.Advance(in, frame)
			g.Advance(guard, frame)
			pr, or := r.FirstPerson()
			pg, og := g.FirstPerson()
			if pr != pg || or != og {
				t.Fatalf("first person differs:\nrelaxed: %+v, %+v\nguard:   %+v, %+v", pr, or, pg, og)
			}
			tr, tor := r.FirstPersonTravel(0.5)
			tg, tog := g.FirstPersonTravel(0.5)
			if tr != tg || tor != tog {
				t.Fatalf("reduced-travel first person differs:\nrelaxed: %+v, %+v\nguard:   %+v, %+v", tr, tor, tg, tog)
			}
			if r.Gait() != g.Gait() {
				t.Fatal("the first-person gait differs")
			}
		}
	}
}

// A tool asks the pose whether the hands are empty: a relaxed body out of
// fighting mode holds nothing; the guard rest's body holds as before.
func TestEmptyHanded(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	var b, f, g Animator
	advanceFor(&b, buildStanding, 1, frame)
	advanceFor(&f, fightStanding, 1, frame)
	advanceFor(&g, Input{Ground: true}, 1, frame)
	if pb, pf, pg := b.Pose(), f.Pose(), g.Pose(); !pb.EmptyHanded() || pf.EmptyHanded() || pg.EmptyHanded() {
		t.Errorf("empty-handed: build %v, fight %v, guard rest %v; want true, false, false", pb.EmptyHanded(), pf.EmptyHanded(), pg.EmptyHanded())
	}
	if RestFor("") != RestRelaxed || RestFor("Arming sword") != RestRelaxed {
		t.Error("the sword does not rest relaxed")
	}
	if RestFor("bow") != RestBow || RestFor("fire_staff") != RestStaff || RestFor("ember_censer") != RestCenser || RestFor("herb_satchel") != "herb-satchel" {
		t.Error("a starter weapon does not rest in its own clips (#341)")
	}
}

// Build Mode's swing (#280) plays in the relaxed rest with the hands
// empty: it raises no guard, keeps the hands empty, moves only the upper
// body, and leaves the bob and the sway going.
func TestTheBuildSwingKeepsTheRelaxedRest(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	swing := Moves[BuildSwing]
	if swing == nil || !swing.NoHit {
		t.Fatalf("the shipped build swing is %+v, want a clip that does not hit", swing)
	}
	for _, c := range []struct {
		name string
		in   Input
	}{{"standing", buildStanding}, {"running", buildRunning}} {
		var a, still Animator
		advanceFor(&a, c.in, 1.5, frame)
		advanceFor(&still, c.in, 1.5, frame)
		if !a.Start(swing) {
			t.Fatalf("%s: the swing did not start", c.name)
		}
		for at := 0.0; at < swing.Length(); at += frame {
			a.Advance(c.in, frame)
			still.Advance(c.in, frame)
			p, q := a.Pose(), still.Pose()
			if a.GuardShown() != 0 {
				t.Fatalf("%s: %v of the Ready guard shows %v s into the swing", c.name, a.GuardShown(), at)
			}
			if !p.EmptyHanded() {
				t.Fatalf("%s: the hands are not empty %v s into the swing", c.name, at)
			}
			if p.Hip != q.Hip || p.HipOut != q.HipOut || p.Knee != q.Knee || p.Hips != q.Hips {
				t.Fatalf("%s: the swing moved the legs %v s in", c.name, at)
			}
			if g := a.Gait(); g.Settled != 1 {
				t.Fatalf("%s: the bob and the sway settled to %v %v s into the swing", c.name, g.Settled, at)
			}
		}
	}
}

// The Bow rests in its own idle (#341): standing in Fighting Mode with the
// bow, the left arm takes the bow-idle clip's carry, not the sword's hang;
// with no clip for a rest it rests relaxed.
func TestTheBowRestsInItsOwnIdle(t *testing.T) {
	useRelaxed(t, shippedRelaxed)
	idle := RestBow.Idle()
	if idle == nil {
		t.Fatal("no bow-idle stance")
	}
	var bow, sword Animator
	in := fightStanding
	in.Rest = RestBow
	advanceFor(&bow, in, 1, frame)
	advanceFor(&sword, fightStanding, 1, frame)
	want, _ := idle.Keys[0].Value(JointNamed("ElbowL"))
	if got := deg(bow.Pose(), "ElbowL"); math.Abs(got-want) > 6 {
		t.Errorf("the bow's left elbow is %.1f°, want about %.1f°", got, want)
	}
	if math.Abs(deg(bow.Pose(), "ElbowL")-deg(sword.Pose(), "ElbowL")) < 10 {
		t.Error("the bow rests as the sword does")
	}
	if Rest("none").Idle() != nil {
		t.Error("a rest with no clips has an idle")
	}
}
