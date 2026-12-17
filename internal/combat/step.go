package combat

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Step is the small forward step of a blow (#235): the body moves forward
// into the hit, from the step's start to the blow's hit, along the blow's
// yaw, by a distance that grows along a curve. It is added to normal
// movement in physics, in the fixed ticks, through the same collision as
// walking (physics.Input.Push), so the position a game reports includes
// it. The zero Step moves nothing.
type Step struct {
	dist       float64    // blocks
	start, end float64    // seconds from the blow's start
	curve      [4]float64 // a cubic Bézier, as fluidity.Step.Curve
	yaw        float64
	at         float64 // seconds since the blow began
	on         bool
}

// StepFor gives the step of a blow that starts now: act is the blow's
// clip, basic says it is the basic attack and step its combo step, and yaw
// the way the blow faces. The slash and slash-back step from
// step.slash_start_ms, the slam from slam_start_ms, each to its hit. Any
// other blow, and a distance of 0, steps nothing.
func StepFor(f *fluidity.Fluidity, act *pose.Action, basic bool, step int, yaw float64) Step {
	if act == nil || act.Loop || act.NoHit {
		return Step{}
	}
	s := Step{end: act.HitTime(), curve: f.Step.Curve, yaw: yaw}
	switch {
	case basic && step == StepSlashBack:
		s.dist, s.start = f.Step.SlashBackBlocks, f.Step.SlashStartMS/1000
	case basic:
		s.dist, s.start = f.Step.SlashBlocks, f.Step.SlashStartMS/1000
	case act == pose.Slam:
		s.dist, s.start = f.Step.SlamBlocks, f.Step.SlamStartMS/1000
	}
	s.on = s.dist > 0
	return s
}

// On says the step has some way still to go.
func (s *Step) On() bool { return s.on }

// Stop ends the step where it is: a roll that cancels the blow, leaving
// fighting mode or going down. The body does not slide back.
func (s *Step) Stop() { s.on = false }

// Advance lets dt seconds of the blow go by and gives how far the body
// steps in that time, in blocks along x and z.
func (s *Step) Advance(dt float64) (dx, dz float64) {
	if !s.on || !(dt > 0) {
		return 0, 0
	}
	was := s.share(s.at)
	s.at += dt
	now := s.share(s.at)
	if s.at >= s.end {
		s.on = false
	}
	d := s.dist * (Bezier(s.curve, now) - Bezier(s.curve, was))
	sin, cos := math.Sincos(s.yaw)
	return d * cos, d * sin
}

// share gives how far through the step's time a moment is, from 0 to 1.
func (s *Step) share(t float64) float64 {
	if s.end <= s.start {
		if t >= s.start {
			return 1
		}
		return 0
	}
	return math.Max(0, math.Min(1, (t-s.start)/(s.end-s.start)))
}

// Bezier gives a cubic Bézier curve from (0, 0) to (1, 1) with the handles
// (c[0], c[1]) and (c[2], c[3]), as CSS writes cubic-bezier, at x from 0
// to 1: the share of the distance at that share of the time. The handles'
// x are from 0 to 1, so x grows along the curve.
func Bezier(c [4]float64, x float64) float64 {
	switch {
	case x <= 0:
		return 0
	case x >= 1:
		return 1
	}
	at := func(t, p1, p2 float64) float64 {
		u := 1 - t
		return 3*u*u*t*p1 + 3*u*t*t*p2 + t*t*t
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 50; i++ { // x of the curve grows with t: halve to find t
		mid := (lo + hi) / 2
		if at(mid, c[0], c[2]) < x {
			lo = mid
		} else {
			hi = mid
		}
	}
	return at((lo+hi)/2, c[1], c[3])
}
