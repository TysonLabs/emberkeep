package world

import (
	"encoding/binary"
	"maps"
	"math/bits"
	"slices"
)

// A block can lose pieces. It is then a "parted" block: a grid of small
// cubes, Parts along each side, of which some are gone. A block that has
// lost nothing stores no grid, so the world costs the same until something
// is damaged.
//
// The cubes may also be of several block types (mix.go).

// Parts is the number of small cubes along each side of a block. A small
// cube is 1/8 of a block, about 6 cm.
const Parts = 8

// Part says which small cubes of one block are still there, and of which
// types they are when they are of several. A Part in a world is never
// changed: an edit stores a new one.
type Part struct {
	bits *[partBytes]byte // the cubes that are there; wholeBits when all are
	mix  mix              // the types of the cubes, or "" when all are the block's own
	left int16            // how many are still there
}

// wholeBits is the bits of every Part that has all its cubes.
var wholeBits = func() *[partBytes]byte {
	b := new([partBytes]byte)
	for i := range b {
		b[i] = 0xFF
	}
	return b
}()

// newPart makes a Part of cubes that are there and their types ("" for one).
func newPart(cubes *[partBytes]byte, types mix) *Part {
	left := 0
	for i := 0; i < partBytes; i += 8 {
		left += bits.OnesCount64(binary.LittleEndian.Uint64(cubes[i:]))
	}
	if left == AllPieces {
		return &Part{bits: wholeBits, mix: types, left: AllPieces}
	}
	p := new(struct { // one piece of memory for both
		Part
		own [partBytes]byte
	})
	p.own = *cubes
	p.Part = Part{bits: &p.own, mix: types, left: int16(left)}
	return &p.Part
}

func partIndex(x, y, z int) (int, byte) {
	i := (y*Parts+z)*Parts + x
	return i / 8, 1 << (i % 8)
}

// Has reports whether the small cube at (x, y, z) is still there. Outside
// the block it reports false.
func (p *Part) Has(x, y, z int) bool {
	if x < 0 || x >= Parts || y < 0 || y >= Parts || z < 0 || z >= Parts {
		return false
	}
	i, bit := partIndex(x, y, z)
	return p.bits[i]&bit != 0
}

// Left returns how many small cubes are still there.
func (p *Part) Left() int { return int(p.left) }

func chunkIndex(x, y, z int) int {
	return ((y/ChunkSize)*WorldChunksZ+z/ChunkSize)*WorldChunksX + x/ChunkSize
}

// blockIndex is a block's place among its chunk's blocks.
func blockIndex(x, y, z int) int { return index(x%ChunkSize, y%ChunkSize, z%ChunkSize) }

// PartAt returns the grid of a parted block, or nil for a block that is
// whole, and for air, water and places outside the world.
func (w *World) PartAt(x, y, z int) *Part {
	if !InWorld(x, y, z) {
		return nil
	}
	c := w.chunks[chunkIndex(x, y, z)]
	if c == nil || len(c.parts) == 0 {
		return nil
	}
	return c.parts[uint16(blockIndex(x, y, z))]
}

// Covers reports whether the block at (x, y, z) hides everything behind it:
// it is opaque and has lost nothing. A block of several types that has every
// small cube covers too.
func (w *World) Covers(x, y, z int) bool {
	if !w.At(x, y, z).Opaque() {
		return false
	}
	p := w.PartAt(x, y, z)
	return p == nil || p.Full()
}

// Carve takes small cubes out of the block at (x, y, z): every one for
// which gone reports true, given its place in the block's grid. It returns
// how many it took. A block with none left becomes Air. Air, water and
// places outside the world are left alone.
func (w *World) Carve(x, y, z int, gone func(sx, sy, sz int) bool) int {
	if !w.At(x, y, z).Opaque() {
		return 0
	}
	p := w.PartAt(x, y, z)
	if p.Mixed() {
		return w.carveMixed(x, y, z, gone)
	}
	left := *wholeBits
	if p != nil {
		left = *p.bits
	}
	took := 0
	for sy := 0; sy < Parts; sy++ {
		for sz := 0; sz < Parts; sz++ {
			for sx := 0; sx < Parts; sx++ {
				i, bit := partIndex(sx, sy, sz)
				if left[i]&bit != 0 && gone(sx, sy, sz) {
					left[i] &^= bit
					took++
				}
			}
		}
	}
	if took == 0 {
		return 0
	}
	if p = newPart(&left, ""); p.left == 0 {
		w.putPart(x, y, z, Air, nil) // also forgets the grid
		return took
	}
	w.setPart(x, y, z, p)
	return took
}

// carveMixed is Carve for a block of several types: the type most of it is
// of may change, or only one may be left.
func (w *World) carveMixed(x, y, z int, gone func(sx, sy, sz int) bool) int {
	c, took := w.CubesAt(x, y, z), 0
	for sy := 0; sy < Parts; sy++ {
		for sz := 0; sz < Parts; sz++ {
			for sx := 0; sx < Parts; sx++ {
				if b := c.At(sx, sy, sz); *b != Air && gone(sx, sy, sz) {
					*b = Air
					took++
				}
			}
		}
	}
	if took > 0 {
		w.PutCubes(x, y, z, c)
	}
	return took
}

// setPart gives a block that is there another grid, or none. The block
// stays, so nobody is told (Watch).
func (w *World) setPart(x, y, z int, p *Part) {
	w.chunks[chunkIndex(x, y, z)].setPart(blockIndex(x, y, z), p)
}

// Same reports whether two worlds hold the same blocks, with the same
// small cubes and the same fittings.
func (w *World) Same(o *World) bool {
	// A chunk that was never stored to is the same as one that is all Air.
	var air Chunk
	for i, c := range w.chunks {
		d := o.chunks[i]
		if c == nil {
			c = &air
		}
		if d == nil {
			d = &air
		}
		if c != d && !c.same(d) {
			return false
		}
	}
	return maps.EqualFunc(w.fittings, o.fittings, func(a, b fittingMap) bool {
		return maps.EqualFunc(a, b, func(p, q []Fitting) bool { return slices.Equal(p, q) })
	})
}

// The top two layers of a block's small cubes, as masks: bit z*Parts+x is
// the column at (x, z) of the block's top. Carving in a combat place takes
// whole layers off the top of a block, and no more than these two (see
// internal/carve).
const (
	topLayer    = Parts - 1
	secondLayer = Parts - 2
)

// TopLayers gives which columns of the block's top two layers are gone: one
// mask for the top layer and one for the layer under it. A whole block, and
// a place that is not a block, gives 0, 0.
func (w *World) TopLayers(x, y, z int) (top, second uint64) {
	p := w.PartAt(x, y, z)
	if p == nil {
		return 0, 0
	}
	for sz := 0; sz < Parts; sz++ {
		for sx := 0; sx < Parts; sx++ {
			bit := uint64(1) << (sz*Parts + sx)
			if !p.Has(sx, topLayer, sz) {
				top |= bit
			}
			if !p.Has(sx, secondLayer, sz) {
				second |= bit
			}
		}
	}
	return top, second
}

// SetTopLayers makes the block at (x, y, z) whole but for the columns of
// its top two layers that the masks name, as TopLayers gives them. Pieces
// it had lost anywhere else are back. With both masks 0 the block is whole.
// Air, water and places outside the world are left alone. It reports
// whether the block changed.
func (w *World) SetTopLayers(x, y, z int, top, second uint64) bool {
	if !w.At(x, y, z).Opaque() {
		return false
	}
	old := w.PartAt(x, y, z)
	if top == 0 && second == 0 {
		if old == nil {
			return false
		}
		w.setPart(x, y, z, nil)
		return true
	}
	left := *wholeBits
	for sz := 0; sz < Parts; sz++ {
		for sx := 0; sx < Parts; sx++ {
			bit := uint64(1) << (sz*Parts + sx)
			for _, l := range [2]struct {
				mask uint64
				sy   int
			}{{top, topLayer}, {second, secondLayer}} {
				if l.mask&bit != 0 {
					i, b := partIndex(sx, l.sy, sz)
					left[i] &^= b
				}
			}
		}
	}
	p := newPart(&left, "")
	if old.Equal(p) {
		return false
	}
	w.setPart(x, y, z, p)
	return true
}

// Tops gives how high each column of the block's pieces reaches, in
// pieces from the block's bottom: 0 for a column with none. A column is
// at sz*Parts + sx.
func (p *Part) Tops() (tops [Parts * Parts]uint8) {
	for y := range Parts {
		for z := range Parts {
			i, _ := partIndex(0, y, z)
			for row := p.bits[i]; row != 0; row &= row - 1 {
				tops[z*Parts+bits.TrailingZeros8(row)] = uint8(y + 1)
			}
		}
	}
	return tops
}
