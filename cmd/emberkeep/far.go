package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The far view (#368 part 6, docs/keep.md "The far view"). Something that
// must be seen from every plot, such as the Keep, is a far piece: past
// farNear blocks from the camera it is drawn as its coarse outline
// (mesh.Silhouette) under its own, lighter fog, and its chunks are not
// drawn. A beacon on it, such as the Heartfire, is drawn as a bright glow
// that fog does not dim, hidden only by what stands in front of it. The
// rest of the land is drawn as before.

const (
	// farNear is how far from the camera, in blocks, a far piece starts to
	// be drawn as its outline.
	farNear = 256
	// farCell is the size of an outline's cells, in blocks (2 m).
	farCell = 4
	// beaconPixels is the least height of a beacon on the screen, in
	// pixels of a 720-pixel-high window, however far away it is.
	beaconPixels = 8
)

// farPiece is one thing drawn far away by its outline.
type farPiece struct {
	lo, hi  [3]int     // the box of blocks it covers; hi is not in it
	middle  [3]float64 // the box's middle, in blocks
	radius  float64    // from the middle to the box's corners
	outline rl.Mesh
	at      rl.Matrix
	fog     fog // its own fog, lighter than the air's
	beacon  *farBeacon
}

// farBeacon is a light seen from far away: a bright glow and a faint column
// of light over it, drawn without fog. glow is how bright it is now, from 0
// (not drawn) to 1.
type farBeacon struct {
	at     [3]float64
	colour rl.Color
	size   float64 // the glow's height up close, in blocks
	glow   float64
}

// heartDemoPlan is the part of -far-demo prepared before background
// meshing starts. Preparing it changes the world; making its far piece
// later only reads the world and uses the graphics card.
type heartDemoPlan struct {
	lo, hi [3]int
	beacon farBeacon
}

// newFarPiece makes a far piece of the blocks in the box from lo to hi as
// the world holds them now, with its own fog. The box grows to whole
// chunks, so that its outline stands for exactly the chunks it hides.
// Call it again when its blocks change.
func newFarPiece(w *world.World, lo, hi [3]int, f fog) farPiece {
	p := newFarPieceBox(lo, hi)
	m := mesh.Silhouette(w, p.lo, p.hi, farCell)
	p.fog, p.outline = f, upload(&m)
	p.at = rl.MatrixTranslate(float32(p.lo[0]), float32(p.lo[1]), float32(p.lo[2]))
	return p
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
	return p
}

// far reports whether the piece is drawn by its outline from eye: whether
// its nearest point is farther than farNear.
func (p *farPiece) far(eye [3]float64) bool {
	d := 0.0
	for a := range 3 {
		v := math.Max(float64(p.lo[a])-eye[a], math.Max(0, eye[a]-float64(p.hi[a])))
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
	return true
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

// drawFar draws the outlines of the far pieces in view, each under its own
// fog, then puts the air's fog f back.
func (s *scene) drawFar(eye, ahead [3]float64, aspect float64, f fog) {
	if len(s.farNow) == 0 {
		return
	}
	shader := s.material.Shader
	for _, p := range s.farNow {
		if p.outline.VertexCount == 0 || !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, p.middle, p.radius) {
			continue
		}
		rl.SetShaderValue(shader, s.fogRange, []float32{p.fog.start, p.fog.end, p.fog.most}, rl.ShaderUniformVec3)
		rl.DrawMesh(p.outline, s.material, p.at)
		s.drawn += int(p.outline.VertexCount) / 6
	}
	rl.SetShaderValue(shader, s.fogRange, []float32{f.start, f.end, f.most}, rl.ShaderUniformVec3)
}

// drawBeacons draws the far pieces' beacons that glow: a soft glow facing
// the camera, at least beaconPixels high however far away, and a faint
// column of light over it. They are drawn without fog and tested against
// the depth of what is drawn, so a hill in front hides them.
func (s *scene) drawBeacons(lens rl.Camera3D) {
	lit := false
	for i := range s.far {
		b := s.far[i].beacon
		if b == nil || !(b.glow > 0) {
			continue
		}
		if !lit {
			if s.glowTex.ID == 0 {
				img := rl.GenImageGradientRadial(64, 64, 0, rl.White, rl.Blank)
				s.glowTex = rl.LoadTextureFromImage(img)
				rl.UnloadImage(img)
			}
			rl.DrawRenderBatchActive()
			rl.BeginBlendMode(rl.BlendAdditive)
			lit = true
		}
		d := math.Sqrt(sq(b.at[0]-float64(lens.Position.X)) + sq(b.at[1]-float64(lens.Position.Y)) + sq(b.at[2]-float64(lens.Position.Z)))
		size := float32(beaconHeight(b.size, d, rl.GetScreenHeight()))
		at := rl.NewVector3(float32(b.at[0]), float32(b.at[1]), float32(b.at[2]))
		c := b.colour
		c.A = uint8(float64(c.A) * math.Min(1, b.glow))
		rl.DrawBillboard(lens, s.glowTex, at, size*2.5, rl.Fade(c, 0.45)) // the soft glow
		rl.DrawBillboard(lens, s.glowTex, at, size, c)                    // the flame's light
		// The column of light, as tall as the sky over it.
		top := float32(world.WorldSizeY) - at.Y
		if top > 0 {
			rl.DrawCylinder(at, size*0.12, size*0.04, top, 8, rl.Fade(c, 0.12))
		}
	}
	if lit {
		rl.DrawRenderBatchActive()
		rl.EndBlendMode()
	}
}

func sq(v float64) float64 { return v * v }

// keepFog is the fog of something that must be seen from every plot: it
// takes at most 45% of the fog's colour at 1200 blocks (docs/keep.md).
var keepFog = fog{airFog.color, airFog.start, 1200, 0.45}

// addFar adds a far piece to the scene.
func (s *scene) addFar(p farPiece) { s.far = append(s.far, p) }

// dropFar forgets every far piece, as when the player leaves the land.
func (s *scene) dropFar() {
	for i := range s.far {
		if s.far[i].outline.VertexCount > 0 {
			gpumesh.Free(&s.far[i].outline)
		}
	}
	s.far, s.farNow = nil, nil
}

// Kept as a function value so the resource lifecycle can be tested without
// asking raylib to unload a made-up texture without a graphics context.
var unloadFarTexture = rl.UnloadTexture

// dropFarGlow frees the glow shared by this land's beacons. Clear the handle
// too, so a cleared scene cannot reuse an unloaded texture.
func (s *scene) dropFarGlow() {
	if s.glowTex.ID == 0 {
		return
	}
	unloadFarTexture(s.glowTex)
	s.glowTex = rl.Texture2D{}
}

// farDemo is -far-demo: the middle hexagon of the Heart is drawn as a far
// piece, with a stand-in tower and a beacon on it, to check the far view
// before the Keep is built.
var farDemo bool

// prepareHeartDemo builds -far-demo's stand-in tower in the client's world.
// It must finish before any background meshing reads that world.
func prepareHeartDemo(w *world.World, l worldgen.Land) heartDemoPlan {
	g := l.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	// A stand-in for the Keep's highest tower, in this game's own copy of
	// the world only: 24 blocks square and 160 tall, north of the hearth.
	x0, z0 := int(hx)-12, int(hz)-60
	top := l.Ground(int(hx), int(hz)) + 160
	for x := x0; x < x0+24; x++ {
		for z := z0; z < z0+24; z++ {
			for y := l.Ground(x, z) - 4; y < top; y++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	lo := [3]int{int(hx - g.Side), worldgen.Lift, int(hz - g.Across()/2)}
	hi := [3]int{int(hx + g.Side), world.WorldSizeY, int(hz + g.Across()/2)}
	return heartDemoPlan{
		lo: lo,
		hi: hi,
		beacon: farBeacon{
			at:     [3]float64{float64(x0 + 12), float64(top) + 4, float64(z0 + 12)},
			colour: rl.NewColor(255, 170, 80, 255),
			size:   6,
			glow:   1,
		},
	}
}

// piece makes the prepared demo's GPU outline once the window is ready.
func (d *heartDemoPlan) piece(w *world.World) farPiece {
	p := newFarPiece(w, d.lo, d.hi, keepFog)
	p.beacon = &d.beacon
	return p
}
