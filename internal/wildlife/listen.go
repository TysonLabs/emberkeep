package wildlife

import "math"

// Listen is a place animals listen to: a keeper who hums (#466). Those
// within Blocks of it stop, turn to it and sit down, and nothing frightens
// them until it ends.
type Listen struct {
	At     [3]float64
	Blocks float64
}

// sitTilt is how far an animal that sits tips back, in radians.
const sitTilt = 0.35

// Hear sets the places the herd listens to until it is called again.
func (h *Herd) Hear(places []Listen) {
	h.each(func(a *Animal) {
		a.hears = false
		for _, l := range places {
			if math.Hypot(a.Pos[0]-l.At[0], a.Pos[2]-l.At[2]) <= l.Blocks && math.Abs(a.Pos[1]-l.At[1]) <= l.Blocks {
				a.hears, a.to = true, l.At
				break
			}
		}
	})
}

// listen lets an animal on the ground, or a bird on its perch, sit and
// listen for dt seconds. ok is false for one that does not: one that hears
// nothing, and one in the air or in the water, which goes about as before.
func (a *Animal) listen(dt float64) (ok bool) {
	k := a.Kind.Move
	if !a.hears || a.st == flying || k != Hop && k != Run && k != Fly {
		return false
	}
	share := math.Min(1, 6*dt)
	a.Yaw = turnTo(a.Yaw, math.Atan2(a.to[2]-a.Pos[2], a.to[0]-a.Pos[0]), 4*dt)
	a.Pos[1] += (a.ground - a.Pos[1]) * math.Min(1, 14*dt)
	a.hop, a.lift = 0, 0
	if a.Kind.habit(Sit) {
		a.Legs *= 1 - share
		a.ease(posture{sit: 1}, dt)
	} else {
		a.ease(posture{pitch: sitTilt}, dt)
		a.Legs += (-sitTilt - a.Legs) * share // its front legs upright, its back legs folded under it
		if a.Kind.Move == Hop {
			a.Pitch += (sitTilt - a.Pitch) * share
		}
	}
	a.Head = 0.12 * math.Sin(a.Clock*2.2)
	a.Tail = 0.2 * math.Sin(a.Clock*1.1)
	a.Wings = 0
	a.st, a.timer = idle, a.rng.in(1, 3)
	return true
}
