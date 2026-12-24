package main

import "math"

// The Herb Satchel's pictures (#468, docs/storyboards/herb-satchel.md):
// vine greens and cream, and sky blue with a plus for what mends.
var _ = iconsOf("herb_satchel",
	weaponIcon{Icon: Icon{"herb_satchel_basic", "Seed Toss", seedToss}},
	weaponIcon{Icon: Icon{"tea_time", "Tea Time", teaTime}},
	weaponIcon{Icon: Icon{"quick_sip", "Quick Sip", quickSip}},
	weaponIcon{Icon: Icon{"stinky_cloud", "Stinky Cloud", stinkyCloud}},
	weaponIcon{Icon: Icon{"vine_hug", "Vine Hug", vineHug}},
	weaponIcon{Icon: Icon{"big_bloom", "Big Bloom", bigBloom}},
)

// weed draws the very polite weed's face, r wide, with two leaves on top.
func weed(c *canvas, x, y, r float64) {
	c.line(x, y-r*0.6, x, y-r*1.6, 2, leafDark)
	c.ellipse(x-r*0.6, y-r*1.6, r*0.65, r*0.35, leaf)
	c.ellipse(x+r*0.6, y-r*1.7, r*0.65, r*0.35, leafLight)
	c.disc(x, y, r, leafDark)
	c.disc(x-0.4, y-0.6, r-1.3, leaf)
	c.ellipse(x-r*0.35, y-r*0.5, r*0.3, r*0.2, leafLight)
	e := r * 0.38
	c.disc(x-e, y, max(1.2, r*0.16), ink)
	c.disc(x+e, y, max(1.2, r*0.16), ink)
	c.band(x, y+r*0.15, r*0.4, r*0.4, 1.4, 20, 160, ink)
}

// flower draws a cream flower with a gold heart.
func flower(c *canvas, x, y, r float64) {
	for i := range 8 {
		px, py := polar(x, y, r*0.66, float64(i)*45)
		c.disc(px, py, r*0.36, dustLit)
	}
	for i := range 8 {
		px, py := polar(x, y, r*0.62, float64(i)*45)
		c.disc(px-0.3, py-0.5, r*0.29, cream)
	}
	c.disc(x, y, r*0.36, goldDark)
	c.disc(x-0.3, y-0.4, r*0.28, gold)
	c.disc(x-0.8, y-1, r*0.12, goldLight)
}

// steam draws a curl that rises from (x, y), w thick.
func steam(c *canvas, x, y, h, w float64, col uint8) {
	const steps = 12
	at := func(i int) (float64, float64) {
		u := float64(i) / steps
		return x + 2*math.Sin(u*2*math.Pi), y - h*u
	}
	for i := range steps {
		x0, y0 := at(i)
		x1, y1 := at(i + 1)
		c.line(x0, y0, x1, y1, w, col)
	}
}

// Seed Toss: the trowel, and three seeds thrown from it.
func seedToss(c *canvas) {
	c.line(7, 41, 15, 33, 5, wood)
	c.line(7, 40, 14, 33, 1.5, woodLit)
	c.line(15, 33, 20, 28, 2.5, steelDark)
	c.poly(steelDark, 16, 25, 26, 34, 35, 23, 34, 13, 25, 14)
	c.poly(steel, 18, 25, 26, 32, 33, 22, 33, 15, 25, 16)
	c.line(22, 26, 31, 17, 1.4, steelLit)
	for _, s := range [][2]float64{{41, 28}, {41, 10}, {25, 6}} {
		c.disc(s[0], s[1], 3.6, goldDark)
		c.disc(s[0]-0.5, s[1]-0.6, 2.4, goldLight)
		c.line(s[0]-7, s[1]+5, s[0]-5, s[1]+3.6, 1.4, cream)
	}
	c.ellipse(41, 6, 2.6, 1.6, leaf)
}

// Tea Time: a round teapot steaming on a sky circle, with its plus.
func teaTime(c *canvas) {
	c.ellipse(24, 40, 20, 5.5, skyDark)
	c.ellipse(24, 39.4, 17, 4, sky)
	c.band(11, 28, 6, 6.5, 2.6, 60, 300, gold)
	c.poly(dustLit, 34, 29, 44, 18, 45, 22, 37, 35)
	c.poly(cream, 34, 27, 43, 18, 44, 20, 36, 32)
	c.ellipse(24, 29, 13, 10.5, dustLit)
	c.ellipse(23.5, 28.2, 12, 9.5, cream)
	c.ellipse(24, 19, 6, 2, goldDark)
	c.ellipse(24, 18.4, 5, 1.6, gold)
	c.disc(24, 15.6, 2, gold)
	plus(c, 23.5, 28.5, 5, 3, skyDark, sky)
	steam(c, 14, 13, 9, 2.4, cream)
	steam(c, 34, 13, 9, 2.4, cream)
}

// Quick Sip: one cup, very full, with two straws of steam and a plus.
func quickSip(c *canvas) {
	c.ellipse(23, 42, 14, 3, dust)
	c.ellipse(23, 41.4, 12, 2, dustLit)
	c.band(36, 29, 6, 6, 2.6, 270, 95, cream)
	c.poly(dustLit, 9, 21, 37, 21, 31, 40, 15, 40)
	c.poly(cream, 9, 21, 32, 21, 27, 39, 16, 39)
	c.ellipse(23, 21, 14, 4, cream)
	c.ellipse(23, 21.4, 12, 2.8, goldDark)
	c.ellipse(22, 21.6, 9, 1.6, amber)
	plus(c, 23, 31, 4.5, 3, skyDark, sky)
	steam(c, 16, 15, 11, 2.4, cream)
	steam(c, 28, 15, 11, 2.4, cream)
}

// Stinky Cloud: a sour green cloud with its smell curling up, and the
// little jar it came out of.
func stinkyCloud(c *canvas) {
	puffs := [][3]float64{{14, 27, 7.5}, {24, 23, 9}, {35, 25, 8.5}, {41, 30, 5}, {21, 32, 6}, {32, 32, 6.5}}
	for _, p := range puffs {
		c.disc(p[0], p[1], p[2], leaf)
	}
	for _, p := range puffs {
		c.disc(p[0]-0.5, p[1]-1, p[2]-1.8, leafLight)
	}
	c.disc(22, 20, 3.5, cream)
	c.disc(34, 22, 2.6, cream)
	for i, x := range []float64{14, 25, 36} {
		steam(c, x, []float64{17, 12, 14}[i], 9, 2.4, leafLight)
	}
	c.disc(11, 39, 5.5, steelDark)
	c.disc(11, 39, 4.3, leaf)
	c.rect(8, 32, 13, 34, steelLit)
	c.line(18, 43, 23, 43, 3.4, wood)
	c.line(18, 42.4, 23, 42.4, 1, woodLit)
}

// Vine Hug: two vines round and round, and the weed that is so sorry.
func vineHug(c *canvas) {
	c.ellipse(24, 41, 19, 4, goldDark)
	c.ellipse(24, 40.6, 16, 2.8, goldLight)
	c.band(24, 35, 17, 5.5, 3.6, 0, 0, leafDark)
	c.band(24, 34.4, 16.4, 5, 2, 0, 0, leaf)
	weed(c, 24, 23.5, 10)
	c.band(24, 29, 15, 5, 3.6, 0, 180, leafDark)
	c.band(24, 28.4, 14.4, 4.6, 2, 5, 175, leafLight)
	c.ellipse(7, 26, 3.5, 2, leaf)
	c.ellipse(41, 27, 3.5, 2, leaf)
}

// Big Bloom: a flower wider than its leaves, over a sky circle.
func bigBloom(c *canvas) {
	c.ellipse(24, 41, 19, 4.5, skyDark)
	c.ellipse(24, 40.4, 16, 3, sky)
	c.line(24, 26, 24, 40, 3.4, leafDark)
	c.line(23.5, 26, 23.5, 39, 1.4, leaf)
	c.ellipse(16, 36, 6, 2.4, leaf)
	c.ellipse(32, 35, 6, 2.4, leaf)
	flower(c, 24, 18, 15)
	plus(c, 9, 32, 3.6, 2.6, sky, skyLight)
	plus(c, 40, 32, 3.6, 2.6, sky, skyLight)
}
