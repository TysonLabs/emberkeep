package main

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
)

// The charge ring (#606): a thin, soft gold ring that closes while a power
// shot is drawn. It is round the reticule in first person and round the bow's
// hand in third person. A quick shot never shows it. At the full draw one
// small cream ring opens out of it, once, and then it holds: it never
// flashes. See "Charge ring" in docs/ui.md.

// The ring's sizes, in design units.
const (
	ringRadius = 26
	ringWidth  = 3
	ringSoft   = 9 // the faint wide line behind it
	ringPulse  = 9 // how far the pulse opens
)

// ringGold is the ring's colour: the gold of the player's effects.
var ringGold = color.RGBA{0xF5, 0xC4, 0x51, 0xFF}

// ringNow gives what the charge ring shows, and whether it shows: from when
// the draw is more than a tap.
func (g *game) ringNow() (charge, bool) {
	share := g.draw.share()
	return charge{share: share, glint: g.draw.glint}, share > 0
}

// ringPulseOf gives the pulse of a ring: how far out of it, 0 to 1, and how
// bright. With reduced motion it does not move: the ring only lights up once.
func ringPulseOf(c charge, still bool) (out, bright float64) {
	bright = min(1, max(0, c.glint/glintTime))
	if bright == 0 || still {
		return 0, bright
	}
	return 1 - bright, bright
}

// ringAt gives where the ring is on the screen, in design units: round the
// hand on the string in third person, else round the middle.
func (s *scene) ringAt(cam *flycam.Camera, who *figure.Figure) (x, y float32) {
	k := s.hud
	x, y = k.W()/2, k.H()/2
	if who == nil {
		return x, y
	}
	at, ok := who.BowNock()
	if !ok {
		return x, y
	}
	p := rl.GetWorldToScreen(rl.NewVector3(float32(at[0]), float32(at[1]), float32(at[2])), sparLens(cam))
	return p.X / k.Scale(), p.Y / k.Scale()
}

// drawRing draws the charge ring round x, y.
func (s *scene) drawRing(c charge, x, y float32, still bool) {
	k := s.hud
	k.Arc(x, y, ringRadius, ringSoft, float32(c.share), fadedBy(ringGold, 0.2))
	k.Arc(x, y, ringRadius, ringWidth, float32(c.share), fadedBy(ringGold, 0.9))
	if out, bright := ringPulseOf(c, still); bright > 0 {
		k.Arc(x, y, ringRadius+ringPulse*float32(out), ringWidth, 1, fadedBy(ui.Cream, float32(0.9*bright)))
	}
}
