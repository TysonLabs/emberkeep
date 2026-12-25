package main

import "math"

// The props of quests 21 to 25, the Warm Thing Under the Mountain. The
// dragon itself is not here: it is a figure that breathes.

func init() {
	blankets()
	scratches()
	lullaby()
	warmThing()
	feast()
}

func blankets() {
	add(prop{name: "thread_straight", quest: 21, what: "Four blocks of the red thread, which glows a little: here and there a bead of light", draw: func(s *sculpt) {
		for x := range 64 {
			z := int(4 + 3*math.Sin(float64(x)*2*math.Pi/64))
			s.box(x, 0, z, x+1, 2, z+2, redLt)
			if x%16 == 8 {
				s.box(x, 0, z, x+2, 2, z+2, glowWarm)
			}
		}
	}})
	add(prop{name: "thread_over", quest: 21, at: wall, what: "The thread where it goes over the well's rim and down", draw: func(s *sculpt) {
		for y := range 46 {
			x := int(3 * math.Sin(float64(y)/9))
			s.box(x, y, 0, x+2, y+1, 2, redLt)
		}
		s.box(-3, 44, -14, 0, 46, 2, redLt)
		s.box(-3, 44, 0, 2, 46, 2, redLt)
		s.box(-3, 44, -4, -1, 46, -2, glowWarm)
		s.box(1, 22, 0, 3, 24, 2, glowWarm)
	}})
	for _, b := range []struct {
		name, say string
		r         float64
	}{{"apple", "as large as an apple", 5}, {"pumpkin", "as large as a pumpkin", 11}, {"chin", "as high as a keeper's chin. It rolls along in front like a proud dog", 20}} {
		add(prop{name: "wool_ball_" + b.name, quest: 21, round: b.r > 10, what: "The ball of wool, " + b.say, draw: func(s *sculpt) {
			ballOfWool(s, b.r, redLt, red)
			s.rod(0, 1, 0, b.r+4, 1, b.r+2, 1.1, redLt)
		}})
	}
	add(prop{name: "blanket_label", quest: 21, at: mid, what: "One of the forty labels: a blanket, and a hook to hang it on", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 20, 14, 2, 0, cream)
		s.box(8, 11, 0, 11, 13, 2, none)
		s.rod(9, 13, 1, 12, 20, 1, 1, redLt)
		s.box(3, 2, 2, 13, 9, 3, redLt)
		s.box(3, 4, 2, 13, 5, 3, cream)
		s.box(15, 2, 2, 17, 9, 3, tealLt)
	}})
	add(prop{name: "labels_forty", quest: 21, at: wall, what: "The empty shelf: forty labels, and no blankets", draw: func(s *sculpt) {
		s.box(0, 0, 0, 64, 50, 2, woodDk)
		for r := range 4 {
			y := 5 + r*11
			s.box(0, y-2, 0, 64, y, 12, woodLt)
			for i := range 10 {
				x := 2 + i*6
				s.box(x, y-5, 12, x+4, y, 13, []col{cream, paper}[(i+r)%2])
			}
		}
		s.box(0, 0, 0, 2, 50, 12, wood)
		s.box(62, 0, 0, 64, 50, 12, wood)
		s.box(0, 48, 0, 64, 50, 13, wood)
	}})
	add(prop{name: "pips_notebook", quest: 21, at: mid, what: "Pip's notebook: six faces, and a tick by each. One tick has a moustache", draw: func(s *sculpt) {
		s.box(0, 0, 0, 34, 28, 2, teal)
		s.box(1, 1, 2, 33, 27, 3, cream)
		s.box(16, 1, 2, 18, 27, 4, paperDk)
		for i := range 6 {
			x, y := 2+i/3*17, 19-i%3*8
			s.box(x, y, 3, x+5, y+5, 4, gold)
			s.box(x+1, y+2, 4, x+2, y+4, 5, ink)
			s.box(x+3, y+2, 4, x+4, y+4, 5, ink)
			s.front(x+6, y, 3, 1, []string{"......g", ".....gg", "g...gg.", "gg.gg..", ".ggg..."})
			if i == 4 {
				s.box(x+7, y+4, 4, x+13, y+5, 5, ink)
			}
		}
	}})
	add(prop{name: "newt_jumper", quest: 21, round: true, what: "What a mire newt made of the wool: a jumper", draw: func(s *sculpt) {
		s.pebble(0, 9, 0, 10, 9, 8, redLt)
		s.paint(func() { s.box(-12, 6, -12, 12, 8, 12, cream); s.box(-12, 11, -12, 12, 13, 12, cream) })
		s.rod(-9, 13, 0, -18, 6, 0, 3, redLt)
		s.rod(9, 13, 0, 18, 6, 0, 3, redLt)
		s.post(0, 0, 16, 20, 5, 5, red)
		s.post(0, 0, 17, 20, 3.4, 3.4, none)
	}})
	add(prop{name: "newt_hat", quest: 21, round: true, what: "What a mire newt made of the wool: a hat", draw: func(s *sculpt) {
		s.post(0, 0, 0, 5, 10, 10, cream)
		s.ball(0, 5, 0, 9, 11, 9, redLt)
		s.box(-12, -10, -12, 12, 0, 12, none)
		s.post(0, 0, 0, 4, 7, 7, none)
		s.ball(0, 18, 0, 4, 4, 4, cream)
	}})
	add(prop{name: "newt_sleeves", quest: 21, round: true, what: "What a mire newt made of the wool: something with nine sleeves", draw: func(s *sculpt) {
		s.pebble(0, 12, 0, 9, 10, 9, redLt)
		for i := range 9 {
			a := float64(i) * 2 * math.Pi / 9
			y := 7 + float64(i%3)*5
			x, z := math.Cos(a), math.Sin(a)
			s.rod(x*7, y, z*7, x*17, y-3+float64(i%2)*7, z*17, 2.8, redLt)
			s.ball(x*18, y-3+float64(i%2)*7, z*18, 3, 3, 3, cream)
		}
		s.post(0, 0, 20, 24, 5, 5, red)
	}})
	add(prop{name: "hole_woolly", quest: 21, at: wall, what: "The woolly hole, as high as a barn door: swept, lined with wool, with a very large dent where somebody curled up small", draw: func(s *sculpt) {
		s.fill(0, 0, 0, 128, 118, 30, stone, func(x, y, z float64) bool {
			d := math.Hypot((x-64)/64, (y-50)/66)
			return d < 1-z*0.004-0.03*math.Sin(x*0.9+y*0.5) && z < 28-d*8
		})
		hole := func(r, z0, z1 float64, c col) {
			s.fill(0, 4, z0, 128, 118, z1, c, func(x, y, z float64) bool {
				return math.Hypot((x-64)/(48*r), (y-48)/(52*r)) < 1
			})
		}
		hole(1, 3, 32, redLt)
		hole(0.9, 6, 32, none)
		hole(0.9, 3, 6, redDk)
		s.paint(func() {
			s.fill(0, 0, 0, 128, 118, 32, pink, func(x, y, z float64) bool {
				d := math.Hypot((x-64)/48, (y-48)/52)
				a := math.Atan2(y-48, x-64)
				return d < 1 && d > 0.88 && z > 6 && math.Mod(a*14+z*0.7+100, 3) < 0.8 && z > 6
			})
			s.fill(0, 0, 0, 128, 118, 8, red, func(x, y, _ float64) bool { return math.Mod(x+y*0.6, 9) < 2 && math.Hypot((x-64)/44, (y-48)/47) < 1 })
		})
		// The dent: a soft round bed of wool.
		s.fill(18, 0, 4, 110, 26, 30, redLt, func(x, y, z float64) bool {
			d := sq((x-64)/42) + sq((z-16)/15)
			return y < 9+10*d && d < 1.1 && y < 22
		})
		s.box(0, 0, 0, 128, 3, 30, stoneDk)
	}})
	add(prop{name: "letter_crumpled", quest: 21, what: "One of the eleven crumpled letters, in a tidy row", draw: func(s *sculpt) {
		s.ball(0, 5, 0, 6, 5, 5.4, paper)
		s.paint(func() {
			for _, p := range [][3]float64{{-4, 7, 3}, {3, 9, 1}, {4, 3, 4}, {-1, 4, 5}} {
				s.rod(p[0], p[1], p[2], p[0]+3, p[1]-2, p[2]+1, 1, paperDk)
			}
		})
		s.box(4, 7, 0, 8, 9, 3, cream)
	}})
	for i, p := range picLetters {
		say := []string{"something very large hides behind a very small rock", "one eye, over the rock", "a face, and a big smudge", "nearly all of it, and the rock is behind", "one claw held out, and all of it crossed out"}[i]
		add(prop{name: []string{"letter_one", "letter_two", "letter_three", "letter_four", "letter_five"}[i], quest: 21, at: mid, what: "A letter that can be read: " + say, draw: func(s *sculpt) {
			s.box(0, 0, 0, 36, 32, 2, paper)
			s.box(0, 0, 0, 36, 1, 2, paperDk)
			s.box(3, 26, 2, 17, 28, 3, ink) // "Dear Giants"
			s.box(3, 22, 2, 7+i*5, 23, 3, paperDk)
			s.front(3, 5, 2, 2, p)
			if i == 4 {
				s.front(28, 1, 2, 1, []string{"kkk.", "k..k", "k..k", "kkk."}) // D
			}
		}})
	}
	add(prop{name: "cape_blanket", quest: 21, what: "A reward, on a stand to be seen: the blanket cape, red wool with one large button", draw: func(s *sculpt) {
		s.post(0, 0, 0, 2, 9, 9, woodDk)
		s.box(-1, 2, -1, 1, 44, 1, wood)
		s.ball(0, 46, 0, 4, 4, 4, woodLt)
		s.fill(-20, 4, -14, 20, 42, 14, redLt, func(x, y, z float64) bool {
			w := 8 + (42-y)*0.26
			d := math.Hypot(x/(w*1.2), z/(w*0.85))
			fold := 0.05 * math.Sin(math.Atan2(z, x)*9)
			return d+fold <= 1 && d+fold > 0.76 && !(z > 0 && math.Abs(x) < (34-y)*0.16 && y < 36)
		})
		s.paint(func() {
			s.box(-24, 6, -20, 24, 9, 20, cream)
			s.box(-24, 11, -20, 24, 12, 20, cream)
		})
		s.post(0, 0, 40, 44, 8, 6, red)
		s.wheel(0, 37, 7, 10, 3.6, gold)
		s.box(-1, 37, 10, 1, 38, 11, goldDk)
		s.box(8, 14, 8, 14, 18, 13, none)
		s.box(8, 13, 9, 14, 17, 11, cream)
	}})
}

// clawLines are the dragon's careful marks: three thin lines, no deeper
// than a pencil's, drawn at (0, 0) and up.
func clawLines(s *sculpt, z int, high float64, c col) {
	for i, x := range []float64{6, 15, 24} {
		top := high - []float64{4, 0, 5}[i]
		s.fill(0, 0, float64(z), 32, high, float64(z+1), c, func(a, y, _ float64) bool {
			return y > 3 && y < top && math.Abs(a-x-3*math.Sin(y/high*2)) < 1
		})
	}
}

// clawGround is the same mark where no wall is to have it: three scratches
// along the ground, from north to south, wide enough to see in the grass.
func clawGround(s *sculpt, c col) {
	for i, x := range []float64{-13, 0, 13} {
		from, to := []float64{-26, -30, -24}[i], []float64{24, 28, 30}[i]
		off := func(px, pz float64) float64 { return math.Abs(px - x - 3*math.Sin(pz/16)) }
		s.fill(-22, 0, -31, 22, 2, 31, wood, func(px, _, pz float64) bool {
			return pz > from && pz < to && off(px, pz) < 4.5
		})
		s.paint(func() {
			s.fill(-22, 0, -31, 22, 2, 31, c, func(px, _, pz float64) bool {
				return pz > from+2 && pz < to-2 && off(px, pz) < 2.5
			})
		})
	}
}

func scratches() {
	for _, warm := range []bool{false, true} {
		n, say := "claw_card", "The Librarian's card with the claw print"
		c := paperDk
		if warm {
			n, say, c = "claw_card_glow", "The same card near a mark: its edge glows", glowWarm
		}
		add(prop{name: n, quest: 22, at: mid, what: say, draw: func(s *sculpt) { card(s, c) }})
	}
	add(prop{name: "doormat_giant", quest: 22, what: "The giants' doormat, as large as a barge, with two footprints as large as carts, side by side", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 160, 3, 84, 2, strawDk)
		s.box(4, 2, 4, 156, 4, 80, straw)
		s.paint(func() {
			for _, b := range [][4]int{{8, 8, 152, 11}, {8, 73, 152, 76}, {8, 8, 11, 76}, {149, 8, 152, 76}} {
				s.box(b[0], 3, b[1], b[2], 4, b[3], greenDk)
			}
		})
		for _, x := range []float64{52, 108} {
			foot := func(px, _, pz float64) bool {
				if sq((px-x)/19)+sq((pz-48)/17) <= 1 {
					return true
				}
				for _, t := range [][2]float64{{-13, 26}, {0, 21}, {13, 26}} {
					if sq((px-x-t[0])/6)+sq((pz-t[1])/9) <= 1 {
						return true
					}
				}
				return false
			}
			s.fill(x-24, 3, 8, x+24, 4, 76, none, foot)
			s.paint(func() { s.fill(x-24, 2, 8, x+24, 3, 76, fur, foot) })
		}
	}})
	add(prop{name: "claw_high", quest: 22, at: wall, what: "The mark high on an arch: three thin lines. It is only lines, to lie on any wall", draw: func(s *sculpt) {
		clawLines(s, 0, 58, stoneDk)
	}})
	add(prop{name: "claw_high_glow", quest: 22, at: wall, what: "The same mark when the card is near", draw: func(s *sculpt) { clawLines(s, 0, 58, glowWarm) }})
	add(prop{name: "banner_pole_bow", quest: 22, at: mid, what: "The banner's pole, bent, bent back, and tied up with a bow", draw: func(s *sculpt) {
		s.rod(-29, 0, 0, -5, 1, 0, 1.8, gold)
		s.rod(-5, 1, 0, 0, 4, 0, 1.8, gold)
		s.rod(0, 4, 0, 5, 1, 0, 1.8, gold)
		s.rod(5, 1, 0, 29, 0, 0, 1.8, gold)
		s.box(-3, 0, -3, 3, 6, 3, redLt)
		for _, d := range []float64{-1, 1} {
			s.fill(-14, -4, 1, 14, 14, 4, redLt, func(x, y, _ float64) bool {
				x *= d
				return x > 0 && x < 12 && math.Abs(y-5) < 1+x*0.45 && !(x > 5 && x < 10 && math.Abs(y-5) < x*0.45-1.6)
			})
			s.rod(d*2, 2, 3, d*7, -9, 3, 1.3, redLt)
		}
	}})
	for _, warm := range []bool{false, true} {
		n, say, c := "claw_ground", "The mark on the ground of a Home world, to look down at: three long scratches with the earth thrown up beside them", burnt
		if warm {
			n, say, c = "claw_ground_glow", "The same mark when the card is near", glowWarm
		}
		add(prop{name: n, quest: 22, what: say, draw: func(s *sculpt) { clawGround(s, c) }})
	}
	add(prop{name: "banner_pole_tall", quest: 22, what: "The same pole as it stands in the grass of a Home world: tall, bent, bent back, and tied up with a bow", draw: func(s *sculpt) {
		s.box(-5, 0, -5, 5, 3, 5, stoneDk)
		s.box(-4, 3, -4, 4, 5, 4, stoneLt)
		s.rod(0, 4, 0, 0, 40, 0, 1.8, gold)
		s.rod(0, 40, 0, 4, 45, 0, 1.8, gold)
		s.rod(4, 45, 0, 0, 50, 0, 1.8, gold)
		s.rod(0, 50, 0, 0, 76, 0, 1.8, gold)
		s.ball(0, 78, 0, 3, 3, 3, gold)
		s.box(-3, 42, -3, 6, 48, 3, redLt)
		for _, d := range []float64{-1, 1} {
			s.fill(-14, 36, 1, 15, 54, 4, redLt, func(x, y, _ float64) bool {
				x *= d
				return x > 0 && x < 13 && math.Abs(y-45) < 1+x*0.45 && !(x > 5 && x < 10 && math.Abs(y-45) < x*0.45-1.6)
			})
			s.rod(d*2, 42, 3, d*7, 31, 3, 1.3, redLt)
		}
	}})
	add(prop{name: "chimney_wrong", quest: 22, what: "A chimney pot, put back with great care, the wrong way up", draw: func(s *sculpt) {
		s.box(-16, 0, -16, 16, 14, 16, brick)
		s.paint(func() {
			for y := 4; y < 14; y += 5 {
				s.box(-16, y, -16, 16, y+1, 16, brickDk)
				for x := -12 + y%2*4; x < 16; x += 9 {
					s.box(x, y-4, -16, x+1, y, 16, brickDk)
					s.box(-16, y-4, x, 16, y, x+1, brickDk)
				}
			}
		})
		s.box(-18, 14, -18, 18, 17, 18, stoneLt)
		// Its crown is at the foot, and its foot in the air.
		s.post(0, 0, 17, 22, 14, 14, carrotLt)
		for a := range 8 {
			t := float64(a) * math.Pi / 4
			s.ball(13*math.Cos(t), 18, 13*math.Sin(t), 3, 2.6, 3, none)
		}
		s.post(0, 0, 22, 44, 9, 12, onion)
		s.paint(func() { s.post(0, 0, 30, 32, 14, 14, carrotLt) })
		s.post(0, 0, 44, 48, 14, 14, onion)
		s.post(0, 0, 47, 48, 7, 7, burnt)
	}})
	add(prop{name: "ladder_book", quest: 22, what: "The very thin book that folds out into a ladder", draw: func(s *sculpt) {
		for i := range 8 {
			s.box(-1, 0, i, 21, 1, i+1, teal)
		}
		s.box(-1, 0, 0, 1, 14, 10, teal)
		s.box(19, 0, 0, 21, 14, 10, teal)
		s.box(-1, 0, 0, 21, 14, 2, teal)
		for i := range 60 {
			z := -i / 5
			fold := i / 10 % 2
			for _, x := range []int{1, 17} {
				s.box(x+fold, 2+i, z, x+2+fold, 3+i, z+3, paper)
			}
			if i%10 == 6 {
				s.box(2, 2+i, z, 18, 4+i, z+3, cream)
			}
			if i%10 == 0 {
				s.box(1, 2+i, z, 20, 3+i, z+3, paperDk)
			}
		}
	}})
	for _, lit := range []bool{false, true} {
		n := "dark"
		if lit {
			n = "lit"
		}
		add(prop{name: "roof_lamp_" + n, quest: 22, what: "A lamp on the dragon's way over the roofs, " + n, draw: func(s *sculpt) {
			s.slab(-7, 0, -7, 7, 3, 7, 2, ironDk)
			s.box(-1, 3, -1, 1, 16, 1, iron)
			s.slab(-6, 16, -6, 6, 18, 6, 1, gold)
			c := waterLt
			if lit {
				c = glowWarm
			}
			s.slab(-5, 18, -5, 5, 29, 5, 1, c)
			for _, x := range []int{-6, 4} {
				for _, z := range []int{-6, 4} {
					s.box(x, 18, z, x+2, 29, z+2, ironDk)
				}
			}
			if lit {
				s.box(-3, 20, 4, 3, 27, 6, glow)
			}
			s.slab(-7, 29, -7, 7, 31, 7, 1, gold)
			s.slab(-4, 31, -4, 4, 34, 4, 1, gold)
			s.box(-1, 34, -1, 1, 37, 1, iron)
		}})
	}
	for _, open := range []bool{false, true} {
		n, say := "door_latch", "The shut door with a latch as small as a thumb, and a smudge as large as a cartwheel round it"
		if open {
			n, say = "door_latch_open", "The same door, its latch up"
		}
		add(prop{name: n, quest: 22, at: wall, what: say, draw: func(s *sculpt) {
			s.fill(0, 0, 0, 52, 64, 4, stoneDk, func(x, y, _ float64) bool { return y < 38 || math.Hypot(x-26, y-38) <= 26 })
			s.fill(4, 0, 2, 48, 60, 6, wood, func(x, y, _ float64) bool { return y < 38 || math.Hypot(x-26, y-38) <= 21.5 })
			s.paint(func() {
				for x := 11; x < 46; x += 8 {
					s.box(x, 0, 5, x+1, 64, 6, woodDk)
				}
				s.fill(0, 0, 5, 52, 64, 6, fur, func(x, y, _ float64) bool {
					return math.Hypot(x-36, (y-28)*0.95) < 13+1.5*math.Sin(x+y*0.7)
				})
			})
			for _, y := range []int{8, 44} {
				s.box(4, y, 5, 22, y+3, 7, iron)
			}
			s.box(34, 26, 6, 38, 30, 7, gold)
			if open {
				s.rod(35, 28, 7, 38, 33, 7, 0.9, goldLt)
			} else {
				s.box(34, 27, 7, 41, 29, 8, goldLt)
			}
			s.box(41, 26, 6, 43, 30, 8, gold)
		}})
	}
	add(prop{name: "lantern_high", quest: 22, what: "The high lantern, the pair of the stair lantern: a touch goes between them", draw: func(s *sculpt) {
		s.slab(-9, 0, -9, 9, 4, 9, 3, stoneDk)
		s.slab(-6, 4, -6, 6, 7, 6, 2, stone)
		s.box(-1, 7, -1, 2, 52, 2, ironDk)
		s.rod(0.5, 51, 0.5, 14, 56, 0.5, 1.5, ironDk)
		s.rod(0.5, 42, 0.5, 9, 53, 0.5, 1.2, ironDk)
		s.box(13, 50, 0, 15, 56, 2, gold)
		s.slab(7, 32, -7, 21, 34, 8, 2, gold)
		s.slab(8, 34, -6, 20, 47, 7, 2, glowWarm)
		s.slab(10, 36, -7, 18, 45, 8, 1, glow)
		for _, x := range []int{7, 19} {
			for _, z := range []int{-7, 6} {
				s.box(x, 33, z, x+2, 48, z+2, ironDk)
			}
		}
		s.slab(6, 47, -8, 22, 49, 9, 2, gold)
		s.slab(9, 49, -5, 19, 51, 6, 2, gold)
	}})
	add(prop{name: "chimney_nest", quest: 22, round: true, what: "The nest in a chimney on the way, with three blue eggs", draw: func(s *sculpt) {
		s.ball(0, 5, 0, 13, 6, 13, fur)
		s.ball(0, 9, 0, 9, 5, 9, none)
		s.paint(func() { s.ball(0, 3, 0, 9, 3, 9, straw) })
		for i := range 14 {
			a := float64(i) * 0.9
			s.rod(11*math.Cos(a), 6+float64(i%3), 11*math.Sin(a), 14*math.Cos(a+0.7), 7+float64(i%3), 14*math.Sin(a+0.7), 1, []col{woodLt, strawDk}[i%2])
		}
		for _, p := range [][2]float64{{-3, 1}, {3, 2}, {0, -4}} {
			s.ball(p[0], 6.5, p[1], 2.7, 3.4, 2.7, blueLt)
		}
	}})
}

// signs are the six giants' signs, in the order of their candles.
var signs = []struct {
	name, who string
	pic       []string
	c         col
	high      int
}{
	{"shield", "the Captain", picShield, blueLt, 36},
	{"spoon", "the Smith", picSpoon, goldLt, 30},
	{"flower", "the Gardener", picFlower, greenLt, 24},
	{"book", "the Librarian", picBook, tealLt, 18},
	{"hide", "the Giant Child", picHide, redLt, 12},
	{"bell", "the Bell-Ringer", picBell, violetLt, 6},
}

func candle(s *sculpt, x, y, z, high int, wax col, lit bool) {
	fx, fz := float64(x), float64(z)
	s.post(fx, fz, float64(y), float64(y+high), 4.4, 4.4, wax)
	s.paint(func() { s.post(fx, fz, float64(y+high-1), float64(y+high), 3, 3, cream) })
	s.box(x-5, y+max(0, high-5), z, x-3, y+high, z+2, wax)
	s.box(x+2, y+max(0, high-4), z+2, x+4, y+high-1, z+5, wax)
	s.box(x, y+high, z, x+1, y+high+2, z+1, ink)
	if lit {
		s.post(fx+0.5, fz+0.5, float64(y+high+2), float64(y+high+8), 2.4, 0.8, glowWarm)
		s.box(x-1, y+high+3, z-1, x+2, y+high+5, z+3, glow)
	}
}

func dish(s *sculpt, pic []string) {
	s.post(0, 0, 0, 2, 7, 9, gold)
	s.post(0, 0, 2, 4, 9.5, 9.5, gold)
	s.post(0, 0, 2, 4, 8, 8, goldDk)
	s.box(-6, 0, 7, 7, 12, 9, cream)
	s.box(-7, 0, 7, 8, 1, 10, gold)
	s.front(-4, 2, 9, 1, pic)
}

func lullaby() {
	for i, g := range signs {
		add(prop{name: "candle_" + g.name, quest: 23, what: "The candle end of " + g.who + ", in a dish with a " + map[bool]string{true: "hiding face", false: g.name}[g.name == "hide"] + ". From tall to short it is number " + []string{"one", "two", "three", "four", "five", "six"}[i], draw: func(s *sculpt) {
			dish(s, g.pic)
			candle(s, 0, 3, -1, g.high, g.c, false)
		}})
	}
	add(prop{name: "candles_lit", quest: 23, what: "The six candles on their rack, tall to short, all lit", draw: func(s *sculpt) { rack(s, true) }})
	add(prop{name: "candle_rack", quest: 23, what: "The rack with six places that get lower like a stair, so that a candle that fits is right", draw: func(s *sculpt) { rack(s, false) }})
	song := []struct {
		name, say string
		pic       []string
	}{{"gate", "Shut the gate, the day is done", picGate}, {"fire", "Let the fire burn low and deep", picFire}, {"flower", "Close the flowers, one by one", picFlower}, {"book", "Close the book now. Not a peep", picBook}, {"feet", "Ready, steady, here I come", picFeet}, {"bell", "Ring the bell. It's time for sleep", picBell}, {"hands", "Something small is yours to keep", picHands}}
	for _, all := range []int{0, 6, 7} {
		n := map[int]string{0: "song_sheet", 6: "song_sheet_six", 7: "song_sheet_all"}[all]
		say := map[int]string{0: "The song sheet, with seven empty places", 6: "The song sheet with six pictures, and the last one blank", 7: "The song sheet with all seven pictures"}[all]
		add(prop{name: n, quest: 23, at: wall, what: say, draw: func(s *sculpt) {
			s.box(0, 2, 0, 58, 34, 2, paper)
			for _, y := range []float64{2, 34} {
				s.rod(0, y, 1, 58, y, 1, 1.8, wood)
			}
			for i, p := range song {
				x, y := 3+i*14, 19
				if i > 3 {
					x, y = 10+(i-4)*14, 5
				}
				s.box(x-1, y-1, 2, x+10, y+10, 3, cream)
				if i < all {
					s.front(x, y, 3, 1, p.pic)
				} else {
					s.box(x+1, y+1, 2, x+8, y+8, 3, paperDk)
				}
			}
		}})
	}
	for _, p := range song {
		add(prop{name: "song_picture_" + p.name, quest: 23, at: mid, what: "A picture that hangs in the air over the well: " + p.say, draw: func(s *sculpt) {
			n := len(p.pic[0])*2 + 6
			h := len(p.pic)*2 + 6
			s.slab(0, 0, 0, n, h, 2, 0, night)
			for _, b := range [][4]int{{1, 0, n - 1, 1}, {1, h - 1, n - 1, h}, {0, 1, 1, h - 1}, {n - 1, 1, n, h - 1}} {
				s.box(b[0], b[1], 0, b[2], b[3], 3, glowWarm)
			}
			s.box(0, 0, 0, 1, 1, 3, none)
			s.box(n-1, 0, 0, n, 1, 3, none)
			s.box(0, h-1, 0, 1, h, 3, none)
			s.box(n-1, h-1, 0, n, h, 3, none)
			s.front(3, 3, 2, 2, p.pic)
		}})
	}
	for _, open := range []bool{false, true} {
		n, say := "music_box", "The Lullaby: a music box as large as an acorn, here twice as large so that a hand can be seen to hold it"
		if open {
			n, say = "music_box_open", "The music box open: a small light, and three small shapes"
		}
		add(prop{name: n, quest: 23, at: mid, what: say, draw: func(s *sculpt) {
			s.ball(0, 6, 0, 6, 6.5, 6, woodLt)
			s.box(-8, 7, -8, 8, 16, 8, none)
			s.paint(func() { s.box(-8, 5, -8, 8, 7, 8, gold) })
			s.rod(6, 3, 0, 9, 3, 0, 1, gold)
			s.box(8, 2, -1, 10, 6, 1, gold)
			cap := func(y, z float64) {
				s.fill(-8, y, z-8, 8, y+6, z+8, fur, func(a, b, c float64) bool {
					return sq(a/7)+sq((b-y)/5)+sq((c-z)/7) <= 1
				})
				s.box(-1, int(y)+4, int(z)-1, 1, int(y)+8, int(z)+1, woodDk)
			}
			if !open {
				cap(7, 0)
				return
			}
			s.post(0, 0, 6, 8, 4.4, 4.4, glowWarm)
			s.box(-5, 11, 0, -2, 14, 2, blue)
			s.wheel(0.5, 15.5, 0, 2, 1.8, white)
			s.box(3, 12, 0, 6, 13, 2, gold)
			s.box(4, 11, 0, 5, 14, 2, gold)
			s.fill(-8, 6, -14, 8, 20, -4, fur, func(a, b, c float64) bool {
				return sq(a/7)+sq((b-13)/7)+sq((c+5)/4.5) <= 1 && c < -5
			})
		}})
	}
}

func rack(s *sculpt, lit bool) {
	s.slab(-32, 0, -8, 32, 3, 12, 2, woodDk)
	for i, g := range signs {
		x := -27 + i*54/5
		// The top board steps down: a candle that fits its place just
		// touches it.
		s.box(x-5, 3, -7, x+5, 5, 7, wood)
		s.box(x-5, 3, -8, x+5, 5+g.high+9, -6, wood)
		s.box(x-5, 3+g.high+9, -8, x+5, 5+g.high+11, -3, woodLt)
		s.fill(float64(x-4), 5, -5, float64(x+4), 6, 4, burnt, func(a, _, c float64) bool { return math.Hypot(a-float64(x), c+0.5) <= 3.8 })
		if lit {
			candle(s, x, 5, 0, g.high, g.c, true)
		}
	}
}

// blanketsOf is the red, blue, green and cream of the borrowed blankets.
var blanketsOf = []col{redLt, blueLt, cream, greenLt, violetLt, goldLt, tealLt}

// eggOf is the speckled gold egg, as high as a keeper, foot at y0.
func eggOf(s *sculpt, y0 float64) {
	r := func(y float64) float64 {
		t := (y - y0) / 47
		if t < 0.4 {
			return 17 * sqrt(1-sq((0.4-t)/0.4))
		}
		return 17 * sqrt(1-sq((t-0.4)/0.6))
	}
	s.fill(-18, y0, -18, 18, y0+47, 18, goldLt, func(x, y, z float64) bool { return math.Hypot(x, z) <= r(y) })
	s.paint(func() {
		for i := range 34 {
			a := float64(i) * 2.399
			y := y0 + 5 + float64(i)*1.2
			q := 1.4 + float64(i%3)*0.7
			s.ball(r(y)*math.Cos(a), y, r(y)*math.Sin(a), q, q, q, []col{gold, goldDk, gold}[i%3])
		}
		s.ball(-7, y0+36, 9, 3, 4, 4, cream)
	})
}

func wrapped(s *sculpt, slipped bool) {
	eggOf(s, 4)
	for i := range 7 {
		f := float64(i)
		c := blanketsOf[i]
		s.fill(-32, f*4, -32, 32, f*4+6, 32, c, func(x, y, z float64) bool {
			a := math.Atan2(z, x)
			d := math.Hypot(x, z)
			out := 27 - f*1.2 + 1.4*math.Sin(a*3+f*2)
			lip := f*4 + 4.5 + 1.2*math.Sin(a*2+f*1.7)
			return d <= out && d > 14 && y < lip
		})
	}
	s.wheel(9, 21, 20, 25, 6, gold) // one enormous button
	s.ring(9, 21, 24, 26, 6, 1.6, goldDk)
	for _, p := range [][2]int{{7, 19}, {10, 19}, {7, 22}, {10, 22}} {
		s.box(p[0], p[1], 24, p[0]+1, p[1]+1, 25, burnt)
	}
	if slipped {
		for i := range 18 {
			w := 9 - i/3
			s.box(-22-i/3, 23-i, 8+i/4, -22-i/3+w+5, 25-i, 18+i/3, redLt)
		}
		s.box(-30, 0, 10, -14, 3, 27, redLt)
		s.paint(func() { s.box(-40, 0, 24, -10, 3, 26, cream) })
	}
}

func warmThing() {
	add(prop{name: "root_curtain", quest: 24, at: wall, what: "One half of the Root's bark, which draws aside like a curtain. The other half is its mirror", draw: func(s *sculpt) {
		for x := range 40 {
			f := float64(x)
			z := int(5 + 4*math.Sin(f*0.62))
			c := []col{wood, woodDk, wood, woodLt}[x/3%4]
			top := 62 - int(3*math.Abs(math.Sin(f*0.3)))
			s.box(x, 0, z, x+1, top, z+4, c)
			if x%13 == 6 {
				for y := 4; y < top-6; y++ {
					w := x + int(1.5*math.Sin(float64(y)*0.35))
					s.box(w, y, int(5+4*math.Sin(float64(w)*0.62))+4, w+1, y+1, int(5+4*math.Sin(float64(w)*0.62))+5, glowWarm)
				}
			}
		}
	}})
	for _, on := range []bool{false, true} {
		n, say, c := "ember_seam", "A seam of ember in the rock, low", goldDk
		if on {
			n, say, c = "ember_seam_bright", "The same seam when the song plays", glowWarm
		}
		add(prop{name: n, quest: 24, at: wall, what: say, draw: func(s *sculpt) {
			y := 14.0
			for x := range 60 {
				y += 1.1 * math.Sin(float64(x)*0.55)
				w := 1 + int(2*math.Abs(math.Sin(float64(x)*0.21)))
				s.box(x, int(y), 0, x+1, int(y)+w+1, 2, c)
				if x%17 == 9 {
					for k := range 9 {
						s.box(x+k/2, int(y)+k, 0, x+k/2+2, int(y)+k+1, 2, c)
					}
				}
				if on && w > 1 {
					s.box(x, int(y)+1, 1, x+1, int(y)+w, 3, glow)
				}
			}
		}})
	}
	for i, n := range notes3 {
		add(prop{name: "root_note_" + n.name, quest: 24, at: wall, what: "The note that lights up in the bark: " + n.say, draw: func(s *sculpt) {
			c := []col{glowSky, glow, glowWarm}[i]
			relief(s, 0, 0, 0, 3, 2, plain(n.pic, 'w'))
			s.paint(func() { s.box(0, 0, 0, 40, 40, 4, c) })
		}})
	}
	pan := func(s *sculpt, x, y, z float64) {
		s.post(x, z, y, y+16, 17, 18, steel)
		s.post(x, z, y+2, y+16, 15.5, 16.5, none)
		s.post(x, z, y+1, y+3, 15.5, 15.5, steelLt)
		s.paint(func() { s.post(x, z, y+14, y+16, 20, 20, steelLt) })
		s.rod(x+16, y+12, z, x+36, y+13, z, 2, iron)
		s.ball(x+37, y+13, z, 3, 2.4, 3, gold)
	}
	add(prop{name: "saucepan_big", quest: 24, what: "The Cook's largest saucepan, shining", draw: func(s *sculpt) { pan(s, 0, 0, 0) }})
	add(prop{name: "borrowed_pile", quest: 24, what: "The tidy pile of borrowed things, all washed, with a note: all these, and an arrow back up", draw: func(s *sculpt) {
		for i := range 5 {
			c := blanketsOf[i]
			s.slab(-20, i*4, -14, 16, i*4+4, 14, 1, c)
			s.box(-20, i*4+3, 12, 16, i*4+4, 14, cream)
		}
		pan(s, 0, 20, 0)
		s.box(18, 0, -10, 34, 2, 12, paper) // the page, flat under a stone
		s.lie(21, 2, -8, 1, picHands)
		s.ball(26, 4, 8, 4, 3, 3, stoneLt)
		s.box(-30, 0, 2, -24, 14, 5, woodLt) // the peg
		s.box(-28, 0, 1, -26, 9, 6, none)
		s.box(-31, 9, 2, -23, 10, 5, steel)
		s.box(-10, 2, 14, 7, 18, 16, paper)
		s.front(-8, 4, 16, 1, picBorrowed)
	}})
	add(prop{name: "note_borrowed", quest: 24, at: mid, what: "The note on the pile, near", draw: func(s *sculpt) { page(s, 34, 28, picBorrowed, 2) }})
	add(prop{name: "song_page", quest: 24, at: mid, what: "The page from the Librarian's song book: the last line", draw: func(s *sculpt) { page(s, 28, 34, picHands, 2) }})
	add(prop{name: "blanket_peg", quest: 24, at: mid, what: "The peg from the Gardener's best blanket", draw: func(s *sculpt) {
		s.box(0, 0, 0, 8, 24, 4, woodLt)
		s.box(3, 0, 0, 5, 14, 4, none)
		s.box(-1, 14, 0, 9, 16, 5, steel)
		s.box(2, 19, 4, 6, 21, 5, leaf)
	}})
	add(prop{name: "egg", quest: 24, what: "The egg, as high as a keeper, speckled gold", draw: func(s *sculpt) { eggOf(s, 0) }})
	add(prop{name: "egg_blankets", quest: 24, what: "The egg in forty blankets, wound round and round, with one enormous button", draw: func(s *sculpt) { wrapped(s, false) }})
	add(prop{name: "egg_blankets_slipped", quest: 24, what: "The same, with the one corner that has slipped", draw: func(s *sculpt) { wrapped(s, true) }})
	add(prop{name: "blanket_corner", quest: 24, what: "The corner a keeper tucks in", draw: func(s *sculpt) {
		for i := range 22 {
			w := 22 - i*2/3
			s.box(-w/2, i/3, i-11, w-w/2, i/3+2, i-10, redLt)
			if i > 2 && i < 5 {
				s.box(-w/2, i/3+1, i-11, w-w/2, i/3+2, i-10, cream)
			}
		}
		for x := -10; x < 11; x += 3 {
			s.box(x, 0, -13, x+1, 1, -11, cream)
		}
	}})
	add(prop{name: "heartfire", quest: 24, what: "The Heartfire, burning quietly: nobody has taken any of it away", draw: func(s *sculpt) {
		for _, f := range [][4]float64{{0, 0, 15, 62}, {-13, 4, 9, 36}, {13, 3, 10, 42}, {4, 11, 9, 30}, {-5, -9, 10, 46}} {
			s.fill(f[0]-f[2]-3, 0, f[1]-f[2], f[0]+f[2]+3, f[3], f[1]+f[2], glowWarm, func(x, y, z float64) bool {
				t := y / f[3]
				r := f[2] * math.Pow(1-t, 0.8) * (0.7 + 0.9*t*(1-t)*2)
				return math.Hypot(x-f[0]-3*math.Sin(t*5), z-f[1]) <= r
			})
		}
		for _, f := range [][4]float64{{0, 10, 7, 34}, {-12, 10, 4, 18}, {11, 10, 5, 22}, {4, 17, 4, 15}} {
			s.fill(f[0]-f[2]-2, 0, f[1]-f[2], f[0]+f[2]+2, f[3], f[1]+f[2], glow, func(x, y, z float64) bool {
				t := y / f[3]
				return math.Hypot(x-f[0]-2*math.Sin(t*5), z-f[1]) <= f[2]*math.Pow(1-t, 0.7)
			})
		}
	}})
	for _, f := range []struct {
		name, say string
		bare      bool
		long      float64
	}{{"large", "as long as a cart: a giant's pair of boots", false, 64}, {"loud", "the loud one: deeper, and wider", false, 48}, {"child", "a small bare pair, which runs round all the others", true, 34}} {
		add(prop{name: "footprints_" + f.name, quest: 24, what: "Footprints that go on past the dragon: " + f.say, draw: func(s *sculpt) {
			w := f.long * 0.2
			if f.name == "loud" {
				w = f.long * 0.27
			}
			for i, x := range []float64{-w * map[bool]float64{true: 1.7, false: 1.25}[f.bare], w * map[bool]float64{true: 1.7, false: 1.25}[f.bare]} {
				z0 := 0.0
				d := []float64{-1, 1}[i]
				in := func(px, pz float64) bool {
					u, v := px-x, pz-z0
					if sq((u-d*w*0.1)/w)+sq((v+f.long*0.17)/(f.long*0.27)) <= 1 || sq(u/(w*0.8))+sq((v-f.long*0.32)/(f.long*0.16)) <= 1 {
						return true
					}
					if f.bare {
						for t := range 5 {
							if math.Hypot(u-(float64(t)-2)*w*0.46, v+f.long*0.47-math.Abs(float64(t)-2)*0.8) <= 1.9 {
								return true
							}
						}
						return math.Abs(u) < w*0.6 && math.Abs(v-f.long*0.1) < f.long*0.12
					}
					return false
				}
				s.fill(x-w*1.3, 0, z0-f.long*0.55, x+w*1.3, 1, z0+f.long*0.5, stoneDk, func(px, _, pz float64) bool { return in(px, pz) })
				if f.name == "loud" {
					s.fill(x-w*1.3, 0, z0-f.long*0.55, x+w*1.3, 1, z0+f.long*0.5, ironDk, func(px, _, pz float64) bool { return in(px, pz) && int(pz+100)%9 < 3 })
				}
			}
		}})
	}
	add(prop{name: "mitten_spare", quest: 24, what: "A reward: the Egg-Warmer, a very small knitted mitten with a glow in it, and its label", draw: func(s *sculpt) {
		s.box(0, 0, 0, 12, 5, 6, cream)
		s.pebble(6, 11, 3, 6.4, 8, 3.6, redLt)
		s.pebble(13.5, 9, 3, 3, 4.4, 2.8, redLt)
		s.paint(func() {
			for x := 0; x < 12; x += 3 {
				s.box(x, 0, 0, x+1, 5, 7, paperDk)
			}
			s.box(-2, 12, -1, 18, 14, 8, cream)
		})
		s.box(4, 7, 6, 8, 11, 7, glowWarm)
		s.box(5, 8, 7, 7, 10, 8, glow)
		s.rod(0, 4, 3, -5, 2, 4, 0.9, straw)
		s.box(-13, 0, 3, -4, 6, 5, paper)
		s.box(-11, 2, 5, -6, 3, 6, ink)
	}})
	add(prop{name: "pebble_rolls", quest: 24, what: "The pebble that rolls if somebody runs", draw: func(s *sculpt) { s.pebble(0, 3, 0, 4.4, 3, 3.6, stoneLt) }})
}

func feast() {
	add(prop{name: "tureen_wheels", quest: 25, what: "The soup tureen, like a bath, on wheels", draw: func(s *sculpt) {
		s.box(-22, 9, -15, 22, 12, 15, wood)
		for _, x := range []float64{-16, 16} {
			for _, z := range []float64{-18, 15} {
				s.wheel(x, 7, z, z+3, 7.4, woodDk)
				s.wheel(x, 7, z-0.6, z+3.6, 2.4, gold)
			}
		}
		s.fill(-28, 11, -18, 28, 36, 18, cream, func(x, y, z float64) bool {
			t := (y - 11) / 22
			k := 0.62 + 0.38*sqrt(1-sq(1-math.Min(1, t)))
			return y < 33 && sq(x/(26*k))+sq(z/(16*k)) <= 1
		})
		s.fill(-28, 30, -18, 28, 34, 18, none, func(x, y, z float64) bool { return y > 30 && sq(x/23)+sq(z/13.4) <= 1 })
		s.fill(-28, 29, -18, 28, 31, 18, crustDk, func(x, _, z float64) bool { return sq(x/23.4)+sq(z/13.8) <= 1 })
		s.paint(func() {
			s.box(-30, 22, -20, 30, 25, 20, blueLt)
			for _, p := range [][2]int{{-14, 4}, {4, -5}, {12, 5}, {-4, 7}} {
				s.box(p[0], 30, p[1], p[0]+4, 31, p[1]+3, []col{carrot, greenLt, onionLt, carrot}[(p[0]+14)/6%4])
			}
		})
		for _, d := range []int{-1, 1} {
			s.box(d*28-2, 26, -4, d*28+2, 28, 4, blue)
		}
		s.rod(-22, 11, -9, -36, 30, -9, 1.5, woodLt)
		s.rod(-22, 11, 9, -36, 30, 9, 1.5, woodLt)
		s.rod(-36, 30, -10, -36, 30, 10, 1.8, woodLt)
		s.rod(10, 31, -2, 20, 44, -10, 1.3, steel) // the ladle
	}})
	add(prop{name: "chair_keeper", quest: 25, what: "One chair, just a keeper's size, on the giants' bench. The cushion and its flame take the keeper's colours: teal and gold here", draw: func(s *sculpt) {
		for _, x := range []int{0, 21} {
			for _, z := range []int{0, 21} {
				s.box(x, 0, z, x+3, 16, z+3, woodDk)
			}
		}
		s.box(0, 14, 0, 24, 17, 24, wood)
		s.box(2, 17, 3, 22, 20, 23, teal)
		s.box(0, 17, 0, 3, 46, 3, wood)
		s.box(21, 17, 0, 24, 46, 3, wood)
		s.box(3, 22, 0, 21, 42, 2, woodLt)
		s.box(0, 42, 0, 24, 46, 3, wood)
		s.fill(0, 44, 0, 24, 52, 3, wood, func(x, y, _ float64) bool { return sq((x-12)/10)+sq((y-45)/6) <= 1 })
		s.front(8, 25, 2, 1, plain(picFlame, 'y'))
		s.front(5, 24, 1, 2, plain(picFlame, 'y'))
		for _, x := range []int{0, 21} {
			s.box(x, 25, 3, x+3, 27, 22, wood)
			s.box(x, 17, 19, x+3, 25, 22, wood)
		}
		s.ball(1.5, 48, 1.5, 2.4, 2.4, 2.4, gold)
		s.ball(22.5, 48, 1.5, 2.4, 2.4, 2.4, gold)
	}})
	add(prop{name: "chair_brick", quest: 25, what: "The Mason's leftover brick, as the step up to the chair", draw: func(s *sculpt) {
		s.box(0, 0, 0, 26, 9, 18, brick)
		s.box(0, 9, 0, 26, 18, 9, brick)
		s.box(0, 8, 9, 26, 9, 18, stoneLt)
		s.box(0, 17, 0, 26, 18, 9, stoneLt)
	}})
	add(prop{name: "lantern_old_keeper", quest: 25, what: "The Old Keeper's lantern, which stays on the table, lit", draw: func(s *sculpt) {
		s.slab(-13, 0, -13, 13, 4, 13, 3, goldDk)
		s.slab(-11, 4, -11, 11, 30, 11, 3, glowWarm)
		s.slab(-7, 7, -12, 7, 27, 12, 1, glowWarm)
		for _, z := range []int{11} {
			for d := range 2 {
				s.front(-7, 7, z+d, 2, plain(picFlame, 'G'))
			}
		}
		for _, x := range []int{-12, 9} {
			for _, z := range []int{-12, 9} {
				s.box(x, 3, z, x+3, 31, z+3, ironDk)
			}
		}
		s.slab(-14, 30, -14, 14, 33, 14, 3, goldDk)
		s.slab(-10, 33, -10, 10, 37, 10, 3, gold)
		s.slab(-6, 37, -6, 6, 40, 6, 2, gold)
		s.ring(0, 45, -1, 1, 7, 2, ironDk)
	}})
	add(prop{name: "bunting_flags", quest: 25, at: hung, what: "Four blocks of bunting", draw: func(s *sculpt) {
		for x := range 64 {
			y := 24 - int(6*math.Sin(float64(x)*math.Pi/63))
			s.box(x, y, 0, x+1, y+2, 2, straw)
			k := x % 11
			if k < 9 {
				h := 11 - abs(k-4)*2
				s.box(x, y-h, 0, x+1, y, 2, blanketsOf[x/11])
			}
		}
	}})
	add(prop{name: "bunting_letters", quest: 25, at: hung, what: "The eleven letters on a string, like bunting. Nobody laughs at them", draw: func(s *sculpt) {
		for x := range 64 {
			y := 24 - int(5*math.Sin(float64(x)*math.Pi/63))
			s.box(x, y, 0, x+1, y+2, 2, straw)
		}
		for i := range 6 {
			x := 1 + i*11
			y := 24 - int(5*math.Sin(float64(x+3)*math.Pi/63))
			s.box(x, y-11, 0, x+8, y+1, 2, []col{paper, cream}[i%2])
			s.box(x+1, y-3, 2, x+6, y-2, 3, ink)
			s.box(x+2, y-9, 2, x+4+i%3, y-6, 3, gold)
			s.box(x+3, y, 0, x+5, y+3, 3, woodLt)
		}
	}})
	add(prop{name: "table_crumb_plate", quest: 25, what: "From quest one: a plate for the sproutlings, under the table", draw: func(s *sculpt) {
		s.post(0, 0, 0, 2, 7, 11, cream)
		s.post(0, 0, 1, 2, 8, 8, blueLt)
		s.ball(-3, 3, 1, 3.6, 3, 3, crust)
		s.ball(4, 3, -2, 3.2, 2.6, 3, crustDk)
		s.box(2, 2, 4, 5, 4, 6, carrot)
		s.front(-4, 2, 9, 1, picSproutling)
		s.box(-5, 0, 8, 6, 2, 10, paper)
	}})
	add(prop{name: "table_small_hat", quest: 25, what: "From quest two: one small hat, for a giant's head", draw: func(s *sculpt) {
		s.post(0, 0, 0, 2, 10, 10, teal)
		s.post(0, 0, 2, 12, 6, 5, teal)
		s.paint(func() { s.post(0, 0, 2, 5, 8, 8, goldLt) })
		s.rod(5, 6, 2, 9, 16, 0, 1, white)
	}})
	add(prop{name: "table_burnt_pot", quest: 25, what: "From quest three: the pot of burnt soup, with a sad spoon in the smoke", draw: func(s *sculpt) {
		s.pebble(0, 8, 0, 11, 9, 11, ironDk)
		s.post(0, 0, 13, 18, 10, 10, iron)
		s.post(0, 0, 14, 18, 8, 8, burnt)
		s.rod(2, 14, 0, 8, 30, 0, 1.3, woodLt)
		s.ball(9, 33, 0, 4, 5, 2, woodLt)
		s.box(7, 33, 2, 8, 35, 3, ink)
		s.box(10, 33, 2, 11, 35, 3, ink)
		s.box(8, 30, 2, 10, 31, 3, ink)
		for _, p := range [][3]float64{{-5, 22, 4}, {-7, 28, 3.4}, {-4, 33, 2.6}} {
			s.ball(p[0], p[1], 0, p[2], p[2], p[2], steel)
		}
	}})
	add(prop{name: "table_propped_dish", quest: 25, what: "From quest seven: a library book that props up a dish", draw: func(s *sculpt) {
		s.box(-10, 0, -8, 8, 5, 8, teal)
		s.box(-9, 1, -9, 9, 4, 7, paper)
		s.post(0, 0, 5, 9, 9, 15, blueLt)
		s.post(0, 0, 7, 9, 13, 13, cream)
		s.pebble(0, 11, 0, 9, 5, 7, crust)
		s.paint(func() {
			s.box(-6, 14, -8, -4, 17, 8, crustDk)
			s.box(0, 14, -8, 2, 17, 8, crustDk)
			s.box(5, 14, -8, 7, 17, 8, crustDk)
		})
	}})
	add(prop{name: "table_spoon_fork", quest: 25, what: "From quest eight: a fork that is a spoon, very large", draw: func(s *sculpt) {
		spoonFlat(s, 56, 20, steelLt, steel, steelDk)
		for _, z := range []int{-6, -1, 4} {
			s.box(-6, 5, z, 3, 7, z+3, steelLt)
		}
	}})
	add(prop{name: "table_milk", quest: 25, round: true, what: "From quest ten: milk, in a small cup and in a bucket", draw: func(s *sculpt) {
		milkCup(s)
		b := newSculpt()
		b.post(0, 0, 0, 22, 9, 12, wood)
		b.post(0, 0, 19, 22, 10.4, 10.6, none)
		b.post(0, 0, 18, 20, 10.4, 10.4, white)
		b.paint(func() { b.post(0, 0, 4, 6, 14, 14, iron); b.post(0, 0, 15, 17, 14, 14, iron) })
		b.ring(0, 22, -1, 1, 12, 2, iron)
		b.box(-13, 5, -1, 13, 21, 1, none)
		b.post(0, 0, 0, 22, 9, 12, wood)
		b.post(0, 0, 19, 22, 10.4, 10.6, none)
		b.post(0, 0, 18, 20, 10.4, 10.4, white)
		b.paint(func() { b.post(0, 0, 4, 6, 14, 14, iron); b.post(0, 0, 15, 17, 14, 14, iron) })
		s.put(b, 22, 0, -4)
	}})
	add(prop{name: "table_woolly_bread", quest: 25, what: "From quest eleven: a sock on the bread", draw: func(s *sculpt) {
		s.box(-18, 0, -9, 18, 2, 9, woodLt)
		s.pebble(0, 7, 0, 15, 6, 7, crust)
		s.pebble(6, 9, 0, 10, 6, 8, redLt)
		s.paint(func() {
			for x := -4; x < 18; x += 6 {
				s.fill(float64(x), 0, -9, float64(x+3), 20, 9, cream, func(a, _, _ float64) bool { return a > -4 })
			}
			s.box(-18, 0, -9, 18, 2, 9, woodLt)
			s.box(-16, 2, -9, -4, 14, 9, crust)
		})
	}})
	add(prop{name: "table_cake", quest: 25, what: "From quest twelve: the ghost's cake. He paid for it", draw: func(s *sculpt) {
		s.post(0, 0, 0, 2, 13, 13, blueLt)
		s.post(0, 0, 2, 11, 10.5, 10.5, crust)
		s.post(0, 0, 10, 14, 11, 11, white)
		s.paint(func() { s.post(0, 0, 5, 7, 12, 12, redLt) })
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			s.box(int(10.5*math.Cos(a))-1, 7+i%3, int(10.5*math.Sin(a))-1, int(10.5*math.Cos(a))+2, 12, int(10.5*math.Sin(a))+2, white)
		}
		s.post(0, 0, 14, 20, 3.4, 3, cream) // a small sugar ghost
		s.ball(0, 20, 0, 3.4, 3.4, 3.2, cream)
		s.box(-2, 20, 3, -1, 22, 4, ink)
		s.box(1, 20, 3, 2, 22, 4, ink)
		s.wheel(7, 16, 0, 2, 2.6, gold) // and a coin
	}})
	add(prop{name: "table_moss_teapot", quest: 25, what: "From quest fourteen: the sproutling family, in a teapot", draw: func(s *sculpt) {
		s.pebble(0, 10, 0, 15, 10, 12, violetLt)
		s.paint(func() { s.box(-16, 9, -14, 16, 11, 14, cream) })
		s.rod(13, 8, 0, 23, 18, 0, 2.4, violetLt)
		s.ring(-16, 11, -1, 2, 7, 2.4, violet)
		for i, x := range []int{-9, 0, 9} {
			p := newSculpt()
			sprout(p, []float64{15, 18, 12}[i], []string{"scarf", "hat", "bow"}[i])
			for q, c := range p.vox {
				if q[1] >= 5 {
					s.set(q[0]+x, q[1]+13, q[2], c)
				}
			}
		}
		s.fill(-15, 18, -11, 15, 20, 11, violet, func(x, _, z float64) bool {
			d := sq(x/14) + sq(z/10)
			return d <= 1 && d > 0.75
		})
	}})
	add(prop{name: "guardian_face_scarf", quest: 25, at: wall, round: true, what: "From quest seventeen: a small stone face by the door, in a scarf", draw: func(s *sculpt) { stoneFace(s, true) }})
	add(prop{name: "guardian_face_beard", quest: 25, at: wall, round: true, what: "The other small stone face, with a beard", draw: func(s *sculpt) { stoneFace(s, false) }})
	add(prop{name: "table_flowers", quest: 25, what: "From quest nineteen: flowers for every place, with a ribbon", draw: func(s *sculpt) {
		s.post(0, 0, 0, 10, 4, 5, tealLt)
		for i, p := range [][3]float64{{-6, 20, 1}, {0, 25, -1}, {6, 21, 2}} {
			s.rod(0, 9, 0, p[0], p[1], p[2], 1, green)
			c := []col{redLt, goldLt, violetLt}[i]
			for k := range 5 {
				a := float64(k)*2*math.Pi/5 + 0.3
				s.wheel(p[0]+3*math.Cos(a), p[1]+3*math.Sin(a), p[2], p[2]+2, 2.2, c)
			}
			s.wheel(p[0], p[1], p[2], p[2]+3, 1.6, white)
		}
		s.wheel(0, 6, 4, 7, 3, blue)
		s.wheel(0, 6, 5, 8, 1.6, goldLt)
		s.box(-3, 0, 4, 0, 4, 6, blueDk)
		s.box(1, 0, 4, 4, 4, 6, blueDk)
	}})
	for _, up := range []bool{false, true} {
		n, say := "otter_seat", "The otter in the last chair by the door, with a napkin on"
		if up {
			n, say = "otter_seat_spoon", "The otter with its spoon up. It likes the soup"
		}
		add(prop{name: n, quest: 25, what: say, draw: func(s *sculpt) { otter(s, up) }})
	}
}

func stoneFace(s *sculpt, scarf bool) {
	s.ball(0, 16, 3, 12, 14, 9, stone)
	s.box(-20, 0, -10, 20, 40, 0, none)
	s.ball(0, 24, 2, 13, 9, 9, stoneDk) // the hood
	s.ball(0, 16, 6, 9, 9.5, 8, stoneLt)
	for _, x := range []int{-6, 2} {
		s.box(x, 18, 12, x+4, 19, 15, stoneDk) // eyes, shut in a smile
		s.box(x-1, 17, 12, x, 18, 14, stoneDk)
		s.box(x+4, 17, 12, x+5, 18, 14, stoneDk)
	}
	s.box(-1, 13, 13, 2, 17, 16, stone)
	if scarf {
		s.box(-3, 11, 11, 4, 12, 15, stoneDk) // a smile, over the scarf
		s.box(-4, 12, 11, -3, 13, 15, stoneDk)
		s.box(4, 12, 11, 5, 13, 15, stoneDk)
		s.ball(0, 5, 3, 13, 4.5, 11, redLt)
		s.paint(func() {
			for x := -12; x < 13; x += 6 {
				s.box(x, 0, 0, x+3, 10, 16, cream)
			}
		})
		s.box(4, -6, 9, 10, 5, 12, redLt)
		s.box(4, -4, 9, 10, -2, 13, cream)
		s.box(-20, -8, -10, 20, 40, 0, none)
		return
	}
	s.ball(0, 6, 7, 9, 8, 7, stoneDk)
	s.paint(func() {
		for x := -8; x < 9; x += 4 {
			s.box(x, -4, 0, x+1, 12, 16, stone)
		}
	})
	s.box(-3, 11, 13, 4, 12, 16, stoneDk)
	s.box(-20, -8, -10, 20, 40, 0, none)
}

func otter(s *sculpt, up bool) {
	// A chair, too large for it.
	for _, x := range []int{-12, 9} {
		for _, z := range []int{-10, 9} {
			s.box(x, 0, z, x+3, 14, z+3, woodDk)
		}
	}
	s.box(-12, 14, -10, 12, 17, 12, wood)
	s.box(-12, 17, -10, 12, 46, -7, wood)
	s.box(-8, 21, -10, 8, 42, -7, woodLt)
	s.pebble(0, 27, -1, 7, 11, 6, fur)
	s.paint(func() { s.ball(0, 26, 5, 4.4, 9, 3, furLt) })
	s.ball(0, 42, 0, 7.4, 6, 6.4, fur)
	s.ball(0, 39.5, 5, 5, 3.4, 3.4, furLt)
	s.ball(0, 41.5, 8, 2, 1.4, 1.4, ink)
	for _, d := range []float64{-1, 1} {
		s.ball(d*6, 47, -1, 2, 2, 1.6, fur)
		s.box(int(d*4)-1, 43, 5, int(d*4)+1, 45, 7, ink)
		s.rod(d*4, 38.5, 7, d*9, 39.5, 6, 0.7, cream)
		s.ball(d*4, 18.5, 7, 2.6, 2, 5, fur)
	}
	s.rod(5, 19, 8, 14, 9, 10, 2.4, fur) // a tail, over the edge
	s.box(-5, 28, 5, 5, 36, 7, white)    // the napkin
	s.box(-7, 34, 0, 7, 36, 7, white)
	s.box(-3, 30, 7, -1, 32, 8, crustDk)
	bowl := newSculpt()
	soupBowl(bowl)
	for y := range 8 { // two thirds as large
		for z := -8; z < 8; z++ {
			for x := -8; x < 8; x++ {
				if c := bowl.vox[vec{x * 3 / 2, y * 3 / 2, z * 3 / 2}]; c != none {
					s.set(x, y+20, z+13, c)
				}
			}
		}
	}
	s.rod(-6, 30, 2, -8, 26, 12, 1.8, fur)
	if up {
		s.rod(6, 31, 2, 12, 37, 7, 1.8, fur)
		s.rod(12, 36, 8, 12, 46, 8, 0.9, steelLt)
		s.ball(12, 47, 8, 2.4, 3, 1.4, steelLt)
	} else {
		s.rod(6, 30, 2, 7, 27, 11, 1.8, fur)
		s.rod(7, 26, 12, 3, 30, 14, 0.9, steelLt)
	}
}
