package detail

import (
	"context"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Inputs is what Build needs besides the world. None of it changes while
// Builds run, so they may run side by side.
type Inputs struct {
	// Set is the world's recipes. nil dresses no block: only what players
	// put up themselves is made (PartFittings).
	Set *Set
	// Pieces is the pieces a Placement may name. nil places none.
	Pieces *Library
	// Light makes the Light of one chunk; the game gives
	// mesh.NewLighter. nil lights everything as the open sky (FlatLight),
	// for tests and tools. It is called once for each BuildChunk, on that
	// job's goroutine, and what it gives is used by that goroutine only:
	// a mesh.Lighter is not safe for two.
	Light func(cx, cy, cz int) Light
	// PaletteRows is the height of the palette picture (Palette), for the
	// vertex arrays. With 0 none are made (tests and tools).
	PaletteRows int
}

// Parts names the parts of a cell's detail, which are made, kept and
// drawn apart (CellMesh).
type Parts uint8

// The parts.
const (
	// PartShell is the faces of the small cubes. Full and Fine have the
	// same shell; Coarse has its own.
	PartShell Parts = 1 << iota
	// PartPlaced is the faces of the pieces the recipes place: whole at
	// Full, at half fineness at Fine, none at Coarse.
	PartPlaced
	// PartFittings is the faces of the pieces that players put on their
	// builds (world.Fitting), at the same levels. They need no recipe and
	// no dressed block. The client keeps them apart: they stay drawn
	// while the cell's blocks change (docs/detail.md, "Players' pieces").
	PartFittings
	// PartPieces is every piece.
	PartPieces = PartPlaced | PartFittings
	PartsAll   = PartShell | PartPieces
)

// Remake says which parts of a cell differ between two levels: what to
// build, and to put in place of the same part the client holds, when a
// cell goes from one to the other. Between Full and Fine only the pieces
// differ, so the shell (most of the quads) is neither made nor sent
// again. From Plain it is both.
func Remake(from, to Level) Parts {
	var p Parts
	if from.shell() != to.shell() {
		p |= PartShell
	}
	if from.pieces() != to.pieces() {
		p |= PartPieces
	}
	return p
}

// shell gives the level of the shell a level draws: Fine for Full.
func (l Level) shell() Level {
	if l == Full {
		return Fine
	}
	return l
}

// pieces gives the level of the pieces a level draws: Plain for none.
func (l Level) pieces() Level {
	if l == Full || l == Fine {
		return l
	}
	return Plain
}

// CellMesh is what to draw for one cell at one level, or the parts of it
// that were asked for. The client keeps Shell and Pieces apart, as two
// sets of meshes: it changes one without the other (Remake), and counts
// and times them apart. Both are drawn the same way.
type CellMesh struct {
	Cell  Cell
	Level Level
	// Parts is which parts this holds. A part that is not in it was not
	// built: the client keeps the one it has.
	Parts Parts
	// Blocks is how many blocks of the cell are dressed, and Faces how
	// many of their sides can be seen (Dressed.Faces).
	Blocks, Faces int
	// Shell is the faces of the small cubes.
	Shell []Quad
	// Sheets are the faces that close a recess which runs on over the
	// cell's border, by the side of the cell they are on (an index into
	// Sides: the way to the next cell). They are part of the shell
	// (PartShell), and kept apart because the client draws a side's
	// sheets only while the next cell on that side is not drawn in
	// detail at the same fineness (SameShell): with both drawn, the
	// recess runs on and a sheet would stand across it.
	Sheets [len(Sides)][]Quad
	// Pieces is the faces of the placed pieces: at Full every voxel, at
	// Fine each piece at half fineness, at Coarse none. The players' own
	// come after the recipes'.
	Pieces []Quad
	// Fittings says which of Pieces each of the players' own is.
	Fittings []FittingQuads
	// ShellArrays and PieceArrays are Shell and Pieces as vertex arrays
	// ready for the graphics card (Vertices), made when
	// Inputs.PaletteRows is set.
	ShellArrays, PieceArrays []Arrays
	// SheetArrays are Sheets as vertex arrays, side by side.
	SheetArrays [len(Sides)][]Arrays
	// Missing is how many placements named a piece the Library does not
	// have. It is 0 in a correct build of the game.
	Missing int
}

// Quads is how many quads the mesh holds: what Policy.MaxQuads counts.
func (m *CellMesh) Quads() int { return len(m.Shell) + len(m.Pieces) + m.SheetQuads() }

// SheetQuads is how many quads the sheets of all six sides hold.
func (m *CellMesh) SheetQuads() int {
	n := 0
	for i := range m.Sheets {
		n += len(m.Sheets[i])
	}
	return n
}

// SameShell reports whether two levels draw the same shell: Full and
// Fine do. Two cells side by side that are both drawn in detail with the
// same shell need no sheets between them (CellMesh.Sheets).
func SameShell(a, b Level) bool { return a != Plain && a.shell() == b.shell() }

// Job is one cell to build in a BuildChunk: the level, and the parts of
// it that are wanted (Remake(the level the client holds, Level)).
type Job struct {
	Cell  Cell
	Level Level
	Parts Parts
}

// BuildChunk makes the detail of cells of ONE chunk, one after the other
// on the calling goroutine, with one Light for all of them. It is the
// unit of background work: one chunk, one worker, one Light. Several
// BuildChunks of different chunks may run at once; nothing they share is
// written to. The same world, Set and Library always give the same
// CellMeshes, quad for quad.
//
// It reads the world, and so does the Light, up to 72 blocks away:
// nothing may write to the world while it runs (mesh.Build's rule). To
// write, cancel ctx and wait for BuildChunk to return, which it does
// within one layer of blocks of one cell. It returns the cells it
// finished, in the order of jobs: fewer than len(jobs) if it was called
// off. A finished cell is whole and right for the world as it was; the
// cell it was in the middle of is dropped.
//
// It panics if a job's cell is not in the chunk. It never touches the
// graphics card.
func BuildChunk(ctx context.Context, w *world.World, in Inputs, chunk [3]int, jobs []Job) []*CellMesh {
	stop := func() bool { return ctx.Err() != nil }
	var light Light
	out := make([]*CellMesh, 0, len(jobs))
	for _, j := range jobs {
		if j.Cell.Chunk() != chunk {
			panic("detail: BuildChunk was given a cell of another chunk")
		}
		if stop() {
			break
		}
		m := buildCell(w, in, j, stop, func() Light {
			if light == nil {
				light = FlatLight{}
				if in.Light != nil {
					light = in.Light(chunk[0], chunk[1], chunk[2])
				}
			}
			return light
		})
		if m == nil {
			break
		}
		out = append(out, m)
	}
	return out
}

// Build makes the whole detail of one cell at one level: BuildChunk with
// one job, never called off. It is for tests and tools.
func Build(w *world.World, in Inputs, cell Cell, level Level) *CellMesh {
	return BuildChunk(context.Background(), w, in, cell.Chunk(), []Job{{Cell: cell, Level: level, Parts: PartsAll}})[0]
}

// buildCell runs the recipes over one cell (Dress) and meshes the parts
// asked for. It gives nil if stop said so on the way.
func buildCell(w *world.World, in Inputs, j Job, stop func() bool, light func() Light) *CellMesh {
	out := &CellMesh{Cell: j.Cell, Level: j.Level, Parts: j.Parts}
	if j.Level == Plain || j.Level >= levels || j.Parts == 0 {
		return out
	}
	d := &Dressed{Cell: j.Cell, stop: stop}
	if in.Set != nil && j.Parts&(PartShell|PartPlaced) != 0 {
		// The pieces need only the cell's own blocks.
		if d = dress(w, in.Set, j.Cell, j.Parts&PartShell != 0, j.Level == Coarse, stop); d == nil {
			return nil
		}
		if j.Parts&PartPlaced == 0 {
			d.Places = nil
		}
	}
	if j.Parts&PartFittings != 0 {
		d.addFittings(FittingsIn(w, j.Cell))
	}
	out.Blocks, out.Faces = d.Count, d.Faces
	if d.Count > 0 && j.Parts&PartShell != 0 {
		out.Shell, out.Sheets = meshShellParts(d, light(), j.Level)
		if d.Stopped() {
			return nil
		}
	}
	if len(d.Places) > 0 && j.Level >= Fine {
		if in.Pieces != nil {
			out.Pieces, out.Missing = meshPieces(d, in.Pieces, light(), j.Level == Fine)
			out.Fittings = d.fittingQuads(in.Pieces, j.Level == Fine)
		} else {
			out.Missing = len(d.Places)
		}
		if d.Stopped() {
			return nil
		}
	}
	if in.PaletteRows > 0 {
		out.ShellArrays, out.PieceArrays = Vertices(out.Shell, in.PaletteRows), Vertices(out.Pieces, in.PaletteRows)
		for i := range out.Sheets {
			out.SheetArrays[i] = Vertices(out.Sheets[i], in.PaletteRows)
		}
	}
	return out
}

// FlatLight lights every face as the open sky at noon does a face that
// the sun does not reach. It is for tests and tools.
type FlatLight struct{}

// At gives the same light everywhere.
func (FlatLight) At([3]float32, int) [3]uint8 { return [3]uint8{232, 0, 0} }

// lit gives the light of a quad's four corners. This first mesher takes
// one sample, at the quad's middle; the real one (MESHER) lights each
// corner.
func lit(light Light, origin [3]int, q *Quad) {
	if q.Mat.Def().Glow {
		q.Light = [4]Code{SelfLit, SelfLit, SelfLit, SelfLit}
		return
	}
	s := &Sides[q.Side]
	var size [3]int
	size[s.RightAxis], size[s.UpAxis] = int(q.W), int(q.H)
	var p [3]float32
	for a := 0; a < 3; a++ {
		p[a] = float32(origin[a]) + (float32(q.At[a])+float32(size[a])/2)/Voxels
	}
	c := Code(light.At(p, int(q.Side)))
	q.Light = [4]Code{c, c, c, c}
}
