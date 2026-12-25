package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// The Mossy Meadowlands as the game draws them (#570, docs/meadow.md): the
// golden sunbeams in the old conservatory, the pollen that drifts by day,
// and the fireflies of the night. The moonlight on the ground is in the
// block shader. None of it touches the world.

// The meadow's look, for Design to tune.
const (
	meadowMoteGap    = 7   // one mote of pollen, or firefly, in every so many blocks
	meadowMoteReach  = 60  // blocks from the camera one is drawn within
	meadowMoteMost   = 110 // drawn at once
	meadowBeams      = 6   // sunbeams under the great dome; half as many under a small one
	meadowBeamReach  = 130 // blocks from the camera a beam is drawn within
	meadowBeamBright = 0.42
)

// previewMeadow takes the -meadow flag: the land of a picture or a
// measurement is made with a meadow, and with the players' hexagons dressed.
func previewMeadow(dir string, picture bool, join string, players int) error {
	hexes, set, err := previewZone(dir, picture, join, meadow.ZoneID, meadow.MaxHexes, func(hexes []hexgrid.Hex, h hexgrid.Hex) bool {
		return worldgen.New(0, players).WithMeadow(hexes...).Kind(h) == worldgen.Meadow
	})
	if err != nil {
		return err
	}
	worldgen.PreviewMeadow(hexes)
	worldgen.PreviewHomes(true)
	pictureZones = set
	return nil
}

// meadowBeam is one sunbeam: where it meets the floor, and how wide it is.
type meadowBeam struct {
	foot      [3]float64
	wide, top float64
	own       float64
}

// meadowView is what the game keeps to draw the meadow.
type meadowView struct {
	of    *meadow.Plan
	motes []bogSpot
	beams []meadowBeam
}

// setMeadow readies the meadow of a land, and tells the block shader where
// it is.
func (s *scene) setMeadow(l worldgen.Land) {
	p := l.Meadow()
	if p == nil {
		s.meadow = nil
		s.meadowCount(0)
		return
	}
	if s.meadow != nil && s.meadow.of == p {
		return
	}
	g := l.Grid()
	var middles []float32
	for _, h := range p.Hexes {
		if l.Kind(h) == worldgen.Meadow {
			x, z := g.Centre(h)
			middles = append(middles, float32(x), float32(z))
		}
	}
	rl.SetShaderValueV(s.material.Shader, s.meadowLoc[0], middles, rl.ShaderUniformVec2, int32(len(middles)/2))
	s.meadow = newMeadowView(l, p)
	s.meadowCount(len(middles) / 2)
}

func (s *scene) meadowCount(n int) {
	rl.SetShaderValue(s.material.Shader, s.meadowLoc[1], []float32{math.Float32frombits(uint32(n))}, rl.ShaderUniformInt)
}

// newMeadowView finds the places of the motes and the sunbeams.
func newMeadowView(l worldgen.Land, p *meadow.Plan) *meadowView {
	v, g := &meadowView{of: p}, l.Grid()
	for _, h := range p.Hexes {
		if l.Kind(h) != worldgen.Meadow {
			continue
		}
		cx, cz := g.Centre(h)
		for x := int(cx - g.Side); x < int(cx+g.Side); x += meadowMoteGap {
			for z := int(cz - g.Side); z < int(cz+g.Side); z += meadowMoteGap {
				fx, fz := float64(x)+meadowMoteGap*zoneplan.Hash(x, z, 7), float64(z)+meadowMoteGap*zoneplan.Hash(x, z, 8)
				if g.At(fx, fz) != h || p.Inside(fx, fz) < 6 {
					continue
				}
				own := zoneplan.Hash(x, z, 9)
				v.motes = append(v.motes, bogSpot{at: [3]float64{fx, float64(p.At(fx, fz).Ground) + 1.2 + 4*own, fz}, own: own, size: 0.07 + 0.06*zoneplan.Hash(x, z, 10)})
			}
		}
	}
	glass := func(x, z, r float64, n int) {
		for i := range n {
			own := zoneplan.Hash(int(x)+i, int(z), 11)
			a, out := 2*math.Pi*(float64(i)+0.6*own)/float64(n), r*(0.18+0.42*zoneplan.Hash(int(x), int(z)+i, 12))
			v.beams = append(v.beams, meadowBeam{foot: [3]float64{x + out*math.Cos(a), float64(p.Base) + 0.05, z + out*math.Sin(a)}, wide: r * (0.10 + 0.09*own), top: r * 0.85, own: own})
		}
	}
	for _, s := range p.Sites {
		if s.Role == meadow.Conservatory {
			glass(s.X, s.Z, meadow.DomeRadius, meadowBeams)
		}
	}
	for _, d := range p.Domes {
		glass(d.X, d.Z, d.Radius, meadowBeams/2)
	}
	return v
}

// moteAt is where a mote is t seconds in: it drifts round its own place.
func moteAt(m *bogSpot, t float64) (x, y, z float64) {
	a := t/(7+6*m.own) + 40*m.own
	return m.at[0] + 1.6*math.Sin(a), m.at[1] + 0.7*math.Sin(1.7*a+m.own*9), m.at[2] + 1.6*math.Cos(0.8*a)
}

// draw draws the sunbeams and the motes. With Reduced motion (lifeView.calm)
// they hold still.
func (v *meadowView) draw(s *scene, lens rl.Camera3D, eye [3]float64) {
	if v == nil {
		return
	}
	t := math.Mod(rl.GetTime(), 3600)
	if *lifeAt >= 0 {
		t = *lifeAt
	}
	if s.life != nil && s.life.calm {
		t = 0
	}
	night := float64(s.day.look.Stars)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	v.drawBeams(lens, eye, s.day.sun, 1-night, t)
	nearest(v.motes, eye)
	for i := range min(len(v.motes), meadowMoteMost) {
		m := &v.motes[i]
		if m.away > meadowMoteReach {
			break
		}
		x, y, z := moteAt(m, t)
		at := rl.NewVector3(float32(x), float32(y), float32(z))
		show := min((meadowMoteReach-m.away)/20, 1) * min(max((m.away-4)/5, 0), 1)
		// Pollen by day, pale gold; a firefly by night, one in three, green
		// gold and slowly bright and dim.
		if day := (1 - night) * show; day > 0.02 {
			rl.DrawBillboard(lens, s.glow(), at, float32(m.size*2.4), rl.Fade(rl.NewColor(255, 236, 150, 255), float32(0.75*day)))
		}
		if dark := night * show * (0.55 + 0.45*math.Sin(t*1.1+m.own*50)); m.own < 0.34 && dark > 0.02 {
			rl.DrawBillboard(lens, s.glow(), at, 0.95, rl.Fade(rl.NewColor(214, 255, 130, 255), float32(0.55*dark)))
			rl.DrawBillboard(lens, s.glow(), at, 0.28, rl.Fade(rl.NewColor(255, 255, 214, 255), float32(dark)))
		}
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

// drawBeams draws the sun coming in through the glass: each beam faces the
// camera, bright at the glass and gone at the floor.
func (v *meadowView) drawBeams(lens rl.Camera3D, eye [3]float64, sun [3]float32, day, t float64) {
	if day < 0.05 || sun[1] < 0.15 {
		return
	}
	rl.DisableBackfaceCulling()
	for i := range v.beams {
		b := &v.beams[i]
		away := math.Hypot(b.foot[0]-eye[0], b.foot[2]-eye[2])
		if away > meadowBeamReach {
			continue
		}
		// It leans as the sun does, but never so far that it leaves its dome.
		lean := min(1/float64(sun[1]), 1.4) * 0.55 * b.top
		hx, hz := b.foot[0]+float64(sun[0])*lean, b.foot[2]+float64(sun[2])*lean
		// Across the beam as the eye sees it.
		ax, az := -(b.foot[2] - eye[2]), b.foot[0]-eye[0]
		long := math.Hypot(ax, az)
		if long < 0.5 {
			continue // the eye stands in it
		}
		ax, az = ax/long*b.wide, az/long*b.wide
		k := meadowBeamBright * day * (0.85 + 0.15*math.Sin(t*0.5+b.own*20)) * min((meadowBeamReach-away)/30, 1) * min(away/5, 1)
		bright, clear := rl.Fade(rl.NewColor(255, 224, 128, 255), float32(k)), rl.Fade(rl.NewColor(255, 224, 128, 255), 0)
		top, foot := b.foot[1]+b.top, b.foot[1]
		// Two halves, bright along the middle and clear at the sides.
		for _, side := range [2]float64{-1, 1} {
			rl.Begin(rl.Quads)
			rl.Color4ub(bright.R, bright.G, bright.B, bright.A)
			rl.Vertex3f(float32(hx), float32(top), float32(hz))
			rl.Color4ub(clear.R, clear.G, clear.B, clear.A)
			rl.Vertex3f(float32(hx+ax*side), float32(top), float32(hz+az*side))
			rl.Vertex3f(float32(b.foot[0]+ax*side*1.5), float32(foot), float32(b.foot[2]+az*side*1.5))
			rl.Color4ub(bright.R, bright.G, bright.B, bright.A/3)
			rl.Vertex3f(float32(b.foot[0]), float32(foot), float32(b.foot[2]))
			rl.End()
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
}
