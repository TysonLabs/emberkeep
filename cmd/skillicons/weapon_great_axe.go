package main

import "math"

// The Great Axe's pictures (#469, docs/storyboards/great-axe.md): the axe with
// a spoon's bowl, and what each skill makes happen, in gold, the ground's
// colours and, for a mend, sky blue with a plus.
var _ = iconsOf("great_axe",
	weaponIcon{Icon: Icon{"great_axe_basic", "Sweep", axeSweep}},
	weaponIcon{Icon: Icon{"big_chop", "Big Chop", axeBigChop}},
	weaponIcon{Icon: Icon{"second_helping", "Second Helping", axeSecondHelping}},
	weaponIcon{Icon: Icon{"hook_and_haul", "Hook and Haul", axeHookAndHaul}},
	weaponIcon{Icon: Icon{"round_and_round", "Round and Round", axeRoundAndRound}},
	weaponIcon{Icon: Icon{"ground_breaker", "Ground Breaker", axeGroundBreaker}},
)

// spoonAxe draws the axe with its head's middle at (cx, cy), leaning lean
// degrees clockwise from upright, k times as big as its own picture, with a
// handle so long.
func spoonAxe(c *canvas, cx, cy, lean, k, handle float64) {
	at := turned(cx, cy, lean)
	in := func(x, y float64) (float64, float64) { u, v := at(x, y); return u / k, v / k }
	bar := func(x0, x1, y0, y1 float64, col uint8) {
		c.fill(col, func(x, y float64) bool { u, v := in(x, y); return u >= x0 && u < x1 && v >= y0 && v < y1 })
	}
	bar(-2.2, 2.2, -handle, -8, woodLit)
	bar(0.4, 2.2, -handle, -8, wood)
	bar(-3.4, 3.4, -15.5, -12.5, gold)
	crescent := func(out float64, col uint8) {
		c.fill(col, func(x, y float64) bool {
			u, v := in(x, y)
			u = math.Abs(u)
			return u > 4 && u < out-v*v/26 && math.Abs(v) < 3.5+9*math.Pow(math.Max(0, (u-4)/12), 1.3)
		})
	}
	crescent(17, steelLit)
	crescent(14, steel)
	bowl := func(rx, ry float64, col uint8) {
		c.fill(col, func(x, y float64) bool { u, v := in(x, y); return u*u/rx/rx+v*v/ry/ry <= 1 })
	}
	bowl(7.6, 11, ink)
	bowl(6.8, 10.2, steelLit)
	bowl(4.2, 7.2, hollow)
}

// axeClods draws cubes of ground thrown up, each at x, y and so wide.
func axeClods(c *canvas, all ...[3]int) {
	for _, d := range all {
		x, y, w := d[0], d[1], d[2]
		x0, y0 := x-w/2, y-w/2
		c.rect(x0-1, y0-1, x0+w, y0+w, ink)
		c.rect(x0, y0, x0+w-1, y0+w-1, dust)
		c.rect(x0, y0, x0+w-1, y0+w/3, leaf)
	}
}

// Sweep: the axe at the end of a broad gold sweep.
func axeSweep(c *canvas) {
	c.band(22, 30, 21, 21, 6, 185, 330, gold)
	c.band(22, 30, 21, 21, 2, 200, 330, cream)
	spoonAxe(c, 32, 21, 58, 0.8, 38)
}

// Big Chop: the axe straight down in the ground, and a wave of cubes.
func axeBigChop(c *canvas) {
	c.line(3, 44, 45, 44, 3, goldDark)
	axeClods(c, [3]int{35, 38, 7}, [3]int{43, 41, 5}, [3]int{40, 29, 5})
	c.band(20, 34, 19, 30, 3, 270, 335, gold)
	spoonAxe(c, 17, 30, 168, 0.85, 34)
}

// Second Helping: the bowl full of sky blue, with a plus over it.
func axeSecondHelping(c *canvas) {
	spoonAxe(c, 19, 27, 48, 0.95, 32)
	c.ellipse(19, 26, 5, 6.5, sky)
	c.ellipse(17.5, 24, 1.8, 2.4, skyLight)
	for _, w := range []float64{7, 4} {
		col := uint8(ink)
		if w == 4 {
			col = sky
		}
		c.line(38, 9, 38, 18, w, col)
		c.line(33.5, 13.5, 42.5, 13.5, w, col)
	}
	c.disc(29, 14, 2, skyLight)
}

// Hook and Haul: a rope of light with a crescent hook, and an arrow home.
func axeHookAndHaul(c *canvas) {
	for i := range 5 {
		x := 4 + 5.5*float64(i)
		col := uint8(gold)
		if i%2 == 1 {
			col = cream
		}
		c.line(x, 17+2*math.Sin(float64(i)*1.6), x+4.5, 17+2*math.Sin(float64(i)*1.6+1.4), 3.4, col)
	}
	c.band(29, 17, 15, 14, 5, 285, 75, steelLit)
	c.band(29, 17, 12, 11, 3, 290, 70, steelDark)
	c.poly(gold, 6, 37, 17, 28, 17, 33.5, 42, 33.5, 42, 40.5, 17, 40.5, 17, 46)
	c.poly(goldLight, 10, 36.6, 15.5, 32, 15.5, 35.2, 40, 35.2, 40, 36.6)
}

// Round and Round: the axe across the middle of two curls of gold.
func axeRoundAndRound(c *canvas) {
	c.band(24, 25, 22, 19, 5, 200, 330, gold)
	c.band(24, 25, 22, 19, 5, 20, 150, gold)
	c.band(24, 25, 21, 18, 1.6, 215, 325, cream)
	c.band(24, 25, 21, 18, 1.6, 35, 145, cream)
	c.poly(gold, 40, 8, 47, 19, 35, 19)
	c.poly(gold, 8, 42, 1, 31, 13, 31)
	spoonAxe(c, 28, 21, 45, 0.68, 32)
}

// Ground Breaker: the axe comes down, and the ground jumps on both sides.
func axeGroundBreaker(c *canvas) {
	c.ellipse(24, 42, 22, 5.5, goldDark)
	c.ellipse(24, 42, 17, 3.6, gold)
	axeClods(c, [3]int{7, 33, 7}, [3]int{41, 33, 7}, [3]int{4, 20, 5}, [3]int{44, 20, 5}, [3]int{13, 41, 5}, [3]int{36, 41, 5})
	spoonAxe(c, 24, 28, 180, 0.8, 34)
}
