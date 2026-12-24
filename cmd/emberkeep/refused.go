package main

import (
	"math"
	"slices"
)

// A press of a skill that is still waiting is refused, and the player is
// shown so: the slot shakes and its countdown flashes white. Nothing is
// said, and nothing about the aim changes. See issue #83.
const (
	refuseShake = 0.2  // seconds the slot shakes
	refuseFlash = 0.15 // seconds the countdown is white
	refuseReach = 3    // how far the slot moves to each side, in design units
	refuseTimes = 2    // how many times it goes left and right
)

// refusal is a refused press being shown: the slot from 1, and how long
// ago it was pressed. Slot 0 is none.
type refusal struct {
	slot int
	age  float64
}

// tryAim aims a skill, by its place from 1, as its key or a click on its
// slot does. A skill that is waiting is not aimed, and the press is shown
// refused. Pressing the skill that is aimed puts it away, waiting or not.
func (g *game) tryAim(n int) {
	w, bar := g.fight.Weapon(), g.skillBar()
	if w == nil || n < 1 || n > len(w.Skills) || !slices.Contains(bar[:], n) {
		return // only a skill on the bar is aimed (#371)
	}
	if _, ok := g.fight.Pressing(n); ok {
		g.strikeBlow(n) // a second press needs no aim (#469)
		return
	}
	if _, aimed := g.fight.Aimed(); aimed != n {
		if left, _ := g.fight.Waiting(n); left > 0 {
			g.refused = refusal{slot: n}
			return
		}
	}
	if w.Skills[n-1].Self {
		// A self skill is not aimed: its key uses it at once (#371).
		g.fight.PutAway()
		if m := w.Skills[n-1].Move; m != nil && m.Back {
			g.leapCancels() // Leap Back cancels a blow before its hit, as a roll does (#371 S4)
		}
		g.strikeBlow(n)
		return
	}
	g.fight.Aim(n)
}

// pass lets a refusal's time pass. It ends when the shake does.
func (r *refusal) pass(dt float64) {
	if r.slot == 0 || !(dt > 0) {
		return
	}
	r.age += dt
	if r.age >= refuseShake {
		*r = refusal{}
	}
}

// shake gives how far slot n is moved to the side now, in design units.
func (r refusal) shake(n int) float32 {
	if r.slot != n || r.slot == 0 || r.age >= refuseShake {
		return 0
	}
	return float32(refuseReach * math.Sin(2*math.Pi*refuseTimes*r.age/refuseShake))
}

// flashing says whether slot n's countdown is white now.
func (r refusal) flashing(n int) bool {
	return r.slot == n && r.slot != 0 && r.age < refuseFlash
}
