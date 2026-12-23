package detail

import (
	"math"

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

// dressedSide is a cell and the one block round it.
const dressedSide = CellSize + 2

// Dressed is what the recipes made of one cell: the Block of each dressed
// block of the cell and of the one block round it (the rim, which the
// mesher needs to know what a face meets), what the blocks without detail
// there are made of, and the pieces placed in the cell.
type Dressed struct {
	Cell Cell
	// Count is how many blocks of the cell itself are dressed. With 0
	// there is nothing to draw.
	Count int
	// Places are the pieces placed by the cell's own blocks, in the
	// order the blocks are gone through: y, then z, then x.
	Places []Placement

	blocks [dressedSide * dressedSide * dressedSide]*Block
	// base is the base material of a block there that is opaque and not
	// dressed, or Empty. holed says such a block has lost pieces: faces
	// towards it show.
	base  [dressedSide * dressedSide * dressedSide]Material
	holed [dressedSide * dressedSide * dressedSide]bool
}

// index is where the block (x, y, z) is kept: each is -1 to CellSize,
// from the cell's lowest block.
func dressedIndex(x, y, z int) int {
	return ((y+1)*dressedSide+z+1)*dressedSide + x + 1
}

// Block gives the dressed block at (x, y, z) from the cell's lowest
// block, each -1 to CellSize, or nil for one drawn as today.
func (d *Dressed) Block(x, y, z int) *Block { return d.blocks[dressedIndex(x, y, z)] }

// Backing gives what shows of the block at (x, y, z) (as Block) through a
// gap in a dressed block beside it: its base material, or Empty for a
// block that is dressed or hides nothing. holed says it has lost pieces,
// so the faces of a dressed block towards it show too.
func (d *Dressed) Backing(x, y, z int) (m Material, holed bool) {
	i := dressedIndex(x, y, z)
	return d.base[i], d.holed[i]
}

// Dress runs the recipes over one cell. It only reads the world. A cell
// whose chunk holds nothing comes back with Count 0 at once.
func Dress(w *world.World, s *Set, cell Cell) *Dressed {
	d := &Dressed{Cell: cell}
	ch := cell.Chunk()
	if s == nil || w.Chunk(ch[0], ch[1], ch[2]) == nil {
		return d
	}
	o := cell.Origin()
	for y := -1; y <= CellSize; y++ {
		for z := -1; z <= CellSize; z++ {
			for x := -1; x <= CellSize; x++ {
				wx, wy, wz := o[0]+x, o[1]+y, o[2]+z
				i := dressedIndex(x, y, z)
				r, c := s.For(w, wx, wy, wz)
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
				if x >= 0 && x < CellSize && y >= 0 && y < CellSize && z >= 0 && z < CellSize {
					d.Count++
					d.Places = append(d.Places, b.places...)
				}
			}
		}
	}
	return d
}
