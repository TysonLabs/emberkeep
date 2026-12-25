package main

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The marks on the Map (worldmap.go), in design units.
const (
	smallArrow = 14  // the keeper's arrow, tip to back
	smallDot   = 4   // a friend's dot, radius
	smallHome  = 6   // the hearth's diamond, middle to corner
	smallPin   = 10  // a mark pinned to the rim, tip to back
	smallEdge  = 1.5 // the dark edge round each mark
	// smallPinReach is the furthest point of a pinned mark's dark edge
	// from its centre: the tip of smallPointer's outer triangle.
	smallPinReach = (smallPin + 3*smallEdge) * 0.6
)

// smallPinMark draws a mark pinned to the rim at (x, y), pointing the way
// dx, dz to what it stands for.
func smallPinMark(sc, x, y float32, dx, dz float64, c color.RGBA) {
	l := math.Hypot(dx, dz)
	smallPointer(sc, x, y, float32(dx/l), float32(dz/l), smallPin, c)
}

// smallPointer draws a pointed mark of length long round (x, y), in
// design units, pointing along (fx, fy), with a dark edge.
func smallPointer(sc, x, y, fx, fy, long float32, c color.RGBA) {
	shape := func(long, wide float32, c color.RGBA) {
		tip := rl.NewVector2((x+fx*long*0.6)*sc, (y+fy*long*0.6)*sc)
		bx, by := x-fx*long*0.4, y-fy*long*0.4
		a := rl.NewVector2((bx-fy*wide/2)*sc, (by+fx*wide/2)*sc)
		b := rl.NewVector2((bx+fy*wide/2)*sc, (by-fx*wide/2)*sc)
		rl.DrawTriangle(tip, a, b, c)
		rl.DrawTriangle(tip, b, a, c) // one of the two windings is drawn
	}
	shape(long+3*smallEdge, long*0.8+2*smallEdge, ui.Ground)
	shape(long, long*0.8, c)
}

// smallDiamond draws the hearth's mark at (x, y): a diamond with a dark
// edge.
func smallDiamond(sc, x, y float32, c color.RGBA) {
	diamond := func(r float32, c color.RGBA) {
		n, e := rl.NewVector2(x*sc, (y-r)*sc), rl.NewVector2((x+r)*sc, y*sc)
		s, w := rl.NewVector2(x*sc, (y+r)*sc), rl.NewVector2((x-r)*sc, y*sc)
		for _, t := range [][3]rl.Vector2{{n, w, s}, {n, s, e}, {n, s, w}, {n, e, s}} {
			rl.DrawTriangle(t[0], t[1], t[2], c) // one of the two windings is drawn
		}
	}
	diamond(smallHome+smallEdge*1.5, ui.Ground)
	diamond(smallHome, c)
}
