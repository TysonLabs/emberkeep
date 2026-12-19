package world

import "maps"

// ChunkSize is the number of blocks along each side of a chunk (16 m).
const ChunkSize = 32

// Chunk is a cube of ChunkSize³ blocks. The zero value is all Air.
//
// A block is stored in one byte. A player's own block (an ID from
// CustomBase up) is stored as customMarker, with its ID in custom: few
// blocks are custom, so the world keeps one byte a block (#297).
type Chunk struct {
	blocks [ChunkSize * ChunkSize * ChunkSize]uint8
	custom map[uint16]BlockID // by index, the blocks stored as customMarker
}

// customMarker is the byte of a block whose ID is in Chunk.custom.
const customMarker = 0xFF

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
	if v := c.blocks[i]; v != customMarker {
		return BlockID(v)
	}
	return c.custom[uint16(i)]
}

// put stores a block at an index.
func (c *Chunk) put(i int, b BlockID) {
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

// same reports whether two chunks hold the same blocks.
func (c *Chunk) same(d *Chunk) bool {
	return c.blocks == d.blocks && maps.Equal(c.custom, d.custom)
}
