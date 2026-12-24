package figure

import "math"

// BellName is the Warding Bell (docs/storyboards/warding-bell.md): the
// Bell-Ringer's hand bell, bronze, with three notes cut in its side and a
// clapper that wears a knitted sock. Nothing in the game refers to it yet.
const BellName = "Warding bell"

var (
	bellBronze = rgb(196, 130, 62)
	bellLight  = rgb(226, 164, 86)
	bellDark   = rgb(146, 92, 40)
	bellInside = rgb(74, 45, 22)
	bellWood   = rgb(107, 68, 39)
	bellWoodIn = rgb(82, 50, 28)
	bellSock   = rgb(241, 230, 207)
	bellKnob   = rgb(122, 106, 168)
)

// bellFlare is the bell's outline, from 0 at its crown to 1 at its lip:
// how wide it is there, as a share of the lip.
func bellFlare(t float64) float64 {
	switch {
	case t < 0.12:
		return 0.34 + t*2.4
	case t < 0.7:
		return 0.63 + (t-0.12)*0.22
	}
	return 0.76 + math.Pow((t-0.7)/0.3, 1.6)*0.24
}

// noteCut says whether a place on the side of a bell is cut out as one of
// its three notes, each a third of the way round: a head of its own shape
// (round, pointed or square) on a stem with a flag. u is how far round
// from the note's middle and v how far toward the lip, in cells. They
// stand upright while the bell hangs.
func noteCut(note int, u, v, size float64) bool {
	u, v = u/size, v/size
	if u >= 1.2 && u < 2.4 && v > -5.4 && v < 2.2 {
		return true // the stem
	}
	if v > -5.4 && v < -2.6 && u >= 2.4 && u < 5.4 && v+5.4 > (u-2.4)*0.6 && v+5.4 < (u-2.4)*0.6+2 {
		return true // the flag
	}
	u, v = u+0.4, v-2.2
	switch note {
	case 0:
		return math.Hypot(u, v) < 2.7
	case 1:
		return math.Abs(u)+math.Abs(v) < 3.3
	}
	return math.Abs(u) < 2.4 && math.Abs(v) < 2.4
}

func bellGrid(s Stage) *grid {
	p := cellPen{}
	r, h := 11.0, 22
	if s == StageGold {
		r, h = 13, 25
	}
	// The handle: turned wood, a knob of wool at its end, and a collar.
	p.box(-2, -11, -2, 2, 12, 2, bellWoodIn)
	for y := -7; y < 7; y += 3 {
		p.box(-3, y, -3, 3, y+2, 3, bellWood)
	}
	p.ball(0, -12, 0, 4, 3.4, 4, flat(bellKnob))
	p.box(-3, 10, -3, 3, 13, 3, bellDark)

	const y0 = 13 // the crown
	mid := math.Round(float64(h) * 0.64)
	for i := range h {
		t := (float64(i) + 0.5) / float64(h)
		wide := r * bellFlare(t)
		in := wide - 2.2
		n := int(math.Ceil(wide))
		for x := -n; x < n; x++ {
			for z := -n; z < n; z++ {
				fx, fz := float64(x)+0.5, float64(z)+0.5
				d := math.Hypot(fx, fz)
				if d > wide || (i > 2 && d < in) {
					continue
				}
				c := bellBronze
				switch {
				case i > 2 && d < in+0.8:
					c = bellInside
				case i > h-4:
					c = bellLight
				case i == h-4, i == 3:
					c = bellDark
				case i == int(math.Round(float64(h)*0.22)):
					c = laterGold
				case s >= StageBrass && i == int(math.Round(float64(h)*0.32)):
					c = laterGold
				}
				if d > wide-1.6 {
					a := math.Atan2(fz, fx)
					for k := range 3 {
						// The first note faces the keeper's right, so one
						// always shows as the bell hangs at the side.
						u := math.Remainder(a-(90+120*float64(k))*math.Pi/180, 2*math.Pi) * wide
						if noteCut(k, u, float64(i)-mid, r/11) {
							// Dimmer to its foot, so that it is not one blank patch.
							c = dimmed(laterCream, float32(0.8+0.2*math.Tanh((float64(i)-mid)/3)))
						}
					}
				}
				p.set(x, y0+i, z, c)
			}
		}
	}
	// The clapper hangs a little out of the lip, in its striped sock.
	p.box(-1, y0+2, -1, 1, y0+h-4, 1, bellDark)
	for i := range 9 {
		wide := 4.0
		if i > 6 {
			wide = 3
		}
		c := bellSock
		if i%3 == 0 {
			c = laterViolet
		}
		p.ball(0, float64(y0+h-5+i)+0.5, 0, wide, 0.6, wide, flat(c))
	}
	// The echo gets a small bell of its own, and later two.
	for e := range int(s) {
		side := -1.0
		if e == 1 {
			side = 1
		}
		wide := r * 0.46
		cx := side * math.Round(r*0.68+wide)
		p.box(min(0, int(cx)-1), 10, -1, max(0, int(cx)+1), 12, 1, bellDark)
		tall := h / 2
		for i := range tall {
			w := wide * bellFlare((float64(i)+0.5)/float64(tall))
			c := bellBronze
			switch {
			case i > tall-3:
				c = bellLight
			case i == 4:
				c = laterGold
			}
			p.ball(cx, float64(y0+i)-0.5, 0, w, 0.6, w, flat(c))
		}
	}
	if s == StageGold { // the lip wears a crown
		for i := range 12 {
			sn, cs := math.Sincos(float64(i) * math.Pi / 6)
			x, z := int(math.Round((r-1)*cs)), int(math.Round((r-1)*sn))
			tall, c := 2, bellLight
			if i%2 == 0 {
				tall, c = 4, laterGold
			}
			p.box(x-1, y0+h, z-1, x+1, y0+h+tall, z+1, c)
		}
	}
	return p.grid()
}

// WardingBellItems makes the Warding Bell for the main hand, at a stage.
func WardingBellItems(s Stage, upload bool) []*Item {
	return []*Item{laterItem(BellName, MainHand, bellGrid(s), upload)}
}
