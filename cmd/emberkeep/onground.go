package main

import (
	"math"
	"sync/atomic"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The shapes on the ground lie on it (#506): the player's aimed shapes, the
// spots skills leave and the enemies' warnings follow slopes, steps and
// edges. Which ground is a shape's is worked out by internal/footing, which
// the server judges harm with. Here the game keeps each shape's ground
// until the shape or the land changes, and draws on it.

// landChanges counts the changes to the blocks the game shows.
var landChanges atomic.Uint64

// landChanged notes that these chunks have changed, if there are any: the
// shapes on the ground look at it again.
func landChanged(chunks [][3]int) {
	if len(chunks) > 0 {
		landChanges.Add(1)
	}
}

// groundsKept is the most grounds kept at once: a fight has some tens.
const groundsKept = 192

// groundKey is all that a shape's ground comes of, but for the blocks.
type groundKey struct {
	mid, lo, hi [2]int
	y           float64
}

// shapeGrounds is the ground of the shapes shown now.
type shapeGrounds struct {
	at   uint64 // landChanges as they were worked out
	kept map[groundKey]*footing.Patch
}

// under gives the ground of a shape with its middle at a place, over the
// land from lo to hi, x and z. A block that grows back counts as whole from
// the start: its sand, drawn over the crater, would cover the shape.
func (g *shapeGrounds) under(w *world.World, growing func([3]int) bool, at [3]float64, lo, hi footing.Point) *footing.Patch {
	if w == nil || !finite3(at) || !finite(lo[0], lo[1], hi[0], hi[1]) {
		return nil
	}
	if now := landChanges.Load(); g.kept == nil || now != g.at || len(g.kept) >= groundsKept {
		g.at, g.kept = now, map[groundKey]*footing.Patch{}
	}
	cell := func(p footing.Point) [2]int { return [2]int{int(math.Floor(p[0])), int(math.Floor(p[1]))} }
	k := groundKey{cell(footing.Point{at[0], at[2]}), cell(lo), cell(hi), at[1]}
	p := g.kept[k]
	if p == nil {
		p = footing.LayOver(w, at, lo, hi, growing)
		g.kept[k] = p
	}
	return p
}

// round gives the ground of a shape that reaches so far round a place.
func (g *shapeGrounds) round(w *world.World, growing func([3]int) bool, at [3]float64, reach float64) *footing.Patch {
	return g.under(w, growing, at, footing.Point{at[0] - reach, at[2] - reach}, footing.Point{at[0] + reach, at[2] + reach})
}

// spotMore is how far past its own size a spot may draw, in blocks: its
// edge, and what a Twist adds round it.
const spotMore = 1.5

// underSpot gives the ground of a spot, or nil where flat is right. An
// effect alone has none, but for a mix's, such as the ring that a bell
// leaves (drawRingsOn).
func (g *game) underSpot(s spotLook) *footing.Patch {
	if s.fxOnly && s.mix == "" {
		return nil
	}
	var p *footing.Patch
	if s.length > 0 {
		sin, cos := math.Sincos(s.yaw)
		half := s.width/2 + spotMore
		lo, hi := footing.Point{s.at[0], s.at[2]}, footing.Point{s.at[0], s.at[2]}
		for _, c := range [4][2]float64{{-spotMore, -half}, {-spotMore, half}, {s.length + spotMore, -half}, {s.length + spotMore, half}} {
			x, z := s.at[0]+c[0]*cos-c[1]*sin, s.at[2]+c[0]*sin+c[1]*cos
			lo, hi = footing.Point{min(lo[0], x), min(lo[1], z)}, footing.Point{max(hi[0], x), max(hi[1], z)}
		}
		p = g.laid.under(g.valley, g.regrow.Growing, s.at, lo, hi)
	} else {
		reach := s.radius
		if s.form == proto.Triangle {
			for _, c := range s.points {
				reach = max(reach, math.Hypot(c[0]-s.at[0], c[2]-s.at[2]))
			}
		}
		p = g.laid.round(g.valley, g.regrow.Growing, s.at, reach+spotMore)
	}
	if p == nil || p.Plain(s.at[1]) {
		return nil
	}
	return p
}

// layRound gives the ground round a place, for the pictures the skills'
// effects lay on it, or nil where flat is right.
func (g *game) layRound(at [3]float64, reach float64) *footing.Patch {
	if p := g.laid.round(g.valley, g.regrow.Growing, at, reach); p != nil && !p.Plain(at[1]) {
		return p
	}
	return nil
}

// warned puts the enemies' warning shapes on their ground.
func (g *game) warned(ts []telegraph.Telegraph) []telegraph.Telegraph {
	for i := range ts {
		at := [3]float64{float64(ts[i].At[0]), float64(ts[i].At[1]), float64(ts[i].At[2])}
		lo, hi := ts[i].Bounds()
		if p := g.laid.under(g.valley, g.regrow.Growing, at, lo, hi); p != nil && !p.Plain(at[1]) {
			ts[i].On = p
		}
	}
	return ts
}

// squaresOn gives the squares of ground, Step wide, that a blow from a
// place covers, of those with their middles at x and z, as high as the
// highest part of the ground in each column.
func (g *game) squaresOn(from [3]float64, middles []footing.Point) *impact.Shape {
	const half = impact.Step / 2
	out := &impact.Shape{Side: impact.Step}
	reach := 0.0
	for _, m := range middles {
		reach = max(reach, math.Abs(m[0]-from[0]), math.Abs(m[1]-from[2]))
	}
	// Looked at anew each time: it turns with the camera, and it is small.
	p := footing.LayOver(g.valley, from, footing.Point{from[0] - reach - 1, from[2] - reach - 1}, footing.Point{from[0] + reach + 1, from[2] + reach + 1}, g.regrow.Growing)
	for _, m := range middles {
		if y, ok := p.Column(int(math.Floor(m[0])), int(math.Floor(m[1]))); ok {
			out.Squares = append(out.Squares, [3]float32{float32(m[0] - half), float32(y), float32(m[1] - half)})
		}
	}
	if !p.Plain(from[1]) {
		out.On = p
	}
	return out
}

// onGround is the ground of the spot that is drawn now, or nil for flat
// ground, and the spot's own place. The scene is drawn by one thread.
var onGround struct {
	p  *footing.Patch
	at [3]float64
}

// lying draws a spot on its ground.
func lying(s spotLook, draw func()) {
	if s.on == nil {
		draw()
		return
	}
	onGround.p, onGround.at = s.on, s.at
	defer func() { onGround.p = nil }()
	draw()
}

const (
	// lowThing is how high over the ground a thing of a spot may be and still
	// lie or stand on it, in blocks. What is higher hangs in the air, or is
	// a part of a taller thing.
	lowThing = 0.35
	// besideMiddle is how far from a spot's middle a standing thing must be
	// to stand on its own ground: a thing in the middle is one thing, and a
	// step beside it must not take it apart.
	besideMiddle = 0.8
)

// groundUnderPoint says how much a point of a standing thing goes up or down with the
// ground under it.
func groundUnderPoint(p rl.Vector3) float32 {
	return float32(onGround.p.Rise(float64(p.X), float64(p.Z), onGround.at[1]))
}

func beside(p rl.Vector3) bool {
	return math.Hypot(float64(p.X)-onGround.at[0], float64(p.Z)-onGround.at[2]) > besideMiddle
}

func lowOver(y float32) bool {
	d := float64(y) - onGround.at[1]
	return d >= 0 && d <= lowThing
}

// layFlat lays a convex shape that is level and low on the ground of the
// spot drawn now, seen from both sides. A low shape that stands, a curtain,
// has its corners go up and down with the ground. False is neither: draw it
// as it is.
func layFlat(c rl.Color, corners ...rl.Vector3) bool {
	if onGround.p == nil {
		return false
	}
	lo, hi := corners[0].Y, corners[0].Y
	far := true
	for _, p := range corners {
		lo, hi = min(lo, p.Y), max(hi, p.Y)
		far = far && beside(p)
	}
	if !lowOver(lo) {
		return false
	}
	if hi-lo > 1e-3 {
		if !far {
			return false
		}
		for i := range corners {
			corners[i].Y += groundUnderPoint(corners[i])
		}
		for i := 1; i+1 < len(corners); i++ {
			rl.DrawTriangle3D(corners[0], corners[i], corners[i+1], c)
			rl.DrawTriangle3D(corners[0], corners[i+1], corners[i], c)
		}
		return true
	}
	var room [64]footing.Point
	shape := room[:0]
	for _, p := range corners {
		shape = append(shape, footing.Point{float64(p.X), float64(p.Z)})
	}
	onGround.p.Cut(shape, float64(lo)-onGround.at[1], func(o [][3]float64) {
		a := v3(o[0])
		for i := 1; i+1 < len(o); i++ {
			b, d := v3(o[i]), v3(o[i+1])
			rl.DrawTriangle3D(a, b, d, c)
			rl.DrawTriangle3D(a, d, b, c)
		}
	})
	return true
}

// tri draws a triangle of a spot seen from both sides, on the ground where
// it lies low.
func tri(a, b, c rl.Vector3, col rl.Color) {
	if layFlat(col, a, b, c) {
		return
	}
	rl.DrawTriangle3D(a, b, c, col)
	rl.DrawTriangle3D(a, c, b, col)
}

// bar draws a round bar of a spot. A low one between two places on uneven
// ground lies on it as a band.
func bar(from, to rl.Vector3, wide, wideTo float32, sides int32, col rl.Color) {
	if onGround.p != nil && lowOver(from.Y) && lowOver(to.Y) && beside(from) && beside(to) {
		dx, dz := float64(to.X-from.X), float64(to.Z-from.Z)
		long := math.Hypot(dx, dz)
		if long < 1e-6 {
			up := groundUnderPoint(from)
			from.Y, to.Y = from.Y+up, to.Y+up
		} else {
			sx, sz := float32(-dz/long), float32(dx/long)
			y := (from.Y + to.Y) / 2
			at := func(p rl.Vector3, d float32) rl.Vector3 { return rl.NewVector3(p.X+sx*d, y, p.Z+sz*d) }
			layFlat(col, at(from, -wide), at(to, -wideTo), at(to, wideTo), at(from, wide))
			return
		}
	}
	rl.DrawCylinderEx(from, to, wide, wideTo, sides, col)
}

// standsLow gives where a small thing of a spot stands: on the ground under
// it, when it is low and beside the spot's middle.
func standsLow(at rl.Vector3) rl.Vector3 {
	if onGround.p != nil && lowOver(at.Y) && beside(at) {
		at.Y += groundUnderPoint(at)
	}
	return at
}
