package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Day and night (#400). The server owns the time of day and tells the
// game (proto.Clock); the game runs the clock on between and draws the
// hour: the sky's colours, the sun, the moon and the stars, and the light
// on the land, the characters, the ground cover and the animals. A chunk
// keeps its light in parts (mesh.LightCode), so the hour changes it in the
// shader and nothing is meshed again. The numbers and colours are in
// data/daytime/daytime.json.
//
// The shadows on the land are worked out when a chunk is meshed, from one
// direction (mesh.Sun): the sun passes that way in the afternoon. At other
// hours they stay where they were; at night they are the moon's.

// fixedHour is the -hour flag: the hour shown, standing still, for
// pictures and the frame bench; below 0, the server's.
var fixedHour = -1.0

// otherWorldHour is the hour of the workshop, the training grounds and the
// dungeons: they are not the land, and keep the full day's light.
const otherWorldHour = 12

// hearClock takes the time of day from the server.
func (g *game) hearClock(e proto.Clock) {
	if !finite(e.Phase, e.Length) {
		return
	}
	g.day.Set(e.Phase, e.Length, g.now())
}

// hour gives the hour to draw: the full day's in another world, a set piece's
// own (quest.Stage.Hour, #471), the
// -hour flag's on the land, or the land's clock.
func (g *game) hour() float64 {
	d := daytime.Built()
	switch {
	case g.at.realm == proto.Scene && g.sceneHour() >= 0:
		return g.sceneHour()
	case g.at.realm != proto.Land:
		return otherWorldHour
	case fixedHour >= 0:
		return fixedHour
	case !g.day.Known():
		return d.StartHour
	}
	return d.Hour(g.day.Phase(g.now()))
}

// daySeconds gives the server's real-time length of the land's day. Before
// its first Clock, use the built-in length that the server uses by default.
func (g *game) daySeconds() float64 {
	if n := g.day.Length(); n > 0 {
		return n
	}
	return daytime.Built().DayMinutes * 60
}

// validFixedHour says whether h is the -hour flag's internal default, or
// an hour the flag promises. The comparisons also reject NaN and infinity.
func validFixedHour(h float64) bool { return h == -1 || h >= 0 && h <= 24 }

// night says whether it is night on the land, for the night's animals.
func (g *game) night() bool { return daytime.Built().Night(g.hour()) }

// dayView is the hour's light, as the scene draws it.
type dayView struct {
	hour      float64
	look      daytime.Look
	top       rl.Color   // the sky overhead
	sun, moon [3]float32 // the directions that point at them
	tint      [3]float32 // the share of the day's light on open ground
}

// colour turns a colour of 0 to 1 into the library's.
func colour(c [3]float32) rl.Color {
	b := func(v float32) uint8 { return uint8(min(max(v, 0), 1)*255 + 0.5) }
	return rl.NewColor(b(c[0]), b(c[1]), b(c[2]), 255)
}

// setDaylight lights the scene for an hour: the sky, the fog, the land's
// light in the block shader, the characters, the ground cover and the
// animals. Call it once a frame, before draw.
func (s *scene) setDaylight(hour, daySeconds float64) {
	t := daytime.Built()
	l := t.At(hour)
	s.day = dayView{hour: hour, look: l, top: colour(l.Sky), sun: t.Sun(hour), moon: t.Moon(hour), tint: l.Tint()}
	s.air = airFog
	s.air.color = colour(l.Horizon)
	sky, sun, _, _ := mesh.LightCode()
	for c := range 3 {
		sky[c] *= l.SkyLight[c]
		sun[c] *= l.SunLight[c]
	}
	shader := s.material.Shader
	rl.SetShaderValue(shader, s.skyCol, sky[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, s.sunCol, sun[:], rl.ShaderUniformVec3)
	fill := keepFillAt(l)
	rl.SetShaderValue(shader, s.keepLoc[1], fill[:], rl.ShaderUniformVec3)
	tint := s.day.tint // a copy: the library may not be handed a pointer into the scene
	rl.SetShaderValue(shader, s.dayTint, tint[:], rl.ShaderUniformVec3)
	figure.Daylight(l.SkyLight, l.SunLight)
	if propMaterial.Maps != nil {
		propMaterial.GetMap(rl.MapDiffuse).Color = colour(s.day.tint)
	}
	if s.wild != nil {
		s.wild.dim = s.day.tint
	}
	s.alive.update(hour, daySeconds)
	s.lightFar()
}

// setCoded tells the block shader whether the colours it is given next
// are a lit chunk's codes of light (mesh.LightCode), or light itself.
func (s *scene) setCoded(on bool) {
	v := float32(0)
	if on {
		v = 1
	}
	rl.SetShaderValue(s.material.Shader, s.coded, []float32{v}, rl.ShaderUniformFloat)
}

// skyDistance is how far away the sun, the moon and the stars are drawn,
// in blocks: well inside the far end of the view, and they write no
// depth, so the land drawn after covers them.
const skyDistance = 400

// stars are the directions of the stars over the land, the same every
// time: more of them high in the sky than low.
var stars = func() [][4]float32 {
	const n = 520
	out := make([][4]float32, 0, n)
	h := uint32(2166136261)
	next := func() float64 {
		h ^= h << 13
		h ^= h >> 17
		h ^= h << 5
		return float64(h) / (1 << 32)
	}
	for len(out) < n {
		y := next()*1.1 - 0.1 // a few just under the horizon, for the hills
		a := next() * 2 * math.Pi
		r := math.Sqrt(max(0, 1-y*y))
		bright := float32(0.35 + 0.65*next()*next())
		out = append(out, [4]float32{float32(r * math.Cos(a)), float32(y), float32(r * math.Sin(a)), bright})
	}
	return out
}()

// puffSide is the pixels across a puff of mist or smoke: each is a small
// cube of it.
const puffSide = 12

// puffAt is how thick a puff is at a pixel: a loose heap of cubes, thick in
// its middle and broken at its edge.
func puffAt(x, y int) uint8 {
	dx, dy := float64(2*x+1-puffSide)/puffSide, float64(2*y+1-puffSide)/puffSide
	h := uint32(x/2)*0x9e3779b1 ^ uint32(y/2)*0x85ebca6b
	h ^= h >> 15
	h *= 0x2c1b3c6d
	h ^= h >> 13
	k := 1 - math.Hypot(dx, dy) - 0.45*float64(h%256)/255
	if k <= 0 {
		return 0
	}
	return uint8(255 * min(1, 0.35+k))
}

// puff gives the picture spray and smoke are drawn with, in cubes as the
// land is, made the first time it is wanted.
func (s *scene) puff() rl.Texture2D {
	if s.puffTex.ID == 0 {
		img := rl.GenImageColor(puffSide, puffSide, rl.NewColor(255, 255, 255, 0))
		for y := range puffSide {
			for x := range puffSide {
				rl.ImageDrawPixel(img, int32(x), int32(y), rl.NewColor(255, 255, 255, puffAt(x, y)))
			}
		}
		s.puffTex = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.SetTextureFilter(s.puffTex, rl.FilterPoint)
	}
	return s.puffTex
}

// glow gives the soft round glow beacons, the sun and the stars are drawn
// with, made the first time it is wanted.
func (s *scene) glow() rl.Texture2D {
	if s.glowTex.ID == 0 {
		img := rl.GenImageGradientRadial(64, 64, 0, rl.White, rl.NewColor(255, 255, 255, 0)) // to clear white: to rl.Blank, clear black, it has a grey rim
		s.glowTex = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
	}
	return s.glowTex
}

// drawSkyLights draws the stars, the moon and the sun of the hour. Call it
// inside the 3D view, first: they write no depth, so everything after
// covers them.
func (s *scene) drawSkyLights(lens rl.Camera3D) {
	d := s.day
	eye := [3]float32{lens.Position.X, lens.Position.Y, lens.Position.Z}
	at := func(dir [3]float32, r float32) rl.Vector3 {
		return rl.NewVector3(eye[0]+dir[0]*r, eye[1]+dir[1]*r, eye[2]+dir[2]*r)
	}
	tex := s.glow()
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	if d.look.Stars > 0.01 {
		// The stars turn slowly with the night.
		turn := d.hour / 24 * 2 * math.Pi
		c, sn := float32(math.Cos(turn)), float32(math.Sin(turn))
		for _, st := range stars {
			dir := [3]float32{st[0]*c - st[2]*sn, st[1], st[0]*sn + st[2]*c}
			a := d.look.Stars * st[3] * min(1, max(0, dir[1]*6+0.4))
			if a < 0.03 {
				continue
			}
			rl.DrawBillboard(lens, tex, at(dir, skyDistance), 1.6+1.4*st[3], rl.Fade(rl.NewColor(225, 232, 255, 255), a))
		}
	}
	night := d.look.Stars
	if d.moon[1] > -0.1 {
		rl.DrawBillboard(lens, tex, at(d.moon, skyDistance), 46, rl.Fade(rl.NewColor(150, 170, 230, 255), 0.25*night))
	}
	if d.sun[1] > -0.12 {
		// Low in the sky the sun is orange, and its glow wider.
		low := min(1, max(0, 1-d.sun[1]*4))
		halo := rl.NewColor(255, uint8(236-90*low), uint8(190-120*low), 255)
		rl.DrawBillboard(lens, tex, at(d.sun, skyDistance), 120+60*low, rl.Fade(halo, 0.45))
		rl.DrawBillboard(lens, tex, at(d.sun, skyDistance), 34, rl.Fade(halo, 0.9))
	}
	rl.EndBlendMode()
	if d.moon[1] > -0.1 {
		rl.DrawSphereEx(at(d.moon, skyDistance), 6.5, 10, 10, rl.Fade(rl.NewColor(226, 230, 242, 255), 0.35+0.65*night))
	}
	if d.sun[1] > -0.12 {
		low := min(1, max(0, 1-d.sun[1]*4))
		rl.DrawSphereEx(at(d.sun, skyDistance), 8, 10, 10, rl.NewColor(255, uint8(250-70*low), uint8(232-130*low), 255))
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// lightsDemo is -lights: torches, lanterns and a lit window round the
// start, in this game's copy of the world only, to check their light.
var lightsDemo bool

// prepareLightsDemo puts -lights' torches in a ring 10 blocks round at
// (the feet of the start), far enough apart that each pool of light shows
// with the night between, lanterns nearer, and a short stone wall with
// lit windows, each on the first ground under it. It must finish before
// any background meshing reads the world.
func prepareLightsDemo(w *world.World, at [3]float64) {
	x0, y0, z0 := int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))
	// floor gives the first free cell over the ground under (x, z), from a
	// little over the start down, or false.
	floor := func(x, z int) (int, bool) {
		for y := y0 + 3; y > y0-12; y-- {
			if w.At(x, y-1, z).Solid() && w.At(x, y, z) == world.Air {
				return y, true
			}
		}
		return 0, false
	}
	put := func(x, z int, b world.BlockID) {
		if y, ok := floor(x, z); ok {
			w.Set(x, y, z, b)
		}
	}
	for i := range 6 {
		a := float64(i)*math.Pi/3 + math.Pi/6
		put(x0+int(math.Round(10*math.Cos(a))), z0+int(math.Round(10*math.Sin(a))), world.Torch)
	}
	put(x0+5, z0, world.Lantern)
	put(x0-5, z0, world.Lantern)
	for dx := -2; dx <= 2; dx++ {
		x, z := x0+dx, z0+10
		if y, ok := floor(x, z); ok {
			for dy := range 4 {
				b := world.Stone
				if dy >= 1 && dy <= 2 && dx != 0 {
					b = world.LitWindow
				}
				w.Set(x, y+dy, z, b)
			}
		}
	}
}
