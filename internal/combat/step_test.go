package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The forward step (#235) of each blow, ticked at 60 a second: nothing
// before its start, all its distance by its hit, more of it early than
// late (the curve eases out), and nothing after. It goes along the blow's
// yaw.
func TestEachBlowStepsItsDistanceIntoTheHit(t *testing.T) {
	f := fluidity.MustBuiltIn()
	for _, c := range []struct {
		name  string
		act   *pose.Action
		basic bool
		step  int
		dist  float64
		start float64
	}{
		{"slash", pose.Slash, true, StepSlash, 0.5, 0.120},
		{"slash-back", pose.SlashBack, true, StepSlashBack, 0.4, 0.120},
		{"slam", pose.Slam, false, StepSlash, 0.8, 0.150},
	} {
		t.Run(c.name, func(t *testing.T) {
			yaw := math.Pi / 3
			s := StepFor(f, c.act, c.basic, c.step, yaw)
			var x, z, mid float64
			hit := c.act.HitTime()
			for at := 0.0; at < c.act.Length(); {
				dx, dz := s.Advance(physics.Tick)
				at += physics.Tick
				x, z = x+dx, z+dz
				d := math.Hypot(x, z)
				switch {
				case at <= c.start-1e-9 && d != 0:
					t.Fatalf("%.3f s: stepped %v before the start", at, d)
				case at >= hit && math.Abs(d-c.dist) > 1e-9:
					t.Fatalf("%.3f s: stepped %v, want %v by the hit", at, d, c.dist)
				}
				if mid == 0 && at >= (c.start+hit)/2 {
					mid = d
				}
			}
			if math.Abs(math.Atan2(z, x)-yaw) > 1e-9 {
				t.Errorf("stepped towards %v, want the blow's yaw %v", math.Atan2(z, x), yaw)
			}
			if !(mid > c.dist/2) {
				t.Errorf("half way through its time it had stepped %v of %v: want more than half (ease out)", mid, c.dist)
			}
			if s.On() {
				t.Error("the step is still going after its hit")
			}
		})
	}
}

// A step of 0, the swing of other weapons' skills and a stopped step move
// nothing.
func TestAStepCanBeNothing(t *testing.T) {
	f := fluidity.MustBuiltIn()
	f.Step.SlashBlocks, f.Step.SlashBackBlocks, f.Step.SlamBlocks = 0, 0, 0
	for _, s := range []Step{
		StepFor(f, pose.Slash, true, StepSlash, 0),
		StepFor(f, pose.SlashBack, true, StepSlashBack, 0),
		StepFor(f, pose.Slam, false, StepSlash, 0),
		StepFor(fluidity.MustBuiltIn(), nil, true, StepSlash, 0),
		{},
	} {
		for i := 0; i < 60; i++ {
			if dx, dz := s.Advance(physics.Tick); dx != 0 || dz != 0 {
				t.Fatalf("stepped (%v, %v)", dx, dz)
			}
		}
	}
	s := StepFor(fluidity.MustBuiltIn(), pose.Slam, false, StepSlash, 0)
	for i := 0; i < 12; i++ {
		s.Advance(physics.Tick)
	}
	s.Stop()
	if dx, dz := s.Advance(physics.Tick); dx != 0 || dz != 0 || s.On() {
		t.Errorf("a stopped step moved (%v, %v)", dx, dz)
	}
}

func TestTheCurveRunsFromStartToEnd(t *testing.T) {
	c := [4]float64{0.4, 0.5, 0.7, 1}
	was := 0.0
	for x := 0.0; x <= 1; x += 0.01 {
		y := Bezier(c, x)
		if y < was-1e-12 {
			t.Fatalf("the curve falls at %v", x)
		}
		was = y
	}
	if Bezier(c, 0) != 0 || Bezier(c, 1) != 1 || math.Abs(Bezier([4]float64{0, 0, 1, 1}, 0.3)-0.3) > 1e-9 {
		t.Error("the ends, or the straight line, are wrong")
	}
}
