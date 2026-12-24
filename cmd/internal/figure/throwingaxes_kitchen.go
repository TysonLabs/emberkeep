package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// What flies with the Throwing Axes (docs/storyboards/throwing-axes.md): the
// pans, lids and ladles, the tea tray, an egg for a hat, and the sink. Copper
// is what they are made of, and never a light.

// Kitchen is one of the things of the kitchen.
type Kitchen uint8

const (
	KitchenPan Kitchen = iota
	KitchenLid
	KitchenLadle
	KitchenTray
	KitchenEgg
	KitchenSink
	KitchenThings // how many there are
)

var (
	panDark  = rgb(140, 74, 38)
	panGrip  = rgb(42, 38, 37)
	eggWhite = rgb(255, 250, 238)
	eggYolk  = rgb(240, 184, 58)
	sinkWall = rgb(238, 234, 224)
	sinkIn   = rgb(196, 194, 188)
)

// KitchenItem makes one of them. The pan, the lid, the ladle and the tray
// are held by the grip and lie flat along x and y; the egg lies on a head
// and the sink stands on the ground.
func KitchenItem(k Kitchen, upload bool) *Item {
	names := [KitchenThings]string{"Copper pan", "Pan lid", "Ladle", "Tea tray", "Fried egg", "Kitchen sink"}
	if k >= KitchenThings {
		return nil
	}
	return laterItem(names[k], MainHand, kitchenGrid(k), upload)
}

func kitchenGrid(k Kitchen) *grid {
	p := cellPen{}
	// disc fills a round plate of a radius round (0, y), from z0 up to z1.
	disc := func(y, r, in float64, z0, z1 int, by paintBy) {
		n := int(math.Ceil(r))
		for i := -n; i <= n; i++ {
			for j := -n; j <= n; j++ {
				if d := math.Hypot(float64(i), float64(j)); d <= r && d >= in {
					for z := z0; z < z1; z++ {
						p.set(i, int(y)+j, z, by(i, j, z))
					}
				}
			}
		}
	}
	rings := func(a, b rl.Color) paintBy {
		return func(x, y, _ int) rl.Color {
			if int(math.Hypot(float64(x), float64(y)))%4 == 0 {
				return b
			}
			return a
		}
	}
	switch k {
	case KitchenPan:
		p.box(-2, -10, -1, 2, 12, 2, panGrip)
		p.box(-2, -13, -2, 2, -10, 3, copperPan)
		p.box(-3, 10, -1, 3, 14, 2, copperPan)
		disc(26, 13.4, 0, -2, 0, rings(copperPan, panDark))
		disc(26, 13.4, 11.4, 0, 5, flat(copperPan))
		disc(26, 13.4, 11.4, 5, 6, flat(copperLit))
	case KitchenLid:
		disc(0, 11.4, 0, -1, 0, flat(copperPan))
		disc(0, 10.4, 0, 0, 1, rings(cleaverSteel, cleaverEdge))
		disc(0, 7.4, 0, 1, 2, rings(cleaverSteel, cleaverEdge))
		disc(0, 4.4, 0, 2, 3, flat(cleaverEdge))
		disc(0, 1.5, 0, 3, 5, flat(copperPan))
		disc(0, 2.5, 0, 5, 7, flat(copperLit))
	case KitchenLadle:
		p.box(-1, -8, -1, 1, 18, 1, copperPan)
		p.box(-2, -10, -1, 2, -7, 1, copperLit)
		p.ball(0, 23, 0, 6.5, 6.5, 6.5, flat(copperPan))
		p.ball(0, 23, 3, 5, 5, 4.5, flat(panDark))
		for at := range p { // the bowl is open to one side
			if at[1] > 15 && at[2] > 2 {
				delete(p, at)
			}
		}
	case KitchenTray:
		disc(0, 20, 0, -1, 0, rings(cleaverSteel, cleaverEdge))
		disc(0, 20, 18, 0, 2, flat(copperPan))
		disc(0, 4.4, 0, 0, 1, flat(leekDark)) // somebody's leek, again
		disc(0, 2.4, 0, 0, 1, flat(leekLight))
	case KitchenEgg:
		for x := -17; x <= 17; x++ {
			for z := -17; z <= 17; z++ {
				a, d := math.Atan2(float64(z), float64(x)), math.Hypot(float64(x), float64(z))
				edge := 13 + 2.2*math.Sin(3*a+0.6) + 1.4*math.Sin(5*a)
				if d <= edge {
					p.set(x, 0, z, eggWhite)
					if d < edge-3 {
						p.set(x, 1, z, eggWhite)
					}
				} else if d <= edge+1.5 {
					p.set(x, -1, z, eggWhite) // it hangs over the ears
				}
			}
		}
		p.ball(1, 2, -1, 5.6, 4, 5.6, flat(eggYolk))
		p.box(-6, 2, 4, -4, 3, 7, leekDark)
		p.box(5, 2, 6, 8, 3, 8, leekDark)
	case KitchenSink:
		p.box(-32, 0, -18, 32, 30, 18, sinkWall)
		p.boxBy(-27, 8, -13, 27, 30, 13, func(int, int, int) rl.Color { return sinkIn })
		for at := range p {
			if at[1] >= 10 && at[0] > -27 && at[0] < 26 && at[2] > -13 && at[2] < 12 {
				delete(p, at)
			}
		}
		p.box(-34, 27, -20, 34, 30, -13, sinkWall) // the rim
		p.box(-34, 27, 13, 34, 30, 20, sinkWall)
		p.box(-34, 27, -20, -27, 30, 20, sinkWall)
		p.box(27, 27, -20, 34, 30, 20, sinkWall)
		p.box(-3, 30, -18, 3, 46, -12, copperPan) // the tap
		p.box(-3, 42, -18, 3, 48, 2, copperLit)
		p.box(-3, 38, -3, 3, 42, 2, copperPan)
		for _, x := range []int{-14, 9} {
			p.box(x+1, 30, -17, x+4, 35, -14, copperPan)
			p.box(x-1, 35, -18, x+6, 38, -13, copperLit)
		}
	}
	return p.grid()
}
