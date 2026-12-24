package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Twin Daggers (docs/storyboards/twin-daggers.md), a dagger for each
// hand: the burglar's blade is cut like a key and its guard is a mask; the
// shy ghost's guard hides its eyes. Nothing in the game refers to them yet.
const (
	BurglarName = "Burglar's dagger" // the main hand's
	ShyName     = "Shy dagger"       // the off hand's
)

var (
	daggerSteel = rgb(201, 210, 220)
	daggerEdge  = rgb(243, 247, 251)
	daggerBack  = rgb(120, 131, 145)
	maskNight   = rgb(47, 42, 60)
	maskWrap    = rgb(86, 74, 110)
	shyPale     = rgb(217, 205, 242)
	shyDeep     = rgb(108, 88, 156)
	shyLight    = rgb(239, 232, 255)
	shyBlush    = rgb(231, 163, 196)
	shyEye      = rgb(42, 33, 64)
)

// daggerLong is how long a dagger's blade is, in cells.
func daggerLong(s Stage) int { return 25 + 4*int(s) }

// daggerGrip is a wrapped grip, the same for both.
func daggerGrip(p cellPen, core, wrap rl.Color) {
	p.box(-2, -5, -2, 2, 6, 2, core)
	for y := -4; y < 6; y += 3 {
		p.box(-2, y, -2, 2, y+1, 2, wrap)
	}
}

func burglarGrid(s Stage) *grid {
	p := cellPen{}
	long := daggerLong(s)
	daggerGrip(p, maskNight, maskWrap)
	// The pommel is the ring of a key.
	for x := -6; x < 6; x++ {
		for y := -16; y < -4; y++ {
			if d := math.Hypot(float64(x)+0.5, float64(y)+10); d < 5.9 && d > 2.8 {
				p.box(x, y, -1, x+1, y+1, 1, laterBrass)
			}
		}
	}
	// The guard is a burglar's mask with two eyes peeping out, on both
	// faces of the blade.
	p.box(-8, 6, -3, 8, 11, 3, maskNight)
	p.box(-9, 8, -2, 9, 12, 2, maskNight)
	for _, z := range []int{-4, 3} {
		for _, x := range []int{-4, 4} {
			p.box(x-2, 7, z, x+2, 11, z+1, daggerEdge)
			p.box(x, 8, z, x+2, 10, z+1, shyEye)
		}
	}
	// A broad blade, its edge ahead and its back cut like a key.
	for y := 11; y < 11+long; y++ {
		w := min(4, (11+long-y+1)/2)
		p.boxBy(-w, y, -1, w+1, y+1, 1, func(x, _, _ int) rl.Color {
			switch {
			case x >= w-1:
				return daggerEdge
			case x <= -w+1:
				return daggerBack
			}
			return daggerSteel
		})
	}
	teeth, tooth := []int{15, 20, 25}, daggerSteel
	if s >= StageBrass {
		teeth = append(teeth, 30)
	}
	if s == StageGold {
		tooth = laterGold
	}
	for i, y := range teeth {
		p.box(-8+i%2, y, -1, -3, y+3, 1, tooth)
	}
	if s >= StageBrass { // lock plates, and a line of brass, then of light
		line := laterBrass
		if s == StageGold {
			line = laterGoldLit
		}
		p.box(-1, 13, -2, 1, 8+long, 2, line)
		p.box(-10, 11, -2, -8, 15, 2, laterBrass)
		p.box(8, 11, -2, 10, 15, 2, laterBrass)
	}
	if s == StageGold {
		p.box(-12, 13, -1, -10, 20, 1, laterBrass)
		p.box(10, 13, -1, 12, 20, 1, laterBrass)
	}
	return p.grid()
}

func shyGrid(s Stage) *grid {
	p := cellPen{}
	long := daggerLong(s)
	daggerGrip(p, shyDeep, laterViolet)
	// The pommel is the wisp of its tail.
	p.box(-3, -8, -2, 3, -5, 2, shyPale)
	p.box(-1, -11, -2, 4, -8, 2, shyPale)
	p.box(2, -13, -1, 5, -10, 1, shyLight)
	// The guard is a small ghost with both hands over its eyes, on both
	// faces of the blade.
	p.ball(0, 10.5, 0, 9, 6.5, 4.4, flat(shyPale))
	p.box(-11, 7, -2, -7, 10, 2, shyPale)
	p.box(7, 7, -2, 11, 10, 2, shyPale)
	for _, z := range []int{-5, 4} {
		for _, side := range []int{-1, 1} {
			p.box(side*4-2, 9, z, side*4+2, 13, z+1, shyLight)
			// Its fingers, dug into its brow, and a sleeve to its side.
			for _, x := range []int{-2, 0} {
				p.box(side*4+x, 13, z, side*4+x+1, 14, z+1, shyLight)
			}
			p.box(side*4-2, 8, z, side*4+2, 9, z+1, laterViolet)
			p.box(side*5-1, 6, z, side*5+1, 7, z+1, shyBlush)
		}
		p.box(-1, 6, z, 1, 8, z+1, shyEye)
	}
	// A blade like a wisp: it leans one way, then the other.
	lean := func(y int) int { return int(math.Round(2.6 * math.Sin(float64(y-14)/5))) }
	for y := 15; y < 14+long; y++ {
		w, o := min(4, int(math.Ceil(float64(14+long-y)/2.4))), lean(y)
		p.boxBy(o-w, y, -1, o+w+1, y+1, 1, func(x, _, _ int) rl.Color {
			if x >= o+w-1 || x <= o-w+1 {
				return shyLight
			}
			return laterViolet
		})
	}
	if s >= StageBrass { // a line of light down the blade
		for y := 17; y < 9+long; y++ {
			p.box(lean(y), y, -2, lean(y)+1, y+1, 2, glow(239, 232, 255))
		}
	}
	if s == StageGold { // two wisps of light beside the ghost
		for i := range 9 {
			x := 11 + int(math.Round(3*math.Sin(float64(i)/2.5)))
			c := dimmed(glow(239, 232, 255), 0.6+0.045*float32(i)) // brighter to the tip
			p.box(x-1, 10+i, -1, x+1, 11+i, 1, c)
			p.box(-x-1, 10+i, -1, -x+1, 11+i, 1, c)
		}
	}
	return p.grid()
}

// TwinDaggersItems makes the pair, the burglar's for the main hand and the
// ghost's for the off hand, at a stage.
func TwinDaggersItems(s Stage, upload bool) []*Item {
	return []*Item{
		laterItem(BurglarName, MainHand, burglarGrid(s), upload),
		laterItem(ShyName, OffHand, shyGrid(s), upload),
	}
}
