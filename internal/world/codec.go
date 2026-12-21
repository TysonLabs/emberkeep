package world

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"sort"
)

// A chunk can be written as bytes, to send to a player or to save to disk,
// and read back. The bytes are checked as they are read: they may come from
// a file that was cut short, or from a program that is not this one.
//
// The form is:
//
//	1 byte    the version of the form, chunkForm
//	runs      the blocks in the order they are stored, as runs: the block
//	          as a uvarint, then how many in a row as a uvarint. The runs
//	          add up to exactly ChunkSize³ blocks.
//	uvarint   how many blocks have lost pieces
//	parts     for each, in the order of the blocks: its place among the
//	          blocks as two bytes, low byte first, then the pieces that are
//	          left as Parts³/8 bytes.

// chunkForm is the version of the form a chunk is written in. Form 2
// (#297) writes a block as a uvarint, for the custom blocks' IDs; form 1
// wrote it as one byte, and is still read, from saves and blueprints made
// before.
const chunkForm = 2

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
	dst = append(dst, chunkForm)
	i, in := chunkAt(cx, cy, cz)
	if !in || w.chunks[i] == nil {
		dst = binary.AppendUvarint(dst, uint64(Air))
		dst = binary.AppendUvarint(dst, chunkBlocks)
		return append(dst, 0)
	}
	c := w.chunks[i]
	if b, one := c.Uniform(); one {
		dst = binary.AppendUvarint(dst, uint64(b))
		dst = binary.AppendUvarint(dst, chunkBlocks)
		return w.appendParts(dst, i, cx, cy, cz)
	}
	for at := 0; at < chunkBlocks; {
		run, b := 1, c.get(at)
		for at+run < chunkBlocks && c.get(at+run) == b {
			run++
		}
		dst = binary.AppendUvarint(dst, uint64(b))
		dst = binary.AppendUvarint(dst, uint64(run))
		at += run
	}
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
				next.put(j, b)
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
