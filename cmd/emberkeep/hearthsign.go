package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Hearth on Your Land (#337): the hearth at the land's middle, with a
// small anvil beside it and a signpost that says "Hearth". Used, with Tab
// beside it as the prompt says, it opens the Hearth station. The signpost
// and the anvil are drawn by the game only: they are not blocks, and
// nothing walks into them.

// hearthSignOffset and hearthAnvilOffset are where the signpost and the
// anvil stand from the hearth's middle, in blocks: on its brick floor,
// outside the ring of stones.
var (
	hearthSignOffset  = [2]float64{3.2, -1.4}
	hearthAnvilOffset = [2]float64{-3.0, 1.2}
)

// hearthSignSeen is how near the signpost's word shows, in blocks.
const hearthSignSeen = 28.0

// hearthSign gives where the keeper's hearth's signpost stands (the
// middle of its foot), and false off the land.
func (g *game) hearthSign() ([3]float64, bool) {
	if g.at.realm != proto.Land {
		return [3]float64{}, false
	}
	x, z := g.land.Grid().Centre(hexgrid.Place(me))
	return [3]float64{x + hearthSignOffset[0], float64(g.land.Ground(int(x), int(z))), z + hearthSignOffset[1]}, true
}

// hearthProps is where the signpost and the anvil are drawn.
type hearthProps struct {
	sign, anvil [3]float64
	show        bool
}

// hearthPropsNow gives where the signpost and the anvil are now.
func (g *game) hearthPropsNow() hearthProps {
	sign, ok := g.hearthSign()
	if !ok {
		return hearthProps{}
	}
	anvil := sign
	anvil[0] += hearthAnvilOffset[0] - hearthSignOffset[0]
	anvil[2] += hearthAnvilOffset[1] - hearthSignOffset[1]
	return hearthProps{sign: sign, anvil: anvil, show: true}
}

var (
	signWood  = rl.NewColor(0x8A, 0x5A, 0x32, 0xFF)
	signDark  = rl.NewColor(0x5C, 0x3B, 0x22, 0xFF)
	anvilIron = rl.NewColor(0x4A, 0x4C, 0x52, 0xFF)
	anvilTop  = rl.NewColor(0x6A, 0x6D, 0x74, 0xFF)
)

// drawHearthProps draws the signpost (a post with a board, a gold flame
// on it) and the anvil (a stone foot and an iron top) in the 3D scene.
func drawHearthProps(h hearthProps) {
	if !h.show {
		return
	}
	v := func(p [3]float64, dx, dy, dz float32) rl.Vector3 {
		return rl.NewVector3(float32(p[0])+dx, float32(p[1])+dy, float32(p[2])+dz)
	}
	s := h.sign
	rl.DrawCube(v(s, 0, 1.1, 0), 0.22, 2.2, 0.22, signWood)
	rl.DrawCube(v(s, 0, 2.1, 0), 1.6, 0.7, 0.14, signWood)
	rl.DrawCubeWires(v(s, 0, 2.1, 0), 1.6, 0.7, 0.14, signDark)
	for _, side := range []float32{-0.09, 0.09} {
		rl.DrawSphere(v(s, -0.45, 2.08, side), 0.16, ui.Gold)
		rl.DrawCylinderEx(v(s, -0.45, 2.16, side), v(s, -0.45, 2.42, side), 0.13, 0.01, 8, ui.Gold)
	}
	a := h.anvil
	rl.DrawCube(v(a, 0, 0.35, 0), 0.6, 0.7, 0.6, signDark)
	rl.DrawCube(v(a, 0, 0.85, 0), 1.3, 0.3, 0.55, anvilIron)
	rl.DrawCube(v(a, 0, 1.03, 0), 1.1, 0.06, 0.45, anvilTop)
	rl.DrawCube(v(a, 0.75, 0.88, 0), 0.3, 0.18, 0.3, anvilIron)
}

// drawHearthWord draws "Hearth" over the signpost's board when it is in
// view and near, in cream on a dark plate.
func (s *scene) drawHearthWord(g *game, cam *flycam.Camera) {
	at, ok := g.hearthSign()
	if !ok {
		return
	}
	top := [3]float64{at[0], at[1] + 2.7, at[2]}
	fx, fy, fz := cam.Forward()
	dx, dy, dz := top[0]-float64(cam.X), top[1]-float64(cam.Y), top[2]-float64(cam.Z)
	if dx*float64(fx)+dy*float64(fy)+dz*float64(fz) <= 0 || dx*dx+dy*dy+dz*dz > hearthSignSeen*hearthSignSeen {
		return
	}
	k := s.hud
	p := rl.GetWorldToScreen(rl.NewVector3(float32(top[0]), float32(top[1]), float32(top[2])), sparLens(cam))
	x, y := p.X/k.Scale(), p.Y/k.Scale()
	const word = "Hearth"
	w := k.Measure(word, ui.Body, ui.Strong) + 16
	r := ui.Rect{X: x - w/2, Y: y - 26, W: w, H: 24}
	k.Box(r, fadedBy(ui.Panel, 0.85), fadedBy(ui.Gold, 0.8), 1)
	k.LabelIn(r, word, ui.Body, ui.Strong, ui.Cream)
}
