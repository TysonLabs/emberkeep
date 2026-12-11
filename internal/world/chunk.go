package world

// ChunkSize is the number of blocks along each side of a chunk (16 m).
const ChunkSize = 32

// Chunk is a cube of ChunkSize³ blocks. The zero value is all Air.
type Chunk struct {
	blocks [ChunkSize * ChunkSize * ChunkSize]BlockID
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
	return c.blocks[index(x, y, z)]
}

// Set stores a block at local coordinates. It reports false, and stores
// nothing, when the coordinates are outside the chunk.
func (c *Chunk) Set(x, y, z int, b BlockID) bool {
	if !InChunk(x, y, z) {
		return false
	}
	c.blocks[index(x, y, z)] = b
	return true
}
