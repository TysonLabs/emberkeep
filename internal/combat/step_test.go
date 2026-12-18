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
		at    float64 // the step's start on the clip's clock
		hit   float64
	}{
		{"slash", pose.Slash, true, StepSlash, 0.5, 0.120, 0, 0.332},
		{"slash up", pose.Combo, true, StepSlashBack, 0.4, 0.620, 0.5, 0.832},
		{"finisher", pose.Combo, true, StepFinisher, 0.6, 1.310, 1.0, 1.410},
		{"slam", pose.Slam, false, StepSlash, 0.8, 0.150, 0, 0.362},
	} {
		t.Run(c.name, func(t *testing.T) {
			yaw := math.Pi / 3
			s := StepFor(f, c.act, c.basic, c.step, c.at, yaw)
			var x, z, mid float64
			hit := c.hit
			for at := c.at; at < c.act.Length(); {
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
	f := new(fluidity.Fluidity)
	*f = *fluidity.MustBuiltIn() // a copy: the built-in values are shared
	f.Step.SlashBlocks, f.Step.SlashBackBlocks, f.Step.SlamBlocks, f.Step.FinisherBlocks = 0, 0, 0, 0
	for _, s := range []Step{
		StepFor(f, pose.Slash, true, StepSlash, 0, 0),
		StepFor(f, pose.Combo, true, StepSlashBack, 0.5, 0),
		StepFor(f, pose.Combo, true, StepFinisher, 1, 0),
		StepFor(f, pose.Slam, false, StepSlash, 0, 0),
		StepFor(fluidity.MustBuiltIn(), nil, true, StepSlash, 0, 0),
		TrackStep(f, pose.Combo, 0),
		{},
	} {
		for i := 0; i < 60; i++ {
			if dx, dz := s.Advance(physics.Tick); dx != 0 || dz != 0 {
				t.Fatalf("stepped (%v, %v)", dx, dz)
			}
		}
	}
	s := StepFor(fluidity.MustBuiltIn(), pose.Slam, false, StepSlash, 0, 0)
	for i := 0; i < 12; i++ {
		s.Advance(physics.Tick)
	}
	s.Stop()
	if dx, dz := s.Advance(physics.Tick); dx != 0 || dz != 0 || s.On() {
		t.Errorf("a stopped step moved (%v, %v)", dx, dz)
	}
}

// A step of the combo that starts late (a click after the split, #243)
// steps only the rest of its way: from where its clock is to the hit.
// One past its hit steps nothing.
func TestALateStepStepsTheRestOfItsWay(t *testing.T) {
	f := fluidity.MustBuiltIn()
	step := func(at float64) float64 {
		s := StepFor(f, pose.Combo, true, StepSlashBack, at, 0)
		d := 0.0
		for i := 0; i < 120; i++ {
			dx, _ := s.Advance(physics.Tick)
			d += dx
		}
		return d
	}
	if d := step(0.5); math.Abs(d-0.4) > 1e-9 {
		t.Errorf("on time: stepped %v, want 0.4", d)
	}
	if d, want := step(0.7), 0.4*(1-Bezier(f.Step.Curve, (0.7-0.62)/(0.832-0.62))); math.Abs(d-want) > 1e-9 {
		t.Errorf("from 700 ms: stepped %v, want the rest of the way after 700 ms", d)
	}
	if d := step(0.9); d != 0 {
		t.Errorf("after the hit: stepped %v", d)
	}
}

// The playground's step of a whole clip of the combo (#243) is each of its
// steps in turn: 0.5, 0.4 and 0.6 blocks for the combo, the first two for
// the combo broken after hit 2.
func TestTheWholeCombosStep(t *testing.T) {
	f := fluidity.MustBuiltIn()
	for _, c := range []struct {
		act  *pose.Action
		want []float64 // the distance by each hit
	}{
		{pose.Combo, []float64{0.5, 0.9, 1.5}},
		{pose.ComboBroken, []float64{0.5, 0.9}},
		{pose.Slash, []float64{0.5}},
	} {
		s := TrackStep(f, c.act, 0)
		hits := []float64{0.332, 0.832, 1.410}
		d, at, next := 0.0, 0.0, 0
		for at < c.act.Length() && next < len(c.want) {
			dx, _ := s.Advance(physics.Tick)
			d += dx
			at += physics.Tick
			if at >= hits[next] {
				if math.Abs(d-c.want[next]) > 1e-9 {
					t.Errorf("%s by hit %d: stepped %v, want %v", c.act.Name, next+1, d, c.want[next])
				}
				next++
			}
		}
		if next != len(c.want) {
			t.Errorf("%s: %d hits passed", c.act.Name, next)
		}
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
