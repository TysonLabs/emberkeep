package figure

import "math"

// FrostStaffName is the Frost Staff's name.
const FrostStaffName = "Frost Staff"

// FrostStaff makes the Frost Staff: the Librarian's reading stand
// (docs/storyboards/frost-staff.md). An open book, a flake that never melts
// over it, and a date stamp for a foot. Its ice is white and pale mint,
// never sky blue, which means healing.
func FrostStaff(n Grown, upload bool) *Outfit {
	return newOutfit(FrostStaffName, "frost-staff", FrostStaffName, frostStaffSculpture(clampGrown(n)), upload)
}

// inHex says a cell is inside a six-sided plate standing on a point.
func inHex(x, y, r float64) bool {
	x, y = math.Abs(x), math.Abs(y)
	return x <= r*0.866 && x*0.5+y*0.866 <= r*0.866
}

// flake is a snowflake standing up, r voxels from its middle to a point:
// six pale arms on a thin plate of deeper ice, with a rim. A great one has a
// pair of barbs on each arm; on a small one they would run together. Its ice
// glows softly, brightest along the arms and dimmer inside, so that its
// drawing shows by day, at night and from the side.
func (s *sculpture) flake(cx, cy int, r float64) {
	ice, pane := glow(236, 250, 244), rgb(84, 148, 130)
	rime, core := dimmed(ice, 0.84), dimmed(ice, 0.6)
	n := int(math.Ceil(r))
	for x := -n; x <= n; x++ {
		for y := -n; y <= n; y++ {
			fx, fy := float64(x), float64(y)
			if !inHex(fx, fy, r) {
				continue
			}
			rim, drawn := !inHex(fx, fy, r-1.6), false
			for q := 30; q < 390; q += 60 {
				si, co := math.Sincos(float64(q) * math.Pi / 180)
				u, v := fx*co+fy*si, math.Abs(-fx*si+fy*co)
				arm := u > 0 && v < 1.05
				barb := r > 10 && u > 0 && v < r*0.26 && math.Abs(u-v-r*0.42) < 0.75
				drawn = drawn || arm || barb
			}
			if !rim && !drawn {
				s.set(cx+x, cy+y, 0, pane)
				continue
			}
			face := ice
			if rim {
				face = rime
			}
			s.box(cx+x, cy+y, -1, cx+x+1, cy+y+1, 2, face)
			s.set(cx+x, cy+y, 0, core)
		}
	}
}

func frostStaffSculpture(n Grown) *sculpture {
	shaft, cover := rgb(84, 62, 48), rgb(47, 96, 82)
	page, pageLow := rgb(248, 238, 214), rgb(214, 199, 164)
	ink, rubber := rgb(96, 88, 76), rgb(43, 37, 35)
	wing := [...]int{13, 16, 20}[n]
	deep := [...]int{6, 7, 8}[n]
	r := [...]float64{16, 18, 21}[n]
	const top = 30 // where the book sits on the shaft
	s := newSculpture()

	s.box(-2, -40, -2, 2, top, 2, shaft)
	for _, y := range []int{-30, -10, 9, 22} {
		s.box(-3, y, -3, 3, y+2, 3, brass)
	}
	// The foot is a date stamp, for books that come back late.
	s.box(-3, -44, -3, 3, -40, 3, shaft)
	s.box(-6, -47, -6, 6, -44, 6, brass)
	s.box(-5, -49, -5, 5, -47, 5, rubber)

	// The open book: two wings of pages that curl up from the spine and
	// lie in a green cover, with lines of writing on them.
	for _, side := range []int{1, -1} {
		for x := 0; x <= wing; x++ {
			at := x
			if side < 0 {
				at = -1 - x
			}
			lift := nearest(5 * math.Sin(float64(x)/float64(wing)*2.6))
			if n > GrownPlain {
				lift += nearest(float64(x) / 6)
			}
			y := top + 1 + lift
			thick := 5 - nearest(float64(x)/float64(wing)*2) + int(n)
			for z := -deep; z < deep; z++ {
				s.box(at, y-2, z, at+1, y, z+1, cover)
				if z < 1-deep || z >= deep-1 || x == wing {
					continue
				}
				for h := range thick {
					c := page
					if h%2 == 1 {
						c = pageLow // the edges of the pages
					}
					if h == thick-1 {
						c = page
						if x > 2 && x < wing-1 && z > 1-deep && z < deep-2 && (z+deep)%2 == 1 {
							c = ink // a line of writing
						}
					}
					s.set(at, y+h, z, c)
				}
			}
		}
	}
	cy := top + 12 + int(n) + int(r)
	s.box(-1, top+4, -1, 1, cy-int(r)+3, 1, brass)
	s.flake(0, cy, r)
	if n > GrownPlain {
		// A ribbon to keep the place.
		for i := range 16 {
			x := wing - 5
			if i > 8 {
				x++
			}
			s.box(x, top+2-i, deep, x+3, top+3-i, deep+1, rgb(147, 205, 184))
		}
	}
	if n == GrownGrand {
		// Two small flakes beside the great one, on brass arms.
		for _, side := range []int{1, -1} {
			for i := range 9 {
				x := side * (16 + i)
				s.box(x, cy-14+i/2, 0, x+1, cy-12+i/2, 1, brass)
			}
			s.flake(side*28, cy-4, 8)
		}
		s.box(-2, cy+int(r), -2, 3, cy+int(r)+3, 3, brass)
		s.box(-1, cy+int(r)+3, -1, 2, cy+int(r)+7, 2, glow(255, 255, 255))
	}
	return s
}
