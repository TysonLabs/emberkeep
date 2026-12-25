package impact

import (
	"cmp"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// lootFoot is where a beam's light is strongest, over the ground, and
// lootBadgeUp where its badge hangs.
const (
	lootFoot    = 0.03
	lootBadgeUp = 1.35
	lootBadge   = 0.24 // its size, from its middle to a corner
)

// lootOutline is round a badge, so that it reads on a bright sky.
var lootOutline = rl.NewColor(0x16, 0x18, 0x20, 0xFF)

// DrawLoot draws the lights of the loot on the ground. It must be called
// inside the 3D view, after everything solid and before any telegraph,
// which shows over it. It writes no depth, and what is in front hides it.
//
// The beam and the badge say how rare a piece is, so every effects quality
// draws them; the added glow, the sparkles and the motes go with the
// quality. The beam is drawn see-through, not as added light, which turns
// gold to lime over grass and shows nothing against a bright sky.
func DrawLoot(lens rl.Camera3D, f *Frames, lights []LootLight) {
	lights = lootShown(lens, lights)
	if len(lights) == 0 || f == nil || f.glow.ID == 0 {
		return
	}
	caps, still := AbilityCapsOf(quality, reducedMotion), reducedMotion
	right, up := facingEye(lens)
	flat := right // beams stand upright: across the view and straight up
	high := [3]float64{0, 1, 0}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	beginSeeThrough()
	batch(f.glow.ID, func() {
		for _, l := range lights {
			grown := l.grown(still)
			if grown <= 0 {
				continue
			}
			set, c := tunedLoot.of(l.Rarity), LootColour(l.Rarity)
			w, h := set.BeamWideBlocks, set.BeamBlocks*grown
			// The pool of light on the ground.
			pool := l.At
			pool[1] += lootFoot
			quadUV(pool, [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, 3*w, 3*w, withShare(c, 0.75*set.StrengthShare*grown), 0, 0, 1, 1)
			beam(l.At, flat, high, 1.7*w, h, withShare(c, set.StrengthShare))
			beam(l.At, flat, high, 0.5*w, h*0.96, withShare(lootHeart(c), set.StrengthShare))
		}
		// The badges' shapes are filled with the middle of the glow's
		// picture, which is all light.
		for _, l := range lights {
			if grown := l.grown(still); grown > 0 {
				at := l.At
				at[1] += lootBadgeUp
				c := LootColour(l.Rarity)
				badge(l, at, right, up, lootBadge*1.3, withShare(lootOutline, grown))
				badge(l, at, right, up, lootBadge, withShare(c, grown))
			}
		}
	})
	batch(f.sprites.ID, func() {
		u0, v0, u1, v1 := spriteUV(SpriteStar, 0)
		for _, l := range lights {
			c := lootHeart(LootColour(l.Rarity))
			for _, m := range append(l.sparkles(caps, still), l.pop(caps, still)...) {
				quadUV(m.at, right, up, m.size, m.size, withShare(c, m.alpha), u0, v0, u1, v1)
			}
		}
	})
	rl.EndBlendMode()
	if caps.Glow {
		beginGlow()
		batch(f.glow.ID, func() {
			for _, l := range lights {
				set := tunedLoot.of(l.Rarity)
				at := l.At
				at[1] += 0.5
				quadUV(at, right, up, 3.2*set.BeamWideBlocks, 3.2*set.BeamWideBlocks, withShare(LootColour(l.Rarity), set.GlowShare*l.grown(still)), 0, 0, 1, 1)
			}
		})
		rl.EndBlendMode()
	}
	rl.SetTexture(0)
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

// beam adds an upright beam: soft at its sides, as the middle row of the
// glow's picture is, and thinner in light the higher it goes.
func beam(foot, right, up [3]float64, w, h float64, c rl.Color) {
	const steps = 5
	point := func(side, k float64) [3]float64 {
		return [3]float64{foot[0] + right[0]*w/2*side, foot[1] + lootFoot + up[1]*h*k, foot[2] + right[2]*w/2*side}
	}
	for i := range steps {
		lo, hi := float64(i)/steps, float64(i+1)/steps
		a, b := withShare(c, float64(c.A)/255*beamLight(lo)), withShare(c, float64(c.A)/255*beamLight(hi))
		vertex(point(-1, lo), a, 0, 0.5)
		vertex(point(1, lo), a, 1, 0.5)
		vertex(point(1, hi), b, 1, 0.5)
		vertex(point(-1, hi), b, 0, 0.5)
	}
}

// beamLight is how solid a beam is at a share of its height.
func beamLight(k float64) float64 { return 1 - k*k }

// badge adds a rarity's shape facing the eye, as quads from its middle.
func badge(l LootLight, at, right, up [3]float64, size float64, c rl.Color) {
	ps := LootBadge(l.Rarity)
	place := func(p [2]float64) [3]float64 {
		return [3]float64{at[0] + size*(right[0]*p[0]+up[0]*p[1]), at[1] + size*(right[1]*p[0]+up[1]*p[1]), at[2] + size*(right[2]*p[0]+up[2]*p[1])}
	}
	for i := range ps {
		a, b := place(ps[i]), place(ps[(i+1)%len(ps)])
		vertex(at, c, 0.5, 0.5)
		vertex(a, c, 0.5, 0.5)
		vertex(b, c, 0.5, 0.5)
		vertex(at, c, 0.5, 0.5)
	}
}

// withShare gives a colour with a share of its light.
func withShare(c rl.Color, k float64) rl.Color {
	c.A = uint8(math.Round(255 * math.Max(0, math.Min(1, k))))
	return c
}

// lootShown gives the lights to draw, the farthest first, so that a near
// beam is over a far one: those not behind the eye, and of too many the
// nearest MostLoot.
func lootShown(lens rl.Camera3D, lights []LootLight) []LootLight {
	eye := [3]float64{float64(lens.Position.X), float64(lens.Position.Y), float64(lens.Position.Z)}
	ahead := unit([3]float64{float64(lens.Target.X) - eye[0], float64(lens.Target.Y) - eye[1], float64(lens.Target.Z) - eye[2]}, [3]float64{1, 0, 0})
	far := func(l LootLight) float64 {
		x, y, z := l.At[0]-eye[0], l.At[1]-eye[1], l.At[2]-eye[2]
		return x*x + y*y + z*z
	}
	var out []LootLight
	for _, l := range lights {
		front := (l.At[0]-eye[0])*ahead[0] + (l.At[1]-eye[1])*ahead[1] + (l.At[2]-eye[2])*ahead[2]
		if front > -tunedLoot.of(l.Rarity).BeamBlocks {
			out = append(out, l)
		}
	}
	slices.SortFunc(out, func(a, b LootLight) int {
		return cmp.Or(cmp.Compare(far(b), far(a)), slices.Compare(a.At[:], b.At[:]))
	})
	return out[max(0, len(out)-MostLoot):]
}
