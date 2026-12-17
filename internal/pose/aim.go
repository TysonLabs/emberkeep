package pose

import (
	"math"
	"sync/atomic"
)

// The upper body aims apart from the legs (#235, section 4): in fighting
// mode in third person the hips and legs face the way the body moves,
// and the chest and torso turn toward the aim, the neck and head a
// little more. It is drawn in third person only: the first-person pose
// is as it was before.

// AimLimits are the values of the aim twist, from the aim block of
// data/movement/fluidity.json (internal/fluidity gives them). Angles are
// yaw from the hips' facing, in degrees. With ChestDeg and NeckDeg both 0
// the twist is off, and so are the hips' turn toward the aim standing
// still and a blow's turn to face it: the body moves as it did before.
type AimLimits struct {
	ChestDeg, NeckDeg float64 // the chest's most, and the neck's on top of it
	// Standing still the hips turn toward an aim more than StandStartDeg
	// from them, at up to HipDegS, and stop within StandStopDeg.
	StandStartDeg, StandStopDeg, HipDegS float64
	// The upper body turns toward the aim at up to UpperDegS, smoothed
	// over UpperSmoothMS.
	UpperDegS, UpperSmoothMS float64
	// BlowTurnMS is how long the body takes to face the aim when a blow
	// starts more than blowTurnFrom off it.
	BlowTurnMS float64
}

// On says the aim twist is on.
func (l AimLimits) On() bool { return l.ChestDeg+l.NeckDeg > 0 }

// blowTurnFrom is how far off the aim a blow must start for the body to
// turn to face it, in radians: 20°, as the spec gives it.
const blowTurnFrom = 20 * math.Pi / 180

var aimFrom atomic.Pointer[func() AimLimits]

// AimFrom sets where every animator takes the aim twist's values from
// each frame: the game and the playground give internal/fluidity's. nil,
// as before it is called, turns the twist off.
func AimFrom(f func() AimLimits) {
	if f == nil {
		aimFrom.Store(nil)
		return
	}
	aimFrom.Store(&f)
}

// AimNow gives the aim twist's values in use.
func AimNow() AimLimits {
	if f := aimFrom.Load(); f != nil {
		return (*f)()
	}
	return AimLimits{}
}

// wrapAngle gives an angle from -π to π.
func wrapAngle(a float64) float64 { return math.Remainder(a, 2*math.Pi) }

// twistTarget is the upper body's twist toward an aim rel radians to the
// right of the hips, within the limits: past them it holds at the limit
// on the side it is already turned to, so an aim that swings behind the
// body does not flip it to the other side.
func twistTarget(rel, now float64, l AimLimits) float64 {
	most := (l.ChestDeg + l.NeckDeg) * math.Pi / 180
	rel = wrapAngle(rel)
	if math.Abs(rel) <= most {
		return rel
	}
	side := math.Copysign(1, rel)
	if now != 0 && math.Signbit(now) != math.Signbit(rel) {
		side = math.Copysign(1, now)
	}
	return side * most
}

// aimState is what the animator carries for the aim twist.
type aimState struct {
	limited float64 // the twist after the rate limit, radians
	twist   float64 // after the smoothing: the twist drawn
}

// advanceAim moves the twist on by dt seconds toward the aim.
func (a *Animator) advanceAim(in Input, l AimLimits, dt float64) {
	s := &a.aim
	target := 0.0
	if in.Aiming && l.On() && finite(in.Aim) {
		target = twistTarget(in.Aim, s.limited, l)
	}
	s.limited = stepToward(s.limited, target, l.UpperDegS*math.Pi/180*dt)
	if l.UpperSmoothMS > 0 {
		s.twist = toward(s.twist, s.limited, 1000/l.UpperSmoothMS, dt)
	} else {
		s.twist = s.limited
	}
}

// stepToward moves v toward a target by at most step.
func stepToward(v, target, step float64) float64 {
	if math.Abs(target-v) <= step {
		return target
	}
	return v + math.Copysign(step, target-v)
}

// splitTwist gives a twist as the chest's part, up to ChestDeg, and the
// neck's on top, up to NeckDeg.
func splitTwist(twist float64, l AimLimits) (chest, neck float64) {
	c := l.ChestDeg * math.Pi / 180
	n := l.NeckDeg * math.Pi / 180
	chest = clamp(twist, -c, c)
	neck = clamp(twist-chest, -n, n)
	return chest, neck
}

// aimTwist turns the upper body toward the aim: the torso by the chest's
// part, the neck by the rest. An action owns the upper body: the twist
// gives way to it. Third person only.
func (a *Animator) aimTwist(p *Pose) {
	if a.aim.twist == 0 {
		return
	}
	own := 1 - a.aimActionShare()
	chest, neck := splitTwist(a.aim.twist, a.aimLimits)
	p.Twist += chest * own
	p.NeckTwist += neck * own
}

// aimActionShare is how far an action owns the upper body: 1 while one
// plays, blending in and out over its crossfades, less as a dodge roll
// takes it over.
func (a *Animator) aimActionShare() float64 {
	share := 0.0
	switch {
	case a.act != nil:
		share = 1
		if a.fade.on && a.fade.from == nil && a.fade.length > 0 {
			share = ease(a.fade.since / a.fade.length)
		}
	case a.fade.on && a.fade.from != nil && a.fade.length > 0:
		share = 1 - ease(a.fade.since/a.fade.length)
	}
	return share * (1 - a.tuckShare())
}

// AimTwist gives the upper body's twist toward the aim now, in degrees to
// the right of the hips: the chest's part and the neck's. For tests and
// tools.
func (a *Animator) AimTwist() (chest, neck float64) {
	c, n := splitTwist(a.aim.twist, a.aimLimits)
	return c * 180 / math.Pi, n * 180 / math.Pi
}

// HipTurn turns the hips toward the aim while the body stands still in
// fighting mode, as the game's turn in place does with the feet planted:
// once the aim is more than StandStartDeg from the facing it turns, at up
// to HipDegS, until the aim is within StandStopDeg. turning is whether
// it was turning; it gives the new facing and whether it still turns.
// With the twist off it gives the facing as it is.
func HipTurn(facing, aim float64, turning bool, l AimLimits, dt float64) (float64, bool) {
	if !l.On() || !finite(facing, aim, dt) || dt <= 0 {
		return facing, false
	}
	rel := wrapAngle(aim - facing)
	if !turning && math.Abs(rel) > l.StandStartDeg*math.Pi/180 {
		turning = true
	}
	if !turning {
		return facing, false
	}
	stop := l.StandStopDeg * math.Pi / 180
	step := math.Min(math.Abs(rel)-stop, l.HipDegS*math.Pi/180*dt)
	if step > 0 {
		facing += math.Copysign(step, rel)
	}
	if math.Abs(wrapAngle(aim-facing)) <= stop+1e-9 {
		turning = false
	}
	return facing, turning
}

// BlowTurn is the body turning to face the aim as a blow starts: over
// BlowTurnMS, when the blow starts more than 20° off the aim.
type BlowTurn struct {
	from, by float64 // the facing it starts from, and the turn, radians
	at, ms   float64 // seconds since it started, and its length in ms
	on       bool
}

// StartBlowTurn starts the turn from a facing to an aim. It gives no turn
// when the aim is within 20° or the twist is off.
func StartBlowTurn(facing, aim float64, l AimLimits) BlowTurn {
	by := wrapAngle(aim - facing)
	if !l.On() || !finite(facing, aim) || math.Abs(by) <= blowTurnFrom {
		return BlowTurn{}
	}
	return BlowTurn{from: facing, by: by, ms: l.BlowTurnMS, on: true}
}

// Pass moves the turn on by dt seconds and gives the facing, and whether
// the turn still goes. A turn of 0 ms faces the aim at once.
func (b *BlowTurn) Pass(dt float64) (float64, bool) {
	if !b.on {
		return 0, false
	}
	b.at += dt
	share := 1.0
	if b.ms > 0 {
		share = clamp(b.at*1000/b.ms, 0, 1)
	}
	if share >= 1-1e-9 { // the frames' times add up a hair short
		share = 1
		b.on = false
	}
	return b.from + b.by*ease(share), b.on
}

// On says the turn goes.
func (b BlowTurn) On() bool { return b.on }
