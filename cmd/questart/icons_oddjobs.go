package main

import "math"

func ghostIcon(c *canvas, x, y, k float64) {
	c.fill(cream, func(a, b float64) bool {
		u, v := (a-x)/k, (b-y)/k
		return v < 0 && math.Hypot(u, v) < 11 || v >= 0 && v < 17+2*math.Sin(u*1.2) && math.Abs(u) < 11+v*0.12
	})
	c.fill(blueLt, func(a, b float64) bool {
		u, v := (a-x)/k, (b-y)/k
		return v < -4 && v > -15 && math.Abs(u+v*0.25+1) < (v+16)*0.95
	})
	c.disc(x+4*k, y-15*k, 2.6*k, white)
}

func burglarHead(c *canvas, x, y, r float64) {
	c.disc(x, y, r, furLt)
	c.fill(steelDk, func(a, b float64) bool { return math.Hypot(a-x, b-y) <= r+0.6 && b < y-r*0.35 })
	c.rect(int(x-r), int(y-1), int(x+r), int(y+3), ink)
	for _, d := range []float64{-0.45, 0.45} {
		c.rect(int(x+d*r)-1, int(y), int(x+d*r)+1, int(y)+2, white)
	}
}

func boot(c *canvas, x, y, k float64, m col) {
	c.fill(m, func(a, b float64) bool {
		u, v := (a-x)/k, (b-y)/k
		return u > 0 && u < 10 && v > 0 && v < 19 || u >= 0 && u < 21 && v > 11 && v < 19 && !(u > 15 && math.Hypot(u-15, v-17) > 6)
	})
	c.fill(woodDk, func(a, b float64) bool {
		u, v := (a-x)/k, (b-y)/k
		return u > 0 && u < 22 && v > 18 && v < 21 && !(u > 10 && u < 12 && v > 20)
	})
	c.fill(straw, func(a, b float64) bool {
		u, v := (a-x)/k, (b-y)/k
		return u > -1 && u < 11 && v > -1 && v < 3
	})
}

func brickIcon(c *canvas, cells [][2]int, w, h int) {
	const k = 12
	x0, y0 := 24-w*k/2, 26+h*k/2
	for _, p := range cells {
		c.rect(x0+p[0]*k, y0-(p[1]+1)*k, x0+(p[0]+1)*k, y0-p[1]*k, brick)
	}
	for _, p := range cells {
		x, y := x0+p[0]*k, y0-(p[1]+1)*k
		if y > 0 && c[y-1][x+2] == none {
			c.rect(x, y, x+k, y+3, stoneLt)
		}
		if x > 0 && c[y+5][x-1] == none {
			c.rect(x, y, x+2, y+k, stoneLt)
		}
		c.rect(x+6, y+7, x+8, y+9, brickDk)
	}
	c.sparkle(43, 5, 3)
}

func stoneGuardian(c *canvas, scarfOn bool) {
	c.poly(stoneDk, 3, 48, 6, 32, 15, 27, 33, 27, 42, 32, 45, 48)
	c.oval(24, 20, 15, 17, stoneDk)
	c.oval(24, 23, 10.5, 12, stoneLt)
	c.eyes(24, 21, 5, "shut")
	c.rect(23, 23, 26, 28, stone)
	c.mouth(24, 31, "smile")
	if scarfOn {
		c.over(func(c *canvas) { c.scarf(8, 34, 40, 41); c.scarf(28, 41, 36, 48) })
	}
}

func cauldronIcon(c *canvas, y float64) {
	c.fill(iron, func(a, b float64) bool { return b > y && sq((a-24)/17)+sq((b-y-6)/14) <= 1 })
	c.rect(13, 45, 17, 48, ironDk)
	c.rect(31, 45, 35, 48, ironDk)
	c.oval(24, y, 19, 5, steelDk)
	c.oval(24, y, 16, 3.4, crust)
}

func bird(c *canvas, x, y int) {
	c.stamp(x, y, 1, []string{"..BBB..", ".BBkBy.", ".BBBB..", "bBBww..", "bbBww..", ".bBw...", "..y.y.."})
}

func init() {
	// 12. The House Went Boo
	pic("house_wobbly", func(c *canvas) {
		c.poly(violet, 11, 46, 8, 22, 36, 18, 41, 46)
		c.poly(burnt, 2, 25, 16, 5, 24, 2, 45, 19)
		c.rect(32, 1, 37, 12, brick)
		c.poly(woodDk, 20, 46, 19, 32, 28, 31, 30, 46)
		c.rect(27, 38, 29, 40, gold)
		c.rect(12, 26, 18, 32, glowWarm)
		c.rect(31, 24, 37, 30, glowWarm)
		c.rect(21, 12, 27, 18, glowWarm)
		c.rect(6, 45, 44, 47, green)
	})
	pic("door_knock", func(c *canvas) {
		c.fill(woodDk, func(x, y float64) bool { return x > 4 && x < 34 && y < 47 && (y > 17 || math.Hypot(x-19, y-17) < 15) })
		c.fill(violet, func(x, y float64) bool { return x > 7 && x < 31 && y < 47 && (y > 17 || math.Hypot(x-19, y-17) < 12) })
		c.rect(14, 8, 15, 47, night)
		c.rect(23, 8, 24, 47, night)
		c.disc(10, 28, 1.6, gold)
		c.over(func(c *canvas) {
			c.poly(teal, 48, 40, 48, 28, 36, 23, 34, 31)
			c.oval(31, 25, 6, 5.5, furLt)
			c.rect(27, 21, 32, 22, fur)
			c.rect(26, 25, 31, 26, fur)
		})
		c.line(19, 15, 16, 11, 2, cream)
		c.line(26, 14, 27, 9, 2, cream)
		c.line(33, 16, 37, 12, 2, cream)
	})
	pic("portrait_eyes", func(c *canvas) {
		c.rect(5, 2, 43, 46, gold)
		c.rect(7, 4, 41, 44, goldDk)
		c.rect(9, 6, 39, 42, teal)
		c.fill(violet, func(x, y float64) bool { return y < 42 && y > 32 && math.Abs(x-24) < 12 })
		c.oval(24, 24, 9.5, 10.5, furLt)
		c.fill(steelLt, func(x, y float64) bool { return sq((x-24)/11)+sq((y-22)/12) <= 1 && y < 18 })
		c.disc(24, 9, 4, steelLt)
		for _, x := range []int{19, 29} {
			c.disc(float64(x), 23.5, 3.8, white)
			c.rect(x+1, 22, x+4, 26, ink)
		}
		c.mouth(24, 31, "flat")
		c.arrow(37, 18, "right", glowWarm)
	})
	pic("stair_wrong", func(c *canvas) {
		for i := range 5 {
			c.rect(3+i*8, 38-i*7, 46, 46-i*7, []col{wood, woodLt}[i%2])
			c.rect(3+i*8, 38-i*7, 46, 40-i*7, redDk)
		}
		c.rect(43, 8, 46, 46, woodDk)
		c.over(func(c *canvas) { // an arrow that goes round and back
			c.arc(17, 15, 11, 4, 150, 40, gold)
			c.poly(gold, 2, 16, 13, 16, 7, 25)
		})
	})
	pic("book_sticks_out", func(c *canvas) {
		c.rect(1, 1, 47, 47, woodDk)
		c.rect(4, 4, 44, 44, burnt)
		for i, k := range []col{blue, green, violet, teal, gold, blue, violet, green} {
			x := 5 + i*5
			c.rect(x, 5+i%3, x+4, 13, k)
			c.rect(x, 36+i%2, x+4, 44, k)
			if i < 3 || i > 5 {
				c.rect(x, 18+i%3, x+4, 31, k)
			}
		}
		c.rect(2, 13, 46, 16, wood)
		c.rect(2, 31, 46, 34, wood)
		c.over(func(c *canvas) {
			c.rect(18, 15, 32, 38, red)
			c.rect(18, 15, 21, 38, redDk)
			c.rect(21, 35, 32, 37, paper)
		})
		c.stamp(23, 21, 1, picSquareDoor)
	})
	pic("lever_door", func(c *canvas) {
		c.panel(4, 2, 44, 46, iron)
		for i, p := range [][]string{picRound, picSquareDoor, picPointed} {
			x := 7 + i*12
			c.rect(x-1, 5, x+10, 16, paper)
			c.stamp(x+1, 7, 1, p)
			c.rect(x+2, 20, x+7, 42, ironDk)
			y := []int{24, 38, 24}[i]
			c.rect(x+3, min(y, 31), x+6, max(y, 31), steelLt)
			c.disc(float64(x)+4.5, float64(y), 4, []col{redLt, goldLt, redLt}[i])
		}
	})
	pic("ghost_small", func(c *canvas) {
		ghostIcon(c, 24, 24, 1.25)
		c.eyes(24, 24, 5, "open")
		c.cheeks(24, 28, 8)
		c.mouth(24, 31, "oh")
		c.over(func(c *canvas) { c.disc(37, 37, 8, steel); c.disc(37, 37, 5, steelLt); c.disc(37, 37, 2, ink) })
	})
	pic("wardrobe", func(c *canvas) {
		c.rect(3, 1, 45, 6, woodLt)
		c.rect(5, 6, 43, 45, wood)
		c.rect(6, 44, 11, 48, woodDk)
		c.rect(37, 44, 42, 48, woodDk)
		c.rect(8, 9, 23, 42, woodLt)
		c.rect(24, 9, 40, 42, burnt)
		c.rect(10, 12, 21, 24, wood)
		c.rect(10, 28, 21, 39, wood)
		c.rect(20, 25, 22, 28, gold)
		c.rect(25, 10, 40, 11, steelLt)
		c.rect(35, 11, 40, 36, blue)
		c.over(func(c *canvas) { burglarHead(c, 30, 24, 6) })
		c.rect(25, 31, 35, 42, blueDk)
		c.rect(25, 34, 35, 36, cream)
		c.rect(25, 39, 35, 41, cream)
	})
	pic("two_shy", func(c *canvas) {
		ghostIcon(c, 12, 24, 0.95)
		c.eyes(11, 27, 3, "asleep")
		c.cheeks(11, 30, 6)
		c.over(func(c *canvas) {
			c.rect(28, 28, 44, 48, blueDk)
			for y := 31; y < 48; y += 6 {
				c.rect(28, y, 44, y+3, cream)
			}
			burglarHead(c, 36, 20, 8.5)
		})
		c.cheeks(36, 25, 5)
		c.stamp(20, 3, 1, picHeart)
	})
	pic("teapot", func(c *canvas) {
		c.arc(8, 27, 8, 3, 90, 300, blue)
		c.poly(blueLt, 32, 34, 34, 24, 41, 15, 47, 15, 42, 32)
		c.oval(23, 29, 15.5, 13, blueLt)
		c.oval(23, 17, 9, 3.4, blue)
		c.disc(23, 12, 3, gold)
		c.rect(14, 41, 32, 44, blue)
		c.oval(17, 23, 4, 2.4, white)
		c.stamp(19, 27, 1, picHeart)
		c.steam(43, 3)
	})
	pic("twin_daggers", func(c *canvas) {
		for _, d := range []float64{-1, 1} {
			c.over(func(c *canvas) {
				c.poly(steel, 24-d*20, 3, 24-d*15, 4, 24+d*8, 29, 24+d*4, 33, 24-d*19, 9)
				c.poly(steelLt, 24-d*20, 3, 24-d*15, 4, 24+d*8, 29, 24+d*6, 31)
				c.line(24+d*1, 36, 24+d*11, 26, 4, gold)
				c.line(24+d*8, 33, 24+d*17, 43, 4.4, redDk)
				c.disc(24+d*18, 44, 3, gold)
			})
		}
	})

	// 13. The Soup of the Century
	pic("cook", func(c *canvas) {
		c.bust(31, giant, white)
		c.rect(13, 12, 35, 24, white)
		c.oval(15, 10, 7, 7, white)
		c.oval(33, 10, 7, 7, white)
		c.oval(24, 7, 8, 7, white)
		c.rect(13, 20, 35, 24, steelLt)
		c.eyes(24, 30, 5, "open")
		c.poly(woodDk, 24, 34, 17, 33, 11, 37, 17, 39, 24, 36, 31, 39, 37, 37, 31, 33)
		c.mouth(24, 40, "smile")
		c.over(func(c *canvas) { c.line(43, 46, 41, 24, 2.4, steel); c.oval(41, 21, 5.5, 5, steelLt) })
	})
	pic("saucepan_missing", func(c *canvas) {
		c.rect(1, 2, 47, 46, wood)
		for y := 10; y < 46; y += 9 {
			c.rect(1, y, 47, y+1, woodDk)
		}
		// Where it hung the wood is pale.
		for i := range 20 {
			a := float64(i) * math.Pi / 10
			c.disc(21+12*math.Cos(a), 30+12*math.Sin(a), 1.3, cream)
		}
		for i := range 3 {
			c.line(31+float64(i)*4, 20-float64(i)*4, 32.6+float64(i)*4, 18.4-float64(i)*4, 2.4, cream)
		}
		c.over(func(c *canvas) { c.rect(39, 3, 43, 9, iron) })
		c.stamp(17, 25, 1, []string{"..www..", ".w...w.", ".....w.", "....w..", "...w...", "...w...", ".......", "...w..."})
	})
	pic("carrot_running", func(c *canvas) {
		for i, y := range []int{17, 25, 33} {
			c.rect(1+i%2*2, y, 9, y+2, cream)
		}
		for _, p := range [][2]float64{{14, 3}, {21, 1}, {29, 1}, {36, 4}} {
			c.line(25, 13, p[0], p[1], 3.6, green)
		}
		c.fill(carrot, func(x, y float64) bool { return y > 11 && y < 41 && math.Abs(x-25) < 10.5-(y-11)*0.2 })
		c.rect(17, 33, 24, 34, carrotLt)
		c.rect(27, 36, 32, 37, carrotLt)
		c.rect(28, 14, 34, 15, carrotLt)
		c.eyes(25, 20, 4, "wide")
		c.mouth(25, 28, "grin")
		c.line(15, 27, 9, 22, 2.6, carrot)
		c.line(35, 27, 42, 31, 2.6, carrot)
		c.line(22, 40, 14, 44, 2.6, carrot)
		c.line(28, 40, 35, 43, 2.6, carrot)
		c.rect(10, 42, 16, 47, woodDk)
		c.rect(34, 41, 41, 45, woodDk)
	})
	pic("onion_crying", func(c *canvas) {
		c.line(24, 10, 19, 2, 2.6, green)
		c.line(24, 10, 29, 1, 2.6, green)
		c.oval(24, 28, 18, 15, onion)
		c.poly(onion, 14, 16, 22, 8, 26, 8, 34, 16)
		c.arc(24, 28, 15.5, 1.4, 140, 220, onionLt)
		c.arc(24, 28, 15.5, 1.4, 320, 40, onionLt)
		c.eyes(24, 26, 6, "wide")
		c.mouth(24, 35, "sad")
		c.rect(16, 31, 19, 41, waterLt)
		c.rect(29, 31, 32, 41, waterLt)
		c.oval(10, 45, 7, 2.2, waterLt)
		c.oval(38, 45, 7, 2.2, waterLt)
	})
	pic("pepper_sneeze", func(c *canvas) {
		c.line(20, 12, 23, 4, 4, greenDk)
		c.oval(13, 27, 10, 16, green)
		c.oval(27, 27, 10, 16, green)
		c.oval(20, 27, 9, 17, green)
		c.oval(12, 19, 2, 5, greenLt)
		c.line(12, 21, 17, 24, 1.6, ink)
		c.line(12, 27, 17, 24, 1.6, ink)
		c.line(28, 21, 23, 24, 1.6, ink)
		c.line(28, 27, 23, 24, 1.6, ink)
		c.over(func(c *canvas) { c.disc(20, 30, 4.6, red); c.rect(18, 27, 20, 29, redLt) })
		c.oval(20, 38, 3, 2.4, ink)
		for _, a := range []float64{-0.5, 0, 0.5} {
			c.line(38, 31+a*4, 46, 31+a*24, 2.4, cream)
		}
	})
	pic("cauldron_splash", func(c *canvas) {
		cauldronIcon(c, 27)
		c.over(func(c *canvas) {
			c.fill(carrot, func(x, y float64) bool { return y > 6 && y < 26 && math.Abs(x-24) < 1+(y-4)*0.24 })
			c.line(23, 24, 19, 30, 2, green)
		})
		c.arrow(30, 3, "down", gold)
		for _, p := range [][2]float64{{9, 18}, {15, 14}, {39, 20}, {5, 25}, {43, 26}} {
			c.disc(p[0], p[1], 2.4, crust)
		}
	})

	// 14. One Boot, Hardly Used
	pic("quartermaster", func(c *canvas) {
		c.bust(27, giant, greenDk)
		c.poly(green, 12, 20, 13, 11, 35, 11, 36, 20)
		c.rect(10, 19, 38, 22, greenDk)
		c.eyes(24, 27, 5, "open")
		for _, x := range []float64{19, 29} {
			c.arc(x, 27.5, 4.6, 1.3, 0, 0, steelDk)
		}
		c.mouth(24, 34, "flat")
		c.over(func(c *canvas) {
			c.rect(33, 25, 46, 48, paper)
			for i := range 5 {
				c.rect(35, 28+i*4, 37, 30+i*4, green)
				c.rect(38, 28+i*4, 44, 29+i*4, ink)
			}
		})
	})
	pic("footprint_left", func(c *canvas) {
		c.oval(24, 36, 20, 10, green)
		c.oval(24, 14, 20, 12, green)
		c.rect(4, 14, 44, 37, green)
		c.fill(mud, func(x, y float64) bool { return sq((x-26)/10)+sq((y-15)/13) <= 1 || sq((x-23)/8)+sq((y-38)/7) <= 1 })
		for _, y := range []int{7, 12, 17, 22, 35, 40} {
			c.fill(burnt, func(x, v float64) bool {
				return int(v) >= y && int(v) < y+2 && (sq((x-26)/8)+sq((v-15)/11) <= 1 || sq((x-23)/6)+sq((v-38)/6) <= 1)
			})
		}
	})
	pic("boot_house", func(c *canvas) {
		c.rect(33, 8, 39, 26, brick)
		c.rect(32, 7, 40, 10, stoneDk)
		c.disc(37, 3, 2.4, white)
		boot(c, 3, 4, 2, wood)
		c.disc(12, 17, 4, woodDk)
		c.disc(12, 17, 3, glowWarm)
		c.fill(teal, func(x, y float64) bool {
			return x > 19 && x < 28 && y < 41 && (y > 32 || math.Hypot(x-23.5, y-32) < 4.5)
		})
		c.rect(25, 35, 27, 37, gold)
		c.rect(33, 31, 38, 35, glowWarm)
	})
	pic("picture_house", func(c *canvas) {
		c.line(5, 13, 24, 2, 1.8, straw)
		c.line(43, 13, 24, 2, 1.8, straw)
		c.rect(1, 12, 47, 46, wood)
		c.rect(4, 15, 44, 43, cream)
		c.stamp(9, 18, 2, picTeapotHouse)
	})
	pic("sproutling_boxes", func(c *canvas) {
		c.stamp(2, 26, 2, picSproutling)
		c.stamp(26, 26, 2, picSproutling)
		c.over(func(c *canvas) {
			c.fill(steelLt, func(x, y float64) bool { return y > 12 && y < 26 && math.Abs(x-11) < 5+(y-12)*0.25 })
			c.rect(4, 23, 19, 26, steel)
		})
		c.over(func(c *canvas) {
			c.disc(35, 17, 9, redLt)
			c.arc(35, 17, 9, 2, 0, 0, red)
			for _, p := range [][2]int{{32, 14}, {36, 14}, {32, 18}, {36, 18}} {
				c.rect(p[0], p[1], p[0]+2, p[1]+2, ink)
			}
		})
	})
	pic("boot_hop", func(c *canvas) {
		boot(c, 7, 9, 1.6, wood)
		c.over(func(c *canvas) {
			c.fill(furLt, func(x, y float64) bool { return math.Hypot(x-15, y-9) < 6.5 && y < 9.5 })
			c.rect(8, 2, 22, 5, red)
			c.rect(12, 6, 14, 9, ink)
			c.rect(17, 6, 19, 9, ink)
		})
		c.arc(36, 14, 9, 2.6, 190, 350, gold)
		c.poly(gold, 40, 13, 48, 13, 44, 20)
		c.rect(8, 45, 18, 47, cream)
		c.rect(26, 45, 40, 47, cream)
	})
	pic("boots_two", func(c *canvas) {
		c.over(func(c *canvas) { boot(c, 14, 4, 1.5, woodLt) })
		c.over(func(c *canvas) { boot(c, 2, 15, 1.5, wood) })
		c.over(func(c *canvas) { c.stamp(36, 2, 1, picTick) })
	})

	// 15. The Last Brick
	pic("mason", func(c *canvas) {
		c.bust(28, giant, stoneDk)
		c.poly(woodDk, 11, 22, 14, 14, 34, 13, 37, 22)
		c.rect(9, 20, 33, 23, burnt)
		c.eyes(22, 28, 5, "open")
		c.mouth(22, 35, "smile")
		c.over(func(c *canvas) {
			c.line(39, 47, 39, 20, 2.4, wood)
			c.poly(woodLt, 29, 19, 48, 19, 44, 24, 34, 24)
			for i, p := range [][2]int{{31, 13}, {39, 13}, {35, 7}} {
				c.rect(p[0], p[1], p[0]+7, p[1]+5, []col{brick, brickDk, redLt}[i])
			}
		})
	})
	pic("brick_corner", func(c *canvas) { brickIcon(c, bricksOf[0].cells, 2, 2) })
	pic("brick_t", func(c *canvas) { brickIcon(c, bricksOf[1].cells, 3, 2) })
	pic("brick_zigzag", func(c *canvas) { brickIcon(c, bricksOf[2].cells, 3, 2) })
	pic("brick_last", func(c *canvas) {
		c.wall(1, 1, 47, 47, stone, stoneDk)
		for _, p := range bricksOf[3].cells {
			c.rect(7+p[0]*11, 41-(p[1]+1)*11, 18+p[0]*11, 41-p[1]*11, burnt)
		}
		c.sparkle(15, 14, 4)
	})
	pic("claw_print", func(c *canvas) {
		c.wall(1, 1, 47, 47, stoneLt, stone)
		for i, x := range []float64{12, 24, 36} {
			c.line(x+2, 7+math.Abs(float64(i)-1)*3, x-2, 41-math.Abs(float64(i)-1)*2, 4, stoneDk)
			c.line(x+2.4, 9+math.Abs(float64(i)-1)*3, x-1.4, 38, 1.2, ink)
		}
	})
	pic("mason_pocket", func(c *canvas) {
		c.over(func(c *canvas) { c.disc(13, 13, 8, crust); c.rect(10, 9, 12, 11, burnt); c.rect(15, 12, 17, 14, burnt) })
		c.over(func(c *canvas) {
			c.rect(20, 16, 41, 26, brick)
			c.rect(27, 9, 41, 17, brick)
			c.rect(34, 2, 41, 10, brick)
			c.rect(34, 2, 41, 4, stoneLt)
			c.rect(27, 9, 34, 11, stoneLt)
			c.rect(20, 16, 27, 18, stoneLt)
		})
		c.over(func(c *canvas) {
			c.panel(3, 20, 45, 47, giant)
			c.rect(3, 20, 45, 25, giantDk)
			for x := 6; x < 43; x += 5 {
				c.rect(x, 43, x+3, 44, cream)
			}
		})
	})

	// 16. Who Moved the Moon?
	sky := func(c *canvas) {
		c.panel(1, 1, 47, 47, night)
		for _, p := range [][2]int{{6, 8}, {41, 40}, {8, 39}, {43, 14}, {30, 5}} {
			c.px(p[0], p[1], cream)
		}
	}
	link := func(c *canvas, on int, p ...float64) {
		for i := 0; i+3 < len(p); i += 2 {
			c.line(p[i], p[i+1], p[i+2], p[i+3], 1.6, blueLt)
		}
		for i := 0; i < len(p); i += 2 {
			k := glow
			if i/2 == on {
				k = glowWarm
			}
			c.disc(p[i], p[i+1], 2.4, k)
		}
	}
	pic("stargazer", func(c *canvas) {
		c.bust(31, giant, blueDk)
		c.poly(blue, 11, 25, 27, 1, 37, 25)
		c.starAt(24, 17, 5, goldLt)
		c.rect(9, 23, 39, 26, gold)
		c.eyes(24, 30, 5, "up")
		c.poly(white, 14, 35, 34, 35, 30, 45, 24, 48, 18, 45)
		c.mouth(24, 37, "smile")
		c.sparkle(42, 9, 3)
		c.sparkle(6, 14, 2)
	})
	pic("stars_keeper", func(c *canvas) {
		sky(c)
		c.line(24, 34, 18, 44, 1.6, blueLt)
		c.line(24, 34, 30, 44, 1.6, blueLt)
		c.line(24, 22, 24, 34, 1.6, blueLt)
		c.line(24, 25, 13, 30, 1.6, blueLt)
		c.line(24, 25, 37, 18, 1.6, blueLt)
		c.arc(24, 16, 6, 1.6, 0, 0, blueLt)
		c.line(15, 11, 33, 11, 1.8, blueLt)
		c.line(19, 11, 24, 5, 1.6, blueLt)
		c.line(29, 11, 24, 5, 1.6, blueLt)
		for _, p := range [][2]float64{{24, 5}, {37, 18}, {24, 34}} {
			c.starAt(p[0], p[1], 5, glow)
		}
	})
	pic("stars_spoon", func(c *canvas) {
		sky(c)
		c.fill(blueLt, func(x, y float64) bool {
			u, v := (x-34)*0.7-(y-15)*0.7, (x-34)*0.7+(y-15)*0.7
			d := sq(u/11) + sq(v/7.4)
			return d <= 1 && d > 0.66
		})
		link(c, -1, 8, 41, 26, 23, 34, 15, 41, 8)
	})
	pic("stars_dragon", func(c *canvas) {
		sky(c)
		lines := func(p ...float64) {
			for i := 0; i+3 < len(p); i += 2 {
				c.line(p[i], p[i+1], p[i+2], p[i+3], 1.7, blueLt)
			}
		}
		// A back, with a wing folded on it, and a tail that comes round.
		lines(17, 21, 22, 14, 29, 11, 36, 13, 42, 20, 43, 29, 39, 37, 31, 41, 20, 42, 9, 40, 5, 36)
		lines(30, 20, 41, 9, 40, 19)
		// The head on its chin, an ear, and an eye that is shut.
		lines(17, 21, 14, 14, 11, 22, 4, 28, 5, 33, 15, 33, 20, 28)
		c.rect(9, 26, 13, 27, cream)
		c.px(8, 25, cream)
		c.px(13, 25, cream)
		for _, p := range [][2]float64{{5, 36}, {14, 14}, {29, 11}, {43, 29}} {
			c.starAt(p[0], p[1], 3.4, glow)
		}
		c.starAt(28, 30, 6.4, glowWarm)
	})
	pic("star_small_warm", func(c *canvas) {
		sky(c)
		c.disc(24, 25, 15, blueDk)
		c.starAt(24, 25, 14, glowWarm)
		c.starAt(24, 25, 7, glow)
	})
	pic("telescope_moon", func(c *canvas) {
		c.disc(39, 9, 8, goldLt)
		c.disc(43, 6, 6.4, none)
		c.line(19, 30, 9, 46, 3, woodDk)
		c.line(19, 30, 29, 46, 3, woodDk)
		c.line(19, 30, 19, 46, 3, wood)
		c.over(func(c *canvas) {
			c.line(5, 38, 13, 34, 5, gold)
			c.line(13, 34, 20, 30, 7.6, blue)
			c.line(20, 30, 27, 26, 10, blueDk)
			c.line(26, 26.6, 27.6, 25.7, 12, gold)
		})
	})
	pic("storm_rod", func(c *canvas) {
		c.line(8, 45, 27, 22, 4, wood)
		c.line(10, 42, 15, 36, 5, blueDk)
		c.over(func(c *canvas) {
			c.arc(33, 15, 11, 3.4, 150, 40, gold)
			c.disc(32, 16, 5.5, glowSky)
			c.disc(31, 15, 2.4, white)
		})
		c.over(func(c *canvas) { c.poly(glowSky, 42, 22, 36, 32, 41, 32, 37, 43, 47, 28, 42, 28, 46, 22) })
		c.sparkle(10, 10, 3)
	})

	// 17. The Statue That Blinked
	pic("lamp_stone", func(c *canvas) {
		c.rect(13, 42, 35, 47, stoneDk)
		c.rect(20, 28, 28, 42, stone)
		c.rect(14, 25, 34, 29, stoneLt)
		c.rect(15, 14, 33, 25, glowWarm)
		c.stamp(21, 17, 1, picFlame)
		c.rect(14, 14, 18, 25, stone)
		c.rect(30, 14, 34, 25, stone)
		c.poly(stoneDk, 8, 14, 24, 3, 40, 14)
		c.line(6, 20, 10, 20, 2.4, glowWarm)
		c.line(38, 20, 42, 20, 2.4, glowWarm)
	})
	pic("guardian_scarf", func(c *canvas) { stoneGuardian(c, true) })
	pic("silly_dance", func(c *canvas) {
		c.line(18, 33, 9, 40, 3.6, woodDk)
		c.line(28, 33, 35, 43, 3.6, woodDk)
		c.line(20, 24, 8, 16, 3.4, teal)
		c.line(29, 24, 40, 30, 3.4, teal)
		c.disc(7, 15, 2.6, furLt)
		c.disc(41, 31, 2.6, furLt)
		c.poly(teal, 18, 21, 30, 21, 31, 34, 16, 34)
		c.oval(24, 14, 7.6, 7.6, furLt)
		c.fill(red, func(x, y float64) bool { return y < 10 && math.Hypot(x-24, y-13) < 9 })
		c.eyes(24, 13, 3, "shut")
		c.mouth(24, 17, "grin")
		c.arrow(35, 4, "up", gold)
		c.rect(6, 45, 42, 47, green)
	})
	pic("bird_nose", func(c *canvas) {
		c.poly(stoneLt, 2, 2, 20, 2, 22, 14, 42, 28, 40, 35, 22, 36, 20, 47, 2, 47)
		c.rect(5, 11, 15, 13, stoneDk)
		c.rect(8, 41, 19, 43, stoneDk)
		c.over(func(c *canvas) { bird(c, 23, 9) })
		c.over(func(c *canvas) { bird(c, 31, 14) })
		c.over(func(c *canvas) { bird(c, 39, 19) })
		c.over(func(c *canvas) {
			c.oval(33, 43, 6, 3, crust)
			c.rect(30, 41, 31, 44, crustDk)
			c.rect(34, 41, 35, 44, crustDk)
		})
	})
	pic("joke", func(c *canvas) {
		c.oval(24, 19, 22, 16, cream)
		c.poly(cream, 10, 30, 8, 46, 24, 33)
		c.eyes(24, 15, 7, "shut")
		c.poly(ink, 13, 20, 35, 20, 30, 30, 18, 30)
		c.rect(16, 20, 32, 22, white)
		c.oval(24, 28, 5, 2, redLt)
	})
	pic("cinderhound_bark", func(c *canvas) {
		c.oval(17, 40, 13, 9, burnt)
		c.oval(18, 24, 13, 11, iron)
		c.poly(ironDk, 8, 18, 7, 5, 16, 14)
		c.poly(ironDk, 20, 13, 28, 5, 29, 18)
		c.poly(ironDk, 24, 22, 37, 20, 38, 25, 26, 27)
		c.poly(ironDk, 22, 31, 34, 33, 33, 37, 22, 35)
		c.poly(redLt, 24, 28, 33, 32, 33, 33, 24, 31)
		c.rect(35, 19, 39, 23, ink)
		c.rect(20, 20, 23, 23, gold)
		c.rect(9, 34, 26, 37, gold)
		c.line(42, 14, 46, 10, 2.4, cream)
		c.line(43, 25, 48, 25, 2.4, cream)
		c.line(41, 34, 45, 38, 2.4, cream)
	})
	pic("eyes_closed", func(c *canvas) {
		c.wall(1, 9, 47, 39, stoneLt, stone)
		c.arc(13, 20, 9, 3, 20, 160, ink)
		c.arc(35, 20, 9, 3, 20, 160, ink)
		for _, x := range []float64{6, 13, 20, 28, 35, 42} {
			m := 13.0
			if x > 24 {
				m = 35
			}
			c.line(m+(x-m)*0.9, 29-math.Abs(x-m)*0.3, m+(x-m)*1.2, 33-math.Abs(x-m)*0.4, 1.6, ink)
		}
	})
	pic("eye_open", func(c *canvas) {
		c.fill(white, func(x, y float64) bool { return math.Abs(y-24) < 14*(1-sq((x-24)/22)) })
		c.disc(24, 24, 9.5, teal)
		c.disc(24, 24, 5, ink)
		c.rect(25, 18, 29, 22, white)
		for _, x := range []float64{-14, -5, 5, 14} {
			c.line(24+x, 11+math.Abs(x)*0.35, 24+x*1.3, 5+math.Abs(x)*0.4, 2, cream)
		}
	})
}
