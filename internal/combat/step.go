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
// it. A Step for a preview of the whole combo (TrackStep) has one part for
// each of its steps. The zero Step moves nothing.
type Step struct {
	parts [fluidity.Steps]stepPart
	n     int
	curve [4]float64 // a cubic Bézier, as fluidity.Step.Curve
	yaw   float64
	at    float64 // seconds on the blow's clock
	on    bool
	hop   float64 // blocks up, not taken yet (Hop, #480)
}

// stepPart is one step's distance and time.
type stepPart struct {
	dist       float64 // blocks
	start, end float64 // seconds on the blow's clock
}

// StepFor gives the step of a blow that starts now: act is the blow's
// clip, basic says it is the basic attack and step its combo step, at is
// how far the clip's clock is at the step's start, in seconds (0 but for a
// later step of the combo), and yaw the way the blow faces. Slash down
// and slash up step from step.slash_start_ms of their step, the finisher
// from finisher_start_ms, the slam from slam_start_ms, each to its hit. A
// step that starts late (a click after the split, #243) steps only the
// rest of its way. Any other blow, and a distance of 0, steps nothing.
func StepFor(f *fluidity.Fluidity, act *pose.Action, basic bool, step int, at, yaw float64) Step {
	if act == nil || act.Loop || act.NoHit {
		return Step{}
	}
	s := Step{curve: f.Step.Curve, yaw: yaw, at: at}
	switch {
	case basic:
		s.parts[0] = comboPart(f, step)
	case act == pose.Slam:
		s.parts[0] = stepPart{dist: f.Step.SlamBlocks, start: f.Step.SlamStartMS / 1000, end: act.HitTime()}
	}
	s.n = 1
	s.on = s.parts[0].dist > 0 && at < s.parts[0].end
	return s
}

// MoveStep gives the step of a dash (#371, S4: Shield Charge, Leap
// Back) that starts now: m's blocks at an even speed over its seconds,
// the way yaw faces, or the other way for a dash back. It moves through
// physics.Input.Push in the fixed ticks, as a blow's forward step, so it
// stops at walls and at a drop the same way and is the same in every
// game and on the server.
func MoveStep(m *Move, yaw float64) Step {
	if m == nil || !(m.Blocks > 0 || m.Up > 0) || !(m.Seconds > 0) {
		return Step{}
	}
	if m.Back {
		yaw += math.Pi
	}
	s := Step{curve: [4]float64{0, 0, 1, 1}, yaw: yaw, n: 1, on: true, hop: m.Up}
	s.parts[0] = stepPart{dist: m.Blocks, end: m.Seconds}
	return s
}

// TrackStep gives the steps of a whole clip of the combo, played from its
// start as the playground does (#243): each step of the combo it holds, or
// the clip's own step as StepFor gives it.
func TrackStep(f *fluidity.Fluidity, act *pose.Action, yaw float64) Step {
	steps := 0
	switch act {
	case pose.Combo:
		steps = fluidity.Steps
	case pose.ComboBroken:
		steps = StepFinisher
	default:
		return StepFor(f, act, act == pose.Slash, StepSlash, 0, yaw)
	}
	s := Step{curve: f.Step.Curve, yaw: yaw, n: steps}
	for i := 0; i < steps; i++ {
		s.parts[i] = comboPart(f, i)
		s.on = s.on || s.parts[i].dist > 0
	}
	return s
}

// comboPart is a step of the combo's distance and time, on its clock.
func comboPart(f *fluidity.Fluidity, step int) stepPart {
	hit := f.StepHitMS(step) / 1000
	switch step {
	case StepSlash:
		return stepPart{dist: f.Step.SlashBlocks, start: f.Step.SlashStartMS / 1000, end: hit}
	case StepSlashBack:
		return stepPart{dist: f.Step.SlashBackBlocks, start: (f.StepStartMS(step) + f.Step.SlashStartMS) / 1000, end: hit}
	}
	return stepPart{dist: f.Step.FinisherBlocks, start: f.Step.FinisherStartMS / 1000, end: hit}
}

// On says the step has some way still to go.
func (s *Step) On() bool { return s.on }

// Stop ends the step where it is: a roll that cancels the blow, leaving
// fighting mode or going down. The body does not slide back.
func (s *Step) Stop() { s.on = false }

// Hop gives how high the body leaves the ground, in blocks, once, at the
// start of a move that goes up (#480: Move.Up), for physics.Input.Hop.
// Any other tick and any other step gives 0.
func (s *Step) Hop() float64 {
	h := s.hop
	s.hop = 0
	if !s.on {
		return 0
	}
	return h
}

// Advance lets dt seconds of the blow go by and gives how far the body
// steps in that time, in blocks along x and z.
func (s *Step) Advance(dt float64) (dx, dz float64) {
	if !s.on || !(dt > 0) {
		return 0, 0
	}
	was := s.at
	s.at += dt
	d, last := 0.0, 0.0
	for i := 0; i < s.n; i++ {
		p := &s.parts[i]
		d += p.dist * (Bezier(s.curve, p.share(s.at)) - Bezier(s.curve, p.share(was)))
		last = math.Max(last, p.end)
	}
	if s.at >= last {
		s.on = false
	}
	sin, cos := math.Sincos(s.yaw)
	return d * cos, d * sin
}

// share gives how far through the step's time a moment is, from 0 to 1.
func (p *stepPart) share(t float64) float64 {
	if p.end <= p.start {
		if t >= p.start {
			return 1
		}
		return 0
	}
	return math.Max(0, math.Min(1, (t-p.start)/(p.end-p.start)))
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

// Scale makes the step's distance k times as long: Long Step (#322).
func (s *Step) Scale(k float64) {
	if !(k >= 0) {
		return
	}
	for i := range s.parts {
		s.parts[i].dist *= k
	}
	if s.parts[0].dist <= 0 {
		s.on = false
	}
}
