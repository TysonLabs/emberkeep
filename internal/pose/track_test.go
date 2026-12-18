package pose

import (
	"math"
	"testing"
)

// The combo's clips (#243) are the same as the slash up to 410 ms, and as
// the combo broken after hit 2 up to 910 ms: where the game changes from
// one to the other with no seam.
func TestTheComboClipsPartWhereDesignSaid(t *testing.T) {
	for _, c := range []struct {
		a, b *Action
		want float64
	}{
		{Combo, Slash, 0.410},
		{Combo, ComboBroken, 0.910},
		{ComboBroken, Slash, 0.410},
		{Slash, Slash, Slash.Keys[len(Slash.Keys)-1].At},
		{Combo, Slam, 0},
	} {
		if got := SameUntil(c.a, c.b); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s and %s are the same until %v s, want %v", c.a.Name, c.b.Name, got, c.want)
		}
	}
	if !KeyedAt(Combo, 0.832) || !KeyedAt(Combo, 1.410) || KeyedAt(Combo, 0.833) || KeyedAt(Combo, 1.470) {
		t.Error("the combo's hits are not keyed at 832 and 1410 ms in both views, or 833 or 1470 are")
	}
}

// poseNow gives the third-person pose's fields and the first-person pose's
// fields and placement of an animator.
func poseNow(a *Animator) []float64 {
	p := a.Pose()
	fp, off := a.FirstPerson()
	out := append(each(p), each(fp)...)
	for side := range off {
		out = append(out, off[side][:]...)
	}
	return out
}

func samePoses(t *testing.T, what string, a, b []float64, tol float64) {
	t.Helper()
	for i := range a {
		if d := math.Abs(a[i] - b[i]); d > tol {
			t.Fatalf("%s: value %d differs by %v", what, i, d)
		}
	}
}

// playClip gives an animator in fighting mode that has played a clip from
// its start for a time, a millisecond at a time.
func playClip(act *Action, ms int) *Animator {
	a := &Animator{}
	a.Settle(Motions["ready"])
	a.Start(act)
	for i := 0; i < ms; i++ {
		a.Advance(readyStanding, 0.001)
	}
	return a
}

// A change of clip by the split (Continue with no blend) is seamless: the
// body goes on exactly as the clip it changes to, in both views.
func TestContinueByTheSplitIsSeamless(t *testing.T) {
	for _, c := range []struct {
		from, to *Action
		ms       int
	}{
		{Slash, Combo, 300}, {Slash, Combo, 410}, {Combo, Slash, 400}, {Combo, ComboBroken, 900}, {ComboBroken, Combo, 910},
	} {
		a, want := playClip(c.from, c.ms), playClip(c.to, c.ms)
		samePoses(t, c.from.Name+" at the change", poseNow(a), poseNow(want), 1e-9)
		if !a.Continue(c.to, float64(c.ms)/1000, 0) {
			t.Fatalf("%s to %s at %d ms: no change", c.from.Name, c.to.Name, c.ms)
		}
		for i := 0; i < 120; i++ {
			a.Advance(readyStanding, 0.001)
			want.Advance(readyStanding, 0.001)
			samePoses(t, c.from.Name+" to "+c.to.Name, poseNow(a), poseNow(want), 1e-9)
		}
	}
}

// A change after the split blends from the pose the body had, held, into
// the new clip at the same moment, over the time asked: no jump at the
// change, and the new clip alone once the blend is over.
func TestContinueAfterTheSplitBlends(t *testing.T) {
	a := playClip(Slash, 500)
	before := poseNow(a)
	a.Continue(Combo, 0.5, 0.1)
	samePoses(t, "at the change", poseNow(a), before, 1e-9)
	want := playClip(Combo, 500)
	for i := 0; i < 100; i++ {
		a.Advance(readyStanding, 0.001)
		want.Advance(readyStanding, 0.001)
	}
	samePoses(t, "after the blend", poseNow(a), poseNow(want), 1e-9)
	if act, _, _, since := a.Acting(); act != Combo || math.Abs(since-0.6) > 1e-9 {
		t.Errorf("the body plays %v at %v s, want the combo at 0.6 s", act, since)
	}
	// A clip that cannot be an action, or a time past the clip, is
	// refused.
	if a.Continue(Ready, 0.6, 0) || a.Continue(Slash, 0.7, 0) || a.Continue(Combo, -1, 0) {
		t.Error("Continue took a stance, a time past the slash or a time before the start")
	}
	// With no action going it starts the clip at that time.
	var b Animator
	if !b.Continue(Combo, 1.0, 0.1) {
		t.Fatal("no start")
	}
	if act, _, _, since := b.Acting(); act != Combo || since != 1.0 {
		t.Errorf("started %v at %v", act, since)
	}
}

// turnDeg gives a turn in radians as degrees.
func turnDeg(r float64) float64 { return r * 180 / math.Pi }

// wrapped gives an angle in degrees from -180 to 180.
func wrapped(d float64) float64 { return math.Remainder(d, 360) }

// The combo's spin (#243) keys HipTwist and Twist to +180 at 1100 ms with
// the ease hold, then -180 at 1101: the same way round. Played, the body
// goes on turning clockwise through it, never back.
func TestTheSpinsWrapDoesNotUnwind(t *testing.T) {
	a := playClip(Combo, 1094)
	last := a.Pose()
	for ms := 1095; ms <= 1106; ms++ {
		a.Advance(readyStanding, 0.001)
		p := a.Pose()
		for _, j := range []struct {
			name     string
			was, now float64
		}{{"HipTwist", last.HipTwist, p.HipTwist}, {"Twist", last.Twist, p.Twist}} {
			step := wrapped(turnDeg(j.now - j.was))
			if step < -1e-6 || step > 3 {
				t.Errorf("%d ms: %s turned %v° in a ms, want a small clockwise turn", ms, j.name, step)
			}
		}
		last = p
	}
}

// Blends over the wrap stay the same way round: a dodge roll taking the
// spin over at 1090 ms, and a late click blending into the combo at
// 1050 ms, both run through 1101 with no jump in the joints themselves,
// which a blend mixes as numbers.
func TestBlendsOverTheWrapDoNotJump(t *testing.T) {
	roll := playClip(Combo, 1090)
	roll.Tuck()
	roll.Advance(Input{Ground: true, Ready: true, Roll: 0.05}, 0.001) // the roll is under way
	late := playClip(ComboBroken, 1050)
	late.Continue(Combo, 1.050, 0.1)
	for i := 0; i < 20; i++ { // to 1070 ms: the blend runs to 1150, over the wrap
		late.Advance(readyStanding, 0.001)
	}
	for name, a := range map[string]*Animator{"roll": roll, "late click": late} {
		in := readyStanding
		if name == "roll" {
			in.Roll = 0.05
		}
		last := a.Pose()
		for ms := 0; ms < 40; ms++ {
			a.Advance(in, 0.001)
			p := a.Pose()
			for _, j := range []struct {
				name     string
				was, now float64
			}{{"HipTwist", last.HipTwist, p.HipTwist}, {"Twist", last.Twist, p.Twist}} {
				if step := math.Abs(turnDeg(j.now - j.was)); step > 8 {
					t.Errorf("%s, %d ms on: %s jumped %v° in a ms", name, ms, j.name, step)
				}
			}
			last = p
		}
	}
}

// A chain of three (-then a,b): Chain puts each next after the last, and
// watching it shows each clip in its turn, from start to the end of the
// last one's first part.
func TestAChainOfThreePlaysEachInTurn(t *testing.T) {
	m := Motions["slash"].Chain(Motions["combo"], 0.08).Chain(Motions["slam"], 0.08)
	parts := m.Parts()
	if len(parts) != 3 || parts[1].Act != Combo || parts[2].Act != Slam || parts[2].Next != nil {
		t.Fatalf("%d parts", len(parts))
	}
	var a Animator
	seen := map[*Action]bool{}
	var order []string
	a.Watch(m, 60, 0, func(i int, p Pose) {
		if act, _, _, _ := a.Acting(); act != nil && !seen[act] {
			seen[act] = true
			order = append(order, act.Name)
		}
	})
	if len(order) != 3 || order[0] != "slash" || order[1] != "combo" || order[2] != "slam" {
		t.Errorf("watched %v", order)
	}
	if got, want := m.Period(), Slash.Length()+Combo.Length()+Slam.Length()+ActionRest; math.Abs(got-want) > 1e-9 {
		t.Errorf("a playing takes %v s, want %v", got, want)
	}
}
