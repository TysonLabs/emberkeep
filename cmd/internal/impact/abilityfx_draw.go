package impact

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Drawing the ability effects' motes (#353): embers, motes, sparks and
// flames add their light; sparkles, rings and glyphs are see-through, so
// they keep their pale colour over light ground. None writes the depth,
// so an enemy's telegraph drawn after them shows over them.

// DrawAbilities draws the ability effects. It must be called inside the
// 3D view, after the world and before the enemies' telegraphs.
func (e *Effects) DrawAbilities(lens rl.Camera3D) {
	if len(e.motes) == 0 {
		return
	}
	caps := AbilityCapsOf(quality, reducedMotion)
	looks := make([]MoteLook, 0, len(e.motes))
	for i := range e.motes {
		if l := e.motes[i].look(caps); l.Colour.A > 0 && l.Size > 0 {
			looks = append(looks, l)
		}
	}
	right, up := facingEye(lens)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.SetTexture(rl.GetTextureIdDefault()) // plain colour, whatever was drawn before
	// The see-through ones first, then the light over them.
	beginSeeThrough()
	rl.Begin(rl.Quads)
	for _, l := range looks {
		switch l.Kind {
		case kindSparkle:
			drawStar(l, right, up)
		case kindRingWave:
			drawGroundRing(l)
		case kindGlyph:
			drawGlyph(l)
		}
	}
	rl.End()
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	beginGlow()
	rl.Begin(rl.Quads)
	for _, l := range looks {
		switch l.Kind {
		case kindEmber, kindMote:
			quadFacing(l.Pos, right, up, l.Size, l.Size, l.Colour)
			if l.Kind == kindMote {
				// A softer halo round it.
				halo := l.Colour
				halo.A /= 3
				quadFacing(l.Pos, right, up, l.Size*2, l.Size*2, halo)
			}
		case kindFlame:
			drawTongue(l, lens)
		case kindSpark:
			drawStreak(l, lens.Position)
		}
	}
	rl.End()
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.SetTexture(0)
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

// drawStar adds a sparkle: a small four-pointed star facing the eye,
// turned by its spin.
func drawStar(l MoteLook, right, up [3]float64) {
	c, s := math.Cos(l.Turn), math.Sin(l.Turn)
	r := [3]float64{right[0]*c + up[0]*s, right[1]*c + up[1]*s, right[2]*c + up[2]*s}
	u := [3]float64{up[0]*c - right[0]*s, up[1]*c - right[1]*s, up[2]*c - right[2]*s}
	quadFacing(l.Pos, r, u, l.Size, l.Size/4, l.Colour)
	quadFacing(l.Pos, r, u, l.Size/4, l.Size, l.Colour)
}

// drawTongue adds a flame: a tongue standing up from its place, facing
// the eye about the up way, wide at its foot and narrow at its tip,
// which sways.
func drawTongue(l MoteLook, lens rl.Camera3D) {
	to := [3]float64{float64(lens.Position.X) - l.Pos[0], 0, float64(lens.Position.Z) - l.Pos[2]}
	side := unit(cross([3]float64{0, 1, 0}, to), [3]float64{1, 0, 0})
	w, h := l.Size/2, l.Size*l.Stretch
	foot := l.Pos
	tip := [3]float64{foot[0] + side[0]*l.Sway, foot[1] + h, foot[2] + side[2]*l.Sway}
	neck := [3]float64{foot[0] + side[0]*l.Sway*0.4, foot[1] + h*0.4, foot[2] + side[2]*l.Sway*0.4}
	top := l.Colour
	top.A /= 4
	v := func(p [3]float64, c rl.Color) {
		rl.Color4ub(c.R, c.G, c.B, c.A)
		rl.Vertex3f(float32(p[0]), float32(p[1]), float32(p[2]))
	}
	at := func(p [3]float64, s float64) [3]float64 {
		return [3]float64{p[0] + side[0]*s, p[1], p[2] + side[2]*s}
	}
	// The foot to the neck, then the neck to the tip.
	v(at(foot, -w), l.Colour)
	v(at(foot, w), l.Colour)
	v(at(neck, w*0.8), l.Colour)
	v(at(neck, -w*0.8), l.Colour)
	v(at(neck, -w*0.8), l.Colour)
	v(at(neck, w*0.8), l.Colour)
	v(at(tip, w*0.1), top)
	v(at(tip, -w*0.1), top)
}

// drawStreak adds a spark: a streak along its flight, fading to its tail.
func drawStreak(l MoteLook, eye rl.Vector3) {
	d := unit(l.Vel, [3]float64{0, 1, 0})
	head := l.Pos
	long := l.Size * l.Stretch
	tail := [3]float64{head[0] - d[0]*long, head[1] - d[1]*long, head[2] - d[2]*long}
	to := [3]float64{float64(eye.X) - head[0], float64(eye.Y) - head[1], float64(eye.Z) - head[2]}
	across := unit(cross(d, to), [3]float64{1, 0, 0})
	w := l.Size / 2
	across = [3]float64{across[0] * w, across[1] * w, across[2] * w}
	tc := l.Colour
	tc.A = 0
	v := func(p [3]float64, s float64, c rl.Color) {
		rl.Color4ub(c.R, c.G, c.B, c.A)
		rl.Vertex3f(float32(p[0]+across[0]*s), float32(p[1]+across[1]*s), float32(p[2]+across[2]*s))
	}
	v(head, -1, l.Colour)
	v(tail, -1, tc)
	v(tail, 1, tc)
	v(head, 1, l.Colour)
}

// groundSides is how many pieces a ring on the ground is drawn in.
const groundSides = 32

// drawGroundRing adds a ring_wave: a flat band on the ground, its radius
// the mote's size and its width a share of it.
func drawGroundRing(l MoteLook) {
	out := l.Size
	in := math.Max(0, out*(1-l.Stretch))
	y := float32(l.Pos[1] + float64(decalLift) + 0.02)
	for i := range groundSides {
		a0, a1 := 2*math.Pi*float64(i)/groundSides, 2*math.Pi*float64(i+1)/groundSides
		pt := func(r, a float64) {
			rl.Vertex3f(float32(l.Pos[0]+r*math.Cos(a)), y, float32(l.Pos[2]+r*math.Sin(a)))
		}
		rl.Color4ub(l.Colour.R, l.Colour.G, l.Colour.B, l.Colour.A)
		pt(in, a0)
		pt(out, a0)
		pt(out, a1)
		pt(in, a1)
	}
}

// drawGlyph adds a glyph: a rune on the ground, a turned square outline
// with a smaller square across it.
func drawGlyph(l MoteLook) {
	y := float32(l.Pos[1] + float64(decalLift) + 0.03)
	rl.Color4ub(l.Colour.R, l.Colour.G, l.Colour.B, l.Colour.A)
	for k, r := range []float64{l.Size / 2, l.Size / 3.2} {
		turn := l.Turn + float64(k)*math.Pi/4
		w := l.Size * 0.06
		for i := range 4 {
			a0, a1 := turn+float64(i)*math.Pi/2, turn+float64(i+1)*math.Pi/2
			pt := func(r, a float64) {
				rl.Vertex3f(float32(l.Pos[0]+r*math.Cos(a)), y, float32(l.Pos[2]+r*math.Sin(a)))
			}
			pt(r-w, a0)
			pt(r+w, a0)
			pt(r+w, a1)
			pt(r-w, a1)
		}
	}
}
