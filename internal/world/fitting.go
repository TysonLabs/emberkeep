package world

import (
	"cmp"
	"slices"
)

// Fittings (#459, docs/fine-building.md): 3 cm pieces that players put on
// their builds, such as a lantern, a sign, a flower box or a door leaf. A
// fitting belongs to one block, its home: the block its anchor voxel is
// in, which is mostly air. It may stick out of it. A fitting stops nobody,
// hides nothing and does not hold back water.
//
// This package keeps fittings, writes them and turns them. Which piece an
// ID is, and how big, is in package fitting, from data/fittings.

// FittingID names a kind of fitting for good: it is what is saved and
// sent. The catalogue (internal/fitting) gives each its piece.
type FittingID uint16

const (
	// LitFitting is the first ID of a fitting that gives light, as a
	// lantern block does. The IDs below it give none. Every game knows from
	// the number alone, so the light needs no table.
	LitFitting FittingID = 3000
	// FittingEnd is just past the last ID there may be.
	FittingEnd FittingID = 4000
	// litFittingReach is how far a lit fitting's light goes, in blocks: a
	// lantern's.
	litFittingReach = GlowReach
)

// Light is how far the fitting's own light reaches, in blocks, or 0.
func (id FittingID) Light() int {
	if id >= LitFitting && id < FittingEnd {
		return litFittingReach
	}
	return 0
}

// The limits of fittings. They hold a crowded corner to what a slow
// computer can draw; a plot's own limit is build.MaxPlotFittings.
const (
	// Voxels is the voxels along a block's side: a fitting's grid, 3 cm.
	Voxels = 2 * Parts
	// MaxFittings is the most fittings whose home is one block.
	MaxFittings = 8
	// MaxFittingsCell is the most in a cube of FittingCell blocks a side,
	// lined up on the world's grid: the cell detail is drawn in.
	MaxFittingsCell = 256
	FittingCell     = ChunkSize / 2
)

// Fitting is one placed fitting. The zero value is not one.
type Fitting struct {
	ID FittingID
	// At is the voxel of the home block that the piece's anchor voxel is
	// at, each 0 to Voxels-1.
	At [3]uint8
	// Turn is quarter turns clockwise seen from above: 0 faces south. The
	// piece is flipped west to east first when Mirror is set.
	Turn   uint8
	Mirror bool
	// Open is a door's: open or shut (#637). It is kept with the fitting, but
	// does not say which one it is: an open door is the same one as when
	// shut (Is), at the same place in its block's list.
	Open bool
}

// OK reports whether the fitting is one that can be kept. It does not say
// that the catalogue has its ID.
func (f Fitting) OK() bool {
	return f.ID > 0 && f.ID < FittingEnd && f.At[0] < Voxels && f.At[1] < Voxels && f.At[2] < Voxels && f.Turn < 4
}

// Is reports whether the two are the same fitting, open or shut.
func (f Fitting) Is(other Fitting) bool {
	f.Open = other.Open
	return f == other
}

// place packs where the fitting is and how it is turned: 15 bits. It says
// nothing of Open.
func (f Fitting) place() uint16 {
	v := uint16(f.At[0]) | uint16(f.At[1])<<4 | uint16(f.At[2])<<8 | uint16(f.Turn)<<12
	if f.Mirror {
		v |= 1 << 14
	}
	return v
}

func placedFitting(id FittingID, v uint16) Fitting {
	return Fitting{ID: id, At: [3]uint8{uint8(v & 15), uint8(v >> 4 & 15), uint8(v >> 8 & 15)}, Turn: uint8(v >> 12 & 3), Mirror: v>>14&1 == 1}
}

// compareFittings is the order of a block's fittings. Open has no part in it,
// so opening a door does not move it in the list.
func compareFittings(a, b Fitting) int {
	return cmp.Or(cmp.Compare(a.place(), b.place()), cmp.Compare(a.ID, b.ID))
}

// Turned gives the fitting as it is after its home block is turned a
// number of quarter turns, clockwise seen from above.
func (f Fitting) Turned(turn int) Fitting {
	for range turn & 3 {
		f.At[0], f.At[2] = Voxels-1-f.At[2], f.At[0]
		f.Turn = (f.Turn + 1) & 3
	}
	return f
}

// Mirrored gives the fitting as it is after its home block is mirrored on
// axis 0 (x) or 2 (z).
func (f Fitting) Mirrored(axis int) Fitting {
	f.At[axis] = Voxels - 1 - f.At[axis]
	f.Mirror = !f.Mirror
	f.Turn = (4 - f.Turn) & 3
	if axis == 2 {
		f.Turn = (f.Turn + 2) & 3
	}
	return f
}

// fittingMap is the fittings of one chunk by their home's place among its
// blocks, each list in the order of compareFittings. A list is never
// changed once stored.
type fittingMap map[uint16][]Fitting

// Fittings gives the fittings whose home is the block at (x, y, z), always
// in the same order. The slice must not be changed.
func (w *World) Fittings(x, y, z int) []Fitting {
	if len(w.fittings) == 0 || !InWorld(x, y, z) {
		return nil
	}
	return w.fittings[int32(chunkIndex(x, y, z))][uint16(blockIndex(x, y, z))]
}

// AddFitting puts a fitting in its home block. It reports false, and
// changes nothing, outside the world, for a fitting that is not OK, for
// one that is there already, open or shut, where the home block hides what is in it
// (Covers), and past MaxFittings or MaxFittingsCell.
func (w *World) AddFitting(x, y, z int, f Fitting) bool {
	if !InWorld(x, y, z) || !f.OK() || w.Covers(x, y, z) {
		return false
	}
	old := w.Fittings(x, y, z)
	at, there := slices.BinarySearchFunc(old, f, compareFittings)
	if there || len(old) >= MaxFittings || w.NearFittings(x, y, z) >= MaxFittingsCell {
		return false
	}
	w.setFittings(x, y, z, slices.Insert(slices.Clone(old), at, f))
	return true
}

// NearFittings counts the fittings in the FittingCell that holds the block
// at (x, y, z), of which there may be MaxFittingsCell.
func (w *World) NearFittings(x, y, z int) int {
	const c = FittingCell
	lo := [3]int{floorTo(x, c), floorTo(y, c), floorTo(z, c)}
	return w.CountFittings(lo, [3]int{lo[0] + c, lo[1] + c, lo[2] + c})
}

// floorTo gives the multiple of n at or below v, for v from 0.
func floorTo(v, n int) int { return v / n * n }

// TakeFitting takes a fitting out of its home block. It reports false when
// that very fitting is not there, open or shut.
func (w *World) TakeFitting(x, y, z int, f Fitting) bool {
	old := w.Fittings(x, y, z)
	at, there := slices.BinarySearchFunc(old, f, compareFittings)
	if !there {
		return false
	}
	w.setFittings(x, y, z, slices.Delete(slices.Clone(old), at, at+1))
	return true
}

// setFittings stores a block's fittings, in order; none for an empty list.
func (w *World) setFittings(x, y, z int, list []Fitting) {
	c, i := int32(chunkIndex(x, y, z)), uint16(blockIndex(x, y, z))
	if ch := w.chunks[c]; ch != nil {
		ch.touch()
	}
	if len(list) == 0 {
		if m := w.fittings[c]; m != nil {
			if delete(m, i); len(m) == 0 {
				delete(w.fittings, c)
			}
		}
		return
	}
	if w.fittings == nil {
		w.fittings = map[int32]fittingMap{}
	}
	if w.fittings[c] == nil {
		w.fittings[c] = fittingMap{}
	}
	w.fittings[c][i] = list
}

// ClearFittings takes every fitting out of a block, and reports whether
// there was one.
func (w *World) ClearFittings(x, y, z int) bool {
	had := len(w.Fittings(x, y, z)) > 0
	if had {
		w.setFittings(x, y, z, nil)
	}
	return had
}

func (w *World) dropFittings(x, y, z int) {
	if len(w.fittings) > 0 {
		w.setFittings(x, y, z, nil)
	}
}

// EachFitting calls visit for every fitting whose home is in the box from
// lo up to, not including, hi, always in the same order: by chunk, then by
// block (up, then z, then x), then by its place. visit must not change the
// world.
func (w *World) EachFitting(lo, hi [3]int, visit func(x, y, z int, f Fitting)) {
	w.fittingChunks(lo, hi, func(o, lo, hi [3]int, m fittingMap) {
		for _, i := range homes(m) {
			if at, in := homeIn(o, i, lo, hi); in {
				for _, f := range m[i] {
					visit(at[0], at[1], at[2], f)
				}
			}
		}
	})
}

// homeIn gives the block that is number i of the chunk whose first block
// is o, and whether it is in the box.
func homeIn(o [3]int, i uint16, lo, hi [3]int) (at [3]int, in bool) {
	const n = ChunkSize
	at = [3]int{o[0] + int(i)%n, o[1] + int(i)/(n*n), o[2] + int(i)/n%n}
	return at, at[0] >= lo[0] && at[0] < hi[0] && at[1] >= lo[1] && at[1] < hi[1] && at[2] >= lo[2] && at[2] < hi[2]
}

// fittingChunks calls visit for each chunk that the box touches and that
// has fittings, in order, with its first block and the box cut to the
// world.
func (w *World) fittingChunks(lo, hi [3]int, visit func(o, lo, hi [3]int, m fittingMap)) {
	if len(w.fittings) == 0 {
		return
	}
	for a, n := range [3]int{WorldSizeX, WorldSizeY, WorldSizeZ} {
		if lo[a], hi[a] = max(lo[a], 0), min(hi[a], n); lo[a] >= hi[a] {
			return
		}
	}
	const n = ChunkSize
	for cy := lo[1] / n; cy <= (hi[1]-1)/n; cy++ {
		for cz := lo[2] / n; cz <= (hi[2]-1)/n; cz++ {
			for cx := lo[0] / n; cx <= (hi[0]-1)/n; cx++ {
				if m := w.fittings[int32((cy*WorldChunksZ+cz)*WorldChunksX+cx)]; m != nil {
					visit([3]int{cx * n, cy * n, cz * n}, lo, hi, m)
				}
			}
		}
	}
}

// homes lists the blocks of a chunk that have fittings, or Parts, in order.
func homes[M ~map[uint16]V, V any](m M) []uint16 {
	out := make([]uint16, 0, len(m))
	for i := range m {
		out = append(out, i)
	}
	slices.Sort(out)
	return out
}

// CountFittings gives how many fittings have their home in the box from lo
// up to, not including, hi.
func (w *World) CountFittings(lo, hi [3]int) int {
	n := 0
	w.fittingChunks(lo, hi, func(o, lo, hi [3]int, m fittingMap) {
		for i, list := range m {
			if _, in := homeIn(o, i, lo, hi); in {
				n += len(list)
			}
		}
	})
	return n
}

// LightAt is how far the light of what is in the block at (x, y, z)
// reaches, in blocks: the block's own (BlockID.Light) or its brightest
// fitting's.
func (w *World) LightAt(x, y, z int) int {
	n := w.At(x, y, z).Light()
	for _, f := range w.Fittings(x, y, z) {
		n = max(n, f.ID.Light())
	}
	return n
}

// Glowing is how many of a chunk's blocks give light, a block with a lit
// fitting too (Chunk.Glowing knows only the blocks). A chunk with one of
// each in one block may count it twice: only 0 has a meaning.
func (w *World) Glowing(cx, cy, cz int) int {
	i, in := chunkAt(cx, cy, cz)
	if !in {
		return 0
	}
	n := 0
	if c := w.chunks[i]; c != nil {
		n = c.Glowing()
	}
	for _, list := range w.fittings[int32(i)] {
		for _, f := range list {
			if f.ID.Light() > 0 {
				n++
				break
			}
		}
	}
	return n
}
