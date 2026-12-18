package build

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Tiny brush: it adds or takes one small cube, a piece, an eighth of a
// block on each side (about 6 cm). See world/piece.go for how pieces are
// kept.

// Tiny is the brush size of the Tiny brush. It is not a size in blocks:
// Group, Place and the other whole-block edits treat it as 1, and only the
// piece edits below use it.
const Tiny = world.Parts

// Piece names one small cube: the block it is in, and its place in that
// block's grid, each 0 to world.Parts-1.
type Piece struct {
	Cell [3]int
	Sub  [3]int
}

// pieceAt is the piece that holds a point given in pieces: world blocks
// times world.Parts.
func pieceAt(p [3]int) Piece {
	var c Piece
	for a := range p {
		c.Cell[a] = floorTo(p[a], world.Parts) / world.Parts
		c.Sub[a] = p[a] - c.Cell[a]*world.Parts
	}
	return c
}

// Box gives the space the piece fills, in blocks.
func (p Piece) Box() Box {
	var b Box
	for a := range p.Cell {
		b.Min[a] = float64(p.Cell[a]) + float64(p.Sub[a])/world.Parts
		b.Max[a] = b.Min[a] + 1.0/world.Parts
	}
	return b
}

// PickPiece follows a line from a point, in a direction, for at most reach
// blocks, and finds the first piece that is there: a piece of a block that
// holds pieces, all of whose pieces are there when it is whole. before is
// the piece the line was in just before, which is where a place puts a new
// piece. A line that starts inside a piece, meets nothing, or is not a real
// direction finds nothing.
func PickPiece(w *world.World, from, dir [3]float64, reach float64) (hit, before Piece, ok bool) {
	length := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	if !(length > 0) || math.IsInf(length, 0) || !(reach > 0) || math.IsInf(reach, 0) {
		return hit, before, false
	}
	for a := range from {
		if math.IsNaN(from[a]) || math.IsInf(from[a], 0) {
			return hit, before, false
		}
	}
	has := func(c Piece) bool {
		return w.HasPiece(c.Cell[0], c.Cell[1], c.Cell[2], c.Sub[0], c.Sub[1], c.Sub[2])
	}
	// Walk the grid of pieces: the same walk as for blocks, at Parts times
	// the scale.
	var at, step [3]int
	var next, each [3]float64
	for a := range from {
		s := from[a] * world.Parts
		d := dir[a] / length
		at[a] = int(math.Floor(s))
		switch {
		case d > 0:
			step[a], each[a] = 1, 1/d
			next[a] = (float64(at[a]) + 1 - s) / d
		case d < 0:
			step[a], each[a] = -1, -1/d
			next[a] = (s - float64(at[a])) / -d
		default:
			next[a], each[a] = math.Inf(1), math.Inf(1)
		}
	}
	if has(pieceAt(at)) {
		return hit, before, false
	}
	limit := reach * world.Parts
	for {
		a := 0
		if next[1] < next[a] {
			a = 1
		}
		if next[2] < next[a] {
			a = 2
		}
		if next[a] > limit {
			return hit, before, false
		}
		before = pieceAt(at)
		at[a] += step[a]
		next[a] += each[a]
		if at[1] < 0 {
			return hit, before, false // below the world: nothing more to meet
		}
		if c := pieceAt(at); has(c) {
			return c, before, true
		}
	}
}

// CanPlacePiece reports whether one piece of block type b may be added, by
// the rules: b can be placed and holds pieces; the block it is in may be
// changed and is air or a block of b that is missing that piece; the piece
// does not overlap a keepOut box (a body); and a block that would then
// stop a body (world.Firm) does not overlap one either, so nobody is shut
// inside it. The preview and the edit both ask it.
func CanPlacePiece(w *world.World, p Piece, b world.BlockID, may May, keepOut ...Box) bool {
	x, y, z := p.Cell[0], p.Cell[1], p.Cell[2]
	sx, sy, sz := p.Sub[0], p.Sub[1], p.Sub[2]
	if !Placeable(b) || !b.Opaque() || !world.InWorld(x, y, z) || !may.allows(x, y, z) {
		return false
	}
	if sx < 0 || sx >= world.Parts || sy < 0 || sy >= world.Parts || sz < 0 || sz >= world.Parts {
		return false
	}
	left := 0 // how many pieces the block holds now
	switch w.At(x, y, z) {
	case world.Air:
	case b:
		part := w.PartAt(x, y, z)
		if part == nil || part.Has(sx, sy, sz) {
			return false
		}
		left = part.Left()
	default:
		return false
	}
	box := p.Box()
	for _, k := range keepOut {
		if boxesOverlap(k, box) {
			return false
		}
	}
	if b.Solid() && 2*left < world.AllPieces && 2*(left+1) >= world.AllPieces {
		for _, k := range keepOut {
			if overlaps(k, x, y, z) {
				return false
			}
		}
	}
	return true
}

// PlacePieceIf adds one piece of block type b, if CanPlacePiece allows it.
// It reports the chunks to draw again.
func PlacePieceIf(w *world.World, p Piece, b world.BlockID, may May, keepOut ...Box) Edit {
	if !CanPlacePiece(w, p, b, may, keepOut...) ||
		!w.AddPiece(p.Cell[0], p.Cell[1], p.Cell[2], p.Sub[0], p.Sub[1], p.Sub[2], b) {
		return Edit{}
	}
	return result([][3]int{p.Cell})
}

// BreakPieceIf takes one piece away, if the block it is in may be changed.
func BreakPieceIf(w *world.World, p Piece, may May) Edit {
	x, y, z := p.Cell[0], p.Cell[1], p.Cell[2]
	if !may.allows(x, y, z) || !w.TakePiece(x, y, z, p.Sub[0], p.Sub[1], p.Sub[2]) {
		return Edit{}
	}
	return result([][3]int{p.Cell})
}

// boxesOverlap reports whether two boxes share any space. Touching faces do
// not count.
func boxesOverlap(a, b Box) bool {
	for i := range a.Min {
		if !(a.Min[i] < b.Max[i] && a.Max[i] > b.Min[i]) {
			return false
		}
	}
	return true
}
