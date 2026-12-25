package build

import (
	"bytes"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Building in fine detail (#459, docs/fine-building.md): fittings, paint
// and the record of an edit that undoes it.

// MaxPlotFittings is the most fittings on one plot, or in one room of the
// workshop.
const MaxPlotFittings = 4096

// Rules is what an edit with fittings in it must keep to. The zero value
// allows all, on a plot that has no fittings yet.
type Rules struct {
	May May
	// Kinds is the catalogue; nil is the game's own (fitting.Shipped).
	Kinds *fitting.Catalogue
	// Fittings is how many fittings the plot, or the workshop's room, has
	// now (FittingsOn), of MaxPlotFittings.
	Fittings int
	KeepOut  []Box // bodies: nothing solid goes into one
	// Has says whether the player has earned a fitting that a quest gives
	// (fitting.Spec.Earned); nil is all of them.
	Has func(id string) bool
}

// spec gives the kind of a fitting, or nil.
func (r Rules) spec(id world.FittingID) *fitting.Spec {
	c := r.Kinds
	if c == nil {
		var err error
		if c, err = fitting.Shipped(); err != nil {
			return nil // a mistake in the game's data: a test finds it
		}
	}
	return c.Spec(id)
}

// FittingsOn counts the fittings of w whose home is on a player's plot, for
// Rules. own says whether a column is theirs; nil counts all, for a
// workshop. Use the hexagon's owner and not MayEdit, which is slow.
func FittingsOn(w *world.World, own func(x, z int) bool) int {
	if own == nil {
		return w.CountFittings([3]int{}, [3]int{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ})
	}
	n, last, mine := 0, [2]int{-1, -1}, false
	w.EachFitting([3]int{}, [3]int{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ}, func(x, _, z int, _ world.Fitting) {
		if at := [2]int{x, z}; at != last {
			last, mine = at, own(x, z)
		}
		if mine {
			n++
		}
	})
	return n
}

// Refusal says why a fitting cannot go somewhere, or Allowed. The game says it
// in words; the server only refuses.
type Refusal uint8

const (
	Allowed   Refusal = iota
	NotYours          // some of it would be over land that is not the player's to change, or outside the world
	NoSuch            // the catalogue has no such fitting
	InTheWay          // small cubes are where it would be fixed
	AlreadyIn         // the very same fitting is there
	TooClose          // world.MaxFittings or MaxFittingsCell is reached
	PlotFull          // MaxPlotFittings is reached
	NotEarned         // a quest gives it, and the player has not done that one
)

// CanPlaceFitting says whether a fitting may go in the block at home, by
// the rules. The preview and the edit both ask it. A fitting may float, as a
// torch may, and may lie over another: only the place of its anchor voxel
// must be free. It stops nobody, so it may go where a body is. But every
// block that any of it is in must be the player's to change: so nothing
// hangs over a neighbour's land, over the road, or out of the workshop.
func CanPlaceFitting(w *world.World, home [3]int, f world.Fitting, r Rules) Refusal {
	if !world.InWorld(home[0], home[1], home[2]) {
		return NotYours
	}
	return refuse(w, home, f, r, len(w.Fittings(home[0], home[1], home[2])), w.NearFittings(home[0], home[1], home[2]))
}

// refuse is CanPlaceFitting where the block has here fittings and its
// world.FittingCell has near: a stamp counts those it is about to add.
func refuse(w *world.World, home [3]int, f world.Fitting, r Rules, here, near int) Refusal {
	x, y, z := home[0], home[1], home[2]
	if !world.InWorld(x, y, z) || !r.May.allows(x, y, z) {
		return NotYours
	}
	s := r.spec(f.ID)
	if !f.OK() || s == nil {
		return NoSuch
	}
	if s.Earned != "" && r.Has != nil && !r.Has(s.Earned) {
		return NotEarned
	}
	lo, hi := s.Box(home, f)
	for a := range lo {
		lo[a], hi[a] = floorTo(lo[a], world.Voxels)/world.Voxels, floorTo(hi[a]-1, world.Voxels)/world.Voxels
	}
	for by := lo[1]; by <= hi[1]; by++ {
		for bz := lo[2]; bz <= hi[2]; bz++ {
			for bx := lo[0]; bx <= hi[0]; bx++ {
				if !world.InWorld(bx, by, bz) || !r.May.allows(bx, by, bz) {
					return NotYours
				}
			}
		}
	}
	if q := anchorCube(f); w.Covers(x, y, z) || w.HasPiece(x, y, z, q[0], q[1], q[2]) {
		return InTheWay
	}
	if slices.ContainsFunc(w.Fittings(x, y, z), f.Is) {
		return AlreadyIn
	}
	if r.Fittings >= MaxPlotFittings {
		return PlotFull
	}
	if here >= world.MaxFittings || near >= world.MaxFittingsCell {
		return TooClose
	}
	return Allowed
}

// PlaceFittingIf puts a fitting in the block at home, if CanPlaceFitting
// allows it. It reports the chunks to draw again.
func PlaceFittingIf(w *world.World, home [3]int, f world.Fitting, r Rules) Edit {
	if CanPlaceFitting(w, home, f, r) != Allowed {
		return Edit{}
	}
	t, was := tally{w: w}, stand(w, home)
	if !w.AddFitting(home[0], home[1], home[2], f) {
		return Edit{}
	}
	t.add(home, was)
	return t.edit()
}

// TakeFittingIf takes a fitting out of the block at home, if it is there
// and the block may be changed.
func TakeFittingIf(w *world.World, home [3]int, f world.Fitting, may May) Edit {
	t, was := tally{w: w}, stand(w, home)
	if !may.allows(home[0], home[1], home[2]) || !w.TakeFitting(home[0], home[1], home[2], f) {
		return Edit{}
	}
	t.add(home, was)
	return t.edit()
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
	t := tally{w: w}
	paint := func(x, y, z int, in []Piece) {
		if !world.InWorld(x, y, z) || !w.At(x, y, z).Opaque() || !may.allows(x, y, z) {
			return
		}
		c := w.CubesAt(x, y, z)
		was, any := stand(w, [3]int{x, y, z}), false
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
			t.add([3]int{x, y, z}, was)
		}
	}
	if n := BrushBlocks(brush); n > 0 {
		cube(p.Cell, usable(n), func(x, y, z int) { paint(x, y, z, nil) })
	} else if in := p.cube(brush); in != nil {
		paint(p.Cell[0], p.Cell[1], p.Cell[2], in)
	}
	return t.edit()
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
// and so is one where a solid cube would come back in a keepOut box, or
// where more fittings would come back than there may be.
//
// Water is nobody's edit: it runs in and out by itself. So air and any
// water count as the same when a block is compared, and where the step
// wants air or water back, whichever is there now stays.
func (s Step) Back(w *world.World, r Rules) Edit { return swap(w, s.Cells, s.Now, s.Was, r) }

// Again does an undone step once more, by the same rules.
func (s Step) Again(w *world.World, r Rules) Edit { return swap(w, s.Cells, s.Was, s.Now, r) }

// swap makes each block that is still have, want.
func swap(w *world.World, cells [][3]int, have, want [][]byte, r Rules) Edit {
	if len(cells) == 0 {
		return Edit{}
	}
	t := tally{w: w}
	aside := new(world.World) // one block at a time, at 0, 0, 0
	read := func(data []byte) (world.BlockID, []world.Fitting) {
		if aside.LoadCell(0, 0, 0, data) != nil {
			return world.Air, nil // a step's own bytes: this does not happen
		}
		return aside.At(0, 0, 0), aside.Fittings(0, 0, 0)
	}
	// Make room before putting fittings back. A single input step can move
	// one fitting while a plot is full; doing its addition first would refuse
	// it at the limit and then remove the fitting at its new place, losing it.
	apply := func(additions bool) {
		for i, c := range cells {
			x, y, z := c[0], c[1], c[2]
			if !r.May.allows(x, y, z) {
				continue
			}
			b, fittings := w.At(x, y, z), w.Fittings(x, y, z)
			now := w.AppendCell(nil, x, y, z)
			if !bytes.Equal(now, have[i]) {
				if was, had := read(have[i]); !empty(b) || !empty(was) || !slices.Equal(fittings, had) {
					continue
				}
			}
			to, list := read(want[i])
			more := len(list) - len(fittings)
			if (more > 0) != additions || more > 0 && r.Fittings+more > MaxPlotFittings {
				continue
			}
			was := stand(w, c)
			if w.LoadCell(x, y, z, want[i]) != nil {
				continue // more fittings close by than there may be
			}
			if empty(b) && empty(to) {
				w.Set(x, y, z, b) // the water there now stays, with the step's fittings
			}
			read(now)
			if shuts(w, c, aside, [3]int{}, c, r.KeepOut) {
				w.LoadCell(x, y, z, now)
				continue
			}
			if bytes.Equal(w.AppendCell(nil, x, y, z), now) {
				continue
			}
			r.Fittings += more
			t.add(c, was)
		}
	}
	apply(false)
	apply(true)
	return t.edit()
}

// shuts reports whether the block of w at c has something solid in a
// keepOut box that the block of old at from has not. at is where in the
// world the block is, for the boxes. Bodies meet small cubes one by one
// (internal/physics), so a body that stands on half a block is in the way
// of the other half only.
func shuts(w *world.World, c [3]int, old *world.World, from, at [3]int, keepOut []Box) bool {
	b := w.At(c[0], c[1], c[2])
	if !b.Solid() {
		return false
	}
	for _, k := range keepOut {
		if !overlaps(k, at[0], at[1], at[2]) {
			continue
		}
		if !b.Opaque() {
			if b != old.At(from[0], from[1], from[2]) {
				return true
			}
			continue
		}
		for i := range world.AllPieces {
			x, y, z := i%world.Parts, i/(world.Parts*world.Parts), i/world.Parts%world.Parts
			if w.HasPiece(c[0], c[1], c[2], x, y, z) && !old.HasPiece(from[0], from[1], from[2], x, y, z) &&
				boxesOverlap(k, Piece{Cell: at, Sub: [3]int{x, y, z}}.Box()) {
				return true
			}
		}
	}
	return false
}
