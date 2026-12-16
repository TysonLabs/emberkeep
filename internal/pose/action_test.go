package pose

import (
	"math"
	"testing"
)

func TestEveryActionIsWellMade(t *testing.T) {
	if len(Actions) != 6 {
		t.Fatalf("%d actions", len(Actions))
	}
	for name, a := range Actions {
		if a.Name != name || !(a.WindUp > 0 && a.Strike > 0 && a.Recover > 0) || a.Hit < a.WindUp || a.Hit > a.WindUp+a.Strike {
			t.Errorf("%s: %+v", name, a)
		}
		if !a.Arms[Right] && !a.Arms[Left] {
			t.Errorf("%s uses neither arm", name)
		}
		// A hit has one shape: a sector with an arc, or a rectangle with a
		// width and no arc.
		shaped := (a.Arc > 0 && a.Arc <= math.Pi && a.Wide == 0) || (a.Wide > 0 && a.Arc == 0)
		if a.Reach > 0 && !(shaped && a.HitTime() > a.WindUp && a.HitTime() < a.WindUp+a.Strike) {
			t.Errorf("%s hits, with an arc of %v, a width of %v, at %v s", name, a.Arc, a.Wide, a.HitTime())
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
		phase, share := a.at(c.at)
		if phase != c.want || share < 0 || share >= 1 {
			t.Errorf("at %v s: %s, share %v; want %s", c.at, phase, share, c.want)
		}
	}
	// The pose is taken over smoothly: the movement's at the start, the
	// wind-up's key at the end of the wind-up, half way between the keys
	// in the strike, and the movement's again at the end.
	twist := JointNamed("Twist")
	wound, _ := a.Keys[1].Value(twist)
	struck, _ := a.Keys[2].Value(twist)
	at := func(t float64) float64 {
		p := Pose{Twist: 0.1}
		lay(a.Keys, t, &p, a.Full, false)
		return Joints[twist].Value(&p)
	}
	under := Joints[twist].FromInner(0.1)
	if math.Abs(at(0)-under) > 1e-9 || math.Abs(at(a.WindUp-1e-9)-wound) > 1e-4 || math.Abs(at(a.Length()-1e-9)-under) > 1e-4 {
		t.Errorf("the twist is %v, %v, %v; want %v, %v, %v", at(0), at(a.WindUp-1e-9), at(a.Length()-1e-9), under, wound, under)
	}
	if mid := at(a.WindUp + a.Strike/2); !(mid < wound && mid > struck) {
		t.Errorf("half way through the strike the twist is %v", mid)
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
	if Slash.Hits(0, 0.1, 0) || Slash.Hits(math.NaN(), 0.1, 0) || Block.Hits(5, 1, 0) || Slam.Hits(0, 0.1, 0) || Slam.Hits(math.NaN(), 0.1, 0) {
		t.Error("a hit with no reach reached something")
	}
}

// The reach of each blow, as issue #120 decided: in blocks from the middle
// of the body, with the arming sword (1.5 blocks) in hand.
func TestTheReachOfEachBlow(t *testing.T) {
	const sword = 1.5
	deg := func(d float64) float64 { return d * math.Pi / 180 }
	const e = 0.01
	for _, c := range []struct {
		act        *Action
		reach, arc float64 // arc in degrees to each side
	}{
		{Slash, 4.5, 65}, {Chop, 4.0, 25}, {Thrust, 5.0, 15},
	} {
		reach := c.act.ReachWith(sword)
		if math.Abs(reach-c.reach) > 1e-9 || math.Abs(c.act.Arc-deg(c.arc)) > 1e-9 || c.act.Wide != 0 {
			t.Errorf("%s reaches %v with an arc of %v and a width of %v", c.act.Name, reach, c.act.Arc, c.act.Wide)
			continue
		}
		// Straight ahead: just inside and just outside the reach.
		if !c.act.Hits(reach, c.reach-e, 0) || c.act.Hits(reach, c.reach+e, 0) {
			t.Errorf("%s: the edge of the reach is not at %v", c.act.Name, c.reach)
		}
		// At the side edges: just inside and just outside the arc, both
		// sides, a little short of the reach.
		for _, side := range []float64{1, -1} {
			in, out := deg(c.arc)-0.01, deg(c.arc)+0.01
			r := c.reach - 0.1
			if !c.act.Hits(reach, r*math.Cos(in), side*r*math.Sin(in)) || c.act.Hits(reach, r*math.Cos(out), side*r*math.Sin(out)) {
				t.Errorf("%s: the edge of the arc is not at %v degrees", c.act.Name, c.arc)
			}
		}
	}
	// The slam is a rectangle 6 long and 3 wide, and the sword adds
	// nothing.
	reach := Slam.ReachWith(sword)
	if reach != 6 || Slam.Wide != 3 || Slam.Armed || Slam.Arc != 0 {
		t.Fatalf("the slam reaches %v, %v wide, armed %v, arc %v", reach, Slam.Wide, Slam.Armed, Slam.Arc)
	}
	for name, c := range map[string]struct {
		forward, right float64
		want           bool
	}{
		"at the body's middle":           {0, 0, true},
		"just in front of the end":       {6 - e, 0, true},
		"just past the end":              {6 + e, 0, false},
		"just inside the right side":     {3, 1.5 - e, true},
		"just outside the right side":    {3, 1.5 + e, false},
		"just inside the left side":      {3, -1.5 + e, true},
		"just outside the left side":     {3, -1.5 - e, false},
		"in the far corner":              {6 - e, 1.5 - e, true},
		"just behind the body":           {-e, 0, false},
		"far to the side, close in":      {0.5, 2, false},
		"where the swing's arc would be": {4, 1.6, false},
	} {
		if got := Slam.Hits(reach, c.forward, c.right); got != c.want {
			t.Errorf("slam %s: %v", name, got)
		}
	}
	// A rectangle is a rectangle with any reach: it ends where the reach
	// does.
	if !Slam.Hits(2, 2, 1) || Slam.Hits(2, 2.1, 0) {
		t.Error("the slam's length does not follow its reach")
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
	if !(q.ArmOut[Right] > 0.5 && q.Twist > 0.5) { // drawn back and out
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
	want := 5 / (Chop.Length() + ActionRest)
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
