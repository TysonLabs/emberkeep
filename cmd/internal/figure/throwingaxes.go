package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// CleaverName is one of the Throwing Axes (docs/storyboards/
// throwing-axes.md), the Cook's pair of square kitchen cleavers: a hole to
// hang it by with a string through it, a tea towel round the grip and a
// slice of leek nobody wiped off. Nothing in the game refers to it yet.
const CleaverName = "Throwing axe"

var (
	cleaverSteel  = rgb(169, 180, 189)
	cleaverEdge   = rgb(238, 244, 248)
	cleaverBack   = rgb(118, 129, 138)
	copperPan     = rgb(201, 116, 60)
	copperLit     = rgb(231, 154, 94)
	cleaverHandle = rgb(110, 69, 38)
	towelCheck    = rgb(110, 152, 126)
	leekLight     = rgb(207, 227, 164)
	leekDark      = rgb(127, 172, 80)
	fishEye       = rgb(52, 50, 47)
)

func cleaverGrid(s Stage) *grid {
	p := cellPen{}
	const y0 = 12 // the bottom of the blade
	w, h := 15, 20
	switch s {
	case StageBrass:
		w, h = 17, 22
	case StageGold:
		w, h = 19, 24
	}
	// The handle in a checked tea towel, between copper caps.
	p.box(-2, -7, -1, 2, 10, 2, cleaverHandle)
	for y := -6; y < 9; y++ {
		if (y+6)%5 == 4 {
			continue // the string that ties the towel on
		}
		p.boxBy(-2, y, -2, 2, y+1, 3, func(x, y, z int) rl.Color {
			if ((x+z+40)>>1+(y+40)>>1)&1 == 0 {
				return towelCheck
			}
			return laterWool
		})
	}
	p.box(-3, -9, -2, 3, -7, 3, copperPan)
	p.box(-3, 9, -2, 3, 12, 3, copperPan)
	// The blade: a square of steel, its bright edge ahead, thinner.
	top := y0 + h
	hole := func(x, y int) float64 { return math.Hypot(float64(x)+1, float64(y-top)+5) }
	for x := -5; x < w; x++ {
		for y := y0; y < top; y++ {
			if (x > w-3 && (y < y0+2 || y > top-3)) || (x < -3 && (y > top-3 || y < y0+2)) || hole(x, y) < 2.4 {
				continue
			}
			c, z0, z1 := cleaverSteel, -1, 2
			switch {
			case x > w-4:
				c, z0, z1 = cleaverEdge, 0, 1
				if s == StageGold && x == w-1 {
					c = laterCream // a line of light: all of it would be a blank bar
				}
			case hole(x, y) < 3.4:
				c = cleaverBack
			case x < -2 && s >= StageBrass:
				c = copperPan
			case x < -3:
				c = cleaverBack
			}
			p.box(x, y, z0, x+1, y+1, z1, c)
		}
	}
	for _, z := range []float64{-1.5, 2.5} {
		if s == StagePlain {
			// The slice of leek: rings of green.
			p.ball(6, y0+7.5, z, 5, 5, 0.6, flat(leekDark))
			p.ball(6, y0+7.5, z, 4, 4, 0.6, flat(leekLight))
			p.ball(6, y0+7.5, z, 2.6, 2.6, 0.6, flat(leekDark))
			p.ball(6, y0+7.5, z, 1.6, 1.6, 0.6, flat(leekLight))
			continue
		}
		// A copper fish, its nose to the back of the blade.
		m, iz := float64(y0+h/2-3), int(math.Floor(z))
		p.ball(4.5, m, z, 6, 4, 0.6, flat(copperLit))
		for i := range 4 {
			p.box(9+i, int(m)-i, iz, 10+i, int(m)+i+1, iz+1, copperLit)
		}
		p.box(1, int(m)+1, iz, 3, int(m)+3, iz+1, fishEye)
	}
	if s == StageGold { // a chef's hat of light: a tall pleated band, then a puff
		p.boxBy(3, top, -2, 13, top+7, 3, func(x, _, _ int) rl.Color {
			if x%3 == 0 {
				return dimmed(laterCream, 0.62)
			}
			return dimmed(laterCream, 0.88)
		})
		p.box(3, top, -2, 13, top+2, 3, laterBrass)
		for _, puff := range [][3]float64{{3.5, 9, 3.6}, {8, 11, 4.6}, {12.5, 9, 3.6}} {
			// Each puff is dimmer below and round its rim: three, not one patch.
			cx, cy, r := puff[0], float64(top)+puff[1], puff[2]
			p.ball(cx, cy, 0.5, r, r, 3.4, func(x, y, _ int) rl.Color {
				u, v := (float64(x)+0.5-cx)/r, (float64(y)+0.5-cy)/r
				return dimmed(laterCream, float32(min(1, max(0.62, 1.04+0.2*v-0.38*(u*u+v*v)))))
			})
		}
	}
	// The string to hang it by, through the hole.
	for i := range 8 {
		drop := i
		if i > 3 {
			drop = 7 - i
		}
		p.box(-3-i, top-6+drop, 0, -2-i, top-4+drop, 1, laterWool)
	}
	return p.grid()
}

// ThrowingAxesItems makes the pair of cleavers, one for each hand, at a
// stage.
func ThrowingAxesItems(s Stage, upload bool) []*Item {
	g := cleaverGrid(s)
	return []*Item{
		laterItem(CleaverName, MainHand, g, upload),
		laterItem(CleaverName, OffHand, g, upload),
	}
}
