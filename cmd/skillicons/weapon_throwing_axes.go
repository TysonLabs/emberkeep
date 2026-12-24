package main

import "math"

// The Throwing Axes' pictures (#469, docs/storyboards/throwing-axes.md):
// square cleavers, a copper pan, and gold where they fly.
var _ = iconsOf("throwing_axes",
	weaponIcon{Icon: Icon{"throwing_axes_basic", "Toss", tossIcon}},
	weaponIcon{Icon: Icon{"come_back", "Come Back!", comeBackIcon}},
	weaponIcon{Icon: Icon{"sidestep_toss", "Sidestep Toss", sidestepTossIcon}},
	weaponIcon{Icon: Icon{"chop_chop", "Chop Chop", chopChopIcon}},
	weaponIcon{Icon: Icon{"bouncer", "Bouncer", bouncerIcon}},
	weaponIcon{Icon: Icon{"kitchen_storm", "Kitchen Storm", kitchenStormIcon}},
)

// Copper, of the pan and the caps.
var (
	copperDark = addColour(0x8E, 0x4A, 0x26)
	copper     = addColour(0xC8, 0x73, 0x3E)
	copperLit  = addColour(0xE2, 0x98, 0x62)
)

// cleaverAt draws a cleaver with its middle at (x, y), leaning a degrees
// from upright with the blade up, k times as big as the weapon's own.
func cleaverAt(c *canvas, x, y, a, k float64) {
	at := leaning(x, y, a)
	shape := func(col uint8, uv ...float64) {
		for i := range uv {
			uv[i] *= k
			if i%2 == 1 {
				uv[i] -= 13 * k
			}
		}
		c.poly(col, at(uv...)...)
	}
	shape(ink, -7.6, 10.4, 13, 10.4, 13, 31.6, -7.6, 31.6)
	shape(steel, -5.6, 12.4, 10, 12.4, 10, 29.6, -5.6, 29.6)
	shape(steelLit, 7, 12.4, 11.2, 12.4, 11.2, 29.6, 7, 29.6)
	shape(leafDark, -1.6, 16, 5.6, 16, 5.6, 24, -1.6, 24)
	shape(leafLight, 0.4, 18, 3.8, 18, 3.8, 22, 0.4, 22)
	shape(ink, -4, -4, 4, -4, 4, 11, -4, 11)
	shape(cream, -2.4, -1, 2.4, -1, 2.4, 9, -2.4, 9)
	shape(leafDark, -2.4, 2, 2.4, 2, 2.4, 5, -2.4, 5)
	shape(copper, -2.6, -3, 2.6, -3, 2.6, 0, -2.6, 0)
	shape(copper, -2.8, 8.4, 2.8, 8.4, 2.8, 11.4, -2.8, 11.4)
}

// panAt draws a pan with its handle a degrees round from the right.
func panAt(c *canvas, x, y, r, a float64) {
	s, co := math.Sincos(a * math.Pi / 180)
	c.line(x+co*r, y+s*r, x+co*(r+13), y+s*(r+13), 6, ink)
	c.line(x+co*r, y+s*r, x+co*(r+12), y+s*(r+12), 3.4, smokeDark)
	c.line(x+co*(r+10), y+s*(r+10), x+co*(r+12), y+s*(r+12), 4, copperLit)
	c.disc(x, y, r+1.4, ink)
	c.disc(x, y, r, copperLit)
	c.disc(x, y, r-2, copper)
	c.disc(x, y, r-4, copperDark)
}

// Toss: a cleaver on its way, with its gold behind it.
func tossIcon(c *canvas) {
	c.poly(gold, 2, 40, 6, 46, 30, 28, 24, 20)
	c.poly(cream, 5, 42, 6.5, 44, 27, 27, 25, 24)
	cleaverAt(c, 30, 19, 40, 0.95)
}

// Come Back!: a cleaver, and the arrow that turns home.
func comeBackIcon(c *canvas) {
	c.band(24, 27, 20, 17, 7, 300, 175, gold)
	c.band(24, 27, 20.5, 17.5, 2, 305, 170, cream)
	c.poly(gold, -1, 29, 13, 29, 6, 17)
	cleaverAt(c, 27, 20, 20, 0.86)
}

// Sidestep Toss: a boot that slides, and a cleaver that goes the other way.
func sidestepTossIcon(c *canvas) {
	for i, y := range []float64{31, 36.5, 42} {
		c.line(27+3*float64(i), y, 45, y, 2.4, cream)
	}
	c.poly(ink, 8, 21, 22, 21, 22, 34, 30, 37, 30, 46, 3, 46, 3, 38, 8, 34)
	c.poly(wood, 10, 23, 20, 23, 20, 35.5, 28, 38.5, 28, 42, 5, 42, 5, 39, 10, 35)
	c.poly(woodLit, 10, 23, 14, 23, 14, 36, 8, 40, 5, 40, 5, 39, 10, 35)
	c.rect(5, 42, 27, 43, copperDark)
	c.band(33, 15, 14, 13, 3, 190, 300, gold)
	cleaverAt(c, 34, 14, 60, 0.72)
}

// Chop Chop: three in a fan.
func chopChopIcon(c *canvas) {
	for _, a := range []float64{-38, 0, 38} {
		s, co := math.Sincos(a * math.Pi / 180)
		c.line(24+6*s, 46-6*co, 24+17*s, 46-17*co, 3.4, gold)
	}
	cleaverAt(c, 9, 20, -38, 0.62)
	cleaverAt(c, 39, 20, 38, 0.62)
	cleaverAt(c, 24, 15, 0, 0.7)
}

// Bouncer: the pan, its way from head to head, and a bong.
func bouncerIcon(c *canvas) {
	c.band(9, 46, 9, 18, 3.4, 190, 350, gold)
	c.band(25, 46, 8, 22, 3.4, 190, 350, gold)
	for _, x := range []float64{2, 17, 33} {
		c.sparkle(int(x), 42, 3)
	}
	for _, a := range []float64{150, 200, 250, 290} {
		s, co := math.Sincos(a * math.Pi / 180)
		c.line(27+15*co, 17+15*s, 27+19*co, 17+19*s, 2.4, cream)
	}
	panAt(c, 27, 17, 11, 35)
}

// Kitchen Storm: a pan, a lid and a cleaver chase each other round.
func kitchenStormIcon(c *canvas) {
	c.band(24, 24, 19, 19, 5, 20, 100, gold)
	c.band(24, 24, 19, 19, 5, 140, 220, gold)
	c.band(24, 24, 19, 19, 5, 260, 340, gold)
	c.band(24, 24, 19.5, 19.5, 1.6, 25, 95, cream)
	c.band(24, 24, 19.5, 19.5, 1.6, 145, 215, cream)
	c.band(24, 24, 19.5, 19.5, 1.6, 265, 335, cream)
	panAt(c, 11, 12, 7, 45)
	c.disc(37, 37, 8.4, ink)
	c.disc(37, 37, 7, steel)
	c.disc(37, 37, 4.6, steelLit)
	c.disc(37, 37, 2.2, copper)
	cleaverAt(c, 32, 14, 50, 0.52)
	c.line(9, 41, 17, 31, 6, ink)
	c.line(9, 41, 17, 31, 3, copper)
	c.disc(9, 40, 5.4, ink)
	c.disc(9, 40, 4, copperLit)
	c.disc(9, 40, 2.2, copperDark)
}
