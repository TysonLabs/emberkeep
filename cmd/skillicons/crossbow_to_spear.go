package main

import (
	"image"
	"image/color"
	"math"
)

// weaponIcon is a whole weapon's picture, made ahead of the weapon itself
// (docs/storyboards): it is not in Icons, and nothing in the game shows it
// yet. tint gives some palette places another colour, for what no skill's
// icon has: brick, and a night sky.
type weaponIcon struct {
	Icon
	tint map[uint8]color.NRGBA
}

// Draw gives the icon's picture, outlined, in its own colours.
func (ic weaponIcon) Draw() *image.NRGBA {
	img := ic.Icon.Draw()
	for y := range Size {
		for x := range Size {
			for from, to := range ic.tint {
				if img.NRGBAAt(x, y) == palette[from] {
					img.SetNRGBA(x, y, to)
					break
				}
			}
		}
	}
	return img
}

// crossbowToSpear are the four, each leaning to the right as the weapons'
// models are held. The art is <id>_48.png in cmd/emberkeep/art:
//
//	WRITE_WEAPON_ICONS=1 go test ./cmd/skillicons -run TestTheCrossbowToTheSpear
var crossbowToSpear = []weaponIcon{
	{Icon{"weapon_crossbow", "Crossbow", crossbowIcon}, map[uint8]color.NRGBA{
		leaf: {0x7C, 0x48, 0x2A, 0xFF}, leafDark: {0x52, 0x2F, 0x1E, 0xFF}}},
	{Icon{"weapon_stone_wand", "Stone Wand", stoneWandIcon}, map[uint8]color.NRGBA{
		leaf: {0xB8, 0x5C, 0x3E, 0xFF}, leafDark: {0x93, 0x45, 0x2F, 0xFF}, leafLight: {0xD2, 0x7C, 0x58, 0xFF}}},
	{Icon{"weapon_storm_rod", "Storm Rod", stormRodIcon}, map[uint8]color.NRGBA{
		blue: {0x5A, 0x54, 0x9C, 0xFF}, blueDark: {0x3E, 0x3A, 0x6C, 0xFF}, smoke: {0x92, 0x74, 0xDC, 0xFF}}},
	{Icon{"weapon_spear", "Spear", spearIcon}, nil},
}

// tilted gives a drawing frame leaning to the right: u goes up the weapon
// from (x, y), v across it to its right, a degrees from upright.
func tilted(x, y, a float64) func(uv ...float64) []float64 {
	s, c := math.Sincos(a * math.Pi / 180)
	return func(uv ...float64) []float64 {
		out := make([]float64, len(uv))
		for i := 0; i < len(uv); i += 2 {
			u, v := uv[i], uv[i+1]
			out[i], out[i+1] = x+u*s+v*c, y-u*c+v*s
		}
		return out
	}
}

// slab is a rectangle in a tilted frame, from u0, v0 to u1, v1.
func (c *canvas) slab(at func(...float64) []float64, col uint8, u0, v0, u1, v1 float64) {
	c.poly(col, at(u0, v0, u1, v0, u1, v1, u0, v1)...)
}

// Crossbow: seen from above, pointing up and to the right, the boot at its
// end, the steel bow across it and the cream lace drawn back.
func crossbowIcon(c *canvas) {
	at := tilted(13, 34, 45)
	c.slab(at, wood, 0, -2.5, 34, 2.5)
	c.slab(at, woodLit, 0, -2.5, 34, 0)
	// the bow
	for i := -20; i <= 20; i++ {
		v := float64(i)
		col := uint8(steel)
		if i > 0 {
			col = steelDark
		}
		if math.Abs(v) > 17 {
			col = gold
		}
		u := 28 - v*v/400*9
		c.slab(at, col, u-2, v-0.8, u+2, v+0.8)
	}
	for _, s := range []float64{-1, 1} {
		p, q := at(20, 18*s), at(11, 0)
		c.line(p[0], p[1], q[0], q[1], 1.8, cream)
	}
	// a bolt, ready to go
	c.slab(at, steelLit, 11, -1, 33, 1)
	c.poly(steelLit, at(33, -4, 41, 0, 33, 4)...)
	// the boot
	c.slab(at, leaf, -6, -4.5, 5, 4.5)
	c.slab(at, leafDark, 3, -5.5, 7, 5.5)
	c.slab(at, leaf, -7, -4.5, -1, 11)
	c.slab(at, ink, -9.5, -4.5, -7, 11)
}

// Stone Wand: the little wall on its stick, one corner brick short.
func stoneWandIcon(c *canvas) {
	c.rect(21, 33, 26, 45, woodLit)
	c.rect(25, 33, 26, 45, wood)
	c.rect(20, 37, 27, 38, wood)
	c.rect(20, 41, 27, 42, wood)
	c.rect(9, 29, 38, 32, dustLit)
	c.rect(9, 32, 38, 32, dust)
	c.rect(11, 9, 36, 28, cream)
	hues := [...]uint8{leaf, leafLight, leafDark, leaf}
	for r := range 4 {
		y := 24 - r*5
		for i, x := range []int{11, 20, 29} {
			w := 7
			if r%2 == 1 {
				x -= 4
				w = 7
			}
			c.rect(max(11, x), y, min(36, x+w), y+3, hues[(r+2*i)%4])
		}
		if r%2 == 1 {
			c.rect(34, y, 36, y+3, hues[(r+2)%4])
		}
	}
	// the top row, and the gap where the last brick goes
	c.rect(11, 3, 23, 8, cream)
	c.rect(11, 4, 16, 7, leafLight)
	c.rect(18, 4, 23, 7, leaf)
	c.rect(24, 8, 36, 8, amber)
	c.sparkle(31, 5, 2)
}

// Storm Rod: the telescope leaning to the right, and in its brass moon a
// star.
func stormRodIcon(c *canvas) {
	at := tilted(8, 42, 42)
	c.slab(at, gold, 0, -3, 4, 3)
	c.slab(at, blue, 4, -2.2, 14, 2.2)
	c.slab(at, blueDark, 4, 0.4, 14, 2.2)
	c.slab(at, gold, 12, -3.5, 15, 3.5)
	c.slab(at, blue, 15, -3.6, 24, 3.6)
	c.slab(at, blueDark, 15, 0.8, 24, 3.6)
	c.slab(at, gold, 22, -5.5, 26, 5.5)
	const x, y = 31.0, 16.0
	c.band(x, y, 14.5, 14.5, 3.5, -10, 280, gold)
	star := func(r float64, col uint8) {
		var pts []float64
		for i := range 10 {
			q := r
			if i%2 == 1 {
				q = r * 0.48
			}
			px, py := polar(x, y, q, float64(i)*36-90)
			pts = append(pts, px, py)
		}
		c.poly(col, pts...)
	}
	star(12, smoke)
	star(8.5, white)
}

// Spear: leaning to the right, the stone face staring out under its long
// point.
func spearIcon(c *canvas) {
	at := tilted(4, 44, 45)
	c.slab(at, woodLit, 0, -1.8, 26, 1.8)
	c.slab(at, wood, 0, 0.4, 26, 1.8)
	c.slab(at, steelDark, 0, -2.4, 4, 2.4)
	c.slab(at, steelDark, 20, -3.4, 24, 3.4)
	c.poly(cream, at(37, -7.5, 57, 0, 37, 7.5)...)
	c.poly(dustLit, at(37, 0, 57, 0, 37, 7.5)...)
	c.slab(at, dustLit, 23, -7, 37, 7)
	c.slab(at, dust, 35, -9, 38.5, 9) // the brow
	c.slab(at, dust, 28, -1.2, 36, 1.2)
	for _, s := range []float64{-1, 1} {
		p := at(31.5, 4.4*s)
		c.disc(p[0], p[1], 3, ink)
		c.disc(p[0], p[1], 2, white)
		c.disc(p[0], p[1], 0.8, ink)
	}
	c.slab(at, ink, 25, -3.5, 26.6, 3.5) // the mouth
}
