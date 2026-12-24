package main

import (
	"image/color"
	"math"
)

// The Sling's skills (#469): each is what it throws, and what that does.
var _ = iconsOf("sling",
	weaponIcon{Icon{"sling_basic", "Scoop", scoopIcon}, slingMudTint},
	weaponIcon{Icon{"splat_pot", "Splat Pot", splatPotIcon}, slingPlumTint},
	weaponIcon{Icon{"smoke_pot", "Smoke Pot", smokePotIcon}, slingPlumTint},
	weaponIcon{Icon{"bouncy_ball", "Bouncy Ball", bouncyBallIcon}, slingPlumTint},
	weaponIcon{Icon{"sticky_jam", "Sticky Jam", stickyJamIcon}, slingJamTint},
	weaponIcon{Icon{"giant_marble", "Giant Marble", giantMarbleIcon}, map[uint8]color.NRGBA{
		smoke: {0x8D, 0x5F, 0x86, 0xFF}, leafLight: {0x9F, 0xD8, 0xB8, 0xFF}}},
)

var (
	// Plum for the sock and what is wrapped in it.
	slingPlumTint = map[uint8]color.NRGBA{smoke: {0x8D, 0x5F, 0x86, 0xFF}, smokeDark: {0x6A, 0x46, 0x66, 0xFF}}
	slingMudTint  = map[uint8]color.NRGBA{wood: {0x54, 0x3A, 0x24, 0xFF}, woodLit: {0x7A, 0x56, 0x36, 0xFF}}
	slingJamTint  = map[uint8]color.NRGBA{smokeDark: {0x5B, 0x2E, 0x72, 0xFF}, smoke: {0x8E, 0x55, 0xA8, 0xFF}}
)

// flight draws the gold way something came, as beads that grow.
func (c *canvas) flight(at func(t float64) (x, y float64), n int, small, big float64) {
	for i := range n {
		t := float64(i) / float64(n-1)
		x, y := at(t)
		col := uint8(gold)
		if i%2 == 1 {
			col = cream
		}
		c.disc(x, y, small+(big-small)*t, col)
	}
}

// A clod of grass on its way.
func scoopIcon(c *canvas) {
	c.flight(func(t float64) (float64, float64) { return 5 + 17*t, 42 - 15*t - 9*math.Sin(math.Pi*t) }, 6, 1.4, 3)
	c.disc(30, 22, 12.5, wood)
	for _, p := range [][3]float64{{25, 26, 3}, {33, 28, 2.6}, {36, 21, 2}, {28, 19, 2}} {
		c.disc(p[0], p[1], p[2], woodLit)
	}
	c.fill(leaf, func(x, y float64) bool {
		return math.Hypot(x-30, y-22) <= 12.5 && y < 17+1.6*math.Sin(x*1.1)
	})
	for i, x := range []float64{20, 24.5, 29, 33.5, 38} {
		c.line(x+1, 15, x+float64(i-2), 5+float64((i*3)%4), 2, leafLight)
	}
	c.disc(38, 9, 2.6, white)
	c.disc(38, 9, 1.1, gold)
}

// jug draws the striped pot, its middle at x, y.
func (c *canvas) jug(x, y, r float64, body, stripe, cloth uint8) {
	c.disc(x, y, r, body)
	c.fill(stripe, func(px, py float64) bool {
		return math.Hypot(px-x, py-y) <= r && math.Abs(py-y) < r*0.27
	})
	c.poly(cloth, x-r*0.62, y-r*0.86, x+r*0.62, y-r*0.86, x+r*0.86, y-r*1.35, x-r*0.86, y-r*1.35)
	c.line(x-r*0.6, y-r*0.84, x+r*0.6, y-r*0.84, 1.8, gold)
}

// The pot comes down and goes splat.
func splatPotIcon(c *canvas) {
	for i := range 9 {
		x, y := polar(24, 37, 17, float64(i)*40+8)
		c.line(24, 37, x, 37+(y-37)*0.42, 5.5, goldDark)
		c.disc(x, 37+(y-37)*0.42, 2.8, goldDark)
	}
	c.ellipse(24, 37, 13, 6.2, gold)
	c.ellipse(24, 37, 7, 3, goldLight)
	for _, p := range [][3]float64{{7, 27, 2}, {41, 27, 2}, {4, 34, 1.6}, {44, 34, 1.6}} {
		c.disc(p[0], p[1], p[2], goldLight)
	}
	c.jug(24, 21, 10, smoke, cream, smokeDark)
	c.line(12, 4, 12, 12, 2, cream)
	c.line(36, 4, 36, 12, 2, cream)
}

// A heap of soft smoke with a pointed hat out of the top.
func smokePotIcon(c *canvas) {
	c.poly(gold, 24, 3, 33, 21, 15, 21)
	c.poly(goldDark, 24, 3, 20, 21, 15, 21)
	c.line(12, 21, 36, 21, 3, gold)
	for _, p := range [][3]float64{{11, 35, 8}, {37, 35, 8}, {17, 28, 7.5}, {31, 28, 7.5}, {24, 36, 9.5}} {
		c.disc(p[0], p[1], p[2], smokeLit)
		c.disc(p[0]-1, p[1]-1.6, p[2]*0.72, white)
	}
	c.line(5, 43, 43, 43, 2.6, smokeLit)
	c.disc(21, 34, 1.5, ink)
	c.disc(27, 34, 1.5, ink)
}

// A beach ball and its three bounces.
func bouncyBallIcon(c *canvas) {
	hop := func(x0, x1, high float64, n int) {
		for i := range n {
			t := float64(i) / float64(n-1)
			c.disc(x0+(x1-x0)*t, 41-4*high*t*(1-t), 1.5, gold)
		}
	}
	hop(4, 14, 11, 7)
	hop(14, 26, 17, 9)
	for _, x := range []float64{4, 14, 26} {
		c.line(x-3, 43.5, x+3, 43.5, 1.8, cream)
	}
	x, y, r := 32.0, 19.0, 13.0
	c.fill(cream, func(px, py float64) bool { return math.Hypot(px-x, py-y) <= r })
	c.fill(gold, func(px, py float64) bool {
		a := math.Atan2(py-y+4, px-x+4)
		return math.Hypot(px-x, py-y) <= r && math.Mod(a+2*math.Pi, 2*math.Pi/3) < math.Pi/3.2
	})
	c.fill(smoke, func(px, py float64) bool {
		a := math.Atan2(py-y+4, px-x+4)
		m := math.Mod(a+2*math.Pi, 2*math.Pi/3)
		return math.Hypot(px-x, py-y) <= r && m > math.Pi/2.1
	})
	c.disc(x-4, y-4, 2.6, white)
}

// A jar tipped over, and a boot-print stuck in the jam.
func stickyJamIcon(c *canvas) {
	for _, p := range [][4]float64{{24, 37, 20, 7}, {10, 34, 6, 5}, {38, 34, 6, 5}} {
		c.ellipse(p[0], p[1], p[2], p[3], smokeDark)
	}
	c.ellipse(20, 35.5, 9, 2.4, smoke)
	c.disc(36, 36, 2, smoke)
	at := leaning(29, 25, -38)
	c.poly(smokeDark, at(-8, -9, 8, -9, 8, 9, -8, 9)...)
	c.poly(smoke, at(-8, -2, -4, -2, -4, 7, -8, 7)...)
	c.poly(white, at(-1, -5, 8, -5, 8, 5, -1, 5)...)
	c.poly(gold, at(-9, 9, 9, 9, 9, 14, -9, 14)...)
	c.poly(goldLight, at(-9, 11, 9, 11, 9, 12.5, -9, 12.5)...)
	p := at(3.5, 0)
	c.disc(p[0], p[1], 2.6, smokeDark)
	c.line(12, 27, 12, 21, 2.2, smoke)
	c.disc(12, 27, 2.4, smoke)
}

// The marble, as big as the picture, rolling.
func giantMarbleIcon(c *canvas) {
	x, y, r := 27.0, 23.0, 18.0
	for i, w := range []float64{10, 14, 9} {
		c.line(1, 14+9*float64(i), 1+w, 14+9*float64(i), 2.6, gold)
	}
	c.line(6, 43, 45, 43, 2.4, goldLight)
	c.fill(cream, func(px, py float64) bool { return math.Hypot(px-x, py-y) <= r })
	c.fill(gold, func(px, py float64) bool { return slingSwirl(px-x, py-y, r, 0) })
	c.fill(smoke, func(px, py float64) bool { return slingSwirl(px-x, py-y, r, 1) })
	c.fill(leafLight, func(px, py float64) bool { return slingSwirl(px-x, py-y, r, 2) })
	c.disc(x-7, y-8, 3.4, white)
}

// slingSwirl says whether a point of a marble is in one of its three ribbons.
func slingSwirl(x, y, r float64, n int) bool {
	d := math.Hypot(x, y)
	if d > r {
		return false
	}
	a := math.Atan2(y, x)/(2*math.Pi) + 1 + d/r*0.55 - float64(n)/3
	return math.Mod(a+1, 1) < 0.19
}
