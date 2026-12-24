package main

import "math"

func bookIcon(c *canvas, x, y int, cover, edge col) {
	c.rect(x, y, x+26, y+32, cover)
	c.rect(x, y, x+4, y+32, edge)
	c.rect(x+4, y+28, x+26, y+31, paper)
	c.rect(x+25, y+1, x+26, y+30, paper)
}

func anvil(c *canvas, y int, k, light col) {
	c.rect(10, y, 42, y+7, k)
	c.poly(k, 10, float64(y), 2, float64(y)+1, 10, float64(y)+6)
	c.rect(10, y, 42, y+2, light)
	c.rect(19, y+7, 33, y+13, k)
	c.rect(13, y+13, 39, y+18, k)
}

func noteCoin(c *canvas, p []string) {
	c.stamp(6, 3, 4, p)
	c.sparkle(43, 6, 3)
	c.sparkle(4, 42, 2)
}

func bigNoteSheet(c *canvas) { c.sheetOf(6, 3, 42, 45) }

func init() {
	// 7. Slightly Overdue
	pic("key_gold", func(c *canvas) {
		c.arc(14, 15, 11, 5, 0, 0, gold)
		c.arc(14, 15, 11, 2, 180, 290, goldLt)
		c.line(21, 22, 40, 41, 5, gold)
		c.line(32, 35, 38, 29, 4.5, gold)
		c.line(37, 40, 43, 34, 4.5, gold)
		c.line(21, 21, 39, 39, 1.5, goldLt)
		c.sparkle(38, 9, 4)
	})
	pic("librarian", func(c *canvas) {
		c.bust(32, giant, violet)
		for i, k := range []col{red, teal, gold, blue} {
			x := 13 + []int{0, 2, -1, 1}[i]
			c.rect(x, 18-i*5, x+21, 23-i*5, k)
			c.rect(x+17, 19-i*5, x+21, 22-i*5, paper)
		}
		c.eyes(24, 32, 5, "open")
		for _, x := range []float64{19, 29} {
			c.arc(x, 32.5, 5, 1.4, 0, 0, ink)
		}
		c.rect(23, 32, 25, 33, ink)
		c.mouth(24, 39, "smile")
	})
	pic("book_flying", func(c *canvas) {
		for _, d := range []float64{-1, 1} {
			c.poly(cream, 24+d*3, 26, 24+d*19, 8, 24+d*22, 20, 24+d*15, 22, 24+d*17, 28, 24+d*8, 30)
			c.poly(paperDk, 24+d*8, 24, 24+d*19, 10, 24+d*20, 13, 24+d*9, 26)
		}
		c.over(func(c *canvas) {
			c.rect(14, 18, 34, 44, red)
			c.rect(14, 18, 17, 44, redDk)
			c.rect(17, 41, 34, 43, paper)
			c.eyes(26, 27, 4, "wide")
			c.mouth(26, 35, "oh")
		})
	})
	pic("book_asleep", func(c *canvas) {
		c.panel(2, 28, 46, 44, teal)
		c.rect(6, 33, 46, 41, paper)
		c.rect(6, 36, 46, 37, paperDk)
		c.eyes(18, 33, 5, "asleep")
		c.over(func(c *canvas) { c.stamp(13, 6, 2, picCat) })
		c.zed(37, 4, 2)
		c.zed(33, 16, 1)
	})
	pic("book_shelf", func(c *canvas) {
		c.rect(2, 2, 46, 46, woodDk)
		c.rect(5, 5, 43, 21, burnt)
		c.rect(5, 26, 43, 42, burnt)
		for i, k := range []col{red, blue, goldLt, green} {
			c.rect(6+i*5, 8+i%2*2, 10+i*5, 21, k)
		}
		c.rect(30, 7, 41, 21, paperDk) // the empty place, with its picture
		c.stamp(30, 9, 1, picShip)
		for i, k := range []col{violetLt, tealLt, redLt} {
			c.rect(28+i*5, 28+i%2*2, 32+i*5, 42, k)
		}
		c.rect(7, 28, 18, 42, paperDk)
		c.stamp(7, 30, 1, picFrog)
		c.rect(2, 21, 46, 26, wood)
	})
	pic("lock_gold", func(c *canvas) {
		for _, x := range []int{3, 12, 32, 41} {
			c.rect(x, 1, x+4, 47, steelDk)
			c.rect(x, 1, x+1, 47, steelLt)
		}
		c.over(func(c *canvas) {
			c.arc(24, 18, 11, 4, 180, 360, steelLt)
			c.rect(13, 17, 17, 24, steelLt)
			c.rect(31, 17, 35, 24, steelLt)
			c.panel(9, 22, 39, 44, gold)
			c.rect(11, 23, 37, 25, goldLt)
			c.disc(24, 31, 3.4, ink)
			c.rect(23, 32, 26, 40, ink)
		})
	})
	pic("book_glowing", func(c *canvas) {
		for i := range 8 {
			a := float64(i)*math.Pi/4 + 0.4
			c.line(24+17*math.Cos(a), 24+17*math.Sin(a), 24+22*math.Cos(a), 24+22*math.Sin(a), 2.5, glowWarm)
		}
		c.over(func(c *canvas) {
			c.rect(12, 8, 36, 40, gold)
			c.rect(12, 8, 15, 40, goldDk)
			c.rect(15, 37, 36, 39, paper)
			c.rect(17, 12, 34, 34, night)
			c.bigEgg(25.5, 25, 6, 6.6)
		})
	})

	// 8. A Fork Until It Is a Spoon
	pic("smith", func(c *canvas) {
		c.bust(23, giant, wood)
		c.poly(burnt, 12, 25, 15, 27, 24, 28, 33, 27, 36, 25, 34, 34, 24, 39, 14, 34)
		c.poly(iron, 12, 18, 13, 11, 24, 8, 35, 11, 36, 18)
		c.rect(11, 16, 37, 19, ironDk)
		c.eyes(24, 23, 5, "open")
		c.rect(16, 20, 21, 21, burnt)
		c.rect(27, 20, 32, 21, burnt)
		c.rect(20, 31, 28, 32, cream)
		c.over(func(c *canvas) {
			c.line(41, 46, 41, 22, 3, woodLt)
			c.rect(35, 15, 47, 24, steel)
			c.rect(35, 15, 47, 17, steelLt)
		})
	})
	pic("cinderhound_asleep", func(c *canvas) {
		c.oval(26, 33, 19, 11, burnt)
		c.oval(28, 29, 13, 6, ironDk)
		c.over(func(c *canvas) {
			c.oval(15, 33, 11, 8.5, iron)
			c.poly(ironDk, 8, 28, 8, 19, 15, 26)
			c.poly(ironDk, 17, 26, 23, 19, 23, 29)
			c.rect(3, 34, 7, 37, ink)
			c.eyes(15, 32, 5, "asleep")
		})
		c.line(44, 36, 30, 43, 4, ironDk)
		c.line(32, 43, 26, 43, 3, gold)
		c.zed(27, 5, 2)
		c.zed(38, 13, 1)
	})
	pic("furnace_lit", func(c *canvas) {
		c.rect(31, 1, 41, 14, stoneDk)
		c.wall(4, 11, 44, 46, stone, stoneDk)
		c.rect(2, 9, 46, 13, stoneLt)
		c.fill(burnt, func(x, y float64) bool { return x > 12 && x < 36 && y < 44 && (y > 28 || math.Hypot(x-24, y-28) < 12) })
		c.stamp(17, 21, 2, picFlame)
		c.poly(gold, 15, 43, 13, 34, 19, 38, 24, 22, 30, 37, 35, 33, 33, 43)
		c.poly(goldLt, 19, 43, 24, 30, 29, 43)
		c.rect(12, 41, 36, 44, woodDk)
	})
	pic("anvil_glow", func(c *canvas) {
		anvil(c, 25, iron, steel)
		c.over(func(c *canvas) { c.rect(18, 19, 33, 25, glowWarm); c.rect(20, 20, 31, 22, glow) })
		c.over(func(c *canvas) {
			c.line(27, 14, 44, 3, 3, woodLt)
			c.line(20, 8, 28, 18, 8, steel)
		})
		c.sparkle(9, 16, 3)
		c.sparkle(40, 18, 2)
	})
	pic("iron_sledge", func(c *canvas) {
		for i, p := range [][2]int{{9, 25}, {19, 25}, {14, 17}, {29, 25}, {24, 17}} {
			c.rect(p[0], p[1], p[0]+9, p[1]+7, []col{steel, steelDk}[i%2])
			c.rect(p[0], p[1], p[0]+9, p[1]+2, steelLt)
		}
		c.rect(5, 32, 42, 36, wood)
		c.rect(9, 36, 12, 41, woodDk)
		c.rect(33, 36, 36, 41, woodDk)
		c.line(3, 42, 39, 42, 3, steelLt)
		c.line(39, 42, 45, 35, 3, steelLt)
		c.line(42, 33, 46, 22, 1.6, straw)
	})
	pic("anvil_glow_big", func(c *canvas) {
		anvil(c, 29, iron, steel)
		c.over(func(c *canvas) {
			for _, d := range []float64{-1, 1} {
				c.poly(glowWarm, 24+d*2, 10, 24+d*13, 2, 24+d*20, 9, 24+d*20, 20, 24+d*13, 28, 24+d*2, 20)
				c.poly(glow, 24+d*13, 2, 24+d*20, 9, 24+d*20, 20, 24+d*13, 28, 24+d*16, 15)
			}
			c.rect(20, 8, 28, 30, goldDk)
		})
		c.sparkle(5, 35, 2)
		c.sparkle(43, 37, 2)
	})
	pic("great_axe", func(c *canvas) {
		c.rect(22, 5, 26, 46, wood)
		c.rect(22, 35, 26, 43, redDk)
		c.over(func(c *canvas) {
			for _, d := range []float64{-1, 1} {
				c.poly(steel, 24+d*2, 11, 24+d*14, 3, 24+d*19, 11, 24+d*19, 21, 24+d*14, 29, 24+d*2, 21)
				c.poly(steelLt, 24+d*14, 3, 24+d*19, 11, 24+d*19, 21, 24+d*14, 29, 24+d*16, 16)
			}
			c.rect(19, 10, 29, 22, gold)
			c.rect(21, 12, 27, 20, goldLt)
		})
		c.sparkle(41, 38, 3)
		c.sparkle(7, 38, 2)
	})
	pic("order_slip", func(c *canvas) {
		bigNoteSheet(c)
		c.stamp(11, 14, 2, picPan)
		c.rect(10, 34, 26, 36, ink)
		c.rect(10, 38, 20, 40, ink)
		c.disc(23, 5, 3, red)
	})

	// 9. Nobody Said Stop
	pic("captain", func(c *canvas) {
		c.bust(32, giant, blue)
		c.fill(ink, func(x, y float64) bool {
			return sq((x-24)/11)+sq((y-14)/13) <= 1 || x > 13 && x < 35 && y > 12 && y < 25
		})
		c.rect(12, 24, 36, 27, goldDk)
		c.starAt(24, 14, 7, white)
		c.eyes(24, 32, 5, "open")
		c.rect(17, 36, 31, 38, woodDk)
		c.mouth(24, 40, "flat")
		c.rect(5, 41, 14, 45, gold)
		c.rect(34, 41, 43, 45, gold)
	})
	pic("note_tick", func(c *canvas) {
		bigNoteSheet(c)
		c.rect(10, 9, 30, 11, ink)
		c.rect(10, 14, 34, 16, paperDk)
		c.stamp(12, 21, 3, picTick)
	})
	pic("note_passing", func(c *canvas) {
		for i := range 2 {
			x := []float64{9, 39}[i]
			c.oval(x, 14, 8, 9, giant)
			c.poly([]col{violet, blue}[i], x-9, 46, x-7, 25, x+7, 25, x+9, 46)
			c.eyes(int(x), 13, 3, "open")
			c.mouth(int(x), 18, "smile")
		}
		c.over(func(c *canvas) { c.sheetOf(16, 25, 32, 39); c.rect(18, 32, 28, 33, ink); c.rect(18, 35, 26, 36, ink) })
		c.arrow(18, 4, "right", gold)
	})
	pic("note_sign", func(c *canvas) {
		bigNoteSheet(c)
		c.rect(10, 9, 30, 11, paperDk)
		c.rect(10, 14, 34, 16, paperDk)
		c.line(10, 36, 15, 30, 2, ink)
		c.line(15, 30, 19, 37, 2, ink)
		c.line(19, 37, 25, 32, 2, ink)
		c.over(func(c *canvas) {
			c.poly(blueLt, 25, 32, 34, 14, 46, 2, 44, 16, 31, 29)
			c.line(24, 34, 44, 5, 1.3, white)
		})
	})
	pic("war_drum", func(c *canvas) {
		c.rect(8, 20, 40, 42, red)
		c.oval(24, 42, 16, 5, red)
		for i := range 4 {
			c.line(float64(8+i*9), 22, float64(12+i*8), 44, 1.6, goldLt)
			c.line(float64(16+i*8), 22, float64(12+i*8), 44, 1.6, goldLt)
		}
		c.oval(24, 20, 17, 6.5, gold)
		c.oval(24, 19.5, 14.5, 4.6, cream)
		c.over(func(c *canvas) { c.line(26, 17, 44, 4, 3, woodLt); c.disc(25, 17, 3.4, cream) })
		c.over(func(c *canvas) { c.line(21, 12, 4, 3, 3, woodLt); c.disc(22, 12, 3.4, cream) })
	})
	pic("parade_flag", func(c *canvas) {
		c.rect(8, 4, 11, 46, woodLt)
		c.disc(9.5, 4, 3.4, gold)
		c.fill(blue, func(x, y float64) bool { d := 2.4 * math.Sin(x/5); return x > 11 && x < 44 && y > 8+d && y < 31+d })
		c.starAt(27, 20, 9, goldLt)
		c.oval(10, 46, 8, 2, green)
	})
	pic("guard_log", func(c *canvas) {
		bookIcon(c, 9, 8, blueDk, blue)
		c.rect(16, 14, 32, 28, paper)
		for i := range 3 {
			c.rect(18, 17+i*4, 22, 19+i*4, green)
			c.rect(24, 17+i*4, 30, 18+i*4, ink)
		}
		c.stamp(16, 30, 1, picShield)
		c.over(func(c *canvas) { c.line(36, 40, 44, 12, 4, gold); c.poly(cream, 35, 44, 34, 38, 38, 39) })
	})
	pic("letter_old", func(c *canvas) {
		c.rect(3, 12, 45, 41, paper)
		c.line(4, 13, 24, 29, 2, paperDk)
		c.line(44, 13, 24, 29, 2, paperDk)
		c.line(4, 40, 17, 27, 1.5, paperDk)
		c.line(44, 40, 31, 27, 1.5, paperDk)
		c.disc(24, 29, 6.4, red)
		c.stamp(21, 25, 1, plain(picFlame, 'R'))
	})

	// 10. Hide and Seek
	pic("giant_child", func(c *canvas) {
		c.bust(27, giant, blue)
		c.fill(wood, func(x, y float64) bool { return sq((x-24)/13)+sq((y-23)/13) <= 1 && y < 22-2*math.Sin(x*1.1) })
		c.poly(wood, 21, 11, 23, 4, 29, 11)
		c.eyes(24, 27, 5, "open")
		c.rect(18, 33, 30, 34, ink)
		c.rect(19, 34, 29, 36, ink)
		c.rect(20, 33, 28, 35, white)
		c.rect(23, 33, 25, 35, ink)
		c.rect(13, 40, 17, 48, red)
		c.rect(31, 40, 35, 48, red)
		c.disc(15, 41, 2, gold)
		c.disc(33, 41, 2, gold)
	})
	pic("hide_hands", func(c *canvas) {
		c.oval(24, 23, 18, 21, giant)
		c.fill(wood, func(x, y float64) bool { return sq((x-24)/19)+sq((y-22)/21.5) <= 1 && y < 11-1.6*math.Sin(x) })
		c.eyes(17, 22, 0, "wide")
		c.eyes(31, 22, 0, "wide")
		c.mouth(24, 39, "grin")
		// Two hands over the eyes, and one eye looks out between two fingers.
		for _, h := range []struct{ x, wide float64 }{{7, 0}, {24.4, 3.4}} {
			for i := range 4 {
				x := h.x + float64(i)*4.4
				if i > 1 {
					x += h.wide
				}
				c.over(func(c *canvas) { c.line(x, 32, x, 15+math.Abs(float64(i)-1.5)*1.6, 3.8, goldLt) })
			}
			c.over(func(c *canvas) { c.oval(h.x+6.6+h.wide/2, 33, 8+h.wide/2, 4.4, goldLt) })
		}
	})
	pic("barrel_giggle", func(c *canvas) {
		c.fill(wood, func(x, y float64) bool { return y > 14 && y < 46 && math.Abs(x-24) < 15+3.5*sqrt(1-sq((y-30)/16)) })
		for _, x := range []int{14, 21, 28, 34} {
			c.rect(x, 14, x+1, 46, woodDk)
		}
		c.rect(6, 20, 42, 23, iron)
		c.rect(6, 38, 42, 41, iron)
		c.over(func(c *canvas) {
			// It is mostly not in the barrel: two feet, and a blue seat.
			for _, d := range []float64{-1, 1} {
				c.line(24+d*7, 12, 24+d*10, 6, 5, giant)
				c.oval(24+d*11, 4, 5, 3.4, giant)
			}
			c.oval(17.5, 15, 8, 7, blue)
			c.oval(30.5, 15, 8, 7, blue)
		})
		c.over(func(c *canvas) { c.rect(28, 12, 34, 17, redLt) })
		c.rect(8, 18, 40, 21, woodLt)
		c.arc(4, 9, 5, 2, 120, 240, cream)
		c.arc(44, 9, 5, 2, 300, 60, cream)
	})
	pic("statue_giggle", func(c *canvas) {
		c.rect(6, 41, 42, 47, stoneDk)
		c.rect(11, 38, 37, 42, stoneLt)
		c.poly(stone, 13, 39, 15, 27, 33, 27, 35, 39)
		c.oval(24, 18, 11.5, 11.5, stone)
		c.fill(stoneDk, func(x, y float64) bool { return sq((x-24)/12)+sq((y-17)/13) <= 1 && y < 13-2*math.Sin(x) })
		c.eyes(24, 18, 5, "shut")
		c.cheeks(24, 21, 8)
		c.mouth(24, 24, "grin")
		c.over(func(c *canvas) { // the bucket on its head
			c.poly(wood, 14, 13, 16, 1, 32, 1, 34, 13)
			c.rect(14, 10, 34, 12, iron)
			c.arc(24, 13, 11, 1.6, 0, 180, iron)
			c.rect(14, 14, 34, 25, none)
		})
		c.arc(5, 14, 5, 2, 120, 240, cream)
		c.arc(43, 14, 5, 2, 300, 60, cream)
	})
	pic("banner_feet", func(c *canvas) {
		c.rect(4, 2, 44, 6, woodLt)
		c.rect(8, 5, 40, 36, red)
		c.poly(red, 8, 36, 8, 39, 16, 35, 24, 39, 32, 35, 40, 39, 40, 35)
		c.starAt(24, 20, 11, goldLt)
		c.over(func(c *canvas) {
			for _, d := range []float64{-1, 1} {
				c.oval(24+d*8, 42, 7, 4.4, giant)
				for i := range 4 {
					c.disc(24+d*(3.5+float64(i)*3), 38.6, 1.6, giant)
				}
			}
		})
	})
	pic("sling_parts", func(c *canvas) {
		for i := range 9 { // a shoelace
			f := float64(i)
			c.line(4+f*2.4, 9+4*math.Sin(f), 6.4+f*2.4, 9+4*math.Sin(f+1), 2.6, cream)
		}
		c.over(func(c *canvas) { c.disc(37, 12, 9, teal); c.disc(37, 12, 6, tealLt) })
		for _, p := range [][2]int{{34, 9}, {38, 9}, {34, 13}, {38, 13}} {
			c.rect(p[0], p[1], p[0]+2, p[1]+2, ink)
		}
		c.over(func(c *canvas) { // the toe of a sock
			c.fill(redLt, func(x, y float64) bool {
				return x > 12 && x < 28 && y > 23 && y < 42 || sq((x-28)/11)+sq((y-37)/7) <= 1
			})
			c.rect(12, 22, 28, 27, cream)
			c.fill(cream, func(x, y float64) bool { return x > 33 && sq((x-28)/11)+sq((y-37)/7) <= 1 })
		})
	})
	pic("splat", func(c *canvas) {
		c.fill(mud, func(x, y float64) bool {
			a := math.Atan2(y-24, x-24)
			return math.Hypot(x-24, y-24) < 15+4*math.Sin(a*7)
		})
		c.disc(42, 7, 3, mud)
		c.disc(6, 40, 2.6, mud)
		c.disc(43, 40, 2, mud)
		c.oval(18, 17, 4, 2, woodLt)
		c.eyes(24, 23, 5, "wide")
		c.mouth(24, 32, "oh")
	})

	// 11. The Forgotten Song
	pic("bell_ringer", func(c *canvas) {
		c.bust(27, giant, teal)
		c.fill(gold, func(x, y float64) bool {
			return y > 4 && y < 20 && math.Abs(x-24) < 4+sqrt((y-4)/16)*8+math.Max(0, y-17)*2
		})
		c.rect(11, 19, 37, 22, goldDk)
		c.disc(24, 4, 3.4, white)
		c.eyes(24, 26, 5, "shut")
		c.poly(white, 13, 30, 35, 30, 33, 42, 24, 47, 15, 42)
		c.mouth(24, 33, "smile")
		c.over(func(c *canvas) { c.poly(gold, 35, 26, 46, 16, 47, 33); c.oval(46, 24.5, 2, 8, goldDk) })
	})
	pic("note_square_blue", func(c *canvas) { noteCoin(c, picSquare) })
	pic("note_star_gold", func(c *canvas) { noteCoin(c, picStar) })
	pic("note_circle_white", func(c *canvas) { noteCoin(c, picCircle) })
	pic("rag_mouse", func(c *canvas) {
		c.line(36, 40, 45, 32, 2.4, pink)
		c.oval(24, 38, 11, 8.5, onion)
		c.disc(12, 12, 8, onion)
		c.disc(36, 12, 8, onion)
		c.disc(12, 12, 4.6, pink)
		c.disc(36, 12, 4.6, pink)
		c.oval(24, 21, 12, 10.5, onionLt)
		c.disc(19, 19, 2.4, ink)
		c.disc(29, 19, 2.4, ink)
		c.oval(24, 25, 2, 1.6, redLt)
		c.mouth(24, 28, "smile")
		c.rect(13, 31, 35, 35, red)
		c.rect(27, 37, 33, 43, blueLt)
		c.rect(29, 39, 30, 40, ink)
	})
	pic("spire_climb", func(c *canvas) {
		c.poly(blue, 18, 16, 26, 1, 34, 16)
		c.wall(19, 16, 33, 47, stone, stoneDk)
		c.rect(24, 20, 28, 26, glowWarm)
		for i := range 5 {
			c.rect(12+i%2*14, 41-i*5, 27+i%2*14, 43-i*5, woodLt)
		}
		c.arrow(2, 8, "up", gold)
		c.rect(6, 20, 10, 30, gold)
	})
	pic("bell_sock", func(c *canvas) {
		c.fill(gold, func(x, y float64) bool {
			return y > 5 && y < 31 && math.Abs(x-24) < 7+sqrt((y-5)/26)*9+math.Max(0, y-26)*0.9
		})
		c.rect(4, 29, 44, 33, goldDk)
		c.line(16, 12, 13, 27, 2.6, goldLt)
		c.disc(24, 4, 3, goldDk)
		c.over(func(c *canvas) {
			c.rect(20, 32, 28, 42, redLt)
			c.oval(28, 42, 9, 5, redLt)
			c.rect(20, 34, 28, 36, cream)
			c.rect(20, 39, 28, 41, cream)
		})
	})
	pic("three_ropes", func(c *canvas) {
		c.rect(2, 1, 46, 6, woodDk)
		for i := range 3 {
			x := 9 + i*15
			c.rect(x-1, 6, x+2, 34, straw)
			for y := 8; y < 34; y += 4 {
				c.rect(x-1, y, x+2, y+1, strawDk)
			}
			c.rect(x-3, 24, x+4, 33, []col{redLt, goldLt, blueLt}[i])
		}
		c.stamp(5, 37, 1, picSquare)
		c.stamp(20, 37, 1, picCircle)
		c.stamp(35, 37, 1, picStar)
	})
	pic("bell_ringing", func(c *canvas) {
		c.fill(gold, func(x, y float64) bool {
			u, v := x-24, y-6
			a := 0.3
			p, q := u*math.Cos(a)-v*math.Sin(a), u*math.Sin(a)+v*math.Cos(a)
			return q > 0 && q < 26 && math.Abs(p) < 5+sqrt(q/26)*8+math.Max(0, q-21)*0.9
		})
		c.disc(14, 37, 4, goldDk)
		c.line(20, 14, 13, 25, 2.4, goldLt)
		c.arc(24, 22, 22, 2.4, 330, 30, cream)
		c.arc(24, 22, 22, 2.4, 160, 215, cream)
		c.sparkle(41, 41, 3)
	})
}
