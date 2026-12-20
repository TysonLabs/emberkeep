package physics

import (
	"math"
	"testing"
)

// The attack slow (#339): while an attack plays the body keeps a share of
// its speed, walking or sprinting, and gets all of it back the tick the
// attack ends.
func TestAnAttackSlowsTheWalkUntilItEnds(t *testing.T) {
	const share = 0.45
	for _, c := range []struct {
		name string
		in   Input
		full float64
	}{
		{"walk", Input{Forward: 1}, walkSpeed},
		{"sprint", Input{Forward: 1, Sprint: true}, sprintSpeed},
		{"sideways", Input{Right: 1}, walkSpeed},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := arena()
			p := Spawn(w, 64, 64)
			run(t, w, &p, c.in, 120)
			if got := math.Hypot(p.Vel[0], p.Vel[2]); !near(got, c.full) {
				t.Fatalf("before the attack: speed %v, want %v", got, c.full)
			}
			attacking := c.in
			attacking.AttackShare = share
			run(t, w, &p, attacking, 120)
			if got := math.Hypot(p.Vel[0], p.Vel[2]); !near(got, share*c.full) {
				t.Errorf("during the attack: speed %v, want %v", got, share*c.full)
			}
			// The tick the attack ends the body speeds up again at once.
			was := math.Hypot(p.Vel[0], p.Vel[2])
			p.Step(w, c.in)
			if got := math.Hypot(p.Vel[0], p.Vel[2]); !(got > was+0.5) {
				t.Errorf("the tick after the attack: speed %v, want it rising from %v", got, was)
			}
			run(t, w, &p, c.in, 120)
			if got := math.Hypot(p.Vel[0], p.Vel[2]); !near(got, c.full) {
				t.Errorf("after the attack: speed %v, want %v", got, c.full)
			}
		})
	}
}

// A dodge roll started during an attack rolls at full speed (#339): the
// slow does not reach it, even with the attack's share still in the input.
func TestADodgeRollDuringAnAttackIsNotSlowed(t *testing.T) {
	ticksOf := func(seconds float64) int { return int(math.Round(seconds / Tick)) }
	roll := func(share float64) (fastest, moved float64) {
		w := arena()
		p := Spawn(w, 64, 64)
		run(t, w, &p, Input{Forward: 1, AttackShare: share}, 60)
		from := p.Pos[0]
		p.Step(w, Input{Forward: 1, Roll: true, AttackShare: share})
		for i := 1; i < ticksOf(rollTime); i++ {
			p.Step(w, Input{Forward: 1, AttackShare: share})
			fastest = math.Max(fastest, p.Vel[0])
		}
		return fastest, p.Pos[0] - from
	}
	fast, far := roll(0)
	slowFast, slowFar := roll(0.45)
	if !(fast > sprintSpeed+2) {
		t.Fatalf("a roll's fastest speed is %v, want near %v", fast, rollSpeed)
	}
	if !near(slowFast, fast) || math.Abs(slowFar-far) > 0.6 {
		t.Errorf("a roll during an attack reached %v and went %v blocks; with no attack %v and %v", slowFast, slowFar, fast, far)
	}
}

// An attack can still be playing when the body enters deep water, but the
// attack slow applies only to walking, sprinting and steering in the air.
func TestAnAttackDoesNotSlowSwimming(t *testing.T) {
	swim := func(share float64) float64 {
		w := pool(12, 1)
		p := Player{Pos: [3]float64{45, ground + 5, 64}}
		run(t, w, &p, Input{Forward: 1, AttackShare: share}, 120)
		if !p.Swimming {
			t.Fatal("the body is not swimming")
		}
		return p.Vel[0]
	}
	full, attacking := swim(0), swim(0.45)
	if !near(attacking, full) {
		t.Errorf("swimming during an attack: speed %v, want the full swimming speed %v", attacking, full)
	}
}

// A share that is not a number, 0, or 1 or more is full speed; the same
// inputs give the same movement.
func TestAnAttackShareOutsideItsRangeIsFullSpeed(t *testing.T) {
	for _, share := range []float64{0, 1, 1.5, -0.3, math.NaN(), math.Inf(1)} {
		w := arena()
		p := Spawn(w, 64, 64)
		run(t, w, &p, Input{Forward: 1, AttackShare: share}, 120)
		if got := p.Vel[0]; !near(got, walkSpeed) {
			t.Errorf("share %v: speed %v, want %v", share, got, walkSpeed)
		}
	}
	w := arena()
	a, b := Spawn(w, 64, 64), Spawn(w, 64, 64)
	in := Input{Forward: 1, Right: 0.3, Yaw: 0.7, AttackShare: 0.45}
	run(t, w, &a, in, 90)
	run(t, w, &b, in, 90)
	if a.Pos != b.Pos || a.Vel != b.Vel {
		t.Errorf("the same inputs moved %v and %v", a.Pos, b.Pos)
	}
}
