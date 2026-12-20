package main

import (
	"image/color"
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The charge bar (#341): a thin warm bar just under the reticule that
// fills while the Bow's string is drawn. It is cream and gold, never the
// enemies' orange or red. Full, it turns cream and a soft glint shines at
// its end, so a child can feel the timing. See "Charge bar" in docs/ui.md.

// charge is what the charge bar shows.
type charge struct {
	share float64 // how full, 0 to 1
	glint float64 // seconds left of the glint
}

// The charge bar's size and place, in design units: centred across the
// screen, chargeBelow under its middle.
const (
	chargeWide  = 120
	chargeHigh  = 10
	chargeBelow = 44
	chargeGlint = 18 // the glint's size at its brightest
)

// chargeGold is the fill while the string comes back: the warm gold of
// the design (#E6B84C), lighter than the UI's title gold.
var chargeGold = color.RGBA{0xE6, 0xB8, 0x4C, 0xFF}

// chargeNow gives what the charge bar shows now, and whether it shows.
func (g *game) chargeNow() (charge, bool) {
	if g.draw.on {
		return charge{share: g.draw.share(), glint: g.draw.glint}, true
	}
	if c, ok := g.castNow(); ok {
		return c, true
	}
	return charge{}, false
}

// castNow gives the cast bar (#342): the same bar fills while a cast
// skill, Burning Ground, winds up to its hit, where it lands. It hides
// when the cast lands, and when a dodge cancels it.
func (g *game) castNow() (charge, bool) {
	if g.cast == nil {
		return charge{}, false
	}
	act, _, _, since := g.anim.Acting()
	if act != g.cast.Act || g.anim.Tucked() || !(g.blowHit > 0) || since >= g.blowHit {
		return charge{}, false
	}
	return charge{share: math.Min(1, since/g.blowHit)}, true
}

// chargeLook gives the bar's fill colour and how bright the glint is, 0
// to 1.
func chargeLook(c charge) (color.RGBA, float32) {
	fill := chargeGold
	if c.share >= 1 {
		fill = ui.Cream
	}
	return fill, float32(min(1, max(0, c.glint/glintTime)))
}

// drawCharge draws the charge bar.
func (s *scene) drawCharge(c charge) {
	k := s.hud
	r := ui.Rect{X: (k.W() - chargeWide) / 2, Y: k.H()/2 + chargeBelow, W: chargeWide, H: chargeHigh}
	fill, bright := chargeLook(c)
	k.Bar(r, float32(c.share), fill)
	if bright > 0 {
		d := chargeGlint * (0.5 + 0.5*bright)
		glow := ui.Cream
		glow.A = uint8(220 * bright)
		edge := chargeGold
		edge.A = glow.A
		k.Dot(r.X+r.W, r.Y+r.H/2, d, glow, edge, 2)
	}
}
