package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// How a small thing looks before it is on a build: its picture in the
// Build Library and on the bar, and its ghost where a click would put it.
// Both are drawn from the faces of its own piece, in its own colours with
// a plain shade for each side, so they need no light and no shader.

// smallFace is one face of a piece, from its anchor voxel, in voxels.
type smallFace struct {
	at     [4][3]float32
	colour rl.Color
}

// sideShade is how light each side of a small thing is drawn, in the
// order of detail.Sides: the front is lighter than the back.
var sideShade = [6]float32{0.80, 0.72, 1, 0.55, 0.90, 0.68}

// smallFaces gives the faces of a kind's piece, or none when the game has
// no such piece.
func smallFaces(s *fitting.Spec, half bool) []smallFace {
	lib, err := detail.ShippedPieces()
	if err != nil {
		return nil
	}
	p := lib.Piece(s.Piece)
	if p == nil {
		return nil
	}
	quads := p.Quads(half)
	out := make([]smallFace, 0, len(quads))
	for _, q := range quads {
		side := &detail.Sides[q.Side]
		def, shade := q.Mat.Def(), sideShade[q.Side]
		if def.Glow {
			shade = 1
		}
		f := smallFace{colour: rl.NewColor(uint8(float32(def.RGB[0])*shade), uint8(float32(def.RGB[1])*shade), uint8(float32(def.RGB[2])*shade), 255)}
		for i := range f.at {
			for a := range f.at[i] {
				f.at[i][a] = float32(int(q.At[a]) - s.Anchor[a])
			}
			if i == 1 || i == 2 {
				f.at[i][side.RightAxis] += float32(q.W)
			}
			if i >= 2 {
				f.at[i][side.UpAxis] += float32(q.H)
			}
		}
		if sum(side.Right)*sum(side.Up) < 0 {
			f.at[1], f.at[3] = f.at[3], f.at[1] // counter-clockwise from outside
		}
		out = append(out, f)
	}
	return out
}

// sum adds up the parts of a direction along one axis: 1 or -1.
func sum(v [3]int) int { return v[0] + v[1] + v[2] }

// smallPoint gives where a point of a piece, in voxels from its anchor
// voxel, is in the world, in blocks: flipped, then turned, as
// fitting.Spec.Box has it.
func smallPoint(p [3]float32, home [3]int, f world.Fitting) (out [3]float32) {
	if f.Mirror {
		p[0] = 1 - p[0]
	}
	for range f.Turn & 3 {
		p[0], p[2] = 1-p[2], p[0]
	}
	for a := range out {
		out[a] = float32(home[a]) + (float32(f.At[a])+p[a])/world.Voxels
	}
	return out
}

// ghostCorners gives where the corners of a face are in the world, in the
// order that shows it from outside.
func ghostCorners(face smallFace, home [3]int, f world.Fitting) (v [4]rl.Vector3) {
	for i := range v {
		p := smallPoint(face.at[i], home, f)
		v[i] = rl.NewVector3(p[0], p[1], p[2])
	}
	if f.Mirror {
		v[1], v[3] = v[3], v[1] // a flip turns a face inside out
	}
	return v
}

// draw draws the ghost: the thing itself, see-through, and washed in
// danger orange when it cannot go there. It must be called with nothing
// waiting to be drawn, inside the 3D view.
func (g *smallGhost) draw() {
	for _, f := range smallFaces(g.spec, true) {
		c := f.colour
		if g.refused {
			mix := func(v, to uint8) uint8 { return uint8((int(v) + 2*int(to)) / 3) }
			c = rl.NewColor(mix(c.R, refusedOrange.R), mix(c.G, refusedOrange.G), mix(c.B, refusedOrange.B), 255)
		}
		c.A = 170
		v := ghostCorners(f, g.home, g.f)
		rl.DrawTriangle3D(v[0], v[1], v[2], c)
		rl.DrawTriangle3D(v[0], v[2], v[3], c)
	}
	rl.DrawRenderBatchActive()
	line := rl.White
	if g.refused {
		line = refusedOrange
	}
	frameOf(g.spec, g.home, g.f, g.refused).draw(shade(line, 150), 0)
}

// smallPixels is how wide and tall the picture of a small thing is: the
// Library shows it at 88, and at up to 3 times that on a large screen.
const smallPixels = 192

// smallPictures are the pictures made so far, by kind. They are kept: the
// catalogue has tens of kinds.
type smallPictures map[world.FittingID]rl.RenderTexture2D

// smallPics are the pictures of this game's one window.
var smallPics = smallPictures{}

// pieceView gives the camera for the picture of a piece that fills the box
// from lo to hi: in front of it, a little to the left and above, so that
// all of it is in view.
func pieceView(lo, hi [3]float32) (eye, at [3]float32) {
	var radius float64
	for a := range at {
		at[a] = (lo[a] + hi[a]) / 2
		radius += float64(hi[a]-lo[a]) * float64(hi[a]-lo[a])
	}
	dist := math.Sqrt(radius) / 2 / math.Sin(thumbFov/2*math.Pi/180) * 1.02
	dir := [3]float64{-0.55, 0.45, 1}
	n := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	for a := range eye {
		eye[a] = at[a] + float32(dir[a]/n*dist)
	}
	return eye, at
}

// prepareSmall makes the pictures that the bar and the open Library need
// and that are not made yet, a few a frame. It must be called outside any
// other drawing mode.
func (s *scene) prepareSmall(g *game) {
	want := g.bar[:]
	if g.library.open && g.library.tab == libSmall {
		want = append(want[:len(want):len(want)], g.libraryItems(libSmall)...)
	}
	if g.at.menu {
		for _, c := range ideas { // the Guide's cards
			if spec := ideaSmall(c); spec != nil {
				want = append(want[:len(want):len(want)], proto.BarSlot{Kind: proto.BarFitting, Index: int(spec.ID)})
			}
		}
	}
	made := 0
	for _, b := range want {
		if b.Kind != proto.BarFitting || made == thumbsPerFrame {
			continue
		}
		spec := smallKinds().Spec(world.FittingID(b.Index))
		if spec == nil {
			continue
		}
		if _, ok := smallPics[spec.ID]; ok {
			continue
		}
		smallPics[spec.ID] = drawSmall(spec)
		made++
	}
}

// pictureFaces gives the corners of the faces of a kind as its picture shows
// it, turned to its best side (fitting.Spec.PictureTurn), and the box they
// fill, all in blocks.
func pictureFaces(spec *fitting.Spec) (faces []smallFace, lo, hi [3]float32) {
	f := world.Fitting{ID: spec.ID, Turn: spec.PictureTurn()}
	from, to := spec.Box([3]int{}, f)
	for a := range lo {
		lo[a], hi[a] = float32(from[a])/world.Voxels, float32(to[a])/world.Voxels
	}
	faces = smallFaces(spec, false)
	for i := range faces {
		for c, p := range faces[i].at {
			faces[i].at[c] = smallPoint(p, [3]int{}, f)
		}
	}
	return faces, lo, hi
}

// drawSmall draws the picture of a small thing into a new texture.
func drawSmall(spec *fitting.Spec) rl.RenderTexture2D {
	faces, lo, hi := pictureFaces(spec)
	eye, at := pieceView(lo, hi)
	tex := rl.LoadRenderTexture(smallPixels, smallPixels)
	rl.SetTextureFilter(tex.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(tex)
	rl.ClearBackground(rl.Blank)
	rl.BeginMode3D(rl.Camera3D{
		Position: rl.NewVector3(eye[0], eye[1], eye[2]), Target: rl.NewVector3(at[0], at[1], at[2]),
		Up: rl.NewVector3(0, 1, 0), Fovy: thumbFov, Projection: rl.CameraPerspective,
	})
	rl.DisableBackfaceCulling()
	for _, f := range faces {
		v := func(i int) rl.Vector3 { return rl.NewVector3(f.at[i][0], f.at[i][1], f.at[i][2]) }
		rl.DrawTriangle3D(v(0), v(1), v(2), f.colour)
		rl.DrawTriangle3D(v(0), v(2), v(3), f.colour)
	}
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EndMode3D()
	rl.EndTextureMode()
	return tex
}

// smallPicture gives a slot's drawing of a small thing: its picture, or
// nothing until it is made.
func (s *scene) smallPicture(spec *fitting.Spec) func(rl.Rectangle) {
	tex, ok := smallPics[spec.ID]
	return func(box rl.Rectangle) {
		if ok {
			// A texture drawn to is upside down.
			rl.DrawTexturePro(tex.Texture, rl.NewRectangle(0, 0, smallPixels, -smallPixels), box, rl.NewVector2(0, 0), 0, rl.White)
		}
	}
}
