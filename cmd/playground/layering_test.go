package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// -base and -then make a movement of their own, named after its parts,
// and refuse what they cannot show.
func TestComposeMotion(t *testing.T) {
	t.Cleanup(func() {
		for n := range pose.Motions {
			if strings.Contains(n, " on ") || strings.Contains(n, " then ") {
				delete(pose.Motions, n)
				delete(composedOptions, n)
			}
		}
	})
	name, err := composeMotion(layerOptions{motion: "slash", base: "walk"})
	if err != nil || name != "slash on walk" {
		t.Fatalf("got %q, %v", name, err)
	}
	if m := pose.Motions[name]; m.Act != pose.Slash || m.Then.Forward != 3 || !m.Then.Ready {
		t.Errorf("slash on walk is %+v", m)
	}
	name, err = composeMotion(layerOptions{motion: "slash", base: "dodge", then: "chop", blendMS: 120, blend: true})
	if err != nil || name != "slash on dodge then chop in 120 ms" {
		t.Fatalf("got %q, %v", name, err)
	}
	m := pose.Motions[name]
	if !m.Through || m.Next == nil || m.Next.Act != pose.Chop || !m.Next.Through || m.Fade != 0.12 || !m.OwnFade {
		t.Errorf("the chain is %+v", m)
	}
	if name, err := composeMotion(layerOptions{motion: "run"}); err != nil || name != "run" {
		t.Errorf("with neither: %q, %v", name, err)
	}
	for _, c := range []struct {
		o    layerOptions
		want string
	}{
		{layerOptions{base: "walk"}, "go with -motion"},
		{layerOptions{motion: "slash", blend: true}, "goes with -then"},
		{layerOptions{motion: "slash", base: "ready"}, "-base ready"},
		{layerOptions{motion: "slash", base: "swim"}, "-base swim"},
		{layerOptions{motion: "walk", base: "run"}, "walk has no clip"},
		{layerOptions{motion: "slash", then: "wave"}, `no movement called "wave"`},
		{layerOptions{motion: "slash", then: "chop", blend: true, blendMS: 3000}, "from 0 to 2000"},
		{layerOptions{motion: "slash", then: "chop", effects: true}, "-effects"},
		{layerOptions{motion: "roll", then: "chop"}, "runs through once"},
	} {
		if _, err := composeMotion(c.o); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: got %v, want an error with %q", c.o, err, c.want)
		}
	}
}

// A composed movement is rebuilt after a -data reload. If a custom clip
// used by the composition was removed, the synthetic movement must go as
// well rather than retaining and playing its stale Action pointer.
func TestAComposedMotionDoesNotSurviveItsSource(t *testing.T) {
	a := pose.NewMove("temporary-move", 0.2)
	pose.Moves[a.Name] = a
	pose.Motions[a.Name] = pose.Motion{Lead: pose.Input{Ground: true}, Then: pose.Input{Ground: true}, Act: a}
	t.Cleanup(func() {
		delete(pose.Moves, a.Name)
		delete(pose.Motions, a.Name)
		for name := range composedOptions {
			delete(pose.Motions, name)
			delete(composedOptions, name)
		}
	})

	name, err := composeMotion(layerOptions{motion: a.Name, then: "slash"})
	if err != nil {
		t.Fatal(err)
	}
	delete(pose.Moves, a.Name)
	delete(pose.Motions, a.Name)
	refreshComposedMotions()
	if _, ok := pose.Motions[name]; ok {
		t.Errorf("%q remains after its source movement was removed", name)
	}
}

// The window's time line starts the next clip of a chain when the first
// ends, each playing.
func TestTheTimeLineStartsTheNextClip(t *testing.T) {
	m := pose.Motions["slash"].Chain(pose.Motions["chop"], -1)
	c := newClip(m, pose.Standard)
	acting := func(t float64) *pose.Action {
		mo := c.at(t)
		act, _, _, _ := mo.anim.Acting()
		return act
	}
	if act := acting(pose.Slash.Length() / 2); act != pose.Slash {
		t.Errorf("in the first part the action is %v", act)
	}
	if act := acting(pose.Slash.Length() - 0.0001); act != pose.Slash {
		t.Errorf("just before the first part ends the action is %v", act)
	}
	atEnd := c.at(pose.Slash.Length())
	if act, _, _, since := atEnd.anim.Acting(); act != pose.Chop || math.Abs(since) > nearly {
		t.Errorf("at the exact end of the first part the action is %v at %v, want the chop at its start", act, since)
	}
	if act := acting(pose.Slash.Length() + 0.1); act != pose.Chop {
		t.Errorf("after the first part the action is %v, want the chop", act)
	}
	again := c.length() + pose.Slash.Length() + 0.1
	if act := acting(again); act != pose.Chop {
		t.Errorf("in the second playing the action is %v, want the chop", act)
	}
}

// The foot marks sit on the ground under each ankle, turned with the
// figure, green while planted.
func TestTheFootMarks(t *testing.T) {
	who := &figure.Figure{X: 1, Z: 2, Yaw: math.Pi / 2}
	marks := footMarks(who, [2]pose.Foot{{Planted: true, At: [3]float64{0.1, 0.05, 0.2}, Slide: 0.002}, {At: [3]float64{0, 0.05, -0.2}}})
	// Turned a quarter: ahead (+x) goes to +z, right (+z) to -x.
	if d := math.Hypot(marks[0].at[0]-0.8, marks[0].at[2]-2.1); d > 1e-6 || marks[0].at[1] != 0 {
		t.Errorf("the right foot's mark is at %v", marks[0].at)
	}
	if marks[0].ink != plantedInk || marks[1].ink != freeInk {
		t.Error("the inks are wrong")
	}
	if marks[0].words != "R planted, slid 2.0" || marks[1].words != "L free, slid 0.0" {
		t.Errorf("%q %q", marks[0].words, marks[1].words)
	}
}

// -then takes a list (#243): -motion slash -then combo,slash plays the
// three in turn, each starting as the one before ends, over the blending
// file's crossfades or -blend's.
func TestThenTakesAList(t *testing.T) {
	name, err := composeMotion(layerOptions{motion: "slash", then: "combo, slash", blendMS: 80, blend: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { delete(pose.Motions, name); delete(composedOptions, name) })
	m := pose.Motions[name]
	parts := m.Parts()
	if len(parts) != 3 || parts[0].Act != pose.Slash || parts[1].Act != pose.Combo || parts[2].Act != pose.Slash || !m.OwnFade || m.Fade != 0.08 {
		t.Fatalf("%s is %d parts, %+v", name, len(parts), m)
	}
	if name != "slash then combo then slash in 80 ms" {
		t.Errorf("named %q", name)
	}
	starts := m.PartStarts()
	if want := []float64{0, pose.Slash.Length(), pose.Slash.Length() + pose.Combo.Length()}; !slices.EqualFunc(starts, want, func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }) {
		t.Errorf("the parts start at %v, want %v", starts, want)
	}
	// Played, each part's clip is going in its turn.
	var a pose.Animator
	a.Start(m.Act) // as the playground does at the start of a playing
	clock, next := 0.0, 0
	checks := []float64{0.3, starts[1] + 1.2, starts[2] + 0.3}
	for next < len(checks) {
		a.Play(m, clock, 0.001)
		clock += 0.001
		if clock >= checks[next] {
			if act, _, _, _ := a.Acting(); act != parts[next].Act {
				t.Errorf("at %v s the body does %v, want %s", clock, act, parts[next].Act.Name)
			}
			next++
		}
	}
	for _, bad := range []string{"slash,nothing", "slash,", strings.Repeat("slash,", maxThen) + "slash"} {
		if _, err := composeMotion(layerOptions{motion: "slash", then: bad}); err == nil {
			t.Errorf("-then %q was taken", bad)
		}
	}
}
