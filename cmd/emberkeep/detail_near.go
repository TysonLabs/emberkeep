package main

import (
	"math"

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

// unknow drops a cell that has nothing to dress any more.
func (v *detailView) unknow(dc *detailCell) {
	delete(v.cells, dc.cell)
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
	if l == detail.Plain {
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

// inReach calls do for every cell in a column of chunks within detail's
// reach of eye.
func (v *detailView) inReach(eye [3]float64, do func(dc *detailCell)) {
	reach := float64(v.policy.Reach[detail.Coarse] + v.policy.Margin)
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
