package main

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The shape of every weapon type (#466), for the small icons in one colour
// beside a name or a level: thick strokes with round ends in a square of side
// 1. It is the weapon as it is built, as the Weapons menu's picture is
// (drawWeapon).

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
	progress.GreatAxe:    {strokes: []stroke{{.2, .94, .48, .45, .08}, {.67, .42, .79, .49, .17}, {.92, .38, .76, .66, .07}, {.43, .26, .31, .19, .17}, {.34, .05, .18, .32, .07}}, loops: []loop{{.55, .34, .15, .06}}},
	progress.WarDrum:     {strokes: []stroke{{.38, .56, .62, .56, .3}, {.38, .74, .62, .74, .3}, {.2, .44, .8, .44, .07}, {.24, .88, .76, .88, .06}, {.16, .08, .44, .32, .05}, {.84, .08, .56, .32, .05}, {.16, .08, .16, .08, .1}, {.84, .08, .84, .08, .1}}},
	progress.Sling:       {strokes: []stroke{{.38, .08, .62, .08, .09}, {.5, .1, .3, .44, .035}, {.5, .1, .62, .44, .035}, {.32, .48, .6, .48, .08}, {.46, .6, .46, .76, .26}, {.46, .8, .74, .8, .24}}},
	progress.WardingBell: {strokes: []stroke{{.5, .36, .5, .56, .34}, {.42, .6, .58, .6, .36}, {.22, .78, .78, .78, .09}, {.5, .9, .5, .9, .12}}, loops: []loop{{.5, .12, .09, .05}}},
	progress.TwinDaggers: {strokes: []stroke{{.14, .1, .52, .58, .08}, {.42, .66, .62, .5, .06}, {.56, .64, .72, .84, .08}, {.86, .1, .48, .58, .08}, {.58, .66, .38, .5, .06}, {.44, .64, .28, .84, .08}}},
	progress.ThrowingAxes: {strokes: []stroke{{.14, .6, .14, .36, .09}, {.14, .1, .14, .34, .1}, {.24, .1, .24, .34, .1}, {.34, .1, .34, .34, .1}, {.42, .1, .42, .34, .1},
		{.58, .93, .58, .7, .09}, {.58, .44, .58, .68, .1}, {.68, .44, .68, .68, .1}, {.78, .44, .78, .68, .1}, {.86, .44, .86, .68, .1}}},
	progress.Crossbow:  {strokes: []stroke{{.5, .94, .5, .1, .08}, {.08, .42, .28, .24, .07}, {.28, .24, .72, .24, .07}, {.72, .24, .92, .42, .07}, {.08, .42, .5, .58, .025}, {.92, .42, .5, .58, .025}, {.5, .72, .64, .8, .06}}},
	progress.StoneWand: {strokes: []stroke{{.24, .13, .42, .13, .13}, {.58, .13, .76, .13, .13}, {.24, .29, .28, .29, .13}, {.44, .29, .56, .29, .13}, {.72, .29, .76, .29, .13}, {.24, .45, .42, .45, .13}, {.58, .45, .76, .45, .13}, {.2, .6, .8, .6, .08}, {.5, .66, .5, .92, .13}}},
	progress.StormRod:  {strokes: []stroke{{.16, .94, .38, .63, .1}, {.6, .36, 0.6, 0.16, .08}, {.6, .36, 0.79, 0.3, .08}, {.6, .36, 0.72, 0.52, .08}, {.6, .36, 0.48, 0.52, .08}, {.6, .36, 0.41, 0.3, .08}}, loops: []loop{{.6, .36, .34, .06}}},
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
