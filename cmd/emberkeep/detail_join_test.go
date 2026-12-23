package main

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// runQuads is how many quads runs hold.
func runQuads(runs []detailRun) int {
	n := 0
	for _, r := range runs {
		n += int(r.run.VertexCount) / 6
	}
	return n
}

// TestJoinedCellsAreTheCellsThemselves: the joined arrays hold every
// vertex of every cell, moved to where the cell is in its chunk, with the
// runs that say which are whose.
func TestJoinedCellsAreTheCellsThemselves(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.v.in.Set = detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Planks: dips{}})
	f.floor(32, 63, 40, 32, 63)
	chunk := [3]int{1, 1, 1}
	var jobs []detail.Job
	for _, c := range detail.CellsOf(chunk) {
		jobs = append(jobs, detail.Job{Cell: c, Level: detail.Full, Parts: detail.PartsAll})
	}
	build := func() []*detail.CellMesh { return f.v.build(t.Context(), f.w, f.v.in, chunk, jobs) }
	alone, meshes := build(), build()
	j := joinCells(chunk, meshes)
	quads := 0
	for i, m := range alone {
		quads += m.Quads()
		o := m.Cell.Origin()
		check := func(what string, from []detail.Arrays, spots []detailSpot) {
			var want, got detail.Arrays
			for _, a := range from {
				for p, v := range a.Positions {
					want.Positions = append(want.Positions, v+float32(o[p%3]-chunk[p%3]*world.ChunkSize))
				}
				want.UVs, want.Colours = append(want.UVs, a.UVs...), append(want.Colours, a.Colours...)
			}
			for _, s := range spots {
				a, lo, hi := &j.arrays[s.array], int(s.run.first), int(s.run.first+s.run.VertexCount)
				got.Positions = append(got.Positions, a.Positions[lo*3:hi*3]...)
				got.UVs, got.Colours = append(got.UVs, a.UVs[lo*2:hi*2]...), append(got.Colours, a.Colours[lo*4:hi*4]...)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("cell %v: its %s is not what it is alone", m.Cell, what)
			}
		}
		check("shell", m.ShellArrays, j.cells[i].shell)
		check("pieces", m.PieceArrays, j.cells[i].pieces)
		for s := range m.SheetArrays {
			check("sheets", m.SheetArrays[s], j.cells[i].sheets[s])
		}
	}
	held := 0
	for i := range j.arrays {
		held += j.arrays[i].Quads()
		if j.arrays[i].Quads() > detail.ArrayQuads {
			t.Errorf("array %d has %d quads", i, j.arrays[i].Quads())
		}
	}
	if held != quads || quads == 0 {
		t.Errorf("%d quads joined, want %d", held, quads)
	}
}

// TestTheCellsOfAChunkAreOneCall: a chunk's cells that were made together
// are drawn with one call, and a mesh leaves the card with its last cell.
func TestTheCellsOfAChunkAreOneCall(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(0, 31, 40, 0, 31)
	f.mesh([3]int{0, 1, 0})
	f.settle([3]float64{16, 44, 16})
	if len(f.shown()) != 4 {
		t.Fatalf("%d cells in detail, want 4", len(f.shown()))
	}
	draw := func() {
		f.v.stats.cells, f.v.stats.quads, f.v.stats.calls = 0, 0, 0
		for _, c := range detail.CellsOf([3]int{0, 1, 0}) {
			if dc := f.v.cells[c]; dc.shown() {
				f.v.show(dc)
			}
		}
		f.v.noteCells()
		f.v.noted()
	}
	draw()
	if st := f.v.stats; st.calls != 1 || st.meshes != 1 || st.cells != 4 || st.quads != f.v.quads {
		t.Errorf("4 cells drawn with %d calls to %d meshes, %d quads of %d", st.calls, st.meshes, st.quads, f.v.quads)
	}
	live := f.card.live
	for i, c := range []detail.Cell{{0, 2, 0}, {1, 2, 1}, {1, 2, 0}} {
		f.v.forget([]detail.Cell{c})
		draw()
		if f.card.live != live || f.v.stats.cells != 3-i {
			t.Fatalf("with %d cells forgotten: %d meshes on the card, want %d", i+1, f.card.live, live)
		}
	}
	f.v.forget([]detail.Cell{{0, 2, 1}})
	if f.card.live != 0 || f.v.quads != 0 {
		t.Errorf("with all forgotten: %d meshes and %d quads on the card", f.card.live, f.v.quads)
	}
}

// TestACellForgottenOnItsWayLeavesTheOthers: the cells of a job that was
// half sent are swapped in without the one that was forgotten, and with
// all of them forgotten nothing stays on the card.
func TestACellForgottenOnItsWayLeavesTheOthers(t *testing.T) {
	f := newDetailFixture(t, detail.Low) // 1 MB a frame: one array
	f.v.build = bigBuild(detail.ArrayQuads)
	eye := [3]float64{16, 40, 16}
	cells := []detail.Cell{{0, 2, 0}, {1, 2, 0}, {0, 2, 1}}
	for _, c := range cells {
		f.v.source(c, true, false)
	}
	half := func() {
		t.Helper()
		f.frame(eye)
		f.wait()
		f.frame(eye)
		if len(f.v.arriving) != 1 || f.card.live != 1 || len(f.shown()) != 0 {
			t.Fatalf("%d jobs on their way with %d meshes on the card", len(f.v.arriving), f.card.live)
		}
	}
	half()
	f.v.forget(cells[:1])
	f.v.collect()
	f.v.collect()
	if dc := f.v.cells[cells[0]]; dc.shown() || dc.asked || len(f.shown()) != 2 || f.v.quads != 2*detail.ArrayQuads || f.card.live != 2 {
		t.Fatalf("%d cells in detail with %d quads in %d meshes, want the two not forgotten", len(f.shown()), f.v.quads, f.card.live)
	}
	f.v.reset()
	if f.card.live != 0 || f.v.quads != 0 {
		t.Fatalf("reset left %d meshes, %d quads", f.card.live, f.v.quads)
	}
	half()
	f.v.forget(cells)
	f.v.collect()
	if f.card.live != 0 || len(f.v.arriving) != 0 {
		t.Fatalf("all forgotten on their way: %d meshes on the card, %d jobs on their way", f.card.live, len(f.v.arriving))
	}
}

// TestAFrameLooksOnlyAtTheCellsNear: what a frame goes through does not
// grow with the land, and is nothing once all is there and the eye stands
// still; and whatever may give a cell to make has it looked for again.
func TestAFrameLooksOnlyAtTheCellsNear(t *testing.T) {
	look := func(side int) (looked int, f *detailFixture) {
		f = newDetailFixture(t, detail.High)
		f.v.build = bigBuild(1)
		for x := range side {
			for z := range side {
				f.v.source(detail.Cell{x, 2, z}, true, false)
			}
		}
		f.v.want([3]float64{8, 40, 8}, nil, nil)
		return f.v.stats.looked, f
	}
	small, _ := look(40)
	large, f := look(110)
	if small != large || small == 0 || small > 1600 {
		t.Fatalf("a frame looks at %d cells in a small land and %d in a large one", small, large)
	}
	eye := [3]float64{8, 40, 8}
	f.settle(eye)
	f.v.stats.looked = 0
	for range 10 {
		f.frame(eye)
	}
	f.frame([3]float64{8.5, 40, 8})
	if f.v.stats.looked != 0 {
		t.Errorf("with all there and the eye still, %d cells were looked at", f.v.stats.looked)
	}
	again := func(what string, do func()) {
		t.Helper()
		do()
		f.v.stats.looked = 0
		f.frame(eye)
		if f.v.stats.looked == 0 {
			t.Errorf("%s: no cell was looked for", what)
		}
		f.settle(eye)
	}
	again("a cell forgotten", func() { f.v.forget([]detail.Cell{{1, 2, 1}}) })
	again("an older light", func() { f.v.refresh([][3]int{{0, 1, 0}}) })
	again("a new cell", func() { f.v.source(detail.Cell{0, 3, 0}, true, false) })
	again("a chunk meshed", func() { f.v.meshed([3]int{0, 1, 0}) })
	again("another quality", func() { f.v.setQuality(detail.Medium) })
	again("a step", func() { eye[0] += 2 })
	// A cell with nothing to dress any more is out of its column too.
	f.v.source(detail.Cell{0, 2, 0}, false, false)
	n := 0
	for _, list := range f.v.columns {
		for i, dc := range list {
			n++
			if dc.place != i || f.v.cells[dc.cell] != dc {
				t.Fatalf("cell %v is out of its place", dc.cell)
			}
		}
	}
	if n != len(f.v.cells) {
		t.Errorf("%d cells in the columns, %d known", n, len(f.v.cells))
	}
}
