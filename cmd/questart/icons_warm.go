package main

import "math"

func chairIcon(c *canvas, x, y int, k col, cushion col) {
	c.rect(x, y, x+4, y+40, k)
	c.rect(x, y+21, x+26, y+26, k)
	c.rect(x+22, y+26, x+26, y+40, k)
	c.rect(x+4, y+17, x+26, y+21, cushion)
	c.disc(float64(x)+2, float64(y), 3, gold)
}

func pawIcon(c *canvas, x, y float64, k col) {
	c.oval(x, y+4, 7, 5.4, k)
	for _, d := range []float64{-1, 0, 1} {
		c.line(x+d*5, y-4+math.Abs(d)*2, x+d*7.4, y-11+math.Abs(d)*3, 2.4, k)
	}
}

func flowerAt(c *canvas, x, y, r float64, k, m col) {
	for i := range 5 {
		a := float64(i)*2*math.Pi/5 - math.Pi/2
		c.disc(x+r*0.75*math.Cos(a), y+r*0.75*math.Sin(a), r*0.55, k)
	}
	c.disc(x, y, r*0.42, m)
}

func musicBox(c *canvas, y float64) {
	c.fill(woodLt, func(a, b float64) bool { return b > y && sq((a-24)/13)+sq((b-y)/17) <= 1 })
	c.oval(24, y, 14.5, 4, gold)
	c.oval(24, y, 12, 2.6, glowWarm)
	c.rect(37, int(y)+4, 43, int(y)+7, gold)
	c.rect(42, int(y), 45, int(y)+7, goldDk)
}

func dragonFace(c *canvas, x, y float64) {
	// A long head on its chin, asleep, with a smile.
	c.oval(x, y, 15, 11, gold)
	c.oval(x-15, y+4, 11, 7.4, gold)
	c.oval(x-15, y+7, 9, 4, goldLt)
	c.poly(cream, x+3, y-9, x+9, y-20, x+12, y-8)
	c.rect(int(x-24), int(y+1), int(x-22), int(y+3), ink)
	c.rect(int(x-7), int(y-2), int(x+1), int(y-1), ink)
	c.px(int(x-8), int(y-3), ink)
	c.px(int(x+1), int(y-3), ink)
	c.rect(int(x-20), int(y+7), int(x-8), int(y+8), ink)
	c.px(int(x-8), int(y+6), ink)
}

func plate(c *canvas, x, y float64, k col) {
	c.oval(x, y, 7, 2.6, white)
	c.oval(x, y-2, 4.4, 2.6, k)
}

func init() {
	// 18. A Playhouse, Please
	pic("paper_boat", func(c *canvas) {
		c.poly(white, 13, 28, 24, 6, 35, 28)
		c.poly(paper, 24, 6, 35, 28, 24, 28)
		c.poly(white, 2, 22, 13, 28, 35, 28, 46, 22, 36, 41, 12, 41)
		c.poly(paper, 24, 41, 24, 28, 35, 28, 46, 22, 36, 41)
		c.rect(2, 42, 46, 45, waterLt)
		c.rect(7, 45, 40, 47, water)
	})
	pic("room_small", func(c *canvas) {
		c.roof(1, 47, 2, 17, red)
		c.rect(5, 17, 43, 46, cream)
		c.rect(5, 43, 43, 46, wood)
		c.rect(7, 24, 17, 43, woodDk)
		c.rect(9, 26, 15, 43, wood)
		c.rect(13, 34, 15, 36, gold)
		c.rect(24, 17, 25, 22, iron)
		c.disc(24.5, 24, 3.4, glowWarm)
		c.rect(21, 35, 42, 40, blueLt)
		c.rect(35, 32, 42, 35, white)
		c.rect(20, 30, 22, 43, woodDk)
		c.rect(40, 34, 42, 43, woodDk)
	})
	pic("child_small", func(c *canvas) {
		c.rect(1, 3, 21, 47, wood)
		c.rect(4, 6, 18, 47, glowWarm)
		c.over(func(c *canvas) {
			c.oval(26, 44, 6, 3.4, giant)
			c.oval(41, 44, 6, 3.4, giant)
			c.rect(27, 28, 40, 42, blue)
			c.rect(29, 28, 31, 35, red)
			c.rect(36, 28, 38, 35, red)
			c.disc(33.5, 19, 10.5, giant)
			c.fill(wood, func(x, y float64) bool { return math.Hypot(x-33.5, y-17) < 11.5 && y < 13-1.6*math.Sin(x) })
		})
		c.eyes(33, 19, 4, "shut")
		c.mouth(33, 24, "grin")
		c.line(27, 31, 19, 24, 3, giant)
	})
	pic("child_ceiling", func(c *canvas) {
		c.rect(1, 1, 47, 6, woodDk)
		c.rect(1, 43, 47, 47, wood)
		c.line(24, 26, 24, 8, 3.4, giant)
		c.rect(17, 27, 31, 39, blue)
		c.oval(17, 40, 5, 3, giant)
		c.oval(31, 40, 5, 3, giant)
		c.over(func(c *canvas) {
			c.disc(24, 22, 8.5, giant)
			c.fill(wood, func(x, y float64) bool { return math.Hypot(x-24, y-20) < 9.5 && y < 17-1.4*math.Sin(x) })
		})
		c.eyes(24, 21, 3, "up")
		c.mouth(24, 26, "smile")
		c.line(17, 11, 14, 14, 2, cream)
		c.line(31, 11, 34, 14, 2, cream)
	})
	pic("drawing", func(c *canvas) {
		c.rect(1, 6, 47, 42, paper)
		c.stamp(8, 14, 2, picDrawing)
		for _, x := range []int{1, 39} {
			c.rect(x, 4, x+8, 9, goldLt)
		}
	})

	// 19. Window Box Wars
	pic("gardener_hat", func(c *canvas) {
		c.oval(24, 35, 23, 8, strawDk)
		c.oval(24, 33, 23, 8, straw)
		c.poly(goldLt, 13, 33, 15, 11, 33, 11, 35, 33)
		c.oval(24, 11, 9, 4, goldLt)
		c.oval(24, 33, 11, 3, goldLt)
		c.rect(13, 25, 35, 32, greenDk)
		for i, k := range []col{redLt, white, violetLt} {
			c.over(func(c *canvas) { flowerAt(c, float64(14+i*10), 29, 5, k, gold) })
		}
	})
	pic("flowers_window", func(c *canvas) {
		c.rect(6, 1, 42, 32, wood)
		c.rect(9, 4, 23, 29, waterLt)
		c.rect(25, 4, 39, 29, waterLt)
		c.rect(9, 15, 39, 17, wood)
		c.rect(3, 34, 45, 46, brick)
		c.rect(3, 34, 45, 37, stoneLt)
		for i, k := range []col{redLt, goldLt, violetLt, white} {
			x := 8 + i*11
			c.rect(x-1, 26, x+1, 34, green)
			flowerAt(c, float64(x), 25, 6, k, []col{goldLt, crust, goldLt, gold}[i])
		}
	})
	pic("gardener_nose", func(c *canvas) {
		c.oval(24, 14, 21, 16, giant)
		c.poly(straw, 0, 0, 48, 0, 48, 6, 36, 9, 12, 9, 0, 6)
		c.eyes(24, 15, 11, "shut")
		c.cheeks(24, 20, 15)
		c.over(func(c *canvas) {
			c.oval(24, 20, 6, 8, giant)
			c.oval(24, 25, 9, 5, giant)
		})
		c.rect(19, 26, 22, 28, burnt)
		c.rect(26, 26, 29, 28, burnt)
		c.rect(23, 42, 25, 48, green)
		c.over(func(c *canvas) { flowerAt(c, 24, 39, 7, redLt, goldLt) })
		c.arc(12, 36, 5, 1.6, 250, 60, cream)
		c.arc(36, 36, 5, 1.6, 120, 290, cream)
	})
	pic("ribbon_first", func(c *canvas) {
		c.poly(blueDk, 12, 24, 21, 28, 17, 47, 12, 41, 6, 44)
		c.poly(blueDk, 36, 24, 27, 28, 31, 47, 36, 41, 42, 44)
		for i := range 12 {
			a := float64(i) * math.Pi / 6
			c.disc(24+12*math.Cos(a), 18+12*math.Sin(a), 4.4, []col{blue, blueLt}[i%2])
		}
		c.disc(24, 18, 12, blue)
		c.disc(24, 18, 9.5, goldLt)
		c.stamp(20, 14, 1, plain(picStar, 'D'))
	})

	// 20. A Reasonably Large Chair
	pic("chair_giant", func(c *canvas) {
		chairIcon(c, 15, 5, wood, red)
		c.rect(15, 5, 19, 24, wood)
		c.keeper(8, 46)
		c.arrow(33, 4, "up", gold)
	})
	pic("captain_sits", func(c *canvas) {
		chairIcon(c, 7, 5, wood, red)
		c.over(func(c *canvas) {
			c.rect(13, 14, 24, 28, blue)
			c.rect(13, 25, 32, 30, blueDk)
			c.rect(27, 28, 32, 42, blueDk)
			c.rect(27, 41, 37, 45, burnt)
			c.disc(19, 9, 7, giant)
			c.fill(steelDk, func(x, y float64) bool { return math.Hypot(x-19, y-8) < 7.4 && y < 5 })
		})
		c.rect(21, 8, 23, 9, ink)
		c.rect(20, 11, 25, 12, ink)
		c.over(func(c *canvas) {
			c.fill(ink, func(x, y float64) bool { return sq((x-40)/6)+sq((y-38)/9) <= 1 })
			c.rect(33, 44, 47, 47, goldDk)
		})
		c.over(func(c *canvas) { bird(c, 36, 22) })
	})
	pic("sit_beside", func(c *canvas) {
		c.rect(2, 34, 46, 38, wood)
		c.rect(6, 38, 10, 47, woodDk)
		c.rect(38, 38, 42, 47, woodDk)
		c.over(func(c *canvas) {
			c.rect(6, 17, 24, 35, blue)
			c.disc(15, 11, 8, giant)
			c.rect(8, 1, 22, 9, ink)
			c.rect(6, 8, 24, 10, goldDk)
		})
		c.eyes(15, 13, 3, "shut")
		c.over(func(c *canvas) {
			c.rect(31, 26, 39, 35, teal)
			c.disc(35, 21, 5, furLt)
			c.rect(29, 15, 41, 18, red)
			c.rect(31, 12, 39, 16, red)
		})
		c.eyes(35, 21, 2, "open")
		c.stamp(25, 3, 1, picHeart)
	})
	pic("trophy_stand", func(c *canvas) {
		c.rect(2, 34, 17, 46, wood)
		c.rect(16, 26, 32, 46, woodLt)
		c.rect(31, 37, 46, 46, wood)
		for _, b := range [][3]int{{1, 32, 17}, {15, 24, 33}, {31, 35, 47}} {
			c.rect(b[0], b[1], b[2], b[1]+3, gold)
		}
		c.over(func(c *canvas) {
			c.poly(goldLt, 17, 4, 31, 4, 29, 14, 24, 17, 19, 14)
			c.arc(17, 8, 4.5, 1.8, 90, 270, goldLt)
			c.arc(31, 8, 4.5, 1.8, 270, 90, goldLt)
			c.rect(22, 16, 26, 21, gold)
			c.rect(19, 21, 29, 24, gold)
		})
		c.over(func(c *canvas) { c.starAt(8, 25, 7, redLt) })
		c.over(func(c *canvas) { c.disc(39, 29, 5, blueLt) })
		c.starAt(24, 9, 4, white)
	})

	// 21. Who Took the Blankets?
	pic("blanket_missing", func(c *canvas) {
		c.rect(2, 2, 46, 46, woodDk)
		c.rect(5, 5, 43, 43, burnt)
		for i := range 2 {
			y := 22 + i*20
			c.rect(3, y, 45, y+4, wood)
			for x := 7; x < 40; x += 10 {
				c.rect(x, y+1, x+6, y+5, cream)
			}
		}
		// Where a blanket was.
		for x := 11; x < 37; x += 6 {
			c.rect(x, 9, x+3, 10, cream)
			c.rect(x, 20, x+3, 21, cream)
		}
		for y := 10; y < 20; y += 5 {
			c.rect(10, y, 11, y+3, cream)
			c.rect(37, y, 38, y+3, cream)
		}
		c.stamp(21, 11, 1, []string{".www.", "w...w", "...w.", "..w..", ".....", "..w.."})
		c.over(func(c *canvas) { c.oval(34, 38, 6, 3, redLt) })
	})
	pic("suspects", func(c *canvas) {
		for i, k := range []col{violet, woodDk, blue, straw, white, teal} {
			x, y := 9+i%3*15, 14+i/3*23
			c.over(func(c *canvas) {
				c.disc(float64(x), float64(y), 6.6, giant)
				c.fill(k, func(a, b float64) bool { return b < float64(y)-2 && math.Hypot(a-float64(x), b-float64(y)+3) < 7 })
				c.rect(x-8, y-4, x+8, y-2, k)
			})
			c.eyes(x, y, 2, "open")
			c.rect(x-2, y+3, x+2, y+4, ink)
		}
		c.over(func(c *canvas) { c.arc(28, 27, 11, 3, 0, 0, gold); c.line(36, 35, 44, 44, 4.4, wood) })
	})
	pic("wool_thread", func(c *canvas) {
		for i := range 44 {
			f := float64(i)
			c.disc(8+f*0.75, 34+9*math.Sin(f/6.4), 1.6, redLt)
		}
		c.over(func(c *canvas) { c.disc(12, 16, 9, redLt) })
		for i := range 3 {
			c.arc(8+float64(i)*3, 22, 11, 1.2, 230, 320, red)
		}
		for _, p := range [][2]int{{21, 41}, {41, 27}} {
			c.sparkle(p[0], p[1], 3)
		}
		c.arrow(33, 8, "right", gold)
	})
	pic("wool_ball", func(c *canvas) {
		c.line(30, 41, 46, 45, 2.6, redLt)
		c.disc(22, 24, 19, redLt)
		for i := range 5 {
			f := float64(i)
			c.fill(red, func(x, y float64) bool {
				d := math.Hypot(x-22, y-24)
				return d < 18 && math.Abs(math.Hypot(x-4, y-46)-(16+f*7)) < 0.8 && x+y < 52
			})
			c.fill(red, func(x, y float64) bool {
				d := math.Hypot(x-22, y-24)
				return d < 18 && math.Abs(math.Hypot(x-44, y-8)-(16+f*6)) < 0.8 && x+y >= 52
			})
		}
		c.oval(14, 13, 4, 2.6, pink)
	})
	pic("newt_tangled", func(c *canvas) {
		c.line(34, 42, 45, 33, 4.4, teal)
		c.oval(24, 36, 14, 10, teal)
		c.oval(24, 19, 15, 11, tealLt)
		c.disc(14, 9, 5, tealLt)
		c.disc(34, 9, 5, tealLt)
		c.disc(14, 9, 3, white)
		c.disc(34, 9, 3, white)
		c.rect(13, 8, 15, 11, ink)
		c.rect(33, 8, 35, 11, ink)
		c.mouth(24, 21, "smile")
		for _, l := range [][4]float64{{9, 29, 38, 33}, {10, 40, 38, 31}, {11, 33, 37, 42}, {9, 16, 37, 27}, {24, 27, 30, 46}} {
			c.line(l[0], l[1], l[2], l[3], 2.4, redLt)
		}
		c.over(func(c *canvas) { c.disc(8, 41, 5, redLt); c.rect(5, 40, 11, 41, red) })
	})
	pic("hole_woolly", func(c *canvas) {
		c.wall(1, 1, 47, 47, stone, stoneDk)
		c.oval(24, 27, 20, 21, redLt)
		for i := range 16 {
			a := float64(i) * math.Pi / 8
			c.disc(24+18*math.Cos(a), 27+19*math.Sin(a), 2.6, pink)
		}
		c.oval(24, 27, 15, 16, burnt)
		c.fill(redDk, func(x, y float64) bool { return sq((x-24)/15)+sq((y-27)/16) <= 1 && y > 32+5*(1-sq((x-24)/12)) })
	})
	pic("letters_eleven", func(c *canvas) {
		for i, p := range [][2]int{{4, 28}, {25, 28}, {14, 16}} {
			c.over(func(c *canvas) {
				x, y := p[0], p[1]
				c.rect(x, y, x+20, y+16, []col{paper, cream, paper}[i])
				c.line(float64(x)+1, float64(y)+1, float64(x)+10, float64(y)+9, 1.4, paperDk)
				c.line(float64(x)+19, float64(y)+1, float64(x)+10, float64(y)+9, 1.4, paperDk)
			})
		}
		c.over(func(c *canvas) { pawIcon(c, 24, 11, gold) })
	})
	pic("question_kind", func(c *canvas) {
		c.pip(12, 35, 9)
		c.over(func(c *canvas) { c.oval(30, 15, 17, 14, cream); c.poly(cream, 22, 24, 17, 33, 31, 27) })
		c.stamp(23, 7, 2, []string{".kkk..", "k...k.", "....k.", "...k..", "..k...", "......", "..k..."})
		c.stamp(35, 28, 1, picHeart)
	})
	pic("cape_blanket", func(c *canvas) {
		c.poly(redLt, 17, 9, 31, 9, 44, 44, 4, 44)
		c.poly(redDk, 24, 13, 29, 45, 19, 45)
		c.rect(14, 6, 34, 12, red)
		for _, y := range []int{34, 39} {
			c.fill(cream, func(x, v float64) bool {
				return int(v) >= y && int(v) < y+3 && math.Abs(x-24) < 7+(v-9)*0.37 && math.Abs(x-24) > (v-13)*0.16
			})
		}
		c.over(func(c *canvas) { c.disc(24, 13, 5, gold); c.rect(22, 11, 24, 13, ink); c.rect(25, 14, 27, 16, ink) })
	})

	// 22. The Careful Scratches
	pic("claw_card", func(c *canvas) {
		c.rect(7, 2, 41, 46, glowWarm)
		c.rect(9, 4, 39, 44, paper)
		c.rect(12, 8, 32, 11, teal)
		c.stamp(11, 18, 3, picClaw)
		c.sparkle(43, 6, 3)
	})
	pic("doormat_giant", func(c *canvas) {
		c.rect(1, 9, 47, 41, straw)
		for x := 2; x < 47; x += 4 {
			c.rect(x, 6, x+2, 9, strawDk)
			c.rect(x, 41, x+2, 44, strawDk)
		}
		c.rect(3, 11, 45, 39, greenDk)
		c.rect(5, 13, 43, 37, goldLt)
		for _, x := range []float64{14.5, 33.5} {
			c.oval(x, 30, 6.4, 5, fur)
			for _, d := range []float64{-1, 0, 1} {
				c.oval(x+d*5.4, 20.5+math.Abs(d)*2, 2, 3, fur)
			}
		}
	})
	pic("claw_high", func(c *canvas) {
		c.wall(1, 1, 47, 47, stone, stoneDk)
		c.fill(burnt, func(x, y float64) bool { return x > 13 && x < 35 && (y > 34 || math.Hypot(x-24, y-34) < 11) })
		for _, x := range []float64{15, 24, 33} {
			c.line(x+2, 3, x-1, 17, 2.4, glowWarm)
		}
		c.over(func(c *canvas) { c.arrow(2, 22, "up", gold) })
	})
	pic("chimney_wrong", func(c *canvas) {
		c.rect(10, 32, 38, 47, brick)
		c.rect(10, 38, 38, 39, brickDk)
		c.rect(20, 32, 21, 38, brickDk)
		c.rect(29, 39, 30, 47, brickDk)
		c.rect(7, 29, 41, 33, stoneLt)
		c.poly(carrot, 18, 25, 13, 6, 35, 6, 30, 25)
		c.rect(12, 3, 36, 8, carrotLt)
		c.rect(15, 24, 33, 29, carrotLt)
		for x := 16; x < 33; x += 6 {
			c.rect(x, 27, x+3, 29, burnt)
		}
		c.arc(39, 16, 8, 2.4, 270, 80, gold)
		c.poly(gold, 34, 21, 41, 19, 40, 27)
	})
	pic("roof_lamps", func(c *canvas) {
		c.poly(red, 0, 47, 14, 29, 28, 47)
		c.poly(redDk, 20, 47, 34, 23, 48, 47)
		for i, p := range [][2]int{{14, 29}, {34, 23}} {
			x, y := p[0], p[1]
			c.over(func(c *canvas) {
				c.rect(x-1, y-7, x+1, y+2, iron)
				c.rect(x-4, y-17, x+4, y-7, []col{glowWarm, waterLt}[i])
				c.poly(gold, float64(x-6), float64(y-16), float64(x), float64(y-22), float64(x+6), float64(y-16))
			})
		}
		c.line(5, 16, 2, 13, 2, glowWarm)
		c.line(22, 16, 25, 13, 2, glowWarm)
		c.sparkle(25, 6, 2)
	})
	pic("door_latch", func(c *canvas) {
		c.rect(1, 1, 47, 47, wood)
		for x := 11; x < 47; x += 12 {
			c.rect(x, 1, x+1, 47, woodDk)
		}
		c.disc(25, 25, 17, fur)
		c.over(func(c *canvas) {
			c.rect(12, 19, 19, 31, gold)
			c.rect(33, 19, 39, 31, gold)
			c.rect(12, 23, 38, 27, goldLt)
			c.disc(24, 21, 3, goldLt)
		})
	})

	// 23. The Lullaby
	pic("song_line", func(c *canvas) {
		c.oval(17, 26, 14, 15, giant)
		c.fill(wood, func(x, y float64) bool { return sq((x-17)/15)+sq((y-24)/16) <= 1 && y < 17 })
		c.eyes(17, 24, 5, "asleep")
		c.cheeks(17, 28, 9)
		c.oval(17, 34, 3.4, 4, ink)
		c.over(func(c *canvas) {
			c.stamp(32, 5, 2, []string{".kkkkk", ".k...k", ".k...k", "kk..kk", "kk..kk"})
		})
		c.stamp(32, 5, 2, []string{".GGGGG", ".G...G", ".G...G", "GG..GG", "GG..GG"})
		c.over(func(c *canvas) {
			c.rect(36, 27, 43, 45, blueLt)
			c.disc(39.5, 23, 2.6, glowWarm)
			c.rect(33, 44, 46, 47, gold)
		})
	})
	pic("candles_six", func(c *canvas) {
		for i, g := range signs {
			x := 2 + i*7
			h := 6 + g.high*3/4
			c.rect(x, 43-h, x+6, 43, g.c)
			c.rect(x, 43-h, x+2, 43, cream)
			c.rect(x+2, 40-h, x+4, 43-h, ink)
			c.disc(float64(x)+3, float64(38-h), 2.2, glowWarm)
		}
		c.rect(1, 43, 47, 47, woodDk)
	})
	pic("song_all", func(c *canvas) {
		c.rect(1, 6, 47, 42, paper)
		c.rect(0, 4, 48, 7, wood)
		c.rect(0, 41, 48, 44, wood)
		for i, p := range [][]string{picGate, picFire, picFlower, picBook, picFeet, picBell} {
			c.stamp(3+i%4*11, 10+i/4*15, 1, p)
		}
		c.rect(27, 26, 36, 35, paperDk)
		c.sparkle(41, 31, 4)
	})
	pic("music_box", func(c *canvas) {
		musicBox(c, 27)
		c.fill(fur, func(x, y float64) bool { return sq((x-24)/14.5)+sq((y-26)/15) <= 1 && y < 25 })
		for y := 13; y < 25; y += 4 {
			c.fill(woodDk, func(a, b float64) bool {
				return int(b) == y+int(a)%6/3 && sq((a-24)/14)+sq((b-26)/14) <= 1
			})
		}
		c.rect(22, 6, 26, 13, woodDk)
		c.stamp(4, 4, 1, []string{".GGGGG", ".G...G", ".G...G", "GG..GG", "GG..GG"})
		c.stamp(38, 8, 1, []string{".GGGGG", ".G...G", ".G...G", "GG..GG", "GG..GG"})
	})
	pic("well_song", func(c *canvas) {
		c.oval(24, 31, 18, 5, stoneLt)
		c.wall(6, 31, 42, 46, stone, stoneDk)
		c.oval(24, 31, 18, 5, stoneLt)
		c.oval(24, 31, 14, 3.4, night)
		for i, p := range [][]string{picFire, picBell, picFlower} {
			x, y := 3+i*16, []int{10, 3, 10}[i]
			c.over(func(c *canvas) { c.rect(x-1, y-1, x+11, y+11, glowWarm); c.rect(x, y, x+10, y+10, night) })
			c.stamp(x, y, 1, p)
		}
	})
	pic("song_whole", func(c *canvas) {
		c.disc(24, 24, 23, night)
		c.arc(24, 24, 23, 2, 0, 0, glowWarm)
		c.stamp(7, 6, 4, picHands[3:])
		c.over(func(c *canvas) { c.disc(24, 19, 7.6, glow); c.disc(24, 19, 4.4, white) })
		for i := range 5 {
			a := math.Pi + float64(i)*math.Pi/4
			c.line(24+10.5*math.Cos(a), 19+10.5*math.Sin(a), 24+13.5*math.Cos(a), 19+13.5*math.Sin(a), 2, glowWarm)
		}
	})

	// 24. The Warm Thing Under the Mountain
	pic("giants_table", func(c *canvas) {
		for i, k := range []col{violet, blue, straw, white} {
			x := 7 + i*11
			c.over(func(c *canvas) {
				c.rect(x-6, 21, x+6, 32, []col{violet, blue, green, white}[i])
				c.disc(float64(x), 16, 6, giant)
				c.fill(k, func(a, b float64) bool { return b < 13 && math.Hypot(a-float64(x), b-13) < 7 })
			})
			c.eyes(x, 16, 2, "open")
			c.rect(x-1, 19, x+2, 20, ink)
		}
		c.over(func(c *canvas) {
			c.rect(1, 30, 47, 36, woodLt)
			c.rect(5, 36, 9, 47, wood)
			c.rect(39, 36, 43, 47, wood)
		})
		c.keeper(24, 47)
	})
	pic("ember_root", func(c *canvas) {
		c.poly(wood, 14, 2, 34, 2, 31, 22, 45, 46, 34, 44, 27, 34, 24, 47, 19, 34, 10, 44, 2, 45, 17, 22)
		c.line(22, 3, 21, 24, 1.6, woodDk)
		c.line(29, 4, 28, 20, 1.6, woodDk)
		c.line(25, 7, 25, 22, 2.4, glowWarm)
		c.line(25, 22, 15, 37, 2.4, glowWarm)
		c.line(25, 22, 36, 39, 2.4, glowWarm)
		c.line(25, 22, 24, 39, 2.4, glow)
		c.disc(25, 21, 4.4, glow)
	})
	pic("borrowed_pile", func(c *canvas) {
		for i, k := range []col{redLt, blueLt, cream, greenLt} {
			c.panel(5, 40-i*6, 43, 47-i*6, k)
		}
		c.over(func(c *canvas) {
			c.rect(12, 9, 33, 23, steel)
			c.rect(11, 8, 34, 11, steelLt)
			c.line(33, 13, 46, 11, 3, iron)
		})
		c.over(func(c *canvas) {
			c.rect(14, 26, 31, 41, paper)
			c.line(22.5, 38, 22.5, 31, 2.4, green)
			c.poly(green, 17, 32, 22.5, 27, 28, 32)
		})
	})
	pic("tiptoe", func(c *canvas) {
		c.over(func(c *canvas) { dragonFace(c, 28, 34) })
		c.over(func(c *canvas) {
			c.rect(10, 9, 16, 18, teal)
			c.rect(9, 2, 17, 9, furLt)
			c.rect(8, 0, 18, 3, red)
			c.rect(14, 4, 16, 6, ink)
			c.rect(9, 17, 12, 24, woodDk)
			c.rect(14, 17, 17, 22, woodDk)
			c.rect(16, 11, 21, 13, furLt)
		})
		c.zed(37, 2, 2)
		c.zed(30, 10, 1)
	})
	pic("egg_blankets", func(c *canvas) {
		c.bigEgg(24, 22, 13.5, 14)
		for i, k := range []col{tealLt, redLt, cream, blueLt} {
			c.fill(k, func(x, y float64) bool {
				y0 := 21 + float64(i)*6 + 2*math.Sin(x/9+float64(i)*2)
				return y > y0 && y < y0+8 && math.Abs(x-24) < 16+float64(i)*1.7 && y < 46
			})
		}
		c.over(func(c *canvas) { c.disc(31, 33, 5.4, gold); c.rect(28, 31, 30, 33, ink); c.rect(32, 34, 34, 36, ink) })
	})
	pic("egg_tap", func(c *canvas) {
		c.bigEgg(20, 28, 15, 17)
		c.over(func(c *canvas) {
			c.poly(teal, 48, 36, 48, 25, 42, 23, 40, 32)
			c.oval(39, 27, 4.4, 4.6, furLt)
			c.line(38, 25, 32, 23, 3, furLt)
		})
		c.line(29, 15, 27, 10, 2, cream)
		c.line(34, 16, 36, 11, 2, cream)
		c.line(38, 18, 42, 15, 2, cream)
	})
	pic("blanket_tuck", func(c *canvas) {
		c.bigEgg(24, 20, 13, 15)
		c.panel(4, 24, 44, 46, redLt)
		c.rect(4, 24, 44, 29, cream)
		for x := 12; x < 44; x += 9 {
			c.rect(x, 30, x+1, 46, red)
		}
		c.over(func(c *canvas) { c.oval(11, 26, 7, 5, furLt); c.rect(7, 22, 8, 27, fur); c.rect(11, 21, 12, 26, fur) })
		c.over(func(c *canvas) { c.oval(37, 26, 7, 5, furLt); c.rect(36, 21, 37, 26, fur); c.rect(40, 22, 41, 27, fur) })
	})
	pic("footprints_giant", func(c *canvas) {
		for i, p := range [][3]float64{{14, 32, 1}, {33, 24, 1}} {
			_ = i
			c.oval(p[0], p[1]-4, 8, 11, goldLt)
			c.oval(p[0], p[1]+11, 6, 5, goldLt)
		}
		for i, p := range [][2]float64{{5, 12}, {13, 6}, {23, 4}, {42, 7}, {44, 41}, {25, 44}} {
			c.oval(p[0], p[1], 2, 2.8, []col{cream, cream}[i%2])
			c.px(int(p[0])-2, int(p[1])-4, cream)
			c.px(int(p[0]), int(p[1])-5, cream)
			c.px(int(p[0])+1, int(p[1])-4, cream)
		}
	})
	pic("old_keeper_lantern", func(c *canvas) {
		c.arc(24, 9, 7, 2.6, 180, 360, iron)
		c.poly(gold, 9, 17, 24, 6, 39, 17)
		c.rect(9, 16, 39, 19, goldDk)
		c.rect(12, 19, 36, 41, glowWarm)
		c.stamp(17, 22, 2, plain(picFlame, 'G'))
		c.rect(11, 19, 14, 41, iron)
		c.rect(34, 19, 37, 41, iron)
		c.rect(8, 41, 40, 46, goldDk)
		for _, d := range []float64{-1, 1} {
			c.line(24+d*18, 26, 24+d*22, 24, 2.2, glowWarm)
			c.line(24+d*18, 34, 24+d*22, 36, 2.2, glowWarm)
		}
	})

	// 25. A Seat at the Table
	pic("soup_ready", func(c *canvas) {
		cauldronIcon(c, 23)
		c.over(func(c *canvas) { c.line(29, 23, 40, 5, 3, woodLt) })
		c.steam(14, 6)
		c.steam(22, 3)
		c.steam(31, 8)
		c.over(func(c *canvas) { c.stamp(28, 32, 2, picTick) })
	})
	pic("tureen_wheels", func(c *canvas) {
		c.fill(cream, func(x, y float64) bool { return y > 19 && sq((x-26)/18)+sq((y-19)/17) <= 1 })
		c.fill(blueLt, func(x, y float64) bool { return y > 24 && y < 28 && sq((x-26)/18)+sq((y-19)/17) <= 1 })
		c.oval(26, 19, 19.5, 4.6, white)
		c.oval(26, 19, 16.5, 3, crust)
		c.rect(8, 36, 44, 39, wood)
		c.line(9, 37, 2, 22, 2.6, woodLt)
		for _, x := range []float64{14, 38} {
			c.over(func(c *canvas) { c.disc(x, 41, 5.6, woodDk); c.disc(x, 41, 2, gold) })
		}
		c.steam(20, 5)
		c.steam(30, 4)
	})
	pic("feast_doors", func(c *canvas) {
		c.fill(stone, func(x, y float64) bool { return x > 1 && x < 47 && (y > 22 || math.Hypot(x-24, y-22) < 22) })
		c.fill(glowWarm, func(x, y float64) bool { return x > 7 && x < 41 && y < 47 && (y > 22 || math.Hypot(x-24, y-22) < 17) })
		c.fill(glow, func(x, y float64) bool { return x > 15 && x < 33 && y < 47 && (y > 24 || math.Hypot(x-24, y-24) < 9) })
		c.poly(wood, 7, 14, 14, 11, 14, 47, 7, 47)
		c.poly(wood, 41, 14, 34, 11, 34, 47, 41, 47)
		c.rect(12, 28, 14, 31, gold)
		c.rect(34, 28, 36, 31, gold)
		c.keeper(24, 46)
	})
	pic("table_round", func(c *canvas) {
		c.oval(24, 28, 22, 13, woodLt)
		c.oval(24, 26, 20, 11, cream)
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			x, y := 24+19*math.Cos(a), 24+15*math.Sin(a)
			c.over(func(c *canvas) {
				c.disc(x, y, 4.6, []col{giant, furLt}[i%2])
				c.fill([]col{violet, red, blue, teal}[i%4], func(p, q float64) bool { return q < y-1 && math.Hypot(p-x, q-y+1) < 4.8 })
			})
			if math.Sin(a) < 0.5 {
				c.px(int(x)-2, int(y)+1, ink)
				c.px(int(x)+1, int(y)+1, ink)
			}
		}
		plate(c, 18, 25, crust)
		plate(c, 31, 25, redLt)
	})
	pic("soup_bowl", func(c *canvas) {
		c.fill(cream, func(x, y float64) bool { return y > 24 && sq((x-24)/19)+sq((y-24)/18) <= 1 })
		c.fill(blueLt, func(x, y float64) bool { return y > 30 && y < 34 && sq((x-24)/19)+sq((y-24)/18) <= 1 })
		c.rect(16, 41, 32, 45, cream)
		c.oval(24, 24, 21, 5.4, white)
		c.oval(24, 24, 18, 3.6, crust)
		c.rect(14, 23, 18, 25, carrot)
		c.rect(26, 24, 29, 26, greenLt)
		c.over(func(c *canvas) { c.line(33, 23, 43, 7, 2.8, woodLt) })
		c.steam(13, 9)
		c.steam(23, 7)
	})
	pic("lantern_table", func(c *canvas) {
		c.rect(1, 36, 47, 41, woodLt)
		c.rect(5, 41, 9, 48, wood)
		c.rect(39, 41, 43, 48, wood)
		c.arc(24, 8, 6, 2.2, 180, 360, iron)
		c.poly(gold, 13, 15, 24, 6, 35, 15)
		c.rect(15, 15, 33, 33, glowWarm)
		c.stamp(17, 17, 2, plain(picFlame, 'G'))
		c.rect(14, 15, 17, 33, iron)
		c.rect(31, 15, 34, 33, iron)
		c.rect(12, 32, 36, 36, goldDk)
		plate(c, 7, 34, crust)
		plate(c, 41, 34, redLt)
	})
	pic("chair_keeper", func(c *canvas) {
		c.rect(9, 4, 39, 30, wood)
		c.rect(12, 7, 36, 28, woodLt)
		c.disc(10, 4, 3.4, gold)
		c.disc(38, 4, 3.4, gold)
		c.stamp(17, 10, 2, picFlame)
		c.rect(6, 28, 42, 34, teal)
		c.rect(6, 28, 42, 30, tealLt)
		c.rect(6, 34, 42, 38, wood)
		c.rect(8, 38, 13, 48, woodDk)
		c.rect(35, 38, 40, 48, woodDk)
	})
	pic("otter", func(c *canvas) {
		c.bust(24, fur, fur)
		c.disc(10, 15, 3, fur)
		c.disc(38, 15, 3, fur)
		c.oval(24, 21, 15, 12, fur)
		c.oval(24, 27, 11, 6.4, furLt)
		c.eyes(24, 18, 7, "open")
		c.oval(24, 22.5, 4, 2.4, ink)
		c.rect(23, 25, 25, 27, ink)
		c.mouth(24, 28, "smile")
		for _, d := range []float64{-1, 1} {
			c.line(24+d*9, 25, 24+d*21, 22, 1.2, cream)
			c.line(24+d*9, 27, 24+d*21, 27, 1.2, cream)
			c.line(24+d*9, 29, 24+d*20, 32, 1.2, cream)
		}
		c.over(func(c *canvas) { c.poly(white, 11, 35, 37, 35, 31, 47, 17, 47) })
		c.over(func(c *canvas) { c.line(43, 47, 42, 40, 2.4, steel); c.oval(42, 37, 3.4, 4.4, steelLt) })
	})
}
