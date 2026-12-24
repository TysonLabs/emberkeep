package figure

import (
	"math"
)

// StormRodName is the Storm Rod's name (docs/storyboards/storm-rod.md).
const StormRodName = "Storm rod"

// StormRodItem makes the Storm Rod, held in the main hand, and puts it on
// the graphics card when upload is set (the window must be open then).
func StormRodItem(upload bool) *Item { return aloneFromGrip(StormRodName, stormRodGrid(), upload) }

// stormRodGrid is the Stargazer's telescope: a night-blue tube in three
// pulls, wider and wider, with brass rings, and in the big end a brass moon
// that holds a star. Moon and star are flat, facing ±z.
func stormRodGrid() *grid {
	var (
		gold   = rgb(206, 166, 78)
		night  = rgb(62, 58, 108)
		nightL = rgb(88, 82, 140)
		lens   = smooth(rgb(203, 184, 240))
		white  = glow(255, 252, 255)
		edge   = glow(146, 116, 220)
	)
	const (
		moon   = 11.0 // the inside of the moon, in voxels
		star   = 10.0
		middle = 51 // how far up the star's middle is
	)
	g := newFromGrip([3]int{-17, -19, -8}, [3]int{18, 70, 9})
	g.tube(-18, -14, 4.2, gold)
	g.tube(-14, 7, 2.3, night)
	for _, y := range []int{-10, -4, 2} {
		g.tube(y, y+2, 3, nightL)
	}
	g.tube(7, 10, 4.2, gold)
	g.tube(10, 21, 3.3, night)
	g.tube(21, 24, 5.2, gold)
	g.tube(24, 34, 4.4, night)
	g.tube(34, 38, 6.3, gold)
	g.tube(37, 38, 4.4, lens)
	// The moon is open at the top, thickest at the bottom.
	for x := -16; x <= 16; x++ {
		for y := -16; y <= 16; y++ {
			d := math.Hypot(float64(x), float64(y))
			a := math.Abs(math.Atan2(float64(x), float64(y))) // 0 straight up
			thick := 1.2 + 3.4*(1-math.Cos(a))/2
			if a > 0.62 && d >= moon && d <= moon+thick {
				g.box(x, middle+y, -1, x+1, middle+y+1, 2, gold)
			}
		}
	}
	for x := -10; x <= 10; x++ {
		for y := -10; y <= 10; y++ {
			switch {
			case fivePointed(float64(x), float64(y), star-3.2):
				// Each point is cut like a gem, one half of it dimmer.
				c, half := white, math.Pi/5
				if math.Mod(math.Atan2(float64(x), float64(y))+4*math.Pi, 2*half) > half {
					c = dimmed(white, 0.8)
				}
				g.box(x, middle+y, -2, x+1, middle+y+1, 3, c)
			case fivePointed(float64(x), float64(y), star):
				g.box(x, middle+y, -1, x+1, middle+y+1, 2, edge)
			}
		}
	}
	return g.grid
}

// fivePointed says whether a point is in a star of a size, one point up.
func fivePointed(x, y, r float64) bool {
	const step = math.Pi / 5
	a := math.Mod(math.Atan2(x, y)+4*math.Pi, 2*step)
	t := math.Abs(a-step) / step // 1 at a point of the star, 0 between two
	return math.Hypot(x, y) <= r*(0.45+0.55*math.Pow(t, 1.25))
}
