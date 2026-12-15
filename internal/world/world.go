package world

// The world is a fixed box of chunks. These sizes are in chunks. The box is
// room for land to be placed in, not land: only chunks that hold blocks take
// memory. It holds the heart and three rings of 5 acre hexagons round it:
// two rings of players' land, and a ring of fogged land past them.
const (
	WorldChunksX = 70
	WorldChunksY = 4
	WorldChunksZ = 70
)

// The world's size in blocks: 2240 × 128 × 2240, which is 1120 m × 64 m × 1120 m.
const (
	WorldSizeX = WorldChunksX * ChunkSize
	WorldSizeY = WorldChunksY * ChunkSize
	WorldSizeZ = WorldChunksZ * ChunkSize
)

// LandShift is how far the middle of the world moved, on X and on Z, when
// the box grew from 48 chunks across. The first worlds had their heart at
// block 768. Everything that gives the land its look from a place (the
// hills, the trees, the ground cover, the patches of light) takes this off
// first, so a seed gives the same valley round the heart as it always did.
const LandShift = WorldSizeX/2 - 768

// World holds the chunks of the fixed-size world. A chunk takes memory (32 KB)
// only once a block that is not Air has been stored in it, so open sky and
// land that is not there cost nothing. Allocate a World with new(World) and
// pass it by pointer. The zero value is all Air.
//
// A World has no locking. Reading from several goroutines is safe only while
// nothing writes to it.
type World struct {
	chunks [WorldChunksX * WorldChunksY * WorldChunksZ]*Chunk

	// Blocks that have lost pieces (see part.go). parted counts them in each
	// chunk, so a chunk with none costs nothing to ask about.
	parts  map[[3]int32]*Part
	parted [WorldChunksX * WorldChunksY * WorldChunksZ]int32
}

// InWorld reports whether the block coordinates are inside the world.
func InWorld(x, y, z int) bool {
	return x >= 0 && x < WorldSizeX && y >= 0 && y < WorldSizeY && z >= 0 && z < WorldSizeZ
}

// Chunk returns the chunk at chunk coordinates. It returns nil outside the
// world, and for a chunk that has only ever held Air.
func (w *World) Chunk(cx, cy, cz int) *Chunk {
	if cx < 0 || cx >= WorldChunksX || cy < 0 || cy >= WorldChunksY || cz < 0 || cz >= WorldChunksZ {
		return nil
	}
	return w.chunks[(cy*WorldChunksZ+cz)*WorldChunksX+cx]
}

// Chunks returns how many chunks hold blocks, and so take memory.
func (w *World) Chunks() int {
	n := 0
	for _, c := range w.chunks {
		if c != nil {
			n++
		}
	}
	return n
}

// At returns the block at world block coordinates. Coordinates outside the
// world read as Air.
func (w *World) At(x, y, z int) BlockID {
	if !InWorld(x, y, z) {
		return Air
	}
	c := w.chunks[chunkIndex(x, y, z)]
	if c == nil {
		return Air
	}
	return c.At(x%ChunkSize, y%ChunkSize, z%ChunkSize)
}

// Set stores a block at world block coordinates. It reports false, and stores
// nothing, when the coordinates are outside the world. The block it stores is
// whole: pieces the old block had lost are forgotten.
func (w *World) Set(x, y, z int, b BlockID) bool {
	if !InWorld(x, y, z) {
		return false
	}
	w.forget(x, y, z)
	i := chunkIndex(x, y, z)
	if w.chunks[i] == nil {
		if b == Air {
			return true // it is Air already
		}
		w.chunks[i] = new(Chunk)
	}
	return w.chunks[i].Set(x%ChunkSize, y%ChunkSize, z%ChunkSize, b)
}
