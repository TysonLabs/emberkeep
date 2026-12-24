package main

import "math"

// The Warding Bell's six (docs/storyboards/warding-bell.md): a smooth ring,
// then its echo in beads. Gold rings bump, and sky ones with a plus guard.
var _ = iconsOf("warding_bell",
	weaponIcon{Icon: Icon{"warding_bell_basic", "Ding", bellDing}},
	weaponIcon{Icon: Icon{"big_bell", "Big Bell", bellBig}},
	weaponIcon{Icon: Icon{"my_own_bell", "My Own Bell", bellOwn}},
	weaponIcon{Icon: Icon{"ring_back", "Ring Back", bellBack}},
	weaponIcon{Icon: Icon{"lullaby", "Lullaby", bellLullaby}},
	weaponIcon{Icon: Icon{"evening_song", "Evening Song", bellSong}},
)

// smallBell draws the bell, its handle's foot at (x, y), size times as big as
// on the weapon's picture and leaning a degrees; at 180 its mouth is down.
func smallBell(c *canvas, x, y, a, size float64) {
	at := leaning(x, y, a)
	shape := func(col uint8, uv ...float64) {
		for i := range uv {
			uv[i] *= size
		}
		c.poly(col, at(uv...)...)
	}
	p := at(0, 21.5*size)
	c.disc(p[0], p[1], 3.6*size, cream)
	shape(wood, -2.4, -12, 2.4, -12, 2.4, 1, -2.4, 1)
	shape(woodLit, -3.2, -9, 3.2, -9, 3.2, -5, -3.2, -5)
	shape(gold, -4, 0, 4, 0, 7, 3, 8, 11, 12, 20, -12, 20, -8, 11, -7, 3)
	shape(goldDark, -4, 0, -7, 3, -8, 11, -12, 20, -6, 20, -4, 11, -3.5, 3, -1, 0)
	shape(goldLight, -12.6, 17, 12.6, 17, 12.6, 21, -12.6, 21)
}

// beads draws an echo: n beads on part of an ellipse.
func beads(c *canvas, x, y, rx, ry, a0, a1 float64, n int, r float64, col uint8) {
	for i := range n {
		s, co := math.Sincos((a0 + (a1-a0)*float64(i)/float64(max(1, n-1))) * math.Pi / 180)
		c.disc(x+rx*co, y+ry*s, r, col)
	}
}

// lightBell draws a bell of light: sky, with a dashed foot.
func lightBell(c *canvas, x, top, foot, wide float64) {
	c.poly(skyDark, x-wide*0.55, top, x+wide*0.55, top, x+wide*0.78, top+6, x+wide, foot, x-wide, foot, x-wide*0.78, top+6)
	c.poly(sky, x-wide*0.55+2, top+2, x+wide*0.55-2, top+2, x+wide*0.78-2, top+7, x+wide-3, foot, x-wide+3, foot, x-wide*0.78+2, top+7)
	c.line(x-wide*0.55+3, top+5, x-wide+7, foot-6, 2.4, skyLight)
	c.band(x, foot-1, wide+2, 6, 3, 5, 175, skyDark) // the hoop at its foot
	beads(c, x, foot-1, wide, 5, 12, 168, 5, 1.6, white)
}

func bellDing(c *canvas) {
	smallBell(c, 15, 20, 135, 0.78)
	c.band(28, 32, 6, 11, 3.4, -80, 80, gold)
	beads(c, 30, 31, 13, 16, -66, 66, 6, 2.5, cream)
}

func bellBig(c *canvas) {
	c.band(24, 37, 21, 8, 3.4, 0, 359.9, sky)
	beads(c, 24, 37, 14, 4.5, 0, 330, 8, 1.7, cream)
	smallBell(c, 24, 14, 180, 0.95)
	plus(c, 40, 12, 5, 3.2, skyDark, sky)
	plus(c, 8, 18, 4, 2.8, skyDark, sky)
}

func bellOwn(c *canvas) {
	lightBell(c, 24, 5, 40, 19)
	c.disc(24, 21, 5.5, cream) // somebody small, snug inside
	c.poly(blueDark, 15, 40, 17, 28, 31, 28, 33, 40)
	c.disc(22, 21, 0.9, ink)
	c.disc(26.5, 21, 0.9, ink)
	c.line(22, 24, 26.5, 24, 1.2, ink)
	plus(c, 39, 9, 5, 3.2, cream, white)
}

func bellBack(c *canvas) {
	smallBell(c, 12, 30, 110, 0.66)
	c.band(24, 25, 7, 19, 4, -88, 88, gold)
	c.disc(41, 12, 4.6, cream) // the shot, on its way home
	c.disc(41, 12, 2.6, goldLight)
	c.line(33, 28, 40, 19, 3, cream)
	c.arrowHead(41, 17.5, 0.62, -0.78, 6, cream)
	c.line(44, 38, 34, 31, 2.6, dust)
}

func bellLullaby(c *canvas) {
	c.band(24, 38, 20, 7, 3.2, 0, 359.9, smoke)
	beads(c, 24, 38, 12, 3.6, 0, 300, 6, 1.6, cream)
	smallBell(c, 15, 12, 200, 0.82)
	zed := func(x, y, s float64) {
		c.line(x, y, x+s, y, 2.4, cream)
		c.line(x+s, y, x, y+s, 2.4, cream)
		c.line(x, y+s, x+s, y+s, 2.4, cream)
	}
	zed(34, 4, 9)
	zed(29, 18, 6)
	c.disc(41, 26, 5, goldLight) // a small moon
	c.disc(43.5, 24.5, 4.2, clear)
}

func bellSong(c *canvas) {
	c.band(24, 34, 22.5, 11.5, 3, 0, 359.9, sky)
	c.band(24, 34, 15.5, 7.5, 2.6, 0, 359.9, skyLight)
	c.band(24, 34, 9, 4, 2.4, 0, 359.9, white)
	smallBell(c, 24, 12, 180, 0.7)
	plus(c, 8, 14, 5, 3.2, skyDark, sky)
	plus(c, 40, 14, 5, 3.2, skyDark, sky)
	for i := range 3 { // one, two, three
		c.disc(16+8*float64(i), 3.5, 2, goldLight)
	}
}
