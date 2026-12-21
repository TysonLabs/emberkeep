package world

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"sort"
	"sync"
)

// A chunk can be written as bytes, to send to a player or to save to disk,
// and read back. The bytes are checked as they are read: they may come from
// a file that was cut short, or from a program that is not this one.
//
// The form is:
//
//	1 byte    the version of the form: runsForm, or packedForm
//
// In packedForm (form 4, #429) the rest is
//
//	uvarint   how many bytes the rest of a runsForm chunk takes
//	deflate   those bytes, packed (compress/flate, RFC 1951)
//
// and in runsForm (form 3) it is
//
//	1 byte    the order the runs go in (form 3): orderX, orderY or orderZ
//	runs      the blocks in that order, as runs: the block as a uvarint,
//	          then how many in a row as a uvarint. The runs add up to
//	          exactly ChunkSize³ blocks.
//	uvarint   how many blocks have lost pieces
//	parts     for each, in the order of the blocks: its place among the
//	          blocks as two bytes, low byte first, then the pieces that are
//	          left as Parts³/8 bytes.

// runsForm, packedForm and chunkForm are versions of the form a chunk is
// written in. Form 4 (packedForm, #429) is form 3 packed with deflate, for
// the wire: a chunk of the Keep's walls, roofs and courts repeats itself,
// and packed it takes about a third of the bytes. AppendChunk writes it
// when it is shorter, and form 3 when it is not (a chunk that is all one
// block). Saves are gzipped whole, so they keep form 3 (AppendRuns). Form 3
// (#423) adds the order of the runs: each chunk is written in whichever
// order takes the fewest runs, so a wall or a tower, which changes little
// going up, costs a few runs rather than two on every row. Form 2 (#297)
// writes a block as a uvarint, for the custom blocks' IDs; form 1 wrote it
// as one byte. Forms 1 and 2 are written in orderX, and are still read,
// from saves and blueprints made before.
const (
	runsForm   = 3
	packedForm = 4
	chunkForm  = packedForm // the newest form, the highest read
)

// packMin is the shortest form 3 chunk that is packed: a shorter one
// gains too little to be worth the time.
const packMin = 64

// maxRuns is the most bytes the rest of a form 3 chunk can take: an order,
// every block a run of one (a block as a uvarint of 3 bytes and a length
// of 1), and every block with lost pieces. A packed chunk that says it
// unpacks to more is refused before it is unpacked.
const maxRuns = 1 + chunkBlocks*4 + binary.MaxVarintLen64 + chunkBlocks*(2+partBytes)

// packers and unpackers keep deflate's writers and readers to use again:
// each takes much memory to make.
var (
	packers = sync.Pool{New: func() any {
		w, _ := flate.NewWriter(nil, flate.BestSpeed)
		return w
	}}
	unpackers = sync.Pool{New: func() any { return flate.NewReader(bytes.NewReader(nil)) }}
)

// The orders a chunk's runs can go in: the innermost axis first. orderX
// is the order the blocks are stored in (along X, then Z, then up);
// orderY goes up each column first (then Z, then X); orderZ goes along Z
// first (then X, then up).
const (
	orderX = iota
	orderY
	orderZ
	orders
)

// scans gives, for each order, the place among the stored blocks of the
// k-th block in that order.
var scans = func() (t [orders][chunkBlocks]uint16) {
	const n = ChunkSize
	k := 0
	for x := range n {
		for z := range n {
			for y := range n {
				t[orderY][k] = uint16(index(x, y, z))
				k++
			}
		}
	}
	k = 0
	for y := range n {
		for x := range n {
			for z := range n {
				t[orderZ][k] = uint16(index(x, y, z))
				k++
			}
		}
	}
	for i := range chunkBlocks {
		t[orderX][i] = uint16(i)
	}
	return t
}()

// fewestRuns gives the order in which a chunk that is not all one block
// takes the fewest runs; orderX when they are as few. It counts the
// stored bytes, so all custom blocks count as one: that only makes the
// choice a little less good, never wrong.
func fewestRuns(c *Chunk) int {
	const n = ChunkSize
	b := c.blocks
	if b == nil {
		return orderX
	}
	// The changes from one block to the next in each order. In the stored
	// order they are between neighbours 1 apart; going up a column, n*n
	// apart; along Z, n apart within each layer. Then the changes where
	// orderY and orderZ wrap to their next line.
	var changes [orders]int
	changes[orderX] = differ(b[:chunkBlocks-1], b[1:])
	changes[orderY] = differ(b[:chunkBlocks-n*n], b[n*n:])
	for y := range n {
		layer := b[y*n*n : (y+1)*n*n]
		changes[orderZ] += differ(layer[:n*n-n], layer[n:])
	}
	for _, o := range [...]int{orderY, orderZ} {
		t := &scans[o]
		for k := n; k < chunkBlocks; k += n {
			if b[t[k-1]] != b[t[k]] {
				changes[o]++
			}
		}
	}
	best := orderX
	for o := range orders {
		if changes[o] < changes[best] {
			best = o
		}
	}
	return best
}

// differ counts the places where a and b, of the same length, differ,
// eight bytes at a time.
func differ(a, b []uint8) int {
	count := 0
	i := 0
	for ; i+8 <= len(a); i += 8 {
		x := binary.LittleEndian.Uint64(a[i:]) ^ binary.LittleEndian.Uint64(b[i:])
		// A bit in each byte that is not zero.
		x |= x >> 4
		x |= x >> 2
		x |= x >> 1
		count += bits.OnesCount64(x & 0x0101010101010101)
	}
	for ; i < len(a); i++ {
		if a[i] != b[i] {
			count++
		}
	}
	return count
}

const (
	chunkBlocks = ChunkSize * ChunkSize * ChunkSize
	partBytes   = Parts * Parts * Parts / 8
)

// StoredChunks lists the chunks that hold blocks, as chunk coordinates, in
// a fixed order: by height, then by Z, then by X.
func (w *World) StoredChunks() [][3]int {
	var out [][3]int
	for i, c := range w.chunks {
		if c != nil {
			out = append(out, [3]int{i % WorldChunksX, i / (WorldChunksX * WorldChunksZ), i / WorldChunksX % WorldChunksZ})
		}
	}
	return out
}

func chunkAt(cx, cy, cz int) (int, bool) {
	if cx < 0 || cx >= WorldChunksX || cy < 0 || cy >= WorldChunksY || cz < 0 || cz >= WorldChunksZ {
		return 0, false
	}
	return (cy*WorldChunksZ+cz)*WorldChunksX + cx, true
}

// partsIn lists the blocks of a chunk that have lost pieces, by their place
// among the chunk's blocks, in order.
func (w *World) partsIn(i, cx, cy, cz int) []int {
	if w.parted[i] == 0 {
		return nil
	}
	out := make([]int, 0, w.parted[i])
	for k := range w.parts {
		x, y, z := int(k[0]), int(k[1]), int(k[2])
		if x/ChunkSize == cx && y/ChunkSize == cy && z/ChunkSize == cz {
			out = append(out, index(x%ChunkSize, y%ChunkSize, z%ChunkSize))
		}
	}
	sort.Ints(out)
	return out
}

// AppendChunk writes the chunk at chunk coordinates onto the end of dst, and
// returns the longer slice. A chunk outside the world, or one that has only
// ever held Air, is written as a chunk of Air.
func (w *World) AppendChunk(dst []byte, cx, cy, cz int) []byte {
	start := len(dst)
	dst = w.AppendRuns(dst, cx, cy, cz)
	runs := dst[start+1:]
	if len(runs) < packMin {
		return dst
	}
	var packed bytes.Buffer
	packed.Grow(len(runs) / 2)
	z := packers.Get().(*flate.Writer)
	z.Reset(&packed)
	z.Write(runs)
	z.Close()
	packers.Put(z)
	var length [binary.MaxVarintLen64]byte
	k := binary.PutUvarint(length[:], uint64(len(runs)))
	if k+packed.Len() >= len(runs) {
		return dst
	}
	dst = append(dst[:start], packedForm)
	dst = append(dst, length[:k]...)
	return append(dst, packed.Bytes()...)
}

// AppendRuns writes the chunk as AppendChunk does, but always in form 3,
// unpacked: for a save, which is packed whole.
func (w *World) AppendRuns(dst []byte, cx, cy, cz int) []byte {
	dst = append(dst, runsForm)
	i, in := chunkAt(cx, cy, cz)
	if !in || w.chunks[i] == nil {
		dst = append(dst, orderX)
		dst = binary.AppendUvarint(dst, uint64(Air))
		dst = binary.AppendUvarint(dst, chunkBlocks)
		return append(dst, 0)
	}
	c := w.chunks[i]
	if b, one := c.Uniform(); one {
		dst = append(dst, orderX)
		dst = binary.AppendUvarint(dst, uint64(b))
		dst = binary.AppendUvarint(dst, chunkBlocks)
		return w.appendParts(dst, i, cx, cy, cz)
	}
	order := fewestRuns(c)
	dst = append(dst, byte(order))
	t := &scans[order]
	run, last := 1, c.get(int(t[0]))
	raw := len(c.custom) == 0 // every block is its stored byte
	for _, i := range t[1:] {
		b := BlockID(c.blocks[i])
		if !raw {
			b = c.get(int(i))
		}
		if b != last {
			dst = binary.AppendUvarint(dst, uint64(last))
			dst = binary.AppendUvarint(dst, uint64(run))
			run, last = 0, b
		}
		run++
	}
	dst = binary.AppendUvarint(dst, uint64(last))
	dst = binary.AppendUvarint(dst, uint64(run))
	return w.appendParts(dst, i, cx, cy, cz)
}

// appendParts writes the count and the pieces left of the chunk's blocks
// that have lost pieces, as AppendChunk does after the runs.
func (w *World) appendParts(dst []byte, i, cx, cy, cz int) []byte {
	parted := w.partsIn(i, cx, cy, cz)
	dst = binary.AppendUvarint(dst, uint64(len(parted)))
	for _, at := range parted {
		x, y, z := at%ChunkSize, at/(ChunkSize*ChunkSize), at/ChunkSize%ChunkSize
		p := w.parts[[3]int32{int32(cx*ChunkSize + x), int32(cy*ChunkSize + y), int32(cz*ChunkSize + z)}]
		dst = append(dst, byte(at), byte(at>>8))
		dst = append(dst, p.bits[:]...)
	}
	return dst
}

// unpack gives the form 3 bytes of a packed chunk: its length, then the
// deflate stream that must give exactly that many bytes and end with the
// chunk's bytes.
func unpack(data []byte) ([]byte, error) {
	n, k := binary.Uvarint(data)
	if k <= 0 || n < 1 || n > maxRuns {
		return nil, badChunk("its packed length is wrong")
	}
	in := bytes.NewReader(data[k:])
	z := unpackers.Get().(io.ReadCloser)
	defer unpackers.Put(z)
	if err := z.(flate.Resetter).Reset(in, nil); err != nil {
		return nil, badChunk("it does not unpack: %v", err)
	}
	// Read as the stream gives, not n at once: a short stream that says it
	// is long takes no more memory than it unpacks to. One byte more than n
	// shows a stream that is too long.
	runs, err := io.ReadAll(io.LimitReader(z, int64(n)+1))
	switch {
	case err != nil:
		return nil, badChunk("it does not unpack: %v", err)
	case uint64(len(runs)) != n:
		return nil, badChunk("it unpacks to %d bytes, not %d", len(runs), n)
	case in.Len() != 0:
		return nil, badChunk("there are bytes after its packed stream")
	}
	return runs, nil
}

// ErrChunkData is the error for bytes that are not a chunk.
var ErrChunkData = errors.New("world: not a chunk")

func badChunk(why string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrChunkData, fmt.Sprintf(why, args...))
}

// LoadChunk replaces the chunk at chunk coordinates with one that
// AppendChunk wrote. The bytes must be one whole chunk and nothing more.
// When they are wrong it returns an error that wraps ErrChunkData, and the
// world is left as it was.
func (w *World) LoadChunk(cx, cy, cz int, data []byte) error {
	i, in := chunkAt(cx, cy, cz)
	if !in {
		return badChunk("chunk (%d, %d, %d) is outside the world", cx, cy, cz)
	}
	if len(data) < 1 || data[0] < 1 || data[0] > chunkForm {
		return badChunk("it is not in form 1 to %d", chunkForm)
	}
	form := data[0]
	data = data[1:]
	if form == packedForm {
		runs, err := unpack(data)
		if err != nil {
			return err
		}
		form, data = runsForm, runs
	}
	order := orderX
	if form >= 3 {
		if len(data) < 1 || data[0] >= orders {
			return badChunk("its runs are in no order")
		}
		order = int(data[0])
		data = data[1:]
	}
	next := new(Chunk)
	air := true
	for at := 0; at < chunkBlocks; {
		if len(data) < 2 {
			return badChunk("the blocks end early, at %d of %d", at, chunkBlocks)
		}
		id, size := uint64(data[0]), 1
		if form >= 2 {
			if id, size = binary.Uvarint(data); size <= 0 || id > uint64(^BlockID(0)) {
				return badChunk("a block at %d is not a number", at)
			}
		}
		b := BlockID(id)
		run, n := binary.Uvarint(data[size:])
		if n <= 0 || run == 0 || run > uint64(chunkBlocks-at) {
			return badChunk("a run of blocks at %d has a wrong length", at)
		}
		if !b.Known() {
			return badChunk("there is no block %d", b)
		}
		data = data[size+n:]
		if at == 0 && run == chunkBlocks && b < customMarker {
			// All one block: stored as that block alone.
			next, air = uniformChunk(b), b == Air
		} else if b != Air {
			air = false
			for j := at; j < at+int(run); j++ {
				next.put(int(scans[order][j]), b)
			}
		}
		at += int(run)
	}
	count, n := binary.Uvarint(data)
	if n <= 0 || count > chunkBlocks || uint64(len(data)-n) != count*(2+partBytes) {
		return badChunk("the blocks that have lost pieces are the wrong length")
	}
	data = data[n:]
	type lost struct {
		key  [3]int32
		part *Part
	}
	parted := make([]lost, 0, count)
	last := -1
	for ; len(data) > 0; data = data[2+partBytes:] {
		at := int(data[0]) | int(data[1])<<8
		if at <= last || at >= chunkBlocks {
			return badChunk("the blocks that have lost pieces are out of order")
		}
		last = at
		if !next.get(at).Opaque() {
			return badChunk("a block that cannot lose pieces has lost some")
		}
		p := new(Part)
		copy(p.bits[:], data[2:2+partBytes])
		for _, b := range p.bits {
			p.left += bits.OnesCount8(b)
		}
		// A block with every piece, or none, is not stored as a parted one.
		if p.left == 0 || p.left == Parts*Parts*Parts {
			return badChunk("a block has lost none of its pieces, or all of them")
		}
		x, y, z := at%ChunkSize, at/(ChunkSize*ChunkSize), at/ChunkSize%ChunkSize
		parted = append(parted, lost{[3]int32{int32(cx*ChunkSize + x), int32(cy*ChunkSize + y), int32(cz*ChunkSize + z)}, p})
	}

	// The bytes are good: put the chunk in.
	if w.parted[i] > 0 {
		for k := range w.parts {
			if int(k[0])/ChunkSize == cx && int(k[1])/ChunkSize == cy && int(k[2])/ChunkSize == cz {
				delete(w.parts, k)
			}
		}
	}
	w.parted[i] = int32(len(parted))
	if len(parted) > 0 && w.parts == nil {
		w.parts = make(map[[3]int32]*Part)
	}
	for _, l := range parted {
		w.parts[l.key] = l.part
	}
	if air {
		next = nil // a chunk of Air takes no memory
	}
	w.chunks[i] = next
	return nil
}
