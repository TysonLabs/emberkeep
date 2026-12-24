package main

import (
	"slices"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The small things players put on their builds (world.Fitting,
// docs/detail.md, "Players' pieces"). They are the third part of a cell's
// detail, and have a life of their own: they are drawn with detail off and
// in the plain look, in a cell with no dressed block, and while the cell's
// blocks fall to plain after an edit. The jobs of detail make them, all of
// a cell in one mesh. An edit of the player's own shows in its frame: one
// that is taken is blanked out of the mesh it is in, and one that is put
// down gets a small mesh to itself until the cell's is made again.

// cellFits is the fittings of one cell.
type cellFits struct {
	detailAsking
	// want is the fittings the world has there now.
	want []detail.Fitted
	// level is the level of what is on the card: Fine, Full, or Plain for
	// nothing.
	level detail.Level
	// batches is what is on the card: what a job made, then what was put
	// down since.
	batches []fitBatch
}

// fitBatch is some fittings in one set of meshes, detail.ArrayQuads quads in
// each but the last.
type fitBatch struct {
	meshes []rl.Mesh
	items  []detail.FittingQuads
	quads  int
}

func (f *cellFits) quads() int {
	n := 0
	for i := range f.batches {
		n += f.batches[i].quads
	}
	return n
}

// has reports whether a fitting is on the card.
func (f *cellFits) has(q detail.Fitted) bool {
	for i := range f.batches {
		for k := range f.batches[i].items {
			if f.batches[i].items[k].Fitted == q {
				return true
			}
		}
	}
	return false
}

// fitLevel gives the level a cell's fittings are to be drawn at, dist blocks
// from the eye: Full, Fine, or Plain for not drawn.
func (v *detailView) fitLevel(dc *detailCell, dist float64) detail.Level {
	p := v.policy
	if dc.bare || v.quality == detail.Off {
		p = detail.BarePolicy()
	}
	if l := p.LevelAt(dist, dc.fits.level); l >= detail.Fine {
		return l
	}
	return detail.Plain
}

// wantFits gives the level to make a cell's fittings at now, or Plain when
// there is nothing to make.
func (v *detailView) wantFits(dc *detailCell, dist float64) detail.Level {
	f := dc.fits
	if f == nil || f.asked {
		return detail.Plain
	}
	l := v.fitLevel(dc, dist)
	if l == f.level && !f.stale() {
		return detail.Plain
	}
	return l
}

// sliceOf is how many layers are shown of a chunk, 0 for all: the
// workshop's room may have some hidden.
func (v *detailView) sliceOf(chunk [3]int) int {
	if chunk != workshop.Chunk {
		return 0
	}
	return v.slice
}

// slicedFor gives the world and the inputs to make a chunk from while only
// the lowest layers of the workshop's room are shown: a copy without the
// others, lit so, with nothing dressed.
func slicedFor(w *world.World, in detail.Inputs, layers int) (*world.World, detail.Inputs) {
	if layers == 0 {
		return w, in
	}
	w = workshop.Sliced(w, layers)
	in.Set = nil
	if in.Light != nil {
		in.Light = func(cx, cy, cz int) detail.Light { return mesh.NewLighter(w, cx, cy, cz) }
	}
	return w, in
}

// changedIn is changed, with how many layers of the workshop's room are
// shown.
func (v *detailView) changedIn(chunks [][3]int, slice int) {
	if v == nil {
		return
	}
	v.slice = slice
	v.changed(chunks)
}

// settleChunk is told that a chunk has a new mesh, and whether its blocks
// were asked about by a Dresser: with none, its fittings go by
// detail.BarePolicy.
func (v *detailView) settleChunk(chunk [3]int, split bool) {
	if v == nil {
		return
	}
	v.takeFittings(chunk)
	for _, c := range detail.CellsOf(chunk) {
		if dc := v.cells[c]; dc != nil {
			if dc.bare == split {
				dc.bare = !split
				v.stir()
			}
		}
	}
}

// takeFittings takes up the fittings that the cells of a chunk have now.
// Those that are gone are not drawn from this frame on. It only reads the
// world.
func (v *detailView) takeFittings(chunk [3]int) {
	const n = world.ChunkSize
	lo := [3]int{chunk[0] * n, chunk[1] * n, chunk[2] * n}
	hi := [3]int{lo[0] + n, lo[1] + n, lo[2] + n}
	if s := v.sliceOf(chunk); s > 0 {
		hi[1] = min(hi[1], workshop.Floor+s)
	}
	cells := detail.CellsOf(chunk)
	var lists [len(cells)][]detail.Fitted
	for _, f := range detail.FittingsInBox(v.world, lo, hi) {
		h := f.Home
		k := mesh.DressedPart(h[0]-lo[0], h[1]-lo[1], h[2]-lo[2]) // the order of CellsOf
		lists[k] = append(lists[k], f)
	}
	for k, c := range cells {
		dc := v.cells[c]
		switch {
		case len(lists[k]) > 0:
			if dc == nil {
				dc = v.newCell(c)
			}
			if dc.fits == nil {
				dc.fits = new(cellFits)
			}
			v.setFits(dc, lists[k])
		case dc != nil && dc.fits != nil:
			v.freeFits(dc)
			dc.fits = nil
			v.dropEmpty(dc)
		}
	}
}

// setFits says what fittings a cell has now.
func (v *detailView) setFits(dc *detailCell, list []detail.Fitted) {
	f := dc.fits
	if slices.Equal(f.want, list) {
		return
	}
	f.want = list
	f.version++
	v.stir()
	f.gen++ // what a job is making is of the old list
	if a := v.arrivalFor(&f.detailAsking); a != nil {
		v.dropArrival(a)
	}
	there := make(map[detail.Fitted]bool, len(list))
	for _, q := range list {
		there[q] = true
	}
	for i := range f.batches {
		b := &f.batches[i]
		b.items = slices.DeleteFunc(b.items, func(q detail.FittingQuads) bool {
			if there[q.Fitted] {
				return false
			}
			v.blank(b, q.From, q.N)
			return true
		})
	}
}

// blank has quads of a batch draw nothing. They may run on from one mesh
// into the next.
func (v *detailView) blank(b *fitBatch, from, n int) {
	for n > 0 {
		m, at := from/detail.ArrayQuads, from%detail.ArrayQuads
		some := min(n, detail.ArrayQuads-at)
		v.card.blank(&b.meshes[m], at, some)
		from, n = from+some, n-some
	}
}

// freeFits takes a cell's fittings off the card, and drops what is on its
// way. What the cell has is still known.
func (v *detailView) freeFits(dc *detailCell) {
	f := dc.fits
	v.freeBatches(f)
	v.noteHeld(dc)
	v.stir()
	f.level, f.built = detail.Plain, f.version
	f.gen++
	if a := v.arrivalFor(&f.detailAsking); a != nil {
		v.dropArrival(a)
	}
}

func (v *detailView) freeBatches(f *cellFits) {
	v.quads -= f.quads()
	for i := range f.batches {
		for k := range f.batches[i].meshes {
			v.card.free(&f.batches[i].meshes[k])
		}
	}
	f.batches = nil
}

// swapFits puts a cell's new fittings in place of those on the card. Their
// meshes are the cell's own from here on.
func (v *detailView) swapFits(c *arrivingCell) {
	f, m := c.fits, c.mesh
	v.freeBatches(f)
	b := fitBatch{items: m.Fittings, quads: len(m.Pieces)}
	for _, k := range c.spots.fits {
		sent := c.arrival.sent[k]
		sent.users++ // so that send does not free it
		b.meshes = append(b.meshes, sent.gpu)
	}
	f.batches = []fitBatch{b}
	v.quads += len(m.Pieces)
	f.level, f.built = m.Level, c.version
	v.noteHeld(c.cell)
	v.stats.missing += m.Missing
}

// freshMost is the most fittings that one edit has made in its own frame. A
// click puts one down, and an undo or a redo a few. A blueprint with more
// shows them a few frames later, as the jobs make them.
const freshMost = 16

// freshFits is fittings to make in the frame of the edit, all of one cell,
// and what was made of them.
type freshFits struct {
	cell   *detailCell
	list   []detail.Fitted
	level  detail.Level
	quads  []detail.Quad
	items  []detail.FittingQuads
	arrays []detail.Arrays
}

// fresh lists the fittings of chunks that are near enough to be drawn and
// are not on the card: those the edit just put there. It is empty when there
// are more than freshMost.
func (v *detailView) fresh(chunks [][3]int) []*freshFits {
	if v == nil || v.in.Pieces == nil || v.in.PaletteRows == 0 {
		return nil
	}
	var out []*freshFits
	n := 0
	for _, ch := range chunks {
		for _, c := range detail.CellsOf(ch) {
			dc := v.cells[c]
			if dc == nil || dc.fits == nil {
				continue
			}
			level := v.fitLevel(dc, c.Distance(v.eye))
			if level == detail.Plain || dc.fits.level == detail.Plain && len(dc.fits.want) > freshMost {
				continue
			}
			var list []detail.Fitted
			for _, q := range dc.fits.want {
				if !dc.fits.has(q) {
					list = append(list, q)
				}
			}
			if n += len(list); n > freshMost {
				return nil
			}
			if len(list) > 0 {
				out = append(out, &freshFits{cell: dc, list: list, level: level})
			}
		}
	}
	return out
}

// makeFresh makes fresh fittings on goroutines of their own. They read the
// world: nothing may write to it until takeFresh has them. The channel
// holds as many as will come.
func (v *detailView) makeFresh(list []*freshFits) <-chan *freshFits {
	if v == nil || len(list) == 0 {
		return nil
	}
	out := make(chan *freshFits, len(list))
	for _, f := range list {
		w, in, slice := v.world, v.in, v.sliceOf(f.cell.chunk)
		go func() {
			_, in := slicedFor(w, in, slice)
			var light detail.Light = detail.FlatLight{}
			if ch := f.cell.chunk; in.Light != nil {
				light = in.Light(ch[0], ch[1], ch[2])
			}
			f.quads, f.items = detail.MeshFittings(in.Pieces, light, f.cell.cell, f.list, f.level == detail.Fine)
			f.arrays = detail.Vertices(f.quads, in.PaletteRows)
			out <- f
		}()
	}
	return out
}

// takeFresh waits for fresh fittings and puts them on the card. The cell is
// made again by a job, all in one mesh (it is stale since setFits).
func (v *detailView) takeFresh(made <-chan *freshFits) {
	for range cap(made) {
		f := <-made
		b := fitBatch{items: f.items, quads: len(f.quads)}
		for i := range f.arrays {
			// Whatever the frame has spent: a click shows in its own frame.
			b.meshes = append(b.meshes, v.card.send(&f.arrays[i]))
		}
		fits := f.cell.fits
		fits.batches = append(fits.batches, b)
		if fits.level == detail.Plain {
			fits.level = f.level
		}
		v.quads += b.quads
		v.noteHeld(f.cell)
		v.stir()
	}
}

// clicked notes how long an edit of the player's own took of its frame.
func (v *detailView) clicked(d time.Duration) {
	if v != nil {
		v.stats.click, v.stats.mostClick = d, max(v.stats.mostClick, d)
	}
}

// fitsInView lists the cells whose fittings are to be drawn this frame. It
// goes by the cells and not by the chunks drawn: a lamp may hang in a chunk
// that has no block. It goes through no cell but those with fittings on the
// card, always in the same order (fitted): fittings may overlap
// (CanPlaceFitting allows it), and in the order of a map coplanar faces would
// change which colour wins from one frame or machine to another.
func (v *detailView) fitsInView() []*detailCell {
	var out []*detailCell
	for _, dc := range v.fitted {
		if v.sees == nil || v.sees(dc.cell) {
			out = append(out, dc)
		}
	}
	return out
}
