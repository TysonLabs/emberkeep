package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// SpearName is the Spear's name (docs/storyboards/spear.md). The game does
// not refer to it yet.
const SpearName = "Spear"

// SpearItem makes the Spear, held in the main hand with the other hand free
// to guide it, and puts it on the graphics card when upload is set (the
// window must be open then).
func SpearItem(upload bool) *Item { return aloneFromGrip(SpearName, spearGrid(), upload) }

// spearGrid is the gate guardian's spear, longer than a keeper is tall: a
// wooden shaft, the guardian's stone face on both sides (±z), staring, and
// its long stone point.
func spearGrid() *grid {
	var (
		stone = rgb(221, 213, 196)
		shade = rgb(185, 176, 157)
		deep  = rgb(141, 133, 118)
		dark  = smooth(rgb(52, 46, 40))
		rim   = smooth(rgb(250, 245, 232))
		shaft = rgb(118, 78, 50)
		wrap  = rgb(63, 85, 96)
		stare = glow(255, 244, 220)
	)
	const (
		chin = 36
		brow = chin + 18 // where the point starts
		long = 26
	)
	g := newFromGrip([3]int{-12, -49, -7}, [3]int{13, brow + long + 1, 8})
	g.box(-1, -46, -1, 2, 32, 2, shaft)
	g.box(-2, -48, -2, 3, -42, 3, deep)
	for _, y := range []int{-8, -4, 0, 4} {
		g.box(-2, y, -2, 3, y+2, 3, wrap)
	}
	g.box(-3, 28, -3, 4, 34, 4, deep)
	g.box(-6, chin-2, -3, 7, chin, 4, shade) // the jaw
	g.box(-8, chin, -3, 9, brow, 4, stone)
	for _, q := range []int{1, -1} {
		// on puts a block on one face, standing out from it by out voxels;
		// 0 paints the face itself.
		on := func(x, y, w, h, out int, c rl.Color) {
			z0, z1 := 3, 4+out
			if q < 0 {
				z0, z1 = -3-out, -2
			}
			g.box(x, chin+y, z0, x+w, chin+y+h, z1, c)
		}
		on(-9, 13, 19, 3, 2, shade) // the brow
		on(-1, 4, 3, 9, 2, shade)   // the nose
		on(-4, 1, 9, 2, 0, dark)    // the mouth
		for _, x := range []int{-7, 3} {
			on(x, 6, 5, 7, 0, dark)
			on(x+1, 7, 3, 5, 0, stare)
			on(x+2, 8, 1, 2, 0, dark) // where it looks: at you
		}
	}
	for v := range long {
		w := 8 * math.Pow(1-float64(v)/long, 0.8)
		for x := -int(w); x <= int(w); x++ {
			if math.Abs(float64(x)) > w-1.6 {
				g.box(x, brow+v, 0, x+1, brow+v+1, 1, rim) // the thin edge
				continue
			}
			g.box(x, brow+v, -2, x+1, brow+v+1, 3, stone)
		}
	}
	return g.grid
}
