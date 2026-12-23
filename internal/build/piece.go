package build

import (
	"math"
	"slices"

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
// changed and is air or a block, of any type, that is missing that piece
// and has room for b among its types (world.MaxKinds); it is not where the
// anchor of a fitting is, so cubes never bury one; the piece
// does not overlap a keepOut box (a body). Bodies meet pieces one by one
// (internal/physics), so that is all that keeps anybody from being shut
// inside one. The preview and the edit both ask it.
func CanPlacePiece(w *world.World, p Piece, b world.BlockID, may May, keepOut ...Box) bool {
	x, y, z := p.Cell[0], p.Cell[1], p.Cell[2]
	sx, sy, sz := p.Sub[0], p.Sub[1], p.Sub[2]
	if !Placeable(b) || !b.Opaque() || !world.InWorld(x, y, z) || !may.allows(x, y, z) {
		return false
	}
	if sx < 0 || sx >= world.Parts || sy < 0 || sy >= world.Parts || sz < 0 || sz >= world.Parts {
		return false
	}
	if at := w.At(x, y, z); at != world.Air {
		part := w.PartAt(x, y, z)
		if part == nil || part.Has(sx, sy, sz) || !hasRoom(part, at, b) {
			return false
		}
	}
	for _, f := range w.Fittings(x, y, z) {
		if anchorCube(f) == p.Sub {
			return false
		}
	}
	box := p.Box()
	for _, k := range keepOut {
		if boxesOverlap(k, box) {
			return false
		}
	}
	return true
}

// anchorCube is the small cube of its home that a fitting's anchor voxel is
// in.
func anchorCube(f world.Fitting) [3]int {
	return [3]int{int(f.At[0]) / 2, int(f.At[1]) / 2, int(f.At[2]) / 2}
}

// hasRoom reports whether a block of main with the small cubes of part can
// take a cube of b.
func hasRoom(part *world.Part, main, b world.BlockID) bool {
	kinds := part.Kinds()
	return main == b || len(kinds) < world.MaxKinds || slices.Contains(kinds, b)
}

// PlacePieceIf adds one piece of block type b, if CanPlacePiece allows it.
// It reports the chunks to draw again.
func PlacePieceIf(w *world.World, p Piece, b world.BlockID, may May, keepOut ...Box) Edit {
	return PlacePiecesIf(w, p, 1, b, may, keepOut...)
}

// BreakPieceIf takes one piece away, if the block it is in may be changed.
func BreakPieceIf(w *world.World, p Piece, may May) Edit { return BreakPiecesIf(w, p, 1, may) }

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

// Cubes of pieces: the 1/4 and 1/2 brushes place and break a cube of
// size pieces on each side (2 or 4), lined up on the grid of that size
// inside a block, so two cubes side by side never overlap. Size 1 is one
// piece.

// Align gives the lowest piece of the cube of size pieces that holds p.
func (p Piece) Align(size int) Piece {
	if !PieceSize(size) {
		size = 1
	}
	for a := range p.Sub {
		p.Sub[a] -= p.Sub[a] % size
	}
	return p
}

// Step gives the piece n pieces from p along dir, which may be in another
// block.
func (p Piece) Step(dir [3]int, n int) Piece {
	var at [3]int
	for a := range at {
		at[a] = p.Cell[a]*world.Parts + p.Sub[a] + dir[a]*n
	}
	return pieceAt(at)
}

// CubeBox gives the space the cube of size pieces from p (lined up) fills,
// in blocks.
func (p Piece) CubeBox(size int) Box {
	if !PieceSize(size) {
		size = 1
	}
	b := p.Align(size).Box()
	for a := range b.Max {
		b.Max[a] = b.Min[a] + float64(size)/world.Parts
	}
	return b
}

// cube gives the pieces of the cube of size pieces that holds p.
func (p Piece) cube(size int) []Piece {
	if !PieceSize(size) {
		size = 1
	}
	for _, sub := range p.Sub {
		if sub < 0 || sub >= world.Parts {
			return nil
		}
	}
	lo := p.Align(size)
	out := make([]Piece, 0, size*size*size)
	for y := 0; y < size; y++ {
		for z := 0; z < size; z++ {
			for x := 0; x < size; x++ {
				out = append(out, Piece{Cell: lo.Cell, Sub: [3]int{lo.Sub[0] + x, lo.Sub[1] + y, lo.Sub[2] + z}})
			}
		}
	}
	return out
}

// PlacePiecesIf adds each piece of block type b of the cube of size pieces
// that holds p, lined up, that CanPlacePiece allows, in order. It reports
// how many it added and the chunks to draw again.
func PlacePiecesIf(w *world.World, p Piece, size int, b world.BlockID, may May, keepOut ...Box) Edit {
	return pieces(w, p, size, func(q Piece) bool {
		return CanPlacePiece(w, q, b, may, keepOut...) && w.AddPiece(q.Cell[0], q.Cell[1], q.Cell[2], q.Sub[0], q.Sub[1], q.Sub[2], b)
	})
}

// BreakPiecesIf takes each piece of the cube of size pieces that holds p,
// lined up, that is there and may be taken.
func BreakPiecesIf(w *world.World, p Piece, size int, may May) Edit {
	return pieces(w, p, size, func(q Piece) bool {
		return may.allows(q.Cell[0], q.Cell[1], q.Cell[2]) && w.TakePiece(q.Cell[0], q.Cell[1], q.Cell[2], q.Sub[0], q.Sub[1], q.Sub[2])
	})
}

// pieces does an edit of each piece of a cube, which is inside one block.
// Changed counts pieces.
func pieces(w *world.World, p Piece, size int, do func(q Piece) bool) Edit {
	t, was, n := tally{w: w}, stand(w, p.Cell), 0
	for _, q := range p.cube(size) {
		if do(q) {
			n++
		}
	}
	if n == 0 {
		return Edit{}
	}
	t.add(p.Cell, was)
	e := t.edit()
	e.Changed = n
	return e
}
