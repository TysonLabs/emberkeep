package main

import "math"

// slingToAxes are the icons of four weapons of later releases: the Sling,
// the Warding Bell, the Twin Daggers and the Throwing Axes, after their
// storyboards (docs/storyboards). ID is the picture's file, <id>_48.png in
// cmd/emberkeep/art. Nothing in the game shows them yet, and the command
// does not write them: see TestTheSlingToTheAxes.
var slingToAxes = []Icon{
	{"weapon_sling", "Sling", slingIcon},
	{"weapon_warding_bell", "Warding Bell", wardingBellIcon},
	{"weapon_twin_daggers", "Twin Daggers", twinDaggersIcon},
	{"weapon_throwing_axes", "Throwing Axes", throwingAxesIcon},
}

// leaning gives points placed along a line that leans a degrees from
// straight up, from (x, y): u to its right and v up it.
func leaning(x, y, a float64) func(uv ...float64) []float64 {
	s, c := math.Sincos(a * math.Pi / 180)
	return func(uv ...float64) []float64 {
		out := make([]float64, len(uv))
		for i := 0; i+1 < len(uv); i += 2 {
			u, v := uv[i], uv[i+1]
			out[i], out[i+1] = x+u*c+v*s, y+u*s-v*c
		}
		return out
	}
}

// Sling: a striped sock full of grass, hanging by a shoelace from its
// wooden toggle, with a big coat button.
func slingIcon(c *canvas) {
	c.line(23, 9, 12, 25, 2.4, dust)
	c.line(25, 9, 34, 25, 2.4, dust)
	for i := range 4 { // the plait of the lace
		t := (float64(i) + 0.5) / 4
		c.line(23-11*t, 9+16*t, 22-11*t, 10.5+16*t, 2.4, dustLit)
		c.line(25+9*t, 9+16*t, 26+9*t, 10.5+16*t, 2.4, dustLit)
	}
	c.line(24, 3.5, 24, 9, 4, woodLit)
	c.line(20.5, 3, 27.5, 3, 2, wood)
	c.line(20.5, 9.5, 27.5, 9.5, 2, wood)
	// Grass standing out of the sock.
	for _, b := range [][4]float64{{15, 25, 13.5, 18}, {19, 25, 18.5, 15.5}, {23, 25, 23.5, 17}, {27, 25, 28.5, 15}, {31, 25, 32, 19}} {
		c.line(b[0], b[1], b[2], b[3], 2, leafLight)
	}
	c.ellipse(23, 25, 11, 4, leaf)
	// The sock: a bag, and its toe to the right.
	in := func(x, y float64) bool {
		bx, by := (x-22)/13, (y-33)/11
		tx, ty := (x-36)/8.5, (y-37)/7
		return y > 25 && (bx*bx+by*by <= 1 || tx*tx+ty*ty <= 1)
	}
	c.fill(cream, in)
	c.fill(smokeDark, func(x, y float64) bool {
		if !in(x, y) {
			return false
		}
		if x > 31 { // the stripes go round the foot, and the toe is patched
			return x > 40 || x > 34 && x < 37
		}
		return int(y-27)/3%2 == 1
	})
	c.line(10.5, 26.5, 34, 26.5, 3.4, white) // the cuff
	c.line(11, 28, 33.5, 28, 1, dustLit)
	c.disc(21.5, 35, 6, wood)
	c.disc(21.5, 35, 5.2, woodLit)
	for _, h := range [][2]int{{19, 33}, {22, 33}, {19, 36}, {22, 36}} {
		c.rect(h[0], h[1], h[0]+1, h[1]+1, ink)
	}
}

// Warding Bell: a hand bell with a note cut in its side, swung so it rings
// twice: a smooth ring, then its echo in beads.
func wardingBellIcon(c *canvas) {
	at := leaning(23, 21, 200)
	shape := func(col uint8, uv ...float64) { c.poly(col, at(uv...)...) }
	spot := func(u, v, r float64, col uint8) {
		p := at(u, v)
		c.disc(p[0], p[1], r, col)
	}
	// The handle, v below 0 as the bell points down.
	shape(wood, -2, -14, 2, -14, 2, 1, -2, 1)
	for v := -10.0; v < -1; v += 4 {
		shape(woodLit, -2.8, v, 2.8, v, 2.8, v+2, -2.8, v+2)
	}
	spot(0, -15, 3.2, smokeDark)
	spot(0.7, -15.4, 1.6, smoke)
	// The clapper in its sock, then the bell over it.
	spot(0, 21.5, 3.6, cream)
	spot(0, 23, 2, smoke)
	shape(gold, -4, 0, 4, 0, 7, 3, 8, 11, 12, 20, -12, 20, -8, 11, -7, 3)
	shape(goldDark, -4, 0, -7, 3, -8, 11, -12, 20, -6, 20, -4, 11, -3.5, 3, -1, 0) // its shaded side
	shape(goldLight, -7.2, 4.4, 7.2, 4.4, 7.4, 6, -7.4, 6)
	shape(goldLight, -12.6, 18, 12.6, 18, 12.6, 21, -12.6, 21)
	// The note, upright on the screen.
	m := at(1, 11.5)
	c.ellipse(m[0]-1, m[1]+2.5, 2.8, 2.2, cream)
	c.line(m[0]+1.2, m[1]+2, m[0]+1.2, m[1]-4.5, 1.6, cream)
	c.line(m[0]+1.2, m[1]-4.5, m[0]+4, m[1]-2.5, 1.6, cream)
	// The ring and its echo.
	c.band(20, 24, 21, 21, 2.4, 325, 28, gold)
	for a := 326.0; a < 390; a += 15 {
		x, y := polar(20, 24, 25.2, a)
		if x < 46 && y > 2 {
			c.disc(x, y, 1.3, cream)
		}
	}
}

// Twin Daggers: the burglar's blade, cut like a key, over a mask with eyes
// peeping out; and the shy ghost's wisp of a blade over a ghost that hides
// its eyes.
func twinDaggersIcon(c *canvas) {
	at := leaning(14, 33, -8)
	shape := func(col uint8, uv ...float64) { c.poly(col, at(uv...)...) }
	for _, v := range []float64{5, 11, 17} { // the teeth of the key
		shape(steelDark, -7, v, -3, v, -3, v+3.4, -7, v+3.4)
	}
	shape(steel, -4, 0, 4, 0, 4, 24, 0, 30, -4, 24)
	shape(steelDark, -4, 0, -2, 0, -2, 27, -4, 24)
	shape(steelLit, 2, 0, 4, 0, 4, 24, 2, 27)
	shape(blueDark, -1.9, -9, 1.9, -9, 1.9, 0, -1.9, 0)
	ring := at(0, -9.6)
	c.band(math.Round(ring[0]), math.Round(ring[1]), 4, 4, 2, 0, 0, gold)
	c.rect(6, 28, 21, 34, blueDark)
	for _, x := range []int{8, 15} {
		c.rect(x, 30, x+3, 33, white)
		c.rect(x+2, 31, x+3, 32, ink)
	}

	at = leaning(35, 33, 8)
	wisp := func(w float64, col uint8) {
		var left, right []float64
		for v := 0.0; v <= 30; v += 3 {
			lean, wide := 1.9*math.Sin(v/4.4), w*math.Min(1, (31.5-v)/9)
			left = append(left, lean-wide, v)
			right = append([]float64{lean + wide, v}, right...)
		}
		shape(col, append(left, right...)...)
	}
	wisp(4, smokeLit)
	wisp(2.1, smoke)
	shape(smokeDark, -1.9, -9, 1.9, -9, 1.9, 0, -1.9, 0)
	tail := at(0, -10)
	c.disc(tail[0]+0.5, tail[1], 2.6, smokeLit)
	c.disc(35, 30, 7, smokeLit)
	c.rect(27, 31, 43, 34, smokeLit)
	for _, x := range []float64{-3.5, 3.5} { // both hands over its eyes
		c.disc(35+x, 29.5, 2.9, white)
		c.line(35+x, 27, 35+x, 28.4, 1, smoke) // between two fingers
		c.line(35+x-2, 32.4, 35+x+2, 32.4, 1, smokeDark)
	}
	for x := 28; x < 43; x += 5 { // the ragged hem of a ghost
		c.rect(x, 35, x+2, 36, smokeLit)
	}
	c.rect(34, 34, 35, 35, ink)
}

// Throwing Axes: a square kitchen cleaver, spinning.
func throwingAxesIcon(c *canvas) {
	for _, a := range []float64{95, 275} {
		c.band(24, 24, 22.5, 22.5, 2.6, a, a+75, gold)
		c.band(24, 24, 20.2, 20.2, 1.2, a+10, a+72, cream)
	}
	at := leaning(15.5, 37, 32)
	shape := func(col uint8, uv ...float64) { c.poly(col, at(uv...)...) }
	spot := func(u, v, r float64, col uint8) {
		p := at(u, v)
		c.disc(p[0], p[1], r, col)
	}
	// The blade, its bright edge to the right and a hole to hang it by.
	shape(steelDark, -6, 12, 10, 12, 10, 30, -6, 30)
	shape(steel, -4.5, 13, 10, 13, 10, 29, -4.5, 29)
	shape(steelLit, 8, 12, 11.5, 14, 11.5, 28, 8, 30)
	spot(-2, 26.5, 2, ink)
	// The slice of leek nobody wiped off.
	spot(2.5, 19.5, 4.6, leafDark)
	spot(2.5, 19.5, 3.6, leafLight)
	spot(2.5, 19.5, 2, leaf)
	spot(2.5, 19.5, 0.8, leafLight)
	// The handle in a tea towel, between copper caps.
	shape(cream, -2.4, -2, 2.4, -2, 2.4, 10, -2.4, 10)
	for i := range 4 {
		u, v := float64(i%2)*2.4, -2+3*float64(i)
		shape(leafDark, u-2.4, v, u, v, u, v+3, u-2.4, v+3)
	}
	shape(goldDark, -3.6, 9.5, 3.6, 9.5, 3.6, 12.5, -3.6, 12.5)
	shape(goldDark, -3.4, -2.5, 3.4, -2.5, 3.4, 0.5, -3.4, 0.5)
}
