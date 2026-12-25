package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// The Goblin Crags as the game draws them (#575, docs/crags.md): the pale
// gold flames of the campfires and their smoke, and the glints that rise
// from the crystals. The cyan light of the quarry on the ground is in the
// block shader. None of it touches the world.

// The crags' look, for Design to tune. The flames are pale gold, well away
// from the oranges kept for danger (#FF8A24, #FF5A1F).
const (
	cragsFireReach  = 130 // blocks from the camera a fire is drawn within
	cragsGlintReach = 80  // blocks from the camera a glint is drawn within
	cragsGlintMost  = 90  // drawn at once
	cragsSmokeRise  = 9.0 // blocks the smoke of a fire climbs
)

var (
	cragsFlame = [2]rl.Color{rl.NewColor(255, 226, 138, 255), rl.NewColor(255, 248, 214, 255)} // round it, and its heart
	cragsGlint = rl.NewColor(120, 240, 255, 255)
)

// previewCrags takes the -crags flag: the land of a picture or a measurement
// is made with the crags.
func previewCrags(dir string, picture bool, join string, players int) error {
	hexes, set, err := previewZone(dir, picture, join, crags.ZoneID, crags.MaxHexes, func(hexes []hexgrid.Hex, h hexgrid.Hex) bool {
		return worldgen.New(0, players).WithCrags(hexes...).Kind(h) == worldgen.Crags
	})
	if err != nil {
		return err
	}
	worldgen.PreviewCrags(hexes)
	pictureZones = set
	return nil
}

// cragsView is what the game keeps to draw the crags.
type cragsView struct {
	of     *crags.Plan
	fires  []bogSpot
	glints []bogSpot
}

// setCrags readies the crags of a land, and tells the block shader where
// they are, and which of their hexagons is the quarry.
func (s *scene) setCrags(l worldgen.Land) {
	p := l.Crags()
	if p == nil {
		s.crags = nil
		s.cragsCount(0)
		return
	}
	if s.crags != nil && s.crags.of == p {
		return
	}
	g := l.Grid()
	var middles []float32
	for i, h := range p.Hexes {
		if l.Kind(h) == worldgen.Crags {
			x, z := g.Centre(h)
			quarry := float32(0)
			if i == len(p.Hexes)-1 {
				quarry = 1
			}
			middles = append(middles, float32(x), float32(z), quarry)
		}
	}
	rl.SetShaderValueV(s.material.Shader, s.cragsLoc[0], middles, rl.ShaderUniformVec3, int32(len(middles)/3))
	s.crags = newCragsView(l, p)
	s.cragsCount(len(middles) / 3)
}

func (s *scene) cragsCount(n int) {
	rl.SetShaderValue(s.material.Shader, s.cragsLoc[1], []float32{math.Float32frombits(uint32(n))}, rl.ShaderUniformInt)
}

// newCragsView finds the fires and the places of the glints.
func newCragsView(l worldgen.Land, p *crags.Plan) *cragsView {
	v := &cragsView{of: p}
	cluster := func(x, z, r, tall float64) {
		n := 2 + int(r)
		for k := range n {
			own := zoneplan.Hash(int(x)*7+k, int(z), 51)
			a, out := 2*math.Pi*(float64(k)+own)/float64(n), r*(0.5+0.6*zoneplan.Hash(int(x), int(z)*7+k, 52))
			v.glints = append(v.glints, bogSpot{at: [3]float64{x + out*math.Cos(a), p.Height(x, z) + 0.5 + tall*own, z + out*math.Sin(a)}, own: own, size: 0.16 + 0.16*own})
		}
	}
	for _, q := range p.Props {
		if l.Kind(l.Grid().At(q.X, q.Z)) != worldgen.Crags {
			continue
		}
		switch q.Role {
		case crags.Fire:
			v.fires = append(v.fires, bogSpot{at: [3]float64{q.X, p.Height(q.X, q.Z) + 1, q.Z}, own: zoneplan.Hash(int(q.X), int(q.Z), 53), size: q.Radius})
		case crags.Crystal:
			cluster(q.X, q.Z, q.Radius, 2*q.Radius)
		}
	}
	for _, m := range p.Marks {
		if m.Role == crags.Spire && l.Kind(l.Grid().At(m.X, m.Z)) == worldgen.Crags {
			cluster(m.X, m.Z, m.Radius, 14)
		}
	}
	return v
}

// draw draws the fires and the glints. With Reduced motion (lifeView.calm)
// they hold still.
func (v *cragsView) draw(s *scene, lens rl.Camera3D, eye [3]float64) {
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
	nearest(v.fires, eye)
	near := v.fires[:len(v.fires):len(v.fires)]
	if i := slices.IndexFunc(near, func(f bogSpot) bool { return f.away > cragsFireReach }); i >= 0 {
		near = near[:i]
	}
	shade := s.day.tint
	grey := rl.NewColor(uint8(200*min(shade[0], 1)), uint8(200*min(shade[1], 1)), uint8(210*min(shade[2], 1)), 255)
	for i := range near { // the smoke
		f := &near[i]
		show := min((cragsFireReach-f.away)/30, 1) * min(max((f.away-3)/5, 0), 1)
		for k := range 4 {
			up := math.Mod(t/7+f.own+float64(k)/4, 1)
			at := rl.NewVector3(float32(f.at[0]+0.5*math.Sin(6*up+9*f.own)+1.6*up*up), float32(f.at[1]+1.4*f.size+up*cragsSmokeRise), float32(f.at[2]+0.4*math.Cos(5*up)))
			rl.DrawBillboard(lens, s.puff(), at, float32(f.size*(0.7+1.5*up)), rl.Fade(grey, float32(0.30*show*up*(1-up)*4*0.8)))
		}
	}
	rl.DrawRenderBatchActive()
	rl.BeginBlendMode(rl.BlendAdditive)
	for i := range near {
		f := &near[i]
		show := min((cragsFireReach-f.away)/30, 1)
		wave := 0.85 + 0.15*math.Sin(t*9+f.own*40)
		glow := rl.NewVector3(float32(f.at[0]), float32(f.at[1]+0.4*f.size), float32(f.at[2]))
		rl.DrawBillboard(lens, s.glow(), glow, float32(f.size*(3.2+1.6*night)*wave), rl.Fade(cragsFlame[0], float32((0.10+0.20*night)*show)))
		for k := range 5 { // tongues, each narrower as it climbs
			a := 2*math.Pi*float64(k)/5 + f.own*7
			up := math.Mod(t*1.3+float64(k)*0.37+f.own, 1)
			out := 0.32 * f.size * (1 - up)
			at := rl.NewVector3(float32(f.at[0]+out*math.Cos(a)), float32(f.at[1]+0.15+up*f.size*1.2), float32(f.at[2]+out*math.Sin(a)))
			rl.DrawBillboard(lens, s.glow(), at, float32(f.size*(1.15-0.8*up)), rl.Fade(cragsFlame[k%2], float32(0.42*show*(1-up*up))))
		}
	}
	nearest(v.glints, eye)
	for i := range min(len(v.glints), cragsGlintMost) {
		n := &v.glints[i]
		if n.away > cragsGlintReach {
			break
		}
		up := math.Mod(t/9+n.own*13, 1)
		show := min((cragsGlintReach-n.away)/20, 1) * min(max((n.away-3)/4, 0), 1) * math.Sin(math.Pi*up) * (0.35 + 0.65*night)
		at := rl.NewVector3(float32(n.at[0]), float32(n.at[1]+2.2*up), float32(n.at[2]))
		rl.DrawBillboard(lens, s.glow(), at, float32(n.size*3), rl.Fade(cragsGlint, float32(0.5*show)))
		rl.DrawBillboard(lens, s.glow(), at, float32(n.size), rl.Fade(rl.White, float32(0.9*show)))
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableDepthMask()
}
