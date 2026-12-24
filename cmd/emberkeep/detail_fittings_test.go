package main

import (
	"context"
	"slices"
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The small things players put on their builds, and the mixed blocks, in the
// client (docs/detail.md, "Players' pieces").

var hungLamp = world.Fitting{ID: world.LitFitting, At: [3]uint8{4, 0, 4}, Turn: 2}

// put puts a fitting in the world as a click does, or fails the test.
func (f *detailFixture) put(at [3]int, q world.Fitting) build.Edit {
	f.t.Helper()
	f.s.settle()
	e := build.PlaceFittingIf(f.w, at, q, build.Rules{})
	if e.Changed != 1 {
		f.t.Fatal("the fitting was refused")
	}
	return e
}

// take takes one as a click does.
func (f *detailFixture) take(at [3]int, q world.Fitting) build.Edit {
	f.t.Helper()
	f.s.settle()
	e := build.TakeFittingIf(f.w, at, q, nil)
	if e.Changed != 1 {
		f.t.Fatal("the fitting was not taken")
	}
	return e
}

// drawnFits lists the fittings that are on the card and not blanked.
func (f *detailFixture) drawnFits() []detail.Fitted {
	var out []detail.Fitted
	for _, dc := range f.v.fitsInView() {
		for _, b := range dc.fits.batches {
			for _, q := range b.items {
				out = append(out, q.Fitted)
			}
		}
	}
	return out
}

// held checks that the count of quads and of meshes is that of what is held,
// and that the lists a frame goes by agree with the cells.
func (f *detailFixture) held() {
	f.t.Helper()
	quads, fitted, holds, inColumns := 0, 0, 0, 0
	meshes := map[*detailMesh]bool{}
	own := 0
	note := func(runs []detailRun) {
		for _, r := range runs {
			meshes[r.mesh] = true
		}
	}
	for c, dc := range f.v.cells {
		quads += dc.quads()
		note(dc.shell)
		note(dc.pieces)
		for i := range dc.sheets {
			note(dc.sheets[i])
		}
		has := false
		if dc.fits != nil {
			quads += dc.fits.quads()
			for _, b := range dc.fits.batches {
				own += len(b.meshes)
			}
			if has = len(dc.fits.batches) > 0; has {
				fitted++
			}
		}
		if has || dc.level != detail.Plain {
			holds++
			if !f.v.holds[dc] {
				f.t.Errorf("the cell %v holds something and is not in holds", c)
			}
		}
		if list := f.v.columns[[2]int{dc.chunk[0], dc.chunk[2]}]; dc.place >= len(list) || list[dc.place] != dc {
			f.t.Errorf("the cell %v is not in its column", c)
		}
	}
	for _, list := range f.v.columns {
		inColumns += len(list)
	}
	if fitted != len(f.v.fitted) || holds != len(f.v.holds) || inColumns != len(f.v.cells) {
		f.t.Errorf("fitted %d, holds %d, columns %d; the %d cells say %d, %d", len(f.v.fitted), len(f.v.holds), inColumns, len(f.v.cells), fitted, holds)
	}
	if quads != f.v.quads || len(meshes)+own != f.card.live {
		f.t.Errorf("%d quads and %d meshes are counted, %d and %d held", f.v.quads, f.card.live, quads, len(meshes)+own)
	}
}

// What a player puts down while the view is calm (nothing left to make, the
// eye still) is made: at once for the player's own click, with the frame's
// budget all spent too, and by a job for another player's. So with detail
// off, where nothing else is ever made; and nothing is left behind when it is
// taken.
func TestAFittingInACalmView(t *testing.T) {
	at := [3]int{40, 41, 40}
	eye := [3]float64{28, 44, 44} // in the next chunk
	for _, q := range []detail.Quality{detail.High, detail.Off} {
		for _, own := range []bool{true, false} {
			f := newDetailFixture(t, q)
			f.floor(36, 43, 40, 36, 43)
			f.mesh([3]int{1, 1, 1})
			f.settle(eye)
			f.frame(eye)
			if !f.v.calm(eye) || !f.v.settled() {
				t.Fatalf("%v: the view is not calm", q)
			}
			f.v.work = &frameWork{turn: int(workKinds) - 1}
			f.v.work.spent[workCover] = 2 * frameWorkMost
			if f.v.work.may(workDetail) {
				t.Fatal("the frame has budget left")
			}
			e := f.put(at, hungLamp)
			if own {
				f.s.remesh(f.w, e.Now())
				if len(f.drawnFits()) != 1 {
					t.Errorf("%v: the click is not drawn in its own frame", q)
				}
			} else {
				f.s.queue(e.Now())
				f.finish()
			}
			f.settle(eye)
			dc := f.v.cells[detail.CellOf(at[0], at[1], at[2])]
			if len(f.drawnFits()) != 1 || dc.fits.stale() || len(dc.fits.batches) != 1 {
				t.Fatalf("%v, own %v: the lamp was not made: %d drawn", q, own, len(f.drawnFits()))
			}
			f.held()
			f.frame(eye)
			if !f.v.calm(eye) {
				t.Errorf("%v: the view does not come to rest", q)
			}
			e = f.take(at, hungLamp)
			f.s.queue(e.Now())
			f.finish()
			f.settle(eye)
			if len(f.drawnFits()) != 0 || len(f.v.fitted) != 0 {
				t.Errorf("%v: a lamp that was taken is held", q)
			}
			f.held()
		}
	}
}

// A frame with fittings about goes through no cell but the near ones, and
// through none of the land's to list what to draw.
func TestFarFittingsAreNotLookedAt(t *testing.T) {
	f := newDetailFixture(t, detail.Off)
	near, far := [3]int{40, 41, 40}, [3]int{600, 41, 600}
	for _, at := range [][3]int{near, far} {
		f.w.AddFitting(at[0], at[1], at[2], hungLamp)
	}
	f.mesh([3]int{1, 1, 1}, [3]int{18, 1, 18})
	f.v.stats.looked = 0
	f.settle([3]float64{42, 44, 44})
	if frames := f.v.stats.frames; f.v.stats.looked > frames {
		t.Errorf("%d cells were looked at in %d frames, with one near", f.v.stats.looked, frames)
	}
	if got := f.drawnFits(); len(got) != 1 || got[0].Home != near {
		t.Errorf("%+v is drawn, want the near lamp", got)
	}
	f.settle([3]float64{602, 44, 604}) // the eye goes there
	if got := f.drawnFits(); len(got) != 1 || got[0].Home != far {
		t.Errorf("%+v is drawn, want the lamp the eye went to", got)
	}
	f.held()
}

// A lamp that a player puts down or takes shows so in the frame of the
// click, with no job, in a chunk with no block too; the others of its cell
// stay drawn all the while.
func TestAFittingShowsInTheFrameOfTheClick(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	at := [3]int{40, 44, 40}
	eye := [3]float64{42, 44, 44}
	f.settle(eye)
	e := f.put(at, hungLamp)
	f.s.remesh(f.w, e.Now())
	if got := f.drawnFits(); len(got) != 1 || got[0] != (detail.Fitted{Home: at, Fitting: hungLamp}) {
		t.Fatalf("after the click %+v is drawn", got)
	}
	f.held()
	f.settle(eye)
	dc := f.v.cells[detail.CellOf(at[0], at[1], at[2])]
	if len(f.drawnFits()) != 1 || len(dc.fits.batches) != 1 || dc.fits.level != detail.Full || dc.fits.stale() {
		t.Fatalf("a job did not make it again: %d batches at %v", len(dc.fits.batches), dc.fits.level)
	}
	if want := detail.Build(f.w, f.v.in, dc.cell, detail.Full); dc.fits.quads() != len(want.Pieces) || len(want.Pieces) == 0 {
		t.Errorf("%d quads, want %d", dc.fits.quads(), len(want.Pieces))
	}
	sign := world.Fitting{ID: 7, At: [3]uint8{8, 0, 8}}
	e = f.put(at, sign)
	f.s.remesh(f.w, e.Now())
	if len(f.drawnFits()) != 2 || len(dc.fits.batches) != 2 {
		t.Fatalf("with a second one, %d are drawn", len(f.drawnFits()))
	}
	f.settle(eye)
	blanked := f.card.blanked
	e = f.take(at, hungLamp)
	f.s.remesh(f.w, e.Now())
	if got := f.drawnFits(); len(got) != 1 || got[0].Fitting != sign || f.card.blanked == blanked {
		t.Fatalf("after the lamp was taken %+v is drawn, %d quads blanked", got, f.card.blanked-blanked)
	}
	f.held()
	e = f.take(at, sign)
	f.s.remesh(f.w, e.Now())
	if len(f.drawnFits()) != 0 || len(f.v.cells) != 0 || f.card.live != 0 || f.v.quads != 0 {
		t.Errorf("with none left %d cells are known, %d meshes held", len(f.v.cells), f.card.live)
	}
}

// The fittings stay drawn when a block of their cell changes, and while the
// pop of a placed block holds its chunk; what was put down while a job of
// the cell ran is not lost with it.
func TestFittingsStayWhileTheirCellChanges(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(36, 43, 40, 36, 43)
	at, chunk := [3]int{40, 41, 40}, [3]int{1, 1, 1}
	f.w.AddFitting(at[0], at[1], at[2], hungLamp)
	f.mesh(chunk)
	eye := [3]float64{42, 44, 44}
	f.settle(eye)
	dc := f.v.cells[detail.CellOf(at[0], at[1], at[2])]
	if !dc.shown() || len(f.drawnFits()) != 1 {
		t.Fatal("the floor and the lamp are not both drawn")
	}
	f.s.settle()
	e := build.Place(f.w, [3]int{38, 41, 38}, 1, world.Stone)
	f.s.remesh(f.w, e.Now())
	if dc.shown() || len(f.drawnFits()) != 1 {
		t.Fatalf("after a block: the floor in detail %v, %d lamps", dc.shown(), len(f.drawnFits()))
	}
	f.v.hold([][3]int{chunk})
	f.settle(eye)
	if dc.shown() || dc.fits.stale() || len(f.drawnFits()) != 1 {
		t.Errorf("held by a pop: the floor in detail %v, the lamp stale %v", dc.shown(), dc.fits.stale())
	}
	f.v.meshed(chunk)
	f.s.queue([][3]int{chunk}) // its light is old
	f.finish()
	f.frame(eye)
	f.wait() // a job has made the cell, and nobody has taken it
	sign := world.Fitting{ID: 7, At: [3]uint8{8, 0, 8}}
	e = f.put(at, sign)
	f.s.remesh(f.w, e.Now())
	f.v.collect()
	if len(f.drawnFits()) != 2 {
		t.Fatalf("%d fittings are drawn, want 2: the job was of the world before", len(f.drawnFits()))
	}
	f.settle(eye)
	if len(f.drawnFits()) != 2 || !dc.shown() || len(dc.fits.batches) != 1 {
		t.Errorf("in the end %d fittings in %d batches", len(f.drawnFits()), len(dc.fits.batches))
	}
	f.held()
}

// Fittings are whole near by, at half fineness to Fine's reach, and gone
// further on; with detail off and in the plain look they are at half fineness
// to 32 blocks, and no block is dressed.
func TestFittingsByDistanceAndSetting(t *testing.T) {
	at := [3]int{40, 41, 40}
	for _, c := range []struct {
		q     detail.Quality
		look  look
		dist  float64
		level detail.Level
	}{
		{detail.High, lit, 10, detail.Full}, {detail.High, lit, 60, detail.Fine}, {detail.High, lit, 120, detail.Plain},
		{detail.Low, lit, 10, detail.Fine}, {detail.Low, lit, 40, detail.Plain},
		{detail.Ultra, lit, 150, detail.Full},
		{detail.Off, lit, 10, detail.Fine}, {detail.Off, lit, 40, detail.Plain},
		{detail.High, plain, 10, detail.Fine}, {detail.High, plain, 40, detail.Plain},
	} {
		f := newDetailFixture(t, c.q)
		f.s.look = c.look
		f.floor(36, 43, 40, 36, 43)
		f.w.AddFitting(at[0], at[1], at[2], hungLamp)
		f.mesh([3]int{1, 1, 1})
		f.settle([3]float64{48 + c.dist, 41, 40}) // the cell ends at 48
		dc := f.v.cells[detail.CellOf(at[0], at[1], at[2])]
		if dc.fits.level != c.level || (len(f.drawnFits()) > 0) != (c.level != detail.Plain) {
			t.Errorf("%v, %v look, %v blocks away: at %v, want %v", c.q, c.look, c.dist, dc.fits.level, c.level)
		}
		if dressed := c.q != detail.Off && c.look == lit; dressed != (dc.far || dc.near) || !dressed && dc.shown() {
			t.Errorf("%v, %v look: dressed %v", c.q, c.look, dc.far || dc.near)
		}
		f.held()
		f.v.reset()
		if f.card.live != 0 || f.v.quads != 0 || len(dc.fits.want) != 1 {
			t.Errorf("reset leaves %d meshes and %d quads", f.card.live, f.v.quads)
		}
	}
}

// Over the budget the farthest fittings go first, and are not made and freed
// again and again.
func TestTheBudgetHoldsForFittings(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	var chunks [][3]int
	for i := range 4 {
		f.w.AddFitting(40+16*i, 41, 40, hungLamp)
		chunks = append(chunks, [3]int{(40 + 16*i) / world.ChunkSize, 1, 1})
	}
	f.mesh(chunks...)
	one := len(detail.Build(f.w, f.v.in, detail.CellOf(40, 41, 40), detail.Full).Pieces)
	f.v.policy.MaxQuads = one*2 + one/2
	eye := [3]float64{36, 41, 40}
	f.settle(eye)
	f.count()
	for range 5 {
		f.wait()
		f.frame(eye)
	}
	if n := f.built.Load(); n != 0 {
		t.Errorf("%d cells made again at the budget's edge", n)
	}
	var homes []int
	for _, q := range f.drawnFits() {
		homes = append(homes, q.Home[0])
	}
	slices.Sort(homes)
	if !slices.Equal(homes, []int{40, 56}) {
		t.Errorf("the lamps at %v are drawn, want the two nearest", homes)
	}
	f.held()
}

// While the workshop's top layers are hidden, so are the fittings in them,
// and those below are drawn.
func TestHiddenLayersHideTheirFittings(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	x, y := workshop.Min+4, workshop.Floor
	f.w.AddFitting(x, y+1, x, hungLamp)
	f.w.AddFitting(x, y+6, x, hungLamp)
	f.mesh(workshop.Chunk)
	eye := [3]float64{float64(x), float64(y + 3), float64(x)}
	f.settle(eye)
	if len(f.drawnFits()) != 2 {
		t.Fatalf("%d lamps are drawn, want 2", len(f.drawnFits()))
	}
	show := func(layers int) {
		f.s.slice = layers
		f.s.remesh(f.w, [][3]int{workshop.Chunk})
	}
	show(3)
	if got := f.drawnFits(); len(got) != 1 || got[0].Home[1] != y+1 {
		t.Fatalf("with 3 layers shown %+v is drawn", got)
	}
	f.v.slice = 3
	f.settle(eye)
	if got := f.drawnFits(); len(got) != 1 || got[0].Home[1] != y+1 {
		t.Fatalf("made again with 3 layers shown, %+v is drawn", got)
	}
	show(0)
	if len(f.drawnFits()) != 2 {
		t.Errorf("with all layers shown again %d lamps are drawn", len(f.drawnFits()))
	}
}

// Many fittings of one edit (a blueprint) are left to the jobs, and come. They
// fill more than one mesh, and one is taken out from between the others.
func TestABlueprintsFittingsComeFromTheJobs(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	chunk := [3]int{1, 1, 1}
	eye := [3]float64{40, 44, 40}
	var homes [][3]int
	for i := range 200 {
		h := [3]int{32 + i%16, 34 + i/256, 32 + i/16}
		f.w.AddFitting(h[0], h[1], h[2], hungLamp)
		homes = append(homes, h)
	}
	f.s.remesh(f.w, [][3]int{chunk})
	if n := len(f.drawnFits()); n != 0 {
		t.Errorf("%d made in the frame, more than %d", n, freshMost)
	}
	f.settle(eye)
	dc := f.v.cells[detail.CellOf(40, 41, 40)]
	if n := len(f.drawnFits()); n != len(homes) || len(dc.fits.batches[0].meshes) < 2 {
		t.Fatalf("%d are drawn in %d meshes, want %d in more than one", n, len(dc.fits.batches[0].meshes), len(homes))
	}
	for _, h := range homes {
		f.w.TakeFitting(h[0], h[1], h[2], hungLamp)
		f.v.changed([][3]int{chunk}) // the card panics for quads it does not have
	}
	if f.card.live != 0 {
		t.Errorf("%d meshes are left", f.card.live)
	}
}

// The mixed and chipped blocks of a cell are drawn with every cube to
// Fine's reach, and at half fineness from there on.
func TestMixedBlocksByDistance(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	c := new(world.Cubes)
	for i := range c {
		c[i] = []world.BlockID{world.Plaster, world.Timber}[i%2]
	}
	f.w.PutCubes(40, 40, 40, c)
	f.mesh([3]int{1, 1, 1})
	d := &f.s.chunks[f.s.where[[3]int{1, 1, 1}]]
	k := mesh.DressedPart(8, 8, 8)
	if d.cell(k) != detail.CellOf(40, 40, 40) || d.partedFaces[k] <= d.coarseFaces[k] || d.coarseFaces[k] == 0 {
		t.Fatalf("cell %v has %d faces, %d at half fineness", d.cell(k), d.partedFaces[k], d.coarseFaces[k])
	}
	for _, x := range []struct {
		q    detail.Quality
		dist float64
		fine bool
	}{{detail.High, 95, true}, {detail.High, 97, false}, {detail.Low, 31, true}, {detail.Low, 33, false}, {detail.Off, 95, true}, {detail.Off, 97, false}} {
		f.v.quality = x.q
		if m, _ := d.partedOf(k, [3]float64{48 + x.dist, 40, 40}, f.s.cubesReach()); (m == &d.parted[k]) != x.fine {
			t.Errorf("%v at %v blocks: every cube %v", x.q, x.dist, !x.fine)
		}
	}
	if (&scene{}).cubesReach() != 96 {
		t.Error("with no detail at all the reach is not High's")
	}
}

// The player's own edit does not wait for the chunks the workers have in
// hand: they are called off, keep their old meshes and go first again. One
// that was called off twice is waited for.
func TestAnEditCallsTheMeshingOff(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	chunk, other := [3]int{0, 1, 0}, [3]int{2, 1, 2}
	f.mesh(chunk)
	job := func() {
		// A job that ends only when it is called off.
		r := &f.s.again
		f.s.start(f.w, 1)
		stop := r.stop
		r.job = mesh.BuildAsyncWith(context.Background(), f.w, [][3]int{chunk}, 1, func(w *world.World, cx, cy, cz int) *mesh.ChunkMesh {
			for !stop.Load() {
				time.Sleep(time.Millisecond)
			}
			return nil
		})
	}
	f.s.queue([][3]int{chunk, other})
	for n := 1; n <= remeshHeldAfter; n++ {
		job()
		f.s.settle()
		if w := f.s.again.waiting; f.s.again.job != nil || len(w) != 2 || w[0] != chunk || f.s.again.off[chunk] != n {
			t.Fatalf("called off %d times: %v wait", n, w)
		}
	}
	f.s.start(f.w, 1)
	stop := f.s.again.stop
	f.s.settle()
	if w := f.s.again.waiting; stop.Load() || len(w) != 1 || w[0] != other || len(f.s.again.off) != 0 {
		t.Errorf("a chunk called off %d times is called off again: %v wait", remeshHeldAfter, w)
	}
	f.s.start(f.w, 1)
	f.s.forgetMeshing()
	f.s.settle()
	if len(f.s.again.waiting) != 0 {
		t.Error("a chunk of a world that was left waits")
	}
}

// The ghost of a copy keeps the small things of the cells it fills, a cell
// with no block too, and no others.
func TestTheGhostHasTheCopysFittings(t *testing.T) {
	src := new(world.World)
	src.Set(2, 0, 2, world.Planks)
	src.AddFitting(2, 1, 2, hungLamp)
	src.AddFitting(4, 1, 2, hungLamp)
	s, err := build.ReadBlueprint(build.TakeBlueprint(src, [3]int{}))
	if err != nil {
		t.Fatal(err)
	}
	w := new(world.World)
	c := build.Copy{At: [3]int{40, 40, 40}}
	plan := build.StampPlan(w, s, c, build.Rules{})
	if len(plan.Cells) != 3 {
		t.Fatalf("the stamp fills %v", plan.Cells)
	}
	keep := plan.Cells[:2]
	got, chunks := ghostWorld(&copyGhost{shape: s, copy: c, cells: keep})
	n := 0
	for _, ch := range chunks {
		lo := [3]int{ch[0] * world.ChunkSize, ch[1] * world.ChunkSize, ch[2] * world.ChunkSize}
		for _, q := range detail.FittingsInBox(got, lo, [3]int{lo[0] + world.ChunkSize, lo[1] + world.ChunkSize, lo[2] + world.ChunkSize}) {
			if !slices.Contains(keep, q.Home) {
				t.Errorf("a small thing at %v, which is not filled", q.Home)
			}
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d small things in the ghost, want 1", n)
	}
}

// The picture of every kind has all of it in view, and its colours are the
// plain look's light, solid; a ghost's are see-through.
func TestTheLibrarysPictureOfASmallThing(t *testing.T) {
	kinds, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	_, _, rows := detail.Palette()
	cell := detail.CellOf(thingAt[0], thingAt[1], thingAt[2])
	for i := range kinds.All() {
		k := &kinds.All()[i]
		quads, _ := detail.MeshFittings(lib, detail.FlatLight{}, cell, []detail.Fitted{thingShown(k)}, false)
		if len(quads) == 0 {
			t.Fatalf("%s has no picture", k.Piece)
		}
		lo, hi := thingBox(k, cell)
		for q := range quads {
			for _, c := range quads[q].Corners() {
				for a := range c {
					if float64(c[a]) < lo[a]-1e-4 || float64(c[a]) > hi[a]+1e-4 {
						t.Fatalf("%s: a corner at %v is out of %v to %v", k.Piece, c, lo, hi)
					}
				}
			}
		}
		for _, a := range shownThings(quads, rows, rl.White, ghostAlpha) {
			for v := 0; v < len(a.Colours); v += 4 {
				if a.Colours[v+3] != ghostAlpha || a.Colours[v] != a.Colours[v+1] || a.Colours[v] < 100 {
					t.Fatalf("%s: colour %v", k.Piece, a.Colours[v:v+4])
				}
			}
		}
	}
}

// Cells of fittings are drawn in a fixed order. Fittings may overlap across
// cells, so map iteration must not decide which coplanar face wins.
func TestFittingsInViewHaveAFixedOrder(t *testing.T) {
	v := &detailView{cells: map[detail.Cell]*detailCell{}}
	for i := range 48 {
		c := detail.Cell{47 - i, (i * 17) % 11, (i * 29) % 13}
		dc := v.newCell(c)
		dc.fits = &cellFits{batches: []fitBatch{{quads: 1}}}
		v.noteHeld(dc)
	}
	for range 64 { // map iteration begins at different buckets across calls
		got := v.fitsInView()
		if len(got) != len(v.cells) {
			t.Fatalf("%d cells in view, want %d", len(got), len(v.cells))
		}
		for i := 1; i < len(got); i++ {
			if !cellBefore(got[i-1].cell, got[i].cell) {
				t.Fatalf("cells are not in fixed order at %v, %v", got[i-1].cell, got[i].cell)
			}
		}
	}
}

// BenchmarkOneClick is the whole of a click of the player's own in the frame:
// the jobs called off, the chunks to draw at once made side by side, and the
// small thing. It leaves out the graphics card. The house is that of
// internal/mesh's BenchmarkClickNearALamp, and the limit is 16 ms
// (docs/fine-building.md, "One click").
func BenchmarkOneClick(b *testing.B) {
	for _, r := range []struct {
		name  string
		at    [3]int
		thing bool
	}{{"inside", [3]int{67, 65, 67}, false}, {"corner", [3]int{63, 63, 63}, false}, {"small thing", [3]int{67, 65, 67}, true}} {
		b.Run(r.name, func(b *testing.B) {
			f := newDetailFixture(b, detail.High)
			var all [][3]int
			for x := 40; x < 88; x++ {
				for z := 40; z < 88; z++ {
					for y := 40; y < 60; y++ {
						f.w.Set(x, y, z, world.Dirt)
					}
				}
			}
			for i := range 13 * 13 * 9 {
				x, y, z := i%13, i/169, i/13%13
				if x > 0 && x < 12 && z > 0 && z < 12 && y < 8 && y != 4 {
					continue
				}
				c := new(world.Cubes)
				for i := range c {
					c[i] = []world.BlockID{world.Plaster, world.Timber}[i/(2*world.Parts*world.Parts)%2]
				}
				f.w.PutCubes(57+x, 60+y, 57+z, c)
			}
			f.w.AddFitting(65, 65, 65, hungLamp)
			for i := range 27 {
				all = append(all, [3]int{1 + i%3, 1 + i/9, 1 + i/3%3})
			}
			f.mesh(all...)
			eye := [3]float64{66, 64, 66}
			f.settle(eye)
			f.w.Set(r.at[0], r.at[1], r.at[2], world.Air)
			f.s.remesh(f.w, all)
			f.settle(eye)
			var most time.Duration
			on := false
			for b.Loop() {
				b.StopTimer()
				f.s.queue([][3]int{{1, 1, 1}, {2, 2, 2}}) // another player builds
				f.s.start(f.w, 2)
				b.StartTimer()
				f.s.settle()
				on = !on
				var e build.Edit
				switch {
				case r.thing && on:
					e = build.PlaceFittingIf(f.w, r.at, hungLamp, build.Rules{})
				case r.thing:
					e = build.TakeFittingIf(f.w, r.at, hungLamp, nil)
				case on:
					e = build.PlaceIf(f.w, r.at, 1, world.Stone, nil)
				default:
					e = build.BreakIf(f.w, r.at, 1, nil)
				}
				f.s.remesh(f.w, e.Now())
				f.s.queue(e.Later)
				most = max(most, f.v.stats.click)
				f.s.remeshTime(time.Now())
				b.StopTimer()
				f.s.again.waiting, f.s.again.queued, f.s.again.off = nil, nil, nil
				b.StartTimer()
			}
			b.ReportMetric(ms(most), "ms/most")
		})
	}
}
