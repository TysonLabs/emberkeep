package main

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// A time gives the same pose however it is reached: from the start, after
// going past it and back, by stepping a frame at a time, or from a clip
// made afresh.
func TestATimeGivesTheSamePoseHoweverItIsReached(t *testing.T) {
	for _, name := range []string{"slash", "slam", "run", "jump", "roll", "stand"} {
		m := pose.Motions[name]
		for _, at := range []float64{0, 0.1, 0.332, 0.7, 1.37, 2.4} {
			fresh := poseAt(newClip(m, pose.Standard), at)

			c := newClip(m, pose.Standard)
			c.at(5) // past it: kept moments, then back
			if got := poseAt(c, at); got != fresh {
				t.Errorf("%s at %v s: going back gives another pose", name, at)
			}
			c.at(at + 0.5)
			if got := poseAt(c, at); got != fresh {
				t.Errorf("%s at %v s: going back a little gives another pose", name, at)
			}
		}
		// Stepping forward to a time, and back to it, is the same as going
		// straight there.
		c := newClip(m, pose.Standard)
		var on float64
		for range 30 {
			on = c.stepFrom(on, false)
		}
		forward := poseAt(c, on)
		back := on
		for range 10 {
			back = c.stepFrom(back, false)
		}
		for range 10 {
			back = c.stepFrom(back, true)
		}
		if math.Abs(back-on) > nearly {
			t.Fatalf("%s: ten frames on and ten back is %v, not %v", name, back, on)
		}
		if !samePose(poseAt(newClip(m, pose.Standard), back), forward) {
			t.Errorf("%s: stepping back gives another pose than stepping forward", name)
		}
	}
}

// The clip uses the game's animation: at the hit, the pose is the one the
// game's Strike gives, which a sheet shows.
func TestTheClipIsTheGamesAnimation(t *testing.T) {
	for _, act := range []*pose.Action{pose.Slash, pose.Slam, pose.Chop} {
		m := pose.Motions[act.Name]
		var a pose.Animator
		a.Body = pose.Standard
		a.Strike(m)
		c := newClip(m, pose.Standard)
		if poseAt(c, act.HitTime()) != a.Pose() {
			t.Errorf("%s: the clip's pose at the hit is not the game's", act.Name)
		}
		if on, _, _, since := actingAt(c, act.HitTime()); on != act || math.Abs(since-act.HitTime()) > 1e-9 {
			t.Errorf("%s: at the hit the clip is in %v at %v s", act.Name, on, since)
		}
	}
}

// An action plays again after its rest, from its start; the time line is
// in playings of whole ticks.
func TestAnActionPlaysAgainAfterItsRest(t *testing.T) {
	c := newClip(pose.Motions["slash"], pose.Standard)
	if p := c.length(); p < pose.Slash.Length()+pose.ActionRest || p > pose.Slash.Length()+pose.ActionRest+tick {
		t.Fatalf("one playing is %v s", p)
	}
	if on, _, _, _ := actingAt(c, pose.Slash.Length()+0.1); on != nil {
		t.Error("the body does not rest after the slash")
	}
	second := c.length() + pose.Slash.HitTime()
	if on, _, _, since := actingAt(c, second); on != pose.Slash || math.Abs(since-pose.Slash.HitTime()) > 1e-9 {
		t.Errorf("in the second playing the hit is at %v s of %v", since, on)
	}
	if start, into := c.cycle(second); math.Abs(start-c.length()) > 1e-9 || math.Abs(into-pose.Slash.HitTime()) > 1e-9 {
		t.Errorf("the second playing starts at %v, the hit %v into it", start, into)
	}
	// A run does not start again.
	run := newClip(pose.Motions["run"], pose.Standard)
	if run.period != 0 {
		t.Error("a run has a period")
	}
	if start, into := run.cycle(7); start != 0 || into != 7 {
		t.Errorf("7 s into a run is %v into a playing from %v", into, start)
	}
}

// A long hit-stop from an accepted -data effects file can leave a built-in
// action running at the nominal repeat boundary. The boundary must not cut
// it short; Start has always refused while an action is still running.
func TestARepeatDoesNotStopAnActionStillInProgress(t *testing.T) {
	c := newClip(pose.Motions["slash"], pose.Standard)
	mo := moment{anim: pose.Animator{Body: pose.Standard}}
	if !mo.anim.Start(pose.Slash) {
		t.Fatal("the slash does not start")
	}
	mo.anim.Advance(pose.Input{Ground: true}, 0.1)
	mo.anim.Advance(pose.Input{Ground: true}, 0.1)
	c.step(&mo, c.period, 0)
	if act, _, _, since := mo.anim.Acting(); act != pose.Slash || math.Abs(since-0.2) > nearly {
		t.Errorf("the repeat boundary restarted %v at %v; want the running slash at 0.2", act, since)
	}
}

func TestAStanceCycleKeepsItsExactMillisecondLength(t *testing.T) {
	was := pose.Ready.State()
	t.Cleanup(func() { pose.Ready.SetState(was) })
	if err := pose.Ready.EndAt(1.803); err != nil {
		t.Fatal(err)
	}
	c := newClip(pose.Motions["ready"], pose.Standard)
	if got := c.length(); got != 1.803 {
		t.Fatalf("the 1803 ms stance has a %v s time-line cycle", got)
	}
	start, into := c.cycle(1.805)
	if math.Abs(start-1.803) > nearly || math.Abs(into-0.002) > nearly {
		t.Errorf("at 1805 ms the editor is in the loop from %v, at %v; want 1803 and 2 ms", start, into)
	}
}

// Stepping reaches each mark exactly, and the marks are the parts of the
// action. HIT shows on one frame only.
func TestSteppingReachesTheHitExactly(t *testing.T) {
	c := newClip(pose.Motions["slash"], pose.Standard)
	// The parts of the action, then every key of the clip and of its
	// first-person block, each once, in no set order.
	want := []float64{0, pose.Slash.WindUp, pose.Slash.HitTime(), pose.Slash.WindUp + pose.Slash.Strike, pose.Slash.Length()}
	for _, k := range slices.Concat(pose.Slash.Keys, pose.Slash.FP) {
		if !slices.ContainsFunc(want, func(m float64) bool { return math.Abs(m-k.At) < nearly }) {
			want = append(want, k.At)
		}
	}
	got := c.marks()
	if len(got) != len(want) {
		t.Fatalf("the marks are %v", got)
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("mark %d is %v, want %v", i, got[i], want[i])
		}
	}
	var at float64
	hits, reached := 0, false
	for range 60 {
		at = c.stepFrom(at, false)
		if at > c.length() {
			break
		}
		if at == pose.Slash.HitTime() {
			reached = true
		}
		if _, hit := c.phaseAt(at); hit {
			hits++
		}
	}
	if !reached {
		t.Error("stepping a frame at a time does not stop at the hit")
	}
	if hits != 1 {
		t.Errorf("HIT shows on %d frames", hits)
	}
	if phase, hit := c.phaseAt(pose.Slash.HitTime()); phase != "strike" || !hit {
		t.Errorf("at the hit: %q, HIT %v", phase, hit)
	}
	if phase, _ := c.phaseAt(pose.Slash.Length() + 0.2); phase != "rest" {
		t.Errorf("after the slash: %q", phase)
	}
	// The next mark after the end of a playing is the start of the next;
	// the mark before the start is the start.
	if n := c.nextMark(pose.Slash.Length()+0.1, false); math.Abs(n-c.length()) > 1e-9 {
		t.Errorf("after the end the next mark is %v, want %v", n, c.length())
	}
	if b := c.nextMark(0, true); b != 0 {
		t.Errorf("before the start the mark is %v", b)
	}
	if b := c.nextMark(c.length()+0.01, true); math.Abs(b-c.length()) > 1e-9 {
		t.Errorf("just into the second playing the mark before is %v", b)
	}
	// Stepping back from the frame after the hit stops on it.
	after := c.stepFrom(pose.Slash.HitTime(), false)
	if b := c.stepFrom(after, true); b != pose.Slash.HitTime() {
		t.Errorf("a frame back from %v, the frame after the hit, is %v", after, b)
	}
}

// A mark exactly one nominal frame away is still a stop. Floating-point
// addition otherwise leaves some real action marks a hair to either side
// of the frame boundary and stepping skips them.
func TestSteppingStopsAtEveryActionMark(t *testing.T) {
	for name, motion := range pose.Motions {
		if motion.Act == nil {
			continue
		}
		c := newClip(motion, pose.Standard)
		at := 0.0
		seen := map[float64]bool{0: true}
		for at <= motion.Act.Length()+stepTime {
			at = c.stepFrom(at, false)
			seen[at] = true
		}
		for _, mark := range c.marks() {
			if !seen[mark] {
				t.Errorf("%s: stepping forward skipped mark %v", name, mark)
			}
		}

		at = motion.Act.Length() + stepTime
		seen = map[float64]bool{}
		for at > 0 {
			at = c.stepFrom(at, true)
			seen[at] = true
		}
		for _, mark := range c.marks() {
			if !seen[mark] {
				t.Errorf("%s: stepping back skipped mark %v", name, mark)
			}
		}
	}
}

// Chop and thrust have an end-of-strike mark less than one frame after
// their hit. HIT belongs to the hit step, not that following marked step.
func TestHitIsOnOnlyOneSteppedFrame(t *testing.T) {
	for _, name := range []string{"chop", "thrust"} {
		c := newClip(pose.Motions[name], pose.Standard)
		at, hits := 0.0, 0
		for at <= c.m.Act.Length() {
			at = c.stepFrom(at, false)
			if _, hit := c.phaseAt(at); hit {
				hits++
			}
		}
		if hits != 1 {
			t.Errorf("%s: HIT shows on %d stepped frames", name, hits)
		}
	}
}

// The bar gives a time in its span, and never the start of the next
// playing.
func TestTheBarGivesATimeInItsSpan(t *testing.T) {
	for _, c := range []struct {
		x, want float64
	}{{10, 2}, {110, 3 - tick}, {60, 2.5}, {0, 2}, {500, 3 - tick}} {
		if got := barTime(2, 1, float32(c.x), 10, 100); math.Abs(got-c.want) > 1e-6 {
			t.Errorf("at x %v the bar gives %v, want %v", c.x, got, c.want)
		}
	}
}

// poseAt gives the pose a clip shows at a time.
func poseAt(c *clip, t float64) pose.Pose {
	a := c.at(t).anim
	return a.Pose()
}

// actingAt gives the action a clip is in at a time, as Acting does.
func actingAt(c *clip, t float64) (*pose.Action, pose.Phase, float64, float64) {
	a := c.at(t).anim
	return a.Acting()
}

// samePose reports whether two poses are the same to within a billionth
// of a radian or block in every joint: two times that differ only by
// rounding give poses that differ by no more.
func samePose(a, b pose.Pose) bool {
	var walk func(x, y reflect.Value) bool
	walk = func(x, y reflect.Value) bool {
		switch x.Kind() {
		case reflect.Float64:
			return math.Abs(x.Float()-y.Float()) <= 1e-9
		case reflect.Struct:
			for i := range x.NumField() {
				if !walk(x.Field(i), y.Field(i)) {
					return false
				}
			}
		case reflect.Array:
			for i := range x.Len() {
				if !walk(x.Index(i), y.Index(i)) {
					return false
				}
			}
		}
		return true
	}
	return walk(reflect.ValueOf(a), reflect.ValueOf(b))
}
