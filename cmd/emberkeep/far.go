package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The far view (#368 part 6, docs/keep.md "The far view"). Something that
// must be seen from every plot, the Keep (K4), is a far piece: past
// farNear blocks from the camera it is drawn as its coarse outline
// (mesh.SilhouetteOf), and its chunks are not drawn. Round it the fog is
// lighter (farZone), near and far alike, so it reads against the sky from
// the farthest plot. At night the lit windows in its outline glow
// (mesh.FarLights). A beacon on it, the Heartfire, is drawn as a flame and
// glow that fog does not dim, hidden only by what stands in front of it.
// The rest of the land is drawn as before.

const (
	// farNear is how far from the camera, in blocks, a far piece starts to
	// be drawn as its outline.
	farNear = 256
	// farCell is the size of an outline's cells, in blocks (2 m).
	farCell = 4
	// beaconPixels is the least height of a beacon on the screen, in
	// pixels of a 720-pixel-high window, however far away it is.
	beaconPixels = 8
	// keepOutlineMost is the most triangles the Keep's outline may have
	// (docs/keep.md "The far view"), and keepLightsMost the most its
	// night lights may have.
	keepOutlineMost = 30000
	keepLightsMost  = 16000
	// keepFarFloor is the lowest block the Keep's far piece covers: the
	// Crag's cliff under it is below the land seen from the plots, and its
	// chunks are drawn as they are.
	keepFarFloor = 224
	// beaconColumn is how far over the beacon its column of light rises
	// into the sky, in blocks.
	beaconColumn = 640
)

// farPiece is one thing drawn far away by its outline.
type farPiece struct {
	lo, hi [3]int     // the box of blocks it covers; hi is not in it
	middle [3]float64 // the box's middle, in blocks
	radius float64    // from the middle to the box's corners
	// round, when over 0, makes the piece only the columns of chunks
	// whose nearest point is within round of the middle across the level
	// (x and z of middle); the rest of the box is drawn as usual.
	round   float64
	outline rl.Mesh
	lights  rl.Mesh // its windows' light at night; may be empty
	at      rl.Matrix
	beacon  *farBeacon
}

// farBeacon is a light seen from far away: a flame and a soft glow, with a
// faint column of light over it at night, drawn without fog. glow is how
// bright it is now, from 0 (not drawn) to 1; night is how much of the
// night it is, for the column and the smoke.
type farBeacon struct {
	at     [3]float64
	colour rl.Color
	size   float64 // the flame's height up close, in blocks
	glow   float64
	night  float64
}

// newFarPieceBox is a far piece's box, grown to whole chunks, with its
// middle and radius, and nothing to draw yet.
func newFarPieceBox(lo, hi [3]int) farPiece {
	const n = world.ChunkSize
	var p farPiece
	for a := range 3 {
		p.lo[a] = int(math.Floor(float64(lo[a])/n)) * n
		p.hi[a] = int(math.Ceil(float64(hi[a])/n)) * n
		p.middle[a] = float64(p.lo[a]+p.hi[a]) / 2
		p.radius += float64(p.hi[a]-p.lo[a]) * float64(p.hi[a]-p.lo[a]) / 4
	}
	p.radius = math.Sqrt(p.radius)
	p.at = rl.MatrixTranslate(float32(p.lo[0]), float32(p.lo[1]), float32(p.lo[2]))
	return p
}

// column reports whether the column of chunks with its lowest corner at
// block x, z is the piece's.
func (p *farPiece) column(x, z int) bool {
	if p.round <= 0 {
		return true
	}
	const n = world.ChunkSize
	x0, z0 := float64(x-(x%n+n)%n), float64(z-(z%n+n)%n)
	dx := math.Max(0, math.Max(x0-p.middle[0], p.middle[0]-x0-n))
	dz := math.Max(0, math.Max(z0-p.middle[2], p.middle[2]-z0-n))
	return dx*dx+dz*dz <= p.round*p.round
}

// far reports whether the piece is drawn by its outline from eye: whether
// its nearest point is farther than farNear. A round piece is taken as
// the upright cylinder its columns stand in.
func (p *farPiece) far(eye [3]float64) bool {
	d := 0.0
	for a := range 3 {
		if p.round > 0 && a != 1 {
			continue
		}
		v := math.Max(float64(p.lo[a])-eye[a], math.Max(0, eye[a]-float64(p.hi[a])))
		d += v * v
	}
	if p.round > 0 {
		// Every column's farthest corner is within round and a chunk's
		// diagonal of the middle.
		r := p.round + world.ChunkSize*math.Sqrt2
		v := math.Max(0, math.Hypot(eye[0]-p.middle[0], eye[2]-p.middle[2])-r)
		d += v * v
	}
	return d > farNear*farNear
}

// covers reports whether a chunk whose middle is at m is the piece's: one
// of the chunks its outline stands for.
func (p *farPiece) covers(m [3]float64) bool {
	for a := range 3 {
		if m[a] < float64(p.lo[a]) || m[a] >= float64(p.hi[a]) {
			return false
		}
	}
	return p.column(int(math.Floor(m[0])), int(math.Floor(m[2])))
}

// beaconHeight is how tall a beacon of the given size is drawn, in blocks,
// at a distance d from the camera, in a window h pixels high: its own size,
// or beaconPixels of a 720-pixel window if that is more.
func beaconHeight(size, d float64, h int) float64 {
	perPixel := 2 * d * math.Tan(fieldOfView*math.Pi/360) / float64(max(h, 1))
	return math.Max(size, beaconPixels*float64(max(h, 1))/720*perPixel)
}

// farCovers reports whether a chunk whose middle is at m is drawn this
// frame by a far piece's outline, not by itself.
func (s *scene) farCovers(m [3]float64) bool {
	for _, p := range s.farNow {
		if p.covers(m) {
			return true
		}
	}
	return false
}

// drawFar draws the outlines of the far pieces in view. They are drawn
// with the block material, their light in their colours; the fog round
// the Keep (farZone) is the shader's.
func (s *scene) drawFar(eye, ahead [3]float64, aspect float64) {
	for _, p := range s.farNow {
		if p.outline.VertexCount == 0 || !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, p.middle, p.radius) {
			continue
		}
		rl.DrawMesh(p.outline, s.material, p.at)
		s.drawn += int(p.outline.VertexCount) / 6 // faces, two triangles each
	}
}

// drawFarLights draws the lights of the far pieces in view, by night: added
// to what is behind them, dimmed by the fog round the Keep at their
// distance, and hidden by what stands in front.
func (s *scene) drawFarLights(eye, ahead [3]float64, aspect float64) {
	night := float64(s.day.look.Stars)
	if night < 0.02 || len(s.farNow) == 0 {
		return
	}
	lit := false
	for _, p := range s.farNow {
		if p.lights.VertexCount == 0 || !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, p.middle, p.radius) {
			continue
		}
		if !lit {
			if s.farLit.Maps == nil {
				s.farLit = rl.LoadMaterialDefault()
			}
			rl.DrawRenderBatchActive()
			rl.DisableDepthMask()
			rl.BeginBlendMode(rl.BlendAdditive)
			lit = true
		}
		d := math.Sqrt(sq(p.middle[0]-eye[0]) + sq(p.middle[1]-eye[1]) + sq(p.middle[2]-eye[2]))
		k := night * (1 - fogAt(keepFog, d))
		v := uint8(math.Min(1, k)*255 + 0.5)
		s.farLit.GetMap(rl.MapDiffuse).Color = rl.NewColor(v, v, v, 255)
		rl.DrawMesh(p.lights, s.farLit, p.at)
	}
	if lit {
		rl.DrawRenderBatchActive()
		rl.EndBlendMode()
		rl.EnableDepthMask()
	}
}

// fogAt is how much of a colour fog f takes at distance d, as the block
// shader works it out.
func fogAt(f fog, d float64) float64 {
	return math.Min(1, math.Max(0, (d-float64(f.start))/float64(f.end-f.start))) * float64(f.most)
}

// heartfireLight is how bright the Heartfire burns at an hour's night
// (0 by day to 1 at night): it burns day and night, and at night it is
// the brightest thing in the world (docs/keep.md "The Heartfire").
func heartfireLight(night float64) float64 { return 0.4 + 0.6*math.Min(1, math.Max(0, night)) }

// drawBeacons draws the far pieces' beacons that glow: a flickering flame
// and a soft glow facing the camera, at least beaconPixels high however far
// away, and by night a faint column of light over them; by day their
// smoke. They are drawn without fog. The flame is tested against the
// depth of what is drawn, so a hill in front hides it; the glow in the air
// over it is not.
func (s *scene) drawBeacons(lens rl.Camera3D) {
	now := rl.GetTime()
	for i := range s.far {
		b := s.far[i].beacon
		if b == nil || !(b.glow > 0) {
			continue
		}
		d := math.Sqrt(sq(b.at[0]-float64(lens.Position.X)) + sq(b.at[1]-float64(lens.Position.Y)) + sq(b.at[2]-float64(lens.Position.Z)))
		size := beaconHeight(b.size, d, rl.GetScreenHeight())
		if day := 1 - b.night; day > 0.02 {
			s.drawSmoke(lens, b, size, day, now)
		}
		s.glow()
		rl.DrawRenderBatchActive()
		rl.DisableDepthMask()
		rl.BeginBlendMode(rl.BlendAdditive)
		// The flame stands on its embers: tongues of fire one over the
		// other, each flickering on its own, round a white heart.
		f := float32(size)
		base := rl.NewVector3(float32(b.at[0]), float32(b.at[1]), float32(b.at[2]))
		c := b.colour
		c.A = uint8(float64(c.A) * math.Min(1, b.glow))
		up := func(k float32) rl.Vector3 { return rl.NewVector3(base.X, base.Y+f*k, base.Z) }
		for i, t := range flameTongues {
			flicker := float32(1 + 0.08*math.Sin(now*(6.1+float64(i)*2.3)+float64(i)))
			tc := rl.NewColor(t.colour.R, t.colour.G, t.colour.B, uint8(float32(c.A)*t.alpha))
			rl.DrawBillboard(lens, s.glowTex, up(t.rise*flicker), f*t.size*flicker, tc)
		}
		rl.DrawBillboard(lens, s.glowTex, up(0.5), f*3, rl.Fade(c, float32(0.1+0.25*b.night)*float32(c.A)/255))
		// The light in the air over it, the fire's glow on its own smoke and
		// the night air. It is behind what stands in front of the fire, as
		// the flame is: drawn over a tree or a roof it was an orange ball
		// that hung there with no fire.
		rl.DrawBillboard(lens, s.glowTex, up(1.3), f*4.5, rl.Fade(c, float32(0.05+0.5*b.night)*float32(c.A)/255))
		// By night, the column of light, high into the sky.
		if b.night > 0.02 {
			rl.DrawCylinder(up(0.3), f*0.12, f*0.04, beaconColumn, 8, rl.Fade(c, float32(0.12*b.night)))
		}
		rl.DrawRenderBatchActive()
		rl.EndBlendMode()
		rl.EnableDepthMask()
	}
}

// flameTongues are the Heartfire's flame, from its foot up: where each
// tongue's middle is and how big it is, in flame heights, its colour and
// how strong it is.
var flameTongues = []struct {
	rise, size, alpha float32
	colour            rl.Color
}{
	{0.3, 1.8, 1, rl.NewColor(255, 110, 36, 255)},
	{0.6, 1.4, 0.9, rl.NewColor(255, 156, 56, 255)},
	{0.95, 0.9, 0.8, rl.NewColor(255, 100, 36, 255)},
	{0.25, 0.8, 1, rl.NewColor(255, 236, 190, 255)}, // its white heart
}

// smokePuffs is how many puffs of smoke rise from a beacon by day, and
// smokeRise how many seconds each takes to rise and fade.
const (
	smokePuffs = 9
	smokeRise  = 24.0
)

// drawSmoke draws a beacon's smoke by day: grey puffs rising from the
// flame and drifting east with the wind, growing as they rise and fading
// out, lit by the hour. size is the flame's drawn size; day is how much of
// the day it is (0 to 1).
func (s *scene) drawSmoke(lens rl.Camera3D, b *farBeacon, size, day, t float64) {
	tex := s.puff()
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	tint := s.day.tint
	grey := func(v float32) uint8 { return uint8(min(1, max(0, v*tint[0]))*255 + 0.5) }
	for i := range smokePuffs {
		k := math.Mod(t/smokeRise+float64(i)/smokePuffs, 1)
		at := rl.NewVector3(
			float32(b.at[0]+k*size*1.6+math.Sin(t*0.3+float64(i))*size*0.08),
			float32(b.at[1]+size*0.6+k*size*4),
			float32(b.at[2]+k*size*0.4))
		a := float32(day * 0.55 * (1 - k) * math.Min(1, k*6))
		c := rl.NewColor(grey(0.42), grey(0.40), grey(0.38), 255)
		rl.DrawBillboard(lens, tex, at, float32(size*(0.8+k*2.2)), rl.Fade(c, a))
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

func sq(v float64) float64 { return v * v }

// keepFog is the fog round the Keep, of something that must be seen from
// every plot: it takes at most 45% of the fog's colour at 1200 blocks
// (docs/keep.md).
var keepFog = fog{airFog.color, airFog.start, 1200, 0.45}

// farZone is where the fog is keepFog, not the air's: within inner of the
// Keep's middle across the level, and fading back to the air's fog by
// outer. on is 0 with no Keep.
type farZone struct {
	x, z, inner, outer float32
	on                 bool
}

// keepZone is the fog zone round the Keep in land l: keepFog over the Crag
// and the Keep on it, back to the air's by the far side of its Chasm and
// its guardians.
func keepZone(l worldgen.Land) farZone {
	x, z, crag, whole, ok := l.KeepFar()
	if !ok {
		return farZone{}
	}
	return farZone{x: float32(x), z: float32(z), inner: float32(crag), outer: float32(whole + 24), on: true}
}

// setFarZone tells the block shader where the fog round the Keep is, or
// that there is none.
func (s *scene) setFarZone(z farZone) {
	s.zone = z
	if !z.on {
		z.outer = 0
	}
	rl.SetShaderValue(s.material.Shader, s.farZoneLoc, []float32{z.x, z.z, z.inner, z.outer}, rl.ShaderUniformVec4)
}

// skip says which blocks the Keep's outline leaves to its rounds: those
// of the towers with cones, all but their banners, which hang outside
// them.
func (k keepFarPlan) skip(x, y, z int, b world.BlockID) bool {
	return b != world.Banner && k.inRound != nil && k.inRound(x, y, z)
}

// setFarFog tells the block shader how much of the zone's fog to use this
// frame: by night, so the Keep's dark shape and lit windows stand on the
// night sky from every plot; by day none, so the Keep fades into the
// blue of the air with distance as the land does (aerial perspective);
// none under water, and less the deeper into a cavern.
func (s *scene) setFarFog(underwater bool, cave float32) {
	on := (float32(1) - cave) * min(1, s.day.look.Stars)
	if underwater || !s.zone.on {
		on = 0
	}
	rl.SetShaderValue(s.material.Shader, s.farFogLoc, []float32{keepFog.start, keepFog.end, keepFog.most, on}, rl.ShaderUniformVec4)
}

// keepFarPlan is the Keep's far piece in a land, before its outline is
// made: its box, its round columns and the Heartfire on it.
type keepFarPlan struct {
	piece  farPiece
	beacon farBeacon
	// rounds are the towers with cones, drawn smooth (keep.Rounds), in the
	// world; inRound says which blocks they stand for, the outline's Skip.
	rounds  []mesh.Round
	panels  []mesh.Panel
	inRound func(x, y, z int) bool
	// buried is the rock round the Keep's caverns (keepRock): the hall
	// and the wells' shafts in it are not seen from far away, so the
	// outline counts them as rock (#433).
	buried func(x, y, z int) (world.BlockID, bool)
	ok     bool
}

// keepFarOf plans the Keep's far piece in land l: the columns of chunks
// whose nearest point is within the reach of its Crag, from block
// keepFarFloor to the top of the world, with the Heartfire's beacon.
func keepFarOf(l worldgen.Land) keepFarPlan {
	x, z, crag, _, ok := l.KeepFar()
	if !ok {
		return keepFarPlan{}
	}
	r := float64(crag)
	p := newFarPieceBox([3]int{int(math.Floor(x - r)), keepFarFloor, int(math.Floor(z - r))},
		[3]int{int(math.Ceil(x + r)), world.WorldSizeY, int(math.Ceil(z + r))})
	// The box's middle across the level is the Keep's, for the columns.
	p.middle[0], p.middle[2] = x, z
	p.round = r
	k := keepFarPlan{piece: p, ok: true}
	plan := keep.MustShipped()
	base := float64(plan.Base())
	rounds := plan.Rounds()
	for _, r := range rounds {
		// Only the part in the piece's box: under it the chunks are drawn.
		m, ok := mesh.Round{X: x + r.X, Z: z + r.Z, Radius: r.Radius, Top: r.Top, Low: base + r.Low, High: base + r.High, Block: r.Block}.Clip(float64(p.lo[1]), float64(p.hi[1]))
		if ok {
			k.rounds = append(k.rounds, m)
		}
	}
	for _, q := range plan.Panels() {
		k.panels = append(k.panels, mesh.Panel{X: x + q.X, Z: z + q.Z, Out: q.Out, Wide: q.Wide, Low: base + q.Low, High: base + q.High, Block: q.Block})
	}
	in := keep.InRound(rounds)
	ix, iz, ib := int(math.Round(x)), int(math.Round(z)), int(base)
	k.inRound = func(bx, by, bz int) bool { return in(bx-ix, by-ib, bz-iz) }
	var rock keepRock
	rock.x, rock.z, rock.radius, rock.top, _, rock.ok = l.KeepHidden()
	if rock.ok {
		k.buried = func(bx, by, bz int) (world.BlockID, bool) {
			return world.CragRock, float64(by) < rock.top && math.Hypot(float64(bx)-rock.x, float64(bz)-rock.z) <= rock.radius
		}
	}
	if bx, by, bz, ok := l.KeepHeartfire(); ok {
		k.beacon = farBeacon{at: [3]float64{bx, by, bz}, colour: rl.NewColor(255, 156, 64, 255), size: 28}
	}
	return k
}

// farLook is the look a block of the Keep is counted as in its outline:
// shades that cannot be told apart far away are one.
func farLook(b world.BlockID) world.BlockID {
	switch b {
	case world.KeepStonePale, world.KeepStoneDark, world.MossStone, world.Flagstone:
		// Moss is not seen so far away, nor the courtyards' paving
		// from below.
		return world.KeepStone
	case world.CragRockDark:
		return world.CragRock
	}
	return b
}

// farLit says which blocks light the Keep's windows far away.
func farLit(b world.BlockID) bool { return b == world.LitWindow || b == world.Lantern }

// farLightColour is the colour of a lit face far away, and farLightFull
// the share of a cell's face that glows that makes it full.
var farLightColour = [3]uint8{255, 176, 96}

const farLightFull = 0.2

// keepFarMade is the Keep's outline and its lights, made from the world on
// a worker and sent to the graphics card on the main thread.
type keepFarMade struct {
	plan            keepFarPlan
	outline, lights mesh.Mesh
}

// makeKeepFar makes the Keep's outline and lights from the world, as it
// holds them now. It only reads the world.
func makeKeepFar(w *world.World, k keepFarPlan) keepFarMade {
	p := &k.piece
	o := mesh.Outline{Columns: p.column, Look: farLook, Surface: true, Lit: true, Skip: k.skip, Fill: true, Buried: k.buried}
	outline := mesh.SilhouetteOf(w, p.lo, p.hi, farCell, o)
	at := [3]float64{float64(p.lo[0]), float64(p.lo[1]), float64(p.lo[2])}
	outline.Append(mesh.Rounds(k.rounds, at))
	outline.Append(mesh.Panels(k.panels, at))
	return keepFarMade{
		plan:    k,
		outline: outline,
		lights:  mesh.FarLights(w, p.lo, p.hi, farCell, mesh.Outline{Columns: p.column}, farLit, farLightColour, farLightFull),
	}
}

// startKeepFar makes the Keep's far piece of land l on a worker. Like the
// first meshing of the land, it reads the world while it runs, so it is
// started with that meshing, and the land is not loaded until it is done
// (collectFar).
func (s *scene) startKeepFar(w *world.World, l worldgen.Land) bool {
	k := keepFarOf(l)
	if !k.ok {
		return false
	}
	job := make(chan keepFarMade, 1)
	go func() { job <- makeKeepFar(w, k) }()
	s.farJob = job
	return true
}

// collectFar takes the Keep's far piece when its worker is done, and sends
// it to the graphics card. It reports whether it did so this frame.
func (s *scene) collectFar() bool {
	if s.farJob == nil {
		return false
	}
	select {
	case m := <-s.farJob:
		s.farJob = nil
		p := m.plan.piece
		p.outline = upload(&m.outline)
		p.lights = upload(&m.lights)
		if m.plan.beacon.size > 0 {
			b := m.plan.beacon
			p.beacon = &b
		}
		s.addFar(p)
		return true
	default:
		return false
	}
}

// lightFar sets how bright the far pieces' beacons burn at this hour.
func (s *scene) lightFar() {
	night := float64(s.day.look.Stars)
	for i := range s.far {
		if b := s.far[i].beacon; b != nil {
			b.night = night
			b.glow = heartfireLight(night)
		}
	}
}

// addFar adds a far piece to the scene.
func (s *scene) addFar(p farPiece) { s.far = append(s.far, p) }

// dropFar forgets every far piece, as when the player leaves the land. A
// far piece still being made is waited for, as it reads the world, and
// dropped.
func (s *scene) dropFar() {
	if s.farJob != nil {
		<-s.farJob
		s.farJob = nil
	}
	for i := range s.far {
		if s.far[i].outline.VertexCount > 0 {
			gpumesh.Free(&s.far[i].outline)
		}
		if s.far[i].lights.VertexCount > 0 {
			gpumesh.Free(&s.far[i].lights)
		}
	}
	s.far, s.farNow = nil, nil
	if s.farLit.Maps != nil {
		unloadFarMaterial(s.farLit)
		s.farLit = rl.Material{}
	}
}

// A hook for the resource-lifetime test: raylib needs a graphics context,
// while the test only needs to see that the material is released once.
var unloadFarMaterial = rl.UnloadMaterial

// Kept as a function value so the resource lifecycle can be tested without
// asking raylib to unload a made-up texture without a graphics context.
var unloadFarTexture = rl.UnloadTexture

// dropFarGlow frees the glow shared by this land's beacons. Clear the handle
// too, so a cleared scene cannot reuse an unloaded texture.
func (s *scene) dropFarGlow() {
	if s.puffTex.ID != 0 {
		unloadFarTexture(s.puffTex)
		s.puffTex = rl.Texture2D{}
	}
	if s.glowTex.ID == 0 {
		return
	}
	unloadFarTexture(s.glowTex)
	s.glowTex = rl.Texture2D{}
}
