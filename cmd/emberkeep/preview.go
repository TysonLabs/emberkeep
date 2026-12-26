package main

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The build preview (#280): before a place, a faint ghost of the exact
// cells it will fill, in cream with a gold edge (#637); before a break, a frame
// round the exact cells it will take. What would be refused (into a body,
// off the player's own land, out of reach) shows in danger orange. Both
// come from game.plan, the function the edit itself uses.

// refusedOrange is the colour of an edit that would be refused: design's
// danger orange, #FF5A1F (#280, decision 5).
var refusedOrange = rl.NewColor(0xFF, 0x5A, 0x1F, 0xFF)

// ghostCream and ghostGold are the fill and the edge of what may be placed,
// the same for a block, a small thing and a copy (#637).
var (
	ghostCream = rl.Color(ui.Cream)
	ghostGold  = rl.NewColor(0xF5, 0xC4, 0x51, 0xFF)
)

// preview is what the next break and the next place will do, to draw over
// the world.
type preview struct {
	breaks      [][3]int // the cells a break will take
	breakRefuse [][3]int // the cells a break would take but may not
	places      [][3]int // the cells a place will fill
	placeRefuse [][3]int // the cells a place would fill but may not, or all of them when it is refused
	block       world.BlockID
	paint       bool     // it paints: shown in the paint's colour
	colour      rl.Color // the paint's: its side's average, including a custom block
	// copy is the copy a place puts down while planning, drawn as a ghost
	// in its own colours (ghost.go); places then only outlines its cells.
	copy *copyGhost
	// small is the small thing in hand where a click would put it,
	// taking the ones a left click takes, and why the line that says what
	// is wrong with the place aimed at (smallthings.go).
	small  *fittingGhost // drawn by scene.drawFittingGhost
	edge   smallFrame    // round small
	taking []smallFrame
	why    string
	pop    smallPop
	// With the Tiny brush: the small cube a place adds and the one a break
	// takes, each with whether it would be refused.
	pieces []pieceMark
}

// pieceMark is one small cube of the Tiny brush's preview.
type pieceMark struct {
	box            build.Box
	place, refused bool
}

// smallFrame is the frame round a small thing that a click takes, in
// voxels.
type smallFrame struct {
	lo, hi  [3]int
	refused bool
}

// frameOf gives the frame round a small thing of the world.
func frameOf(s *fitting.Spec, home [3]int, f world.Fitting, refused bool) smallFrame {
	lo, hi := s.Box(home, f)
	return smallFrame{lo: lo, hi: hi, refused: refused}
}

// maxFrames is the most small things a brush's break frames.
const maxFrames = 64

// preview gives what to draw for what is aimed at, or nil for nothing: in
// fighting mode, and with nothing pointed at. It shows what a click of each
// button would do.
func (g *game) preview() *preview {
	if g.mode == fighting {
		return nil
	}
	var pv *preview
	if g.paint {
		pv = g.paintPreview()
	} else {
		pv = g.blockPreview()
	}
	if pv == nil {
		pv = new(preview)
	}
	pv.pop = g.smallPop
	if s, first := g.smallFirst(); first && !g.chip && !g.paint {
		// The left button takes it, and no block behind it.
		pv.breaks, pv.breakRefuse, pv.taking = nil, nil, []smallFrame{frameOf(s.spec, s.home, s.f, !s.near || !g.may(s.home[0], s.home[1], s.home[2]))}
		pv.pieces = slices.DeleteFunc(pv.pieces, func(m pieceMark) bool { return !m.place })
	}
	if p, ok := g.smallSpot(); ok && !g.chip && !g.paint {
		pv.why = p.why
		pv.small = &fittingGhost{Home: p.home, Fitting: p.f, Refused: p.why != ""}
		pv.edge = frameOf(p.spec, p.home, p.f, p.why != "")
	}
	if pv.empty() {
		return nil
	}
	return pv
}

// placing gives the ghost of the small thing in hand for scene.placing, or
// nil; also of no preview.
func (p *preview) placing() *fittingGhost {
	if p == nil {
		return nil
	}
	return p.small
}

// empty reports whether there is nothing to draw.
func (p *preview) empty() bool {
	return len(p.breaks)+len(p.breakRefuse)+len(p.places)+len(p.placeRefuse)+len(p.pieces)+len(p.taking) == 0 &&
		p.copy == nil && p.small == nil && p.pop.left <= 0
}

// blockPreview is the preview of the blocks a click takes or places, or
// nil: while chipping (a chip takes no whole blocks), with a small thing in
// hand (it breaks no blocks) and with nothing aimed at.
func (g *game) blockPreview() *preview {
	if g.chip || !g.target.aimed() || g.smallInHand() != nil {
		return nil
	}
	far := !g.reachable()
	pv := &preview{block: g.block()}
	if g.planning() {
		// The ghost of the whole copy, where the place would put it.
		shape, _ := g.planShape()
		if shape == nil {
			return nil
		}
		pv.block = shape.Block
		plan := build.StampPlan(g.valley, shape, g.planCopy(), g.rules(shape.Fittings > 0))
		cells, barred := plan.Cells, plan.Barred
		if far {
			pv.placeRefuse = append(cells, barred...)
		} else {
			pv.places, pv.placeRefuse = cells, barred
			pv.copy = &copyGhost{shape: shape, copy: g.planCopy(), cells: cells}
		}
		return pv
	}
	if g.target.tiny {
		t := g.target
		pv.pieces = []pieceMark{
			{box: t.piece.CubeBox(g.brush), refused: far || !g.may(t.hit[0], t.hit[1], t.hit[2])},
			{box: t.ahead.CubeBox(g.brush), place: true, refused: far || !g.piecesFit(t.ahead, pv.block)},
		}
		return pv
	}
	if p, _, ok := g.plan(buildBreak); ok {
		if far {
			pv.breakRefuse = append(p.Cells, p.Barred...)
		} else {
			pv.breaks, pv.breakRefuse = p.Cells, p.Barred
			for _, c := range p.Cells {
				for _, f := range g.valley.Fittings(c[0], c[1], c[2]) {
					if s := smallKinds().Spec(f.ID); s != nil && len(pv.taking) < maxFrames {
						pv.taking = append(pv.taking, frameOf(s, c, f, false)) // they go with the blocks
					}
				}
			}
		}
	}
	if p, _, ok := g.plan(buildPlace); ok {
		left := append(p.Barred, p.Held...) // what a place goes round shows as left out
		if far || p.Blocked {
			pv.placeRefuse = append(p.Cells, left...)
		} else {
			pv.places, pv.placeRefuse = p.Cells, left
		}
	}
	return pv
}

// previewColour gives the colour of a block's side. The atlas's static
// averages contain only the unpainted custom tiles, so painted blocks use
// the pixels learned from the server instead.
func (g *game) previewColour(id world.BlockID) rl.Color {
	b, ok := g.myBlocks[id]
	if !ok {
		return rl.Color(atlas.Average(id.Tile(world.FaceSide)))
	}
	px := b.Tile(world.FaceSide)
	var r, green, blue uint64
	for i := 0; i < len(px); i += 4 {
		r += uint64(px[i])
		green += uint64(px[i+1])
		blue += uint64(px[i+2])
	}
	n := uint64(len(px) / 4)
	return rl.NewColor(uint8(r/n), uint8(green/n), uint8(blue/n), 255)
}

// piecesFit says whether a place with a brush under a block would add
// any small cube of its cube at p.
func (g *game) piecesFit(p build.Piece, b world.BlockID) bool {
	size := g.brush
	lo := p.Align(size)
	for y := 0; y < size; y++ {
		for z := 0; z < size; z++ {
			for x := 0; x < size; x++ {
				q := build.Piece{Cell: lo.Cell, Sub: [3]int{lo.Sub[0] + x, lo.Sub[1] + y, lo.Sub[2] + z}}
				if build.CanPlacePiece(g.valley, q, b, g.may, g.bodies()...) {
					return true
				}
			}
		}
	}
	return false
}

// shade is a colour with its opacity changed.
func shade(c rl.Color, alpha uint8) rl.Color { c.A = alpha; return c }

// lighter mixes a colour part of the way to white.
func lighter(c rl.Color, share float32) rl.Color {
	mix := func(v uint8) uint8 { return uint8(float32(v) + (255-float32(v))*share) }
	return rl.NewColor(mix(c.R), mix(c.G), mix(c.B), c.A)
}

// placeColours gives the fill and the edge of what a place would put down:
// cream and gold, or the paint's own colour while painting.
func (p *preview) placeColours() (fill, line rl.Color) {
	if !p.paint {
		return ghostCream, ghostGold
	}
	c := p.colour
	c.A = 255
	return lighter(c, 0.15), lighter(c, 0.45)
}

// draw draws the preview. It must be called between BeginMode3D and
// EndMode3D, after the world.
func (p *preview) draw() {
	rl.DrawRenderBatchActive()
	rl.DisableBackfaceCulling()
	rl.DisableDepthMask() // see-through: what is drawn later still shows behind it
	fill, line := p.placeColours()
	placeFill := shade(fill, 90)
	if p.copy != nil {
		placeFill = rl.Color{} // the ghost shows the copy's own blocks
	}
	drawShape(p.places, placeFill, line, false)
	drawShape(p.placeRefuse, shade(refusedOrange, 90), refusedOrange, false)
	drawShape(p.breaks, rl.Color{}, rl.White, true)
	drawShape(p.breakRefuse, shade(refusedOrange, 50), refusedOrange, true)
	for _, m := range p.pieces {
		m.draw(fill, line)
	}
	if p.small != nil {
		if p.edge.refused {
			line = refusedOrange
		}
		p.edge.draw(shade(line, 200), 0)
	}
	for _, f := range p.taking {
		line := rl.White
		if f.refused {
			line = refusedOrange
		}
		f.draw(line, 0)
	}
	if p.pop.left > 0 {
		out := float32(p.pop.left / smallPopTime)
		f := smallFrame{lo: p.pop.lo, hi: p.pop.hi}
		f.draw(shade(rl.NewColor(0xFF, 0xE9, 0xB8, 0xFF), uint8(255*(1-out/2))), 0.25*out)
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	rl.EnableBackfaceCulling()
}

// draw draws a frame round a small thing, grown by some blocks: a light
// line with a dark line just inside.
func (f smallFrame) draw(line rl.Color, grow float32) {
	const lift = 0.012
	var lo, size [3]float32
	for a := range lo {
		lo[a] = float32(f.lo[a]) / world.Voxels
		size[a] = float32(f.hi[a]-f.lo[a]) / world.Voxels
	}
	mid := rl.NewVector3(lo[0]+size[0]/2, lo[1]+size[1]/2, lo[2]+size[2]/2)
	box := func(by float32, c rl.Color) {
		rl.DrawCubeWiresV(mid, rl.NewVector3(size[0]+2*by, size[1]+2*by, size[2]+2*by), c)
	}
	box(grow+lift, shade(rl.Black, line.A))
	box(grow+2.5*lift, line)
}

// draw draws one small cube of the Tiny brush: a place as a faint ghost
// in the preview's colours, a break as a frame, and either in danger orange
// when it would be refused.
func (m pieceMark) draw(fill, line rl.Color) {
	const lift = 0.004 // off the faces beside it, as faceLift is for blocks
	size := float32(m.box.Max[0]-m.box.Min[0]) + 2*lift
	mid := rl.NewVector3(
		float32(m.box.Min[0]+m.box.Max[0])/2,
		float32(m.box.Min[1]+m.box.Max[1])/2,
		float32(m.box.Min[2]+m.box.Max[2])/2)
	dims := rl.NewVector3(size, size, size)
	fill = shade(fill, 110)
	if !m.place {
		fill, line = rl.Color{}, rl.White
	}
	if m.refused {
		fill, line = shade(refusedOrange, 90), refusedOrange
	}
	if fill.A > 0 {
		rl.DrawCubeV(mid, dims, fill)
	}
	rl.DrawCubeWiresV(mid, dims, line)
}

// drawShape draws a set of cells: the faces of its outside filled with
// fill (none when fill is clear) and its edges in line. dark puts a dark
// line just inside the edge, so the frame shows on pale blocks too.
func drawShape(cells [][3]int, fill, line rl.Color, dark bool) {
	if len(cells) == 0 {
		return
	}
	faces, edges := surface(cells)
	if fill.A > 0 {
		for _, f := range faces {
			rl.DrawTriangle3D(f[0], f[1], f[2], fill)
			rl.DrawTriangle3D(f[0], f[2], f[3], fill)
		}
	}
	if dark {
		for _, e := range edges {
			rl.DrawLine3D(e.at(0.01), e.to(0.01), rl.NewColor(0, 0, 0, 255))
		}
	}
	for _, e := range edges {
		rl.DrawLine3D(e.at(0.03), e.to(0.03), line)
	}
}

// edge is a line along an edge of a shape's outside. out is the way it is
// pushed off the blocks, so it is not hidden in them.
type edge struct {
	from, end, out rl.Vector3
}

func (e edge) at(by float32) rl.Vector3 { return rl.Vector3Add(e.from, rl.Vector3Scale(e.out, by)) }
func (e edge) to(by float32) rl.Vector3 { return rl.Vector3Add(e.end, rl.Vector3Scale(e.out, by)) }

// faceLift is how far a face of the preview sits off the blocks.
const faceLift = 0.008

// surface gives the outside of a set of cells: each face that has no cell
// of the set beyond it, as four corners, and the edges where that outside
// bends or ends. An edge across a flat part of the outside is left out, so
// a 2 by 2 face is one square, not four.
func surface(cells [][3]int) (faces [][4]rl.Vector3, edges []edge) {
	in := make(map[[3]int]bool, len(cells))
	for _, c := range cells {
		in[c] = true
	}
	step := func(c [3]int, a, by int) [3]int { c[a] += by; return c }
	for _, c := range cells {
		for n := 0; n < 3; n++ {
			for _, sn := range [2]int{-1, 1} {
				if in[step(c, n, sn)] {
					continue // inside the shape
				}
				u, v := (n+1)%3, (n+2)%3
				// The face's plane, a little off the block.
				var plane [3]float32
				for a := range plane {
					plane[a] = float32(c[a])
				}
				if sn > 0 {
					plane[n]++
				}
				plane[n] += float32(sn) * faceLift
				corner := func(du, dv float32) rl.Vector3 {
					p := plane
					p[u] += du
					p[v] += dv
					return rl.NewVector3(p[0], p[1], p[2])
				}
				faces = append(faces, [4]rl.Vector3{corner(0, 0), corner(1, 0), corner(1, 1), corner(0, 1)})
				// The four sides of the face: across u at either end, then across v.
				for _, side := range []struct {
					axis, sign int
				}{{u, -1}, {u, 1}, {v, -1}, {v, 1}} {
					next := step(c, side.axis, side.sign)
					if in[next] && !in[step(next, n, sn)] {
						continue // the outside goes on flat
					}
					var out [3]float32
					out[n] = float32(sn)
					if !in[next] {
						out[side.axis] = float32(side.sign) // a corner that sticks out
					}
					at := float32(0)
					if side.sign > 0 {
						at = 1
					}
					var a, b rl.Vector3
					if side.axis == u {
						a, b = corner(at, 0), corner(at, 1)
					} else {
						a, b = corner(0, at), corner(1, at)
					}
					edges = append(edges, edge{from: a, end: b, out: rl.NewVector3(out[0], out[1], out[2])})
				}
			}
		}
	}
	return faces, edges
}
