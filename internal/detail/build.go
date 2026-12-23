package detail

import "github.com/TysonLabs/emberkeep/internal/world"

// Inputs is what Build needs besides the world. None of it changes while
// Builds run, so they may run side by side.
type Inputs struct {
	// Set is the world's recipes. nil builds nothing.
	Set *Set
	// Pieces is the pieces a Placement may name. nil places none.
	Pieces *Library
	// Light makes the Light of one chunk; the game gives
	// mesh.NewLighter. nil lights everything as the open sky (FlatLight),
	// for tests and tools.
	Light func(cx, cy, cz int) Light
}

// CellMesh is everything to draw for one cell at one level. The client
// keeps Shell and Pieces apart so it can count and time them apart; both
// are drawn the same way.
type CellMesh struct {
	Cell  Cell
	Level Level
	// Blocks is how many blocks of the cell are dressed. With 0 the cell
	// has no detail at any level: remember that, and do not build it
	// again until one of its chunks is edited.
	Blocks int
	// Shell is the faces of the small cubes.
	Shell []Quad
	// Pieces is the faces of the placed pieces: at Full every voxel, at
	// Fine each piece at half fineness, at Coarse none.
	Pieces []Quad
	// Missing is how many placements named a piece the Library does not
	// have. It is 0 in a correct build of the game.
	Missing int
}

// Quads is how many quads the mesh holds: what Policy.MaxQuads counts.
func (m *CellMesh) Quads() int { return len(m.Shell) + len(m.Pieces) }

// Build makes the detail of one cell at one level: it runs the recipes
// (Dress) and meshes what they made. The same world, Set and Library
// always give the same CellMesh, quad for quad.
//
// Build reads the world, and so does Light: several Builds may run at
// once, as long as nothing writes to the world while they do
// (mesh.Build's rule). It is meant for a background worker; it never
// touches the graphics card.
func Build(w *world.World, in Inputs, cell Cell, level Level) *CellMesh {
	out := &CellMesh{Cell: cell, Level: level}
	if level == Plain || level >= levels || in.Set == nil {
		return out
	}
	d := Dress(w, in.Set, cell)
	out.Blocks = d.Count
	if d.Count == 0 {
		return out
	}
	var light Light = FlatLight{}
	if in.Light != nil {
		ch := cell.Chunk()
		light = in.Light(ch[0], ch[1], ch[2])
	}
	out.Shell = meshShell(d, light, level)
	if level >= Fine && in.Pieces != nil {
		out.Pieces, out.Missing = meshPieces(d, in.Pieces, light, level == Fine)
	} else if level >= Fine {
		out.Missing = len(d.Places)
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
