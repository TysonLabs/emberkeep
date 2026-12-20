// Package impact is how a hit looks and feels: the body holds for a
// moment when a blow lands (hit-stop), the view shakes, pieces of the
// ground fly up, dust puffs, the ground flashes and marks, the shape of
// the blow shows on the ground, and the training dummy flashes and rocks.
//
// The game and the playground both draw hits with this package, so what
// the playground previews is what the game plays. Nothing here is sent
// over the network: each game makes its own from the hits it sees. See
// issues #73, #78, #87 and #131, and "Combat impact" in docs/ui.md.
package impact

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/flycam"
)

// Kind is how hard a hit lands.
type Kind int

const (
	Light    Kind = iota // the swing, on a target
	Heavy                // the shield slam, on a target
	Ground               // the shield slam, on the ground
	Stone                // the swing's tip, on stone: not yet in the game (#206)
	Creature             // a creature's attack: it shakes the view of the player it hurts, and lights where it lands
	Crystal              // a crystal breaking: not yet in the game (#206)
	Kinds                // how many kinds there are; keep last
)

// Feels gives, for each kind of hit, how long the body holds and how the
// view shakes: by how many pixels of a 720 high screen, and for how long.
var Feels [Kinds]Feel

// Feel is how one kind of hit is felt, in seconds and pixels.
type Feel struct{ Hold, Shake, Last float64 }

// Felt is the hit-stop and the shake under way. The zero value is still.
type Felt struct {
	hold  float64 // seconds the body still holds
	shake float64 // the shake at its start, in pixels at 720 high
	last  float64 // seconds the whole shake takes
	age   float64 // seconds since it began
}

// Kick starts the feel of a hit. A harder hit takes over from a softer
// one under way, and a softer one does not cut a harder one short.
func (m *Felt) Kick(k Kind) { m.KickWith(Feels[k]) }

// KickWith starts the feel of a hit felt as f: a weapon's own (#356,
// WeaponFeel). It takes over as Kick does.
func (m *Felt) KickWith(f Feel) {
	m.HoldWith(f)
	if f.Shake > 0 && f.Shake >= m.Now() {
		m.shake, m.last, m.age = f.Shake, f.Last, 0
	}
}

// Hold starts only the hit-stop of a hit, with no shake: for the Screen
// shake setting turned off.
func (m *Felt) Hold(k Kind) { m.HoldWith(Feels[k]) }

// HoldWith starts only the hit-stop of a hit felt as f.
func (m *Felt) HoldWith(f Feel) { m.hold = math.Max(m.hold, f.Hold) }

// Calm stops a shake under way at once, and keeps a hold under way.
func (m *Felt) Calm() { m.shake, m.last, m.age = 0, 0, 0 }

// Pass lets dt seconds go by, and gives how many of them the body may
// move: none while it holds.
func (m *Felt) Pass(dt float64) float64 {
	if !(dt > 0) {
		return 0
	}
	if m.last > 0 {
		m.age += dt
		if m.age >= m.last {
			m.shake, m.last, m.age = 0, 0, 0
		}
	}
	if m.hold <= 0 {
		return dt
	}
	held := math.Min(m.hold, dt)
	m.hold -= held
	return dt - held
}

// Holding gives how many seconds the body still holds.
func (m *Felt) Holding() float64 { return m.hold }

// Now gives how far the view is shaken now, in pixels at 720 high: the
// shake fades away to nothing over its time, fast at first, as
// amplitude × (1 − t)².
func (m *Felt) Now() float64 {
	if m.last <= 0 {
		return 0
	}
	left := 1 - m.age/m.last
	return m.shake * left * left
}

// Sway gives how far the shake turns the view now, to the side and up or
// down, in radians, on a screen with the field of view fov degrees.
func (m *Felt) Sway(fov float64) (side, up float32) {
	px := m.Now()
	if px <= 0 {
		return 0, 0
	}
	// A pixel of a 720 high screen is this many radians of view.
	per := 2 * math.Tan(fov*math.Pi/360) / 720
	t := m.age
	hz := tunedVFX.Shake
	return float32(math.Atan(px*per) * math.Sin(t*2*math.Pi*hz.SideHz)),
		float32(math.Atan(px*per) * math.Cos(t*2*math.Pi*hz.UpHz))
}

// Shaken gives the camera shaken: turned a little by Sway.
func (m *Felt) Shaken(cam flycam.Camera, fov float64) flycam.Camera {
	if m.Now() <= 0 {
		return cam
	}
	cam.Look(m.Sway(fov))
	return cam
}
