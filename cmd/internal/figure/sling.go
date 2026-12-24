package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// SlingName is the Sling (docs/storyboards/sling.md): a wooden toggle for
// the hand, two ends of a giant's shoelace, and the toe of a giant's
// striped sock with a coat button on it. Nothing in the game refers to it
// yet.
const SlingName = "Sling"

// Clod is what lies in the sock: what its keeper stands on.
type Clod uint8

const (
	ClodNone Clod = iota // an empty sock
	ClodGrass
	ClodSnow
	ClodMud
	ClodStone
	clodCount
)

var (
	sockPlum = rgb(141, 95, 134)
	laceLit  = rgb(232, 212, 168)
	laceDark = rgb(169, 143, 99)
	toggle   = rgb(138, 90, 52)
	toggleIn = rgb(91, 58, 32)
	blade1   = rgb(92, 154, 64)
	blade2   = rgb(113, 182, 72)
)

// paint gives a clod's colours, speckled.
func (c Clod) paint() paintBy {
	mix := [3][3]uint8{{107, 74, 46}, {120, 85, 53}, {107, 74, 46}} // earth, under the grass
	switch c {
	case ClodSnow:
		mix = [3][3]uint8{{246, 250, 251}, {228, 237, 242}, {255, 255, 255}}
	case ClodMud:
		mix = [3][3]uint8{{74, 52, 34}, {95, 70, 48}, {61, 42, 26}}
	case ClodStone:
		mix = [3][3]uint8{{140, 138, 134}, {165, 162, 156}, {110, 108, 105}}
	}
	return func(x, y, z int) (out rl.Color) {
		m := mix[(((x*5+y*3+z*7)%3)+3)%3]
		return rgb(m[0], m[1], m[2])
	}
}

// slingGrid is the Sling with its laces straight, as a full sock pulls
// them. The sock opens toward the hand, so it holds what is in it both
// hanging and whirling round.
func slingGrid(s Stage, load Clod) *grid {
	p := cellPen{}
	cap := toggleIn
	if s >= StageBrass {
		cap = laterBrass
	}
	p.box(-2, -5, -2, 2, 5, 2, toggle)
	p.box(-3, -7, -3, 3, -5, 3, cap)
	p.box(-3, 4, -3, 3, 6, 3, cap)

	const cy = 36 // the middle of the sock
	r := 10
	if s == StageGold {
		r = 11
	}
	rim := cy - 5 // the sock's mouth, toward the hand
	// Two ends of one lace, a flat plait, from the toggle to the rim.
	second := laceDark
	if s == StageGold {
		second = laterGold
	}
	for y := 6; y <= rim+2; y++ {
		for _, side := range []int{1, -1} {
			x := int(math.Round(float64(side) * (1 + float64(r-1)*float64(y-6)/float64(rim-6))))
			turn := y
			if side > 0 {
				turn += 2
			}
			c := laceLit
			if turn%6 >= 3 {
				c = second
			}
			p.box(x-1, y, -1, x+2, y+1, 2, c)
		}
	}
	if load != ClodNone {
		p.ball(0, cy-1, 0, float64(r-1), float64(r-1), float64(r-1), load.paint())
		if load == ClodGrass {
			// Turf on the clod, and blades standing out of the sock.
			p.ball(0, float64(rim-3), 0, float64(r-2), 3, float64(r-2), func(x, _, z int) rl.Color {
				if (x+z)&1 == 0 {
					return blade1
				}
				return blade2
			})
			for i, b := range [][2]int{{0, 1}, {5, 3}, {4, -5}, {-4, 4}, {-1, -5}, {2, 6}, {-6, -1}} {
				p.box(b[0], rim-9-i%3, b[1], b[0]+1, rim-3, b[1]+1, blade2)
			}
		}
	}
	// The sock: a bag of stripes with a rolled cuff, and a toe, so it is a
	// sock and not a pot. The toe points ahead as the sock hangs.
	from := func(x, y, z int, cx, cy float64) float64 {
		return math.Hypot(math.Hypot(float64(x)+0.5-cx, float64(z)+0.5), float64(y)+0.5-cy)
	}
	for x := -r - 9; x <= r+1; x++ {
		for z := -r - 2; z <= r+1; z++ {
			for y := rim; y <= cy+r+2; y++ {
				d, out := from(x, y, z, 0, cy), float64(r)
				if y < rim+3 {
					out += 1.2 // the cuff
				}
				toe := from(x, y, z, -9.5, cy+3.5)
				bag, foot := d <= out, toe <= 7.5
				if !(bag || foot) || d < float64(r)-2 {
					continue
				}
				c := laterWool
				switch {
				case x < -14:
					c = sockPlum
				case !bag: // the stripes go round the foot
					if (-x)/3%2 == 1 {
						c = sockPlum
					}
				case y >= rim+3 && (y-rim-3)/3%2 == 0:
					c = sockPlum
				}
				p.set(x, y, z, c)
			}
		}
	}
	// The coat button, one on each side of the sock so it always shows: a
	// raised rim and four holes.
	button, dip := toggle, rgb(112, 72, 40)
	switch s {
	case StageBrass:
		button, dip = laterBrass, rgb(158, 124, 52)
	case StageGold:
		button, dip = laterGold, rgb(190, 146, 50)
	}
	for _, side := range []int{-1, 1} {
		// The layers of the button, out from the sock.
		layer := func(n int) float64 { return float64(side) * (float64(r+n) + 0.5) }
		p.ball(1, cy+1, layer(-1), 5.4, 5.4, 0.6, flat(button))
		p.ball(1, cy+1, layer(0), 5.4, 5.4, 0.6, func(x, y, _ int) rl.Color {
			if math.Hypot(float64(x)-0.5, float64(y)-cy-0.5) > 4.2 {
				return button
			}
			return dip
		})
		z := int(math.Floor(layer(0)))
		for _, x := range []int{-1, 2} {
			for _, y := range []int{cy - 1, cy + 2} {
				p.box(x, y, z, x+1, y+1, z+1, rgb(46, 28, 16))
			}
		}
	}
	if s >= StageBrass { // brass tips where the lace is tied on
		for _, side := range []int{1, -1} {
			x := side * r
			p.box(x-2, rim-3, -2, x+3, rim+1, 3, laterBrass)
		}
	}
	if s == StageGold { // pompoms on the toggle, and gold light in the cuff
		for _, side := range []float64{1, -1} {
			p.ball(side*5, -10, 0, 4, 4, 4, func(x, y, z int) rl.Color {
				if (x+y+z)&1 == 0 {
					return sockPlum
				}
				return laterWool
			})
		}
		for i := 0; i < 16; i++ {
			sn, cs := math.Sincos(float64(i) * math.Pi / 8)
			p.set(int(math.Round(float64(r)*cs-0.5)), rim+1, int(math.Round(float64(r)*sn-0.5)), laterCream)
		}
	}
	return p.grid()
}

// SlingItems makes the Sling for the main hand, at a stage, with a clod in
// its sock.
func SlingItems(s Stage, load Clod, upload bool) []*Item {
	return []*Item{laterItem(SlingName, MainHand, slingGrid(s, load), upload)}
}
