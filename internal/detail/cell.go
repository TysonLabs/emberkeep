package detail

import (
	"math"
	"sort"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// CellSize is the side of a cell, in blocks: the unit detail is made,
// drawn, levelled and freed in. A chunk is 2 x 2 x 2 cells.
const CellSize = 16

// Cell names a cell by its place in the grid of cells: its lowest block
// is at Cell times CellSize.
type Cell [3]int

// CellOf gives the cell of a block.
func CellOf(x, y, z int) Cell {
	return Cell{floorDiv(x, CellSize), floorDiv(y, CellSize), floorDiv(z, CellSize)}
}

// Origin is the cell's lowest block.
func (c Cell) Origin() [3]int { return [3]int{c[0] * CellSize, c[1] * CellSize, c[2] * CellSize} }

// Chunk gives the chunk the cell is in.
func (c Cell) Chunk() [3]int {
	const n = world.ChunkSize / CellSize
	return [3]int{floorDiv(c[0], n), floorDiv(c[1], n), floorDiv(c[2], n)}
}

// CellsOf lists the cells of a chunk.
func CellsOf(chunk [3]int) [8]Cell {
	const n = world.ChunkSize / CellSize
	var out [8]Cell
	for i := range out {
		out[i] = Cell{chunk[0]*n + i&1, chunk[1]*n + i>>1&1, chunk[2]*n + i>>2&1}
	}
	return out
}

// Distance gives how far the nearest point of the cell is from eye, in
// blocks: 0 inside it. Policy.LevelAt takes it.
func (c Cell) Distance(eye [3]float64) float64 {
	var sum float64
	for a := 0; a < 3; a++ {
		lo := float64(c[a] * CellSize)
		d := math.Max(math.Max(lo-eye[a], eye[a]-(lo+CellSize)), 0)
		sum += d * d
	}
	return math.Sqrt(sum)
}

// inCell reports whether (x, y, z), from a cell's lowest block, is one of
// the cell's own blocks and not of its rim.
func inCell(x, y, z int) bool {
	return x >= 0 && x < CellSize && y >= 0 && y < CellSize && z >= 0 && z < CellSize
}

// CellsNear lists the cells whose detail may change when the blocks at
// changed do: every cell with a block within EditReach of one of them, on
// all three axes, diagonals too. That is more than the chunks an edit
// meshes again (build.ChunksOf): a cell reads its rim, and a rim block's
// recipe reads one block further, so a block two from a border changes
// the cell on the other side. The client forgets exactly these cells
// (docs/detail.md, "Edits"). They come sorted, each once.
func CellsNear(changed [][3]int) []Cell {
	seen := map[Cell]bool{}
	var out []Cell
	for _, b := range changed {
		lo, hi := CellOf(b[0]-EditReach, b[1]-EditReach, b[2]-EditReach), CellOf(b[0]+EditReach, b[1]+EditReach, b[2]+EditReach)
		for y := lo[1]; y <= hi[1]; y++ {
			for z := lo[2]; z <= hi[2]; z++ {
				for x := lo[0]; x <= hi[0]; x++ {
					if c := (Cell{x, y, z}); !seen[c] {
						seen[c] = true
						out = append(out, c)
					}
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		if a[2] != b[2] {
			return a[2] < b[2]
		}
		return a[0] < b[0]
	})
	return out
}

// dressedSide is a cell and the one block round it.
const dressedSide = CellSize + 2

// Dressed is what the recipes made of one cell: the Block of each dressed
// block of the cell and of the one block round it (the rim, which the
// mesher needs to know what a face meets), what the blocks there are made
// of, and the pieces placed in the cell.
type Dressed struct {
	Cell Cell
	// Count is how many blocks of the cell itself are dressed. With 0
	// there is nothing to draw.
	Count int
	// Faces is how many sides of the cell's dressed blocks can be seen
	// (the block on that side hides nothing): what the chunk mesher
	// draws for them, before joining. The face budgets are counted in
	// quads for each (ShellBudget).
	Faces int
	// Places are the pieces placed by the cell's own blocks, in the
	// order the blocks are gone through: y, then z, then x. After them
	// come those that players put in the cell (FittingsIn).
	Places []Placement
	// fittings are the players' own: the last of Places.
	fittings []Fitted

	blocks [dressedSide * dressedSide * dressedSide]*Block
	// base is the base material of a block there that is opaque, dressed
	// or not, or Empty. holed says such a block has lost pieces: faces
	// towards it show.
	base  [dressedSide * dressedSide * dressedSide]Material
	holed [dressedSide * dressedSide * dressedSide]bool
	// stop reports that the build was called off (BuildChunk's context).
	stop func() bool
}

// Stopped reports whether the build this is part of was called off. A
// mesher asks it once for each layer of blocks it goes through, and
// returns at once (anything) when it is true: nothing of the cell is
// kept. That is how long the game waits before it writes to the world.
func (d *Dressed) Stopped() bool { return d.stop != nil && d.stop() }

// index is where the block (x, y, z) is kept: each is -1 to CellSize,
// from the cell's lowest block.
func dressedIndex(x, y, z int) int {
	return ((y+1)*dressedSide+z+1)*dressedSide + x + 1
}

// Block gives the dressed block at (x, y, z) from the cell's lowest
// block, each -1 to CellSize, or nil for one drawn as today.
func (d *Dressed) Block(x, y, z int) *Block { return d.blocks[dressedIndex(x, y, z)] }

// Backing gives what shows of the block at (x, y, z) (as Block) through a
// gap in a dressed block of the cell beside it: its base material, or
// Empty for a block that hides nothing, or for a dressed block of the
// cell itself (which draws its own faces). holed says it has lost pieces,
// so the faces of a dressed block towards it show too.
//
// A dressed block of the RIM gives a material: the cell draws its face
// through the gap, because the rim block's own cell may not be drawn in
// detail (docs/detail.md, "Every cell is closed by itself"). The mesher
// takes the material of the rim block's cube where it has one
// (Dressed.Block), and this base material where that cube is Empty.
func (d *Dressed) Backing(x, y, z int) (m Material, holed bool) {
	i := dressedIndex(x, y, z)
	if d.blocks[i] != nil && inCell(x, y, z) {
		return Empty, false
	}
	return d.base[i], d.holed[i]
}

// Dress runs the recipes over one cell, and adds the players' own pieces.
// It only reads the world. A cell whose chunk holds nothing comes back with
// Count 0 at once.
func Dress(w *world.World, s *Set, cell Cell) *Dressed {
	return DressAt(w, s, cell, Full)
}

// DressAt is Dress for a level: at Coarse the blocks of a recipe that is
// PlainWhenCoarse are not dressed. They count as the whole plain blocks
// the client draws for them there.
func DressAt(w *world.World, s *Set, cell Cell, level Level) *Dressed {
	d := dress(w, s, cell, true, level == Coarse, nil)
	d.addFittings(FittingsIn(w, cell))
	return d
}

// dress is Dress without the players' pieces. Without rim only the cell's own blocks are dressed,
// which is enough for its pieces. stop, if not nil, is asked for each
// layer of blocks, and a true answer gives nil. coarse leaves the blocks
// of a recipe that is PlainWhenCoarse as plain blocks.
func dress(w *world.World, s *Set, cell Cell, rim, coarse bool, stop func() bool) *Dressed {
	d := &Dressed{Cell: cell, stop: stop}
	ch := cell.Chunk()
	if s == nil || w.Chunk(ch[0], ch[1], ch[2]) == nil {
		return d
	}
	o := cell.Origin()
	lo, hi := -1, CellSize
	if !rim {
		lo, hi = 0, CellSize-1
	}
	for y := lo; y <= hi; y++ {
		if d.Stopped() {
			return nil
		}
		for z := lo; z <= hi; z++ {
			for x := lo; x <= hi; x++ {
				wx, wy, wz := o[0]+x, o[1]+y, o[2]+z
				i := dressedIndex(x, y, z)
				r, c := s.For(w, wx, wy, wz)
				if r != nil && coarse && plainWhenCoarse(r) {
					r = nil
				}
				if r == nil {
					if !world.InWorld(wx, wy, wz) {
						continue
					}
					if b := w.At(wx, wy, wz); b.Opaque() && b.Shape() == nil {
						d.base[i], d.holed[i] = BaseOf(b), w.PartAt(wx, wy, wz) != nil
					}
					continue
				}
				b := &Block{at: [3]int{wx, wy, wz}}
				r.Dress(c, b)
				d.blocks[i] = b
				d.base[i] = BaseOf(c.Block)
				if inCell(x, y, z) {
					d.Count++
					d.Places = append(d.Places, b.places...)
					for k := range Sides {
						n := &Sides[k].Normal
						if !covers(w, wx+n[0], wy+n[1], wz+n[2]) {
							d.Faces++
						}
					}
				}
			}
		}
	}
	return d
}
