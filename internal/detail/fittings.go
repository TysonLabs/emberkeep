package detail

import (
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The pieces that players put on their builds (#459,
// docs/fine-building.md, "The fitting"), as detail draws them.

// FittingPlacement gives the placement that draws a fitting a player put
// in the block home. s is its kind.
func FittingPlacement(s *fitting.Spec, home [3]int, f world.Fitting) Placement {
	p := Placement{Piece: s.Piece, Turn: f.Turn, Mirror: f.Mirror}
	for a := range home {
		p.At[a] = int32(home[a]*Voxels + int(f.At[a]))
	}
	return p
}

// Fitted is one fitting with the block it is in.
type Fitted struct {
	Home    [3]int
	Fitting world.Fitting
}

// FittingQuads is which quads of a CellMesh's Pieces one fitting has: N
// from From on.
type FittingQuads struct {
	Fitted
	From, N int
}

// FittingsIn lists the fittings whose home is in the cell and whose kind the
// game knows, always in the same order. One of a kind it does not know
// stays in the world and is not drawn.
func FittingsIn(w *world.World, cell Cell) []Fitted {
	o := cell.Origin()
	return FittingsInBox(w, o, [3]int{o[0] + CellSize, o[1] + CellSize, o[2] + CellSize})
}

// FittingsInBox is FittingsIn for the blocks from lo up to, not including,
// hi.
func FittingsInBox(w *world.World, lo, hi [3]int) []Fitted {
	kinds, err := fitting.Shipped()
	if err != nil {
		return nil // a test of internal/fitting holds that it reads
	}
	var out []Fitted
	w.EachFitting(lo, hi, func(x, y, z int, f world.Fitting) {
		if kinds.Spec(f.ID) != nil {
			out = append(out, Fitted{[3]int{x, y, z}, f})
		}
	})
	return out
}

// addFittings puts fittings after the places there are.
func (d *Dressed) addFittings(list []Fitted) {
	kinds, err := fitting.Shipped()
	if err != nil {
		return
	}
	for _, f := range list {
		if s := kinds.Spec(f.Fitting.ID); s != nil {
			d.Places = append(d.Places, FittingPlacement(s, f.Home, f.Fitting))
			d.fittings = append(d.fittings, f)
		}
	}
}

// fittingQuads says which quads meshPieces gives each fitting.
func (d *Dressed) fittingQuads(lib *Library, half bool) []FittingQuads {
	if len(d.fittings) == 0 {
		return nil
	}
	out := make([]FittingQuads, 0, len(d.fittings))
	from, first := 0, len(d.Places)-len(d.fittings)
	for i := range d.Places {
		n := 0
		if p := lib.Piece(d.Places[i].Piece); p != nil {
			n = len(p.Quads(half))
		}
		if i >= first {
			out = append(out, FittingQuads{d.fittings[i-first], from, n})
		}
		from += n
	}
	return out
}

// MeshFittings gives the faces of some fittings alone, in voxels from the
// lowest corner of cell, and which are whose: those a player has just put
// there, a ghost, a picture in the Library. half takes them at half
// fineness.
func MeshFittings(lib *Library, light Light, cell Cell, list []Fitted, half bool) ([]Quad, []FittingQuads) {
	d := &Dressed{Cell: cell}
	d.addFittings(list)
	quads, _ := meshPieces(d, lib, light, half)
	return quads, d.fittingQuads(lib, half)
}
