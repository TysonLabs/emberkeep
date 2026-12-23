package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Which cells a frame looks at (docs/detail.md, "Distance"). Nearly every
// cell of the land has something to dress, some twenty thousand of them,
// and only those within reach matter. So the cells are kept by the column
// of chunks they are in too, and a frame goes through the columns within
// reach, and those that hold detail; and through none at all while the
// eye has hardly moved and nothing changed.

// detailStill is how far, in blocks, the eye may go before a view with
// nothing left to make is looked at again.
const detailStill = 1.0

// newCell begins to know a cell. This and dropEmpty are the one way in and
// the one way out, for a cell with blocks to dress and for one with
// fittings alone.
func (v *detailView) newCell(c detail.Cell) *detailCell {
	o := c.Origin()
	dc := &detailCell{cell: c, chunk: c.Chunk(), at: rl.MatrixTranslate(float32(o[0]), float32(o[1]), float32(o[2]))}
	v.know(dc)
	return dc
}

// dropEmpty forgets a cell that has nothing to dress and no fitting. It
// must hold nothing on the card (forget1, freeFits).
func (v *detailView) dropEmpty(dc *detailCell) {
	if !dc.far && !dc.near && dc.fits == nil {
		v.unknow(dc)
	}
}

// know keeps a new cell.
func (v *detailView) know(dc *detailCell) {
	v.cells[dc.cell] = dc
	k := [2]int{dc.chunk[0], dc.chunk[2]}
	if v.columns == nil {
		v.columns = map[[2]int][]*detailCell{}
	}
	dc.place = len(v.columns[k])
	v.columns[k] = append(v.columns[k], dc)
	v.stir()
}

// unknow drops a cell that has nothing any more.
func (v *detailView) unknow(dc *detailCell) {
	delete(v.cells, dc.cell)
	v.noteHeld(dc)
	k := [2]int{dc.chunk[0], dc.chunk[2]}
	list := v.columns[k]
	last := len(list) - 1
	list[dc.place], list[last].place = list[last], dc.place
	list[last] = nil
	if last == 0 {
		delete(v.columns, k)
		return
	}
	v.columns[k] = list[:last]
}

// setLevel notes the level of the meshes a cell has on the card.
func (v *detailView) setLevel(dc *detailCell, l detail.Level) {
	dc.level = l
	v.noteHeld(dc)
}

// noteHeld keeps holds and fitted right for a cell: call it after every
// change of what the cell has on the card.
func (v *detailView) noteHeld(dc *detailCell) {
	fits := dc.fits != nil && len(dc.fits.batches) > 0
	at, in := slices.BinarySearchFunc(v.fitted, dc.cell, func(have *detailCell, c detail.Cell) int {
		return slices.Compare(have.cell[:], c[:])
	})
	switch {
	case fits && !in:
		v.fitted = slices.Insert(v.fitted, at, dc)
	case !fits && in:
		v.fitted = slices.Delete(v.fitted, at, at+1)
	}
	if dc.level == detail.Plain && !fits {
		delete(v.holds, dc)
		return
	}
	if v.holds == nil {
		v.holds = map[*detailCell]bool{}
	}
	v.holds[dc] = true
}

// stir says something changed, so that the next frame looks for cells to
// make wherever the eye is.
func (v *detailView) stir() { v.quiet = false }

// calm reports whether there is nothing to make, as the last look found,
// and nothing changed since.
func (v *detailView) calm(eye [3]float64) bool {
	if !v.quiet {
		return false
	}
	d := 0.0
	for a := range eye {
		d += sq(eye[a] - v.lookedAt[a])
	}
	return d < detailStill*detailStill
}

// inReach calls do for every cell in a column of chunks within reach of
// eye: detail's, or that of the fittings where nothing is dressed
// (detail.BarePolicy), if it is longer.
func (v *detailView) inReach(eye [3]float64, do func(dc *detailCell)) {
	bare := detail.BarePolicy()
	reach := float64(max(v.policy.Reach[detail.Coarse]+v.policy.Margin, bare.Reach[detail.Fine]+bare.Margin))
	chunk := func(p float64) int { return int(math.Floor(p / world.ChunkSize)) }
	for x := chunk(eye[0] - reach); x <= chunk(eye[0]+reach); x++ {
		for z := chunk(eye[2] - reach); z <= chunk(eye[2]+reach); z++ {
			for _, dc := range v.columns[[2]int{x, z}] {
				v.stats.looked++
				do(dc)
			}
		}
	}
}
