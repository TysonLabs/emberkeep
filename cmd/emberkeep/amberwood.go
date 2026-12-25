package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// The Whispering Amberwood as the game draws it (#576, docs/amberwood.md):
// the leaves that fall from its crowns, the mist in its hollows, and the
// glow round its lantern mushrooms and shrines. The dusk under the crowns
// and the haze in the hollows are in the block shader. None of it touches
// the world.

// The wood's look, for Design to tune.
const (
	amberLeafGap   = 6    // one falling leaf in every so many blocks
	amberLeafReach = 60   // blocks from the camera one is drawn within
	amberLeafMost  = 140  // drawn at once
	amberLeafTime  = 13   // seconds a leaf takes to the ground
	amberMistGap   = 4    // one drift of mist in every so many blocks of a hollow
	amberMistReach = 80   // blocks from the camera one is drawn within
	amberMistShare = 0.17 // how much of what is behind a drift it hides
	amberGlowReach = 120
	amberGlowMost  = 60
)

// The colours of the leaves and the lights: golden yellow, honey and pale
// gold, well away from the oranges kept for danger (#FF8A24, #FF5A1F).
var (
	amberLeafTones = [2][3]float64{{236, 178, 74}, {200, 148, 66}}
	amberGlow      = rl.NewColor(255, 232, 150, 255)
)

// previewAmberwood takes the -amberwood flag: the land of a picture or a
// measurement is made with the wood.
func previewAmberwood(dir string, picture bool, join string, players int) error {
	hexes, set, err := previewZone(dir, picture, join, amberwood.ZoneID, amberwood.MaxHexes, func(hexes []hexgrid.Hex, h hexgrid.Hex) bool {
		return worldgen.New(0, players).WithAmberwood(hexes...).Kind(h) == worldgen.Amberwood
	})
	if err != nil {
		return err
	}
	worldgen.PreviewAmberwood(hexes)
	pictureZones = set
	return nil
}

// amberView is what the game keeps to draw the wood. A leaf's size is how
// far it falls, a light's how big its glow is.
type amberView struct {
	of     *amberwood.Plan
	leaves []bogSpot
	mists  []bogSpot
	lights []bogSpot
}

// setAmberwood readies the wood of a land, and tells the block shader where
// it is.
func (s *scene) setAmberwood(l worldgen.Land) {
	p := l.Amberwood()
	if p == nil {
		s.amber = nil
		s.amberCount(0)
		return
	}
	if s.amber != nil && s.amber.of == p {
		return
	}
	g := l.Grid()
	var middles []float32
	for _, h := range p.Hexes {
		if l.Kind(h) == worldgen.Amberwood {
			x, z := g.Centre(h)
			middles = append(middles, float32(x), float32(z))
		}
	}
	rl.SetShaderValueV(s.material.Shader, s.amberLoc[0], middles, rl.ShaderUniformVec2, int32(len(middles)/2))
	rl.SetShaderValue(s.material.Shader, s.amberLoc[2], []float32{float32(p.Base)}, rl.ShaderUniformFloat)
	s.amber = newAmberView(l, p)
	s.amberCount(len(middles) / 2)
}

func (s *scene) amberCount(n int) {
	rl.SetShaderValue(s.material.Shader, s.amberLoc[1], []float32{math.Float32frombits(uint32(n))}, rl.ShaderUniformInt)
}

// newAmberView finds the places of the leaves, the mist and the lights.
func newAmberView(l worldgen.Land, p *amberwood.Plan) *amberView {
	v, g := &amberView{of: p}, l.Grid()
	mine := func(x, z float64) bool { return l.Kind(g.At(x, z)) == worldgen.Amberwood }
	each := func(gap float64, salt uint32, do func(x, z, own float64)) {
		for _, h := range p.Hexes {
			cx, cz := g.Centre(h)
			for a := cx - g.Side; a < cx+g.Side; a += gap {
				for b := cz - g.Side; b < cz+g.Side; b += gap {
					ix, iz := int(a), int(b)
					x, z := a+gap*zoneplan.Hash(ix, iz, salt), b+gap*zoneplan.Hash(ix, iz, salt+1)
					if g.At(x, z) == h && mine(x, z) && p.Inside(x, z) > 6 {
						do(x, z, zoneplan.Hash(ix, iz, salt+2))
					}
				}
			}
		}
	}
	each(amberLeafGap, 71, func(x, z, own float64) {
		c := p.At(x, z)
		ground := c.Ground
		if c.Brook && !c.Bridge {
			ground++
		}
		v.leaves = append(v.leaves, bogSpot{at: [3]float64{x, float64(ground) + 0.05, z}, own: own, size: amberwood.CrownClear + 3*own})
	})
	each(amberMistGap, 74, func(x, z, own float64) {
		if c := p.At(x, z); c.Bridge && c.Bed < p.Base-2 || !c.Bridge && c.Ground < p.Base-2 {
			v.mists = append(v.mists, bogSpot{at: [3]float64{x, float64(p.Base-amberwood.HollowDeep) + 1.9 + 0.8*own, z}, own: own, size: 7 + 3*own})
		}
	})
	light := func(x, y, z, size float64) {
		if mine(x, z) {
			v.lights = append(v.lights, bogSpot{at: [3]float64{x, y, z}, own: zoneplan.Hash(int(x), int(z), 77), size: size})
		}
	}
	for _, a := range p.Lamps {
		light(math.Floor(a.X)+0.5, float64(a.Y)+0.2, math.Floor(a.Z)+0.5, 2.4)
	}
	for i, s := range p.Shrines {
		up, size := 4.5, 5.0 // the great light under its roof
		if i >= len(p.Hexes) {
			up, size = 2.5, 2.6
		}
		light(math.Floor(s.X)+0.5, float64(l.Ground(int(s.X), int(s.Z)))+up, math.Floor(s.Z)+0.5, size)
	}
	return v
}

// leafAt is where a leaf is t seconds in, and how much of it shows: it
// sways down from the crowns, and fades in at the top and out on the ground.
func leafAt(n *bogSpot, t float64) (x, y, z, show float64) {
	down := math.Mod(t/amberLeafTime+n.own*7, 1)
	a := t*0.7 + 40*n.own
	return n.at[0] + 1.1*math.Sin(a), n.at[1] + n.size*(1-down), n.at[2] + 1.1*math.Cos(0.8*a), min(down/0.1, 1) * min((1-down)/0.06, 1)
}

// amberTime also honours Reduced motion when -life off leaves s.life nil.
func (s *scene) amberTime(now, fixed float64) float64 {
	if s.still {
		return 0
	}
	if fixed >= 0 {
		return fixed
	}
	return math.Mod(now, 3600)
}

// amberLeafColour varies brightness with daylight. Applying the sunset
// tint channel by channel turns gold into the orange reserved for danger.
func amberLeafColour(c [3]float64, shade [3]float32) rl.Color {
	light := min(max(float64(shade[1]), 0.42), 1)
	return rl.NewColor(uint8(c[0]*light), uint8(c[1]*light), uint8(c[2]*light), 255)
}

// draw draws the mist, the leaves and the glows. With Reduced motion
// they hold still.
func (v *amberView) draw(s *scene, lens rl.Camera3D, eye [3]float64) {
	if v == nil {
		return
	}
	t := s.amberTime(rl.GetTime(), *lifeAt)
	night, shade := float64(s.day.look.Stars), s.day.tint
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	low := 0.55 // by night the lanterns light it, so that it shows
	fog := rl.NewColor(uint8(222*min(max(float64(shade[0]), low), 1)), uint8(222*min(max(float64(shade[1]), low), 1)), uint8(226*min(max(float64(shade[2]), low), 1)), 255)
	nearest(v.mists, eye)
	for i := range v.mists {
		m := &v.mists[i]
		if m.away > amberMistReach {
			break
		}
		show := min((amberMistReach-m.away)/25, 1) * min(max((m.away-3)/5, 0), 1)
		at := rl.NewVector3(float32(m.at[0]+1.5*math.Sin(t/9+m.own*20)), float32(m.at[1]), float32(m.at[2]+1.5*math.Cos(t/11+m.own*30)))
		rl.DrawBillboardRec(lens, s.puff(), rl.NewRectangle(0, 0, puffSide, puffSide), at, rl.NewVector2(float32(m.size), float32(m.size*0.4)), rl.Fade(fog, float32(amberMistShare*show)))
	}
	rl.DrawRenderBatchActive()
	v.drawLeaves(eye, t, [2]rl.Color{amberLeafColour(amberLeafTones[0], shade), amberLeafColour(amberLeafTones[1], shade)})
	rl.BeginBlendMode(rl.BlendAdditive)
	nearest(v.lights, eye)
	for i := range min(len(v.lights), amberGlowMost) {
		n := &v.lights[i]
		if n.away > amberGlowReach {
			break
		}
		show := min((amberGlowReach-n.away)/30, 1) * min(max((n.away-2)/4, 0), 1)
		wave := 0.90 + 0.10*math.Sin(t*0.9+n.own*40)
		at := rl.NewVector3(float32(n.at[0]), float32(n.at[1]), float32(n.at[2]))
		rl.DrawBillboard(lens, s.glow(), at, float32(n.size*(1+0.7*night)*wave), rl.Fade(amberGlow, float32((0.16+0.26*night)*show)))
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

// drawLeaves draws each leaf as a small square that turns as it falls.
func (v *amberView) drawLeaves(eye [3]float64, t float64, tone [2]rl.Color) {
	nearest(v.leaves, eye)
	rl.DisableBackfaceCulling()
	rl.Begin(rl.Quads)
	for i := range min(len(v.leaves), amberLeafMost) {
		n := &v.leaves[i]
		if n.away > amberLeafReach {
			break
		}
		x, y, z, show := leafAt(n, t)
		show *= min((amberLeafReach-n.away)/15, 1) * min(n.away/3, 1)
		c := rl.Fade(tone[int(n.own*97)%2], float32(show))
		a, b := t*1.3+n.own*60, 0.6*math.Sin(t*1.7+n.own*90)
		const half = 0.15
		ux, uz := half*math.Cos(a), half*math.Sin(a)
		wx, wy, wz := -half*math.Sin(a)*math.Cos(b), half*math.Sin(b), half*math.Cos(a)*math.Cos(b)
		rl.Color4ub(c.R, c.G, c.B, c.A)
		for _, k := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			rl.Vertex3f(float32(x+k[0]*ux+k[1]*wx), float32(y+k[1]*wy), float32(z+k[0]*uz+k[1]*wz))
		}
	}
	rl.End()
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
}
