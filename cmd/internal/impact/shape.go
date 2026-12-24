package impact

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/footing"
)

// Shape is a shape on the ground: the squares a blow covers, with a
// double edge round them so the shape reads on any ground. See "Ground
// shapes" in docs/ui.md and issue #80.
type Shape struct {
	Squares [][3]float32 // the lowest corner of each, at the height of the ground
	Side    float32
	Colour  rl.Color // the fill
	Pale    float32  // the width of the pale inner line; 0 is EdgeWidth
	// On is the ground the squares lie on where it is not flat (#506), or
	// nil: then each is flat at its own height.
	On *footing.Patch
}

// How a shape on the ground is drawn.
const (
	Step      = 0.5  // the side of a square, in blocks
	Lift      = 0.04 // above the ground, so that it shows
	edgeLift  = 0.05 // the edge, a little above the fill
	EdgeWidth = 0.03 // each of the two lines of the edge, in blocks
)

// Set from the effect settings (settings.go).
var (
	HitGlow float64 // seconds the fill is bright when the hit lands
	HitFade float64 // seconds it takes to fade back after that

	// The flash on release (issue #167): the pale inner line is
	// ReleaseLine wide when a skill is released, holds ReleaseHold
	// seconds, then goes back to EdgeWidth over ReleaseFade seconds.
	ReleaseLine float32
	ReleaseHold float64
	ReleaseFade float64
)

// The fill of a friendly shape: the player's aim and the player's own
// blows. Enemy and healing shapes are designed but not built: nothing
// makes them yet.
var (
	Friendly rl.Color // the kit's gold
	EdgeDark rl.Color // the outer line of the edge
	EdgePale rl.Color // the inner line
)

// How opaque a friendly fill is. Set from the effect settings.
var (
	AimFill  float64 // while a skill is aimed
	BlowFill float64 // while a blow is under way
	HitFill  float64 // in the moment it lands
)

// FillShare gives how opaque the fill of a blow is, at a time since the
// blow started, for a blow that lands at hitAt: bright at the hit, then
// easing back.
func FillShare(since, hitAt float64) float64 {
	switch d := since - hitAt; {
	case d < 0:
		return BlowFill
	case d < HitGlow:
		return HitFill
	case d < HitGlow+HitFade:
		return HitFill + (BlowFill-HitFill)*(d-HitGlow)/HitFade
	}
	return BlowFill
}

// PaleWidth gives how wide the pale inner line of a blow's shape is, at
// a time since the blow started: the blow starts when the skill is
// released, so the line flashes wide then and eases back. It is the
// same with Reduced motion: it is a change of width, not a movement.
func PaleWidth(since float64) float32 {
	switch {
	case since < 0:
		return EdgeWidth
	case since < ReleaseHold:
		return ReleaseLine
	case since < ReleaseHold+ReleaseFade:
		return ReleaseLine + (EdgeWidth-ReleaseLine)*float32((since-ReleaseHold)/ReleaseFade)
	}
	return EdgeWidth
}

// WithShare gives a colour at a share of full opacity.
func WithShare(c rl.Color, share float64) rl.Color {
	c.A = uint8(math.Round(255 * max(0, min(share, 1))))
	return c
}

// Draw draws the shape, seen from above and from below: the fill, then
// its edge. It must be called inside the 3D view.
func (s *Shape) Draw() {
	for _, q := range s.Squares {
		s.flat([4]float32{q[0], q[2], q[0] + s.Side, q[2] + s.Side}, q[1], Lift, s.Colour)
	}
	for _, e := range s.Edges() {
		s.flat(e.Inner, e.Y, edgeLift, EdgePale)
		s.flat(e.Outer, e.Y, edgeLift, EdgeDark)
	}
}

// flat draws a rectangle x0, z0, x1, z1 lift above the shape's ground.
func (s *Shape) flat(r [4]float32, y, lift float32, c rl.Color) {
	if s.On == nil {
		Flat(r[0], r[1], r[2], r[3], y+lift, c)
		return
	}
	x0, z0, x1, z1 := float64(r[0]), float64(r[1]), float64(r[2]), float64(r[3])
	s.On.Cut([]footing.Point{{x0, z0}, {x1, z0}, {x1, z1}, {x0, z1}}, float64(lift), func(o [][3]float64) {
		at := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
		for i := 1; i+1 < len(o); i++ {
			rl.DrawTriangle3D(at(o[0]), at(o[i]), at(o[i+1]), c)
			rl.DrawTriangle3D(at(o[0]), at(o[i+1]), at(o[i]), c)
		}
	})
}

// Flat draws a flat rectangle on the ground from (x0, z0) to (x1, z1) at
// height y, seen from above and from below.
func Flat(x0, z0, x1, z1, y float32, c rl.Color) {
	a := rl.NewVector3(x0, y, z0)
	b := rl.NewVector3(x1, y, z0)
	cc := rl.NewVector3(x1, y, z1)
	d := rl.NewVector3(x0, y, z1)
	rl.DrawTriangle3D(a, cc, b, c)
	rl.DrawTriangle3D(a, d, cc, c)
	rl.DrawTriangle3D(a, b, cc, c)
	rl.DrawTriangle3D(a, cc, d, c)
}

// Edge is one side of a square that is on the shape's border: a pale
// line inside it and a dark line outside it, as rectangles x0, z0, x1, z1.
type Edge struct {
	Y            float32
	Inner, Outer [4]float32
}

// Edges gives the border of the shape: each side of a square with no
// square of the shape beside it. The dark line runs on past a corner
// that points out, so the edge has no gap there.
func (s *Shape) Edges() []Edge {
	at := func(q [3]float32) [2]int {
		return [2]int{int(math.Round(float64(q[0] / s.Side))), int(math.Round(float64(q[2] / s.Side)))}
	}
	in := make(map[[2]int]bool, len(s.Squares))
	for _, q := range s.Squares {
		in[at(q)] = true
	}
	const w = EdgeWidth
	p := s.Pale
	if !(p > 0) {
		p = w
	}
	var out []Edge
	for _, q := range s.Squares {
		k := at(q)
		x0, z0, x1, z1 := q[0], q[2], q[0]+s.Side, q[2]+s.Side
		// Each side: the way out of the square, then the way along it.
		for _, d := range [4]struct{ out, along [2]int }{
			{[2]int{0, -1}, [2]int{1, 0}}, {[2]int{0, 1}, [2]int{1, 0}},
			{[2]int{-1, 0}, [2]int{0, 1}}, {[2]int{1, 0}, [2]int{0, 1}},
		} {
			if in[[2]int{k[0] + d.out[0], k[1] + d.out[1]}] {
				continue
			}
			// Run on past an end where the border turns away: a corner
			// that points out.
			var lo, hi float32
			if !in[[2]int{k[0] - d.along[0], k[1] - d.along[1]}] {
				lo = w
			}
			if !in[[2]int{k[0] + d.along[0], k[1] + d.along[1]}] {
				hi = w
			}
			e := Edge{Y: q[1]}
			switch d.out {
			case [2]int{0, -1}:
				e.Inner = [4]float32{x0, z0, x1, z0 + p}
				e.Outer = [4]float32{x0 - lo, z0 - w, x1 + hi, z0}
			case [2]int{0, 1}:
				e.Inner = [4]float32{x0, z1 - p, x1, z1}
				e.Outer = [4]float32{x0 - lo, z1, x1 + hi, z1 + w}
			case [2]int{-1, 0}:
				e.Inner = [4]float32{x0, z0, x0 + p, z1}
				e.Outer = [4]float32{x0 - w, z0 - lo, x0, z1 + hi}
			default:
				e.Inner = [4]float32{x1 - p, z0, x1, z1}
				e.Outer = [4]float32{x1, z0 - lo, x1 + w, z1 + hi}
			}
			out = append(out, e)
		}
	}
	return out
}
