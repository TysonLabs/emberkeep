package pose

import (
	"math"
	"sync/atomic"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The relaxed rest of the open world (#270): in Build Mode and in
// Fighting Mode the third-person body stands with its arms down at its
// sides and breathes, and runs with the runner's arm swing of the stride.
// In Fighting Mode the hands hold the weapon and the shield, hanging
// naturally, and a blow comes up from there into the Ready stance it was
// made from (its first key), and goes back down after it (its last).
//
// It is drawn in third person only: the first-person pose (FirstPerson)
// keeps the Ready stance in Fighting Mode, as before. A body whose Input
// gives no Rest keeps the Ready guard too: the playground's previews of
// the clips, and every tool, show them as they were made.

// Rest is what the body rests in between blows in fighting mode (Ready),
// in third person.
type Rest string

const (
	// RestGuard holds the Ready guard, sword up and shield in front:
	// tools, and the clips' own previews.
	RestGuard Rest = ""
	// RestRelaxed is the open world's (#270): arms at the sides, the
	// weapon and the shield hanging, the Ready guard only for a blow. In
	// Build Mode too it is the breathing stand.
	RestRelaxed Rest = "relaxed"
)

// RestFor gives the rest a body holding a weapon takes, by the weapon's
// family id ("" for empty hands): the one place the game chooses the idle
// and the run of Fighting Mode. The Sword & Shield rests relaxed (#270);
// the Bow, the Fire Staff and the Ember Censer each rest in their own
// way (#341, #342, #343, weaponrest.go).
func RestFor(weapon string) Rest {
	switch weapon {
	case "bow":
		return RestBow
	case "fire_staff":
		return RestStaff
	case "ember_censer":
		return RestCenser
	}
	return restNamed(weapon) // a later weapon's, by its clips (weaponclips.go)
}

// Relaxed are the values of the relaxed rest, from the relaxed block of
// data/movement/fluidity.json (internal/fluidity gives them). Angles are
// in degrees and times in ms. With every value 0 the body stands still,
// as before #270, its weapon held as the stand holds it, and a blow snaps
// into the Ready guard.
type Relaxed struct {
	// BreathMS is how long one breath takes; 0 keeps the animator's own
	// breath clock (breathRate).
	BreathMS float64
	// A full breath lifts each shoulder by BreathShoulderDeg, tips the
	// chest back by BreathChestDeg, and opens the arms by BreathArmDeg;
	// the out-breath takes them as far the other way. The neck takes
	// the chest's tip back, so the head stays steady.
	BreathShoulderDeg, BreathChestDeg, BreathArmDeg float64
	// BladeDropDeg turns what the weapon hand holds down in the fist,
	// from the way the stand holds it: the blade hangs down and back.
	BladeDropDeg float64
	// BladeSteady is the share of the arm's swing the fist takes back, 0
	// to 1: at 1 the blade keeps its angle through the run, at 0 it turns
	// with the forearm.
	BladeSteady float64
	// WeaponOutDeg and ShieldOutDeg open the weapon arm and the shield
	// arm out from the side, so what they hold clears the leg.
	// ShieldTurnDeg turns the shield to face out from the body.
	WeaponOutDeg, ShieldOutDeg, ShieldTurnDeg float64
	// A blow comes up into the Ready guard over BlowInMS from its start.
	// After it ends the guard stays BlowHoldMS, so the next blow goes on
	// from it, and goes back down over BlowOutMS.
	BlowInMS, BlowOutMS, BlowHoldMS float64
}

var relaxedFrom atomic.Pointer[func() Relaxed]

// RelaxedFrom sets where every animator takes the relaxed rest's values
// from each frame: the game and the playground give internal/fluidity's,
// so a -data reload changes them at once. nil, as before it is called,
// gives every value 0.
func RelaxedFrom(f func() Relaxed) {
	if f == nil {
		relaxedFrom.Store(nil)
		return
	}
	relaxedFrom.Store(&f)
}

// RelaxedNow gives the relaxed rest's values in use.
func RelaxedNow() Relaxed {
	if f := relaxedFrom.Load(); f != nil {
		return (*f)()
	}
	return Relaxed{}
}

// relaxed says the body rests relaxed: the Sword & Shield's rest, or a
// weapon's own (weaponrest.go), which keep its breath and its guard.
func (a *Animator) relaxed() bool { return a.resting != RestGuard }

// breathStep is how far the relaxed rest's separate breath clock goes in
// dt seconds, in radians. Animator.breath keeps its original rate because
// Pose.Breath and first person are unchanged by the relaxed rest.
func (a *Animator) breathStep(dt float64) float64 {
	rate := breathRate
	if a.relaxed() && a.calm.BreathMS > 0 {
		rate = 1000 / a.calm.BreathMS
	}
	return rate * dt * 2 * math.Pi
}

// advanceGuard moves the third-person body of a relaxed rest into the
// Ready guard while a blow plays, and out of it after, over the relaxed
// block's times. The guard holds a while after a blow ends. A clip that
// does not hit (NoHit), such as Build Mode's swing (#280), is not a blow:
// it plays straight over the relaxed pose and brings no guard.
func (a *Animator) advanceGuard(dt float64) {
	v := a.calm
	target := 0.0
	switch {
	case a.act != nil && !a.act.NoHit && !a.Tucked():
		target, a.guardHold = 1, v.BlowHoldMS/1000
	case a.guardHold > 0:
		a.guardHold = math.Max(0, a.guardHold-dt)
		target = 1
	}
	length := v.BlowOutMS / 1000
	if target > a.guardW {
		length = v.BlowInMS / 1000
	}
	if step := dt / length; length > 0 && math.Abs(target-a.guardW) > step {
		a.guardW += math.Copysign(step, target-a.guardW)
	} else {
		a.guardW = target
	}
}

// guard is how far the third-person body shows the Ready stance, as a
// share of how far it is in fighting mode: all of it for the guard rest,
// and for a relaxed rest only around a blow. The first-person pose always
// shows all of it.
func (a *Animator) guard() float64 {
	if a.fp != nil || !a.relaxed() {
		return 1
	}
	return ease(a.guardW)
}

// guardIn is how far an action is laid over the relaxed pose of the
// third-person body, 0 to 1: as far as the body has come up into the
// Ready guard for it. 1 for the guard rest, in first person and for a
// clip that does not hit. A blow accepted during the Fighting Mode
// crossfade still rises over BlowInMS.
func (a *Animator) guardIn() float64 {
	if a.fp != nil || !a.relaxed() || (a.act != nil && a.act.NoHit) {
		return 1
	}
	return ease(a.guardW)
}

// GuardShown gives how far the third-person body shows the Ready guard,
// 0 to 1: for tools and tests.
func (a *Animator) GuardShown() float64 { return ease(a.readyW) * a.guard() }

// relax lays the relaxed rest over the pose of the movement, before the
// stance: the breathing while the body stands, and in fighting mode the
// way the hands carry the weapon and the shield. Third person only.
func (a *Animator) relax(p *Pose, tuck float64) {
	if a.fp != nil || !a.relaxed() {
		return
	}
	v := a.calm
	deg := math.Pi / 180
	armed := ease(a.armedW) // the mode switch crossfades over the stance's blend
	carry := armed * (1 - a.guard())
	free := (1 - ease(a.air)) * (1 - ease(a.swim)) * (1 - tuck)
	// The breath: still standing, on the ground, under no blow. It fades
	// out as the stride takes over, over the blending file's crossfade
	// from standing to walking, and as a blow brings the guard in.
	if b := (1 - ease(a.layerMove)) * free * (1 - armed*a.guard()) * (1 - a.actionShare()*a.guardIn()); b > 0 {
		in := (2*p.Breath - 1) * b // -1 out, 1 in
		for side := range p.ShoulderUp {
			p.ShoulderUp[side] += v.BreathShoulderDeg * deg * in
			p.ArmOut[side] += v.BreathArmDeg * deg * in
		}
		p.ChestLean -= v.BreathChestDeg * deg * in
		p.NeckNod += v.BreathChestDeg * deg * in
	}
	if carry <= 0 {
		return
	}
	if a.carryOwn(p, carry) {
		return // a weapon's own idle and run (#341)
	}
	p.ArmOut[Right] += v.WeaponOutDeg * deg * carry
	p.ArmOut[Left] += v.ShieldOutDeg * deg * carry
	p.GripTwist[Left] += v.ShieldTurnDeg * deg * carry
	// The weapon hangs: down in the fist, and steady through the swing,
	// the fist taking back BladeSteady of how far the arm has turned the
	// grip from where the stand holds it. The old auto-bend gives way to
	// the steady blade.
	rest := Pose{ArmOut: p.ArmOut, Elbow: [2]float64{restElbow, restElbow}}
	turned := wrapAngle(gripPitch(p) - gripPitch(&rest))
	p.Wrist += (-v.BladeDropDeg*deg - v.BladeSteady*turned) * carry
	p.AutoBendOff += (1 - p.AutoBendOff) * carry
}

// gripPitch is how far the weapon hand's grip is turned up (positive)
// from the body's own frame, about the body's right, in radians: before
// the turn of what it holds in the fist (Wrist, and the old auto-bend).
func gripPitch(p *Pose) float64 {
	q := *p
	q.Wrist, q.AutoBendOff = 0, 1
	var buf [BoneCount]rig.Turns
	s := q.Stance(buf[:0])
	m := rig.Identity
	for _, b := range [...]int{BoneTorso, BoneChest, BoneShoulderR, BoneUpperArmR, BoneForearmR, BoneHandR, BoneGripR} {
		for _, t := range s[b] {
			if t.Axis != rig.None && t.Angle != 0 {
				m = m.Then(rig.Turned(t))
			}
		}
	}
	// The grip's up, in the body's frame: forwards is +X and up +Y. A
	// Pitch turn of the grip turns it about +Z by its angle.
	up := m.Apply([3]float64{0, 1, 0})
	return math.Atan2(up[1], up[0]) - math.Pi/2
}

// EmptyHanded says a body in this pose holds nothing: one that rests
// relaxed, more out of fighting mode than in it (#270). The game knows
// its mode and hides what the hands hold by it; a tool that has only the
// pose asks this.
func (p *Pose) EmptyHanded() bool { return p.Relaxed && p.Armed < 0.5 }

// restElbow is the elbow's bend at rest in the stride.
const restElbow = 0.1
