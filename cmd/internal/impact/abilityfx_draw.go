package impact

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/footing"
)

// Drawing the ability effects (#353, #354): the decals under the areas,
// then the soft halos, then the see-through sprites (sparkles, rings on
// the ground, glyphs), then the sprites and streaks that add their
// light (embers, motes, flames, sparks), then the ribbons. Each group is
// one batch of quads on one picture: the sprite sheet (pixel art, drawn
// sharp) or the glow picture (drawn smooth). None writes the depth, so an
// enemy's telegraph drawn after them shows over them. Every colour comes
// from abilities.json.

// DrawAbilities draws the ability effects. It must be called inside the
// 3D view, after the world and before the enemies' telegraphs. With no
// frames (or frames not loaded) the pictures are plain squares.
func (e *Effects) DrawAbilities(lens rl.Camera3D, f *Frames) {
	decals := e.Decals()
	if len(e.motes) == 0 && len(e.ribbons) == 0 && len(decals) == 0 {
		return
	}
	sprites, soft := rl.GetTextureIdDefault(), rl.GetTextureIdDefault()
	if f != nil && f.sprites.ID != 0 {
		sprites, soft = f.sprites.ID, f.glow.ID
	}
	caps := AbilityCapsOf(quality, reducedMotion)
	looks := make([]MoteLook, 0, len(e.motes))
	for i := range e.motes {
		if l := e.motes[i].look(caps); l.Colour.A > 0 && l.Size > 0 {
			if c := e.motes[i].clear; c > 0 {
				l = towardsEye(l, lens.Position, c)
			}
			looks = append(looks, l)
		}
	}
	ribbons := e.Ribbons()
	right, up := facingEye(lens)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	defer func() {
		rl.DrawRenderBatchActive()
		rl.SetTexture(0)
		rl.EnableBackfaceCulling()
		rl.EnableDepthMask()
	}()

	// The decals under the areas, see-through, lying on the ground.
	if len(decals) > 0 {
		beginSeeThrough()
		batch(sprites, func() {
			for _, d := range decals {
				e.drawDecal(d)
			}
		})
		rl.EndBlendMode()
	}
	beginGlow()
	// The halos, soft and wide, under what they are round.
	if caps.Glow {
		batch(soft, func() {
			for _, l := range looks {
				if l.Kind == kindPool {
					e.quadOn(l.Pos, areaDecalLift, [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, l.Size, l.Colour, 0, 0, 1, 1)
				}
			}
			for _, l := range looks {
				if l.Glow > 0 {
					halo := l.Colour
					halo.A = uint8(float64(halo.A) * l.Halo)
					at := l.Pos
					if l.Kind == kindFlame {
						at[1] += l.Size * l.Stretch / 2 // round the tongue's middle
					}
					quadUV(at, right, up, l.Size*l.Glow, l.Size*l.Glow, halo, 0, 0, 1, 1)
				}
			}
			for _, r := range ribbons {
				if r.Glow > 0 {
					drawRibbon(r, lens.Position, r.Glow, r.Halo)
				}
			}
		})
	}
	rl.EndBlendMode()
	// The see-through ones, which keep their pale colour over light
	// ground.
	beginSeeThrough()
	batch(sprites, func() {
		for _, l := range looks {
			switch l.Kind {
			case kindSparkle:
				turned(l, right, up)
			case kindRingWave, kindGlyph:
				e.flatSprite(l)
			}
		}
	})
	rl.EndBlendMode()
	// The rest, see-through too, so cream and gold stay cream and gold
	// over green grass (#355): added light turned them lime. Only the
	// halos under them add light.
	beginSeeThrough()
	batch(sprites, func() {
		for _, l := range looks {
			switch l.Kind {
			case kindEmber, kindMote:
				u0, v0, u1, v1 := spriteUV(l.Sprite, l.Frame)
				quadUV(l.Pos, right, up, l.Size, l.Size, l.Colour, u0, v0, u1, v1)
			case kindFlame:
				drawTongue(l, lens)
			}
		}
	})
	batch(soft, func() {
		for _, l := range looks {
			if l.Kind == kindSpark {
				drawStreak(l, lens.Position)
			}
		}
		for _, r := range ribbons {
			drawRibbon(r, lens.Position, 1, 1)
		}
	})
	rl.EndBlendMode()
}

// batch draws quads on one picture.
func batch(texture uint32, quads func()) {
	rl.SetTexture(texture)
	rl.Begin(rl.Quads)
	quads()
	rl.End()
	rl.DrawRenderBatchActive()
}

// vertex adds one corner of a quad: its picture's place and colour.
func vertex(p [3]float64, c rl.Color, u, v float32) {
	rl.Color4ub(c.R, c.G, c.B, c.A)
	rl.TexCoord2f(u, v)
	rl.Vertex3f(float32(p[0]), float32(p[1]), float32(p[2]))
}

// quadUV adds a quad about a middle, w wide along right and h high along
// up, showing a part of a picture.
func quadUV(at, right, up [3]float64, w, h float64, c rl.Color, u0, v0, u1, v1 float32) {
	corner := func(sx, sy float64) [3]float64 {
		return [3]float64{at[0] + right[0]*w/2*sx + up[0]*h/2*sy, at[1] + right[1]*w/2*sx + up[1]*h/2*sy, at[2] + right[2]*w/2*sx + up[2]*h/2*sy}
	}
	vertex(corner(-1, -1), c, u0, v1)
	vertex(corner(1, -1), c, u1, v1)
	vertex(corner(1, 1), c, u1, v0)
	vertex(corner(-1, 1), c, u0, v0)
}

// turned adds a sparkle facing the eye, turned by its spin.
func turned(l MoteLook, right, up [3]float64) {
	c, s := math.Cos(l.Turn), math.Sin(l.Turn)
	r := [3]float64{right[0]*c + up[0]*s, right[1]*c + up[1]*s, right[2]*c + up[2]*s}
	u := [3]float64{up[0]*c - right[0]*s, up[1]*c - right[1]*s, up[2]*c - right[2]*s}
	u0, v0, u1, v1 := spriteUV(l.Sprite, l.Frame)
	quadUV(l.Pos, r, u, l.Size, l.Size, l.Colour, u0, v0, u1, v1)
}

// flatSprite adds a ring_wave or a glyph: its picture lying flat on the
// ground, as wide as twice its size, turned by its spin.
func (e *Effects) flatSprite(l MoteLook) {
	c, s := math.Cos(l.Turn), math.Sin(l.Turn)
	u0, v0, u1, v1 := spriteUV(l.Sprite, l.Frame)
	e.quadOn(l.Pos, float64(decalLift)+0.02, [3]float64{c, 0, s}, [3]float64{-s, 0, c}, l.Size, l.Colour, u0, v0, u1, v1)
}

// quadOn adds a picture that lies on the ground about a middle, lift above
// it, r to each side along right and up. It follows the ground's slopes and
// steps (#506).
func (e *Effects) quadOn(at [3]float64, lift float64, right, up [3]float64, r float64, c rl.Color, u0, v0, u1, v1 float32) {
	on := e.ground(at, 1.5*r)
	if on == nil {
		at[1] += lift
		quadUV(at, right, up, 2*r, 2*r, c, u0, v0, u1, v1)
		return
	}
	if h, ok := on.Column(int(math.Floor(at[0])), int(math.Floor(at[2]))); ok && at[1] > h {
		lift += at[1] - h // one that hangs over the ground
	}
	corner := func(a, b float64) footing.Point {
		return footing.Point{at[0] + r*(a*right[0]+b*up[0]), at[2] + r*(a*right[2]+b*up[2])}
	}
	put := func(p [3]float64) {
		dx, dz := (p[0]-at[0])/r, (p[2]-at[2])/r
		u, v := (dx*right[0]+dz*right[2]+1)/2, (dx*up[0]+dz*up[2]+1)/2
		vertex(p, c, u0+(u1-u0)*float32(u), v1+(v0-v1)*float32(v))
	}
	on.Cut([]footing.Point{corner(-1, -1), corner(1, -1), corner(1, 1), corner(-1, 1)}, lift, func(o [][3]float64) {
		for i := 1; i+1 < len(o); i += 2 { // two triangles are a quad
			put(o[0])
			put(o[i])
			put(o[i+1])
			put(o[min(i+2, len(o)-1)])
		}
	})
}

// drawTongue adds a flame: its picture standing up from its place,
// facing the eye about the up way, its tip leaning with its sway.
func drawTongue(l MoteLook, lens rl.Camera3D) {
	to := [3]float64{float64(lens.Position.X) - l.Pos[0], 0, float64(lens.Position.Z) - l.Pos[2]}
	side := unit(cross([3]float64{0, 1, 0}, to), [3]float64{1, 0, 0})
	w, h := l.Size, l.Size*l.Stretch
	foot := l.Pos
	at := func(lift, across float64) [3]float64 {
		lean := l.Sway * lift / h * lift / h
		return [3]float64{foot[0] + side[0]*(across+lean), foot[1] + lift, foot[2] + side[2]*(across+lean)}
	}
	u0, v0, u1, v1 := spriteUV(l.Sprite, l.Frame)
	vertex(at(0, -w/2), l.Colour, u0, v1)
	vertex(at(0, w/2), l.Colour, u1, v1)
	vertex(at(h, w/2), l.Colour, u1, v0)
	vertex(at(h, -w/2), l.Colour, u0, v0)
}

// drawStreak adds a spark: a soft streak along its flight, fading to
// nothing at its tail. Across it, the glow picture's middle row gives it
// soft edges.
func drawStreak(l MoteLook, eye rl.Vector3) {
	d := unit(l.Vel, [3]float64{0, 1, 0})
	head := l.Pos
	long := l.Size * l.Stretch
	tail := [3]float64{head[0] - d[0]*long, head[1] - d[1]*long, head[2] - d[2]*long}
	to := [3]float64{float64(eye.X) - head[0], float64(eye.Y) - head[1], float64(eye.Z) - head[2]}
	across := unit(cross(d, to), [3]float64{1, 0, 0})
	w := l.Size // the glow picture is solid over its middle half
	off := func(p [3]float64, s float64) [3]float64 {
		return [3]float64{p[0] + across[0]*w*s, p[1] + across[1]*w*s, p[2] + across[2]*w*s}
	}
	tc := l.Colour
	tc.A = 0
	vertex(off(head, -1), l.Colour, 0, 0.5)
	vertex(off(tail, -1), tc, 0, 0.5)
	vertex(off(tail, 1), tc, 1, 0.5)
	vertex(off(head, 1), l.Colour, 1, 0.5)
}

// drawRibbon adds a ribbon: a band through its points that faces the
// eye, each point as wide and as opaque as the ribbon is there, soft at
// its edges. wide and share draw its halo: wider and fainter.
func drawRibbon(r Ribbon, eye rl.Vector3, wide, share float64) {
	ps := r.Points
	if len(ps) < 2 {
		return
	}
	edge := func(i int) (a, b [3]float64, c rl.Color) {
		prev, next := ps[max(0, i-1)].Pos, ps[min(len(ps)-1, i+1)].Pos
		t := [3]float64{next[0] - prev[0], next[1] - prev[1], next[2] - prev[2]}
		p := ps[i].Pos
		to := [3]float64{float64(eye.X) - p[0], float64(eye.Y) - p[1], float64(eye.Z) - p[2]}
		across := unit(cross(t, to), [3]float64{0, 1, 0})
		w := ps[i].Width * wide
		a = [3]float64{p[0] - across[0]*w, p[1] - across[1]*w, p[2] - across[2]*w}
		b = [3]float64{p[0] + across[0]*w, p[1] + across[1]*w, p[2] + across[2]*w}
		k := ps[i].Colour
		c = rl.NewColor(k[0], k[1], k[2], uint8(float64(k[3])*share))
		return a, b, c
	}
	a0, b0, c0 := edge(0)
	for i := 1; i < len(ps); i++ {
		a1, b1, c1 := edge(i)
		vertex(a0, c0, 0, 0.5)
		vertex(a1, c1, 0, 0.5)
		vertex(b1, c1, 1, 0.5)
		vertex(b0, c0, 1, 0.5)
		a0, b0, c0 = a1, b1, c1
	}
}

// areaDecalLift is how far above the ground a decal lies, in blocks:
// just over the ability's own circle, which the game draws 0.06 up and
// which writes the depth.
const areaDecalLift = 0.075

// decalCell is the side of the squares a decal is laid in, in blocks:
// each lies on the ground under its middle, so a decal over carved ground
// follows the crater down.
const decalCell = 0.5

// drawDecal adds a decal: its picture flat on the ground, laid in small
// squares that each lie on the ground under them.
func (e *Effects) drawDecal(d DecalLook) {
	if d.Radius <= 0 {
		return
	}
	u0, v0, u1, v1 := spriteUV(d.Sprite, 0)
	c, s := math.Cos(d.Turn), math.Sin(d.Turn)
	lift := areaDecalLift
	// The picture's place of a point on the ground: turned with the decal.
	uv := func(x, z float64) (float32, float32) {
		dx, dz := (x-d.At[0])/d.Radius, (z-d.At[2])/d.Radius
		rx, rz := dx*c+dz*s, -dx*s+dz*c
		return u0 + (u1-u0)*float32((rx+1)/2), v0 + (v1-v0)*float32((rz+1)/2)
	}
	r := d.Radius
	if on := e.ground(d.At, r); on != nil {
		x0, z0, x1, z1 := d.At[0]-r, d.At[2]-r, d.At[0]+r, d.At[2]+r
		on.Cut([]footing.Point{{x0, z0}, {x1, z0}, {x1, z1}, {x0, z1}}, lift, func(o [][3]float64) {
			for i := 1; i+1 < len(o); i += 2 {
				for _, p := range [4][3]float64{o[0], o[i], o[i+1], o[min(i+2, len(o)-1)]} {
					u, v := uv(p[0], p[2])
					vertex(p, d.Colour, u, v)
				}
			}
		})
		return
	}
	n := int(math.Ceil(2 * r / decalCell))
	for i := range n {
		for j := range n {
			x0, z0 := d.At[0]-r+float64(i)*decalCell, d.At[2]-r+float64(j)*decalCell
			x1, z1 := math.Min(x0+decalCell, d.At[0]+r), math.Min(z0+decalCell, d.At[2]+r)
			mx, mz := (x0+x1)/2, (z0+z1)/2
			if math.Hypot(mx-d.At[0], mz-d.At[2]) > r+decalCell {
				continue // a corner outside the circle: nothing of it shows
			}
			y := d.At[1]
			if e.Surface != nil {
				y, _ = e.Surface(mx, d.At[1], mz)
			}
			y += lift
			for _, p := range [4][2]float64{{x0, z0}, {x0, z1}, {x1, z1}, {x1, z0}} {
				u, v := uv(p[0], p[1])
				vertex([3]float64{p[0], y, p[1]}, d.Colour, u, v)
			}
		}
	}
}
