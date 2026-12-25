package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// Dragon's Mountain Keep as the game draws it (#578, docs/mountain.md): the
// glow of its vents, the embers that rise from them, their smoke, and the
// flames of its fire bowls. The amber light on the ground is in the block
// shader. None of it touches the world.

// The mountain's look, for Design to tune. The embers are amber-gold,
// yellower and dimmer than the oranges kept for danger (#FF8A24, #FF5A1F).
const (
	mountainVentReach  = 150 // blocks from the camera a vent's embers are drawn within
	mountainSmokeReach = 420 // the same for smoke: the crater's is seen from far off
	mountainVentMost   = 16  // drawn at once
	mountainEmbers     = 7   // of each vent
	mountainEmberRise  = 9.0 // blocks an ember climbs
)

var (
	mountainEmber = rl.NewColor(232, 184, 74, 255)
	mountainFlame = [2]rl.Color{rl.NewColor(236, 190, 84, 255), rl.NewColor(255, 236, 170, 255)} // round it, and its heart
)

// previewMountain takes the -mountain flag: the land of a picture or a
// measurement is made with the mountain.
func previewMountain(dir string, picture bool, join string, players int) error {
	hexes, set, err := previewZone(dir, picture, join, mountain.ZoneID, mountain.MaxHexes, func(hexes []hexgrid.Hex, h hexgrid.Hex) bool {
		return worldgen.New(0, players).WithMountain(hexes...).Kind(h) == worldgen.Mountain
	})
	if err != nil {
		return err
	}
	worldgen.PreviewMountain(hexes)
	pictureZones = set
	return nil
}

// mountainView is what the game keeps to draw the mountain.
type mountainView struct {
	of     *mountain.Plan
	vents  []bogSpot // the crater's own is the widest
	flames []bogSpot
}

// setMountain readies the mountain of a land, and tells the block shader
// where it is.
func (s *scene) setMountain(l worldgen.Land) {
	p := l.Mountain()
	if p == nil {
		s.mountain = nil
		s.mountainCount(0)
		return
	}
	if s.mountain != nil && s.mountain.of == p {
		return
	}
	rl.SetShaderValueV(s.material.Shader, s.mountainLoc[0], []float32{float32(p.X), float32(p.Z)}, rl.ShaderUniformVec2, 1)
	s.mountain = newMountainView(p)
	s.mountainCount(1)
}

func (s *scene) mountainCount(n int) {
	rl.SetShaderValue(s.material.Shader, s.mountainLoc[1], []float32{math.Float32frombits(uint32(n))}, rl.ShaderUniformInt)
}

// newMountainView finds the vents and the fire bowls.
func newMountainView(p *mountain.Plan) *mountainView {
	v := &mountainView{of: p}
	for _, q := range p.Props {
		spot := bogSpot{at: [3]float64{q.X, p.Height(q.X, q.Z), q.Z}, own: zoneplan.Hash(int(q.X), int(q.Z), 61), size: q.Radius}
		switch q.Role {
		case mountain.Cone:
			spot.at[1] += math.Ceil(q.High * mountain.Throat)
			v.vents = append(v.vents, spot)
		case mountain.Crater:
			v.vents = append(v.vents, spot)
		case mountain.Brazier:
			spot.at[1] += q.High + 1
			v.flames = append(v.flames, spot)
		}
	}
	return v
}

// draw draws the smoke, the embers and the flames. With Reduced motion
// (lifeView.calm) they hold still.
func (v *mountainView) draw(s *scene, lens rl.Camera3D, eye [3]float64) {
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
	nearest(v.vents, eye)
	nearest(v.flames, eye)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	shade := s.day.tint
	grey := rl.NewColor(uint8(120*min(shade[0], 1)+14), uint8(116*min(shade[1], 1)+14), uint8(124*min(shade[2], 1)+16), 255)
	for i := len(v.vents) - 1; i >= 0; i-- { // the farthest first
		f := &v.vents[i]
		wide := f.size > 4 // the crater
		reach := float64(mountainVentReach)
		if wide {
			reach = mountainSmokeReach
		} else if i >= mountainVentMost {
			continue
		}
		if f.away > reach {
			continue
		}
		show := min((reach-f.away)/40, 1) * min(max((f.away-4)/6, 0), 1)
		puffs, rise := 4, 7.0
		if wide {
			puffs, rise = 9, 46
		}
		for k := range puffs {
			up := math.Mod(t/(5+rise/3)+f.own+float64(k)/float64(puffs), 1)
			at := rl.NewVector3(float32(f.at[0]+0.2*rise*up*up+0.4*math.Sin(6*up+9*f.own)), float32(f.at[1]+0.6+up*rise), float32(f.at[2]+0.10*rise*up*up))
			rl.DrawBillboard(lens, s.puff(), at, float32(f.size*(0.8+2.6*up)), rl.Fade(grey, float32(0.42*show*math.Sin(math.Pi*math.Sqrt(up)))))
		}
	}
	// The embers are laid over what is behind them, not added to it: against
	// the day's sky they would be white.
	for i := range min(len(v.vents), mountainVentMost) {
		f := &v.vents[i]
		if f.away > mountainVentReach {
			break
		}
		show := min((mountainVentReach-f.away)/40, 1)
		for k := range mountainEmbers {
			own := zoneplan.Hash(k, int(1000*f.own), 62)
			up := math.Mod(t/(3.4+2*own)+own*7, 1)
			a := 2*math.Pi*own + 2.2*up
			out := f.size * (0.25 + 0.6*up*own)
			at := rl.NewVector3(float32(f.at[0]+out*math.Cos(a)+0.8*up), float32(f.at[1]+0.3+mountainEmberRise*up*(0.5+0.5*own)), float32(f.at[2]+out*math.Sin(a)))
			rl.DrawBillboard(lens, s.glow(), at, float32(0.70-0.3*up), rl.Fade(mountainEmber, float32(show*math.Sin(math.Pi*up))))
		}
	}
	rl.DrawRenderBatchActive()
	rl.BeginBlendMode(rl.BlendAdditive)
	for i := range v.vents {
		f := &v.vents[i]
		if f.away > mountainVentReach || i >= mountainVentMost {
			break
		}
		show := min((mountainVentReach-f.away)/40, 1)
		wave := 0.9 + 0.1*math.Sin(t*2.1+f.own*40)
		glow := rl.NewVector3(float32(f.at[0]), float32(f.at[1]+0.5), float32(f.at[2]))
		rl.DrawBillboard(lens, s.glow(), glow, float32(f.size*(2.2+1.2*night)*wave), rl.Fade(mountainEmber, float32((0.16+0.24*night)*show)))
	}
	for i := range v.flames {
		f := &v.flames[i]
		if f.away > mountainVentReach {
			break
		}
		show := min((mountainVentReach-f.away)/40, 1)
		wave := 0.88 + 0.12*math.Sin(t*8+f.own*40)
		glow := rl.NewVector3(float32(f.at[0]), float32(f.at[1]+0.5), float32(f.at[2]))
		rl.DrawBillboard(lens, s.glow(), glow, float32((3.4+2.2*night)*wave), rl.Fade(mountainFlame[0], float32((0.20+0.22*night)*show)))
		for k := range 5 { // tongues, each narrower as it climbs
			a := 2*math.Pi*float64(k)/5 + f.own*7
			up := math.Mod(t*1.2+float64(k)*0.37+f.own, 1)
			out := 0.35 * (1 - up)
			at := rl.NewVector3(float32(f.at[0]+out*math.Cos(a)), float32(f.at[1]+0.1+1.5*up), float32(f.at[2]+out*math.Sin(a)))
			rl.DrawBillboard(lens, s.glow(), at, float32(1.2-0.8*up), rl.Fade(mountainFlame[k%2], float32(0.7*show*(1-up*up))))
		}
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableDepthMask()
}
