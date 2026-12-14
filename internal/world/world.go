package world

// The world is a fixed box of chunks. These sizes are in chunks.
const (
	WorldChunksX = 16
	WorldChunksY = 4
	WorldChunksZ = 16
)

// The world's size in blocks: 512 × 128 × 512, which is 256 m × 64 m × 256 m.
const (
	WorldSizeX = WorldChunksX * ChunkSize
	WorldSizeY = WorldChunksY * ChunkSize
	WorldSizeZ = WorldChunksZ * ChunkSize
)

// World holds every chunk of the fixed-size world. It is about 32 MB, so
// allocate it with new(World) and pass it by pointer. The zero value is all
// Air.
//
// A World has no locking. Reading from several goroutines is safe only while
// nothing writes to it.
type World struct {
	chunks [WorldChunksX * WorldChunksY * WorldChunksZ]Chunk

	// Blocks that have lost pieces (see part.go). parted counts them in each
	// chunk, so a chunk with none costs nothing to ask about.
	parts  map[[3]int32]*Part
	parted [WorldChunksX * WorldChunksY * WorldChunksZ]int32
}

// InWorld reports whether the block coordinates are inside the world.
func InWorld(x, y, z int) bool {
	return x >= 0 && x < WorldSizeX && y >= 0 && y < WorldSizeY && z >= 0 && z < WorldSizeZ
}

// Chunk returns the chunk at chunk coordinates, or nil outside the world.
func (w *World) Chunk(cx, cy, cz int) *Chunk {
	if cx < 0 || cx >= WorldChunksX || cy < 0 || cy >= WorldChunksY || cz < 0 || cz >= WorldChunksZ {
		return nil
	}
	return &w.chunks[(cy*WorldChunksZ+cz)*WorldChunksX+cx]
}

// At returns the block at world block coordinates. Coordinates outside the
// world read as Air.
func (w *World) At(x, y, z int) BlockID {
	if !InWorld(x, y, z) {
		return Air
	}
	return w.Chunk(x/ChunkSize, y/ChunkSize, z/ChunkSize).At(x%ChunkSize, y%ChunkSize, z%ChunkSize)
}

// Set stores a block at world block coordinates. It reports false, and stores
// nothing, when the coordinates are outside the world. The block it stores is
// whole: pieces the old block had lost are forgotten.
func (w *World) Set(x, y, z int, b BlockID) bool {
	if !InWorld(x, y, z) {
		return false
	}
	w.forget(x, y, z)
	return w.Chunk(x/ChunkSize, y/ChunkSize, z/ChunkSize).Set(x%ChunkSize, y%ChunkSize, z%ChunkSize, b)
}
