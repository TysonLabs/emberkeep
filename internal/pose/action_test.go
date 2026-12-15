package pose

import (
	"math"
	"testing"
)

func TestEveryActionIsWellMade(t *testing.T) {
	if len(Actions) != 5 {
		t.Fatalf("%d actions", len(Actions))
	}
	for name, a := range Actions {
		if a.Name != name || !(a.WindUp > 0 && a.Strike > 0 && a.Recover > 0) || a.HitAt < 0 || a.HitAt > 1 {
			t.Errorf("%s: %+v", name, a)
		}
		if !a.Arms[Right] && !a.Arms[Left] {
			t.Errorf("%s uses neither arm", name)
		}
		if a.Reach > 0 && !(a.Arc > 0 && a.Arc <= math.Pi && a.HitTime() > a.WindUp && a.HitTime() < a.WindUp+a.Strike) {
			t.Errorf("%s hits, with an arc of %v at %v s", name, a.Arc, a.HitTime())
		}
		if m, ok := Motions[name]; !ok || m.Act != a {
			t.Errorf("%s cannot be asked for as a movement", name)
		}
		// A wind-up is long enough to be seen coming.
		if a.Reach > 0 && a.WindUp < 0.15 {
			t.Errorf("%s winds up in %v s, too quick to see", name, a.WindUp)
		}
	}
}

func TestAnActionGoesThroughItsThreeParts(t *testing.T) {
	a := Slash
	for _, c := range []struct {
		at   float64
		want Phase
	}{{-1, Idle}, {0, WindUp}, {a.WindUp / 2, WindUp}, {a.WindUp, Striking}, {a.WindUp + a.Strike/2, Striking},
		{a.WindUp + a.Strike, Recovering}, {a.Length() - 0.001, Recovering}, {a.Length(), Idle}, {99, Idle}} {
		phase, share, _, w := a.at(c.at)
		if phase != c.want || share < 0 || share >= 1 || w < 0 || w > 1 {
			t.Errorf("at %v s: %s, share %v, weight %v; want %s", c.at, phase, share, w, c.want)
		}
	}
	// The pose is taken over smoothly: nothing at the start, all of it by
	// the end of the wind-up and through the strike, nothing at the end.
	_, _, _, start := a.at(0)
	_, _, g, full := a.at(a.WindUp - 1e-9)
	_, _, _, end := a.at(a.Length() - 1e-9)
	if start != 0 || full < 0.999 || end > 0.001 || g != a.Wound {
		t.Errorf("weights %v, %v, %v", start, full, end)
	}
	_, _, mid, _ := a.at(a.WindUp + a.Strike/2)
	if !(mid.Twist < a.Wound.Twist && mid.Twist > a.Struck.Twist) {
		t.Errorf("half way through the strike the twist is %v", mid.Twist)
	}
	if Striking.String() != "strike" || Idle.String() != "idle" {
		t.Error("the parts are named wrongly")
	}
}

func TestTheHitLandsOnce(t *testing.T) {
	a := Chop
	landed := 0
	was := 0.0
	for now := 0.01; now < a.Length()+0.1; now += 0.01 {
		if a.Lands(was, now) {
			landed++
			if now < a.HitTime() || was >= a.HitTime() {
				t.Errorf("the hit landed between %v and %v; it is due at %v", was, now, a.HitTime())
			}
		}
		was = now
	}
	if landed != 1 {
		t.Errorf("the hit landed %d times", landed)
	}
	if Block.Lands(0, 10) {
		t.Error("a block landed a hit")
	}
}

func TestWhatAHitReaches(t *testing.T) {
	reach := Slash.ReachWith(1.0)
	if reach != Slash.Reach+1 || Slash.ReachWith(0) != Slash.Reach || Slash.ReachWith(-3) != Slash.Reach || Block.ReachWith(2) != 0 {
		t.Fatalf("reach %v", reach)
	}
	for name, c := range map[string]struct {
		act            *Action
		forward, right float64
		want           bool
	}{
		"straight ahead, near":        {Slash, 1, 0, true},
		"straight ahead, too far":     {Slash, reach + 0.1, 0, false},
		"at the edge of the reach":    {Slash, reach, 0, true},
		"to the side, in a slash":     {Slash, 1, 1, true},
		"to the side, in a thrust":    {Thrust, 1, 1, false},
		"behind":                      {Slash, -1, 0, false},
		"to the left as to the right": {Slash, 1, -1, true},
	} {
		if got := c.act.Hits(reach, c.forward, c.right); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
	if Slash.Hits(0, 0.1, 0) || Slash.Hits(math.NaN(), 0.1, 0) || Block.Hits(5, 1, 0) {
		t.Error("a hit with no reach reached something")
	}
}

// The moments a sheet shows include the one the hit lands at.
func TestMomentsIncludeTheHit(t *testing.T) {
	for name, a := range Actions {
		for _, n := range []int{1, 2, 3, 8, 24} {
			m := a.Moments(n)
			if len(m) != n || m[0] != 0 {
				t.Fatalf("%s, %d moments: %v", name, n, m)
			}
			exact := false
			for i := range m {
				if i > 0 && !(m[i] > m[i-1]) {
					t.Errorf("%s, %d moments: not in order: %v", name, n, m)
				}
				if !(m[i] < a.Length()) {
					t.Errorf("%s, %d moments: %v is past the end", name, n, m[i])
				}
				exact = exact || m[i] == a.HitTime()
			}
			if a.Reach > 0 && n >= 3 && !exact {
				t.Errorf("%s, %d moments: none is at the hit: %v", name, n, m)
			}
		}
	}
	if Slash.Moments(0) != nil {
		t.Error("no moments asked for, some given")
	}
}

// An action takes the arms it names and leaves the legs walking.
func TestAnActionLaysOverTheMovement(t *testing.T) {
	walk := Input{Forward: 6, Ground: true}
	var plain, armed Animator
	for i := 0; i < 200; i++ {
		plain.Advance(walk, StrikeFrame)
		armed.Advance(walk, StrikeFrame)
	}
	if !armed.Start(Slash) || armed.Start(Chop) {
		t.Fatal("an action did not start, or a second started over it")
	}
	steps := int(Slash.WindUp/StrikeFrame) - 1
	for i := 0; i < steps; i++ {
		plain.Advance(walk, StrikeFrame)
		armed.Advance(walk, StrikeFrame)
	}
	p, q := plain.Pose(), armed.Pose()
	if q.Hip != p.Hip || q.Knee != p.Knee || q.Hips != p.Hips {
		t.Error("the action moved the legs")
	}
	if q.Arm[Left] != p.Arm[Left] || q.Elbow[Left] != p.Elbow[Left] {
		t.Error("a slash moved the left arm")
	}
	if !(q.ArmOut[Right] > 1 && q.Twist > 0.5) {
		t.Errorf("wound up, the right arm is out by %v and the twist is %v", q.ArmOut[Right], q.Twist)
	}
	if act, phase, _, since := armed.Acting(); act != Slash || phase != WindUp || since <= 0 {
		t.Errorf("acting: %v, %s, %v", act, phase, since)
	}
	// When it is over the body is back with the movement, and can act again.
	for i := 0; i < 200; i++ {
		plain.Advance(walk, StrikeFrame)
		armed.Advance(walk, StrikeFrame)
	}
	if act, phase, _, _ := armed.Acting(); act != nil || phase != Idle {
		t.Error("the action did not end")
	}
	if armed.Pose() != plain.Pose() {
		t.Error("after the action the pose is not the movement's")
	}
	if !armed.Start(Thrust) {
		t.Error("a new action did not start after the last ended")
	}
	var a Animator
	if a.Start(nil) || a.Start(&Action{Name: "empty"}) {
		t.Error("an action with no length started")
	}
}

// The window plays an action over and over, with a rest between.
func TestPlayBeginsAnActionAgainAfterARest(t *testing.T) {
	var a Animator
	m := Motions["chop"]
	begun, was := 0, false
	for i := 0; i < int(5/StrikeFrame); i++ {
		a.Play(m, float64(i)*StrikeFrame, StrikeFrame)
		_, phase, _, _ := a.Acting()
		if now := phase != Idle; now && !was {
			begun++
		} else if !now && was && a.rest != 0 {
			t.Fatal("the rest did not begin at nothing")
		}
		was = phase != Idle
	}
	want := 5 / (Chop.Length() + actionRest)
	if math.Abs(float64(begun)-want) > 1.01 {
		t.Errorf("in 5 s the chop began %d times, want about %.1f", begun, want)
	}
	// A movement with no action just moves.
	var b Animator
	b.Play(Motions["run"], 0, StrikeFrame)
	if act, _, _, _ := b.Acting(); act != nil {
		t.Error("a run began an action")
	}
}

// Struck for a picture, an action is at the moment its hit lands.
func TestStrikeAnActionAtItsHit(t *testing.T) {
	var a Animator
	a.Strike(Motions["thrust"])
	if _, phase, _, since := a.Acting(); phase != Striking || math.Abs(since-Thrust.HitTime()) > 1e-6 {
		t.Errorf("%s at %v s, want the hit at %v s", phase, since, Thrust.HitTime())
	}
	var b Animator
	b.Strike(Motions["block"])
	if _, phase, _, _ := b.Acting(); phase != Striking {
		t.Errorf("a block is struck in its %s", phase)
	}
}
