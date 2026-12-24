package main

import (
	"image/color"
	"math"
)

// The Crossbow's six icons (#469, docs/storyboards/crossbow.md). Its mark is
// a toothed wheel, and boots are brown leather with cream laces: the greens
// of the palette give them their colours.
var _ = iconsOf("crossbow",
	weaponIcon{Icon{"crossbow_basic", "Heavy Bolt", heavyBoltIcon}, xbowTint},
	weaponIcon{Icon{"skewer", "Skewer", skewerIcon}, xbowTint},
	weaponIcon{Icon{"pin_down", "Pin Down", pinDownIcon}, xbowTint},
	weaponIcon{Icon{"the_other_boot", "The Other Boot", otherBootIcon}, xbowTint},
	weaponIcon{Icon{"big_wind_up", "Big Wind-Up", windUpIcon}, xbowTint},
	weaponIcon{Icon{"everything_at_once", "Everything at Once", cupboardIcon}, xbowTint},
)

var xbowTint = map[uint8]color.NRGBA{
	leaf: {0x9A, 0x5C, 0x36, 0xFF}, leafDark: {0x5E, 0x37, 0x24, 0xFF}, leafLight: {0xB8, 0x48, 0x3C, 0xFF},
}

// wheel is the Crossbow's mark: a ring with square teeth.
func (c *canvas) wheel(x, y, r float64) {
	for i := range 8 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 4)
		c.line(x+r*cos, y+r*sin, x+(r+3)*cos, y+(r+3)*sin, 3.4, cream)
	}
	c.band(x, y, r+1, r+1, 3, 0, 0, gold)
}

// xbowBolt is a thick bolt from its tail at (x, y), long pixels, a degrees
// from upright.
func (c *canvas) xbowBolt(x, y, a, long, half float64) {
	at := tilted(x, y, a)
	c.poly(cream, at(-2, -half*2.6, 4, -half, 9, -half, 3, -half*2.6)...)
	c.poly(cream, at(-2, half*2.6, 4, half, 9, half, 3, half*2.6)...)
	c.slab(at, woodLit, 0, -half, long-9, half)
	c.slab(at, wood, 0, half*0.2, long-9, half)
	c.slab(at, gold, long-13, -half*1.3, long-10, half*1.3)
	c.poly(steelLit, at(long-10, -half*2.4, long, 0, long-10, 0)...)
	c.poly(steel, at(long-10, half*2.4, long, 0, long-10, 0)...)
}

// xbowBoot is a boot whose sole is at y, its heel at x, s times its size.
func (c *canvas) xbowBoot(x, y, s float64) {
	r := func(x0, y0, x1, y1 float64, col uint8) {
		c.rect(int(math.Round(x+x0*s)), int(math.Round(y+y0*s)), int(math.Round(x+x1*s)), int(math.Round(y+y1*s)), col)
	}
	r(0, -3, 26, 0, ink)
	r(0, -12, 24, -4, leaf)
	r(19, -11, 26, -4, leafDark)
	r(0, -25, 12, -12, leaf)
	r(-1, -29, 13, -25, leafDark)
	r(3, -20, 8, -15, leafLight)
	for _, u := range []float64{-23, -19, -15} {
		r(10, u, 15, u+1, cream)
	}
}

// Heavy Bolt: one thick bolt out of the wheel.
func heavyBoltIcon(c *canvas) {
	c.wheel(16, 31, 8)
	c.xbowBolt(12, 36, 45, 40, 2.6)
}

// Skewer: a long bolt through three rings in a row.
func skewerIcon(c *canvas) {
	for i := range 3 {
		x, y := 14+9.5*float64(i), 34-9.5*float64(i)
		c.band(x, y, 7, 7, 2.6, 0, 0, []uint8{goldDark, gold, goldLight}[i])
	}
	c.xbowBolt(6, 42, 45, 50, 2)
}

// Pin Down: a shadow on the floor, pegged at its four corners.
func pinDownIcon(c *canvas) {
	c.poly(gold, 3, 37, 15, 25, 45, 25, 33, 37)
	c.poly(ink, 8, 35, 16, 27, 40, 27, 32, 35)
	c.ellipse(24, 31, 8, 3, smokeDark)
	for _, p := range [][2]int{{2, 34}, {13, 22}, {42, 22}, {31, 34}} {
		c.rect(p[0], p[1], p[0]+4, p[1]+6, cream)
	}
	c.xbowBolt(24, 3, 180, 29, 2.2)
}

// The Other Boot: a big boot in the air, and the bar behind its heel.
func otherBootIcon(c *canvas) {
	for i := range 3 {
		y := 17 + 8*i
		c.rect(2+2*i, y, 11, y+3, []uint8{goldLight, gold, goldDark}[i])
		c.rect(5+2*i, y-2, 7+2*i, y-1, cream)
	}
	c.xbowBoot(15, 40, 1.1)
	c.sparkle(39, 12, 4)
}

// Big Wind-Up: the wheel, and its three clicks.
func windUpIcon(c *canvas) {
	c.wheel(24, 28, 12)
	c.disc(24, 28, 5.5, steelDark)
	c.disc(24, 28, 3, steelLit)
	c.line(24, 28, 37, 40, 3.4, woodLit)
	c.disc(38, 41, 3.4, leafLight)
	for i, col := range []uint8{goldLight, goldLight, white} {
		c.disc(12+12*float64(i), 6-1.5*float64(i%2), 3.2, col)
	}
}

// Everything at Once: a spoon, a bucket, a cushion and one boot in the air.
func cupboardIcon(c *canvas) {
	c.line(8, 24, 17, 9, 2.6, goldLight) // the spoon
	c.ellipse(18, 7, 4, 4.6, steelLit)
	c.poly(steel, 27, 7, 43, 7, 40, 21, 30, 21) // the bucket
	c.poly(steelDark, 36, 7, 43, 7, 40, 21, 36, 21)
	c.rect(26, 6, 44, 8, gold)
	c.poly(cream, 4, 29, 18, 27, 20, 41, 6, 43) // the cushion
	c.disc(12, 35, 1.8, gold)
	for _, p := range [][2]float64{{4, 29}, {18, 27}, {20, 41}, {6, 43}} {
		c.disc(p[0], p[1], 1.8, gold)
	}
	c.xbowBoot(24, 44, 0.72)
}
