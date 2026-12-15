// Package combat holds the rules of fighting that need no window: what a
// weapon can do, which skill is aimed, when a click starts a blow, how
// long a skill waits before it can be used again, and the ground a blow
// covers.
//
// A weapon has one basic attack and a few skills. A skill is used in two
// steps: its key aims it, which shows on the ground what it will reach,
// and a click confirms it. A click with nothing aimed is the basic attack.
package combat

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Skill is one thing a weapon can do.
type Skill struct {
	Name string
	Note string       // one line for a tooltip: what it does
	Act  *pose.Action // how the body does it, and what it reaches
	Wait float64      // seconds after a use before the next; 0 for none
}

// Weapon is a weapon type: its basic attack and its skills, in the order
// of the keys that aim them.
type Weapon struct {
	Name   string
	Basic  Skill
	Skills []Skill
}

// SwordAndShield is the first weapon. It has one skill so far.
var SwordAndShield = &Weapon{
	Name:  "Sword and shield",
	Basic: Skill{Name: "Swing", Note: "A sweep of the sword in front of you.", Act: pose.Slash},
	Skills: []Skill{
		{Name: "Shield slam", Note: "Drive the shield into what stands in front of you.", Act: pose.Slam, Wait: 6},
	},
}

// Fighter is one player's fighting: the weapon, the skill that is aimed,
// and the waits that run. The zero Fighter has no weapon and does nothing.
type Fighter struct {
	weapon *Weapon
	aimed  int       // the skill that is aimed, from 1; 0 for none
	waits  []float64 // seconds left for each skill
}

// Hold gives the fighter a weapon. Nothing is aimed, and nothing waits.
func (f *Fighter) Hold(w *Weapon) {
	f.weapon, f.aimed, f.waits = w, 0, nil
	if w != nil {
		f.waits = make([]float64, len(w.Skills))
	}
}

// Weapon gives the weapon held, or nil.
func (f *Fighter) Weapon() *Weapon { return f.weapon }

// Advance lets time pass for the waits.
func (f *Fighter) Advance(dt float64) {
	if !(dt > 0) {
		return
	}
	for i := range f.waits {
		f.waits[i] = math.Max(0, f.waits[i]-dt)
	}
}

// Aim aims a skill, by its place from 1, and reports whether it is now
// aimed. A skill that waits is not aimed. Aiming the skill that is aimed
// already puts it away, and aiming another takes its place.
func (f *Fighter) Aim(n int) bool {
	if f.weapon == nil || n < 1 || n > len(f.weapon.Skills) {
		return false
	}
	if f.aimed == n {
		f.aimed = 0
		return false
	}
	if f.waits[n-1] > 0 {
		return false
	}
	f.aimed = n
	return true
}

// PutAway stops aiming.
func (f *Fighter) PutAway() { f.aimed = 0 }

// Aimed gives the skill that is aimed and its place from 1, or nil and 0.
func (f *Fighter) Aimed() (*Skill, int) {
	if f.weapon == nil || f.aimed == 0 {
		return nil, 0
	}
	return &f.weapon.Skills[f.aimed-1], f.aimed
}

// Click is a click of the attack button. It gives the skill to start now:
// the one that is aimed, or with none aimed the basic attack. free says
// whether the body can start a blow. If it cannot, nothing starts, and
// what is aimed stays aimed.
func (f *Fighter) Click(free bool) *Skill {
	if f.weapon == nil || !free {
		return nil
	}
	if f.aimed == 0 {
		return &f.weapon.Basic
	}
	n := f.aimed
	f.aimed = 0
	f.waits[n-1] = f.weapon.Skills[n-1].Wait
	return &f.weapon.Skills[n-1]
}

// Waiting gives how long a skill, by its place from 1, has still to wait,
// in seconds and as a share of its whole wait from 0 to 1.
func (f *Fighter) Waiting(n int) (left, share float64) {
	if f.weapon == nil || n < 1 || n > len(f.weapon.Skills) {
		return 0, 0
	}
	left = f.waits[n-1]
	if whole := f.weapon.Skills[n-1].Wait; whole > 0 {
		share = math.Min(1, left/whole)
	}
	return left, share
}

// Turn gives where a point is in the world's directions, for a body that
// faces yaw: forward and right are in the body's own. It is the other way
// round from what pose.Action.Hits takes. Yaw 0 faces +X, and a growing
// yaw turns towards +Z.
func Turn(yaw, forward, right float64) (dx, dz float64) {
	sin, cos := math.Sincos(yaw)
	return forward*cos - right*sin, forward*sin + right*cos
}

// Cover gives the ground a blow covers, as the squares of a grid whose
// middle is within reach. The body stands at x, z and faces yaw; reach is
// in blocks and arc is the angle to each side, in radians. A square has
// sides of step, and is given by the place of its lowest corner.
func Cover(x, z, yaw, reach, arc, step float64) [][2]float64 {
	if !(reach > 0) || !(arc > 0) || !(step > 0) || reach/step > 400 {
		return nil
	}
	shape := pose.Action{Arc: arc}
	sin, cos := math.Sincos(yaw)
	var out [][2]float64
	for cz := math.Floor((z-reach)/step) * step; cz <= z+reach; cz += step {
		for cx := math.Floor((x-reach)/step) * step; cx <= x+reach; cx += step {
			dx, dz := cx+step/2-x, cz+step/2-z
			if shape.Hits(reach, dx*cos+dz*sin, -dx*sin+dz*cos) {
				out = append(out, [2]float64{cx, cz})
			}
		}
	}
	return out
}
