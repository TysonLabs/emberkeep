package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A creature that has just noticed a keeper has a cream mark over its head,
// and one that gave up and runs home shimmers in a cool white (#670). Neither
// has orange or red: those are only for where a blow lands.

// alertInk is the dark line round the mark, and coolWhite the shimmer.
var (
	alertInk  = rl.NewColor(0x14, 0x11, 0x0F, 255)
	coolWhite = rl.NewColor(0xE6, 0xF4, 0xFF, 255)
)

// thingIs says whether a creature is in a state at a server time.
func (g *game) thingIs(id, what int, now float64) bool {
	s := g.parts.things[id]
	return s != nil && now < s.until[what]
}

// shimmer is how white a creature that runs home is drawn, from 0 to 1: a
// slow swell, and a steady one with less motion.
func (g *game) shimmer(id int, now float64) float64 {
	switch {
	case !g.thingIs(id, proto.StatusEvading, now):
		return 0
	case g.settings.ReducedMotion:
		return 0.35
	}
	return 0.35 + 0.15*math.Sin(now*8)
}

// drawAlert draws the mark of a creature that has just noticed a keeper: a
// thick "!" with a dark line round it. at gives a place over its head, and near
// is one block toward who looks: the cream lies before the dark.
func drawAlert(at func(x, y float64) rl.Vector3, near rl.Vector3) {
	for _, l := range []struct {
		col  rl.Color
		more float32
		by   float32
	}{{alertInk, 0.07, 0}, {partCream, 0, 0.2}} {
		place := func(y float64) rl.Vector3 { return rl.Vector3Add(at(0, 0.45+y), rl.Vector3Scale(near, l.by)) }
		rod(place(0.38), place(1), 0.075+l.more, 0.13+l.more, 10, l.col)
		orb(place(1), 0.13+l.more, 8, 10, l.col)
		orb(place(0.38), 0.075+l.more, 8, 10, l.col)
		orb(place(0.06), 0.12+l.more, 8, 10, l.col)
	}
}

// drawShimmer draws a few cool white motes that rise round a creature that
// runs home.
func drawShimmer(m mindLook, now float64) {
	for i := range 8 {
		turn, up := float64(i)*2.399, math.Mod(float64(i)/8+now*0.7, 1)
		sin, cos := math.Sincos(turn + now)
		p := [3]float64{m.feet[0] + 0.8*cos, m.feet[1] + up*m.tall, m.feet[2] + 0.8*sin}
		orb(v3(p), 0.08, 4, 6, faint(coolWhite, uint8(200*math.Sin(up*math.Pi))))
	}
}
