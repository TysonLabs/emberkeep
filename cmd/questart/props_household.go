package main

import "math"

// The props of quests 7 to 11: the Librarian, the Smith, the Captain, the
// Giant Child and the Bell-Ringer.

func init() {
	books()
	spoons()
	parade()
	hiding()
	song()
}

// relief makes a picture thick: each dot k wide and deep deep.
func relief(s *sculpt, x, y, z, k, deep int, pic []string) {
	for d := range deep {
		s.front(x, y, z+d, k, pic)
	}
}

// bookUp is a shut book that stands with its spine to the south, as on a
// shelf: w thick, h high, d deep, with its picture on the spine.
func bookUp(s *sculpt, w, h, d int, cover, band col, pic []string, k int) {
	s.box(0, 0, 0, w, h, d, cover)
	s.box(2, 1, -1, w-2, h-1, d-2, paper)
	s.box(2, h-1, 0, w-2, h, d-2, none)
	s.box(2, 0, 0, w-2, 1, d-2, none)
	s.box(0, 0, -1, 2, h, 0, cover)
	s.box(w-2, 0, -1, w, h, 0, cover)
	for _, y := range []int{2, h - 4} {
		s.box(0, y, d, w, y+2, d+1, band)
		s.box(0, y, d-1, w, y+2, d, band)
	}
	s.front((w-len(pic[0])*k)/2, (h-len(pic)*k)/2, d, k, pic)
}

// bookFly is a book on the wing, its spine and its picture to the south.
func bookFly(s *sculpt, cover, band col, pic []string, up bool) {
	s.box(-7, 0, -8, 8, 15, 6, paper)
	s.box(-8, -1, 6, 9, 16, 8, cover)
	s.box(-8, -1, 7, 9, 0, 8, band)
	s.box(-8, 15, 7, 9, 16, 8, band)
	s.front(-5, 2, 8, 1, pic)
	for i := range 17 {
		y := 13 + i*2/3
		if !up {
			y = 13 - i*i/22
		}
		for _, x := range []int{8 + i, -8 - i} {
			s.box(x, y, -9, x+1, y+2, 7, cover)
			if i < 15 {
				s.box(x, y+2, -8, x+1, y+3, 6, paper)
			}
			if i > 14 {
				s.box(x, y, -9, x+1, y+2, 7, band)
			}
		}
	}
}

// shelfPlace is one place on a shelf with its picture over it.
func shelfPlace(s *sculpt, w, h, d int, pic []string, k int) {
	top := len(pic)*k + 6
	s.box(-3, 0, 0, w+3, h+3+top, 2, woodDk)
	s.box(-3, 0, 0, 0, h+3+top, d, wood)
	s.box(w, 0, 0, w+3, h+3+top, d, wood)
	s.box(-4, 0, 0, w+4, 3, d+1, woodLt)
	s.box(-3, h+3, 0, w+3, h+3+top, d-2, wood)
	s.box(-4, h+2+top, 0, w+4, h+5+top, d+1, woodLt)
	pw := len(pic[0])*k + 4
	x := (w - pw) / 2
	s.box(x, h+4, d-2, x+pw, h+2+top, d-1, paper)
	s.front(x+2, h+5+(top-6-len(pic)*k)/2, d-1, k, pic)
}

// page is a sheet with a picture, upright, facing south, two thick.
func page(s *sculpt, w, h int, pic []string, k int) {
	s.box(0, 0, 0, w, h, 2, paper)
	s.box(0, 0, 0, w, 1, 2, paperDk)
	s.front((w-len(pic[0])*k)/2, (h-len(pic)*k)/2, 2, k, pic)
}

// card is the Librarian's library card: one name on it, and one mark.
func card(s *sculpt, edge col) {
	s.slab(0, 0, 0, 20, 26, 2, 0, paper)
	for _, b := range [][4]int{{0, 0, 20, 1}, {0, 25, 20, 26}, {0, 0, 1, 26}, {19, 0, 20, 26}} {
		s.box(b[0], b[1], 0, b[2], b[3], 2, edge)
	}
	s.box(3, 21, 2, 17, 23, 3, teal)
	for _, y := range []int{17, 14} {
		s.box(3, y, 2, 14, y+1, 3, paperDk)
	}
	s.front(6, 3, 2, 1, picClaw)
}

var flyers = []struct {
	name   string
	cover  col
	band   col
	pic    []string
	habits string
}{
	{"ship", blue, gold, picShip, "goes furthest"},
	{"pie", red, goldLt, picPie, "slow and heavy"},
	{"moon", night, steelLt, picMoon, "comes down when you look away"},
	{"frog", violet, greenLt, picFrog, "hops"},
	{"crown", teal, goldLt, picCrown, "waits to be asked"},
}

func books() {
	add(prop{name: "book_weeding", quest: 7, what: "*Weeding for Beginners*, which sits on the Librarian's cold brazier", draw: func(s *sculpt) {
		bookUp(s, 13, 22, 17, green, goldLt, picFlower, 1)
	}})
	for _, f := range flyers {
		add(prop{name: "book_" + f.name, quest: 7, what: "The " + f.name + " book, shut: carried, and on its shelf", draw: func(s *sculpt) {
			bookUp(s, 15, 24, 18, f.cover, f.band, f.pic, 1)
		}})
		for _, up := range []bool{true, false} {
			pose, say := "up", "wings up; "+f.habits
			if !up {
				pose, say = "down", "wings down"
			}
			add(prop{name: "book_" + f.name + "_fly_" + pose, quest: 7, at: mid, what: "The " + f.name + " book, " + say, draw: func(s *sculpt) {
				bookFly(s, f.cover, f.band, f.pic, up)
			}})
		}
		add(prop{name: "shelf_" + f.name, quest: 7, at: wall, what: "The place on the shelf for the " + f.name + " book", draw: func(s *sculpt) {
			shelfPlace(s, 17, 25, 16, f.pic, 1)
		}})
	}
	add(prop{name: "book_cat", quest: 7, what: "The cat book, as big as a door, on end", draw: func(s *sculpt) {
		bookUp(s, 26, 52, 32, greenDk, gold, picCat, 2)
	}})
	for _, breath := range []int{0, 3} {
		pose, say := "in", "asleep on its side, breathed out"
		if breath > 0 {
			pose, say = "out", "asleep on its side, its cover lifted by a snore"
		}
		add(prop{name: "book_cat_asleep_" + pose, quest: 7, what: "The cat book " + say, draw: func(s *sculpt) {
			s.box(0, 0, 0, 52, 2, 36, greenDk)
			s.box(1, 2, 1, 51, 24, 33, paper)
			for y := 5; y < 24; y += 5 {
				s.box(1, y, 1, 51, y+1, 2, paperDk)
				s.box(1, y, 1, 2, y+1, 33, paperDk)
				s.box(50, y, 1, 51, y+1, 33, paperDk)
			}
			s.box(0, 0, 33, 52, 26, 36, greenDk)
			for z := range 36 {
				lift := breath * (35 - z) / 30
				s.box(0, 24+lift, z, 52, 26+lift, z+1, greenDk)
			}
			for _, x := range []int{3, 47} {
				s.box(x, 0, 36, x+2, 26, 37, gold)
			}
			s.front(15, 2, 36, 2, picCat)
		}})
	}
	add(prop{name: "shelf_cat", quest: 7, at: wall, what: "The place for the cat book", draw: func(s *sculpt) {
		shelfPlace(s, 28, 53, 24, picCat, 2)
	}})
	add(prop{name: "book_eggs", quest: 7, what: "The book that glows: a very large egg in a very small scarf, one corner burnt", draw: func(s *sculpt) {
		s.box(0, 0, 0, 30, 36, 2, greenDk)
		s.box(2, 1, 2, 29, 35, 7, paper)
		s.box(0, 0, 0, 2, 36, 9, greenDk)
		s.box(0, 0, 7, 30, 36, 9, greenDk)
		for _, b := range [][4]int{{0, 0, 30, 1}, {0, 35, 30, 36}, {0, 0, 1, 36}, {29, 0, 30, 36}} {
			s.box(b[0], b[1], 9, b[2], b[3], 10, glowWarm)
		}
		s.front(4, 7, 9, 2, picEgg)
		s.paint(func() { s.ball(30, 0, 5, 9, 8, 7, burnt) })
		s.box(28, 0, 0, 30, 2, 10, none)
	}})
	add(prop{name: "book_eggs_open", quest: 7, what: "The egg book open: the egg, and the card with one name on it", draw: func(s *sculpt) {
		s.box(0, 0, 0, 54, 2, 34, greenDk)
		s.box(1, 2, 1, 26, 5, 33, paper)
		s.box(28, 2, 1, 53, 5, 33, paper)
		s.box(26, 2, 1, 28, 4, 33, paperDk)
		s.lie(2, 5, 6, 2, picEgg)
		s.box(32, 5, 5, 49, 6, 29, white)
		s.box(34, 6, 8, 47, 7, 9, teal)
		s.lie(37, 6, 17, 1, picClaw)
		s.paint(func() { s.ball(54, 3, 34, 8, 6, 8, burnt) })
	}})
	add(prop{name: "library_card", quest: 7, at: mid, what: "The library card: one line of names, and a claw print pressed very lightly", draw: func(s *sculpt) { card(s, paperDk) }})
	add(prop{name: "date_stamp", quest: 7, what: "The Librarian's date stamp", draw: func(s *sculpt) {
		s.box(-6, 0, -4, 6, 2, 4, red)
		s.box(-7, 2, -5, 7, 6, 5, woodDk)
		s.box(-7, 5, -5, 7, 6, 5, gold)
		s.post(0, 0, 6, 12, 2, 2, wood)
		s.ball(0, 14.5, 0, 4, 3.6, 4, woodLt)
	}})
	add(prop{name: "sign_shh", quest: 7, what: "The Librarian's small table sign: a finger on lips", draw: func(s *sculpt) {
		s.box(0, 0, 0, 18, 17, 2, cream)
		s.box(0, 0, 0, 18, 1, 3, gold)
		s.box(0, 16, 0, 18, 17, 3, gold)
		s.box(7, 0, -6, 11, 9, 0, woodDk)
		s.front(5, 4, 2, 1, picShh)
	}})
}

// spoonFlat is a spoon on its back, its bowl to the west: long from end to
// end, wide across the bowl.
func spoonFlat(s *sculpt, long, wide float64, light, main, dark col) {
	r := wide / 2
	s.ball(r*1.25, r*0.55, 0, r*1.25, r*0.55, r, main)
	s.ball(r*1.25, r*0.75, 0, r*1.05, r*0.5, r*0.8, none)
	s.paint(func() { s.ball(r*1.25, r*0.2, 0, r*1.02, r*0.4, r*0.75, dark) })
	t := wide / 9
	s.rod(r*2.4, r*0.55, 0, long-t*2, r*0.55, 0, t, main)
	s.ball(long-t*2.2, r*0.55, 0, t*2.4, t*1.1, t*2.1, light)
	s.paint(func() { s.ball(r*0.5, r*0.55, -r*0.4, r*0.5, r, r*0.5, light) })
}

func furnace(s *sculpt, lit bool) {
	s.box(0, 0, 0, 48, 4, 34, stoneDk)
	s.box(2, 4, 0, 46, 38, 32, stone)
	for y := 4; y < 38; y += 7 {
		s.paint(func() { s.box(2, y+6, 0, 46, y+7, 32, stoneDk) })
		for x := 6 + y%2*6; x < 46; x += 12 {
			s.paint(func() { s.box(x, y, 31, x+1, y+6, 32, stoneDk) })
		}
	}
	s.box(6, 38, 2, 42, 44, 30, stoneLt)
	s.box(14, 44, 6, 34, 60, 26, stone)
	s.box(12, 58, 4, 36, 62, 28, stoneDk)
	// The mouth: an arch, 28 wide.
	arch := func(z0, z1 int, w, h float64, c col) {
		s.fill(24-w, 6, float64(z0), 24+w, 6+h, float64(z1), c, func(x, y, _ float64) bool {
			dx := x - 24
			if y < 6+h-w {
				return dx > -w && dx < w
			}
			dy := y - (6 + h - w)
			return dx*dx+dy*dy <= w*w
		})
	}
	arch(32, 34, 16, 28, iron)
	arch(8, 34, 13, 25, none)
	if lit {
		arch(8, 9, 13, 25, glowWarm)
		for _, f := range [][4]float64{{16, 14, 5, 13}, {24, 14, 6, 19}, {32, 15, 5, 12}} {
			s.post(f[0], f[1], 6, 6+f[3], f[2], 1, glowWarm)
			s.post(f[0], f[1]+3, 6, 6+f[3]*0.6, f[2]*0.7, 0.5, glow)
		}
		s.box(12, 6, 24, 36, 8, 28, woodDk)
		s.box(16, 46, 26, 32, 48, 27, glowWarm)
	} else {
		arch(8, 9, 13, 25, burnt)
		// The bed two cinderhounds made of it.
		s.pebble(24, 7, 21, 11, 3, 9, strawDk)
		s.paint(func() { s.ball(24, 11, 21, 7, 4, 5, straw) })
		s.box(16, 46, 26, 32, 48, 27, burnt)
	}
}

func pipe(s *sculpt, lit bool) {
	s.fill(0, 0, 0, 64, 10, 10, iron, func(_, y, z float64) bool { return (y-5)*(y-5)+(z-5)*(z-5) <= 21 })
	for _, x := range []int{0, 30, 60} {
		s.fill(float64(x), 0, 0, float64(x+4), 10, 10, ironDk, func(_, y, z float64) bool { return (y-5)*(y-5)+(z-5)*(z-5) <= 26 })
	}
	c := burnt
	if lit {
		c = glowWarm
	}
	for _, x := range []int{8, 38} {
		s.box(x, 4, 9, x+18, 7, 10, c)
		s.box(x, 9, 4, x+18, 10, 7, c)
	}
}

func spoons() {
	for _, lit := range []bool{false, true} {
		n, say := "cold", "cold, with the bed two cinderhounds made in it"
		if lit {
			n, say = "lit", "lit"
		}
		add(prop{name: "furnace_" + n, quest: 8, what: "A furnace of the forge, " + say, draw: func(s *sculpt) { furnace(s, lit) }})
		add(prop{name: "pipe_" + n, quest: 8, at: mid, what: "Four blocks of pipe from a furnace to the anvil, " + n, draw: func(s *sculpt) { pipe(s, lit) }})
	}
	add(prop{name: "anvil_great", quest: 8, what: "The great anvil, with a small stair for keepers", draw: func(s *sculpt) {
		s.slab(20, 0, 4, 84, 8, 44, 3, woodDk)
		s.slab(24, 8, 8, 80, 14, 40, 3, ironDk)
		s.slab(32, 14, 13, 72, 30, 35, 3, iron)
		s.slab(18, 30, 6, 92, 48, 42, 3, iron)
		s.box(20, 46, 8, 90, 48, 40, steel)
		for i := range 26 {
			w := 16 - i*14/26
			s.box(92+i, 34+i/5, 24-w, 93+i, 48, 24+w, iron)
			s.box(92+i, 46, 24-w, 93+i, 48, 24+w, steel)
		}
		s.front(50, 34, 42, 1, plain(picSpoon, 'y'))
		for i := range 6 {
			s.box(-18+i*6, 0, 12, 18, 8+i*8, 36, wood)
			s.box(-18+i*6, 6+i*8, 12, -12+i*6, 8+i*8, 36, woodLt)
		}
	}})
	add(prop{name: "hammer_rope", quest: 8, at: hung, what: "The great hammer on its rope: one key swings it", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 44, 22, 24, 2, iron)
		for _, x := range []int{0, 38} {
			s.slab(x, -1, -1, x+6, 23, 25, 2, steel)
		}
		s.box(18, 22, 8, 26, 44, 16, wood)
		s.box(17, 24, 7, 27, 27, 17, gold)
		s.box(17, 40, 7, 27, 44, 17, gold)
		for y := 44; y < 63; y++ {
			c := straw
			if y/2%2 == 0 {
				c = strawDk
			}
			s.box(20, y, 10, 24, y+1, 14, c)
		}
		s.front(18, 7, 24, 1, plain(picFlame, 'y'))
	}})
	for i, m := range []struct {
		name, say string
		c, core   col
	}{{"grey", "still grey", steelDk, steel}, {"warm", "half way to gold", goldDk, gold}, {"gold", "bright gold: hit it now", glowWarm, glow}} {
		add(prop{name: "metal_" + m.name, quest: 8, what: "The metal on the anvil, " + m.say, draw: func(s *sculpt) {
			s.slab(0, 0, 0, 40, 8, 16, 2, m.c)
			s.box(3, 7, 3, 37, 9, 13, m.core)
			if i == 2 {
				s.box(6, 9, 6, 34, 10, 10, glow)
			}
		}})
	}
	add(prop{name: "spoon_one", quest: 8, what: "Spoon one, as long as a door", draw: func(s *sculpt) { spoonFlat(s, 60, 20, steelLt, steel, steelDk) }})
	add(prop{name: "spoon_two", quest: 8, what: "Spoon two, as long as a boat", draw: func(s *sculpt) { spoonFlat(s, 128, 44, steelLt, steel, steelDk) }})
	add(prop{name: "spoon_three", quest: 8, what: "Spoon three, which is an axe, with a little bowl between its blades", draw: func(s *sculpt) {
		spoonFlat(s, 128, 34, steelLt, steel, steelDk)
		for _, d := range []float64{-1, 1} {
			s.fill(-6, 4, -56, 50, 12, 56, steel, func(x, y, z float64) bool {
				z *= d
				if y < 5 || y > 11 || z < 14 || z > 46 {
					return false
				}
				w := 9 + (z-14)*0.55
				return x > 21-w && x < 21+w && z < 46-(x-21)*(x-21)/60
			})
			s.paint(func() {
				s.fill(-10, 4, -56, 56, 12, 56, steelLt, func(x, _, z float64) bool { z *= d; return z > 38-(x-21)*(x-21)/60 })
			})
		}
		s.paint(func() { s.box(70, 0, -9, 74, 20, 9, gold); s.box(94, 0, -9, 98, 20, 9, gold) })
	}})
	add(prop{name: "iron_sledge", quest: 8, what: "The big iron on its sledge, which slides after a keeper by its rope", draw: func(s *sculpt) {
		for _, x := range []int{2, 32} {
			s.box(x, 0, 0, x+4, 4, 44, wood)
			s.box(x, 2, 44, x+4, 7, 48, wood)
			s.box(x, 5, 47, x+4, 11, 50, woodLt)
		}
		s.box(0, 4, 4, 38, 7, 42, woodLt)
		for z := 11; z < 42; z += 8 {
			s.box(0, 4, z, 38, 7, z+1, woodDk)
		}
		s.pebble(19, 17, 23, 16, 12, 16, iron)
		s.pebble(13, 24, 17, 9, 8, 9, iron)
		s.paint(func() {
			s.ball(27, 26, 31, 8, 6, 7, steelDk)
			s.ball(9, 30, 13, 6, 5, 6, steelDk)
			s.ball(18, 12, 38, 5, 5, 5, ironDk)
		})
		s.rod(4, 9, 49, 19, 5, 60, 1.2, straw)
		s.rod(34, 9, 49, 19, 5, 60, 1.2, straw)
	}})
	add(prop{name: "order_spike", quest: 8, what: "A spike full of old order slips", draw: func(s *sculpt) {
		s.slab(-9, 0, -9, 9, 3, 9, 2, woodDk)
		s.box(-1, 3, -1, 1, 34, 1, steelLt)
		for i, c := range []col{paper, paperDk, cream, paper, paperDk, paper, cream} {
			d := i * 5 % 3
			s.box(-8+d, 5+i*3, -6+(i*7)%3, 7+d, 7+i*3, 6+(i*7)%3, c)
		}
	}})
	add(prop{name: "order_slip", quest: 8, at: mid, what: "The old order: one pan, and one egg larger than the pan. A light claw print for a name", draw: func(s *sculpt) {
		s.box(0, 0, 0, 30, 34, 2, paper)
		s.box(0, 0, 0, 30, 1, 2, paperDk)
		s.box(14, 31, 2, 16, 33, 3, ink)
		s.front(2, 14, 2, 2, picPan)
		s.front(18, 2, 2, 1, picClaw)
	}})
	add(prop{name: "trough_tsss", quest: 8, what: "The water trough that says tsss, with its steam", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 56, 16, 28, 2, wood)
		s.box(3, 4, 3, 53, 16, 25, none)
		s.box(3, 3, 3, 53, 12, 25, water)
		s.paint(func() { s.box(8, 11, 8, 22, 12, 11, waterLt); s.box(28, 11, 16, 46, 12, 19, waterLt) })
		for _, x := range []int{6, 46} {
			s.box(x, 0, -1, x+4, 16, 29, iron)
			s.box(x+1, 13, 0, x+3, 16, 28, none)
		}
		for _, p := range [][4]float64{{18, 20, 12, 6}, {27, 26, 14, 8}, {36, 21, 13, 6}, {24, 35, 13, 5}, {33, 38, 14, 4}} {
			s.ball(p[0], p[1], p[2], p[3], p[3]*0.8, p[3]*0.8, white)
		}
	}})
	add(prop{name: "hound_bone", quest: 8, what: "The bone a cinderhound picks up when it goes to find another bed", draw: func(s *sculpt) {
		s.box(3, 1, 1, 17, 4, 4, cream)
		for _, x := range []float64{3, 17} {
			s.ball(x, 2.5, 0.8, 2.6, 2.4, 2.4, white)
			s.ball(x, 2.5, 4.4, 2.6, 2.4, 2.4, white)
		}
	}})
}

// bigNote is the note as big as a door: two boxes, one with a tick and one
// with a cross.
func bigNote(s *sculpt) {
	s.box(0, 0, 0, 40, 56, 2, paper)
	s.box(0, 27, 2, 40, 28, 3, paperDk)
	s.box(19, 0, 2, 20, 56, 3, paperDk)
	for _, x := range []int{4, 23} {
		s.box(x, 33, 2, x+13, 46, 3, ink)
		s.box(x+1, 34, 2, x+12, 45, 3, white)
	}
	s.front(6, 36, 2, 1, plain(picTick, 'Q'))
	s.front(25, 36, 2, 1, plain(picCross, 'Q'))
	s.box(6, 50, 2, 34, 52, 3, teal)
}

func parade() {
	add(prop{name: "note_big", quest: 9, at: wall, what: "The Captain's note, as big as a door: two boxes, a tick and a cross, both still pale", draw: bigNote})
	for _, n := range []struct {
		name, say string
		pic       []string
	}{{"tick", "a tick: you may stop", nil}, {"smile", "a tick and a big smile", picSmile}, {"thanks", "a tick and thank you, which is a heart", picHeart}} {
		add(prop{name: "note_signed_" + n.name, quest: 9, at: wall, what: "The note signed with " + n.say, draw: func(s *sculpt) {
			bigNote(s)
			relief(s, 2, 32, 3, 2, 1, picTick)
			if n.pic != nil {
				relief(s, 11, 5, 2, 2, 1, n.pic)
			}
		}})
	}
	for _, m := range []struct {
		name, say string
		pic       []string
	}{
		{"leaf", "the Gardener's leaf", []string{"...gg", "..ggl", ".glgg", "glgg.", "lgg..", "n...."}},
		{"stamp", "the Librarian's stamp", []string{"tttttttt", "t......t", "t.t..t.t", "t..tt..t", "t..tt..t", "t.t..t.t", "t......t", "tttttttt"}},
		{"dent", "the Smith's dent", []string{"..EEEE..", ".EiiiiE.", "EiiiiiiE", "EiiiiiiE", ".EiiiiE.", "..EEEE.."}},
		{"jam", "the Giant Child's jam thumb", []string{".rrr.", "rRRRr", "rRrRr", "rRRRr", "rRrRr", ".rrr."}},
	} {
		add(prop{name: "note_mark_" + m.name, quest: 9, at: mid, what: "What is added to the note: " + m.say, draw: func(s *sculpt) { s.front(0, 0, 0, 1, m.pic) }})
	}
	add(prop{name: "note_folded", quest: 9, at: mid, what: "The note folded, to carry", draw: func(s *sculpt) {
		s.box(0, 0, 0, 28, 20, 4, paper)
		s.box(0, 9, 4, 28, 10, 5, paperDk)
		s.box(13, 0, 4, 14, 20, 5, paperDk)
		s.front(9, 7, 4, 1, plain(picTick, 'g'))
	}})
	add(prop{name: "ink_pot", quest: 9, what: "The ink pot and a goose quill", draw: func(s *sculpt) {
		s.slab(-7, 0, -7, 7, 9, 7, 3, blueDk)
		s.post(0, 0, 9, 12, 4, 4, blue)
		s.post(0, 0, 11, 13, 2.5, 2.5, ink)
		s.rod(0, 11, 0, 8, 30, 0, 1, cream)
		for i := range 14 {
			w := 3 - abs(i-6)/3
			s.box(4+i*8/19, 17+i, -1, 4+i*8/19+w+2, 18+i, 1, white)
		}
	}})
	add(prop{name: "war_drum", quest: 9, what: "The square drum, with a letter tucked under its cords", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 40, 28, 40, 2, redDk)
		s.slab(-1, 0, -1, 41, 4, 41, 2, gold)
		s.slab(-1, 24, -1, 41, 28, 41, 2, gold)
		s.box(2, 27, 2, 38, 29, 38, cream)
		for _, b := range [][4]int{{10, 10, 30, 12}, {10, 28, 30, 30}, {10, 10, 12, 30}, {28, 10, 30, 30}} {
			s.box(b[0], 28, b[1], b[2], 29, b[3], goldLt)
		}
		for i := range 20 {
			for _, x := range []int{i % 10, 10 + i%10, 20 + i%10, 30 + i%10} {
				y := 4 + i
				if i >= 10 {
					x = x/10*10 + 9 - i%10
				}
				s.box(x, y, 40, x+1, y+1, 41, cream)
				s.box(x, y, -1, x+1, y+1, 0, cream)
				s.box(40, y, x, 41, y+1, x+1, cream)
				s.box(-1, y, x, 0, y+1, x+1, cream)
			}
		}
		s.box(12, 7, 40, 29, 19, 42, paper)
		s.box(19, 11, 42, 22, 14, 43, red)
		for i := range 8 {
			s.box(12+i, 18-i/2, 42, 13+i, 19-i/2, 43, paperDk)
			s.box(28-i, 18-i/2, 42, 29-i, 19-i/2, 43, paperDk)
		}
	}})
	add(prop{name: "drum_square", quest: 9, what: "The gold square on the grass of the parade ground: drum when the ring meets it", draw: func(s *sculpt) {
		s.slab(-20, 0, -20, 20, 2, 20, 2, goldDk)
		s.slab(-19, 1, -19, 19, 3, 19, 2, gold)
		s.box(-13, 1, -13, 13, 3, 13, none)
		s.box(-13, 0, -13, 13, 2, 13, glowWarm)
		for _, x := range []int{-8, 2} { // where the feet go
			s.box(x, 2, -7, x+6, 3, 3, goldDk)
			s.box(x, 2, 5, x+6, 3, 8, goldDk)
		}
	}})
	add(prop{name: "letter_sealed", quest: 9, at: mid, what: "The letter under the cords, sealed for three hundred years", draw: func(s *sculpt) {
		s.box(0, 0, 0, 26, 18, 2, paper)
		for i := range 13 {
			s.box(i, 17-i*2/3, 2, i+1, 18-i*2/3, 3, paperDk)
			s.box(25-i, 17-i*2/3, 2, 26-i, 18-i*2/3, 3, paperDk)
		}
		s.wheel(13, 9, 2, 4, 3.6, red)
		s.box(12, 8, 4, 14, 10, 5, redLt)
	}})
	add(prop{name: "letter_captain", quest: 9, at: mid, what: "The letter open: a giant sitting down, a bowl of soup, and a small flame for a name", draw: func(s *sculpt) {
		page(s, 34, 40, picSeated, 1)
		s.box(8, 14, 2, 26, 27, 3, none)
		s.front(4, 14, 2, 2, picSeated)
		s.front(14, 3, 2, 1, picFlame)
	}})
	add(prop{name: "guard_log", quest: 9, at: wall, what: "The guard log on its chain, open at the night the dragon came", draw: func(s *sculpt) {
		s.box(0, 0, 0, 46, 32, 2, redDk)
		s.box(1, 1, 2, 23, 31, 5, paper)
		s.box(23, 1, 2, 45, 31, 5, paper)
		s.box(22, 1, 4, 24, 31, 5, paperDk)
		for _, y := range []int{26, 22, 18, 14, 10, 6} {
			s.box(4, y, 5, 19-y%5, y+1, 6, paperDk)
		}
		s.front(30, 17, 5, 1, picClaw)
		// It wiped its feet: two prints side by side on a mat.
		s.box(28, 5, 5, 41, 12, 6, green)
		s.box(30, 6, 5, 34, 11, 6, greenLt)
		s.box(35, 6, 5, 39, 11, 6, greenLt)
		for y := 32; y < 56; y += 8 { // a link seen from the front, and one from its side
			s.box(20, y, 0, 26, y+6, 2, steel)
			s.box(22, y+2, 0, 24, y+4, 2, none)
			s.box(22, y+4, 0, 24, y+10, 4, steelDk)
		}
	}})
	for i, c := range []col{blue, cream, gold} {
		add(prop{name: []string{"parade_flag_one", "parade_flag_two", "parade_flag_three"}[i], quest: 9, what: []string{"The first flag of the parade, with one spot", "The second flag, with two spots", "The last flag, with three spots"}[i], draw: func(s *sculpt) {
			s.slab(-5, 0, -5, 5, 3, 5, 2, stone)
			s.box(-1, 3, -1, 1, 62, 1, wood)
			s.ball(0, 62, 0, 2.2, 2.2, 2.2, gold)
			for x := range 32 {
				d := 0
				if x > 24 {
					d = (x - 24) * 9 / 8
				}
				z := []int{0, 0, 1, 1, 1, 0, 0, -1}[x/4%8]
				s.box(1+x, 38, z-1, 2+x, 60, z+1, c)
				s.box(1+x, 49-d, z-1, 2+x, 49+d, z+1, none)
			}
			dot := gold
			if c == gold {
				dot = blue
			}
			if c == cream {
				dot = red
			}
			for k := range i + 1 {
				x := 4 + k*7
				s.paint(func() { s.box(x, 47, -3, x+4, 51, 4, dot); s.box(x+1, 46, -3, x+3, 52, 4, dot) })
			}
		}})
	}
}

// bigFoot is a giant's bare foot, toes to the south.
func bigFoot(s *sculpt, x int, wiggle int, left bool) {
	s.pebble(float64(x), 7, 10, 10, 7, 14, giant)
	s.pebble(float64(x), 15, 3, 7, 10, 7, giant)
	for i := range 5 {
		big := i
		if left {
			big = 4 - i
		}
		r := 2.5
		if big == 0 {
			r = 3.6
		}
		y := 4.0
		if wiggle >= 0 && (i+wiggle)%2 == 0 {
			y = 7
		}
		s.ball(float64(x)-8+float64(i)*4, y, 25, r, r+0.6, r+1.4, goldLt)
	}
}

func hangBanner(s *sculpt, lift int) {
	s.rod(-30, 62, 2, 30, 62, 2, 1.6, gold)
	for x := -28; x < 28; x++ {
		z := []int{0, 1, 1, 0}[(x+28)/7%4]
		s.box(x, 14+lift, z, x+1, 62, z+2, blue)
		s.box(x, 14+lift, z, x+1, 17+lift, z+2, gold)
		if x < -25 || x >= 25 {
			s.box(x, 14+lift, z, x+1, 62, z+2, goldDk)
		}
	}
	s.paint(func() {
		for z := range 4 {
			s.front(-9, 34, z, 2, plain(picFlame, 'y'))
		}
	})
}

// stoneChild is a child of grey light on a stone. pose 0 has its arms up,
// 1 its hands on its eyes, and 2 is no statue: it has a bucket on its head.
func stoneChild(s *sculpt, pose, wobble int) {
	s.slab(-14, 0, -12, 14, 8, 12, 3, stoneDk)
	s.slab(-12, 8, -10, 12, 10, 10, 3, stone)
	body, light := stone, stoneLt
	if pose == 2 {
		body, light = stoneLt, giant
	}
	for _, x := range []int{-7, 2} {
		s.box(x, 10, -3, x+5, 20, 3, body)
		s.box(x, 10, -3, x+5, 13, 6, body)
	}
	s.pebble(0, 27, 0, 9, 9, 6, body)
	h := 42.0
	w := float64(wobble)
	s.pebble(w, h, 0, 9, 8.5, 8, body)
	arm := func(d float64) {
		switch pose {
		case 0:
			s.rod(d*8, 31, 0, d*15, 44, 0, 2.4, body)
		case 1:
			s.rod(d*8, 31, 0, d*13, 35, 5, 2.4, body)
			s.rod(d*13, 35, 5, d*4, 42, 9, 2.4, light)
		case 2:
			s.rod(d*8, 31, 0, d*13, 24, 3, 2.4, body)
		}
	}
	arm(1)
	arm(-1)
	if pose == 0 {
		s.box(-5, 42, 7, -2, 45, 9, stoneDk)
		s.box(2, 42, 7, 5, 45, 9, stoneDk)
		s.box(-3, 37, 7, 3, 39, 9, stoneDk)
	}
	if pose == 2 {
		// A grin under the bucket, and a cheek that is not stone at all.
		s.box(wobble-4, 36, 7, wobble+4, 38, 9, ink)
		s.box(wobble-3, 37, 8, wobble-1, 38, 9, white)
		s.box(wobble+5, 38, 6, wobble+8, 40, 8, pink)
		s.box(wobble-8, 38, 6, wobble-5, 40, 8, pink)
		s.post(w, 0, 41, 56, 11.5, 9, wood)
		s.paint(func() { s.post(w, 0, 43, 45, 13, 13, steelDk); s.post(w, 0, 52, 54, 13, 13, steelDk) })
		s.rod(w+11, 46, 0, w+10, 36, 8, 1, steelDk)
	}
}

func giantBarrel(s *sculpt) {
	for y := range 47 {
		r := 19 + 4*(1-sq((float64(y)-23)/24))
		s.post(0, 0, float64(y), float64(y+1), r, r, wood)
	}
	s.post(0, 0, 6, 47, 17, 17, none)
	s.paint(func() {
		for a := -22; a < 23; a += 7 {
			s.box(a, 0, 0, a+1, 47, 24, woodDk)
			s.box(0, 0, a, 24, 47, a+1, woodDk)
			s.box(-24, 0, a, 0, 47, a+1, woodDk)
		}
	})
	for _, y := range []float64{5, 38} {
		s.paint(func() { s.post(0, 0, y, y+4, 25, 25, iron) })
	}
}

func hiding() {
	add(prop{name: "banner_empty", quest: 10, at: wall, what: "The long blue banner, with nobody behind it", draw: func(s *sculpt) { hangBanner(s, 0) }})
	add(prop{name: "banner_lifted", quest: 10, at: wall, what: "The banner lifted: nobody", draw: func(s *sculpt) { hangBanner(s, 26) }})
	for w := range 2 {
		add(prop{name: []string{"banner_feet_a", "banner_feet_b"}[w], quest: 10, at: wall, what: []string{"The banner with two very large feet under it", "The same, the toes wiggled"}[w], draw: func(s *sculpt) {
			hangBanner(s, 0)
			bigFoot(s, -13, w, true)
			bigFoot(s, 13, w, false)
		}})
	}
	add(prop{name: "barrel_giant", quest: 10, what: "The barrel, as high as a keeper, empty: a place to hide", draw: giantBarrel})
	add(prop{name: "barrel_giggle", quest: 10, what: "The barrel with the Giant Child's bottom stuck in it", draw: func(s *sculpt) {
		giantBarrel(s)
		// The seat of a pair of blue breeches, and two legs in the air.
		for _, d := range []float64{-1, 1} {
			s.ball(d*8, 49, 2, 10, 9, 12, blue)
			s.rod(d*10, 50, -6, d*13, 60, -12, 4.5, giant)
			s.ball(d*13, 62, -9, 5, 3, 7, giant)
		}
		s.paint(func() { s.box(-1, 40, 2, 1, 60, 20, blueDk) })
		s.box(5, 47, 12, 13, 55, 15, redLt) // the patch
		for _, y := range []int{47, 54} {
			for x := 5; x < 13; x += 2 {
				s.box(x, y, 15, x+1, y+1, 16, cream)
			}
		}
	}})
	add(prop{name: "statue_child_up", quest: 10, what: "A stone child with its arms up", draw: func(s *sculpt) { stoneChild(s, 0, 0) }})
	add(prop{name: "statue_child_hide", quest: 10, what: "A stone child with its hands on its eyes", draw: func(s *sculpt) { stoneChild(s, 1, 0) }})
	for w := range 2 {
		add(prop{name: []string{"statue_giggle_a", "statue_giggle_b"}[w], quest: 10, what: []string{"The statue that breathes: a bucket on its head and a grin", "The same, wobbled"}[w], draw: func(s *sculpt) { stoneChild(s, 2, w*2) }})
	}
	add(prop{name: "toy_box_giant", quest: 10, what: "The Giant Child's toy box, open", draw: func(s *sculpt) {
		s.box(0, 0, 0, 60, 30, 34, blue)
		s.box(3, 4, 3, 57, 30, 31, none)
		s.box(3, 3, 3, 57, 20, 31, blueDk)
		for _, b := range [][6]int{{0, 0, 33, 60, 4, 35}, {0, 27, 33, 60, 30, 35}, {0, 0, 33, 4, 30, 35}, {56, 0, 33, 60, 30, 35}} {
			s.box(b[0], b[1], b[2], b[3], b[4], b[5], gold)
		}
		s.front(21, 6, 34, 2, plain(picStar, 'Y'))
		for i := range 26 {
			s.box(0, 30+i, -i/3-3, 60, 31+i, -i/3, blue)
		}
		s.paint(func() { s.box(0, 52, -20, 60, 56, 4, gold) })
		s.ball(14, 28, 16, 9, 9, 9, red)
		s.paint(func() { s.box(4, 26, 5, 25, 30, 27, cream) })
		s.ball(34, 25, 18, 8, 8, 8, furLt) // a bear, up to its chin
		s.ball(28, 33, 18, 3, 3, 2, fur)
		s.ball(40, 33, 18, 3, 3, 2, fur)
		s.box(31, 26, 25, 33, 28, 27, ink)
		s.box(36, 26, 25, 38, 28, 27, ink)
		s.box(33, 23, 25, 36, 25, 27, fur)
		s.box(46, 18, 10, 54, 36, 18, greenLt)
		s.box(48, 36, 12, 52, 40, 16, gold)
	}})
	add(prop{name: "shoelace", quest: 10, what: "One shoelace, as long as a scarf", draw: func(s *sculpt) {
		for x := range 44 {
			z := int(7 + 6*math.Sin(float64(x)/6))
			c := teal
			if x/4%2 == 1 {
				c = tealLt
			}
			if x < 4 || x >= 40 {
				c = gold
			}
			s.box(x, 0, z, x+1, 2, z+3, c)
		}
	}})
	add(prop{name: "sock_toe", quest: 10, what: "The toe of a sock", draw: func(s *sculpt) {
		s.pebble(0, 7, 0, 9, 7, 10, redLt)
		s.paint(func() {
			s.box(-10, 0, -4, 10, 16, -2, cream)
			s.box(-10, 0, 0, 10, 16, 2, cream)
			s.box(-10, 0, 5, 10, 16, 12, cream)
		})
		s.box(-10, 0, -10, 10, 16, -6, none)
		s.box(-6, 3, -7, 6, 11, -4, none)
	}})
	add(prop{name: "coat_button", quest: 10, what: "One coat button", draw: func(s *sculpt) {
		s.wheel(8, 8, 0, 3, 8, violet)
		s.ring(8, 8, 3, 4, 8, 2, violetLt)
		for _, p := range [][2]int{{5, 5}, {9, 5}, {5, 9}, {9, 9}} {
			s.box(p[0], p[1], 0, p[0]+2, p[1]+2, 3, none)
		}
	}})
	add(prop{name: "sign_hide_hand", quest: 10, what: "The mark of a place to hide: a small painted hand", draw: func(s *sculpt) {
		s.box(8, 0, 1, 10, 12, 3, woodDk)
		s.slab(0, 10, 0, 18, 26, 3, 0, wood)
		s.box(0, 17, 2, 18, 18, 3, woodDk)
		s.front(5, 14, 3, 1, picHand)
	}})
	for _, p := range []struct {
		name string
		c, l col
	}{{"mud", mud, furLt}, {"blue", blue, blueLt}, {"pink", redLt, pink}} {
		add(prop{name: "splat_pot_" + p.name, quest: 10, what: "A paint pot for the splat game: " + p.name, draw: func(s *sculpt) {
			s.post(0, 0, 0, 14, 7, 8.5, onionLt)
			s.post(0, 0, 12, 15, 9.5, 9.5, onion)
			s.post(0, 0, 13, 15, 7.5, 7.5, p.c)
			s.ball(-2, 15, 1, 3, 1.5, 3, p.l)
			for _, d := range [][3]int{{-5, 6, 7}, {1, 3, 8}, {5, 9, 6}} {
				s.box(d[0], d[1], d[2], d[0]+3, 14, d[2]+3, p.c)
			}
		}})
	}
	add(prop{name: "milk_cup", quest: 10, what: "A small cup of milk. The Old Keeper put one out every evening", draw: milkCup})
	add(prop{name: "milk_cups", quest: 10, what: "Three hundred years of small cups of milk, or the first rows of them", draw: func(s *sculpt) {
		c := newSculpt()
		milkCup(c)
		for z := range 3 {
			for x := range 5 {
				s.put(c, x*12+z%2*4, 0, z*11)
			}
		}
	}})
	add(prop{name: "giggle", quest: 10, at: mid, what: "A giggle: a small gold bubble in the air", draw: func(s *sculpt) {
		s.ring(5, 5, 0, 2, 5, 1.6, glowWarm)
		s.box(3, 6, 0, 5, 8, 2, glow)
	}})
}

func milkCup(s *sculpt) {
	s.post(0, 0, 0, 8, 3.5, 4, cream)
	s.post(0, 0, 6, 8, 3, 3, white)
	s.paint(func() { s.post(0, 0, 3, 5, 5, 5, blueLt) })
	s.box(4, 2, -1, 6, 6, 1, cream)
	s.box(4, 3, -1, 5, 5, 1, none)
}

// songNote is one of the three notes, which a keeper can hold.
func songNote(s *sculpt, pic []string, c, rim col) {
	relief(s, 0, 0, 0, 3, 6, plain(pic, 'w'))
	s.paint(func() {
		s.box(0, 0, 0, 30, 30, 6, c)
		for d := range 2 {
			s.front(6, 6, 5-d*5, 2, plain(pic, 'w'))
		}
	})
	s.paint(func() {
		for _, z := range []int{0, 5} {
			for y := range 30 {
				for x := range 30 {
					if s.vox[vec{x, y, z}] == cream {
						s.set(x, y, z, rim)
					}
				}
			}
		}
	})
}

var notes3 = []struct {
	name, say string
	pic       []string
	c, rim    col
	cord      col
}{
	{"square", "low, a blue square", picSquare, blue, glowSky, blueLt},
	{"circle", "middle, a white circle", picCircle, white, glow, white},
	{"star", "high, a gold star", picStar, gold, glowWarm, goldLt},
}

func greatBell(s *sculpt) {
	r := func(y float64) float64 {
		switch {
		case y < 8:
			return 42 - y*0.6
		case y < 50:
			return 37 - (y-8)*0.28
		default:
			return 25 * sqrt(1-sq((y-50)/18))
		}
	}
	for y := range 66 {
		s.post(0, 0, float64(y), float64(y+1), r(float64(y)+0.5), r(float64(y)+0.5), gold)
		if y < 58 {
			s.post(0, 0, float64(y), float64(y+1), r(float64(y)+0.5)-4, r(float64(y)+0.5)-4, none)
		}
	}
	s.paint(func() {
		s.post(0, 0, 0, 4, 44, 44, goldDk)
		s.post(0, 0, 12, 14, 44, 44, goldLt)
		s.post(0, 0, 44, 46, 44, 44, goldLt)
	})
	s.paint(func() {
		for z := 24; z < 40; z++ {
			s.front(-13, 17, z, 3, plain(picFlame, 'Y'))
		}
	})
	s.ring(0, 72, -4, 4, 9, 4, goldDk)
}

func clapper(s *sculpt, sock bool) {
	s.box(-3, 18, -3, 3, 64, 3, iron)
	s.ball(0, 12, 0, 11, 11, 11, ironDk)
	if !sock {
		return
	}
	s.pebble(0, 13, 0, 15, 13, 15, redLt)
	s.pebble(0, 8, 9, 12, 8, 16, redLt)
	s.post(0, 0, 20, 44, 13, 11, redLt)
	s.paint(func() {
		for y := 22; y < 40; y += 6 {
			s.post(0, 0, float64(y), float64(y+3), 16, 16, cream)
		}
		s.box(-16, 0, 18, 16, 18, 30, cream)
		s.box(-16, 0, -16, 16, 9, -7, cream)
	})
	s.post(0, 0, 38, 45, 14, 14, cream)
	s.post(0, 0, 44, 47, 5, 5, none)
	s.box(-3, 40, -3, 3, 64, 3, iron)
	for i := range 4 {
		s.box(-11+i*6, 24, 11, -8+i*6, 27, 13, tealLt)
	}
}

func mouseToy(s *sculpt) {
	s.pebble(0, 8, 0, 6, 7, 5, straw)
	s.ball(0, 19, 0, 6.5, 6, 6, straw)
	for _, x := range []float64{-6, 6} {
		s.wheel(x, 26, -1, 2, 4, straw)
		s.wheel(x, 26, 1, 3, 2.4, pink)
	}
	s.box(-3, 19, 5, -1, 22, 7, ink)
	s.box(2, 19, 5, 4, 22, 7, ink)
	s.box(-1, 16, 5, 2, 18, 7, pink)
	s.box(-5, 11, -4, 5, 14, 6, red)
	s.box(2, 6, 4, 5, 12, 6, red)
	s.box(-7, 0, 0, -2, 3, 7, strawDk)
	s.box(2, 0, 0, 7, 3, 7, strawDk)
	s.rod(-6, 10, 1, -8, 5, 4, 1.6, straw)
	s.rod(6, 10, 1, 8, 5, 4, 1.6, straw)
	// A cheese on its tummy, because of its name.
	s.box(-3, 5, 4, 2, 9, 6, goldLt)
	s.box(-2, 7, 5, -1, 8, 7, goldDk)
}

func song() {
	for _, n := range notes3 {
		add(prop{name: "note_" + n.name, quest: 11, at: mid, what: "A note of the Evening Song: " + n.say, draw: func(s *sculpt) { songNote(s, n.pic, n.c, n.rim) }})
	}
	for got := range 4 {
		say := "with three empty shapes"
		if got > 0 {
			say = []string{"", "with the blue square", "with the blue square and the gold star", "with all three"}[got]
		}
		add(prop{name: []string{"song_card", "song_card_low", "song_card_low_high", "song_card_all"}[got], quest: 11, at: wall, what: "The song card, " + say, draw: func(s *sculpt) {
			s.slab(0, 0, 0, 44, 20, 2, 0, wood)
			s.box(2, 2, 2, 42, 18, 3, cream)
			for i, n := range notes3 {
				pic := plain(n.pic, 'Q')
				if got == 3 || got >= 1 && i == 0 || got == 2 && i == 2 {
					pic = n.pic
					if i == 1 {
						s.wheel(22, 10, 3, 4, 6, blueLt)
					}
				}
				z := 3
				if i == 1 && got == 3 {
					z = 4
				}
				s.front(4+i*14, 6, z, 1, pic)
			}
		}})
	}
	add(prop{name: "book_pressed_note", quest: 11, what: "A very flat book, with the blue note pressed in it like a flower", draw: func(s *sculpt) {
		s.box(0, 0, 0, 52, 1, 30, teal)
		s.box(1, 1, 1, 51, 3, 29, paper)
		s.box(25, 2, 1, 27, 3, 29, paperDk)
		s.lie(30, 3, 6, 2, picSquare)
		s.lie(8, 3, 10, 1, picFlower)
	}})
	add(prop{name: "mister_cheese", quest: 11, what: "Mister Cheese, the Giant Child's rag mouse", draw: mouseToy})
	add(prop{name: "mister_cheese_asleep", quest: 11, at: hung, what: "Mister Cheese asleep in a hammock, under a very small blanket made of a sock, with a night light", draw: func(s *sculpt) {
		for x := -28; x < 28; x++ {
			y := x * x / 60
			s.box(x, y, -9, x+1, y+2, 9, paper)
			s.box(x, y, -9, x+1, y+4, -7, paperDk)
			s.box(x, y, 7, x+1, y+4, 9, paperDk)
		}
		for _, d := range []float64{-1, 1} {
			s.rod(d*28, 14, -7, d*31, 26, 0, 1.2, strawDk)
			s.rod(d*28, 14, 7, d*31, 26, 0, 1.2, strawDk)
		}
		s.ball(-14, 11, 0, 7, 6, 6, glow) // the night light is on its face
		s.ball(-19, 16, -4, 3, 3, 2, pink)
		s.ball(-19, 16, 4, 3, 3, 2, pink)
		s.box(-11, 11, 5, -8, 12, 7, ink)
		s.box(-18, 11, 5, -15, 12, 7, ink)
		s.box(-14, 8, 5, -12, 10, 8, pink)
		s.pebble(6, 6, 0, 16, 6, 7, redLt)
		s.paint(func() {
			for x := -8; x < 20; x += 6 {
				s.box(x, 0, -9, x+3, 14, 9, cream)
			}
		})
		// A night light: the tower is dark.
		s.rod(28, 27, 0, 14, 34, 0, 1, strawDk)
		s.box(8, 22, -3, 14, 30, 3, glowWarm)
		s.box(7, 30, -4, 15, 32, 4, gold)
		s.box(7, 21, -4, 15, 22, 4, gold)
		s.box(10, 32, -1, 12, 34, 1, strawDk)
	}})
	add(prop{name: "bell_great", quest: 11, at: hung, what: "The Spire's great bell", draw: greatBell})
	add(prop{name: "bell_clapper", quest: 11, at: hung, what: "Its clapper, bare", draw: func(s *sculpt) { clapper(s, false) }})
	add(prop{name: "bell_clapper_sock", quest: 11, at: hung, what: "Its clapper in the knitted sock that made it say fwump", draw: func(s *sculpt) { clapper(s, true) }})
	add(prop{name: "sock_giant", quest: 11, what: "The sock on the floor, as big as a cart", draw: func(s *sculpt) {
		s.fill(-26, 0, -14, 30, 14, 24, redLt, func(x, y, z float64) bool {
			h := 9.0
			if y > h {
				return false
			}
			leg := x > -26 && x < 12 && z > -12 && z < 8
			foot := sq((x-14)/13)+sq((z-7)/15) <= 1
			edge := 1 - sq(y/h)
			return leg && z > -12+3*(1-edge) && z < 8-3*(1-edge) || foot && sq((x-14)/13)+sq((z-7)/15) <= 0.6+0.4*edge
		})
		s.paint(func() {
			for x := -16; x < 8; x += 8 {
				s.box(x, 0, -14, x+4, 14, 8, cream)
			}
			s.box(0, 0, 13, 40, 14, 40, cream)
			s.ball(24, 6, -5, 7, 9, 6, cream)
		})
		s.box(-26, 0, -13, -21, 10, 9, cream)
		s.box(-27, 3, -9, -22, 7, 5, burnt)
	}})
	for _, n := range notes3 {
		add(prop{name: "bell_rope_" + n.name, quest: 11, at: hung, what: "The bell rope with the " + n.name + ": " + n.say, draw: func(s *sculpt) {
			for y := 24; y < 64; y++ {
				c := straw
				if y/3%2 == 0 {
					c = strawDk
				}
				s.box(-2, y, -2, 2, y+1, 2, c)
			}
			s.post(0, 0, 0, 9, 5, 3, n.cord)
			s.box(-3, 8, -3, 3, 26, 3, n.cord)
			relief(s, -9, 24, 2, 2, 2, n.pic)
			s.box(-9, 24, 1, 9, 42, 2, none)
			relief(s, -9, 24, -4, 2, 2, n.pic)
		}})
	}
	add(prop{name: "spire_rope", quest: 11, coarse: 8, what: "Eight blocks of the bell's rope, as thick as a tree. One stands on the next", draw: func(s *sculpt) {
		for y := range 64 {
			for i := range 3 {
				a := float64(i)*2*math.Pi/3 + float64(y)/64*2*math.Pi/3
				c := []col{straw, strawDk, crust}[i]
				s.fill(-9, float64(y), -9, 9, float64(y+1), 9, c, func(x, _, z float64) bool {
					return math.Hypot(x-3.6*math.Cos(a), z-3.6*math.Sin(a)) <= 4.2
				})
			}
		}
	}})
	add(prop{name: "nap_corner", quest: 11, what: "Where the creatures of the Spire sleep: three pillows and a blanket", draw: func(s *sculpt) {
		s.pebble(0, 1.5, 6, 27, 2.5, 15, blue)
		s.paint(func() {
			for x := -26; x < 28; x += 9 {
				s.box(x, 0, -12, x+3, 6, 24, blueLt)
			}
		})
		s.pebble(-14, 5, -8, 11, 5, 7, cream)
		s.pebble(10, 5, -10, 11, 5, 7, redLt)
		s.pebble(0, 12, -10, 10, 5, 7, goldLt)
		s.paint(func() { s.box(-15, 0, -16, -13, 12, 0, paperDk); s.box(9, 0, -18, 11, 10, -2, cream) })
	}})
	add(prop{name: "sign_asleep", quest: 11, at: hung, what: "The creatures' sign on each landing: a sleeping moon", draw: func(s *sculpt) {
		s.box(0, 0, 0, 24, 20, 2, wood)
		s.box(1, 1, 2, 23, 19, 3, night)
		s.front(7, 5, 3, 1, picMoon)
		s.box(9, 9, 3, 11, 10, 4, ink)
		s.rod(4, 20, 1, 12, 27, 1, 1, straw)
		s.rod(20, 20, 1, 12, 27, 1, 1, straw)
	}})
	add(prop{name: "house_bell", quest: 11, at: hung, what: "A reward: three small bells for a house, which ring the three notes", draw: func(s *sculpt) {
		s.box(0, 26, 2, 44, 30, 6, wood)
		s.box(-1, 25, 1, 1, 31, 7, gold)
		s.box(43, 25, 1, 45, 31, 7, gold)
		s.box(20, 30, 3, 24, 34, 5, iron)
		for i, n := range notes3 {
			x := float64(8 + i*14)
			r := 6.5 - float64(i)
			s.box(int(x)-1, 22, 3, int(x)+1, 26, 5, iron)
			s.post(x, 4, 22-r*2, 22, r, r*0.5, gold)
			s.post(x, 4, 22-r*2, 23-r*2, r+1, r+1, goldDk)
			s.front(int(x)-4, 0, 7, 1, n.pic)
			s.box(int(x), 8, 4, int(x)+1, 12, 5, straw)
		}
	}})
}
