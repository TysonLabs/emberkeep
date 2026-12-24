package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// CrossbowName is the Crossbow's name (docs/storyboards/crossbow.md). The
// game does not refer to it yet.
const CrossbowName = "Crossbow"

// CrossbowItem makes the Crossbow, held in the main hand with the other
// hand free to steady it, and puts it on the graphics card when upload is
// set (the window must be open then).
func CrossbowItem(upload bool) *Item { return aloneFromGrip(CrossbowName, crossbowGrid(), upload) }

// crossbowGrid is the Quartermaster's crossbow: the stock is a boot with
// its sole to the shoulder, the string is the boot's lace tied in a bow,
// and the rest was a crate. It lies along +y; its top is -x, which is up
// when it points ahead, and its right side, with the toothed wheel and the
// crank, is +z.
func crossbowGrid() *grid {
	var (
		plank    = rgb(132, 88, 50)
		dark     = rgb(88, 56, 32)
		steel    = rgb(174, 184, 194)
		light    = rgb(228, 235, 240)
		iron     = rgb(89, 98, 108)
		gold     = rgb(196, 158, 72)
		lace     = smooth(rgb(255, 244, 220))
		boot     = rgb(124, 72, 42)
		bootDark = rgb(82, 47, 30)
		sole     = rgb(43, 35, 32)
		handle   = rgb(168, 72, 60)
	)
	g := newFromGrip([3]int{-13, -29, -27}, [3]int{16, 45, 28})
	// A crate plank with its nails, and a groove along the top.
	g.box(-2, -12, -2, 3, 34, 3, plank)
	for y := -5; y < 34; y += 9 {
		g.box(-2, y, -2, 3, y+1, 3, dark)
	}
	g.box(-3, 8, -1, -2, 36, 2, dark)
	// The boot: its leg goes along the stock, its sole to the shoulder, and
	// its toe hangs down.
	g.box(-4, -19, -4, 5, -10, 5, boot)
	g.box(-5, -12, -5, 6, -8, 6, bootDark) // the cuff
	g.box(-4, -25, -4, 13, -18, 5, boot)
	g.box(12, -25, -3, 15, -19, 4, boot) // the toe
	g.box(-5, -27, -4, 15, -25, 5, sole)
	g.box(-5, -28, -4, 1, -27, 5, sole) // the heel
	for _, y := range []int{-17, -14} {
		g.box(5, y, -3, 6, y+1, 4, lace)
	}
	// The steel bow, thick and square, bent back at its ends.
	const half = 25
	for z := -half; z <= half; z++ {
		t := float64(z) / half
		y := 28 - int(math.Round(t*t*9))
		c := steel
		if z < -half+4 || z > half-4 {
			c = gold
		}
		g.box(-2, y, z, 3, y+4, z+1, c)
	}
	g.box(-3, 25, -5, 4, 34, 6, iron)
	for _, z := range []int{-5, 5} {
		g.box(-4, 27, z, -3, 29, z+1, light) // its rivets
	}
	// The string is a bootlace, drawn back and tied in a bow.
	for z := -23; z <= 23; z++ {
		y := int(math.Round(3 + math.Abs(float64(z))/23*17))
		g.box(-4, y, z, -2, y+2, z+1, lace)
	}
	for _, s := range []int{-1, 1} {
		z := s * 5
		g.box(-7, 0, z-3, -3, 6, z+3, lace)
		g.box(-7, 2, z-1, -3, 4, z+1, rl.Color{}) // the loop's hole
	}
	g.box(-7, 1, -2, -3, 5, 2, lace)
	// The ratchet: a toothed wheel on the right side, and its crank.
	for x := -10; x <= 10; x++ {
		for y := -10; y <= 10; y++ {
			d, a := math.Hypot(float64(x), float64(y)), math.Atan2(float64(y), float64(x))
			if d > 7 && (d > 10 || math.Cos(a*8) <= 0.1) {
				continue
			}
			c := steel
			if d < 2.5 || (d > 4 && d <= 6) {
				c = iron
			}
			g.box(x, y+8, 4, x+1, y+9, 6, c)
		}
	}
	g.box(-1, 7, 6, 2, 10, 9, iron)
	g.box(-1, -2, 8, 2, 10, 10, steel)
	g.box(-2, -4, 9, 3, 1, 15, handle)
	// The stirrup in front, to stand in while the crank turns.
	for _, z := range []int{-5, 5} {
		g.box(0, 34, z, 2, 42, z+1, iron)
	}
	g.box(0, 42, -5, 2, 44, 6, iron)
	return g.grid
}

// fromGrip is a part being sculpted in fine voxels of 1/32 block, counted
// from the grip: x is forwards (down, when the weapon points ahead), y up
// the weapon and z to the right, as the storyboards' models are counted.
type fromGrip struct{ *grid }

// newFromGrip makes an empty one with room from lo up to but not
// including hi.
func newFromGrip(lo, hi [3]int) fromGrip {
	g := newGrid(hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2], float32(-lo[0]), float32(-lo[1]), float32(-lo[2]))
	g.size = fineVoxel
	return fromGrip{g}
}

// box fills from the first corner up to but not including the second; a
// colour of nothing clears it.
func (g fromGrip) box(x0, y0, z0, x1, y1, z1 int, c rl.Color) {
	px, py, pz := int(g.px), int(g.py), int(g.pz)
	g.grid.box(x0+px, y0+py, z0+pz, x1+px-1, y1+py-1, z1+pz-1, c)
}

// tube fills a round bar about the y axis.
func (g fromGrip) tube(y0, y1 int, r float64, c rl.Color) {
	n := int(math.Ceil(r)) + 1
	for x := -n; x <= n; x++ {
		for z := -n; z <= n; z++ {
			if math.Hypot(float64(x), float64(z)) <= r {
				g.box(x, y0, z, x+1, y1, z+1, c)
			}
		}
	}
}

// aloneFromGrip makes the item of a weapon held in the main hand with
// nothing in the other.
func aloneFromGrip(name string, g *grid, upload bool) *Item {
	it := newItem(name, MainHand, g, 0)
	it.Alone = true
	if upload {
		it.mesh = g.mesh()
	}
	return it
}
