package pose

import (
	"math"
	"testing"
)

func TestEveryMotionCanBeStruckAndWatched(t *testing.T) {
	if len(MotionNames()) != len(Motions) || MotionNames()[0] != "back" {
		t.Fatalf("names %v", MotionNames())
	}
	for _, name := range MotionNames() {
		m := Motions[name]
		var a Animator
		a.Strike(m)
		for i, v := range each(a.Pose()) {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("%s: struck pose value %d is %v", name, i, v)
			}
		}
		var b Animator
		seen := 0
		var first, last Pose
		b.Watch(m, 8, 0.05, func(i int, p Pose) {
			if i != seen {
				t.Fatalf("%s: moment %d came as %d", name, seen, i)
			}
			if i == 0 {
				first = p
			}
			last = p
			seen++
		})
		if seen != 8 {
			t.Fatalf("%s: saw %d moments of 8", name, seen)
		}
		if m.Through && !(first.Tumble < 0.2 && last.Tumble > 2*math.Pi-0.2) {
			t.Errorf("%s: the roll went from %v to %v, want a whole turn across the moments", name, first.Tumble, last.Tumble)
		}
	}
}

// Watching a stride shows it moving: the moments are not all the same pose.
func TestWatchMovesOnBetweenMoments(t *testing.T) {
	var a Animator
	var hips []float64
	a.Watch(Motions["run"], 12, 0.04, func(i int, p Pose) { hips = append(hips, p.Hip[Right]) })
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, h := range hips {
		lo, hi = math.Min(lo, h), math.Max(hi, h)
	}
	if hi-lo < 0.5 {
		t.Errorf("over 12 moments of a run the right thigh moved %v, want a stride's worth", hi-lo)
	}
	// A zero or tiny step still moves on by one frame, not none.
	var b Animator
	var two []float64
	b.Watch(Motions["run"], 2, 0, func(i int, p Pose) { two = append(two, p.Hip[Right]) })
	if two[0] == two[1] {
		t.Error("with no time between moments, the pose did not move on at all")
	}
}

func TestWatchUsesTheExactTimeBetweenMoments(t *testing.T) {
	interval := StrikeFrame * 1.5
	var watched []Pose
	var a Animator
	a.Watch(Motions["run"], 2, interval, func(_ int, p Pose) {
		watched = append(watched, p)
	})

	var want Animator
	want.Settle(Motions["run"])
	want.Advance(Motions["run"].Then, StrikeFrame)
	want.Advance(Motions["run"].Then, interval-StrikeFrame)
	if watched[1] != want.Pose() {
		t.Error("the second moment was not exactly the requested interval after the first")
	}
}

// Strike gives the same pose every time: pictures made with it can be
// compared.
func TestStrikeIsTheSameEachTime(t *testing.T) {
	var a, b Animator
	a.Strike(Motions["sprint"])
	b.Strike(Motions["sprint"])
	if a.Pose() != b.Pose() {
		t.Error("two strikes of the same motion gave different poses")
	}
}
