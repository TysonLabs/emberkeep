package main

import (
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Paint (#459 part 5): while N is held, a right click changes what is
// pointed at to the block in hand and keeps its shape. It works with every
// brush.

// paintsWith reports whether a block can be painted with: one that small
// cubes can be of.
func paintsWith(b world.BlockID) bool { return build.Placeable(b) && b.Opaque() }

// paintAt gives the cube a paint changes: as a break takes it.
func (g *game) paintAt() (p build.Piece, ok bool) {
	if !g.target.aimed() {
		return p, false
	}
	if g.target.tiny {
		return g.target.piece, true
	}
	lo, ok := build.BreakCorner(g.target.face, g.blocks())
	return build.Piece{Cell: lo}, ok
}

// paintBrush is the brush a paint uses, in small cubes: what is aimed at
// is a whole block when small cubes are not aimed at.
func (g *game) paintBrush() int {
	if g.target.tiny {
		return g.brush
	}
	return g.blocks() * world.Parts
}

// paintSpot is one edit of paint: it changes the types of what is aimed at
// in the game's own copy of the world, and asks the server for the same.
func (g *game) paintSpot() build.Edit {
	b := g.block()
	if !paintsWith(b) {
		g.say("Pick a block to paint with")
		return build.Edit{}
	}
	p, ok := g.paintAt()
	if !ok || !g.reachable() {
		return build.Edit{}
	}
	e := build.PaintIf(g.valley, p, g.paintBrush(), b, g.may)
	if e.Changed > 0 {
		g.tell(proto.Paint{Cell: p.Cell, Sub: p.Sub, Size: g.paintBrush(), Block: b})
		g.meet(codex.PlaceBlock, codexPaint)
		g.meet(codex.PlaceBlock, b.String())
		g.buildSwing()
	}
	return e
}

// paintPreview shows what a paint changes: a box in the paint's colour
// round the small cubes, or round the blocks that are not all of it yet.
func (g *game) paintPreview() *preview {
	b := g.block()
	p, ok := g.paintAt()
	if !ok || !paintsWith(b) {
		return nil
	}
	pv := &preview{block: b, paint: true, colour: g.previewColour(b)}
	far := !g.reachable()
	if g.target.tiny {
		c := p.Cell
		pv.pieces = []pieceMark{{box: p.CubeBox(g.brush), place: true, refused: far || !g.may(c[0], c[1], c[2])}}
		return pv
	}
	n := g.blocks()
	for y := p.Cell[1]; y < p.Cell[1]+n; y++ {
		for z := p.Cell[2]; z < p.Cell[2]+n; z++ {
			for x := p.Cell[0]; x < p.Cell[0]+n; x++ {
				at := g.valley.At(x, y, z)
				if !world.InWorld(x, y, z) || !at.Opaque() || at == b && !g.valley.PartAt(x, y, z).Mixed() {
					continue
				}
				if far || !g.may(x, y, z) {
					pv.placeRefuse = append(pv.placeRefuse, [3]int{x, y, z})
				} else {
					pv.places = append(pv.places, [3]int{x, y, z})
				}
			}
		}
	}
	return pv
}
