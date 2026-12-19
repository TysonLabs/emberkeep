package pose

import (
	"math"
	"sync/atomic"
)

// Grounded movement (#235, section 5): the body leans into a change of
// speed, takes a combat-run posture in fighting mode, settles after the
// landing crouch and rises out of a dodge roll. All of it is pose only:
// it never changes where the body is, and the feet stay on the ground.
// It is drawn in third person only: the first-person pose (FirstPerson)
// and its bob (Gait) are as they were before.

// Leans are the values of grounded movement, from the locomotion block of
// data/movement/fluidity.json (internal/fluidity gives them). A value of 0
// turns its part off: every lean 0, and the two settle times 0, and the
// body moves as it did before #235.
type Leans struct {
	StartDeg float64 // forward, as the body speeds up ahead
	StopDeg  float64 // back, as it slows down
	SideDeg  float64 // to the side the speed changes toward: a strafe or a change of direction
	// The start and side leans build over BuildMS and ease back over
	// EaseMS once the speed stops changing; the stop lean takes StopMS and
	// StopSettleMS. Each is the time for the whole lean.
	BuildMS, EaseMS      float64
	StopMS, StopSettleMS float64
	// CombatRunDeg is the forward lean of a run in fighting mode. The
	// knees bend with it: combatKnees times as far, a placeholder until
	// design authors the posture.
	CombatRunDeg float64
	// LandSettleMS is how long the body takes to come up out of the
	// landing crouch from its deepest. 0 keeps the crouch's old slow fade.
	LandSettleMS float64
	// Out of a roll the knees are bent by RollKneeDeg and the body rises
	// over RollSettleMS.
	RollSettleMS, RollKneeDeg float64
}

// FullAccel is the change of speed that gives a whole lean, in blocks a
// second per second: the game's on starting a walk, the first 1/60 s tick
// closing 30% of the gap to 9 blocks a second (internal/physics; a test
// there checks it). A gentler change gives a smaller lean.
const FullAccel = 162.0

// combatKnees is how far the knees bend in the combat run, as a share of
// its lean: 4° of lean bends them 6°. A placeholder posture.
const combatKnees = 1.5

// guessedAccelRate smooths a change of speed the animator works out
// itself (another player's), per second. guessedFloor is the share of
// FullAccel it must pass to lean at all: their speed comes in steps, a
// report every 0.05 s, and the steps must not shake the body. With these,
// and the speed taken over trailWindow, a start leans them about a
// sixth as far as the player's own, and an even speed not at all.
const (
	guessedAccelRate = 12
	guessedFloor     = 0.1
)

// scriptTick is the length of the game's movement tick, internal/physics.Tick:
// a Script's speed closes its gap by the part's Grip once a tick.
const scriptTick = 1.0 / 60

var leansFrom atomic.Pointer[func() Leans]

// LeansFrom sets where every animator takes the values of grounded
// movement from each frame: the game and the playground give
// internal/fluidity's, so a -data reload changes them at once. nil, as
// before it is called, turns grounded movement off.
func LeansFrom(f func() Leans) {
	if f == nil {
		leansFrom.Store(nil)
		return
	}
	leansFrom.Store(&f)
}

// leansNow gives the values in use.
func leansNow() Leans {
	if f := leansFrom.Load(); f != nil {
		return (*f)()
	}
	return Leans{}
}

// leanChannel is one lean, as a share of its whole angle: 0 to 1, or -1
// to 1 for the side lean. It builds toward the strongest change of speed
// it has met, all the way, and then eases back to what the speed does
// now, so even a short change of speed shows its whole lean.
type leanChannel struct {
	v, goal  float64
	building bool
}

// approach moves v toward a target by at most step.
func approach(v, target, step float64) float64 {
	if math.Abs(target-v) <= step {
		return target
	}
	return v + math.Copysign(step, target-v)
}

// shareStep is how far a lean moves in dt seconds when the whole lean
// takes ms milliseconds: all of it when ms is 0.
func shareStep(dt, ms float64) float64 {
	if !(ms > 0) {
		return math.Inf(1)
	}
	return dt * 1000 / ms
}

// advance moves the lean on by dt seconds toward a demand: the change of
// speed now, as a share of FullAccel.
func (c *leanChannel) advance(d, build, ease, dt float64) {
	rising := d != 0 && (d*c.v < 0 || math.Abs(d) > math.Abs(c.v))
	if rising && (!c.building || d*c.goal < 0 || math.Abs(d) > math.Abs(c.goal)) {
		c.goal, c.building = d, true
	}
	if c.building {
		c.v = approach(c.v, c.goal, shareStep(dt, build))
		if c.v == c.goal {
			c.building = false
		}
		return
	}
	c.v = approach(c.v, d, shareStep(dt, ease))
}

// trailWindow is the time a speed the animator works out itself is
// taken over, in seconds: three of another player's reports
// (cmd/emberkeep), so their steps even out.
const trailWindow = 0.15

// trailLen is how many frames a trail keeps: enough for trailWindow at
// over 1000 frames a second.
const trailLen = 64

// trail is where the body has been over its last frames, in the world, by
// its speed: a ring of times and places.
type trail struct {
	clock float64
	place [2]float64
	at    [trailLen]float64
	pos   [trailLen][2]float64
	n     int // how many are kept
	head  int // where the next goes
}

// add moves the body on by a frame at a speed.
func (t *trail) add(vel [2]float64, dt float64) {
	t.clock += dt
	for i := range vel {
		t.place[i] += vel[i] * dt
	}
	t.at[t.head], t.pos[t.head] = t.clock, t.place
	t.head = (t.head + 1) % trailLen
	t.n = min(t.n+1, trailLen)
}

// speed gives the body's speed over the last trailWindow seconds, or over
// as much as is kept; false until two frames are.
func (t *trail) speed() ([2]float64, bool) {
	if t.n < 2 {
		return [2]float64{}, false
	}
	last := (t.head + trailLen - 1) % trailLen
	from := t.clock - trailWindow
	// Back from the newest, to the first kept at or before from.
	j := last
	for k := 1; k < t.n; k++ {
		i := (last - k + trailLen) % trailLen
		j = i
		if t.at[i] <= from {
			break
		}
	}
	at, pos := t.at[j], t.pos[j]
	if at < from {
		// Between it and the one after: where the body was at from.
		next := (j + 1) % trailLen
		if span := t.at[next] - at; span > 0 {
			share := (from - at) / span
			for i := range pos {
				pos[i] += (t.pos[next][i] - pos[i]) * share
			}
			at = from
		}
	}
	span := t.clock - at
	if !(span > 0) {
		return [2]float64{}, false
	}
	return [2]float64{(t.place[0] - pos[0]) / span, (t.place[1] - pos[1]) / span}, true
}

// groundState is what the animator carries for grounded movement.
type groundState struct {
	fwd, back, side leanChannel

	trail trail      // where the body has been, to work out its speed
	accel [2]float64 // the change of that speed, smoothed, in the world

	// The landing settle: shown is the crouch third person draws. It
	// follows the crouch while it deepens; from its deepest it comes up
	// over LandSettleMS (settleAt counts the time, from settleFrom), and
	// then stays up until the next landing.
	shown      float64
	settle     int // settleFollow, settleRising or settleDone
	settleFrom float64
	settleAt   float64

	// The roll's exit: rollOut is seconds since the last roll ended;
	// rolled says a roll has been.
	rollOut float64
	rolled  bool
}

const (
	settleFollow = iota
	settleRising
	settleDone
)

// advanceGrounded moves grounded movement on by dt seconds. crouchWas is
// the landing crouch before this frame, and landed says a landing began
// in it.
func (a *Animator) advanceGrounded(in Input, l Leans, crouchWas float64, landed bool, dt float64) {
	g := &a.grounded

	// The roll's exit.
	switch {
	case a.dodge > 0:
		g.rolled, g.rollOut = true, 0
	case g.rolled:
		g.rollOut += dt
	}

	// The acceleration over the ground, ahead and to the right.
	facing := in.Facing
	if !finite(facing) {
		facing = 0
	}
	sin, cos := math.Sincos(facing)
	vel := [2]float64{in.Forward*cos - in.Right*sin, in.Forward*sin + in.Right*cos}
	// Another player's speed comes in steps, one a report: the speed over
	// the last report's time is even when theirs is.
	if was, ok := g.trail.speed(); ok {
		g.trail.add(vel, dt)
		now, _ := g.trail.speed()
		for i := range now {
			g.accel[i] = toward(g.accel[i], (now[i]-was[i])/dt, guessedAccelRate, dt)
		}
	} else {
		g.trail.add(vel, dt)
	}
	ahead, aside := g.accel[0]*cos+g.accel[1]*sin, -g.accel[0]*sin+g.accel[1]*cos
	floor := guessedFloor
	if in.AccelKnown {
		ahead, aside, floor = in.Accel[0], in.Accel[1], 0
	}
	demand := func(v float64) float64 {
		s := clamp(math.Abs(v)/FullAccel, 0, 1)
		if s <= floor {
			return 0
		}
		return math.Copysign((s-floor)/(1-floor), v)
	}
	// Only on foot, and not in a roll or its exit: a roll's burst of speed
	// is the roll's own.
	settling := g.rolled && g.rollOut < l.RollSettleMS/1000
	if !in.Ground || in.Swim || a.dodge > 0 || settling {
		ahead, aside = 0, 0
	}
	f := demand(ahead)
	g.fwd.advance(math.Max(0, f), l.BuildMS, l.EaseMS, dt)
	g.back.advance(math.Max(0, -f), l.StopMS, l.StopSettleMS, dt)
	g.side.advance(demand(aside), l.BuildMS, l.EaseMS, dt)

	// The landing settle.
	if landed {
		g.settle = settleFollow
	}
	switch {
	case !(l.LandSettleMS > 0):
		g.shown, g.settle = a.crouch, settleFollow
	case g.settle == settleFollow:
		if a.crouch < crouchWas && crouchWas > 0 {
			g.settle, g.settleFrom, g.settleAt = settleRising, g.shown, 0
		} else {
			g.shown = a.crouch
		}
	}
	if g.settle == settleRising {
		g.settleAt += dt
		g.shown = g.settleFrom * (1 - ease(g.settleAt*1000/l.LandSettleMS))
		if g.settleAt*1000 >= l.LandSettleMS {
			g.shown, g.settle = 0, settleDone
		}
	}
	if g.settle == settleDone {
		g.shown = 0
	}
}

// actionShare is how far an action owns the upper body: 1 while one
// plays, blending in and out over its crossfades, and less as a dodge
// roll takes it over. The leans give way to it.
func (a *Animator) actionShare() float64 {
	share := 0.0
	switch {
	case a.act != nil:
		share = 1
		if a.fade.on && a.fade.from == nil && a.fade.length > 0 {
			share = ease(a.fade.since / a.fade.length) // from the stance or the movement
		}
	case a.fade.on && a.fade.from != nil && a.fade.length > 0:
		share = 1 - ease(a.fade.since/a.fade.length)
	}
	return share * (1 - a.tuckShare())
}

// combatRun is how far the body is in the combat run: in the Ready
// stance and on the move, on the ground. A relaxed rest (#270) runs with
// the stride's arms and takes it only in the guard of a blow.
func (a *Animator) combatRun() float64 {
	return ease(a.readyW) * a.guard() * ease(a.layerMove) * (1 - a.air) * (1 - a.swim)
}

// rollKnees is how far the knees bend for the roll's exit, in radians:
// they bend through the roll, under its tuck, and straighten over the
// settle after it.
func (a *Animator) rollKnees(l Leans) float64 {
	g := &a.grounded
	if !(l.RollSettleMS > 0) || !(l.RollKneeDeg > 0) || !g.rolled {
		return 0
	}
	k := l.RollKneeDeg * math.Pi / 180
	if a.dodge > 0 {
		return k * ease(a.dodge)
	}
	return k * (1 - ease(g.rollOut*1000/l.RollSettleMS))
}

// groundedLegs bends the legs for the combat run and the roll's exit,
// before the hips find the ground, so the feet stay on it. Third person
// only.
func (a *Animator) groundedLegs(l *limbs, v Leans) {
	knee := a.rollKnees(v) + combatKnees*v.CombatRunDeg*math.Pi/180*a.combatRun()
	if knee == 0 {
		return
	}
	// As the landing crouch does: the thighs come forward by half the
	// knee, so the feet stay under the body, and the torso tips a little.
	for side := range l.hip {
		l.hip[side] += 0.5 * knee
		l.knee[side] += knee
	}
	l.lean += 0.2 * a.rollKnees(v)
}

// groundedLean tips the upper body into the change of speed, and forward
// in the combat run. An action owns the upper body: the leans give way to
// it. Third person only.
func (a *Animator) groundedLean(p *Pose, v Leans) {
	g := &a.grounded
	own := (1 - a.actionShare()) * (1 - a.air) * (1 - a.swim)
	if own <= 0 {
		return
	}
	deg := math.Pi / 180
	fwd := (g.fwd.v*v.StartDeg - g.back.v*v.StopDeg + a.combatRun()*v.CombatRunDeg) * deg * own
	side := g.side.v * v.SideDeg * deg * own
	p.Lean += fwd
	p.Roll += side
	p.HeadPitch += 0.7 * fwd // the head stays level, as it does in the stride
}

// LeanNow gives the leans the body shows now, in degrees: forward
// (positive) or back, and to its right (positive) or left. For tests and
// tools; the combat run's lean is not in it.
func (a *Animator) LeanNow() (forward, right float64) {
	v := leansNow()
	g := &a.grounded
	return g.fwd.v*v.StartDeg - g.back.v*v.StopDeg, g.side.v * v.SideDeg
}
