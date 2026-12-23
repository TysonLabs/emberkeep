package figure

import "math"

// GreatAxeName is the Great Axe's name.
const GreatAxeName = "Great Axe"

// GreatAxe makes the Great Axe: the Smith's third try at a spoon
// (docs/storyboards/great-axe.md). The bowl is still there, between two
// sharp crescents, and three brass rings on the neck count the tries. It is
// held in both hands, the right one at the grip.
func GreatAxe(n Grown, upload bool) *Outfit {
	return newOutfit(GreatAxeName, "great-axe", GreatAxeName, greatAxeSculpture(clampGrown(n)), upload)
}

func greatAxeSculpture(n Grown) *sculpture {
	iron, ironLow := rgb(150, 160, 170), rgb(74, 82, 92)
	shine, edge := rgb(206, 215, 223), rgb(236, 242, 247)
	haft, wrap := rgb(124, 82, 46), rgb(74, 48, 32)
	hot := glow(255, 233, 168)
	const head = 45 // the middle of the bowl
	out := [...]float64{20, 24, 28}[n]
	horn := [...]float64{14, 17, 21}[n]
	s := newSculpture()

	// The haft: a leather wrap where the hands go, and a spoon handle's
	// flat, flared end.
	s.box(-1, -20, -1, 2, 32, 2, haft)
	for y := -8; y < 14; y += 3 {
		s.box(-2, y, -2, 3, y+2, 3, wrap)
	}
	butt, stud := iron, ironLow
	if n > GrownPlain {
		butt, stud = brass, iron
	}
	s.ball(0, -23, 0, 4, 6, 1.6, butt)
	s.box(-1, -25, -2, 2, -21, 3, stud)
	// The neck and its three rings: one for each try at a spoon.
	s.box(-2, 26, -2, 3, 34, 3, iron)
	for _, y := range []int{26, 28, 30} {
		s.box(-3, y, -3, 4, y+1, 4, brass)
	}

	// A crescent on each side of the bowl.
	for _, side := range []int{1, -1} {
		for u := 5; float64(u) <= out+2; u++ {
			for v := -int(horn) - 3; v <= int(horn)+3; v++ {
				fu, fv := float64(u), float64(v)
				reach := out + 0.5 - fv*fv/34
				tall := 5 + (horn-3)*math.Pow(math.Max(0, (fu-5)/(out-8)), 1.5)
				if fu > reach || math.Abs(fv) > tall {
					continue
				}
				rim, band := fu > reach-3, n > GrownPlain && fu > reach-6
				for z := -1; z <= 1; z++ {
					switch {
					case rim && z != 0: // the edge is one voxel thin
					case rim && n == GrownGrand:
						s.set(side*u, head+v, z, hot)
					case rim:
						s.set(side*u, head+v, z, edge)
					case band:
						s.set(side*u, head+v, z, brass)
					default:
						s.set(side*u, head+v, z, iron)
					}
				}
			}
		}
	}

	// The bowl: a raised rim round a dark hollow, with one glint in it.
	rim := shine
	if n == GrownGrand {
		rim = brass
	}
	for x := -9; x <= 9; x++ {
		for v := -13; v <= 15; v++ {
			fx, fv := float64(x), float64(v-1)
			if (fx/8.6)*(fx/8.6)+(fv/13.6)*(fv/13.6) > 1 {
				continue
			}
			if (fx/5.8)*(fx/5.8)+(fv/10.4)*(fv/10.4) > 1 {
				s.box(x, head+v, -3, x+1, head+v+1, 4, rim)
				continue
			}
			c := ironLow
			if (x+3)*(x+3)+(v-6)*(v-6) < 5 {
				c = edge
			}
			s.box(x, head+v, -1, x+1, head+v+1, 2, c)
		}
	}
	if n == GrownGrand {
		// Curled brass horns, a spike on top and a warm light in the bowl.
		for _, side := range []float64{1, -1} {
			for _, v := range []float64{1, -1} {
				s.ball(side*(out-8), head+v*(horn-3), 0, 2.6, 2.6, 1.6, brass)
			}
		}
		s.box(-2, head+14, -2, 3, head+20, 3, brass)
		s.box(-1, head+20, -1, 2, head+24, 2, hot)
		s.ball(0, head, 0, 3, 5, 2, glow(255, 216, 115))
	}
	return s
}
