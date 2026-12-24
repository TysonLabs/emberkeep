package pose

import "math"

// Each weapon's own rest and hold (#341, #342, #343). The Sword & Shield
// rests relaxed (#270): the blade hangs from the fist and the shield at
// the side, and a blow comes up into the Ready guard. The Bow, the Fire
// Staff and the Ember Censer each have clips of their own, read from
// data/animation like every clip (docs/animation.md), and so have the later
// weapons (weaponclips.go):
//
//   - <rest>-idle, a stance: how the third-person body carries the weapon
//     in Fighting Mode, in place of the hanging blade. It loops while the
//     body stands still, and holds its first key on foot.
//   - <rest>-run, a stance, when the weapon has one: how it is carried on
//     foot instead, blended in as the body starts to move.
//   - <rest>-ready, a stance: the weapon's own Ready, in place of the
//     sword's. Its first-person block is the viewmodel's hold of the
//     weapon, and in third person a blow comes up into it.
//
// A weapon with no clips of its own (or a data folder without them)
// carries it as the Sword & Shield does.

// The rests of the weapons that have their own (RestFor).
const (
	RestBow    Rest = "bow"
	RestStaff  Rest = "staff"
	RestCenser Rest = "censer"
)

// WeaponRests are the rests that have clips of their own.
var WeaponRests = []Rest{RestBow, RestStaff, RestCenser}

// clipOf gives a stance of the rest by its part ("idle", "run" or
// "ready"), or nil when it has none.
func (r Rest) clipOf(part string) *Action {
	if r == RestGuard || r == RestRelaxed {
		return nil
	}
	st := Stances[string(r)+"-"+part]
	if st == nil {
		st = Moves[string(r)+"-"+part] // a later weapon's (weaponclips.go)
	}
	if st == nil || !st.Loop || len(st.Keys) < 2 || !(st.Length() > 0) {
		return nil
	}
	return st
}

// Idle gives the rest's own idle stance, or nil.
func (r Rest) Idle() *Action { return r.clipOf("idle") }

// Run gives the rest's own run stance, or nil.
func (r Rest) Run() *Action { return r.clipOf("run") }

// Ready gives the rest's own Ready stance, or nil.
func (r Rest) Ready() *Action { return r.clipOf("ready") }

// carryOwn lays a weapon's own idle (and run) over the third-person pose,
// as far as carry, in place of the hanging blade and shield. It reports
// whether the weapon has one.
func (a *Animator) carryOwn(p *Pose, carry float64) bool {
	idle := a.resting.Idle()
	if idle == nil {
		return false
	}
	laid := *p
	lay(idle.Keys, math.Mod(a.clock, idle.Length()), &laid, idle.Full, false)
	if moving := ease(a.layerMove); moving > 0 {
		held := *p
		if run := a.resting.Run(); run != nil {
			lay(run.Keys, math.Mod(a.clock, run.Length()), &held, run.Full, false)
		} else {
			lay(idle.Keys, 0, &held, idle.Full, false)
		}
		mixToward(&laid, &held, moving)
	}
	mixToward(p, &laid, carry)
	return true
}

// Hold keeps the action going at a time of its own, in seconds from its
// start, until Let: the Bow's draw (#341) is held where the player's
// hold has brought it. The clip does not move on by itself while held.
// It says no with no action going or a time that is not a number.
func (a *Animator) Hold(at float64) bool {
	if a.act == nil || !(at >= 0) || math.IsInf(at, 0) {
		return false
	}
	a.holding, a.actAt = true, math.Min(at, a.act.Length())
	return true
}

// Let lets a held action (Hold) move on again from where it is.
func (a *Animator) Let() { a.holding = false }

// HeldFor is how many seconds the action going has been held (Hold) since
// it started. Its clock (Acting) stands still over them.
func (a *Animator) HeldFor() float64 { return a.heldFor }

// Holding says whether an action is held (Hold).
func (a *Animator) Holding() bool { return a.holding && a.act != nil }
