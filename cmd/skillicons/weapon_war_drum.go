package main

// The War Drum's six (docs/storyboards/war-drum.md): a square drum, and the
// squares that come out of it.
var _ = iconsOf("war_drum",
	weaponIcon{Icon: Icon{"war_drum_basic", "Boom", drumBoom}},
	weaponIcon{Icon: Icon{"march", "March!", drumMarch}},
	weaponIcon{Icon: Icon{"back_off", "Back Off!", drumBackOff}},
	weaponIcon{Icon: Icon{"drum_roll", "Drum Roll", drumRoll}},
	weaponIcon{Icon: Icon{"stomp", "Stomp", drumStomp}},
	weaponIcon{Icon: Icon{"grand_parade", "Grand Parade", drumParade}},
)

// cutSquare draws a square's edge with its corners cut, seen from a little
// above: rx and ry from its middle to a side.
func cutSquare(c *canvas, x, y, rx, ry, w float64, col uint8) {
	p := [8][2]float64{{1, -0.5}, {1, 0.5}, {0.55, 1}, {-0.55, 1}, {-1, 0.5}, {-1, -0.5}, {-0.55, -1}, {0.55, -1}}
	for i := range p {
		q := p[(i+1)%8]
		c.line(x+rx*p[i][0], y+ry*p[i][1], x+rx*q[0], y+ry*q[1], w, col)
	}
}

// smallDrum draws the drum, its skin's middle at (x, y).
func smallDrum(c *canvas, x, y, s float64) {
	at := func(uv ...float64) []float64 {
		for i := range uv {
			uv[i] *= s
			if i%2 == 0 {
				uv[i] += x
			} else {
				uv[i] += y
			}
		}
		return uv
	}
	c.poly(stave, at(-15, 0, 15, 0, 15, 12, 9, 16, -9, 16, -15, 12)...)
	for i := range 3 {
		u := -14 + 9.5*float64(i)
		a := at(u, 14, u+4.7, 5, u+9.4, 14)
		c.line(a[0], a[1], a[2], a[3], 1.6, gold)
		c.line(a[2], a[3], a[4], a[5], 1.6, gold)
	}
	c.poly(gold, at(-9, -7, 9, -7, 16, -3, 16, 2, 9, 7, -9, 7, -16, 2, -16, -3)...)
	c.poly(hide, at(-8, -5, 8, -5, 13, -2, 13, 1, 8, 5, -8, 5, -13, 1, -13, -2)...)
	m := at(0, 0)
	c.ellipse(m[0], m[1], 5*s, 2.2*s, hideLit)
}

// beater draws the drum's beater from its end to its ball.
func beater(c *canvas, x0, y0, x1, y1 float64) {
	c.line(x0, y0, x1, y1, 2.8, woodLit)
	c.disc(x1, y1, 5.2, cream)
	c.disc(x1-1.4, y1-1.4, 1.7, white)
}

// boot draws a boot that looks to the right, its sole's middle at (x, y).
func boot(c *canvas, x, y float64) {
	c.poly(cream, x-10, y-20, x+2, y-20, x+3, y-9, x+13, y-7, x+14, y-1, x-10, y-1)
	c.rect(int(x-12), int(y-23), int(x+4), int(y-18), gold)
	c.poly(goldDark, x-11, y-2, x+15, y-2, x+15, y+2, x-11, y+2)
	for i := range 3 {
		c.line(x-1, y-15+3.4*float64(i), x+3, y-15+3.4*float64(i), 1.4, gold)
	}
}

func drumBoom(c *canvas) {
	cutSquare(c, 34, 17, 11, 13, 3.6, gold)
	cutSquare(c, 34, 17, 7.6, 9.4, 2, cream)
	smallDrum(c, 18, 28, 0.95)
	beater(c, 5, 8, 17, 24)
}

func drumMarch(c *canvas) {
	cutSquare(c, 24, 36, 21, 9, 3.4, gold)
	cutSquare(c, 24, 36, 14, 5, 1.8, cream)
	boot(c, 21, 35)
	for i := range 2 { // fast
		y := 17 + 7*float64(i)
		c.line(2.5, y, 8, y, 2.2, goldLight)
	}
	c.arrowHead(44, 17, 1, 0, 8, goldLight)
}

func drumBackOff(c *canvas) {
	cutSquare(c, 24, 25, 14, 11, 3.4, gold)
	smallDrum(c, 24, 21, 0.62)
	for _, a := range [][4]float64{{4, 24, -1, 0}, {44, 24, 1, 0}, {24, 4, 0, -1}, {24, 45, 0, 1}} {
		c.arrowHead(a[0], a[1], a[2], a[3], 8, cream)
	}
}

func drumRoll(c *canvas) {
	smallDrum(c, 24, 28, 1.15)
	beater(c, 6, 5, 18, 24)
	beater(c, 42, 5, 30, 24)
	c.line(12, 4, 15, 9, 1.6, goldLight) // they are a blur
	c.line(36, 4, 33, 9, 1.6, goldLight)
	cutSquare(c, 24, 11, 5, 5, 2, gold)
}

func drumStomp(c *canvas) {
	for i := range 6 { // the ground jumps
		x, up := 1+8*i, []int{7, 3, 0, 0, 3, 7}[i]
		c.rect(x, 38-up, x+7, 46, wood)
		c.rect(x, 36-up, x+7, 40-up, leaf)
	}
	boot(c, 22, 34)
	c.line(6, 8, 6, 22, 2.4, goldLight)
	c.line(42, 6, 42, 20, 2.4, goldLight)
	c.arrowHead(6, 26, 0, 1, 7, goldLight)
	c.arrowHead(42, 24, 0, 1, 7, goldLight)
}

func drumParade(c *canvas) {
	// A little giant's tall hat and face, and the parade stick.
	c.ellipse(20, 6, 3.4, 5.4, cream)
	c.rect(10, 10, 30, 13, cream)
	c.rect(11, 13, 29, 25, gold)
	c.rect(17, 15, 23, 22, cream)
	c.rect(7, 25, 33, 28, cream)
	c.rect(11, 28, 29, 38, dustLit)
	c.rect(14, 30, 17, 33, ink)
	c.rect(23, 30, 26, 33, ink)
	c.poly(goldDark, 12, 36, 20, 34, 28, 36, 30, 39, 20, 37, 10, 39)
	c.poly(gold, 6, 46, 8, 40, 32, 40, 34, 46)
	c.line(39, 45, 39, 13, 3, woodLit)
	c.disc(39, 10, 5.4, gold)
	c.disc(37.6, 8.4, 1.8, goldLight)
}
