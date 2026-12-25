package main

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The Bubbling Bog as the game draws it (#567, docs/bog.md): the lime light
// of its pools and the pale gold of its lanterns, which the block shader
// adds, the mist, and the bubbles that rise. None of it touches the world.

// The bog's look, for Design to tune.
const (
	bogLampsMost   = 12  // lanterns that light the ground at once
	bogBubbleReach = 56  // blocks from the camera a bubble is drawn within
	bogBubbleMost  = 90  // bubbles drawn at once
	bogBubbleGap   = 3   // one place for a bubble in every so many blocks of pool
	bogBubbleRise  = 2.2 // blocks a bubble climbs before it bursts
	bogMistReach   = 90  // blocks from the camera a drift of mist is drawn within
	bogMistShare   = 0.13
)

// previewBog takes the -bog flag: the land of a picture or a measurement is
// made with a bog.
func previewBog(dir string, picture bool, join string, players int) error {
	hexes, set, err := previewZone(dir, picture, join, bog.ZoneID, bog.MaxHexes, func(hexes []hexgrid.Hex, h hexgrid.Hex) bool {
		return worldgen.New(0, players).WithBog(hexes...).Kind(h) == worldgen.Bog
	})
	if err != nil {
		return err
	}
	worldgen.PreviewBog(hexes)
	pictureZones = set
	return nil
}

// previewZone reads the hexagons that a zone of a data folder has, for the
// land of a picture or a measurement. It refuses them for anything else, so
// that no world that is kept, and no other player's, can hold them. free
// says whether a hexagon of the list can be the zone's.
func previewZone(dir string, picture bool, join, id string, most int, free func([]hexgrid.Hex, hexgrid.Hex) bool) ([]hexgrid.Hex, *zones.Set, error) {
	if !picture || join != "" {
		return nil, nil, errors.New("it needs -screenshot or -bench, and no -join")
	}
	set, errs := zones.Load(os.DirFS(dir))
	if len(errs) > 0 {
		return nil, nil, errs[0]
	}
	for _, z := range set.All() {
		if z.ID != id || len(z.Hexes) == 0 || len(z.Hexes) > most {
			continue
		}
		for _, h := range z.Hexes {
			if !free(z.Hexes, h) {
				return nil, nil, fmt.Errorf("hexagon %v belongs to the Heart, a player or another zone", h)
			}
			// With at most three hexagons, any disconnected group leaves at
			// least one hexagon without a neighbour.
			neighbours := h.Neighbours()
			if len(z.Hexes) > 1 && !slices.ContainsFunc(z.Hexes, func(other hexgrid.Hex) bool {
				return slices.Contains(neighbours[:], other)
			}) {
				return nil, nil, errors.New("the zone's hexagons must share sides in one connected group")
			}
		}
		return z.Hexes, set, nil
	}
	return nil, nil, fmt.Errorf("world/zones.json in %s gives %s no hexagons, or more than %d", dir, id, most)
}

// bogSpot is a place a bubble rises, or a drift of mist lies.
type bogSpot struct {
	at        [3]float64
	own, size float64
	away      float64
}

// bogView is what the game keeps to draw the bog.
type bogView struct {
	of      *bog.Plan
	lamps   []bogSpot
	bubbles []bogSpot
	mists   []bogSpot
}

// setBog readies the bog of a land, and tells the block shader where it is.
func (s *scene) setBog(l worldgen.Land) {
	p := l.Bog()
	if p == nil {
		s.bog = nil
		s.bogCount(0)
		return
	}
	if s.bog != nil && s.bog.of == p {
		return
	}
	g := l.Grid()
	v := &bogView{of: p}
	var middles []float32
	x0, z0, x1, z1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, h := range p.Hexes {
		if l.Kind(h) != worldgen.Bog {
			continue
		}
		x, z := g.Centre(h)
		middles = append(middles, float32(x), float32(z))
		x0, z0, x1, z1 = min(x0, x-g.Side), min(z0, z-g.Side), max(x1, x+g.Side), max(z1, z+g.Side)
	}
	shader := s.material.Shader
	rl.SetShaderValueV(shader, s.bogLoc[0], middles, rl.ShaderUniformVec2, int32(len(middles)/2))
	rl.SetShaderValue(shader, s.bogLoc[2], []float32{float32(p.Base + 1)}, rl.ShaderUniformFloat)
	for _, at := range l.BogLanterns() {
		v.lamps = append(v.lamps, bogSpot{at: at})
	}
	for x := int(x0); x < int(x1); x += bogBubbleGap {
		for z := int(z0); z < int(z1); z += bogBubbleGap {
			roll := bog.Hash(x, z, 7)
			fx, fz := float64(x)+0.5+1.8*roll, float64(z)+0.5+1.8*bog.Hash(x, z, 8)
			if !p.In(fx, fz) || l.Kind(g.At(fx, fz)) != worldgen.Bog {
				continue
			}
			c := p.At(fx, fz)
			if c.Is == bog.Pool && c.Deck == 0 && roll < 0.7 {
				v.bubbles = append(v.bubbles, bogSpot{at: [3]float64{fx, float64(c.Ground + 1), fz}, own: bog.Hash(x, z, 9), size: 0.22 + 0.42*bog.Hash(x, z, 10)})
			}
			if x/bogBubbleGap%5 == 0 && z/bogBubbleGap%5 == 0 && c.Blend >= 1 {
				v.mists = append(v.mists, bogSpot{at: [3]float64{fx, float64(p.Base) + 3, fz}, own: roll, size: 13 + 9*bog.Hash(x, z, 11)})
			}
		}
	}
	s.bog = v
	s.bogCount(len(middles) / 2)
}

func (s *scene) bogCount(n int) {
	rl.SetShaderValue(s.material.Shader, s.bogLoc[1], []float32{math.Float32frombits(uint32(n))}, rl.ShaderUniformInt)
}

// nearest puts the spots nearest to the eye first.
func nearest(list []bogSpot, eye [3]float64) {
	for i := range list {
		a := list[i].at
		list[i].away = math.Hypot(math.Hypot(a[0]-eye[0], a[2]-eye[2]), a[1]-eye[1])
	}
	slices.SortFunc(list, func(a, b bogSpot) int { return cmp.Compare(a.away, b.away) })
}

// light gives the block shader the nearest lanterns. The last ones fade, so
// that none goes out at once as the camera moves.
func (v *bogView) light(s *scene, eye [3]float64) {
	if v == nil {
		return
	}
	nearest(v.lamps, eye)
	last := math.Inf(1)
	if len(v.lamps) > bogLampsMost {
		last = v.lamps[bogLampsMost].away
	}
	night := v.night(s)
	four := make([]float32, 4*bogLampsMost)
	for i := range min(len(v.lamps), bogLampsMost) {
		n := &v.lamps[i]
		on := (0.35 + 0.75*night) * min(max((last-n.away)/12, 0), 1)
		copy(four[4*i:], []float32{float32(n.at[0]), float32(n.at[1]), float32(n.at[2]), float32(on)})
	}
	rl.SetShaderValueV(s.material.Shader, s.bogLoc[3], four, rl.ShaderUniformVec4, bogLampsMost)
	mist := v.mist(s)
	rl.SetShaderValue(s.material.Shader, s.bogLoc[4], mist[:], rl.ShaderUniformVec3)
}

// night is 0 in full daylight, and near 1 in the dark of the night.
func (v *bogView) night(s *scene) float64 {
	return min(max(1-float64(s.day.tint[0]+s.day.tint[1]+s.day.tint[2])/3, 0), 1)
}

// mist is the colour of the bog's mist: grey-green in the hour's light, and
// with a little of the pools' own at night.
func (v *bogView) mist(s *scene) [3]float32 {
	t := s.day.tint
	return [3]float32{0.60*t[0] + 0.03, 0.68*t[1] + 0.07, 0.56*t[2] + 0.04}
}

// draw draws the drifts of mist and the bubbles. With Reduced motion
// (lifeView.calm) they hold still.
func (v *bogView) draw(s *scene, lens rl.Camera3D, eye [3]float64) {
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
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	c := v.mist(s)
	tint := rl.NewColor(uint8(255*min(c[0]*1.15, 1)), uint8(255*min(c[1]*1.15, 1)), uint8(255*min(c[2]*1.15, 1)), 255)
	nearest(v.mists, eye)
	for i := range v.mists {
		m := &v.mists[i]
		if m.away > bogMistReach {
			break
		}
		// None right at the eye, where it would fill the picture.
		show := min(max((m.away-12)/16, 0), 1) * min((bogMistReach-m.away)/25, 1)
		a := t/23 + m.own*2*math.Pi
		at := rl.NewVector3(float32(m.at[0]+4*math.Cos(a)), float32(m.at[1]+0.6*math.Sin(a*1.7)), float32(m.at[2]+4*math.Sin(a)))
		rl.DrawBillboardRec(lens, s.puff(), rl.NewRectangle(0, 0, puffSide, puffSide), at, rl.NewVector2(float32(m.size), float32(m.size)*0.32), rl.Fade(tint, float32(bogMistShare*show)))
	}
	rl.DrawRenderBatchActive()
	// By night a soft round of light hangs about each lantern.
	if night := v.night(s); night > 0.05 {
		rl.BeginBlendMode(rl.BlendAdditive)
		for i := range v.lamps {
			n := &v.lamps[i]
			if n.away > 160 {
				break
			}
			rl.DrawBillboard(lens, s.glow(), rl.NewVector3(float32(n.at[0]), float32(n.at[1]), float32(n.at[2])), 5, rl.Fade(rl.NewColor(255, 222, 150, 255), float32(0.34*night)))
		}
		rl.EndBlendMode()
	}
	rl.EnableDepthMask()
	nearest(v.bubbles, eye)
	for i := range min(len(v.bubbles), bogBubbleMost) {
		b := &v.bubbles[i]
		if b.away > bogBubbleReach {
			break
		}
		drawBubble(b, t)
	}
}

// drawBubble draws one bubble: it swells out of the slime, climbs, and
// bursts in a few drops.
func drawBubble(b *bogSpot, t float64) {
	life := 3.5 + 4*b.own
	k := math.Mod(t/life+b.own*17, 1)
	at := func(dx, dy, dz float64) rl.Vector3 {
		return rl.NewVector3(float32(b.at[0]+dx), float32(b.at[1]+dy), float32(b.at[2]+dz))
	}
	skin, shine := rl.NewColor(155, 255, 46, 255), rl.NewColor(236, 255, 190, 255)
	switch {
	case k < 0.45: // a dome that swells
		w := b.size * 2 * (0.3 + 0.7*k/0.45)
		rl.DrawCubeV(at(0, w*0.15, 0), rl.NewVector3(float32(w), float32(w*0.5), float32(w)), skin)
		rl.DrawCubeV(at(0, w*0.42, 0), rl.NewVector3(float32(w*0.62), float32(w*0.16), float32(w*0.62)), shine)
	case k < 0.92: // it climbs and sways
		u := (k - 0.45) / 0.47
		w := b.size * (1 - 0.25*u)
		y := 0.3 + bogBubbleRise*(0.5+b.own)*u
		x := 0.18 * math.Sin(u*9+b.own*20)
		rl.DrawCubeV(at(x, y, 0), rl.NewVector3(float32(w), float32(w), float32(w)), skin)
		rl.DrawCubeV(at(x-w*0.2, y+w*0.45, w*0.1), rl.NewVector3(float32(w*0.35), float32(w*0.2), float32(w*0.35)), shine)
	default: // it bursts
		u := (k - 0.92) / 0.08
		y := 0.3 + bogBubbleRise*(0.5+b.own)
		for i := range 4 {
			a := float64(i)*math.Pi/2 + b.own*6
			w := float32(0.13 * (1 - u))
			rl.DrawCubeV(at(0.6*u*math.Cos(a), y+0.2*u, 0.6*u*math.Sin(a)), rl.NewVector3(w, w, w), shine)
		}
	}
}
