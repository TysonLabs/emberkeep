package main

import "math"

// The props of quests 18 to 20, Room for One More. What a player gets to
// build with is a piece, however large its name: a giant daisy is as high
// as a keeper.

func init() {
	add(prop{name: "paper_boat", quest: 18, what: "The paper boat, as long as a bed, that comes over the grass", draw: func(s *sculpt) { paperBoat(s, 60, true) }})
	add(prop{name: "drawing_house", quest: 18, at: mid, what: "The drawing in the boat: a very small house with a very big smile inside", draw: func(s *sculpt) {
		page(s, 38, 34, picHouse, 1)
		s.box(8, 2, 2, 30, 32, 3, none)
		s.front(9, 10, 2, 2, picHouse)
		s.box(11, 12, 3, 26, 19, 4, cream)
		s.box(13, 17, 4, 15, 19, 5, ink)
		s.box(22, 17, 4, 24, 19, 5, ink)
		s.front(12, 12, 4, 1, []string{"r...........r", "rr.........rr", ".rrrrrrrrrrr.", "..rrrrrrrrr.."})
		for x := 4; x < 34; x += 2 {
			s.box(x, 7+x/4%2, 2, x+2, 8+x/4%2, 3, green)
		}
	}})
	add(prop{name: "childs_drawing", quest: 18, at: wall, what: "A reward: the Child's drawing. The keeper's hat, coat and trousers take the keeper's own colours: teal, red and blue here", draw: func(s *sculpt) {
		s.box(0, 0, 0, 44, 32, 2, paper)
		for _, c := range [][2]int{{0, 0}, {40, 0}, {0, 28}, {40, 28}} {
			s.box(c[0], c[1], 2, c[0]+4, c[1]+4, 3, goldLt)
		}
		big := []string{
			"YY.................n.n",
			"YYY......rr........n.n",
			"Y.......rrrr.......n.n",
			".......rrrrrr......n.n",
			".tt...rrrrrrrr.....n.n",
			"tttt...wwwwww......n.n",
			".FF....wUUwnw......n.n",
			".kk.y..wUUwnw......n.n",
			"rrrrYy.wwwwnw......n.n",
			".rr.yy.wwwwnw......n.n",
			".bb................n.n",
			".b.b..............nnnn",
			"gggggggggggggggggggggg",
		}
		s.front(0, 3, 2, 2, big)
		s.box(44, 0, 0, 60, 32, 6, none)
	}})
	add(prop{name: "toy_marble", quest: 18, what: "A reward to build with: a giant's marble", draw: func(s *sculpt) {
		s.ball(0, 12, 0, 12, 12, 12, waterLt)
		s.paint(func() {
			s.fill(-13, 0, -13, 13, 25, 13, blue, func(x, y, z float64) bool {
				a := math.Atan2(z, x) + y/7
				return math.Mod(a+8*math.Pi, 2*math.Pi/3) < 0.55
			})
			s.ball(-5, 19, 8, 3, 3, 3, white)
		})
	}})
	add(prop{name: "toy_boat", quest: 18, what: "A reward to build with: a paper boat", draw: func(s *sculpt) { paperBoat(s, 28, false) }})
	add(prop{name: "toy_mouse", quest: 18, what: "A reward to build with: a rag mouse like Mister Cheese", draw: mouseToy})

	add(prop{name: "gardener_hat", quest: 19, what: "The Gardener's hat as it lands on the grass, as large as a tent", draw: func(s *sculpt) { giantHat(s, 1) }})
	add(prop{name: "judge_board", quest: 19, what: "The Polite Weed's tiny clipboard: every box has a tick already", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 14, 18, 2, 0, woodLt)
		s.box(1, 1, 2, 13, 15, 3, white)
		s.box(4, 15, 2, 10, 18, 4, gold)
		for _, y := range []int{2, 6, 10} {
			s.box(2, y, 3, 5, y+3, 4, greenLt)
			s.box(6, y+1, 3, 12, y+2, 4, paperDk)
		}
	}})
	for i, f := range []struct {
		name string
		c, m col
	}{{"red", redLt, goldLt}, {"yellow", goldLt, crust}, {"blue", blueLt, white}, {"pink", pink, white}, {"violet", violetLt, goldLt}, {"white", white, gold}} {
		add(prop{name: "count_flower_" + f.name, quest: 19, at: mid, what: "One of the six flowers of the counter: " + f.name, draw: func(s *sculpt) {
			for k := range 5 {
				a := float64(k)*2*math.Pi/5 + math.Pi/2 + float64(i%2)*math.Pi/5
				s.wheel(8+4.6*math.Cos(a), 8+4.6*math.Sin(a), 0, 2, 3.7, f.c)
			}
			s.wheel(8, 8, 0, 3, 2.9, f.m)
		}})
	}
	add(prop{name: "ribbon_first", quest: 19, at: wall, what: "A reward: the first prize ribbon, as wide as a door. Everybody has the same one", draw: func(s *sculpt) {
		for _, d := range []float64{-1, 1} {
			s.fill(-20, 0, 0, 20, 26, 2, blueDk, func(x, y, _ float64) bool {
				m := d * (4 + (26-y)*0.28)
				return math.Abs(x-m) < 5.5 && y > 2+math.Abs(x-m)*0.8-2
			})
		}
		for k := range 14 {
			a := float64(k) * 2 * math.Pi / 14
			c := blue
			if k%2 == 0 {
				c = blueLt
			}
			s.wheel(11.5*math.Cos(a), 34+11.5*math.Sin(a), 1, 4, 3.4, c)
		}
		s.wheel(0, 34, 1, 5, 11, blue)
		s.wheel(0, 34, 2, 6, 9, goldLt)
		s.box(-1, 29, 6, 2, 39, 7, redDk)
		s.box(-3, 36, 6, 0, 38, 7, redDk)
		s.box(-3, 28, 6, 4, 30, 7, redDk)
	}})
	add(prop{name: "ribbon_small", quest: 19, at: wall, what: "The same ribbon, small: one at every place at the feast", draw: func(s *sculpt) {
		s.box(-3, 0, 0, 0, 7, 1, blueDk)
		s.box(1, 0, 0, 4, 7, 1, blueDk)
		s.wheel(0.5, 9.5, 0, 2, 4.8, blue)
		s.wheel(0.5, 9.5, 1, 3, 3, goldLt)
	}})
	add(prop{name: "giant_daisy", quest: 19, what: "A reward to build with: a daisy as high as a keeper", draw: func(s *sculpt) {
		s.rod(0, 0, 0, 1, 40, -1, 2, green)
		s.ball(-6, 9, 2, 8, 2, 4, leaf)
		s.ball(7, 17, 1, 8, 2, 4, leaf)
		for k := range 12 {
			a := float64(k) * math.Pi / 6
			s.fill(-20, 24, -4, 20, 62, 4, white, func(x, y, z float64) bool {
				dx, dy := x-1, y-43
				u, v := dx*math.Cos(a)+dy*math.Sin(a), -dx*math.Sin(a)+dy*math.Cos(a)
				return sq((u-10)/7.5)+sq(v/2.7) <= 1 && z > -1 && z < 2
			})
		}
		s.ball(1, 43, 1, 6, 6, 4, gold)
		s.paint(func() { s.ball(-1, 45, 4, 3, 3, 3, goldLt) })
	}})
	add(prop{name: "giant_tulip", quest: 19, what: "A reward to build with: a tulip a keeper can stand in", draw: func(s *sculpt) {
		s.rod(0, 0, 0, 0, 12, 0, 3, green)
		for _, d := range []float64{-1, 1} {
			for i := range 26 {
				f := float64(i)
				s.box(int(d*(8+f*0.42))-3, i, int(d*3)-3, int(d*(8+f*0.42))+2, i+1, int(d*3)+3, leaf)
			}
		}
		// Of cubes 4 wide and 6 high: a round cup of 3 cm voxels, seen inside
		// and out, is more faces than a piece may have.
		cup := func(grow float64, c col, from, to float64, inside bool) {
			s.fill(-24, from, -24, 24, to, 24, c, func(x, y, z float64) bool {
				x, z = math.Floor(x/4)*4+2, math.Floor(z/4)*4+2
				y = math.Floor((y-10)/6)*6 + 13
				r := 18.0 * sqrt(1-sq((y-34)/29))
				if y > 34 {
					r = 18
				}
				if y > 52 && !inside && math.Abs(math.Abs(x)-math.Abs(z)) < 9 {
					return false // the notches between the four petals
				}
				return math.Hypot(x, z) <= r+grow
			})
		}
		cup(0, redLt, 10, 58, false)
		cup(-4.2, none, 16, 58, true)
		s.paint(func() {
			s.box(-24, 52, -24, 24, 58, 24, pink)
			s.box(-24, 10, -24, 24, 16, 24, red)
		})
	}})
	add(prop{name: "giant_sunflower", quest: 19, what: "A reward to build with: a sunflower like a street lamp. Its middle glows", draw: func(s *sculpt) {
		s.rod(0, 2, -4, 0, 48, -4, 2.2, green)
		s.rod(0, 48, -4, 0, 52, 2, 2, green)
		s.ball(-8, 14, -3, 9, 2, 6, leaf)
		s.ball(8, 26, -4, 9, 2, 6, leaf)
		s.box(-4, 0, -8, 4, 2, 8, crustDk) // a foot: its head leans out over it
		for k := range 14 {
			a := float64(k) * math.Pi / 7
			c := gold
			if k%2 == 0 {
				c = goldLt
			}
			s.fill(-20, 28, 0, 20, 64, 8, c, func(x, y, z float64) bool {
				dy := y - 47
				u, v := x*math.Cos(a)+dy*math.Sin(a), -x*math.Sin(a)+dy*math.Cos(a)
				return sq((u-11)/5.6)+sq(v/2.6) <= 1 && z > 2 && z < 4+u*0.06
			})
		}
		s.ball(0, 47, 4, 9, 9, 3.6, crustDk)
		s.ball(0, 47, 6, 6, 6, 3, glowWarm)
	}})

	add(prop{name: "chalk_knee", quest: 20, what: "Four blocks of the chalk line on the grass that shows how long a giant's shin is", draw: func(s *sculpt) {
		for x := range 64 {
			if x*7%23 != 3 {
				s.box(x, 0, 3+(x/9)%2, x+1, 1, 6+(x/9)%2, white)
			}
		}
		for x := 0; x <= 48; x += 16 {
			s.box(x, 0, 0, x+3, 1, 9, white)
		}
	}})
	add(prop{name: "chalk_knee_post", quest: 20, what: "A pole with a chalk mark at the top: one sixth of a giant's knee, with a small knee drawn on it", draw: func(s *sculpt) {
		s.box(0, 0, 0, 4, 60, 3, woodLt)
		for y := 7; y < 60; y += 8 {
			s.box(0, y, 0, 4, y+1, 4, white)
		}
		s.slab(-8, 44, 3, 12, 62, 5, 0, night)
		s.front(-6, 45, 5, 2, []string{"WWWW...", "W..WW..", "WWW.W..", "..W.W..", "..W.W..", "..WWWW.", "..WWWWW"})
	}})
	for _, p := range []struct{ name, say string }{{"sit", "sitting on the arm of the chair"}, {"fly", "flying out"}} {
		add(prop{name: "captains_bird_" + p.name, quest: 20, what: "The small bird from the Captain's helmet, " + p.say, draw: func(s *sculpt) {
			smallBird(s, p.name)
			s.paint(func() {
				for q, c := range s.vox {
					switch c {
					case blue:
						s.vox[q] = fur
					case blueLt:
						s.vox[q] = furLt
					}
				}
				s.box(-4, 6, 3, 4, 10, 9, redLt)
			})
		}})
	}
	add(prop{name: "trophy_stand", quest: 20, what: "A reward: a stand for the keepsakes this keeper has earned. Its three steps are empty", draw: func(s *sculpt) {
		s.slab(0, 0, 0, 56, 5, 24, 2, woodDk)
		s.slab(2, 5, 1, 54, 16, 23, 2, wood)
		s.slab(19, 16, 1, 37, 26, 23, 2, wood)
		for _, b := range [][3]int{{1, 16, 19}, {37, 16, 55}, {18, 26, 38}} {
			s.slab(b[0], b[1], 0, b[2], b[1]+2, 24, 2, gold)
			s.slab(b[0]+2, b[1]+2, 3, b[2]-2, b[1]+3, 21, 2, redDk)
		}
		s.front(24, 13, 23, 1, picStar)
		s.box(23, 12, 23, 34, 13, 24, gold)
		s.box(6, 8, 23, 15, 12, 24, goldLt)
		s.box(41, 8, 23, 50, 12, 24, goldLt)
	}})
}

// paperBoat is a folded boat along x, long voxels long.
func paperBoat(s *sculpt, long int, letter bool) {
	k := float64(long) / 60
	hull := 16 * k
	s.fill(float64(-long)/2, 0, -13*k, float64(long)/2, 20*k, 13*k, white, func(x, y, z float64) bool {
		if y > hull+math.Abs(x)*0.1 {
			return false
		}
		half := 20*k + y*0.62
		w := (4*k + y*0.52) * (1 - sq(x/half)*0.92)
		return math.Abs(x) < half && math.Abs(z) < w
	})
	s.fill(float64(-long)/2, 3*k, -13*k, float64(long)/2, 22*k, 13*k, none, func(x, y, z float64) bool {
		half := 16*k + y*0.62
		w := (4*k+y*0.52)*(1-sq(x/half)*0.92) - 1.6
		return y > 5*k && math.Abs(x) < half && math.Abs(z) < w
	})
	s.fill(-16*k, 3*k, -2, 16*k, 40*k, 2, white, func(x, y, z float64) bool {
		return math.Abs(x) < (38*k-y)*0.46 && math.Abs(z) < math.Max(1, 1.8*k)
	})
	s.paint(func() {
		s.fill(-16*k, 3*k, -2, 16*k, 40*k, 2, paper, func(x, y, _ float64) bool { return x > 0 && y > hull*0.8 })
		s.fill(float64(-long)/2, 0, 0, float64(long)/2, 22*k, 14*k, paper, func(x, y, _ float64) bool { return math.Abs(x)*0.45 > y+2*k && y > 0 })
	})
	if letter {
		for z := range 5 {
			s.front(-7, 12, z-1, 1, plain(picSmile, 'r'))
		}
		s.box(-12, 9, 4, 6, 20, 6, cream)
		s.box(-4, 13, 6, -1, 16, 7, red)
	}
}

// giantHat is the Gardener's straw hat, about 8 blocks wide.
func giantHat(s *sculpt, k float64) {
	for y := range 7 {
		f := float64(y)
		s.post(0, 0, f, f+1, (62-f*1.2)*k, (62-f*1.2)*k, straw)
		if y < 5 {
			s.post(0, 0, f, f+1, (54-f*1.2)*k, (54-f*1.2)*k, none)
		}
	}
	s.post(0, 0, 6, 34, 31*k, 27*k, straw)
	s.pebble(0, 32, 0, 27*k, 9, 27*k, straw)
	s.post(0, 0, 0, 30, 26*k, 24*k, none)
	s.paint(func() {
		s.fill(-64, 0, -64, 64, 44, 64, strawDk, func(x, y, z float64) bool {
			d := math.Hypot(x, z)
			if d > 33 {
				return math.Mod(d, 7) < 1.2
			}
			return math.Mod(y, 6) < 1 && y > 16
		})
		s.post(0, 0, 8, 15, 34*k, 34*k, greenDk)
	})
	for i, a := range []float64{60, 82, 104, 20} {
		x, z := 31*math.Cos(a*math.Pi/180), 31*math.Sin(a*math.Pi/180)
		c := []col{redLt, white, violetLt, pink}[i]
		s.ball(x, 15, z, 6, 6, 5, c)
		s.ball(x*1.12, 15, z*1.12, 2.4, 2.4, 2.4, gold)
	}
}
