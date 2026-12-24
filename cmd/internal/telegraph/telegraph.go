// Package telegraph draws an enemy's ground telegraph: an ember shape on
// the ground that fills in over a creature's wind-up, so that a player
// can see where an attack will land and step out of it. The game and the
// playground draw them with the same code. See "Telegraphs" in docs/ui.md
// and the design in issue #163.
//
// A telegraph is worked out from four numbers only: when the wind-up
// began, how long it is, the time now, and when it was cancelled, if it
// was. So a server event that gives the start, the length and a cancel
// can drive it, and every player sees the same fill at the same moment.
package telegraph

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/footing"
)

// Timing of a telegraph, in seconds, from the design (issue #163).
const (
	FlashLead   = 0.150 // the flash starts this long before the hit
	FlashChange = 0.040 // and takes this long to change, then holds
	HitHold     = 0.080 // after the hit the flash look holds this long
	FadeOut     = 0.120 // then fades out over this long; a cancel fades the same
)

// Telegraph is one enemy attack shown on the ground.
type Telegraph struct {
	Shape
	Start  float64 // when the wind-up began, in seconds on the caller's clock
	WindUp float64 // how long it is; the hit lands at Start+WindUp
	// Cancelled says the creature was stopped in its wind-up (hit out of
	// it or defeated) at CancelAt. A cancel at or after the hit changes
	// nothing: the hit has landed.
	Cancelled bool
	CancelAt  float64
	// On is the ground the shape lies on, over the shape's Bounds: its
	// slopes, steps and edges (#506). Nil is flat ground at At[1].
	On *footing.Patch
}

// Look is how a telegraph shows at a moment.
type Look struct {
	Shown bool
	Fill  float64 // how far the growing fill has come, 0 to 1
	Flash float64 // how far it has changed to the flash look, 0 to 1
	Fade  float64 // what share of its full opacity it shows, 1 to 0
}

// HitAt is when the hit lands: the end of the wind-up.
func (t *Telegraph) HitAt() float64 { return t.Start + t.WindUp }

// cancelled reports whether the telegraph was cancelled before its hit.
func (t *Telegraph) cancelled() bool { return t.Cancelled && t.CancelAt < t.HitAt() }

// Look gives how the telegraph shows at a time.
//
//   - Before the wind-up starts, and once it has faded, it does not show.
//   - In the wind-up the fill grows in a straight line with time: full
//     exactly when the hit lands.
//   - In the last FlashLead it changes to the flash look over FlashChange,
//     then holds. It does not blink.
//   - After the hit it holds the flash look for HitHold, then fades over
//     FadeOut.
//   - A cancel freezes it as it was and fades it over FadeOut, with no
//     flash after that.
//
// Reduced motion changes nothing: the fill carries the timing, so it still
// grows, and nothing moves or blinks.
func (t *Telegraph) Look(now float64) Look {
	if !(now >= t.Start) || math.IsNaN(t.WindUp) || t.WindUp < 0 || t.Done(now) {
		return Look{}
	}
	at, fade := now, 1.0
	switch hit := t.HitAt(); {
	case t.cancelled():
		at = math.Max(t.CancelAt, t.Start)
		fade = 1 - (now-at)/FadeOut
	case now >= hit:
		at = hit
		fade = 1 - (now-hit-HitHold)/FadeOut
	}
	fade = clamp(fade, 0, 1)
	if fade <= 0 {
		return Look{}
	}
	l := Look{Shown: true, Fade: fade, Fill: 1, Flash: 1}
	if hit := t.HitAt(); at < hit {
		l.Fill = clamp((at-t.Start)/t.WindUp, 0, 1)
		l.Flash = clamp((at-(hit-FlashLead))/FlashChange, 0, 1)
	}
	return l
}

// Done reports whether the telegraph has gone for good at a time, so the
// caller can drop it.
func (t *Telegraph) Done(now float64) bool {
	end := t.HitAt() + HitHold + FadeOut
	if t.cancelled() {
		end = math.Max(t.CancelAt, t.Start) + FadeOut
	}
	return now >= end
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func lerp(a, b, s float64) float64 { return a + (b-a)*s }

// Active reports whether the telegraph shows at a time: from the start of
// its wind-up to the end of its fade. Effects use it to keep out of the
// way of an attack a player must read (spec vfx_destruction_v1.md,
// section 4).
func (t *Telegraph) Active(now float64) bool {
	return now >= t.Start && !math.IsNaN(t.WindUp) && t.WindUp >= 0 && !t.Done(now)
}

// Covers reports whether a point on the ground, x and z in blocks, is in
// the telegraph's shape while it shows at a time.
func (t *Telegraph) Covers(now, x, z float64) bool {
	return t.Active(now) && t.Shape.Contains(x, z)
}

// Contains reports whether a point on the ground, x and z in blocks, is in
// the shape, its edge included.
func (s *Shape) Contains(x, z float64) bool {
	dx, dz := x-float64(s.At[0]), z-float64(s.At[2])
	d := math.Hypot(dx, dz)
	switch s.Form {
	case Circle:
		return d <= float64(s.Radius)
	case Ring:
		return d <= float64(s.Radius) && d >= float64(s.Inner)
	case Sector:
		off := math.Remainder(math.Atan2(dz, dx)-float64(s.Facing), 2*math.Pi)
		return d <= float64(s.Radius) && (d == 0 || math.Abs(off) <= float64(s.Arc)/2)
	}
	cs, sn := math.Cos(float64(s.Facing)), math.Sin(float64(s.Facing))
	u, v := dx*cs+dz*sn, -dx*sn+dz*cs
	return u >= 0 && u <= float64(s.Length) && math.Abs(v) <= float64(s.Width)/2
}
