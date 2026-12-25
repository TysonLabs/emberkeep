package main

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/smallmap"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The small map at the top right of the HUD: north up, one pixel a
// column, the player's arrow in the middle turning with them, and the
// hearth and friends as marks, pinned to the rim when they are beyond it.
// See "HUD" in docs/ui.md, issues #68, #79 and #165. The picture is worked
// out in cmd/internal/smallmap.

const (
	smallSide  = 160     // the frame, square, 16 px (hudMargin) from the top and right
	smallInset = ui.Grid // between the frame and the picture
	smallArrow = 14      // the player's arrow, tip to back
	smallDot   = 4       // a friend's dot, radius
	smallHome  = 6       // the hearth's diamond, middle to corner
	smallPin   = 10      // a mark pinned to the rim, tip to back
	smallEdge  = 1.5     // the dark edge round each mark
	// smallPinReach is the furthest point of a pinned mark's dark edge
	// from its centre: the tip of smallPointer's outer triangle.
	smallPinReach = (smallPin + 3*smallEdge) * 0.6
)

// smallView is what the scene keeps of the small map: the picture, its
// texture, and the world it was made in.
type smallView struct {
	m       smallmap.Map
	tex     rl.Texture2D
	entered int // the game's entered when m was started
}

func (v *smallView) unload() {
	if v.tex.ID != 0 {
		rl.UnloadTexture(v.tex)
		v.tex = rl.Texture2D{}
	}
}

// upload sends the picture to its texture, making the texture the first
// time.
func (v *smallView) upload() {
	if v.tex.ID == 0 {
		img := rl.GenImageColor(smallmap.Side, smallmap.Side, color.RGBA{})
		v.tex = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		// Smooth, so the picture slides under the player between builds
		// and its 128 columns fill the frame evenly.
		rl.SetTextureFilter(v.tex, rl.FilterBilinear)
	}
	rl.UpdateTexture(v.tex, v.m.Pixels)
}

// smallMapShown says whether the small map shows: in fighting mode and in
// build mode, but not with the game menu open, and only on the land: not
// in the training grounds or the workshop (nor, when they come, in
// dungeons), and not on the way between two worlds.
func (g *game) smallMapShown() bool {
	return g.at.realm == proto.Land && !g.busy() && !g.menu.open
}

// planSmallMap places the small map's frame at the top right of a screen
// w design units wide.
func planSmallMap(w float32) ui.Rect {
	return ui.Rect{X: w - hudMargin - smallSide, Y: hudMargin, W: smallSide, H: smallSide}
}

// smallPlace gives where a thing dx, dz blocks from the player is drawn
// in the picture pic, in design units, and whether it lies beyond the
// edge and is pinned to the rim. A pinned mark keeps inside the picture.
func smallPlace(pic ui.Rect, dx, dz float64) (x, y float32, out bool) {
	per := float64(pic.W) / smallmap.Across // design units a block
	half := (float64(pic.W)/2 - smallPinReach) / per
	px, pz, out := smallmap.Place(dx, dz, half)
	return pic.X + pic.W/2 + float32(px*per), pic.Y + pic.H/2 + float32(pz*per), out
}

// drawSmallMap builds the picture again when it is due and draws the map.
// dt is the seconds since the last frame.
func (s *scene) drawSmallMap(g *game, dt float64) {
	v := &s.small
	if v.entered != g.entered {
		v.m.Reset() // another world: nothing of the last one holds
		v.entered = g.entered
	}
	x, z := g.player.Pos[0], g.player.Pos[2]
	if v.m.Update(g.valley, x, z, dt) {
		v.upload()
	}
	k := s.hud
	r := planSmallMap(k.W())
	k.Panel(r)
	if !v.m.Built() {
		return
	}
	pic := r.Inset(smallInset)
	sc := k.Scale()
	// The player's place in the picture, in pixels: the centre column's
	// west and north edges are at Side/2.
	c := v.m.Centre()
	u := float32(x-float64(c[0])) + smallmap.Side/2
	w := float32(z-float64(c[1])) + smallmap.Side/2
	src := rl.NewRectangle(u-smallmap.Across/2, w-smallmap.Across/2, smallmap.Across, smallmap.Across)
	dst := rl.NewRectangle(pic.X*sc, pic.Y*sc, pic.W*sc, pic.H*sc)
	rl.DrawTexturePro(v.tex, src, dst, rl.Vector2{}, 0, rl.White)

	// The hearth, then friends, then the player over them.
	hx, hz := g.land.Grid().Centre(hexgrid.Place(me))
	if px, py, out := smallPlace(pic, hx-x, hz-z); out {
		smallPinMark(sc, px, py, hx-x, hz-z, ui.Copper)
	} else {
		smallDiamond(sc, px, py, ui.Copper)
	}
	for _, o := range g.others {
		dx, dz := o.shown[0]-x, o.shown[2]-z
		if px, py, out := smallPlace(pic, dx, dz); out {
			smallPinMark(sc, px, py, dx, dz, ui.Cream)
		} else {
			rl.DrawCircleV(rl.NewVector2(px*sc, py*sc), (smallDot+smallEdge)*sc, ui.Ground)
			rl.DrawCircleV(rl.NewVector2(px*sc, py*sc), smallDot*sc, ui.Cream)
		}
	}
	s.drawMapDoors(g, pic)  // quest_lasting.go
	s.drawQuestStar(g, pic) // #464
	sin, cos := math.Sincos(g.turned)
	smallPointer(sc, pic.X+pic.W/2, pic.Y+pic.H/2, float32(cos), float32(sin), smallArrow, ui.Gold)
}

// smallPinMark draws a mark pinned to the rim at (x, y), pointing the way
// dx, dz to what it stands for.
func smallPinMark(sc, x, y float32, dx, dz float64, c color.RGBA) {
	l := math.Hypot(dx, dz)
	smallPointer(sc, x, y, float32(dx/l), float32(dz/l), smallPin, c)
}

// smallPointer draws a pointed mark of length long round (x, y), in
// design units, pointing along (fx, fy), with a dark edge.
func smallPointer(sc, x, y, fx, fy, long float32, c color.RGBA) {
	shape := func(long, wide float32, c color.RGBA) {
		tip := rl.NewVector2((x+fx*long*0.6)*sc, (y+fy*long*0.6)*sc)
		bx, by := x-fx*long*0.4, y-fy*long*0.4
		a := rl.NewVector2((bx-fy*wide/2)*sc, (by+fx*wide/2)*sc)
		b := rl.NewVector2((bx+fy*wide/2)*sc, (by-fx*wide/2)*sc)
		rl.DrawTriangle(tip, a, b, c)
		rl.DrawTriangle(tip, b, a, c) // one of the two windings is drawn
	}
	shape(long+3*smallEdge, long*0.8+2*smallEdge, ui.Ground)
	shape(long, long*0.8, c)
}

// smallDiamond draws the hearth's mark at (x, y): a diamond with a dark
// edge.
func smallDiamond(sc, x, y float32, c color.RGBA) {
	diamond := func(r float32, c color.RGBA) {
		n, e := rl.NewVector2(x*sc, (y-r)*sc), rl.NewVector2((x+r)*sc, y*sc)
		s, w := rl.NewVector2(x*sc, (y+r)*sc), rl.NewVector2((x-r)*sc, y*sc)
		for _, t := range [][3]rl.Vector2{{n, w, s}, {n, s, e}, {n, s, w}, {n, e, s}} {
			rl.DrawTriangle(t[0], t[1], t[2], c) // one of the two windings is drawn
		}
	}
	diamond(smallHome+smallEdge*1.5, ui.Ground)
	diamond(smallHome, c)
}
