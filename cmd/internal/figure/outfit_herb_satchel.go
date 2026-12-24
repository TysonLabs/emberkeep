package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// HerbSatchelName is the Herb Satchel's name.
const HerbSatchelName = "Herb Satchel"

// Herbs is which season's herbs are in the satchel. It is looks only.
type Herbs int

const (
	SpringHerbs Herbs = iota
	SummerHerbs
	AutumnHerbs
	WinterHerbs
)

// HerbSatchel makes the Herb Satchel: the Gardener's own bag
// (docs/storyboards/herb-satchel.md). It is so full that it will not shut,
// and a very polite weed lives in it. It hangs at the right hip, and the
// right hand has the trowel. The weed is worn apart from the bag, so it can
// wave half a beat late.
func HerbSatchel(n Grown, season Herbs, upload bool) *Outfit {
	n = clampGrown(n)
	if season < SpringHerbs || season > WinterHerbs {
		season = SpringHerbs
	}
	o := newOutfit(HerbSatchelName, "herb-satchel", "Trowel", trowelSculpture(), upload)
	o.wear("Satchel strap", wornBack, rig.Shift(0, 0, 0), satchelStrapSculpture(), upload)
	hip := rig.Shift(-0.06, -0.24, 0.7)
	bag := o.wear(HerbSatchelName, wornHips, hip, satchelSculpture(n, season), upload)
	weed := o.wear("Polite weed", wornHips, hip.Then(rig.Shift(0.2, 0.22, 0.06)).
		Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: 62 * math.Pi / 180})), weedSculpture(n, season), upload)
	bag.Hangs, weed.Hangs = true, true
	// In first person the weed looks up over the edge at its friend.
	bag.View = inView(1.5, -1.45, 0.25, 80, 0, 0.85)
	weed.View = inView(1.3, -1.25, 0.3, 190, 0, 0.8)
	return o
}

// herbs are a season's colours.
var herbs = [...]struct {
	leaf, bloom [2]rl.Color
	heart       rl.Color
}{
	SpringHerbs: {[2]rl.Color{rgb(143, 206, 98), rgb(111, 184, 74)}, [2]rl.Color{rgb(251, 223, 224), rgb(255, 244, 236)}, rgb(230, 184, 76)},
	SummerHerbs: {[2]rl.Color{rgb(84, 156, 62), rgb(111, 184, 74)}, [2]rl.Color{rgb(168, 147, 214), rgb(141, 118, 194)}, rgb(207, 192, 238)},
	AutumnHerbs: {[2]rl.Color{rgb(176, 110, 60), rgb(150, 130, 56)}, [2]rl.Color{rgb(222, 198, 144), rgb(190, 148, 86)}, rgb(107, 74, 46)},
	WinterHerbs: {[2]rl.Color{rgb(52, 104, 78), rgb(68, 126, 98)}, [2]rl.Color{rgb(244, 248, 248), rgb(223, 234, 234)}, rgb(178, 62, 62)},
}

// satchelSculpture is the bag, from its middle: its outer face looks to +z.
func satchelSculpture(n Grown, season Herbs) *sculpture {
	canvas, seam := rgb(158, 122, 78), rgb(136, 102, 66)
	flap, flapLow := rgb(116, 156, 78), rgb(98, 134, 64)
	h := &herbs[season]
	w := 13 + int(n)
	s := newSculpture()

	// The bag, hollow, with its bottom corners rounded.
	for x := -w; x <= w; x++ {
		for y := -12; y <= 9; y++ {
			for z := -6; z <= 6; z++ {
				ax, az := max(x, -x), max(z, -z)
				if ax > w-3 && y < -9 || y < -10 && az > 4 {
					continue
				}
				if ax < w && y > -12 && y < 9 && az < 6 {
					continue
				}
				c := canvas
				if (x+45)%9 == 0 {
					c = seam
				}
				s.set(x, y, z, c)
			}
		}
	}
	// The flap, with a gold hem, a buckle and a stitched leaf.
	for x := -w; x <= w; x++ {
		hem := float64(max(x, -x))*0.45 - 6
		for y := -6; y <= 9; y++ {
			if float64(y) <= hem {
				continue
			}
			c := flap
			switch {
			case float64(y) < hem+2:
				c = brass
			case (x+y+60)%7 == 0:
				c = flapLow
			}
			s.set(x, y, 7, c)
		}
	}
	s.box(-2, -8, 7, 3, -4, 9, brass)
	s.box(-1, -7, 9, 2, -5, 10, rgb(120, 90, 40))
	for y, row := range []string{"..#..", ".###.", "#####", "#####", ".###.", "..#..", "..#.."} {
		for x, mark := range row {
			if mark == '#' {
				s.set(x-2, 7-y, 8, outfitCream)
			}
		}
	}

	// The herbs. They stand behind the weed, so its face is clear.
	leaf := func(x, z, tall int, lean, back float64, c rl.Color) {
		for i := range tall {
			q := nearest(2.6 * math.Sin(math.Pi*float64(i+1)/float64(tall+1)))
			cx, cz := nearest(float64(x)+lean*float64(i)), nearest(float64(z)+back*float64(i))
			for a := -q; a <= q; a++ {
				v := c
				if a == 0 {
					v = h.leaf[0]
				}
				s.set(cx+a, 9+i, cz, v)
			}
		}
	}
	flower := func(x, y, z int, r float64) {
		s.box(x, 8, z, x+1, y, z+1, h.leaf[1])
		if season == SummerHerbs { // lavender: a tall thin spike
			for i := range int(r * 3) {
				d := i % 2
				s.box(x-d, y-int(r)+i, z-d, x+1+d, y-int(r)+i+1, z+1+d, h.bloom[d])
			}
			return
		}
		s.ballOf(float64(x), float64(y), float64(z), r, r*0.7, r, func(a, b, c int) rl.Color { return h.bloom[(a+b+c+90)%2] })
		s.ball(float64(x), float64(y)+r*0.5, float64(z)+1, r*0.45, r*0.5, r*0.5, h.heart)
	}
	leaves := [...]int{8, 11, 15}[n]
	for i := range leaves {
		x := -w + 2 + (2*w-4)*i/(leaves-1)
		tall := 9 + int(n)*3 + int(scatter(i, 3, 1)*7)
		if x > -2 && x < 11 {
			tall = min(tall, 9) // low, in front of the weed's chin
		}
		leaf(x, int(scatter(i, 5, 2)*5)-4, tall, float64(x)/float64(w)*0.5, -float64(scatter(i, 7, 4))*0.3, h.leaf[i%2])
	}
	flower(-9, 20, 2, 3.4)
	flower(12, 18, -4, 3)
	if n > GrownPlain {
		flower(-4, 27, -2, 4)
		// A mug hung on the side, ready for tea.
		china := rgb(247, 238, 220)
		s.box(-w-6, -8, -3, -w, -2, 3, china)
		s.box(-w-5, -3, -2, -w-1, -2, 2, rgb(150, 98, 54))
		s.box(-w-8, -7, -1, -w-6, -6, 1, china)
		s.box(-w-8, -4, -1, -w-6, -3, 1, china)
		s.box(-w-8, -7, -1, -w-7, -3, 1, china)
	}
	if n == GrownGrand {
		flower(-13, 28, -1, 4)
		flower(14, 27, -3, 4)
		for x := -w; x <= w; x++ { // gold stitching along the foot
			y := -9 + nearest(1.4*math.Sin(float64(x)*0.9))
			s.box(x, y, 7, x+1, y+2, 8, outfitGold)
		}
	}
	return s
}

// weedSculpture is the polite weed, from its foot. It faces +x and waves.
func weedSculpture(n Grown, season Herbs) *sculpture {
	stem, body, light := rgb(79, 148, 56), rgb(160, 218, 104), rgb(184, 232, 132)
	ink, white := smooth(rgb(40, 32, 26)), smooth(rgb(255, 255, 255))
	s := newSculpture()
	s.box(-1, 0, -1, 1, 13, 1, stem)
	s.ballOf(0, 18, 0, 6, 6.4, 6.4, func(x, _, z int) rl.Color {
		if (x+z+20)%5 == 0 {
			return light
		}
		return body
	})
	for _, side := range []int{1, -1} {
		// An eye with a glint, and a brow that is a little worried.
		z := side*3 - 1
		s.box(4, 17, z, 7, 21, z+2, ink)
		s.set(6, 20, z, white)
		s.box(5, 22, z, 7, 23, z+2, stem)
		s.box(5, 23, z+(1-side)/2, 6, 24, z+(1-side)/2+1, stem)
		// Two leaves for arms. The right one is up: hello!
		for i := range 9 {
			y := 10 - i/4
			if side > 0 {
				y = 10 + nearest(float64(i)*1.3)
			}
			c, tall := stem, 2
			if i > 4 {
				c, tall = light, 3
			}
			at := side * (2 + i)
			s.box(-1, y, at, 1, y+tall, at+1, c)
		}
	}
	// A small smile.
	s.box(5, 14, -1, 7, 15, 2, ink)
	s.set(6, 15, -2, ink)
	s.set(6, 15, 2, ink)

	// What it wears.
	switch {
	case season == AutumnHerbs: // a scarf
		wool, stripe := rgb(196, 112, 60), rgb(238, 214, 160)
		s.boxOf(-4, 10, -4, 4, 13, 4, func(_, _, z int) rl.Color {
			if (z+8)%3 == 0 {
				return stripe
			}
			return wool
		})
		s.box(3, 4, -4, 5, 11, -1, wool)
		s.box(3, 5, -4, 5, 6, -1, stripe)
	default: // a bow tie, clean and straight
		for i := range 4 {
			s.box(2, 11-i/2, 1+i, 5, 12+i/2, 2+i, outfitCream)
			s.box(2, 11-i/2, -1-i, 5, 12+i/2, -i, outfitCream)
		}
		s.box(3, 10, -1, 6, 13, 2, rgb(230, 184, 76))
	}
	switch {
	case season == SummerHerbs: // a straw hat
		straw := rgb(236, 212, 148)
		for x := -9; x <= 9; x++ {
			for z := -9; z <= 9; z++ {
				if x*x+z*z <= 84 {
					s.set(x, 23, z, rgb(220, 194, 122))
				}
			}
		}
		s.box(-5, 24, -5, 6, 28, 6, straw)
		s.box(-5, 24, -5, 6, 25, 6, rgb(111, 184, 74))
	case season == WinterHerbs: // a woolly hat with a bobble
		s.ballOf(0, 23, 0, 6.8, 5.4, 7, func(_, y, _ int) rl.Color {
			if y < 24 {
				return rgb(236, 230, 218)
			}
			return rgb(196, 78, 72)
		})
		s.ball(0, 29, 0, 2.4, 2.4, 2.4, rgb(255, 255, 255))
	case n == GrownGrand: // a top hat
		hat := rgb(70, 60, 80)
		s.box(-6, 23, -6, 7, 24, 7, hat)
		s.box(-4, 24, -4, 5, 32, 5, hat)
		s.box(-4, 24, -4, 5, 26, 5, rgb(230, 184, 76))
	default: // a tuft of three leaves
		for _, way := range [][2]float64{{0, 1}, {0, -1}, {-0.7, 0}} {
			for i := range 6 {
				x, y, z := nearest(way[0]*float64(i)), 23+nearest(float64(i)*0.7), nearest(way[1]*float64(i))
				s.box(x-1, y, z-1, x+1, y+2, z+1, light)
			}
		}
	}
	return s
}

// satchelStrapSculpture is the satchel's strap: from the left shoulder to
// the right hip, measured from the hips.
func satchelStrapSculpture() *sculpture {
	leather := rgb(104, 72, 46)
	s := newSculpture()
	at := func(y int) int { return nearest(13 - 24*float64(y)/30) }
	s.strap(at, leather)
	s.box(11, 16, at(17)-1, 12, 20, at(17)+4, brass)
	return s
}

// trowelSculpture is the Gardener's trowel, held at its handle.
func trowelSculpture() *sculpture {
	steel, ridge, lip := rgb(206, 216, 220), rgb(238, 244, 246), rgb(170, 184, 190)
	s := newSculpture()
	s.box(-1, -7, -1, 2, 7, 2, rgb(158, 104, 58))
	s.box(-2, -9, -2, 3, -6, 3, brass)
	s.box(-1, 6, -1, 2, 11, 2, brass)
	// The blade: a scoop with a point, its edges turned up.
	for i := range 20 {
		half := nearest(6 * math.Sqrt(math.Sin(math.Pi*float64(i+4)/24)))
		if i > 11 {
			half = nearest(6 * float64(20-i) / 9)
		}
		for z := -half; z <= half; z++ {
			az, x, c := max(z, -z), 0, steel
			switch {
			case z == 0:
				c = ridge
			case az >= half-1:
				x, c = 1, lip
			}
			s.box(x, 11+i, z, x+2, 12+i, z+1, c)
		}
	}
	return s
}
