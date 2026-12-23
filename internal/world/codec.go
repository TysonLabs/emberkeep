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
// In packedForm (form 6) the rest is
//
//	uvarint   how many bytes the rest of a runsForm chunk takes
//	deflate   those bytes, packed (compress/flate, RFC 1951)
//
// and in runsForm (form 5) it is
//
//	1 byte    the order the runs go in: orderX, orderY or orderZ
//	runs      the blocks in that order, as runs: the block as a uvarint,
//	          then how many in a row as a uvarint. The runs add up to
//	          exactly ChunkSize³ blocks.
//	uvarint   how many blocks have a Part: lost pieces, or several types
//	parts     for each, in the order of the blocks: its place among the
//	          blocks as two bytes, low byte first, then its Part (appendPart)
//	uvarint   how many blocks have fittings
//	fittings  for each, in the order of the blocks: its place as two bytes,
//	          then its fittings (appendFittings)
//
// A Part is
//
//	1 byte    how many types it holds, 1 to MaxKinds, and partFull when
//	          every small cube is there
//	bits      the small cubes that are there, Parts³/8 bytes; left out
//	          when every one is
//	kinds     for more than one type: every type but the block's own, going
//	          up, each a uvarint; then for each small cube its place among
//	          the types (0 is the block's own), in 1, 2 or 4 bits, the
//	          fewest that hold them all, the lowest bits of a byte first; 0
//	          for a cube that is not there
//
// and a block's fittings are how many there are (1 byte), then for each, in
// order, where it is and how it is turned (Fitting.place) as two bytes and
// its ID as a uvarint.
//
// The same world is always the same bytes, and only those bytes are read:
// a type nothing uses, a block whose own type is not its most common and a
// list out of order are refused.

// runsForm, packedForm and chunkForm are versions of the form a chunk is
// written in. packedForm is runsForm packed with deflate, for the wire: a
// chunk of walls, roofs and courts repeats itself, and packed it takes
// about a third of the bytes (#429). AppendChunk writes it when it is
// shorter, and runsForm when it is not (a chunk that is all one block).
// Saves are gzipped whole, so they keep runsForm (AppendRuns). Each chunk is
// written in whichever order takes the fewest runs (#423). Forms 1 to 4 were
// before blocks of several types and fittings (#459). They are not read: no
// saved world from before is (server.ErrOldWorld).
const (
	runsForm   = 5
	packedForm = 6
	chunkForm  = packedForm // the newest form, the highest read
	cellForm   = 1          // the version of AppendCell's form
)

// partFull is the bit of a Part's first byte that says every small cube
// is there.
const partFull = 0x80

// packMin is the shortest runsForm chunk that is packed: a shorter one
// gains too little to be worth the time.
const packMin = 64

// The most bytes a Part and a chunk can take. A packed chunk that says it
// unpacks to more than maxRuns is refused before it is unpacked.
const (
	maxPart = 1 + partBytes + (MaxKinds-1)*3 + AllPieces/2
	maxRuns = 1 + chunkBlocks*4 + 2*binary.MaxVarintLen64 + chunkBlocks*(2+maxPart) + 8*MaxFittingsCell*(3+4)
	// MaxChunkBytes is the most bytes AppendChunk or AppendRuns can give:
	// every block of MaxKinds types, and every place for a fitting taken.
	MaxChunkBytes = 1 + maxRuns
)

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

// StoredChunks lists the chunks that hold blocks or fittings, as chunk coordinates, in
// a fixed order: by height, then by Z, then by X.
func (w *World) StoredChunks() [][3]int {
	var out [][3]int
	for i, c := range w.chunks {
		if c != nil || len(w.fittings[int32(i)]) > 0 {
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

// AppendRuns writes the chunk as AppendChunk does, but always in runsForm,
// unpacked: for a save, which is packed whole.
func (w *World) AppendRuns(dst []byte, cx, cy, cz int) []byte {
	dst = append(dst, runsForm)
	i, in := chunkAt(cx, cy, cz)
	if !in {
		dst = append(dst, orderX)
		dst = binary.AppendUvarint(dst, uint64(Air))
		dst = binary.AppendUvarint(dst, chunkBlocks)
		return append(dst, 0, 0)
	}
	c := w.chunks[i]
	if c == nil {
		c = new(Chunk) // all Air
	}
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

// appendParts writes the Parts and the fittings of the chunk's blocks, as
// AppendChunk does after the runs.
func (w *World) appendParts(dst []byte, i, cx, cy, cz int) []byte {
	parted := w.partsIn(i, cx, cy, cz)
	dst = binary.AppendUvarint(dst, uint64(len(parted)))
	for _, at := range parted {
		x, y, z := at%ChunkSize, at/(ChunkSize*ChunkSize), at/ChunkSize%ChunkSize
		p := w.parts[[3]int32{int32(cx*ChunkSize + x), int32(cy*ChunkSize + y), int32(cz*ChunkSize + z)}]
		dst = append(dst, byte(at), byte(at>>8))
		dst = appendPart(dst, p)
	}
	m := w.fittings[int32(i)]
	dst = binary.AppendUvarint(dst, uint64(len(m)))
	for _, at := range homes(m) {
		dst = append(dst, byte(at), byte(at>>8))
		dst = appendFittings(dst, m[at])
	}
	return dst
}

// kindBits is how many bits a cube's place among n types is written in.
func kindBits(n int) int {
	switch {
	case n <= 2:
		return 1
	case n <= 4:
		return 2
	}
	return 4
}

// appendPart writes a Part (see the form at the top).
func appendPart(dst []byte, p *Part) []byte {
	n, full := 1, p.Full()
	if p.mix != nil {
		n = p.mix.n
	}
	tag := byte(n)
	if full {
		tag |= partFull
	}
	dst = append(dst, tag)
	if !full {
		dst = append(dst, p.bits[:]...)
	}
	if n == 1 {
		return dst
	}
	for _, b := range p.mix.kinds[1:n] {
		dst = binary.AppendUvarint(dst, uint64(b))
	}
	wide := kindBits(n)
	if wide == 4 {
		return append(dst, p.mix.at[:]...)
	}
	var v byte
	for i := range AllPieces {
		v |= byte(p.mix.index(i)) << (i * wide % 8)
		if (i+1)*wide%8 == 0 {
			dst, v = append(dst, v), 0
		}
	}
	return dst
}

// readPart reads the Part of a block of type main from the start of data,
// and gives what is after it. It takes only what appendPart writes.
func readPart(data []byte, main BlockID) (*Part, []byte, error) {
	short := func() (*Part, []byte, error) { return nil, nil, badChunk("a block's small cubes end early") }
	if len(data) < 1 {
		return short()
	}
	n, full := int(data[0]&^partFull), data[0]&partFull != 0
	data = data[1:]
	if n < 1 || n > MaxKinds {
		return nil, nil, badChunk("a block holds %d types", n)
	}
	if !main.Opaque() {
		return nil, nil, badChunk("a block that cannot lose pieces has lost some")
	}
	p := wholePart()
	if !full {
		if len(data) < partBytes {
			return short()
		}
		p.left = 0
		copy(p.bits[:], data)
		for _, b := range p.bits {
			p.left += bits.OnesCount8(b)
		}
		data = data[partBytes:]
	}
	// A block with none of its pieces is air, and one of a single type with
	// all of them has no Part; one with all of them says so.
	if p.left == 0 || p.left == AllPieces && (!full || n == 1) {
		return nil, nil, badChunk("a block has lost none of its pieces, or all of them")
	}
	if n == 1 {
		return p, data, nil
	}
	m := &mix{n: n}
	m.kinds[0] = main
	for i := 1; i < n; i++ {
		id, size := binary.Uvarint(data)
		if size <= 0 || id > uint64(^BlockID(0)) {
			return short()
		}
		b := BlockID(id)
		if !b.Known() || !b.Opaque() || b == main || i > 1 && b <= m.kinds[i-1] {
			return nil, nil, badChunk("a block's types are wrong or out of order")
		}
		m.kinds[i], data = b, data[size:]
	}
	wide := kindBits(n)
	if len(data) < AllPieces*wide/8 {
		return short()
	}
	var count [MaxKinds]int
	for i := range AllPieces {
		k := int(data[i*wide/8]>>(i*wide%8)) & (1<<wide - 1)
		if k >= n || k > 0 && p.bits[i/8]&(1<<(i%8)) == 0 {
			return nil, nil, badChunk("a small cube is of no type, or is not there")
		}
		if p.bits[i/8]&(1<<(i%8)) != 0 {
			count[k]++
		}
		m.at[i/2] |= uint8(k) << (i % 2 * 4)
	}
	for k := range n {
		if count[k] == 0 || count[k] > count[0] || k > 0 && count[k] == count[0] && m.kinds[k] < main {
			return nil, nil, badChunk("a block's own type is not the one it has most of, or a type is not used")
		}
	}
	p.mix = m
	return p, data[AllPieces*wide/8:], nil
}

// appendFittings writes the fittings of one block (see the form at the
// top).
func appendFittings(dst []byte, list []Fitting) []byte {
	dst = append(dst, byte(len(list)))
	for _, f := range list {
		v := f.place()
		dst = append(dst, byte(v), byte(v>>8))
		dst = binary.AppendUvarint(dst, uint64(f.ID))
	}
	return dst
}

// readFittings reads what appendFittings wrote for at least one fitting,
// and gives what is after it.
func readFittings(data []byte) ([]Fitting, []byte, error) {
	if len(data) < 1 || data[0] == 0 || data[0] > MaxFittings {
		return nil, nil, badChunk("a block has a wrong number of fittings")
	}
	out := make([]Fitting, data[0])
	data = data[1:]
	for i := range out {
		if len(data) < 3 {
			return nil, nil, badChunk("a block's fittings end early")
		}
		v := uint16(data[0]) | uint16(data[1])<<8
		id, size := binary.Uvarint(data[2:])
		if size <= 0 || id >= uint64(FittingEnd) || v>>15 != 0 {
			return nil, nil, badChunk("a fitting is not one")
		}
		out[i] = placedFitting(FittingID(id), v)
		if !out[i].OK() || i > 0 && compareFittings(out[i-1], out[i]) >= 0 {
			return nil, nil, badChunk("a fitting is not one, or is out of order")
		}
		data = data[2+size:]
	}
	return out, data, nil
}

// AppendCell writes one block at (x, y, z) onto the end of dst, with its
// small cubes and its fittings: for an edit too small to send a chunk, and
// for undo. A place outside the world is written as air. The form is a
// byte (cellForm), the block as a uvarint, how many Parts (0 or 1, a byte)
// and the Part, and its fittings (0, or as in a chunk).
func (w *World) AppendCell(dst []byte, x, y, z int) []byte {
	dst = append(dst, cellForm)
	dst = binary.AppendUvarint(dst, uint64(w.At(x, y, z)))
	if p := w.PartAt(x, y, z); p != nil {
		dst = appendPart(append(dst, 1), p)
	} else {
		dst = append(dst, 0)
	}
	return appendFittings(dst, w.Fittings(x, y, z))
}

// LoadCell makes the block at (x, y, z) what AppendCell wrote. Bytes that
// are not one whole block give an error that wraps ErrChunkData, and the
// world is left as it was.
func (w *World) LoadCell(x, y, z int, data []byte) error {
	if !InWorld(x, y, z) {
		return badChunk("block (%d, %d, %d) is outside the world", x, y, z)
	}
	if len(data) < 1 || data[0] != cellForm {
		return badChunk("it is not a block in form %d", cellForm)
	}
	id, size := binary.Uvarint(data[1:])
	if size <= 0 || id > uint64(^BlockID(0)) || !BlockID(id).Known() {
		return badChunk("there is no such block")
	}
	b := BlockID(id)
	data = data[1+size:]
	if len(data) < 1 || data[0] > 1 {
		return badChunk("a block's small cubes are wrong")
	}
	var p *Part
	parted := data[0] == 1
	data = data[1:]
	if parted {
		var err error
		if p, data, err = readPart(data, b); err != nil {
			return err
		}
	}
	var list []Fitting
	if len(data) != 1 || data[0] != 0 {
		var err error
		if list, data, err = readFittings(data); err != nil {
			return err
		}
		if len(data) != 0 {
			return badChunk("there is more after the block")
		}
		if b.Opaque() && (p == nil || p.Full()) {
			return badChunk("a fitting is inside a whole block")
		}
		if w.NearFittings(x, y, z)-len(w.Fittings(x, y, z))+len(list) > MaxFittingsCell {
			return badChunk("there are too many fittings close together")
		}
	}
	w.putPart(x, y, z, b, p)
	w.setFittings(x, y, z, list)
	return nil
}

// unpack gives the runsForm bytes of a packed chunk: its length, then the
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
// AppendChunk or AppendRuns wrote. The bytes must be one whole chunk and nothing more.
// When they are wrong it returns an error that wraps ErrChunkData, and the
// world is left as it was.
func (w *World) LoadChunk(cx, cy, cz int, data []byte) error {
	i, in := chunkAt(cx, cy, cz)
	if !in {
		return badChunk("chunk (%d, %d, %d) is outside the world", cx, cy, cz)
	}
	if len(data) < 1 || data[0] < runsForm || data[0] > chunkForm {
		return badChunk("it is not in form %d to %d", runsForm, chunkForm)
	}
	packed := data[0] == packedForm
	data = data[1:]
	if packed {
		runs, err := unpack(data)
		if err != nil {
			return err
		}
		data = runs
	}
	if len(data) < 1 || data[0] >= orders {
		return badChunk("its runs are in no order")
	}
	order := int(data[0])
	data = data[1:]
	next := new(Chunk)
	air := true
	for at := 0; at < chunkBlocks; {
		if len(data) < 2 {
			return badChunk("the blocks end early, at %d of %d", at, chunkBlocks)
		}
		id, size := binary.Uvarint(data)
		if size <= 0 || id > uint64(^BlockID(0)) {
			return badChunk("a block at %d is not a number", at)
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
	if n <= 0 || count > chunkBlocks {
		return badChunk("there is a wrong number of blocks with small cubes")
	}
	data = data[n:]
	type lost struct {
		key  [3]int32
		part *Part
	}
	var parted []lost
	roomy := map[int]bool{} // blocks with a gap in them, which can hold a fitting
	last := -1
	// place reads the place of the next block of a list, which must be
	// after the one before.
	place := func() (int, error) {
		if len(data) < 2 {
			return 0, badChunk("a list of blocks ends early")
		}
		at := int(data[0]) | int(data[1])<<8
		if at <= last || at >= chunkBlocks {
			return 0, badChunk("a list of blocks is out of order")
		}
		last, data = at, data[2:]
		return at, nil
	}
	for range count {
		at, err := place()
		if err != nil {
			return err
		}
		var p *Part
		if p, data, err = readPart(data, next.get(at)); err != nil {
			return err
		}
		roomy[at] = !p.Full()
		x, y, z := at%ChunkSize, at/(ChunkSize*ChunkSize), at/ChunkSize%ChunkSize
		parted = append(parted, lost{[3]int32{int32(cx*ChunkSize + x), int32(cy*ChunkSize + y), int32(cz*ChunkSize + z)}, p})
	}
	count, n = binary.Uvarint(data)
	if n <= 0 || count > 8*MaxFittingsCell {
		return badChunk("there is a wrong number of blocks with fittings")
	}
	data, last = data[n:], -1
	fittings := fittingMap{}
	var inCell [8]int
	for range count {
		at, err := place()
		if err != nil {
			return err
		}
		var list []Fitting
		if list, data, err = readFittings(data); err != nil {
			return err
		}
		if next.get(at).Opaque() && !roomy[at] {
			return badChunk("a fitting is inside a whole block")
		}
		x, y, z := at%ChunkSize, at/(ChunkSize*ChunkSize), at/ChunkSize%ChunkSize
		k := x/FittingCell | y/FittingCell<<1 | z/FittingCell<<2
		if inCell[k] += len(list); inCell[k] > MaxFittingsCell {
			return badChunk("there are too many fittings close together")
		}
		fittings[uint16(at)] = list
	}
	if len(data) != 0 {
		return badChunk("there is more after its fittings")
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
	delete(w.fittings, int32(i))
	if len(fittings) > 0 {
		if w.fittings == nil {
			w.fittings = map[int32]fittingMap{}
		}
		w.fittings[int32(i)] = fittings
	}
	if air {
		next = nil // a chunk of Air takes no memory
	}
	w.chunks[i] = next
	return nil
}
