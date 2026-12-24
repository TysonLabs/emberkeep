package main

import (
	"image/color"
	"math"
)

// The pictures of four weapons of a later release (#476, docs/storyboards):
// the Great Axe, the Frost Staff, the War Drum and the Herb Satchel. Each
// is the weapon itself, not a skill. Nothing in the game shows them yet:
// they are kept apart from Icons until their weapons are built.
//
//	WRITE_ICONS=1 go test -run TestTheLaterWeaponsPictures ./cmd/skillicons
//
// writes them, and with ICON_SHEET=sheet.png also a sheet of them at 8×.

// LaterWeapons are the four pictures. A file is <id>_48.png, as a skill's.
var LaterWeapons = []Icon{
	{"weapon_great_axe", "Great Axe", greatAxe},
	{"weapon_frost_staff", "Frost Staff", frostStaff},
	{"weapon_war_drum", "War Drum", warDrum},
	{"weapon_herb_satchel", "Herb Satchel", herbSatchel},
}

// addColour adds a colour to the palette and gives its place there.
func addColour(r, g, b uint8) uint8 {
	palette = append(palette, color.NRGBA{r, g, b, 0xFF})
	return uint8(len(palette) - 1)
}

// The colours the four add: a dark hollow, deep ice, book green, the
// drum's red-brown leather and shell, sealing wax, and canvas.
var (
	hollow   = addColour(0x3F, 0x48, 0x54)
	iceDeep  = addColour(0x7E, 0xC4, 0xAE)
	icePale  = addColour(0xCD, 0xEE, 0xE0)
	bookEdge = addColour(0x2F, 0x60, 0x52)
	pageLine = addColour(0xB8, 0xA6, 0x82)
	hide     = addColour(0xA8, 0x50, 0x38)
	hideLit  = addColour(0xD0, 0x96, 0x70)
	stave    = addColour(0x6E, 0x38, 0x24)
	wax      = addColour(0xB4, 0x2E, 0x28)
	canvasHi = addColour(0xA8, 0x82, 0x54)
	canvasLo = addColour(0x84, 0x62, 0x3E)
	flapHi   = addColour(0x7C, 0xA4, 0x54)
)

// turned gives a point in a frame at (cx, cy) whose own up is turned a
// degrees clockwise: how far across it is, and how far up.
func turned(cx, cy, a float64) func(x, y float64) (across, up float64) {
	s, c := math.Sincos(a * math.Pi / 180)
	return func(x, y float64) (float64, float64) {
		dx, dy := x-cx, y-cy
		return dx*c + dy*s, dx*s - dy*c
	}
}

// Great Axe: a spoon's bowl between two crescents, on a long haft with
// three brass rings, leaning to the right.
func greatAxe(c *canvas) {
	at := turned(30, 17, 36)
	bar := func(x0, x1, y0, y1 float64, col uint8) {
		c.fill(col, func(x, y float64) bool { u, v := at(x, y); return u >= x0 && u < x1 && v >= y0 && v < y1 })
	}
	bar(-1.8, 1.8, -34, -8, woodLit)
	bar(0.4, 1.8, -34, -8, wood)
	bar(-2.6, 2.6, -36, -32, steelDark)
	for _, y := range []float64{-11.4, -14.8, -18.2} {
		bar(-3.1, 3.1, y, y+2, gold)
	}
	crescent := func(out float64, col uint8) {
		c.fill(col, func(x, y float64) bool {
			u, v := at(x, y)
			u = math.Abs(u)
			return u > 4 && u < out-v*v/26 && math.Abs(v) < 3.5+9*math.Pow(math.Max(0, (u-4)/12), 1.3)
		})
	}
	crescent(17, steelLit)
	crescent(14.6, steelDark)
	crescent(13, steel)
	bowl := func(rx, ry float64, col uint8) {
		c.fill(col, func(x, y float64) bool { u, v := at(x, y); return u*u/rx/rx+v*v/ry/ry <= 1 })
	}
	bowl(7.6, 11, ink)
	bowl(6.8, 10.2, steelLit)
	bowl(4.4, 7.4, hollow)
	c.sparkle(28, 14, 2)
}

// Frost Staff: a great six-armed flake over an open book, on a staff.
func frostStaff(c *canvas) {
	const cx, cy, r = 24, 16.5, 14.5
	c.line(24, 34, 24, 44.5, 3.4, wood)
	c.line(23.4, 34, 23.4, 44.5, 1, woodLit)
	c.rect(21, 41, 26, 42, gold)
	hex := func(r float64, col uint8) {
		c.fill(col, func(x, y float64) bool {
			x, y = math.Abs(x-cx), math.Abs(y-cy)
			return x <= r*0.866 && x*0.5+y*0.866 <= r*0.866
		})
	}
	hex(r, white)
	hex(r-1.8, iceDeep)
	for a := 30.0; a < 390; a += 60 {
		x, y := polar(cx, cy, r-1, a)
		c.line(cx, cy, x, y, 1.9, white)
		bx, by := polar(cx, cy, r*0.5, a)
		for _, s := range []float64{-52, 52} {
			x, y := polar(bx, by, r*0.3, a+s)
			c.line(bx, by, x, y, 1.4, white)
		}
	}
	c.disc(cx, cy, 2, icePale)
	// The book, open under it.
	for _, s := range []float64{-1, 1} {
		c.poly(bookEdge, 24, 41, 24+s*17, 37, 24+s*17, 30, 24, 34)
		c.poly(cream, 24, 38.5, 24+s*7, 35, 24+s*15.5, 35, 24+s*15.5, 29, 24+s*7, 29, 24, 32.5)
		c.line(24+s*5, 32.2, 24+s*13, 31.2, 1, pageLine)
		c.line(24+s*5, 34.2, 24+s*13, 33.2, 1, pageLine)
	}
	c.line(24, 33, 24, 39, 1, pageLine)
}

// War Drum: the square drum from the front and a little above, its order to
// stop still sealed, and the beater on its way down.
func warDrum(c *canvas) {
	// The shell, with gold cords in a zigzag.
	c.poly(stave, 5, 22, 43, 22, 43, 38, 37, 43, 11, 43, 5, 38)
	for i := range 4 {
		x := 6 + float64(i)*9.4
		c.line(x, 40, x+4.7, 25, 1.8, gold)
		c.line(x+4.7, 25, x+9.4, 40, 1.8, gold)
	}
	c.poly(gold, 4, 36, 11, 41, 37, 41, 44, 36, 44, 39, 37, 45, 11, 45, 4, 39)
	// The skin in its rim: eight sides, as the corners are cut.
	c.poly(gold, 13, 12, 35, 12, 44, 17, 44, 23, 35, 29, 13, 29, 4, 23, 4, 17)
	c.poly(hide, 14, 14, 34, 14, 41, 18, 41, 21, 34, 26, 14, 26, 7, 21, 7, 18)
	c.ellipse(22, 20, 7, 3.4, hideLit)
	// The order to stop.
	c.rect(17, 31, 31, 41, ink)
	c.rect(18, 32, 30, 40, cream)
	c.line(18.5, 32.5, 24, 36.5, 1, pageLine)
	c.line(30.5, 32.5, 25, 36.5, 1, pageLine)
	c.disc(24.5, 36.8, 2.4, wax)
	// The beater, with a dark edge so it stands off the skin.
	c.line(27, 18, 45, 5, 5, ink)
	c.disc(27, 16, 7.4, ink)
	c.line(29, 16.5, 44.5, 5.5, 2.6, woodLit)
	c.disc(27, 16, 6.2, cream)
	c.disc(25.4, 14, 2.4, white)
	c.line(31, 11.4, 33.4, 15.4, 2, wax)
}

// Herb Satchel: a bag too full to shut, and the polite weed looking out of
// it with its bow tie on.
func herbSatchel(c *canvas) {
	// Herbs behind, and a flower on each side.
	for _, l := range [][4]float64{{12, 28, 5, 15}, {17, 28, 12, 11}, {36, 28, 43, 15}, {31, 28, 37, 11}} {
		c.line(l[0], l[1], l[2], l[3], 4.4, leafDark)
		c.line(l[0], l[1], l[2], l[3], 1.6, leaf)
	}
	for _, f := range [][2]float64{{7, 18}, {41, 18}} {
		c.disc(f[0], f[1], 4.8, ink)
		for a := 0.0; a < 360; a += 72 {
			x, y := polar(f[0], f[1], 2.3, a-90)
			c.disc(x, y, 1.9, cream)
		}
		c.disc(f[0], f[1], 1.5, gold)
	}
	// The weed: a sprout, a round head, eyes with a glint, a smile.
	c.line(24, 8, 18, 3.5, 3.2, leafLight)
	c.line(24, 8, 30, 3.5, 3.2, leafLight)
	c.disc(24, 16, 10.4, ink)
	c.disc(24, 16, 9.4, leafLight)
	c.band(24, 16, 9.4, 9.4, 2, 20, 160, leaf)
	for _, x := range []int{19, 26} {
		c.rect(x, 12, x+2, 16, ink)
		c.px(x, 12, white)
		c.px(x+1, 12, white)
	}
	c.line(21.5, 19.5, 24, 20.6, 1.2, ink)
	c.line(24, 20.6, 26.5, 19.5, 1.2, ink)
	// Its bow tie.
	c.poly(ink, 24, 26, 15, 21.5, 15, 30, 24, 27, 33, 30, 33, 21.5)
	c.poly(cream, 24, 26, 16.4, 23, 16.4, 28.6, 24, 26.6, 31.6, 28.6, 31.6, 23)
	c.disc(24, 26, 2, gold)
	// The bag, its flap and a stitched leaf.
	c.poly(canvasLo, 5, 28, 43, 28, 43, 42, 40, 45, 8, 45, 5, 42)
	c.poly(canvasHi, 5, 28, 41, 28, 41, 41, 38, 43, 8, 43, 5, 41)
	c.poly(gold, 5, 28, 43, 28, 43, 34, 24, 43, 5, 34)
	c.poly(flapHi, 5, 28, 43, 28, 43, 32, 24, 41, 5, 32)
	c.poly(cream, 24, 28.6, 27.8, 32.6, 24, 36.4, 20.2, 32.6)
	c.line(24, 34, 24, 38.4, 1.2, cream)
	c.line(24, 32, 26, 31, 1, flapHi)
	c.line(24, 34, 22, 33, 1, flapHi)
}
