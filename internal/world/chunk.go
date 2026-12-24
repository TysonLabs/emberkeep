package world

import (
	"maps"
	"sync/atomic"
)

// ChunkSize is the number of blocks along each side of a chunk (16 m).
const ChunkSize = 32

// Chunk is a cube of ChunkSize³ blocks. The zero value is all Air.
//
// A block is stored in one byte. A player's own block (an ID from
// CustomBase up) is stored as customMarker, with its ID in custom: few
// blocks are custom, so the world keeps one byte a block (#297).
//
// A chunk that is all one block is stored as that block alone (#368): its
// blocks are nil and every block is fill. Most of the deep rock under the
// land is such chunks, so it costs a few bytes a chunk instead of 32 KB. A
// chunk keeps its 32 KB from the first block that differs.
type Chunk struct {
	blocks *[chunkBlocks]uint8
	fill   uint8              // every block, while blocks is nil; never customMarker
	custom map[uint16]BlockID // by index, the blocks stored as customMarker
	glows  int32              // how many blocks glow (BlockID.Glows), while blocks is not nil

	// parts holds the Parts of the chunk's blocks by index: those that have
	// lost pieces or are of several types (part.go). nil or empty in most
	// chunks, which then cost nothing to ask about. A Part is never changed
	// once it is here, so a clone shares it.
	parts map[uint16]*Part

	// written is the chunk as it was last written (codec.go), or nil when it
	// has changed since: an autosave and a join write every chunk there is,
	// and between two of them few change.
	written atomic.Pointer[written]
}

// written is a chunk's bytes, which are never changed: runs as AppendRuns
// gives them, and sent as AppendChunk does, or nil when only runs was asked
// for yet.
type written struct{ runs, sent []byte }

// touch forgets the chunk's bytes, before it changes.
func (c *Chunk) touch() {
	if c.written.Load() != nil { // cheaper than a store, and most are nil
		c.written.Store(nil)
	}
}

// setPart stores the Part of the block at an index, or none for nil.
func (c *Chunk) setPart(i int, p *Part) {
	c.touch()
	if p == nil {
		delete(c.parts, uint16(i))
		return
	}
	if c.parts == nil {
		c.parts = make(map[uint16]*Part)
	}
	c.parts[uint16(i)] = p
}

// Glowing returns how many of the chunk's blocks glow. A mesher looks for
// light only in chunks that have some.
func (c *Chunk) Glowing() int {
	if c.blocks == nil {
		if BlockID(c.fill).Glows() {
			return chunkBlocks
		}
		return 0
	}
	return int(c.glows)
}

// customMarker is the byte of a block whose ID is in Chunk.custom.
const customMarker = 0xFF

// uniformChunk returns a chunk that is all block b, stored as b alone. b
// must not be a player's own block.
func uniformChunk(b BlockID) *Chunk { return &Chunk{fill: uint8(b)} }

// Uniform reports whether the chunk is stored as one block, and which.
func (c *Chunk) Uniform() (BlockID, bool) {
	if c.blocks != nil {
		return 0, false
	}
	return BlockID(c.fill), true
}

// settle stores the chunk as one block if every block is the same and not
// a player's own block. It reports whether the chunk is now all Air.
func (c *Chunk) settle() (air bool) {
	if c.blocks == nil {
		return c.fill == uint8(Air)
	}
	first := c.blocks[0]
	if first == customMarker {
		return false
	}
	for _, v := range c.blocks {
		if v != first {
			return false
		}
	}
	c.blocks, c.fill, c.custom = nil, first, nil
	return first == uint8(Air)
}

// InChunk reports whether the local coordinates are inside a chunk.
func InChunk(x, y, z int) bool {
	return x >= 0 && x < ChunkSize && y >= 0 && y < ChunkSize && z >= 0 && z < ChunkSize
}

func index(x, y, z int) int { return (y*ChunkSize+z)*ChunkSize + x }

// At returns the block at local coordinates. Coordinates outside the chunk
// read as Air.
func (c *Chunk) At(x, y, z int) BlockID {
	if !InChunk(x, y, z) {
		return Air
	}
	return c.get(index(x, y, z))
}

// get gives the block at an index.
func (c *Chunk) get(i int) BlockID {
	if c.blocks == nil {
		return BlockID(c.fill)
	}
	if v := c.blocks[i]; v != customMarker {
		return BlockID(v)
	}
	return c.custom[uint16(i)]
}

// put stores a block at an index.
func (c *Chunk) put(i int, b BlockID) {
	c.touch()
	if c.blocks == nil {
		if b == BlockID(c.fill) {
			return
		}
		c.glows = int32(c.Glowing())
		c.blocks = new([chunkBlocks]uint8)
		if c.fill != 0 {
			for j := range c.blocks {
				c.blocks[j] = c.fill
			}
		}
	}
	if old := c.get(i); old.Glows() != b.Glows() {
		if b.Glows() {
			c.glows++
		} else {
			c.glows--
		}
	}
	if b < customMarker {
		c.blocks[i] = uint8(b)
		if c.custom != nil {
			delete(c.custom, uint16(i))
		}
		return
	}
	if c.custom == nil {
		c.custom = make(map[uint16]BlockID)
	}
	c.blocks[i] = customMarker
	c.custom[uint16(i)] = b
}

// Set stores a block at local coordinates. It reports false, and stores
// nothing, when the coordinates are outside the chunk.
func (c *Chunk) Set(x, y, z int, b BlockID) bool {
	if !InChunk(x, y, z) {
		return false
	}
	c.put(index(x, y, z), b)
	return true
}

// same reports whether two chunks hold the same blocks, with the same
// small cubes.
func (c *Chunk) same(d *Chunk) bool {
	if !maps.EqualFunc(c.parts, d.parts, (*Part).Equal) {
		return false
	}
	if c.blocks != nil && d.blocks != nil {
		return *c.blocks == *d.blocks && maps.Equal(c.custom, d.custom)
	}
	for i := range chunkBlocks {
		if c.get(i) != d.get(i) {
			return false
		}
	}
	return true
}
