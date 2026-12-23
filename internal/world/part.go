package world

import (
	"maps"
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

// Part says which small cubes of one block are still there.
type Part struct {
	bits [Parts * Parts * Parts / 8]byte
	left int  // how many are still there
	mix  *mix // the types of the cubes, or nil when all are the block's own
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
func (p *Part) Left() int { return p.left }

func wholePart() *Part {
	p := &Part{left: Parts * Parts * Parts}
	for i := range p.bits {
		p.bits[i] = 0xFF
	}
	return p
}

func chunkIndex(x, y, z int) int {
	return ((y/ChunkSize)*WorldChunksZ+z/ChunkSize)*WorldChunksX + x/ChunkSize
}

// PartAt returns the grid of a parted block, or nil for a block that is
// whole, and for air, water and places outside the world.
func (w *World) PartAt(x, y, z int) *Part {
	if !InWorld(x, y, z) || w.parted[chunkIndex(x, y, z)] == 0 {
		return nil
	}
	return w.parts[[3]int32{int32(x), int32(y), int32(z)}]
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
	key := [3]int32{int32(x), int32(y), int32(z)}
	p, parted := w.parts[key]
	if p.Mixed() {
		return w.carveMixed(x, y, z, gone)
	}
	if !parted {
		p = wholePart()
	}
	took := 0
	for sy := 0; sy < Parts; sy++ {
		for sz := 0; sz < Parts; sz++ {
			for sx := 0; sx < Parts; sx++ {
				i, bit := partIndex(sx, sy, sz)
				if p.bits[i]&bit != 0 && gone(sx, sy, sz) {
					p.bits[i] &^= bit
					took++
				}
			}
		}
	}
	if took == 0 {
		return 0
	}
	p.left -= took
	if p.left == 0 {
		w.putPart(x, y, z, Air, nil) // also forgets the grid
		return took
	}
	if !parted {
		if w.parts == nil {
			w.parts = make(map[[3]int32]*Part)
		}
		w.parts[key] = p
		w.parted[chunkIndex(x, y, z)]++
	}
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

// forget drops the grid of a block, if it has one. Set calls it, so a block
// that is placed or broken is whole again.
func (w *World) forget(x, y, z int) {
	if w.parted[chunkIndex(x, y, z)] == 0 {
		return
	}
	key := [3]int32{int32(x), int32(y), int32(z)}
	if _, parted := w.parts[key]; parted {
		delete(w.parts, key)
		w.parted[chunkIndex(x, y, z)]--
	}
}

// Same reports whether two worlds hold the same blocks, with the same
// small cubes and the same fittings.
func (w *World) Same(o *World) bool {
	if len(w.parts) != len(o.parts) {
		return false
	}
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
	for k, p := range w.parts {
		if q := o.parts[k]; q == nil || !q.Equal(p) {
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
	key := [3]int32{int32(x), int32(y), int32(z)}
	old := w.parts[key]
	if top == 0 && second == 0 {
		if old == nil {
			return false
		}
		w.forget(x, y, z)
		return true
	}
	p := wholePart()
	for sz := 0; sz < Parts; sz++ {
		for sx := 0; sx < Parts; sx++ {
			bit := uint64(1) << (sz*Parts + sx)
			for _, l := range [2]struct {
				mask uint64
				sy   int
			}{{top, topLayer}, {second, secondLayer}} {
				if l.mask&bit != 0 {
					i, b := partIndex(sx, l.sy, sz)
					p.bits[i] &^= b
					p.left--
				}
			}
		}
	}
	if old.Equal(p) {
		return false
	}
	if old == nil {
		if w.parts == nil {
			w.parts = make(map[[3]int32]*Part)
		}
		w.parted[chunkIndex(x, y, z)]++
	}
	w.parts[key] = p
	return true
}
