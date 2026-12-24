package main

import "math"

// The props of quests 12 to 17, the Odd Jobs.

func init() {
	houseBoo()
	soup()
	boots()
	bricks()
	stars()
	statues()
}

// sitter is one of the five in the house's portraits.
type sitter struct {
	name, say   string
	wall        col
	hair, coat  col
	skin        col
	hat, beard  bool
	bun, collar bool
	cat         bool
}

var sitters = []sitter{
	{name: "aunt", say: "an aunt with a bun", wall: teal, hair: steelLt, coat: violet, skin: furLt, bun: true, collar: true},
	{name: "sailor", say: "a sailor with a beard", wall: blueLt, hair: fur, coat: blueDk, skin: furLt, hat: true, beard: true},
	{name: "baker", say: "a baker", wall: green, hair: burnt, coat: cream, skin: fur, hat: true},
	{name: "uncle", say: "an uncle with a very large moustache", wall: red, hair: woodDk, coat: greenDk, skin: furLt, collar: true, beard: true},
	{name: "cat", say: "a cat who owned the house", wall: violet, hair: steelDk, coat: gold, skin: steelDk, cat: true},
}

// portrait has its eyes look west (-1), ahead (0) or east (1), as seen.
func portrait(s *sculpt, p sitter, look int) {
	s.slab(0, 0, 0, 30, 38, 3, 0, goldDk)
	for _, b := range [][4]int{{0, 0, 30, 3}, {0, 35, 30, 38}, {0, 0, 3, 38}, {27, 0, 30, 38}} {
		s.box(b[0], b[1], 3, b[2], b[3], 5, gold)
	}
	for _, c := range [][2]int{{0, 0}, {26, 0}, {0, 34}, {26, 34}} {
		s.box(c[0], c[1], 5, c[0]+4, c[1]+4, 6, goldLt)
	}
	z := 3
	s.box(3, 3, 2, 27, 35, 3, p.wall)
	s.fill(3, 3, 3, 27, 14, 4, p.coat, func(x, y, _ float64) bool { return sq((x-15)/11)+sq((y-3)/10) <= 1 })
	s.box(9, 12, z, 21, 28, z+1, p.skin)
	s.box(8, 14, z, 22, 26, z+1, p.skin)
	s.box(8, 25, z, 22, 30, z+1, p.hair)
	s.box(7, 20, z, 9, 30, z+1, p.hair)
	s.box(21, 20, z, 23, 30, z+1, p.hair)
	if p.cat {
		s.box(7, 20, z, 23, 28, z+1, p.skin)
		s.box(7, 28, z, 11, 33, z+1, p.skin)
		s.box(19, 28, z, 23, 33, z+1, p.skin)
		s.box(8, 28, z+1, 10, 31, z+2, pink)
		s.box(20, 28, z+1, 22, 31, z+2, pink)
		s.box(14, 17, z+1, 16, 19, z+2, pink)
		s.box(10, 15, z, 20, 18, z+1, steelLt)
	}
	if p.bun {
		s.fill(11, 28, 3, 19, 35, 4, p.hair, func(x, y, _ float64) bool { return sq(x-15)+sq(y-31) <= 13 })
	}
	if p.hat && p.coat == cream {
		s.box(8, 27, z, 22, 30, z+1, white)
		s.box(6, 29, z, 24, 34, z+1, white)
	} else if p.hat {
		s.box(6, 27, z, 24, 29, z+1, ink)
		s.box(8, 29, z, 22, 33, z+1, blueDk)
		s.box(13, 29, z+1, 17, 32, z+2, gold)
	}
	if p.beard && p.hat {
		s.box(8, 9, z, 22, 16, z+1, p.hair)
		s.box(10, 7, z, 20, 9, z+1, p.hair)
	} else if p.beard {
		s.box(8, 15, z+1, 22, 18, z+2, p.hair)
		s.box(6, 17, z+1, 9, 20, z+2, p.hair)
		s.box(21, 17, z+1, 24, 20, z+2, p.hair)
	}
	if p.collar {
		s.box(10, 10, z+1, 20, 12, z+2, white)
	}
	for _, x := range []int{9, 16} {
		s.box(x, 20, z+1, x+5, 25, z+2, white)
		s.box(x+1+look, 21, z+1, x+4+look, 24, z+2, ink)
	}
	if !p.beard && !p.cat {
		s.box(13, 15, z+1, 17, 16, z+2, redDk)
	}
}

var shapesOfDoor = []struct {
	name string
	pic  []string
}{{"round", picRound}, {"square", picSquareDoor}, {"pointed", picPointed}}

func lever(s *sculpt, pic []string, down bool) {
	s.slab(0, 0, 0, 18, 30, 3, 0, iron)
	s.box(1, 15, 3, 17, 29, 4, paper)
	s.front(2, 15, 4, 2, pic)
	s.box(6, 3, 3, 12, 13, 4, ironDk)
	y := 11.0
	if down {
		y = 4
	}
	s.rod(9, 8, 3, 9, y+(y-8), 11, 1.4, steel)
	s.ball(9, y+(y-8), 12, 2.8, 2.8, 2.8, red)
}

func smallDoor(s *sculpt, kind string) {
	in := func(x, y, r float64) bool {
		x -= 24
		switch kind {
		case "round":
			return math.Hypot(x, y-25) <= r
		case "square":
			return math.Abs(x) <= r-2 && y <= 25+r
		}
		return math.Abs(x) <= r-2 && y <= 26+r-math.Abs(x)*0.95
	}
	s.fill(0, 0, 0, 48, 56, 5, woodDk, func(x, y, _ float64) bool { return y >= 0 && in(x, y, 24) })
	c := map[string]col{"round": teal, "square": red, "pointed": violet}[kind]
	s.fill(0, 0, 3, 48, 56, 6, c, func(x, y, _ float64) bool { return y >= 2 && in(x, y, 20.5) })
	s.fill(0, 0, 5, 48, 56, 6, ink, func(x, y, _ float64) bool {
		return y >= 2 && in(x, y, 20.5) && int(x)%8 == 0
	})
	s.box(34, 22, 6, 38, 26, 8, gold)
}

func wardrobe(s *sculpt, open bool) {
	s.box(0, 3, 0, 46, 60, 22, wood)
	s.box(-1, 58, -1, 47, 62, 24, woodLt)
	s.box(0, 0, 0, 5, 3, 22, woodDk)
	s.box(41, 0, 0, 46, 3, 22, woodDk)
	s.box(3, 6, 2, 43, 56, 22, none)
	s.box(3, 6, 2, 43, 7, 22, woodDk)
	if !open {
		s.box(3, 6, 20, 23, 56, 22, woodLt)
		s.box(23, 6, 20, 43, 56, 22, woodLt)
		s.box(22, 6, 21, 24, 56, 22, woodDk)
		for _, x := range []int{6, 26} {
			s.box(x, 10, 22, x+14, 52, 23, wood)
			s.box(x+2, 12, 22, x+12, 50, 23, woodLt)
		}
		s.box(19, 30, 22, 21, 33, 24, gold)
		s.box(25, 30, 22, 27, 33, 24, gold)
		return
	}
	s.box(3, 52, 10, 43, 54, 12, steelLt)
	for _, k := range []struct {
		x int
		c col
	}{{5, blue}, {31, violet}} {
		s.box(k.x, 14, 6, k.x+10, 50, 16, k.c)
		s.box(k.x+2, 50, 9, k.x+8, 52, 13, k.c)
		s.box(k.x+4, 14, 16, k.x+6, 50, 17, goldLt)
	}
	for i := range 18 {
		s.box(1-i*2/5, 6, 22+i, 3-i*2/5, 56, 23+i, woodLt)
		s.box(43+i*2/5, 6, 22+i, 45+i*2/5, 56, 23+i, woodLt)
	}
}

func houseBoo() {
	for _, p := range sitters {
		for look := -1; look <= 1; look++ {
			n := []string{"left", "ahead", "right"}[look+1]
			to := []string{"to the left", "ahead", "to the right"}[look+1]
			add(prop{name: "portrait_" + p.name + "_" + n, quest: 12, at: wall, what: "A portrait of " + p.say + ", who looks " + to, draw: func(s *sculpt) { portrait(s, p, look) }})
		}
	}
	add(prop{name: "stair_wrong", quest: 12, what: "The stair that goes the wrong way: the arrows on its carpet run down it", draw: func(s *sculpt) {
		for i := range 8 {
			s.box(0, 0, 56-i*7-7, 44, 6+i*6, 56-i*7, wood)
			s.box(0, 4+i*6, 56-i*7-7, 44, 6+i*6, 56-i*7+1, woodLt)
			s.paint(func() { s.box(12, 4+i*6, 56-i*7-7, 32, 6+i*6, 56-i*7+1, redDk) })
			// An arrow on each step: its point is at the step's edge.
			for d := range 5 {
				s.paint(func() { s.box(17+d, 5+i*6, 51-i*7+d, 27-d, 6+i*6, 52-i*7+d, gold) })
			}
		}
		for _, x := range []int{0, 41} {
			for i := range 8 {
				s.box(x, 6+i*6, 52-i*7-2, x+3, 18+i*6, 52-i*7+1, woodDk)
			}
			s.rod(float64(x)+1.5, 19, 53, float64(x)+1.5, 61, 4, 2, woodLt)
			s.ball(float64(x)+1.5, 21, 53, 3, 3, 3, gold)
		}
	}})
	add(prop{name: "bookcase", quest: 12, at: wall, what: "The bookcase with one book that sticks out. It swings open as a door", draw: func(s *sculpt) {
		s.box(0, 0, 0, 48, 62, 2, woodDk)
		s.box(0, 0, 0, 3, 62, 14, wood)
		s.box(45, 0, 0, 48, 62, 14, wood)
		s.box(-1, 60, 0, 49, 63, 15, woodLt)
		covers := []col{red, blue, green, violet, teal, gold, redDk, blueDk, greenDk}
		n := 0
		for shelf := range 4 {
			y := shelf * 15
			s.box(3, y, 0, 45, y+2, 14, wood)
			for x := 4; x < 42; {
				w := 3 + (n*7+shelf)%3
				h := 9 + (n*5)%4
				if x+w > 44 {
					break
				}
				out := shelf == 2 && x > 20 && x < 26
				z := 11
				c := covers[n%len(covers)]
				if out {
					w, h, z, c = 6, 11, 21, redLt
				}
				s.box(x, y+2, 2, x+w, y+2+h, z, c)
				if out {
					s.front(x, y+6, z, 1, []string{".YY...", "YYYY..", "YYYY..", "YkYY..", "YYYY.."})
				}
				x += w
				n++
			}
		}
	}})
	add(prop{name: "book_not_a_door", quest: 12, at: mid, what: "The book that sticks out: *Not a Door*, with a door on it, crossed out", draw: func(s *sculpt) {
		s.box(0, 0, 0, 22, 28, 2, redLt)
		s.box(1, 1, 2, 21, 27, 5, paper)
		s.box(0, 0, 5, 22, 28, 7, redLt)
		s.box(0, 0, 0, 2, 28, 7, redDk)
		s.front(5, 7, 7, 2, picSquareDoor)
		for i := range 18 {
			s.box(3+i, 5+i, 8, 5+i, 7+i, 9, white)
			s.box(20-i, 5+i, 8, 22-i, 7+i, 9, white)
		}
	}})
	for _, d := range shapesOfDoor {
		for _, down := range []bool{false, true} {
			n := "up"
			if down {
				n = "down"
			}
			add(prop{name: "lever_" + d.name + "_" + n, quest: 12, at: wall, what: "The lever of the " + d.name + " door, " + n, draw: func(s *sculpt) { lever(s, d.pic, down) }})
		}
		add(prop{name: "door_" + d.name, quest: 12, at: wall, what: "The " + d.name + " door", draw: func(s *sculpt) { smallDoor(s, d.name) }})
	}
	for _, up := range []bool{false, true} {
		n, say := "lampshade", "The lampshade the ghost hides under, shut to the floor"
		if up {
			n, say = "lampshade_peek", "The lampshade lifted a little: a white hem, and the edge of a saucepan lid"
		}
		add(prop{name: n, quest: 12, what: say, draw: func(s *sculpt) {
			lift := 0.0
			if up {
				lift = 6
				s.post(0, 0, 0, 8, 9, 8, white)
				for x := -9; x < 9; x += 5 {
					s.box(x, 0, -10, x+2, 1, 10, none)
				}
				s.wheel(0, 5, 10, 12, 5, steel)
				s.box(-1, 4, 12, 1, 6, 14, ink)
			}
			s.post(0, 0, lift+2, lift+24, 15, 8, redLt)
			s.post(0, 0, lift+2, lift+23, 13, 6.5, none)
			s.post(0, 0, lift+22, lift+24, 8, 8, gold)
			s.paint(func() { s.post(0, 0, lift+2, lift+4, 16, 16, gold) })
			for a := 0; a < 360; a += 12 {
				x, z := 14.5*math.Cos(float64(a)*math.Pi/180), 14.5*math.Sin(float64(a)*math.Pi/180)
				s.rod(x, lift, z, x, lift+2, z, 0.9, goldLt)
			}
			s.ball(0, lift+25, 0, 2, 2, 2, goldDk)
		}})
	}
	add(prop{name: "saucepan_lid", quest: 12, at: mid, what: "The ghost's shield, which is a saucepan lid", draw: func(s *sculpt) {
		s.wheel(8, 8, 0, 2, 8.5, steelDk)
		s.wheel(8, 8, 2, 3, 7, steel)
		s.wheel(8, 8, 3, 4, 4, steelLt)
		s.box(7, 7, 4, 10, 10, 7, ink)
	}})
	add(prop{name: "wardrobe_shut", quest: 12, at: wall, what: "The wardrobe, shut", draw: func(s *sculpt) { wardrobe(s, false) }})
	add(prop{name: "wardrobe_open", quest: 12, at: wall, what: "The wardrobe open: two coats, and room for a burglar between them", draw: func(s *sculpt) { wardrobe(s, true) }})
	add(prop{name: "coat_hanger", quest: 12, at: mid, what: "The coat hanger he holds in front of his face", draw: func(s *sculpt) {
		s.rod(0, 0, 1, 24, 0, 1, 1.1, woodLt)
		s.rod(0, 0, 1, 12, 7, 1, 1.1, woodLt)
		s.rod(24, 0, 1, 12, 7, 1, 1.1, woodLt)
		s.rod(12, 7, 1, 12, 10, 1, 1, steelDk)
		s.ring(13, 12, 0, 2, 3.6, 1.5, steelDk)
		s.box(9, 9, 0, 12, 13, 2, none)
		s.box(11, 7, 0, 13, 10, 2, steelDk)
	}})
	add(prop{name: "table_three", quest: 12, what: "The kitchen table for three, with a chair each: a small one, a tidy one, and one for whoever comes", draw: func(s *sculpt) {
		s.post(0, 0, 0, 3, 8, 7, woodDk)
		s.post(0, 0, 3, 18, 3, 3, wood)
		s.post(0, 0, 18, 21, 17, 17, woodLt)
		s.paint(func() {
			for x := -16; x < 17; x += 8 {
				s.box(x, 20, -17, x+4, 21, 17, cream)
			}
		})
		seat := func(x, z, back int, c col) {
			for _, a := range []int{x - 5, x + 3} {
				for _, b := range []int{z - 5, z + 3} {
					s.box(a, 0, b, a+2, 10, b+2, woodDk)
				}
			}
			s.box(x-6, 10, z-6, x+6, 13, z+6, c)
			switch back {
			case 0:
				s.box(x-6, 13, z-6, x+6, 30, z-4, c)
			case 1:
				s.box(x-6, 13, z-6, x-4, 27, z+6, c)
			case 2:
				s.box(x+4, 13, z-6, x+6, 27, z+6, c)
			}
		}
		seat(0, -23, 0, teal)
		seat(-24, 4, 1, violetLt)
		seat(24, 4, 2, red)
		for _, p := range [][2]int{{0, -11}, {-11, 3}, {11, 3}} {
			s.box(p[0]-3, 21, p[1]-3, p[0]+3, 22, p[1]+3, white)
			s.box(p[0]-2, 22, p[1]-2, p[0]+2, 26, p[1]+2, blueLt)
			s.box(p[0]-1, 25, p[1]-1, p[0]+1, 26, p[1]+1, crustDk)
		}
	}})
	add(prop{name: "teapot", quest: 12, what: "The kitchen's teapot", draw: func(s *sculpt) {
		s.pebble(0, 9, 0, 10, 8, 9, blueLt)
		s.post(0, 0, 0, 2, 6, 6, blue)
		s.post(0, 0, 15, 18, 6, 4, blue)
		s.ball(0, 19.5, 0, 2, 2, 2, gold)
		s.rod(9, 7, 0, 16, 14, 0, 2.2, blueLt)
		s.ring(-11, 10, -1, 2, 6, 2.2, blue)
		s.paint(func() {
			for z := 5; z < 11; z++ {
				s.front(-4, 4, z, 1, plain(picHeart, 'W'))
			}
		})
	}})
	add(prop{name: "coin_jar", quest: 12, what: "A jar for a present, almost full of coins", draw: func(s *sculpt) {
		s.slab(-8, 0, -8, 8, 20, 8, 3, waterLt)
		s.slab(-7, 20, -7, 7, 23, 7, 2, strawDk)
		s.paint(func() {
			for y := 1; y < 16; y += 2 {
				s.box(-8, y, 5, 8, y+1, 9, gold)
				s.box(-8, y+1, 5, 8, y+2, 9, goldLt)
				s.box(5, y, -8, 9, y+1, 8, gold)
				s.box(5, y+1, -8, 9, y+2, 8, goldLt)
			}
		})
		s.box(-4, 6, 8, 4, 13, 9, paper)
		s.front(-2, 8, 9, 1, []string{"R.R.", "RRR.", ".R.."})
	}})
	add(prop{name: "biscuit_tin", quest: 12, what: "The biscuits in the cellar, for whoever tried the wrong way first", draw: func(s *sculpt) {
		s.slab(-11, 0, -8, 11, 9, 8, 2, red)
		s.paint(func() { s.box(-11, 3, -9, 11, 6, 9, cream) })
		s.box(-9, 8, -6, 9, 10, 6, burnt)
		for i, p := range [][2]int{{-6, -3}, {0, -3}, {6, -2}, {-4, 3}, {3, 3}} {
			s.ball(float64(p[0]), 10+float64(i%2), float64(p[1]), 3.4, 2, 3, crust)
			s.box(p[0]-1, 11+i%2, p[1], p[0], 12+i%2, p[1]+1, burnt)
		}
	}})
}

// vegetable legs: two little legs with boots, one step or the other.
func legs(s *sculpt, step int, wide float64, c col) {
	for i, d := range []float64{-1, 1} {
		f := 0.0
		if step != 0 {
			f = float64(step) * d * 4
		}
		up := 0.0
		if (i == 0) == (step > 0) && step != 0 {
			up = 2
		}
		s.rod(d*wide, 8, 0, d*wide, 3+up, f, 1.3, c)
		s.box(int(d*wide)-2, int(up), int(f)-2, int(d*wide)+2, int(up)+3, int(f)+4, woodDk)
	}
}

func face(s *sculpt, y, z, wide int, mouth string) {
	for _, x := range []int{-wide - 2, wide - 1} {
		s.box(x, y, z, x+3, y+4, z+1, white)
		s.box(x+1, y, z+1, x+3, y+3, z+2, ink)
	}
	switch mouth {
	case "smile":
		s.front(-3, y-5, z, 1, []string{"k....k", "kkkkkk", ".kkkk."})
	case "oh":
		s.box(-2, y-6, z, 2, y-2, z+1, ink)
	case "sad":
		s.front(-3, y-5, z, 1, []string{".kkkk.", "k....k"})
	case "eep":
		s.box(-3, y-4, z, 3, y-3, z+1, ink)
	}
}

func carrotOne(s *sculpt, step int, towel bool) {
	legs(s, step, 4, carrot)
	s.post(0, 0, 6, 40, 4.5, 9, carrot)
	s.paint(func() {
		for _, y := range []int{12, 18, 33} {
			s.box(-9, y, 5, -1, y+1, 12, carrotLt)
			s.box(2, y+3, 5, 9, y+4, 12, carrotLt)
		}
	})
	s.pebble(0, 40, 0, 9, 3, 9, carrot)
	for i, d := range [][2]float64{{-7, 0}, {-3, 2}, {0, -2}, {4, 1}, {8, -1}} {
		s.rod(d[0]/3, 42, d[1]/2, d[0], 52+float64(i%2)*4, d[1], 1.6, leaf)
	}
	z := 7
	face(s, 29, z, 3, map[bool]string{false: "smile", true: "smile"}[towel])
	for _, d := range []float64{-1, 1} {
		h := 22.0
		if step != 0 {
			h = 26 + d*float64(step)*3
		}
		s.rod(d*7, 24, 0, d*13, h, 3, 2.2, carrot)
	}
	if towel {
		s.paint(func() { s.post(0, 0, 12, 22, 14, 14, cream); s.post(0, 0, 14, 16, 14, 14, redLt) })
		s.post(0, 0, 40, 47, 10, 7, cream)
		s.paint(func() { s.post(0, 0, 42, 44, 14, 14, redLt) })
	}
}

func onionOne(s *sculpt, mood string) {
	if mood != "towel" {
		legs(s, 0, 4, onion)
	}
	s.ball(0, 14, 0, 11, 10, 10, onion)
	s.post(0, 0, 22, 30, 4, 1.5, onionLt)
	s.paint(func() {
		for _, x := range []int{-8, 6} {
			s.box(x, 0, -14, x+2, 30, 14, onionLt)
		}
	})
	s.rod(0, 29, 0, 3, 34, 0, 1.2, leaf)
	s.rod(0, 29, 0, -3, 33, 1, 1.2, leaf)
	switch mood {
	case "cry":
		face(s, 14, 9, 4, "sad")
		for _, x := range []int{-6, 4} {
			s.box(x, 7, 9, x+2, 14, 11, water)
			s.box(x, 3, 10, x+2, 6, 12, waterLt)
		}
		s.slab(-9, 0, 9, 9, 1, 18, 3, waterLt)
	case "happy":
		face(s, 14, 9, 4, "smile")
		s.rod(10, 14, 0, 17, 20, 4, 1.4, onion)
		s.rod(-10, 14, 0, -15, 9, 3, 1.4, onion)
	case "towel":
		face(s, 15, 9, 4, "smile")
		s.paint(func() { s.ball(0, 6, 0, 14, 5, 14, cream); s.box(-14, 7, -14, 14, 9, 14, blueLt) })
		s.box(-7, 0, 0, -2, 3, 9, woodDk)
		s.box(2, 0, 0, 7, 3, 9, woodDk)
	}
}

func pepperOne(s *sculpt, mood string, step int) {
	sit := mood == "dizzy" || mood == "towel"
	y := 0.0
	if !sit {
		legs(s, step, 4, green)
		y = 5
	}
	for _, d := range [][2]float64{{-4, -3}, {4, -3}, {-4, 3}, {4, 3}} {
		s.pebble(d[0], y+10, d[1], 6.5, 10, 6.5, green)
	}
	s.post(0, 0, y+19, y+22, 4, 2, greenDk)
	s.rod(0, y+21, 0, 3, y+26, 0, 1.4, greenDk)
	z := 9
	iy := int(y)
	red1 := 2.6
	switch mood {
	case "run":
		face(s, iy+14, z, 4, "")
		s.box(-3, iy+4, z, 3, iy+6, z+1, ink)
	case "ahh":
		red1 = 4.2
		for _, x := range []int{-7, 3} {
			s.box(x, iy+14, z, x+5, iy+15, z+1, ink)
		}
		s.box(-3, iy+1, z, 3, iy+6, z+1, ink)
	case "dizzy":
		for _, x := range []int{-7, 3} {
			s.front(x, iy+12, z, 1, []string{"k.k", ".k.", "k.k"})
		}
		s.box(-2, iy+4, z, 2, iy+6, z+1, ink)
		for i := range 5 {
			a := float64(i) * 72 * math.Pi / 180
			x, w := 13*math.Cos(a), 11*math.Sin(a)
			s.box(int(x)-2, 27, int(w)-1, int(x)+2, 29, int(w)+1, glowWarm)
			s.box(int(x)-1, 26, int(w)-1, int(x)+1, 30, int(w)+1, glowWarm)
		}
	case "towel":
		face(s, iy+14, z, 4, "")
		s.front(-4, 9, z, 1, []string{"k......k", ".kkkkkk."})
		s.paint(func() { s.box(-14, 0, -14, 14, 8, 14, cream); s.box(-14, 5, -14, 14, 7, 14, greenLt) })
	}
	s.ball(0, y+10.5, 11, red1, red1, red1, red)
	if sit {
		s.box(-8, 0, 6, -3, 4, 15, woodDk)
		s.box(3, 0, 6, 8, 4, 15, woodDk)
	}
}

func soup() {
	for i := range 2 {
		n, st := []string{"a", "b"}[i], []int{1, -1}[i]
		add(prop{name: "carrot_run_" + n, quest: 13, what: "The carrot, as long as a keeper, on the run: step " + n, draw: func(s *sculpt) { carrotOne(s, st, false) }})
	}
	add(prop{name: "carrot_stand", quest: 13, what: "The carrot, caught looking", draw: func(s *sculpt) { carrotOne(s, 0, false) }})
	add(prop{name: "carrot_towel", quest: 13, what: "The carrot after its swim, in a towel", draw: func(s *sculpt) { carrotOne(s, 0, true) }})
	add(prop{name: "onion_cry", quest: 13, what: "The onion, crying", draw: func(s *sculpt) { onionOne(s, "cry") }})
	add(prop{name: "onion_happy", quest: 13, what: "The onion cheered up, with a hand out to hold", draw: func(s *sculpt) { onionOne(s, "happy") }})
	add(prop{name: "onion_towel", quest: 13, what: "The onion in a towel", draw: func(s *sculpt) { onionOne(s, "towel") }})
	for i := range 2 {
		n, st := []string{"a", "b"}[i], []int{1, -1}[i]
		add(prop{name: "pepper_run_" + n, quest: 13, what: "The pepper with the red nose, on the run: step " + n, draw: func(s *sculpt) { pepperOne(s, "run", st) }})
	}
	add(prop{name: "pepper_ahh", quest: 13, what: "The pepper about to sneeze: ah, ah", draw: func(s *sculpt) { pepperOne(s, "ahh", 0) }})
	add(prop{name: "pepper_dizzy", quest: 13, what: "The pepper after its sneeze, sitting down, with stars. Now", draw: func(s *sculpt) { pepperOne(s, "dizzy", 0) }})
	add(prop{name: "pepper_towel", quest: 13, what: "The pepper in a towel", draw: func(s *sculpt) { pepperOne(s, "towel", 0) }})
	add(prop{name: "ladder_pot", quest: 13, what: "The small ladder to the big pot, with a plank to jump from", draw: func(s *sculpt) {
		for _, x := range []float64{2, 20} {
			s.rod(x, 0, 24, x, 46, 6, 1.8, wood)
		}
		for i := range 6 {
			y := float64(6 + i*7)
			s.rod(2, y, 24-y*18/46, 20, y, 24-y*18/46, 2.1, woodLt)
		}
		s.box(3, 45, -16, 19, 48, 8, woodLt)
		s.paint(func() { s.box(3, 45, -16, 19, 48, -12, redLt) })
	}})
	add(prop{name: "towel_rail", quest: 13, what: "Three towels on a rail: a long one, a round one, and one with a hole for a nose", draw: func(s *sculpt) {
		for _, x := range []int{0, 54} {
			s.box(x, 0, 3, x+3, 36, 6, wood)
			s.box(x-1, 0, -2, x+4, 3, 11, woodDk)
		}
		s.box(0, 34, 3, 57, 37, 6, woodLt)
		for i, t := range []struct {
			x, long int
			c       col
		}{{5, 28, redLt}, {22, 17, blueLt}, {39, 20, greenLt}} {
			s.box(t.x, 37-t.long, 6, t.x+14, 38, 8, cream)
			s.box(t.x, 37, 2, t.x+14, 39, 8, cream)
			s.box(t.x, 25, 1, t.x+14, 38, 3, cream)
			s.paint(func() { s.box(t.x, 40-t.long, 1, t.x+14, 43-t.long, 9, t.c); s.box(t.x, 31, 1, t.x+14, 33, 9, t.c) })
			if i == 2 {
				s.box(t.x+5, 23, 6, t.x+9, 27, 9, none)
			}
		}
	}})
	add(prop{name: "spoon_wall", quest: 13, at: wall, what: "The Cook's wall of spoons, and one very large empty hook with the shape of a pan", draw: func(s *sculpt) {
		s.box(0, 0, 0, 64, 48, 2, wood)
		for y := 0; y < 48; y += 8 {
			s.box(0, y, 0, 64, y+1, 2, woodDk)
		}
		for i, h := range []int{20, 26, 22, 28, 18} {
			x := 3 + i*7
			c := []col{steel, gold, woodLt, steelLt, steel}[i]
			s.box(x+1, 43, 2, x+3, 45, 4, iron)
			s.box(x+1, 44-h, 2, x+3, 44, 3, c)
			s.fill(float64(x-2), float64(36-h), 2, float64(x+6), float64(52-h), 4, c, func(a, b, _ float64) bool {
				return sq((a-float64(x)-2)/3.4)+sq((b-float64(44-h)+1)/4.8) <= 1
			})
		}
		// Where the saucepan was the wood is paler.
		s.fill(36, 2, 2, 64, 30, 3, paper, func(x, y, _ float64) bool { return math.Hypot(x-51, y-16) <= 11.5 })
		s.fill(36, 2, 2, 64, 30, 3, wood, func(x, y, _ float64) bool { return math.Hypot(x-51, y-16) <= 9.5 })
		s.box(50, 27, 2, 53, 38, 3, paper)
		s.box(49, 38, 2, 53, 42, 9, iron)
		s.box(49, 38, 7, 53, 46, 9, iron)
	}})
	add(prop{name: "soup_bowl", quest: 13, what: "A bowl of the Cook's soup, a slightly different brown", draw: soupBowl})
	add(prop{name: "spoon_tasting", quest: 13, what: "The long tasting spoon, with a taste in it", draw: func(s *sculpt) {
		s.rod(0, 2, 0, 30, 6, 0, 1.4, woodLt)
		s.ball(-4, 2.5, 0, 6, 2.6, 4.5, woodLt)
		s.ball(-4, 4, 0, 4.5, 1.6, 3.2, crustDk)
	}})
}

func soupBowl(s *sculpt) {
	s.post(0, 0, 0, 2, 5, 5, blueLt)
	s.post(0, 0, 2, 9, 6, 10, cream)
	s.post(0, 0, 7, 9, 8.3, 8.6, crustDk)
	s.paint(func() { s.post(0, 0, 4, 6, 11, 11, blueLt) })
	s.box(-3, 8, -4, 0, 9, -2, carrot)
	s.box(3, 8, 1, 5, 9, 3, greenLt)
	s.box(-5, 8, 2, -3, 9, 4, onionLt)
}

// bootShape is a boot along x, its toe to the east, long voxels long, high
// high and wide wide. in says how far under the skin a place is.
func bootShape(s *sculpt, long, high, wide float64, c, sole, cuff col) {
	hw := wide / 2
	s.fill(0, 0, -hw, long, high, hw, c, func(x, y, z float64) bool {
		u, v, w := x/long, y/high, math.Abs(z)/hw
		if v < 0.08 {
			return false
		}
		shaft := u < 0.46 && u > 0.03
		toe := v < 0.18+0.3*sqrt(1-sq((u-0.62)/0.4)) && u > 0.2 && u < 1
		wide := 1.0
		if u > 0.75 {
			wide = sqrt(1 - sq((u-0.75)/0.27))
		}
		if v > 0.4 {
			wide = 0.82
		}
		if u < 0.12 {
			wide *= sqrt(1 - sq((0.12-u)/0.14))
		}
		return (shaft || toe) && w < wide
	})
	s.fill(0, 0, -hw, long, high*0.1, hw, sole, func(x, y, z float64) bool {
		u, w := x/long, math.Abs(z)/hw
		wide := 1.0
		if u > 0.75 {
			wide = sqrt(1 - sq((u-0.75)/0.26))
		}
		if u > 0.38 && u < 0.52 && y < high*0.05 {
			return false
		}
		return w <= wide && u >= 0.02
	})
	s.fill(0, high*0.88, -hw, long, high, hw, cuff, func(x, _, z float64) bool {
		return x > 0 && x < long*0.49 && math.Abs(z) < hw*0.92
	})
	// Laces up the front of the shaft.
	for i := range 4 {
		y := int(high * (0.5 + 0.09*float64(i)))
		t := max(1, int(high/36))
		s.box(int(long*0.46), y, -int(hw*0.45), int(long*0.46)+t+1, y+t, int(hw*0.45), cream)
	}
}

func littleDoor(s *sculpt, x, z, w, h int, c col) {
	s.fill(float64(x-1), 0, float64(z), float64(x+w+1), float64(h+2), float64(z+2), woodDk, func(a, b, _ float64) bool {
		r := float64(w)/2 + 1
		cx := float64(x) + float64(w)/2
		return b < float64(h+1)-r || math.Hypot(a-cx, b-(float64(h+1)-r)) <= r
	})
	s.fill(float64(x), 0, float64(z+1), float64(x+w), float64(h), float64(z+3), c, func(a, b, _ float64) bool {
		r := float64(w) / 2
		cx := float64(x) + r
		return b < float64(h)-r || math.Hypot(a-cx, b-(float64(h)-r)) <= r
	})
	s.box(x+w-4, h/2-1, z+3, x+w-2, h/2+1, z+4, gold)
}

func littleWindow(s *sculpt, x, y, z, r int, curtain col) {
	s.wheel(float64(x), float64(y), float64(z), float64(z+2), float64(r)+1.5, woodDk)
	s.wheel(float64(x), float64(y), float64(z+1), float64(z+3), float64(r), glowWarm)
	s.paint(func() {
		s.fill(float64(x-r), float64(y-r), float64(z+2), float64(x+r), float64(y+r), float64(z+3), curtain, func(a, b, _ float64) bool {
			return math.Abs(a-float64(x)) > float64(r)*0.35+(b-float64(y-r))*-0.05
		})
		s.box(x-r, y+r-3, z+2, x+r, y+r, z+3, curtain)
	})
}

// sprout is one of the family, h high, in what it wears.
func sprout(s *sculpt, h float64, wear string) {
	r := h * 0.42
	body := greenLt
	s.pebble(0, h*0.48, 0, r, h*0.42, r*0.85, body)
	for _, d := range []float64{-1, 1} {
		s.box(int(d*r*0.5)-2, 0, -1, int(d*r*0.5)+2, max(2, int(h*0.14)), 4, wood)
		s.box(int(d*r*0.45+0.5)-1, int(h*0.5), int(r*0.6), int(d*r*0.45+0.5)+1, int(h*0.5)+3, int(r*0.84)+1, ink)
	}
	s.box(-1, int(h*0.36), int(r*0.8), 2, int(h*0.36)+1, int(r*0.8)+2, ink)
	top := h * 0.88
	s.rod(0, top, 0, 0, top+h*0.14, 0, 1.1, greenDk)
	s.ball(h*0.13, top+h*0.18, 0, h*0.15, h*0.06, h*0.09, leaf)
	s.ball(-h*0.13, top+h*0.13, 0, h*0.13, h*0.06, h*0.09, leaf)
	switch wear {
	case "hat":
		s.post(0, 0, top-1, top+1, r*1.05, r*1.05, woodDk)
		s.post(0, 0, top, top+h*0.26, r*0.62, r*0.55, woodDk)
		s.paint(func() { s.post(0, 0, top+1, top+3, r, r, redLt) })
		s.box(-3, int(h*0.42), int(r*0.8), 3, int(h*0.42)+2, int(r*0.8)+2, wood) // a moustache
	case "scarf":
		s.paint(func() { s.box(-20, int(h*0.76), -20, 20, int(h*0.95), 20, redLt) })
		s.box(-2, int(h*0.24), int(r*0.75), 2, int(h*0.32), int(r*0.9)+1, redLt)
	case "bow":
		s.box(-5, int(top), 1, -1, int(top)+4, 3, violetLt)
		s.box(1, int(top), 1, 5, int(top)+4, 3, violetLt)
	case "cap":
		s.post(0, 0, top-2, top+2, r*0.7, r*0.5, blue)
		s.box(-3, int(top)-2, 3, 3, int(top)-1, int(r)+2, blue)
	}
}

func boots() {
	add(prop{name: "footprint_left", quest: 14, what: "A very large footprint in the grass, of a left boot, six blocks long", draw: func(s *sculpt) {
		in := func(x, z, grow float64) bool {
			if x < 32 {
				return sq((x-18)/(16+grow))+sq((z+2)/(15+grow)) <= 1
			}
			return sq((x-66)/(30+grow))+sq((z+(x-66)*0.08)/(19+grow)) <= 1 && x > 38-grow
		}
		s.fill(-4, 0, -26, 102, 2, 26, greenDk, func(x, _, z float64) bool { return in(x, z, 3) })
		s.fill(-4, 1, -26, 102, 2, 26, none, func(x, _, z float64) bool { return in(x, z, 0) })
		s.fill(-4, 0, -26, 102, 1, 26, mud, func(x, _, z float64) bool { return in(x, z, 0) })
		s.paint(func() {
			for x := 6; x < 100; x += 10 {
				s.box(x, 0, -30, x+4, 1, 30, burnt)
			}
		})
	}})
	add(prop{name: "boot_house", quest: 14, what: "The boot, six blocks long, with a door, a chimney and curtains", draw: func(s *sculpt) {
		bootShape(s, 96, 88, 42, wood, woodDk, straw)
		littleDoor(s, 50, 20, 15, 26, teal)
		littleWindow(s, 22, 60, 16, 9, redLt)
		littleWindow(s, 24, 26, 20, 8, redLt)
		littleWindow(s, 80, 20, 15, 6, redLt)
		s.box(73, 13, 12, 87, 27, 16, wood)
		littleWindow(s, 80, 20, 15, 6, redLt)
		s.box(68, 36, -8, 80, 58, 4, brick)
		s.paint(func() {
			for y := 38; y < 58; y += 5 {
				s.box(68, y, -8, 80, y+1, 4, brickDk)
			}
		})
		s.box(66, 56, -10, 82, 59, 6, stoneDk)
		s.ball(75, 65, -2, 5, 4, 5, white)
		s.ball(79, 73, -1, 4, 3, 4, white)
		s.box(48, 0, 21, 70, 2, 30, stoneLt)
		s.box(44, 0, 22, 46, 10, 24, woodLt) // a letter box
		s.box(42, 10, 20, 48, 15, 26, redLt)
	}})
	add(prop{name: "boot_giant", quest: 14, what: "The same boot moved out of: the Quartermaster's left one", draw: func(s *sculpt) { bootShape(s, 96, 88, 42, wood, woodDk, straw) }})
	add(prop{name: "boot_hop", quest: 14, what: "A boot for a keeper to hop home in, so that only the eyes show", draw: func(s *sculpt) {
		bootShape(s, 46, 42, 24, wood, woodDk, straw)
		s.box(5, 14, -7, 19, 50, 7, none)
	}})
	for _, f := range []struct {
		name, say, wear string
		h               float64
	}{{"father", "the father, in a hat", "hat", 26}, {"mother", "the mother, in a scarf", "scarf", 24}, {"girl", "the elder child, with a bow", "bow", 18}, {"boy", "the younger child, in a cap", "cap", 15}} {
		add(prop{name: "sprout_" + f.name, quest: 14, what: "The sproutling family: " + f.say, draw: func(s *sculpt) { sprout(s, f.h, f.wear) }})
	}
	add(prop{name: "sprout_small", quest: 14, what: "The very small one, asleep on an arm under a leaf", draw: func(s *sculpt) {
		s.pebble(0, 5, 0, 5, 5, 5, greenLt)
		s.box(-4, 5, 4, -1, 6, 6, ink)
		s.box(1, 5, 4, 4, 6, 6, ink)
		s.rod(0, 9, 0, 2, 12, 0, 1, greenDk)
		s.ball(3, 13, 0, 3, 1.6, 2, greenDk)
		s.pebble(9, 3.5, 0, 9, 4, 7, green)
		s.paint(func() { s.box(2, 6, -1, 18, 9, 1, greenDk); s.box(8, 5, -8, 9, 9, 8, greenDk) })
	}})
	add(prop{name: "picture_house", quest: 14, at: hung, what: "The picture on a string: a round roof with a knob, a handle for a swing and a long window that pours", draw: func(s *sculpt) {
		s.box(0, 0, 0, 38, 30, 2, wood)
		s.box(2, 2, 2, 36, 28, 3, cream)
		s.front(4, 4, 3, 2, picTeapotHouse)
		s.rod(4, 30, 1, 19, 42, 1, 1.1, straw)
		s.rod(34, 30, 1, 19, 42, 1, 1.1, straw)
	}})
	add(prop{name: "house_helmet", quest: 14, what: "House one, a giant's helmet: a roof, but no swing, and a snail lives there", draw: func(s *sculpt) {
		s.ball(0, 14, 0, 36, 46, 36, steelDk)
		s.box(-40, -40, -40, 40, 0, 40, none)
		s.paint(func() {
			s.box(-40, 0, -40, 40, 6, 40, gold)
			s.box(-4, 0, -40, 4, 70, 40, steel)
		})
		s.box(-3, 40, -26, 3, 70, 26, none)
		for i := range 40 {
			z := i - 20
			h := int(66 - sq(float64(z))/30)
			s.box(-3, 50, z, 3, h+6, z+1, red)
		}
		s.box(-20, 28, 26, 20, 34, 40, none)
		s.box(-18, 28, 26, 18, 34, 30, ink)
		s.box(-3, 20, 30, 3, 40, 37, gold)
		littleDoor(s, 10, 33, 14, 22, wood)
		s.box(8, 0, 30, 26, 24, 33, steelDk)
		// The snail.
		s.ball(-18, 4, 38, 6, 5, 4, crust)
		s.paint(func() { s.ball(-18, 4, 41, 3, 3, 3, crustDk) })
		s.box(-28, 0, 36, -12, 2, 40, onionLt)
		s.box(-28, 2, 37, -25, 6, 39, onionLt)
	}})
	add(prop{name: "house_bucket", quest: 14, what: "House two, a giant's bucket: a swing, but no roof", draw: func(s *sculpt) {
		s.post(0, 0, 0, 58, 27, 35, wood)
		s.post(0, 0, 40, 58, 30, 31.5, none)
		s.post(0, 0, 38, 41, 29, 29, water)
		s.paint(func() {
			for a := -36; a < 36; a += 9 {
				s.box(a, 0, 0, a+1, 58, 40, woodDk)
				s.box(0, 0, a, 40, 58, a+1, woodDk)
			}
			s.post(0, 0, 8, 13, 40, 40, iron)
			s.post(0, 0, 46, 51, 40, 40, iron)
		})
		s.fill(-38, 50, -3, 38, 94, 3, steelDk, func(x, y, _ float64) bool {
			d := math.Hypot(x, (y-54)*0.95)
			return d <= 37 && d > 33.5 && y > 52
		})
		s.box(-7, 86, -4, 7, 94, 4, woodLt)
		littleDoor(s, -7, 29, 14, 22, teal)
		s.box(-10, 0, 24, 10, 24, 29, wood)
	}})
	add(prop{name: "house_teapot", quest: 14, what: "House three, a cracked giant teapot: a roof with a knob, a handle for a swing and a long window that pours", draw: func(s *sculpt) {
		s.pebble(0, 30, 0, 36, 30, 33, violetLt)
		s.box(-60, -20, -60, 60, 0, 60, none)
		s.paint(func() {
			s.box(-40, 24, -40, 40, 27, 40, cream)
			s.box(-40, 40, -40, 40, 42, 40, cream)
		})
		s.pebble(0, 58, 0, 24, 10, 22, violet)
		s.post(0, 0, 66, 70, 5, 4, violet)
		s.ball(0, 74, 0, 6, 6, 6, gold)
		s.ring(-38, 34, -4, 4, 22, 6, violet) // the handle, with a swing in it
		s.box(-48, 18, -1, -47, 42, 1, straw)
		s.box(-42, 18, -1, -41, 42, 1, straw)
		s.box(-50, 16, -4, -39, 18, 4, woodLt)
		for i := range 26 {
			f := float64(i)
			s.ball(30+f, 20+f*1.35, 0, 8-f*0.14, 7-f*0.1, 7-f*0.12, violetLt)
		}
		s.ball(56, 56, 0, 6, 3, 5, violet)
		s.ball(56, 58, 0, 4, 3, 3, burnt)
		// The crack, mended with a plaster.
		for i, x := range []int{12, 14, 13, 16, 18, 17, 20} {
			s.paint(func() { s.box(x, 50-i*3, 15, x+2, 53-i*3, 40, burnt) })
		}
		s.paint(func() { s.box(10, 41, 15, 24, 45, 40, paper) })
		littleDoor(s, -12, 31, 15, 24, wood)
		s.box(-15, 0, 24, 6, 26, 31, violetLt)
		littleWindow(s, 20, 26, 29, 5, redLt)
		s.ball(20, 22, 27, 8, 8, 3, violetLt)
		littleWindow(s, 20, 22, 29, 5, redLt)
	}})
	add(prop{name: "move_thimble", quest: 14, what: "Furniture: a thimble, which is a bath", draw: func(s *sculpt) {
		s.post(0, 0, 0, 12, 7, 5.5, steel)
		s.post(0, 0, 9, 12, 4, 4, none)
		s.paint(func() {
			s.post(0, 0, 0, 2, 9, 9, steelLt)
			for y := 4; y < 9; y += 3 {
				for a := -6; a < 7; a += 3 {
					s.box(a, y, 0, a+1, y+1, 9, steelDk)
					s.box(0, y, a, 9, y+1, a+1, steelDk)
				}
			}
		})
	}})
	add(prop{name: "move_button", quest: 14, what: "Furniture: a button, which is a table", draw: func(s *sculpt) {
		s.post(0, 0, 0, 2, 9, 9, teal)
		s.post(0, 0, 2, 3, 9, 9, tealLt)
		s.post(0, 0, 2, 3, 6.5, 6.5, none)
		for _, p := range [][2]int{{-3, -3}, {1, -3}, {-3, 1}, {1, 1}} {
			s.box(p[0], 0, p[1], p[0]+2, 3, p[1]+2, none)
		}
	}})
	add(prop{name: "move_spoon", quest: 14, what: "Furniture: a spoon, which is a bed", draw: func(s *sculpt) { spoonFlat(s, 30, 11, steelLt, steel, steelDk) }})
}

// The Mason's bricks, by their cells from the lowest row up.
var bricksOf = []struct {
	name, say string
	cells     [][2]int
}{
	{"corner", "a corner", [][2]int{{0, 0}, {1, 0}, {0, 1}}},
	{"t", "a T", [][2]int{{0, 1}, {1, 1}, {2, 1}, {1, 0}}},
	{"zigzag", "a zigzag", [][2]int{{0, 0}, {1, 0}, {1, 1}, {2, 1}}},
	{"last", "two steps: the last brick", [][2]int{{0, 0}, {1, 0}, {2, 0}, {1, 1}, {2, 1}, {2, 2}}},
}

const brickCell = 9

func cutBrick(s *sculpt, cells [][2]int, x, y, z, deep int, c, edge col) {
	has := map[[2]int]bool{}
	for _, p := range cells {
		has[p] = true
	}
	for _, p := range cells {
		x0, y0 := x+p[0]*brickCell, y+p[1]*brickCell
		s.box(x0, y0, z, x0+brickCell, y0+brickCell, z+deep, c)
		if !has[[2]int{p[0], p[1] + 1}] {
			s.box(x0, y0+brickCell-1, z, x0+brickCell, y0+brickCell, z+deep, edge)
		}
		if !has[[2]int{p[0] - 1, p[1]}] {
			s.box(x0, y0, z+deep-1, x0+1, y0+brickCell, z+deep, edge)
		}
	}
}

func bricks() {
	for _, b := range bricksOf {
		add(prop{name: "brick_" + b.name, quest: 15, at: mid, what: "A brick of the Mason's: " + b.say, draw: func(s *sculpt) { cutBrick(s, b.cells, 0, 0, 0, 12, brick, stoneLt) }})
	}
	add(prop{name: "parapet_hole", quest: 15, what: "The parapet, with a hole in the shape of a brick with two steps", draw: func(s *sculpt) {
		s.box(0, 0, 0, 60, 46, 14, stone)
		for y := 0; y < 46; y += 9 {
			s.paint(func() { s.box(0, y+8, 0, 60, y+9, 14, stoneDk) })
			for x := 8 + y%2*8; x < 60; x += 16 {
				s.paint(func() { s.box(x, y, 0, x+1, y+8, 14, stoneDk) })
			}
		}
		s.box(-1, 46, -1, 61, 50, 15, stoneLt)
		cutBrick(s, bricksOf[3].cells, 17, 10, 0, 14, none, none)
		for _, p := range bricksOf[3].cells {
			x0, y0 := 17+p[0]*brickCell, 10+p[1]*brickCell
			s.box(x0, y0, 0, x0+brickCell, y0+brickCell, 3, burnt)
		}
	}})
	add(prop{name: "brick_pile", quest: 15, what: "The three bricks in their pile", draw: func(s *sculpt) {
		cutBrick(s, bricksOf[2].cells, 0, 0, 0, 12, brick, stoneLt)
		cutBrick(s, bricksOf[1].cells, 2, 0, 14, 12, brickDk, brick)
		cutBrick(s, bricksOf[0].cells, 10, 18, 2, 12, stone, stoneLt)
	}})
	add(prop{name: "wheelbarrow", quest: 15, what: "The Mason's wheelbarrow, with one bag in it", draw: func(s *sculpt) {
		for _, z := range []float64{-6, 6} {
			s.rod(-30, 15, z*1.4, 18, 6, z*0.5, 1.6, wood)
			s.rod(-12, 0, z*1.3, -10, 12, z*1.3, 1.6, woodDk)
		}
		s.wheel(20, 6, -2, 2, 6.5, iron)
		s.wheel(20, 6, -3, 3, 2, gold)
		for y := range 11 {
			g := y / 3
			s.box(-14-g, 11+y, -9-g, 13+g, 12+y, 9+g, green)
		}
		s.box(-14, 14, -9, 13, 30, 9, none)
		s.box(-14, 13, -9, 13, 15, 9, greenDk)
		s.pebble(0, 19, 0, 10, 6, 7, paper)
		s.box(-2, 23, -2, 3, 27, 2, paperDk)
	}})
	add(prop{name: "tea_mug", quest: 15, what: "A mug of cold tea, put down three hundred years ago", draw: func(s *sculpt) {
		s.post(0, 0, 0, 12, 6, 6, teal)
		s.post(0, 0, 10, 12, 4.6, 4.6, crustDk)
		s.ring(8, 6, -1, 2, 4.6, 1.8, teal)
		s.paint(func() { s.post(0, 0, 8, 10, 7, 7, cream) })
		s.box(-3, 11, -1, 0, 12, 1, waterLt)
	}})
	add(prop{name: "biscuit_plan", quest: 15, what: "A plan of the Keep, drawn on a biscuit", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 26, 3, 22, 3, crust)
		for x := 1; x < 26; x += 4 {
			s.box(x, 0, 21, x+2, 3, 22, none)
			s.box(x, 0, 0, x+2, 3, 1, none)
		}
		s.lie(5, 3, 3, 1, []string{
			"w......ww......w", "wwwwwwwwwwwwwwww", "w..............w", "w..w..ww..w....w", "w..wwwwwwww....w", "w..w......w....w", "w..w..ww..w....w", "w..w..ww..w....w",
			"w..w......w....w", "w..wwwwwwww....w", "w..............w", "w..............w", "wwwwwww..wwwwwww", "w.....w..w.....w",
		})
		s.box(21, 0, 14, 26, 3, 22, none) // a bite
		s.box(19, 0, 18, 22, 3, 22, none)
	}})
	add(prop{name: "claw_mark", quest: 15, at: wall, what: "The mark in the mortar: a claw as long as a keeper, no deeper than a thumb in cake", draw: func(s *sculpt) {
		s.box(0, 0, 0, 40, 56, 2, stoneLt)
		for y := 0; y < 56; y += 9 {
			s.box(0, y, 1, 40, y+1, 2, stone)
		}
		for i, x := range []float64{9, 20, 31} {
			top := []float64{48, 53, 49}[i]
			s.fill(0, 4, 1, 40, 56, 2, stoneDk, func(a, y, _ float64) bool {
				if y > top || y < 7 {
					return false
				}
				mid := x + 2*math.Sin(y/18)
				return math.Abs(a-mid) < 0.6+1.6*sqrt(1-sq((y-top*0.65)/(top*0.6)))
			})
		}
	}})
	add(prop{name: "mason_pocket", quest: 15, at: wall, what: "The Mason's apron pocket: a biscuit, a ball of string, and one brick with two steps", draw: func(s *sculpt) {
		s.box(-4, -4, 0, 48, 52, 2, giantDk)
		cutBrick(s, bricksOf[3].cells, 15, 20, 3, 6, brick, stoneLt)
		s.ball(8, 36, 6, 6, 6, 4, redLt)
		s.paint(func() { s.box(0, 33, 0, 14, 34, 12, red); s.box(6, 30, 0, 7, 44, 12, red) })
		s.wheel(41, 34, 3, 6, 6, crust)
		s.box(39, 36, 6, 40, 37, 7, burnt)
		s.box(42, 33, 6, 43, 34, 7, burnt)
		s.box(0, 0, 2, 46, 32, 11, giant)
		s.box(2, 30, 3, 44, 32, 10, giantDk)
		s.box(0, 28, 11, 46, 32, 12, cream)
		for x := 2; x < 44; x += 4 {
			s.box(x, 2, 11, x+2, 3, 12, cream)
		}
	}})
	add(prop{name: "string_ball", quest: 15, what: "The Mason's ball of string", draw: func(s *sculpt) { ballOfWool(s, 6, straw, strawDk) }})
	add(prop{name: "napkin_folded", quest: 15, what: "A napkin folded small, for the table leg that wobbles", draw: func(s *sculpt) {
		s.box(0, 0, 0, 14, 2, 12, white)
		s.box(0, 2, 0, 14, 4, 12, redLt)
		s.box(1, 2, 1, 13, 4, 12, white)
		s.box(0, 1, 0, 14, 2, 1, redLt)
	}})
	for _, p := range []struct {
		name, say string
		pic       []string
		ground    col
	}{{"shelf", "a shelf: crash, tinkle", picShelfFalls, cream}, {"fountain", "a fountain: a very long splash", picFountain, night}, {"cow", "a cow, who was in the way: moo", picCow, greenLt}} {
		add(prop{name: "fell_" + p.name, quest: 15, at: mid, what: "The small picture of what fell: " + p.say, draw: func(s *sculpt) {
			w, h := len(p.pic[0])*2+6, len(p.pic)*2+6
			s.box(0, 0, 0, w, h, 2, gold)
			s.box(2, 2, 2, w-2, h-2, 3, p.ground)
			s.front(3, 3, 3, 2, p.pic)
		}})
	}
}

// ballOfWool is a ball with its thread wound three ways.
func ballOfWool(s *sculpt, r float64, c, line col) {
	s.ball(0, r, 0, r, r, r, c)
	gap := math.Max(4, r/2.4)
	s.paint(func() {
		s.fill(-r, 0, -r, r, 2*r, r, line, func(x, y, z float64) bool {
			var v float64
			switch {
			case y > r*1.35 && x < z:
				v = x + z*0.4
			case x > math.Abs(z)*0.7:
				v = y + z*0.6
			default:
				v = y - x*0.8
			}
			return math.Mod(v+100*gap, gap) < math.Max(1, gap/5)
		})
	})
}

func constellation(s *sculpt, pts [][2]float64, links [][2]int, warm int) {
	for _, l := range links {
		a, b := pts[l[0]], pts[l[1]]
		s.rod(a[0], a[1], 1, b[0], b[1], 1, 0.8, glowSky)
	}
	for i, p := range pts {
		r, c := 3.0, glow
		if i == warm {
			r, c = 4.4, glowWarm
		}
		s.fill(p[0]-2*r, p[1]-2*r, 0, p[0]+2*r, p[1]+2*r, 3, c, func(x, y, _ float64) bool {
			return math.Abs(x-p[0])*math.Abs(y-p[1]) < r*0.7 && math.Abs(x-p[0])+math.Abs(y-p[1]) < 2*r
		})
	}
}

// curve gives the middle points of a line through the points given.
func curve(s *sculpt, r float64, c col, p ...float64) {
	for i := 0; i+3 < len(p); i += 2 {
		s.rod(p[i], p[i+1], 1, p[i+2], p[i+3], 1, r, c)
	}
}

func oneStar(s *sculpt, c, core col, r float64) {
	s.fill(-r, -r, -2, r, r, 2, c, func(x, y, z float64) bool {
		return math.Abs(z) < 2 && inStar(x, y, r)
	})
	s.paint(func() { s.ball(0, 0, 0, r*0.36, r*0.36, 3, core) })
}

func stars() {
	add(prop{name: "telescope", quest: 16, what: "The telescope, as long as a cart", draw: func(s *sculpt) {
		for _, d := range [][2]float64{{-13, 11}, {13, 11}, {0, -15}} {
			s.rod(0, 26, 0, d[0], 0, d[1], 1.8, woodDk)
		}
		s.ball(0, 27, 0, 4, 4, 4, gold)
		tube := func(a, b, r float64, c col) {
			ux, uy := 0.0, 0.5
			uz := 0.866
			s.rod(ux, 30-uy*a, uz*a, ux, 30-uy*b, uz*b, r, c)
		}
		tube(-28, 6, 6.5, blueDk)
		tube(6, 20, 4.6, blue)
		tube(20, 27, 3.2, gold)
		tube(-29, -27, 7.4, gold)
		tube(-1, 1, 7.2, gold)
		tube(13, 14, 5.4, gold)
		tube(-31, -30.5, 5.6, waterLt)
	}})
	add(prop{name: "mirror_foot", quest: 16, what: "A mirror's turning foot, with a wheel to turn it by", draw: func(s *sculpt) {
		s.post(0, 0, 0, 4, 18, 18, stoneDk)
		s.post(0, 0, 4, 7, 15, 14, stone)
		s.post(0, 0, 7, 26, 4, 3.5, goldDk)
		s.post(0, 0, 24, 28, 6, 6, gold)
		s.box(-22, 28, -3, 22, 32, 3, gold)
		s.box(-24, 28, -3, -20, 62, 3, gold)
		s.box(20, 28, -3, 24, 62, 3, gold)
		s.ring(0, 14, 13, 16, 9, 2.5, woodLt)
		s.box(-8, 13, 13, 8, 15, 16, woodLt)
		s.box(-1, 6, 13, 1, 22, 16, woodLt)
		s.box(-1, 13, 3, 1, 15, 14, iron)
	}})
	add(prop{name: "mirror_glass", quest: 16, at: mid, what: "The mirror itself, which turns on its foot: together as tall as two keepers", draw: func(s *sculpt) {
		oval := func(z0, z1 float64, a float64, c col) {
			s.fill(-20, -32, z0, 20, 32, z1, c, func(x, y, _ float64) bool { return sq(x/a)+sq(y/(a*1.6)) <= 1 })
		}
		oval(0, 4, 19.5, gold)
		oval(1, 5, 18, goldDk)
		oval(1, 5, 16.5, waterLt)
		s.paint(func() {
			s.fill(-20, -32, 4, 20, 32, 5, white, func(x, y, _ float64) bool {
				return sq(x/16.5)+sq(y/26) <= 1 && (x+y*0.5 > -9 && x+y*0.5 < -5 || x+y*0.5 > -3 && x+y*0.5 < -1)
			})
		})
	}})
	add(prop{name: "ray_lamp", quest: 16, what: "The lamp that throws one thin ray", draw: func(s *sculpt) {
		s.slab(-9, 0, -9, 9, 3, 9, 2, woodDk)
		s.post(0, 0, 3, 18, 2, 2, goldDk)
		s.box(-8, 18, -9, 8, 33, 7, iron)
		s.box(-9, 32, -10, 9, 35, 8, gold)
		s.box(-2, 35, -3, 2, 41, 1, gold)
		s.wheel(0, 25.5, 7, 12, 5, gold)
		s.wheel(0, 25.5, 8, 13, 3.4, glow)
		s.box(8, 21, -5, 9, 30, 3, glowWarm)
	}})
	for _, st := range []struct {
		name, say string
		c, core   col
		r         float64
	}{{"dark", "not lit yet", steelDk, steel, 9}, {"lit", "lit by the ray", glow, white, 9}, {"warm", "the small warm one in the dragon's arms", glowWarm, glow, 7}} {
		add(prop{name: "star_" + st.name, quest: 16, at: mid, what: "A star, " + st.say, draw: func(s *sculpt) { oneStar(s, st.c, st.core, st.r) }})
	}
	add(prop{name: "stars_keeper", quest: 16, at: mid, coarse: 4, what: "The star picture of a keeper, three stars, in the sky", draw: func(s *sculpt) {
		curve(s, 0.9, blueLt, 16, 0, 24, 26, 30, 26, 38, 0)   // legs
		curve(s, 0.9, blueLt, 24, 26, 18, 50, 36, 50, 30, 26) // a coat
		curve(s, 0.9, blueLt, 19, 48, 4, 34)                  // an arm
		curve(s, 0.9, blueLt, 35, 48, 52, 62)                 // an arm up
		curve(s, 0.9, blueLt, 22, 50, 17, 56, 17, 66)         // a head
		curve(s, 0.9, blueLt, 32, 50, 37, 56, 37, 66)
		curve(s, 0.9, blueLt, 8, 67, 46, 67) // a hat
		curve(s, 0.9, blueLt, 16, 67, 27, 92, 38, 67)
		constellation(s, [][2]float64{{27, 92}, {52, 62}, {27, 27}}, nil, -1)
	}})
	add(prop{name: "stars_spoon", quest: 16, at: mid, coarse: 4, what: "The star picture of a spoon, four stars", draw: func(s *sculpt) {
		curve(s, 0.9, blueLt, 6, 6, 58, 42)
		for i := range 24 {
			a, b := float64(i)*15*math.Pi/180, float64(i+1)*15*math.Pi/180
			at := func(t float64) (float64, float64) {
				x, y := 17*math.Cos(t), 11*math.Sin(t)
				return 72 + x*0.82 - y*0.57, 52 + x*0.57 + y*0.82
			}
			x0, y0 := at(a)
			x1, y1 := at(b)
			s.rod(x0, y0, 1, x1, y1, 1, 0.9, blueLt)
		}
		constellation(s, [][2]float64{{6, 6}, {58, 42}, {86, 62}, {70, 52}}, [][2]int{{0, 1}, {1, 3}, {3, 2}}, -1)
	}})
	add(prop{name: "stars_dragon", quest: 16, at: mid, coarse: 4, what: "The star picture of a dragon asleep, curled round one small warm star", draw: func(s *sculpt) {
		line := func(p ...float64) {
			for i := range p { // as the icon stars_dragon, two and a half times as large
				if i%2 == 0 {
					p[i] *= 2.5
				} else {
					p[i] = (46 - p[i]) * 2.5
				}
			}
			curve(s, 1.2, blueLt, p...)
		}
		// A back, with a wing folded on it, and a tail that comes round.
		line(17, 21, 19, 17, 22, 14, 25, 12, 29, 11, 33, 11.5, 36, 13, 39, 16, 42, 20, 43, 25, 43, 29, 41.5, 33, 39, 37, 35, 40, 31, 41, 20, 42, 9, 40, 5, 36)
		line(30, 20, 41, 9, 40, 19)
		// The head on its chin, an ear, an eye that is shut and a smile.
		line(17, 21, 14, 14, 11, 22, 4, 28, 5, 33, 15, 33, 20, 28)
		line(7.5, 25.5, 9, 26.6, 11, 26.6, 12.5, 25.5)
		line(6, 30.5, 9, 31, 12, 29.8)
		// Two arms round something small.
		line(20, 33, 24, 38, 31, 38)
		line(36, 32, 35, 25, 29, 24)
		constellation(s, [][2]float64{{12.5, 25}, {35, 80}, {72.5, 87.5}, {107.5, 42.5}, {72, 37}}, nil, 4)
	}})
	add(prop{name: "sleeping_cap", quest: 16, what: "The Stargazer's sleeping cap", draw: func(s *sculpt) {
		s.post(0, 0, 0, 5, 11, 11, cream)
		s.post(0, 0, 5, 16, 10, 7, blue)
		for i := range 14 {
			f := float64(i)
			s.ball(f*1.1, 15+4*math.Sin(f/4.5)-f*0.35, 0, 7-f*0.38, 5.5-f*0.25, 7-f*0.38, blue)
		}
		s.ball(17, 9, 0, 4, 4, 4, white)
		s.paint(func() {
			for _, p := range [][3]int{{-6, 9, 0}, {2, 8, 0}, {6, 13, 0}, {-2, 14, 0}} {
				s.box(p[0], p[1], 0, p[0]+2, p[1]+2, 14, goldLt)
			}
		})
	}})
	add(prop{name: "star_map", quest: 16, at: hung, what: "A reward: a star map for a ceiling, with the three pictures, which glows at night", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 64, 2, 64, 10, night)
		for _, b := range [][4]int{{10, 0, 54, 1}, {10, 63, 54, 64}, {0, 10, 1, 54}, {63, 10, 64, 54}} {
			s.box(b[0], 0, b[1], b[2], 2, b[3], gold)
		}
		// It is looked at from below: the pictures are on its under side.
		for _, l := range [][]int{{8, 14, 14, 26}, {14, 26, 20, 14}, {14, 26, 14, 36}, {14, 36, 9, 30}, {14, 36, 22, 40}, {30, 10, 46, 20}, {46, 20, 54, 16}, {46, 20, 52, 27}, {54, 16, 58, 24}, {52, 27, 58, 24}} {
			s.rod(float64(l[0]), -0.5, float64(l[1]), float64(l[2]), -0.5, float64(l[3]), 0.7, blueLt)
		}
		for a := 0; a < 300; a += 15 {
			t, u := float64(a)*math.Pi/180, float64(a+15)*math.Pi/180
			r := func(t float64) float64 { return 14 - t*1.3 }
			s.rod(42+r(t)*math.Cos(t), -0.5, 46+r(t)*0.8*math.Sin(t), 42+r(u)*math.Cos(u), -0.5, 46+r(u)*0.8*math.Sin(u), 0.7, blueLt)
		}
		for _, p := range [][3]int{{8, 14, 0}, {20, 14, 0}, {14, 26, 0}, {22, 40, 0}, {30, 10, 0}, {46, 20, 0}, {54, 16, 0}, {58, 24, 0}, {56, 46, 0}, {42, 57, 0}, {29, 46, 0}, {42, 46, 1}} {
			c := glow
			if p[2] == 1 {
				c = glowWarm
			}
			s.box(p[0]-1, -2, p[1]-1, p[0]+2, 0, p[1]+2, c)
		}
	}})
}

// smallBird is one of the flock, and how it holds itself.
func smallBird(s *sculpt, pose string) {
	y := 3.0
	if pose == "tiptoe" {
		y = 6
	}
	if pose == "fly" {
		y = 4
	}
	s.ball(0, y+4, 0, 4.6, 4.2, 6, blueLt)
	s.paint(func() { s.ball(0, y+2.6, 4, 3.6, 3.4, 4, cream) })
	s.ball(0, y+9, 4, 3.6, 3.4, 3.4, blueLt)
	s.box(-1, int(y)+8, 7, 1, int(y)+10, 10, gold)
	for _, x := range []int{-4, 3} {
		s.box(x, int(y)+9, 5, x+1, int(y)+11, 7, ink)
	}
	s.box(-2, int(y)+5, -10, 2, int(y)+7, -4, blue)
	if pose == "fly" {
		for i := range 9 {
			s.box(4+i, int(y)+6+i/2, -4+i/3, 5+i, int(y)+8+i/2, 4-i/3, blue)
			s.box(-5-i, int(y)+6+i/2, -4+i/3, -4-i, int(y)+8+i/2, 4-i/3, blue)
		}
		return
	}
	for _, d := range []int{-1, 1} {
		s.box(d*4-1, int(y)+3, -5, d*4+1, int(y)+7, 3, blue)
		s.box(d*2-1, 0, 0, d*2, int(y)+1, 1, gold)
		if pose != "tiptoe" {
			s.box(d*2-1, 0, 0, d*2, 1, 3, gold)
		}
	}
}

func statues() {
	add(prop{name: "hood_glow", quest: 17, at: mid, what: "The warm glow in a stone guardian's hood, when it talks", draw: func(s *sculpt) {
		s.ball(0, 0, 0, 16, 11, 3, glowWarm)
		s.ball(0, 0, 1, 10, 6.5, 3, glow)
	}})
	add(prop{name: "star_flagstone", quest: 17, what: "The flagstone with a painted star, half way between the two guardians", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 40, 2, 40, 1, stone)
		s.box(2, 1, 2, 38, 2, 38, stoneLt)
		s.fill(0, 2, 0, 40, 3, 40, gold, func(x, _, z float64) bool {
			return inStar(x-20, 20-z, 17)
		})
	}})
	add(prop{name: "bread_bag", quest: 17, what: "A bag of bread for the birds", draw: func(s *sculpt) {
		s.pebble(0, 9, 0, 10, 9, 8, paper)
		s.post(0, 0, 14, 19, 8, 9, paperDk)
		s.post(0, 0, 15, 19, 7, 7, none)
		s.pebble(-3, 19, 0, 4, 6, 3.4, crust)
		s.pebble(4, 18, 1, 3.4, 5, 3.4, crustDk)
		s.front(-5, 5, 8, 1, []string{".OOOOOOO.", "OoooooooO", "OoOoOoOoO", ".ooooooo.", ".ooooooo."})
	}})
	for _, p := range []struct{ name, say string }{{"sit", "sitting"}, {"tiptoe", "on tiptoe, because the nose was full"}, {"fly", "flying"}} {
		add(prop{name: "bird_" + p.name, quest: 17, what: "One of the twelve small birds, " + p.say, draw: func(s *sculpt) { smallBird(s, p.name) }})
	}
	add(prop{name: "feather", quest: 17, what: "The feather, as long as a keeper", draw: func(s *sculpt) {
		for i := range 48 {
			f := float64(i)
			y := int(5 * math.Sin(f/16))
			w := int(8 * sqrt(1-sq((f-28)/21)))
			if i > 8 {
				s.box(i, y+1, -w, i+1, y+2, w+1, blueLt)
				if i > 34 {
					s.box(i, y+1, -w, i+1, y+2, w+1, blue)
				}
				if i%7 == 0 {
					s.box(i, y+1, 3, i+1, y+2, w+1, none)
				}
			}
			s.box(i, y, -1, i+1, y+2, 1, cream)
		}
	}})
	add(prop{name: "blink_light", quest: 17, at: mid, what: "One of the ten little lights of the staring match", draw: func(s *sculpt) {
		s.ball(0, 0, 0, 3.6, 3.6, 3.6, glowWarm)
		s.ball(0, 0, 2, 2.4, 2.4, 2.4, glow)
	}})
	for _, lit := range []bool{false, true} {
		n, say := "dark", "dark"
		if lit {
			n, say = "lit", "lit"
		}
		add(prop{name: "stone_lamp_" + n, quest: 17, what: "The stone lamp at the foot of the bridge, " + say, draw: func(s *sculpt) {
			s.slab(-10, 0, -10, 10, 5, 10, 3, stoneDk)
			s.slab(-5, 5, -5, 5, 30, 5, 2, stone)
			s.slab(-9, 30, -9, 9, 34, 9, 3, stoneLt)
			for _, x := range []int{-8, 5} {
				for _, z := range []int{-8, 5} {
					s.box(x, 34, z, x+3, 48, z+3, stone)
				}
			}
			if lit {
				s.post(0, 0, 34, 46, 4.5, 1, glowWarm)
				s.post(0, 0, 34, 41, 3, 1, glow)
				s.ball(0, 37, 0, 5, 4, 5, glowWarm)
			} else {
				s.post(0, 0, 34, 37, 4, 3, burnt)
			}
			for i := range 6 {
				s.slab(-11+i*2, 48+i*2, -11+i*2, 11-i*2, 50+i*2, 11-i*2, 1, stoneDk)
			}
		}})
	}
}

// inStar says whether a point is in a five-pointed star about (0, 0), one
// point up, r from its middle to each point.
func inStar(x, y, r float64) bool {
	const fifth = 2 * math.Pi / 5
	a := math.Abs(math.Remainder(math.Atan2(x, y), fifth))
	d := math.Hypot(x, y)
	px, py := d*math.Cos(a), d*math.Sin(a)
	in := r * 0.5
	ix, iy := in*math.Cos(fifth/2), in*math.Sin(fifth/2)
	// The edge runs from the point (r, 0) to the notch (ix, iy).
	return (ix-r)*py-iy*(px-r) >= 0
}
