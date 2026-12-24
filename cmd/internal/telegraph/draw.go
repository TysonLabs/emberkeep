package telegraph

import (
	"math"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/footing"
)

// The colours and opacities of an enemy telegraph, from the design (issue
// #163). Player and ally shapes stay gold with a solid edge
// (cmd/internal/impact).
var (
	Ember = rl.NewColor(0xFF, 0x8A, 0x24, 255) // wash, fill, ember line, spikes
	Hot   = rl.NewColor(0xFF, 0x5A, 0x1F, 255) // the flash: fill, ember line, spikes
	Pale  = rl.NewColor(0xFF, 0xF4, 0xDC, 255) // the pale line and a circle's leading edge
	Dark  = rl.NewColor(0x14, 0x11, 0x0F, 255) // the dark outer line
)

const (
	washShare      = 0.18
	washFlashShare = 0.32
	// The wash's stripes: the enemy's mark, stronger than the wash and
	// fainter than the fill, so the fill still reads over them.
	stripeShare      = 0.30
	stripeFlashShare = 0.42
	fillShare        = 0.47
	fillFlashShare   = 0.75
	leadShare        = 0.86
	edgeShare        = 0.95 // the ember and pale lines, and the spikes
	darkShare        = 0.92
)

// How high above the ground a telegraph is drawn, in blocks: over the
// marks, the ground flash and a gold shape's fill (cmd/internal/impact).
const (
	FillLift = 0.045
	EdgeLift = 0.055
)

// blend is how a pass mixes what it draws with what is there, as OpenGL
// factors and equations: one for red, green and blue, one for opacity.
type blend struct {
	srcRGB, dstRGB, srcA, dstA, eqRGB, eqA int32
}

// OpenGL's numbers for the factors and equations, as rlgl.h has them.
const (
	glZero             = 0
	glOne              = 1
	glSrcAlpha         = 0x0302
	glOneMinusSrcAlpha = 0x0303
	glDstAlpha         = 0x0304
	glOneMinusDstAlpha = 0x0305
	glAdd              = 0x8006
	glMax              = 0x8008
)

// The passes. Together they give "highest opacity wins" where shapes
// overlap, with no shader, using the opacity the frame keeps beside each
// pixel's colour:
//
//   - clear sets that opacity to 0 under every shape, and leaves the
//     colour.
//   - most keeps the highest opacity drawn at each pixel (OpenGL's MAX
//     equation), and leaves the colour.
//   - once lays the colour over the ground at the opacity kept, then sets
//     it to 0, so a second shape at the same pixel changes nothing. The
//     first shape drawn at a pixel gives its colour: a flashing one is
//     drawn first.
//   - over is ordinary see-through drawing, for the edges.
//   - restore makes the frame's opacity whole again where the shapes were.
var (
	clear   = blend{glZero, glOne, glZero, glZero, glAdd, glAdd}
	most    = blend{glZero, glOne, glOne, glOne, glAdd, glMax}
	once    = blend{glDstAlpha, glOneMinusDstAlpha, glZero, glZero, glAdd, glAdd}
	over    = blend{glSrcAlpha, glOneMinusSrcAlpha, glSrcAlpha, glOneMinusSrcAlpha, glAdd, glAdd}
	restore = blend{glZero, glOne, glOne, glZero, glAdd, glAdd}
)

// tri is a triangle on the ground.
type tri struct {
	p [3][3]float32
	c rl.Color
}

// pass is triangles drawn with one way of blending.
type pass struct {
	name string
	how  blend
	tris []tri
}

// shown is a telegraph with its look at a moment.
type shown struct {
	t    *Telegraph
	look Look
}

// fillColour gives the colour and opacity of the growing fill.
func (s shown) fillColour() rl.Color {
	return mix(Ember, Hot, s.look.Flash, lerp(fillShare, fillFlashShare, s.look.Flash)*s.look.Fade)
}

// plan works out every pass that draws the telegraphs at a time, in order:
// the washes, then the fills, then the leading edges, then every edge and
// spike, so that all outlines are on top of all fills.
func plan(ts []Telegraph, now float64) []pass {
	var on []shown
	for i := range ts {
		if l := ts[i].Look(now); l.Shown {
			on = append(on, shown{&ts[i], l})
		}
	}
	if len(on) == 0 {
		return nil
	}
	// The colour of an overlap comes from the shape drawn first there: a
	// flashing one, then the most opaque.
	sort.SliceStable(on, func(i, j int) bool {
		if on[i].look.Flash != on[j].look.Flash {
			return on[i].look.Flash > on[j].look.Flash
		}
		return on[i].fillColour().A > on[j].fillColour().A
	})
	var (
		areas, washes, fills, leads, edges, whole []tri
	)
	for _, s := range on {
		t, l := s.t, s.look
		g := &laid{on: t.On, y: t.At[1]}
		wash := mix(Ember, Ember, 0, lerp(washShare, washFlashShare, l.Flash)*l.Fade)
		stripe := mix(Ember, Ember, 0, lerp(stripeShare, stripeFlashShare, l.Flash)*l.Fade)
		for _, o := range t.pieces(0) {
			areas = g.fan(areas, o, FillLift, rl.Blank)
			washes = g.fan(washes, o, FillLift, wash)
			for _, st := range stripes(o) {
				washes = g.fan(washes, st, FillLift, stripe)
			}
		}
		if l.Fill > 0 {
			for _, o := range t.fill(l.Fill) {
				fills = g.fan(fills, o, FillLift, s.fillColour())
			}
		}
		if in, out, ps, ok := t.lead(l.Fill); ok {
			c := mix(Pale, Pale, 0, leadShare*l.Fade)
			leads = g.band(leads, in, out, FillLift, c)
			for _, o := range ps {
				leads = g.fan(leads, o, FillLift, c)
			}
		}
		pale := lerp(PaleWidth, PaleFlash, l.Flash)
		line := mix(Ember, Hot, l.Flash, edgeShare*l.Fade)
		for _, e := range t.loops() {
			edges = g.band(edges, e.moved(EmberOut+pale), e.moved(EmberOut+pale+DarkWidth), EdgeLift, mix(Dark, Dark, 0, darkShare*l.Fade))
			edges = g.band(edges, e.moved(EmberOut), e.moved(EmberOut+pale), EdgeLift, mix(Pale, Pale, 0, edgeShare*l.Fade))
			edges = g.band(edges, e.moved(-EmberIn), e.moved(EmberOut), EdgeLift, line)
		}
		for _, k := range t.spikes() {
			c := k.corners()
			edges = g.fan(edges, c[:], EdgeLift, line)
		}
		for _, o := range t.pieces(EmberOut + pale + DarkWidth) {
			whole = g.fan(whole, o, EdgeLift, rl.White)
		}
	}
	return []pass{
		{"clear", clear, areas},
		{"wash most", most, washes},
		{"wash once", once, washes},
		{"fill most", most, fills},
		{"fill once", once, fills},
		{"leads", over, leads},
		{"edges", over, edges},
		{"restore", restore, whole},
	}
}

// Draw draws the telegraphs at a time. It must be called inside the 3D
// view, after the ground, its marks and what a hit throws up, so that
// they lie over the marks and under the pieces. It tests against the
// depth that is there but writes none, so a body drawn before it, or after
// it, stays in front of it. It leaves the blending as it found it: the
// usual see-through blending.
//
// The frame drawn into must keep an opacity beside each colour: the
// window's frame and a render texture both do.
func Draw(ts []Telegraph, now float64) {
	passes := plan(ts, now)
	if len(passes) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling() // seen from above and from below
	for _, p := range passes {
		if len(p.tris) == 0 {
			continue
		}
		b := p.how
		rl.SetBlendFactorsSeparate(b.srcRGB, b.dstRGB, b.srcA, b.dstA, b.eqRGB, b.eqA)
		rl.BeginBlendMode(rl.BlendCustomSeparate)
		for _, t := range p.tris {
			rl.DrawTriangle3D(rl.Vector3{X: t.p[0][0], Y: t.p[0][1], Z: t.p[0][2]},
				rl.Vector3{X: t.p[1][0], Y: t.p[1][1], Z: t.p[1][2]}, rl.Vector3{X: t.p[2][0], Y: t.p[2][1], Z: t.p[2][2]}, t.c)
		}
		rl.EndBlendMode()
	}
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

// laid puts flat shapes on the ground of one telegraph.
type laid struct {
	on   *footing.Patch // the ground, or nil for flat ground at y
	y    float32
	quad [4]pt
}

// fan adds a convex outline as triangles, lift above the ground.
func (g *laid) fan(to []tri, o []pt, lift float32, c rl.Color) []tri {
	if g.on == nil {
		at := func(p pt) [3]float32 { return [3]float32{float32(p[0]), g.y + lift, float32(p[1])} }
		for i := 1; i+1 < len(o); i++ {
			to = append(to, tri{p: [3][3]float32{at(o[0]), at(o[i]), at(o[i+1])}, c: c})
		}
		return to
	}
	at := func(p [3]float64) [3]float32 { return [3]float32{float32(p[0]), float32(p[1]), float32(p[2])} }
	g.on.Cut(o, float64(lift), func(piece [][3]float64) {
		for i := 1; i+1 < len(piece); i++ {
			to = append(to, tri{p: [3][3]float32{at(piece[0]), at(piece[i]), at(piece[i+1])}, c: c})
		}
	})
	return to
}

// band adds the strip between two outlines with the same number of
// corners as triangles.
func (g *laid) band(to []tri, in, out []pt, lift float32, c rl.Color) []tri {
	n := len(in)
	for i := 0; i < n && n == len(out); i++ {
		j := (i + 1) % n
		g.quad = [4]pt{in[i], in[j], out[j], out[i]}
		to = g.fan(to, g.quad[:], lift, c)
	}
	return to
}

// mix gives a colour share of the way from a to b, at an opacity.
func mix(a, b rl.Color, share, opacity float64) rl.Color {
	ch := func(x, y uint8) uint8 { return uint8(math.Round(lerp(float64(x), float64(y), share))) }
	return rl.NewColor(ch(a.R, b.R), ch(a.G, b.G), ch(a.B, b.B), uint8(math.Round(255*clamp(opacity, 0, 1))))
}
