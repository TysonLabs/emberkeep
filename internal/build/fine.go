package build

import (
	"bytes"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Building in fine detail (#459, docs/fine-building.md): fittings, paint
// and the record of an edit that undoes it.

// MaxPlotFittings is the most fittings on one plot, or in one room of the
// workshop.
const MaxPlotFittings = 4096

// Refusal says why a fitting cannot go somewhere, or Allowed. The game says it
// in words; the server only refuses.
type Refusal uint8

const (
	Allowed   Refusal = iota
	NotYours          // not the player's own land, or outside the world
	NoSuch            // the catalogue has no such fitting
	InTheWay          // small cubes are where it would be fixed
	AlreadyIn         // the very same fitting is there
	TooClose          // world.MaxFittings or MaxFittingsCell is reached
	PlotFull          // MaxPlotFittings is reached
)

// CanPlaceFitting says whether a fitting may go in the block at home, by
// the rules. inPlot is how many fittings the plot has now. The preview and
// the edit both ask it. A fitting may float, as a torch may, and may lie
// over another: only the place of its anchor voxel must be free. It stops
// nobody, so it may go where a body is.
func CanPlaceFitting(w *world.World, c *fitting.Catalogue, home [3]int, f world.Fitting, inPlot int, may May) Refusal {
	x, y, z := home[0], home[1], home[2]
	switch {
	case !world.InWorld(x, y, z) || !may.allows(x, y, z):
		return NotYours
	case !f.OK() || c.Spec(f.ID) == nil:
		return NoSuch
	case w.Covers(x, y, z) || w.HasPiece(x, y, z, int(f.At[0])/2, int(f.At[1])/2, int(f.At[2])/2):
		return InTheWay
	case inPlot >= MaxPlotFittings:
		return PlotFull
	}
	for _, g := range w.Fittings(x, y, z) {
		if g == f {
			return AlreadyIn
		}
	}
	if len(w.Fittings(x, y, z)) >= world.MaxFittings || w.NearFittings(x, y, z) >= world.MaxFittingsCell {
		return TooClose
	}
	return Allowed
}

// PlaceFittingIf puts a fitting in the block at home, if CanPlaceFitting
// allows it. It reports the chunks to draw again.
func PlaceFittingIf(w *world.World, c *fitting.Catalogue, home [3]int, f world.Fitting, inPlot int, may May) Edit {
	was := w.LightAt(home[0], home[1], home[2])
	if CanPlaceFitting(w, c, home, f, inPlot, may) != Allowed || !w.AddFitting(home[0], home[1], home[2], f) {
		return Edit{}
	}
	return result(w, [][3]int{home}, was != w.LightAt(home[0], home[1], home[2]))
}

// TakeFittingIf takes a fitting out of the block at home, if it is there
// and the block may be changed.
func TakeFittingIf(w *world.World, home [3]int, f world.Fitting, may May) Edit {
	was := w.LightAt(home[0], home[1], home[2])
	if !may.allows(home[0], home[1], home[2]) || !w.TakeFitting(home[0], home[1], home[2], f) {
		return Edit{}
	}
	return result(w, [][3]int{home}, was != w.LightAt(home[0], home[1], home[2]))
}

// PaintIf makes every small cube that is there, in the brush at p, one of
// block type b, and keeps the shape: no cube comes or goes. brush is one of
// Brushes; one under a block paints the cube of that size that holds p, and
// one of whole blocks the cube of blocks whose lowest corner is p's block
// (BreakCorner gives it). Blocks that hold no small cubes (water, a torch)
// are left, and so is a block that would hold too many types. b must be
// placeable and hold small cubes. Changed counts blocks.
func PaintIf(w *world.World, p Piece, brush int, b world.BlockID, may May) Edit {
	if !Placeable(b) || !b.Opaque() {
		return Edit{}
	}
	var changed [][3]int
	glow := false
	paint := func(x, y, z int, in []Piece) {
		if !world.InWorld(x, y, z) || !w.At(x, y, z).Opaque() || !may.allows(x, y, z) {
			return
		}
		c := w.CubesAt(x, y, z)
		was, any := w.LightAt(x, y, z), false
		put := func(q *world.BlockID) {
			if *q != world.Air && *q != b {
				*q, any = b, true
			}
		}
		if in == nil {
			for i := range c {
				put(&c[i])
			}
		}
		for _, q := range in {
			put(c.At(q.Sub[0], q.Sub[1], q.Sub[2]))
		}
		if any && w.PutCubes(x, y, z, c) {
			changed = append(changed, [3]int{x, y, z})
			glow = glow || was != w.LightAt(x, y, z)
		}
	}
	if n := BrushBlocks(brush); n > 0 {
		cube(p.Cell, usable(n), func(x, y, z int) { paint(x, y, z, nil) })
	} else if in := p.cube(brush); in != nil {
		paint(p.Cell[0], p.Cell[1], p.Cell[2], in)
	}
	return result(w, changed, glow)
}

// Step is an edit that can be undone: the blocks it changed, each as
// world.AppendCell gives it before and after. The server keeps a few for
// each player on their land.
type Step struct {
	Cells    [][3]int
	Was, Now [][]byte
}

// Record runs an edit and keeps what it changed of the blocks in cells, the
// ones it might change.
func Record(w *world.World, cells [][3]int, edit func() Edit) (Edit, Step) {
	was := make([][]byte, len(cells))
	for i, c := range cells {
		was[i] = w.AppendCell(nil, c[0], c[1], c[2])
	}
	e := edit()
	var s Step
	for i, c := range cells {
		if now := w.AppendCell(nil, c[0], c[1], c[2]); !bytes.Equal(now, was[i]) {
			s.Cells, s.Was, s.Now = append(s.Cells, c), append(s.Was, was[i]), append(s.Now, now)
		}
	}
	return e, s
}

// Back undoes a step: each of its blocks that is still as the step left it,
// and may be changed, is again what it was. A block changed since is kept,
// and so is one where a solid cube would come back in a keepOut box.
func (s Step) Back(w *world.World, may May, keepOut ...Box) Edit {
	return swap(w, s.Cells, s.Now, s.Was, may, keepOut)
}

// Again does an undone step once more, by the same rules.
func (s Step) Again(w *world.World, may May, keepOut ...Box) Edit {
	return swap(w, s.Cells, s.Was, s.Now, may, keepOut)
}

// swap makes each block that is still have, want.
func swap(w *world.World, cells [][3]int, have, want [][]byte, may May, keepOut []Box) Edit {
	var changed [][3]int
	glow := false
	for i, c := range cells {
		x, y, z := c[0], c[1], c[2]
		if !may.allows(x, y, z) || !bytes.Equal(w.AppendCell(nil, x, y, z), have[i]) {
			continue
		}
		light := w.LightAt(x, y, z)
		if w.LoadCell(x, y, z, want[i]) != nil {
			continue // more fittings close by than there may be
		}
		if shutsIn(w, c, have[i], keepOut) {
			w.LoadCell(x, y, z, have[i])
			continue
		}
		changed = append(changed, c)
		glow = glow || light != w.LightAt(x, y, z)
	}
	return result(w, changed, glow)
}

// shutsIn reports whether the block at c has something solid in a keepOut
// box that it did not have when it was the block before.
func shutsIn(w *world.World, c [3]int, before []byte, keepOut []Box) bool {
	b := w.At(c[0], c[1], c[2])
	if !b.Solid() {
		return false
	}
	for _, k := range keepOut {
		if !overlaps(k, c[0], c[1], c[2]) {
			continue
		}
		if !b.Opaque() {
			return true
		}
		old := new(world.World)
		if old.LoadCell(c[0], c[1], c[2], before) != nil {
			return true
		}
		for i := range world.AllPieces {
			q := Piece{Cell: c, Sub: [3]int{i % world.Parts, i / (world.Parts * world.Parts), i / world.Parts % world.Parts}}
			if w.HasPiece(c[0], c[1], c[2], q.Sub[0], q.Sub[1], q.Sub[2]) && !old.HasPiece(c[0], c[1], c[2], q.Sub[0], q.Sub[1], q.Sub[2]) && boxesOverlap(k, q.Box()) {
				return true
			}
		}
	}
	return false
}
