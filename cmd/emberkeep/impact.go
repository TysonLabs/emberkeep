package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/flycam"
)

// How the player's own hits are felt: the body holds for a moment when a
// blow lands (hit-stop), and the view shakes. "Reduced motion" in Settings
// turns both off. See issues #87 and #88, and "Combat impact" in docs/ui.md.

// hitKind is how hard a hit lands.
type hitKind int

const (
	lightHit  hitKind = iota // the swing, on a target
	heavyHit                 // the shield slam, on a target
	groundHit                // the shield slam, on the ground
)

// hitFeel gives, for each kind of hit, how long the body holds and how the
// view shakes: by how many pixels of a 720 high screen, and for how long.
var hitFeel = [...]struct{ hold, shake, last float64 }{
	lightHit:  {0.040, 2, 0.090},
	heavyHit:  {0.080, 5, 0.160},
	groundHit: {0.060, 6, 0.200},
}

// impact is the hit-stop and the shake under way.
type impact struct {
	hold  float64 // seconds the body still holds
	shake float64 // the shake at its start, in pixels at 720 high
	last  float64 // seconds the whole shake takes
	age   float64 // seconds since it began
}

// feel starts the feel of the player's own hit, unless reduced motion is
// on: then the body does not hold and the view does not shake.
func (g *game) feel(k hitKind) {
	if g.settings.ReducedMotion {
		return
	}
	g.impact.kick(k)
}

// kick starts the feel of a hit. A harder hit takes over from a softer
// one under way, and a softer one does not cut a harder one short.
func (m *impact) kick(k hitKind) {
	f := hitFeel[k]
	m.hold = math.Max(m.hold, f.hold)
	if f.shake >= m.now() {
		m.shake, m.last, m.age = f.shake, f.last, 0
	}
}

// pass lets dt seconds go by, and gives how many of them the body may
// move: none while it holds.
func (m *impact) pass(dt float64) float64 {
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

// now gives how far the view is shaken now, in pixels at 720 high: the
// shake fades away to nothing over its time.
func (m *impact) now() float64 {
	if m.last <= 0 {
		return 0
	}
	return m.shake * (1 - m.age/m.last)
}

// shaken gives the camera shaken: turned a little to the side and up or
// down, by the pixels of now() on a screen with the field of view fov
// degrees.
func (m *impact) shaken(cam flycam.Camera, fov float64) flycam.Camera {
	px := m.now()
	if px <= 0 {
		return cam
	}
	// A pixel of a 720 high screen is this many radians of view.
	per := 2 * math.Tan(fov*math.Pi/360) / 720
	t := m.age
	cam.Look(
		float32(math.Atan(px*per)*math.Sin(t*2*math.Pi*23)),
		float32(math.Atan(px*per)*math.Cos(t*2*math.Pi*17)),
	)
	return cam
}
