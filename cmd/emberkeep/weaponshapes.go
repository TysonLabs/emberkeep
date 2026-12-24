package main

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The shape of every weapon type (#466), built or planned, for the Weapons
// menu: thick strokes with round ends in a square of side 1. A type the
// keeper has is drawn gold; one they have not found is the same shape, dark.

// stroke is a line of a shape, w thick; one with both ends the same is a
// disc w across.
type stroke struct{ ax, ay, bx, by, w float32 }

// loop is a ring of a shape: its middle, its radius and how thick it is.
type loop struct{ x, y, r, w float32 }

var weaponShapes = [progress.AllTypes]struct {
	strokes []stroke
	loops   []loop
}{
	progress.SwordShield: {strokes: []stroke{{.8, .1, .42, .56, .09}, {.28, .46, .52, .68, .07}, {.35, .62, .2, .8, .08}, {.7, .6, .7, .72, .34}, {.7, .72, .7, .86, .14}}},
	progress.Bow:         {strokes: []stroke{{.32, .06, .62, .2, .08}, {.62, .2, .74, .5, .08}, {.74, .5, .62, .8, .08}, {.62, .8, .32, .94, .08}, {.32, .06, .32, .94, .025}, {.1, .5, .92, .5, .045}, {.92, .5, .82, .42, .045}, {.92, .5, .82, .58, .045}}},
	progress.FireStaff:   {strokes: []stroke{{.24, .94, .52, .48, .08}, {.44, .42, .64, .54, .07}, {.62, .34, .62, .34, .28}, {.6, .26, .68, .06, .12}, {.7, .28, .78, .18, .1}}},
	progress.EmberCenser: {strokes: []stroke{{.5, .06, .28, .42, .03}, {.5, .06, .72, .42, .03}, {.5, .06, .5, .3, .03}, {.32, .46, .68, .46, .09}, {.4, .66, .6, .66, .4}, {.36, .92, .64, .92, .07}}},
	progress.HerbSatchel: {strokes: []stroke{{.32, .66, .68, .66, .46}, {.46, .3, .4, .1, .08}, {.56, .3, .66, .12, .1}}, loops: []loop{{.5, .42, .3, .05}}},
	progress.FrostStaff:  {strokes: []stroke{{.22, .94, .5, .5, .08}, {.62, .06, .62, .54, .05}, {.42, .18, .82, .42, .05}, {.42, .42, .82, .18, .05}, {.62, .3, .62, .3, .14}}},
	progress.GreatAxe:    {strokes: []stroke{{.26, .94, .64, .06, .07}, {.62, .24, .74, .3, .14}, {.72, .24, .88, .22, .1}, {.7, .32, .8, .46, .1}, {.92, .2, .82, .5, .06}, {.86, .24, .78, .42, .1}, {.56, .2, .42, .14, .06}}},
	progress.WarDrum:     {strokes: []stroke{{.38, .56, .62, .56, .3}, {.38, .74, .62, .74, .3}, {.2, .44, .8, .44, .07}, {.24, .88, .76, .88, .06}, {.16, .08, .44, .32, .05}, {.84, .08, .56, .32, .05}, {.16, .08, .16, .08, .1}, {.84, .08, .84, .08, .1}}},
	progress.Sling:       {strokes: []stroke{{.5, .94, .5, .56, .1}, {.5, .56, .26, .2, .09}, {.5, .56, .74, .2, .09}, {.26, .2, .5, .36, .03}, {.74, .2, .5, .36, .03}, {.5, .36, .5, .36, .14}}},
	progress.WardingBell: {strokes: []stroke{{.5, .36, .5, .56, .34}, {.42, .6, .58, .6, .36}, {.22, .78, .78, .78, .09}, {.5, .9, .5, .9, .12}}, loops: []loop{{.5, .12, .09, .05}}},
	progress.TwinDaggers: {strokes: []stroke{{.14, .1, .52, .58, .08}, {.42, .66, .62, .5, .06}, {.56, .64, .72, .84, .08}, {.86, .1, .48, .58, .08}, {.58, .66, .38, .5, .06}, {.44, .64, .28, .84, .08}}},
	progress.ThrowingAxes: {strokes: []stroke{{.1, .62, .36, .12, .06}, {.32, .14, .52, .24, .12}, {.52, .16, .46, .34, .08},
		{.46, .92, .72, .42, .06}, {.68, .44, .88, .54, .12}, {.88, .46, .82, .64, .08}}},
	progress.Crossbow:  {strokes: []stroke{{.5, .94, .5, .1, .08}, {.08, .42, .28, .24, .07}, {.28, .24, .72, .24, .07}, {.72, .24, .92, .42, .07}, {.08, .42, .5, .58, .025}, {.92, .42, .5, .58, .025}, {.5, .72, .64, .8, .06}}},
	progress.StoneWand: {strokes: []stroke{{.24, .92, .48, .56, .08}, {.58, .38, .66, .34, .26}, {.86, .16, .86, .16, .13}, {.34, .24, .34, .24, .12}, {.86, .6, .86, .6, .1}}},
	progress.StormRod:  {strokes: []stroke{{.2, .94, .42, .58, .08}, {.42, .58, .66, .46, .07}, {.66, .46, .5, .32, .07}, {.5, .32, .8, .06, .07}, {.3, .5, .54, .66, .05}}},
	progress.Spear:     {strokes: []stroke{{.14, .94, .66, .32, .06}, {.62, .36, .86, .08, .12}, {.62, .24, .74, .4, .07}}},
}

// drawWeaponShape draws a type's shape in a square of side from x, y, in
// design units. It draws nothing for a number that is no type.
func drawWeaponShape(k *ui.Kit, x, y, side float32, f progress.Type, ink color.RGBA) {
	if f < 0 || f >= progress.AllTypes {
		return
	}
	sc := k.Scale() * side
	x, y = x*k.Scale(), y*k.Scale()
	at := func(px, py float32) rl.Vector2 { return rl.NewVector2(x+px*sc, y+py*sc) }
	for _, t := range weaponShapes[f].strokes {
		a, b := at(t.ax, t.ay), at(t.bx, t.by)
		rl.DrawLineEx(a, b, t.w*sc, ink)
		rl.DrawCircleV(a, t.w*sc/2, ink)
		rl.DrawCircleV(b, t.w*sc/2, ink)
	}
	for _, o := range weaponShapes[f].loops {
		rl.DrawRing(at(o.x, o.y), (o.r-o.w)*sc, o.r*sc, 0, 360, 24, ink)
	}
}
