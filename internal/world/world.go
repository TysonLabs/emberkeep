package world

// The world is a fixed box of chunks. These sizes are in chunks. The box is
// room for land to be placed in, not land: only chunks that hold blocks take
// memory. It holds the Heart (the middle hexagon and three rings round
// it), the ring of 1.25 acre hexagons of players' land round it (ring 4),
// and the fogged land past them, ring 5 (#368).
const (
	WorldChunksX = 56
	WorldChunksY = 16
	WorldChunksZ = 56
)

// The world's size in blocks: 1792 × 512 × 1792, which is 896 m × 256 m × 896 m.
const (
	WorldSizeX = WorldChunksX * ChunkSize
	WorldSizeY = WorldChunksY * ChunkSize
	WorldSizeZ = WorldChunksZ * ChunkSize
)

// LandShift is how far the middle of the world moved, on X and on Z, as
// the box grew from 48 chunks across (to 70, then 56 with the small
// hexagons of #368). The first worlds
// had their heart at block 768. Everything that gives the land its look
// from a place (the hills, the trees, the ground cover, the patches of
// light) takes this off first, so a seed gives the same valley round the
// heart as it always did.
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

	// The fittings (see fitting.go), by chunk.
	fittings map[int32]fittingMap

	// watch is told of every block Set changes (Watch).
	watch func(x, y, z int)
}

// Watch has f told of every block that Set changes from then on, with the
// block's place, after it is stored; nil stops it. Only Set tells it:
// FillChunk and LoadChunk do not. The server watches its land so that
// water moves when a block next to it changes (internal/flow).
func (w *World) Watch(f func(x, y, z int)) { w.watch = f }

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

// Settle stores every chunk from chunk column (cx0, cz0) up to, not
// including, (cx1, cz1) that is all one block as that block alone, and
// forgets the ones that are all Air, so they take next to no memory. The
// blocks do not change. A generator calls it on land it has made.
func (w *World) Settle(cx0, cz0, cx1, cz1 int) {
	for cy := range WorldChunksY {
		for cz := max(cz0, 0); cz < min(cz1, WorldChunksZ); cz++ {
			for cx := max(cx0, 0); cx < min(cx1, WorldChunksX); cx++ {
				i := (cy*WorldChunksZ+cz)*WorldChunksX + cx
				if c := w.chunks[i]; c != nil && c.settle() {
					w.chunks[i] = nil
				}
			}
		}
	}
}

// FillChunk makes the chunk at chunk coordinates all block b, stored as b
// alone, and forgets the pieces its blocks had lost and their fittings. b must not be a
// player's own block (CustomBase and up). It reports false, and changes
// nothing, outside the world or for such a block.
func (w *World) FillChunk(cx, cy, cz int, b BlockID) bool {
	i, in := chunkAt(cx, cy, cz)
	if !in || b >= customMarker {
		return false
	}
	if w.parted[i] > 0 {
		for k := range w.parts {
			if int(k[0])/ChunkSize == cx && int(k[1])/ChunkSize == cy && int(k[2])/ChunkSize == cz {
				delete(w.parts, k)
			}
		}
		w.parted[i] = 0
	}
	delete(w.fittings, int32(i))
	w.chunks[i] = nil
	if b != Air {
		w.chunks[i] = uniformChunk(b)
	}
	return true
}

// Solid reports whether the chunk at chunk coordinates is stored as one
// opaque block with no pieces missing: none of its blocks shows a face to
// another of them, or to a chunk like it.
func (w *World) Solid(cx, cy, cz int) bool {
	i, in := chunkAt(cx, cy, cz)
	if !in || w.chunks[i] == nil || w.parted[i] > 0 {
		return false
	}
	b, one := w.chunks[i].Uniform()
	return one && b.Opaque()
}

// Ceiling returns a height in the column of blocks at (x, z) that every
// block of it that is not Air lies under: the top of the highest chunk of
// the column that holds blocks, or 0 for none. Looking down a column for
// its ground can start there instead of at the top of the world. Outside
// the world it is 0.
func (w *World) Ceiling(x, z int) int {
	if !InWorld(x, 0, z) {
		return 0
	}
	cx, cz := x/ChunkSize, z/ChunkSize
	for cy := WorldChunksY - 1; cy >= 0; cy-- {
		if w.chunks[(cy*WorldChunksZ+cz)*WorldChunksX+cx] != nil {
			return (cy + 1) * ChunkSize
		}
	}
	return 0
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
// whole: pieces the old block had lost are forgotten. Its fittings go too,
// but not when only air and water take each other's place, so a stream does
// not wash a lantern away.
func (w *World) Set(x, y, z int, b BlockID) bool {
	if !InWorld(x, y, z) {
		return false
	}
	if len(w.fittings) > 0 && !(thin(b) && thin(w.At(x, y, z))) {
		w.dropFittings(x, y, z)
	}
	return w.store(x, y, z, b)
}

// thin says a block is air or water.
func thin(b BlockID) bool { return b == Air || b.Liquid() }

// store is Set for a place in the world, and leaves the fittings.
func (w *World) store(x, y, z int, b BlockID) bool {
	if w.watch != nil {
		if old, parted := w.At(x, y, z), w.PartAt(x, y, z) != nil; old != b || parted {
			defer w.watch(x, y, z)
		}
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
