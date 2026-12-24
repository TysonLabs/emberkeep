package main

import (
	"context"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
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
	join   *detailJoin
	sigs   []uint64
	took   time.Duration
}

// detailArrival is what one job made, whose joined vertex arrays are
// being sent to the graphics card, over as many frames as the upload
// budget needs. Its cells are swapped in when all of them are there.
type detailArrival struct {
	cells []*arrivingCell
	join  *detailJoin
	at    rl.Matrix // to the chunk's lowest corner
	sent  []*detailMesh
	// live is how many of the cells are not dropped.
	live int
}

// arrivingCell is one finished cell of a detailArrival.
type arrivingCell struct {
	arrival *detailArrival
	cell    *detailCell
	fits    *cellFits // these are the cell's fittings, or nil
	of      *detailAsking
	mesh    *detail.CellMesh
	spots   *joinedCell
	sig     uint64
	version uint32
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
		b.join = joinCells(chunk, b.meshes)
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
	v.stir()
	c := j.chunk
	a := &detailArrival{join: b.join, at: rl.MatrixTranslate(float32(c[0]*world.ChunkSize), float32(c[1]*world.ChunkSize), float32(c[2]*world.ChunkSize))}
	for k, it := range j.items {
		dc, of := it.cell, it.of
		if k >= len(b.meshes) {
			of.asked = false
			if calledOff && k == len(b.meshes) && of.gen == it.gen {
				of.off++ // the cell the job was in
			}
			continue
		}
		of.off = 0
		if of.gen != it.gen || v.cells[dc.cell] != dc || it.fits != nil && it.fits != dc.fits {
			of.asked = false // forgotten since: it is of blocks that are gone
			continue
		}
		a.cells = append(a.cells, &arrivingCell{arrival: a, cell: dc, fits: it.fits, of: of, mesh: b.meshes[k], spots: &b.join.cells[k], sig: b.sigs[k], version: it.version})
	}
	if a.live = len(a.cells); a.live > 0 {
		v.arriving = append(v.arriving, a)
	}
}

// arrivalOf gives the meshes on their way to the card for a cell's blocks,
// or nil.
func (v *detailView) arrivalOf(dc *detailCell) *arrivingCell { return v.arrivalFor(&dc.detailAsking) }

// arrivalFor is arrivalOf for a cell's blocks or for its fittings.
func (v *detailView) arrivalFor(of *detailAsking) *arrivingCell {
	if !of.asked {
		return nil
	}
	for _, a := range v.arriving {
		for _, c := range a.cells {
			if c.of == of && !c.dropped {
				return c
			}
		}
	}
	return nil
}

// dropArrival gives up a cell's meshes on their way, and the cell may be
// asked for again. With the last cell of its job dropped, those already
// on the card are freed.
func (v *detailView) dropArrival(c *arrivingCell) {
	if c.dropped {
		return
	}
	c.dropped, c.of.asked = true, false
	v.stir()
	a := c.arrival
	if a.live--; a.live > 0 {
		return
	}
	for _, m := range a.sent {
		v.card.free(&m.gpu)
	}
	a.sent, a.join = nil, nil
}

// send hands vertex arrays to the graphics card, the oldest job's first,
// until the frame has sent Policy.UploadBytes: the frame's first upload
// counts too. What is left waits for the next frame. One array is at
// most detail.ArrayQuads quads, so every frame can send one, and a large
// job goes over several frames. Its cells are swapped in when all its
// arrays are on the card.
func (v *detailView) send() {
	bytes := 0
	defer func() { v.stats.sent(bytes) }()
	for len(v.arriving) > 0 {
		a := v.arriving[0]
		for a.live > 0 && len(a.sent) < len(a.join.arrays) {
			next := &a.join.arrays[len(a.sent)]
			n := next.Bytes()
			if bytes > 0 && (bytes+n > v.limits().UploadBytes || !v.work.may(workDetail)) {
				return
			}
			bytes += n
			began := time.Now()
			a.sent = append(a.sent, &detailMesh{gpu: v.card.send(next), at: a.at})
			v.work.did1(workDetail, began)
		}
		if a.live > 0 {
			for _, c := range a.cells {
				if !c.dropped {
					v.swap(c)
				}
			}
			for _, m := range a.sent {
				if m.users == 0 { // its cells were all dropped on the way
					v.card.free(&m.gpu)
				}
			}
			a.sent, a.join = nil, nil
		}
		v.arriving[0] = nil
		v.arriving = v.arriving[1:]
	}
}

// swap puts a cell's new meshes in place of the same parts it holds. A
// part the job did not make is kept as it is (detail.Remake).
func (v *detailView) swap(c *arrivingCell) {
	dc, m, sent := c.cell, c.mesh, c.arrival.sent
	c.of.asked, c.dropped = false, true
	v.stir()
	if c.fits != nil {
		v.swapFits(c)
		return
	}
	if m.Parts&detail.PartShell != 0 {
		v.freeParts(dc, detail.PartShell)
		dc.shell, dc.shellQuads = hold(sent, c.spots.shell), len(m.Shell)
		for s := range dc.sheets {
			dc.sheets[s], dc.sheetQuads[s] = hold(sent, c.spots.sheets[s]), len(m.Sheets[s])
		}
	}
	if m.Parts&detail.PartPlaced != 0 {
		v.freeParts(dc, detail.PartPlaced)
		dc.pieces, dc.pieceQuads = hold(sent, c.spots.pieces), len(m.Pieces)
	}
	v.quads += m.Quads()
	v.setLevel(dc, m.Level)
	dc.sig, dc.built = c.sig, c.version
	v.stats.missing += m.Missing
	if len(dc.shell) == 0 {
		// Nothing to draw in place of the cell's part of Dressed: keep
		// that part drawn, and do not ask again until the cell changes.
		v.freeParts(dc, detail.PartsAll)
		v.setLevel(dc, detail.Plain)
		dc.barren = true
	}
}
