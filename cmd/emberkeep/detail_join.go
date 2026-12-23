package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
)

// Few meshes for many cells (docs/detail.md, "What detail costs a frame").
//
// Each mesh drawn costs the frame thread the same, large or small, and a
// cell by itself is one to eight of them. So what one job makes, the
// wanted cells of one chunk, goes to the card joined: the cells' shells,
// one after the other, then their sheets, and their pieces apart. A cell
// then holds runs of vertices in meshes it shares, and runs that touch
// are one call. A shared mesh leaves the card with the last cell that has
// a run in it. Pieces are apart from shells because they change by
// themselves (detail.Remake).
//
// What players put on their builds (detail.PartFittings) is not joined: a
// thing that is taken is blanked out of its cell's own mesh, by its place
// in it, and the cell's others stay (detail_fittings.go).

// detailMesh is one mesh of detail on the card, shared by the cells of a
// job. Its vertices are in blocks from the chunk's lowest corner.
type detailMesh struct {
	gpu rl.Mesh
	at  rl.Matrix
	// users is how many runs of cells are in it.
	users int
	// runs is what this frame draws of it (detailView.note).
	runs []meshRun
}

// detailRun is a cell's run of vertices in a mesh.
type detailRun struct {
	mesh *detailMesh
	run  meshRun
}

// detailSpot is a detailRun before its mesh is on the card: the run in
// one of the join's arrays.
type detailSpot struct {
	array int
	run   meshRun
}

// joinedCell says where one cell's parts are in a detailJoin.
type joinedCell struct {
	shell, pieces []detailSpot
	sheets        [6][]detailSpot
	// fits are the arrays of the cell's fittings, which are not joined.
	fits []int
}

// detailJoin is a job's cells as vertex arrays of at most
// detail.ArrayQuads quads each. A worker makes it.
type detailJoin struct {
	arrays []detail.Arrays
	cells  []joinedCell
}

// joinCells joins the vertex arrays of cells of one chunk, and takes them
// from the cells' meshes.
func joinCells(chunk [3]int, meshes []*detail.CellMesh) *detailJoin {
	j := &detailJoin{cells: make([]joinedCell, len(meshes))}
	total := func(of func(m *detail.CellMesh) int) (n int) {
		for _, m := range meshes {
			n += of(m)
		}
		return n
	}
	left := 0  // quads still to come of the group being joined
	open := -1 // the array with room, or -1
	add := func(m *detail.CellMesh, from []detail.Arrays) (spots []detailSpot) {
		o := m.Cell.Origin()
		by := [3]float32{}
		for a := range by {
			by[a] = float32(o[a] - chunk[a]*2*detail.CellSize)
		}
		for i := range from {
			a := &from[i]
			for at, n := 0, a.Quads(); at < n; {
				if open < 0 || j.arrays[open].Quads() == detail.ArrayQuads {
					room := min(left, detail.ArrayQuads)
					j.arrays = append(j.arrays, detail.Arrays{
						Positions: make([]float32, 0, room*18),
						UVs:       make([]float32, 0, room*12),
						Colours:   make([]uint8, 0, room*24),
					})
					open = len(j.arrays) - 1
				}
				to := &j.arrays[open]
				first := to.Quads()
				k := min(n-at, detail.ArrayQuads-first)
				for p := at * 18; p < (at+k)*18; p += 3 {
					to.Positions = append(to.Positions, a.Positions[p]+by[0], a.Positions[p+1]+by[1], a.Positions[p+2]+by[2])
				}
				to.UVs = append(to.UVs, a.UVs[at*12:(at+k)*12]...)
				to.Colours = append(to.Colours, a.Colours[at*24:(at+k)*24]...)
				spots = append(spots, detailSpot{open, meshRun{int32(first * 6), int32(k * 6)}})
				at += k
				left -= k
			}
		}
		return spots
	}
	// The cells go in the order the chunk draws them, not the job's
	// (nearest first), so that their runs touch.
	order := make([]int, 0, len(meshes))
	fittings := func(m *detail.CellMesh) bool { return m.Parts == detail.PartFittings }
	for _, c := range detail.CellsOf(chunk) {
		for i, m := range meshes {
			if m.Cell == c && !fittings(m) {
				order = append(order, i)
			}
		}
	}
	left = total(func(m *detail.CellMesh) int { return len(m.Shell) + m.SheetQuads() })
	for _, i := range order {
		m := meshes[i]
		j.cells[i].shell = add(m, m.ShellArrays)
		m.ShellArrays = nil
	}
	for _, i := range order {
		m := meshes[i]
		for s := range m.SheetArrays {
			j.cells[i].sheets[s] = add(m, m.SheetArrays[s])
			m.SheetArrays[s] = nil
		}
	}
	left, open = total(func(m *detail.CellMesh) int {
		if fittings(m) {
			return 0
		}
		return len(m.Pieces)
	}), -1
	for _, i := range order {
		m := meshes[i]
		j.cells[i].pieces = add(m, m.PieceArrays)
		m.PieceArrays = nil
	}
	for i, m := range meshes {
		if !fittings(m) {
			continue
		}
		for k := range m.PieceArrays {
			j.cells[i].fits = append(j.cells[i].fits, len(j.arrays))
			j.arrays = append(j.arrays, m.PieceArrays[k])
		}
		m.PieceArrays = nil
	}
	return j
}

// hold gives a cell its runs in meshes that are on the card now.
func hold(sent []*detailMesh, spots []detailSpot) []detailRun {
	if len(spots) == 0 {
		return nil
	}
	out := make([]detailRun, len(spots))
	for i, s := range spots {
		out[i] = detailRun{sent[s.array], s.run}
		sent[s.array].users++
	}
	return out
}

// letGo gives up a cell's runs. A mesh nobody has a run in any more
// leaves the card.
func (v *detailView) letGo(runs []detailRun) {
	for _, r := range runs {
		if r.mesh.users--; r.mesh.users == 0 {
			v.card.free(&r.mesh.gpu)
		}
	}
}

// note puts runs on the lists of what this frame draws.
func (v *detailView) note(runs []detailRun) {
	for _, r := range runs {
		if len(r.mesh.runs) == 0 {
			v.nowMeshes = append(v.nowMeshes, r.mesh)
		}
		r.mesh.runs = addRun(r.mesh.runs, r.run)
	}
}

// noteCells notes what the cells shown this frame draw, and counts it:
// the shells and the pieces first, so that the runs of cells side by side
// touch, and then the sheets that are needed.
func (v *detailView) noteCells() {
	st := &v.stats
	for _, dc := range v.now {
		v.note(dc.shell)
		v.note(dc.pieces)
		st.cells++
		st.quads += dc.shellQuads + dc.pieceQuads
	}
	for _, dc := range v.now {
		for side := range dc.sheets {
			if len(dc.sheets[side]) == 0 || v.joins(dc, side) {
				continue
			}
			v.note(dc.sheets[side])
			st.quads += dc.sheetQuads[side]
		}
	}
	for _, m := range v.nowMeshes {
		st.calls += len(m.runs)
	}
	st.meshes = len(v.nowMeshes)
}

// noted empties the lists of what this frame drew.
func (v *detailView) noted() {
	for i, m := range v.nowMeshes {
		m.runs = m.runs[:0]
		v.nowMeshes[i] = nil
	}
	v.now, v.nowMeshes = v.now[:0], v.nowMeshes[:0]
}
