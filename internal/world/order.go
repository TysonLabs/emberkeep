package world

import "sort"

// ChunksNearestFirst lists every chunk in the world, ordered by the distance
// from the chunk's centre to the block position (x, y, z), nearest first.
func ChunksNearestFirst(x, y, z float64) [][3]int {
	type entry struct {
		chunk [3]int
		dist  float64
	}
	entries := make([]entry, 0, WorldChunksX*WorldChunksY*WorldChunksZ)
	for cx := 0; cx < WorldChunksX; cx++ {
		for cy := 0; cy < WorldChunksY; cy++ {
			for cz := 0; cz < WorldChunksZ; cz++ {
				dx := (float64(cx)+0.5)*ChunkSize - x
				dy := (float64(cy)+0.5)*ChunkSize - y
				dz := (float64(cz)+0.5)*ChunkSize - z
				entries = append(entries, entry{[3]int{cx, cy, cz}, dx*dx + dy*dy + dz*dz})
			}
		}
	}
	// Stable, so chunks at the same distance keep one fixed order.
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].dist < entries[j].dist })
	out := make([][3]int, len(entries))
	for i, e := range entries {
		out[i] = e.chunk
	}
	return out
}
