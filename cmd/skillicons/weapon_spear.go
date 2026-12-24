package main

import "math"

// The Spear's pictures (#469, docs/storyboards/spear.md): the pale stone face
// on its long point, always staring, and what each skill does in gold and
// cream.
var _ = iconsOf("spear",
	weaponIcon{Icon: Icon{"spear_basic", "Jab", spearJab}},
	weaponIcon{Icon: Icon{"straight_through", "Straight Through", spearStraight}},
	weaponIcon{Icon: Icon{"vault_back", "Vault Back", spearVaultBack}},
	weaponIcon{Icon: Icon{"hold_the_line", "Hold the Line", spearHoldLine}},
	weaponIcon{Icon: Icon{"pinwheel", "Pinwheel", spearPinwheel}},
	weaponIcon{Icon: Icon{"sky_drop", "Sky Drop", spearSkyDrop}},
)

// stareSpear draws the spear from (x, y) up, leaning lean degrees from
// upright, k times as big as its own picture, with a shaft so long under the
// face.
func stareSpear(c *canvas, x, y, lean, k, shaft float64) {
	at := tilted(x, y, lean)
	slab := func(col uint8, u0, v0, u1, v1 float64) { c.slab(at, col, u0, v0*k, u1, v1*k) }
	h := func(u float64) float64 { return shaft + u*k } // from the neck up
	slab(woodLit, 0, -1.8, h(2), 1.8)
	slab(wood, 0, 0.4, h(2), 1.8)
	slab(steelDark, h(-3), -3.4, h(1), 3.4)
	c.poly(ink, at(h(13), -9*k, h(35), 0, h(13), 9*k)...)
	c.poly(cream, at(h(14), -7.5*k, h(33), 0, h(14), 7.5*k)...)
	c.poly(dustLit, at(h(14), 0, h(33), 0, h(14), 7.5*k)...)
	slab(dustLit, h(0), -7, h(14), 7)
	slab(dust, h(12), -9, h(15.5), 9) // the brow
	slab(dust, h(5), -1.2, h(13), 1.2)
	for _, s := range []float64{-1, 1} {
		p := at(h(8.5), 4.4*s*k)
		c.disc(p[0], p[1], 3*k, ink)
		c.disc(p[0], p[1], 2.1*k, white)
		c.disc(p[0], p[1], 0.9*k, ink)
	}
	slab(ink, h(2), -3.5, h(3.6), 3.5) // the mouth
}

// Jab: the spear straight at it, with a mark for each of the three.
func spearJab(c *canvas) {
	for i := range 3 {
		y := 12 + 12*float64(i)
		c.line(3, y, 15, y, 3.4, gold)
		c.line(3, y, 12, y, 1.4, cream)
	}
	stareSpear(c, 6, 24, 90, 0.95, 9)
}

// Straight Through: a long line of light through three of them.
func spearStraight(c *canvas) {
	c.poly(gold, 0, 48, 0, 40, 47, 1)
	c.poly(gold, 0, 48, 8, 48, 47, 1)
	for _, p := range [][2]float64{{11, 13}, {35, 37}} { // who stood there
		c.disc(p[0], p[1], 6.5, ink)
		c.disc(p[0], p[1], 5.4, goldDark)
		c.line(p[0]-2.6, p[1]-1.5, p[0]-1.4, p[1]-1.5, 2, cream)
		c.line(p[0]+1.4, p[1]-1.5, p[0]+2.6, p[1]-1.5, 2, cream)
	}
	stareSpear(c, 6, 42, 45, 0.85, 20)
}

// Vault Back: the spear stands in the ground, and an arrow hops off it.
func spearVaultBack(c *canvas) {
	c.line(3, 45, 45, 45, 3, goldDark)
	stareSpear(c, 37, 2, 176, 0.85, 14)
	c.band(20, 30, 14, 20, 5, 190, 340, gold)
	c.band(20, 30, 13, 19, 1.6, 200, 335, cream)
	c.poly(gold, 0, 27, 15, 27, 7, 40)
}

// Hold the Line: a fence of light spears with an arch between them.
func spearHoldLine(c *canvas) {
	c.line(2, 44, 46, 44, 3, goldDark)
	for i := range 4 {
		x := 6 + 12*float64(i)
		top := 9.0
		if i%2 == 1 {
			top = 14
		}
		c.line(x, 43, x, top+8, 4, ink)
		c.line(x, 43, x, top+8, 2.6, gold)
		c.poly(ink, x-5.5, top+11, x, top-5, x+5.5, top+11)
		c.poly(cream, x-3.8, top+9.6, x, top-1.5, x+3.8, top+9.6)
	}
	for _, y := range []float64{27, 37} {
		c.line(2, y, 46, y, 4, ink)
		c.line(2, y, 46, y, 2.6, gold)
	}
}

// Pinwheel: four blades of light round the middle, and the spear across.
func spearPinwheel(c *canvas) {
	for i := range 4 {
		a := float64(i)*math.Pi/2 + 0.25
		p := func(r, off float64) (float64, float64) {
			s, k := math.Sincos(a + off)
			return 24 + r*k, 24 + r*s
		}
		x0, y0 := p(22, 0)
		x1, y1 := p(22, 0.75)
		x2, y2 := p(12, 1.1)
		c.poly(gold, 24, 24, x0, y0, x1, y1, x2, y2)
		x3, y3 := p(21, 0.05)
		c.line(24, 24, x3, y3, 1.8, cream)
	}
	stareSpear(c, 10, 38, 45, 0.7, 17)
}

// Sky Drop: point down out of the sky, into a ring on the ground.
func spearSkyDrop(c *canvas) {
	c.ellipse(24, 41, 22, 6, goldDark)
	c.ellipse(24, 41, 17, 4, gold)
	for _, x := range []float64{7, 14, 34, 41} {
		c.line(x, 5+math.Abs(x-24)/2, x, 24+math.Abs(x-24)/3, 2.6, cream)
	}
	stareSpear(c, 24, 1, 180, 0.95, 10)
}
