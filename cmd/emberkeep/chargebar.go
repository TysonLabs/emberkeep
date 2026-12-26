package main

import (
	"image/color"
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The cast bar (#342): a thin warm bar just under the reticule that fills
// while Burning Ground winds up. It is cream and gold, never the enemies'
// orange or red. The Bow's draw has a ring (chargering.go). See "Charge ring"
// in docs/ui.md.

// charge is what the cast bar or the charge ring shows.
type charge struct {
	share float64 // how full, 0 to 1
	glint float64 // seconds left of the glint
}

// The cast bar's size and place, in design units: centred across the
// screen, chargeBelow under its middle.
const (
	chargeWide  = 120
	chargeHigh  = 10
	chargeBelow = 44
)

// chargeGold is the cast bar's fill: the warm gold of the design (#E6B84C),
// lighter than the UI's title gold.
var chargeGold = color.RGBA{0xE6, 0xB8, 0x4C, 0xFF}

// castNow gives the cast bar (#342): the bar fills while a cast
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

// drawCharge draws the cast bar.
func (s *scene) drawCharge(c charge) {
	k := s.hud
	r := ui.Rect{X: (k.W() - chargeWide) / 2, Y: k.H()/2 + chargeBelow, W: chargeWide, H: chargeHigh}
	k.Bar(r, float32(c.share), chargeGold)
}
