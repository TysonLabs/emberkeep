package main

// The pictures of the keepsakes that quests give (data/gear/keepsakes.json,
// #466), as the skills' icons are drawn: 48 x 48, one dark outline, no words.
// The reward screen of a quest and the inventory show them. The files are
// cmd/emberkeep/art/quest/<id>_48.png; "go test ./cmd/skillicons -run
// TestTheKeepsakePictures -write-keepsakes" writes them again.

// KeepsakeIcons are the pictures, each with its keepsake's id.
var KeepsakeIcons = []Icon{
	{"gardeners_boots", "Gardener's Boots", gardenersBoots},
	{"borrowed_boo", "Borrowed Boo", borrowedBoo},
	{"night_light", "Night-Light", nightLight},
	{"lullaby", "The Lullaby", lullabyBox},
	{"egg_warmer", "Egg-Warmer", eggWarmer},
	{"captains_whistle", "Captain's Whistle", captainsWhistle},
}

// Gardener's Boots: a pair of green boots, and flowers where they stood.
func gardenersBoots(c *canvas) {
	boot := func(x, y float64) {
		c.poly(leafDark, x, y, x+12, y, x+12, y+17, x+19, y+20, x+20, y+27, x-1, y+27)
		c.poly(leaf, x+2, y+3, x+9, y+3, x+9, y+18, x+16, y+21, x+17, y+24, x+1, y+24)
		c.line(x+3.5, y+6, x+3.5, y+17, 2, leafLight)
		c.line(x, y+1.5, x+12, y+1.5, 4, goldDark)
		c.line(x, y+1, x+11.5, y+1, 2, gold)
		c.line(x, y+27, x+19, y+27, 3, wood)
	}
	boot(8, 6)
	boot(23, 11)
	flower(c, 7, 39, 5.5)
	flower(c, 41, 14, 5)
	c.line(12, 43, 17, 40, 2.4, leaf)
	c.sparkle(40, 5, 2)
}

// Borrowed Boo: a very small ghost with a lender's tag on a string.
func borrowedBoo(c *canvas) {
	body := func(in float64, col uint8) {
		c.ellipse(22, 19, 14-in, 14-in, col)
		c.poly(col, 8+in, 19, 36-in, 19, 38-in, 40-in, 33, 36-in, 28.5, 42-in, 23.5, 37-in, 18, 42-in, 13, 37-in, 6+in, 41-in)
	}
	body(0, smoke)
	body(1.8, smokeLit)
	c.ellipse(17, 12, 4, 2.5, white)
	c.ellipse(17, 20, 2.3, 3.2, ink)
	c.ellipse(27, 20, 2.3, 3.2, ink)
	c.px(16, 18, white)
	c.px(26, 18, white)
	c.ellipse(22, 27.5, 2.6, 3, ink) // boo!
	c.ellipse(12.5, 25, 2.2, 1.5, qPink)
	c.ellipse(31.5, 25, 2.2, 1.5, qPink)
	c.line(33, 28, 38, 31, 1.4, wood)
	c.poly(goldDark, 34, 33, 39, 29, 45, 33, 45, 44, 34, 44)
	c.poly(goldLight, 36, 34, 39, 31, 43, 34, 43, 42, 36, 42)
	c.disc(39.5, 34, 1.3, wood)
	c.line(38, 38, 41.5, 38, 1.2, goldDark)
	c.line(38, 40.5, 41.5, 40.5, 1.2, goldDark)
}

// Night-Light: a round glass lamp with a star in it, in its own warm glow.
func nightLight(c *canvas) {
	for i := range 8 {
		x0, y0 := polar(24, 21, 17.5, float64(i)*45+22.5)
		x1, y1 := polar(24, 21, 19.8, float64(i)*45+22.5)
		c.line(x0, y0, x1, y1, 2, goldLight)
	}
	c.band(24, 9, 5, 5, 2, 0, 0, gold)
	c.disc(24, 21, 13.5, goldDark)
	c.disc(24, 21, 12, amber)
	c.disc(23.5, 20.5, 9.5, goldLight)
	c.disc(23.5, 20.5, 6.5, cream)
	star := make([]float64, 0, 20)
	for i := range 10 {
		r := 7.4
		if i%2 == 1 {
			r = 3.1
		}
		x, y := polar(24, 21, r, float64(i)*36-90)
		star = append(star, x, y)
	}
	c.poly(gold, star...)
	c.band(24, 21, 11, 11, 1.6, 190, 250, white)
	c.poly(wood, 16, 34, 32, 34, 36, 43, 12, 43)
	c.poly(woodLit, 18, 35.5, 30, 35.5, 32, 39, 16, 39)
	c.line(14, 34, 34, 34, 2.6, gold)
}

// The Lullaby: a moon asleep, and the three notes that it hums.
func lullabyBox(c *canvas) {
	c.disc(20, 26, 17, goldDark)
	c.disc(20, 25.5, 15.6, goldLight)
	c.fill(clear, func(x, y float64) bool { return (x-29)*(x-29)+(y-19)*(y-19) <= 13*13 })
	c.band(12.5, 26, 3, 3, 1.4, 10, 170, ink) // its shut eye
	c.band(16, 32, 3.2, 3.2, 1.4, 20, 120, ink)
	c.ellipse(9.5, 31, 2, 1.5, qPink)
	note := func(x, y float64, col uint8) {
		c.line(x+2.2, y, x+2.2, y-9, 1.8, col)
		c.line(x+2.2, y-9, x+6, y-6.5, 2.2, col)
		c.ellipse(x, y, 3.1, 2.4, col)
	}
	note(27, 26, smoke)
	note(37, 32, sky)
	note(35, 16, cream)
	c.sparkle(24, 6, 2)
}

// Egg-Warmer: an egg in a knitted hat, with a bobble on top.
func eggWarmer(c *canvas) {
	c.ellipse(24, 28, 14.5, 16.5, dust)
	c.ellipse(23.5, 27.5, 13, 15, cream)
	c.ellipse(19, 36, 2, 1.5, gold)
	c.ellipse(29, 39, 1.6, 1.2, gold)
	c.ellipse(31, 34, 1.6, 1.3, gold)
	c.fill(smokeDark, func(x, y float64) bool {
		dx, dy := (x-24)/16, (y-28)/19
		return y < 28 && dx*dx+dy*dy <= 1
	})
	for i := range 3 { // stripes
		c.fill([]uint8{smoke, cream, smoke}[i], func(x, y float64) bool {
			dx, dy := (x-24)/14.5, (y-28)/17.4
			wave := 1.2 * float64(int(x/3)%2)
			return dx*dx+dy*dy <= 1 && y+wave > 12+float64(i)*4.6 && y+wave < 15.4+float64(i)*4.6
		})
	}
	c.poly(goldDark, 7, 25, 41, 25, 41, 31, 7, 31)
	for x := 8; x < 40; x += 4 {
		c.rect(x, 26, x+2, 29, gold)
	}
	c.disc(24, 8.5, 5, goldDark)
	c.disc(23.6, 8, 3.8, goldLight)
}

// Captain's Whistle: a gold whistle on a blue ribbon, and its toot.
func captainsWhistle(c *canvas) {
	c.line(11, 24, 8, 12, 3.4, blueDark)
	c.line(8, 12, 18, 6, 3.4, blueDark)
	c.line(18, 6, 26, 10, 3.4, blueDark)
	c.line(11, 24, 8.4, 12.4, 1.6, blue)
	c.line(8.4, 12.4, 18, 6.4, 1.6, blue)
	c.line(18, 6.4, 25, 10, 1.6, blue)
	c.disc(18, 31, 12.5, goldDark)
	c.poly(goldDark, 16, 18.5, 44, 18.5, 44, 28, 27, 28)
	c.disc(17.6, 30.4, 10.8, gold)
	c.poly(gold, 16, 20, 42.5, 20, 42.5, 26, 27, 26)
	c.line(18, 21.4, 41, 21.4, 1.8, goldLight)
	c.band(17.6, 30.4, 9, 9, 2, 180, 260, goldLight)
	c.rect(25, 18, 30, 23, wood) // its mouth
	c.disc(17.6, 31, 4.6, wood)
	c.disc(18.4, 31.8, 2.8, woodLit) // the pea
	c.disc(11, 22, 2.4, steel)
	for _, a := range []float64{-85, -45, -5} {
		x0, y0 := polar(32, 16, 5.5, a)
		x1, y1 := polar(32, 16, 11, a)
		c.line(x0, y0, x1, y1, 2, cream)
	}
}
