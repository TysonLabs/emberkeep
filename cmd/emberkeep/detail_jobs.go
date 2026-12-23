package main

import (
	"context"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
)

// The jobs that make detail off the frame thread (docs/detail.md, "Off
// the frame thread"). A job is one chunk: its wanted cells, one after the
// other, on one goroutine with one light. At most Policy.Jobs run at
// once, each of another chunk. They read the world, and nothing may write
// to it while they run; but they must not hold the game back as chunk
// meshing does, so whoever is about to write calls them off first
// (callOff): each returns within one layer of blocks of one cell.

// detailJob is one chunk's cells being made on a worker.
type detailJob struct {
	chunk [3]int
	items []detailItem
	// held says the job counts as meshing: its one cell was called off
	// detailHeldAfter times running.
	held   bool
	cancel context.CancelFunc
	done   chan detailBuilt
}

// detailItem is one cell of a job, with what the cell was when the job
// began: a cell forgotten since is dropped when it comes, and one whose
// light went old since stays old.
type detailItem struct {
	cell         *detailCell
	fits         *cellFits // the cell's fittings are what is made, or nil
	of           *detailAsking
	gen, version uint32
}

// detailBuilt is what a job gives back: the cells it finished, in the
// job's order, the signature of the blocks each was made from, and how
// long it took.
type detailBuilt struct {
	meshes []*detail.CellMesh
	sigs   []uint64
	took   time.Duration
}

// detailArrival is one finished cell whose vertex arrays are being sent
// to the graphics card, over as many frames as the upload budget needs.
// The cell is swapped in when all of them are there.
type detailArrival struct {
	cell    *detailCell
	fits    *cellFits // these are the cell's fittings, or nil
	of      *detailAsking
	mesh    *detail.CellMesh
	sig     uint64
	version uint32
	// arrays are the shell's arrays, then its sheets' side by side, then
	// the pieces'; sent holds the meshes of those already on the card.
	// shells is where the shell's end, and sheets where each side's do.
	arrays  []detail.Arrays
	shells  int
	sheets  [6]int
	sent    []rl.Mesh
	dropped bool
}

// start starts jobs for the cells wanted, in their order, one chunk a
// job, until Policy.Jobs run. A chunk that has a job running waits for
// it. A cell that was called off again and again goes alone, in a held
// job.
func (v *detailView) start(wants []detailWant) {
	if v == nil || len(wants) == 0 {
		return
	}
	busy := map[[3]int]bool{}
	for _, j := range v.running {
		busy[j.chunk] = true
	}
	for i := 0; i < len(wants) && len(v.running) < v.limits().Jobs; i++ {
		first := wants[i]
		if busy[first.cell.chunk] {
			continue
		}
		busy[first.cell.chunk] = true
		j := &detailJob{chunk: first.cell.chunk}
		var jobs []detail.Job
		add := func(w detailWant) {
			it := detailItem{cell: w.cell, of: w.asking()}
			if w.parts == detail.PartFittings {
				it.fits = w.cell.fits
			}
			it.of.asked, it.gen, it.version = true, it.of.gen, it.of.version
			j.items = append(j.items, it)
			jobs = append(jobs, detail.Job{Cell: w.cell.cell, Level: w.level, Parts: w.parts})
		}
		if first.asking().off >= detailHeldAfter {
			j.held = true
			add(first)
		} else {
			for _, w := range wants[i:] {
				if w.cell.chunk == j.chunk && w.asking().off < detailHeldAfter {
					add(w)
				}
			}
		}
		v.launch(j, jobs)
	}
}

// asking gives the state of what is wanted: the cell's own, or its
// fittings'.
func (w *detailWant) asking() *detailAsking {
	if w.parts == detail.PartFittings {
		return &w.cell.fits.detailAsking
	}
	return &w.cell.detailAsking
}

// launch runs a job on its own goroutine. The goroutine reads the world
// and nothing else of the view: what it made comes back through done.
func (v *detailView) launch(j *detailJob, jobs []detail.Job) {
	ctx, cancel := context.WithCancel(context.Background())
	j.cancel, j.done = cancel, make(chan detailBuilt, 1)
	w, in, chunk, build, slice := v.world, v.in, j.chunk, v.build, v.sliceOf(j.chunk)
	v.running = append(v.running, j)
	go func() {
		began := time.Now()
		w, in := slicedFor(w, in, slice)
		b := detailBuilt{meshes: build(ctx, w, in, chunk, jobs)}
		// The world is still as the cells were made from: nothing
		// writes to it until this job has returned.
		for _, m := range b.meshes {
			b.sigs = append(b.sigs, detailSignature(w, m.Cell))
		}
		b.took = time.Since(began)
		j.done <- b
	}()
}

// collect takes what the jobs have finished, without waiting for the
// rest, and sends vertex arrays to the card within the frame's budget.
func (v *detailView) collect() {
	if v == nil {
		return
	}
	still := v.running[:0]
	for _, j := range v.running {
		select {
		case b := <-j.done:
			j.cancel()
			v.finished(j, b, false)
		default:
			still = append(still, j)
		}
	}
	for i := len(still); i < len(v.running); i++ {
		v.running[i] = nil
	}
	v.running = still
	v.send()
}

// callOff stops every job and waits for each to return, which it does
// within one layer of blocks of one cell: the game is about to write to
// the world. The cells a job had finished are kept: they are right for
// the world as it was, and the change forgets those it touches
// (changed). The cell it was in is dropped and asked for again; called
// off detailHeldAfter times running, its next job is held.
func (v *detailView) callOff() {
	if v == nil || len(v.running) == 0 {
		return
	}
	began := time.Now()
	for _, j := range v.running {
		j.cancel()
	}
	for i, j := range v.running {
		v.finished(j, <-j.done, true)
		v.running[i] = nil
	}
	v.stats.calledOff += len(v.running)
	v.running = v.running[:0]
	v.stats.waited(time.Since(began))
}

// finished takes a job's cells. Those it did not finish, because it was
// called off, are free to be asked for again.
func (v *detailView) finished(j *detailJob, b detailBuilt, calledOff bool) {
	v.stats.job(b.took, len(b.meshes))
	for k, it := range j.items {
		dc, of := it.cell, it.of
		if k >= len(b.meshes) {
			of.asked = false
			if calledOff && k == len(b.meshes) && of.gen == it.gen {
				of.off++ // the cell the job was in
			}
			continue
		}
		m := b.meshes[k]
		of.off = 0
		if of.gen != it.gen || v.cells[dc.cell] != dc || it.fits != dc.fits && it.fits != nil {
			of.asked = false // forgotten since: it is of blocks that are gone
			continue
		}
		a := &detailArrival{cell: dc, fits: it.fits, of: of, mesh: m, sig: b.sigs[k], version: it.version}
		if m.Parts&detail.PartShell != 0 {
			a.arrays = append(a.arrays, m.ShellArrays...)
		}
		a.shells = len(a.arrays)
		for s := range a.sheets {
			if m.Parts&detail.PartShell != 0 {
				a.arrays = append(a.arrays, m.SheetArrays[s]...)
			}
			a.sheets[s] = len(a.arrays)
		}
		if m.Parts&detail.PartPieces != 0 {
			a.arrays = append(a.arrays, m.PieceArrays...)
		}
		v.arriving = append(v.arriving, a)
	}
}

// arrivalOf gives the meshes on their way to the card for a cell's blocks,
// or nil.
func (v *detailView) arrivalOf(dc *detailCell) *detailArrival { return v.arrivalFor(&dc.detailAsking) }

func (v *detailView) arrivalFor(of *detailAsking) *detailArrival {
	for _, a := range v.arriving {
		if a.of == of && !a.dropped {
			return a
		}
	}
	return nil
}

// dropArrival gives up a cell's meshes on their way: those already on the
// card are freed, and the cell may be asked for again.
func (v *detailView) dropArrival(a *detailArrival) {
	if a.dropped {
		return
	}
	a.dropped = true
	for i := range a.sent {
		v.card.free(&a.sent[i])
	}
	a.sent, a.arrays, a.mesh = nil, nil, nil
	a.of.asked = false
}

// send hands vertex arrays to the graphics card, the oldest cell's first,
// until the frame has sent Policy.UploadBytes: the frame's first upload
// counts too. What is left waits for the next frame. One array is at
// most detail.ArrayQuads quads, so every frame can send one, and a large
// cell goes over several frames. A cell is swapped in when all its
// arrays are on the card.
func (v *detailView) send() {
	bytes := 0
	defer func() { v.stats.sent(bytes) }()
	for len(v.arriving) > 0 {
		a := v.arriving[0]
		for !a.dropped && len(a.sent) < len(a.arrays) {
			next := &a.arrays[len(a.sent)]
			n := next.Bytes()
			if bytes > 0 && bytes+n > v.limits().UploadBytes {
				return
			}
			bytes += n
			a.sent = append(a.sent, v.card.send(next))
		}
		if !a.dropped {
			v.swap(a)
		}
		v.arriving[0] = nil
		v.arriving = v.arriving[1:]
	}
}

// swap puts a cell's new meshes in place of the same parts it holds. A
// part the job did not make is kept as it is (detail.Remake).
func (v *detailView) swap(a *detailArrival) {
	dc, m := a.cell, a.mesh
	a.of.asked = false
	if a.fits != nil {
		v.swapFits(a)
		return
	}
	if m.Parts&detail.PartShell != 0 {
		v.freeParts(dc, detail.PartShell)
		dc.shell, dc.shellQuads = a.sent[:a.shells:a.shells], len(m.Shell)
		from := a.shells
		for s, to := range a.sheets {
			if to > from {
				dc.sheets[s] = a.sent[from:to:to]
			}
			dc.sheetQuads[s] = len(m.Sheets[s])
			from = to
		}
	}
	if m.Parts&detail.PartPlaced != 0 {
		v.freeParts(dc, detail.PartPlaced)
		dc.pieces, dc.pieceQuads = a.sent[a.sheets[5]:], len(m.Pieces)
	}
	v.quads += m.Quads()
	dc.level, dc.sig, dc.built = m.Level, a.sig, a.version
	v.stats.missing += m.Missing
	if len(dc.shell) == 0 {
		// Nothing to draw in place of the cell's part of Dressed: keep
		// that part drawn, and do not ask again until the cell changes.
		v.freeParts(dc, detail.PartsAll)
		dc.level, dc.barren = detail.Plain, true
	}
	a.sent, a.arrays, a.mesh = nil, nil, nil
}
