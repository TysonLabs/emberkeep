package world

import "testing"

func TestChunksNearestFirst(t *testing.T) {
	// A point inside chunk (3, 1, 9), off-centre.
	x, y, z := 3*ChunkSize+20.0, 1*ChunkSize+5.0, 9*ChunkSize+11.0
	order := ChunksNearestFirst(x, y, z)

	if want := WorldChunksX * WorldChunksY * WorldChunksZ; len(order) != want {
		t.Fatalf("%d chunks listed, want %d", len(order), want)
	}
	if order[0] != [3]int{3, 1, 9} {
		t.Errorf("first chunk is %v, want the one holding the point, (3,1,9)", order[0])
	}
	dist := func(c [3]int) float64 {
		dx := (float64(c[0])+0.5)*ChunkSize - x
		dy := (float64(c[1])+0.5)*ChunkSize - y
		dz := (float64(c[2])+0.5)*ChunkSize - z
		return dx*dx + dy*dy + dz*dz
	}
	seen := map[[3]int]bool{}
	for i, c := range order {
		if seen[c] {
			t.Fatalf("chunk %v is listed twice", c)
		}
		seen[c] = true
		if c[0] < 0 || c[0] >= WorldChunksX || c[1] < 0 || c[1] >= WorldChunksY || c[2] < 0 || c[2] >= WorldChunksZ {
			t.Fatalf("chunk %v is outside the world", c)
		}
		if i > 0 && dist(c) < dist(order[i-1]) {
			t.Fatalf("chunk %d (%v) is nearer than the one before it", i, c)
		}
	}
	// A point far outside the world still lists everything, farthest corner last.
	far := ChunksNearestFirst(-1000, -1000, -1000)
	if len(far) != len(order) || far[0] != [3]int{0, 0, 0} ||
		far[len(far)-1] != [3]int{WorldChunksX - 1, WorldChunksY - 1, WorldChunksZ - 1} {
		t.Errorf("order from outside the world runs %v … %v", far[0], far[len(far)-1])
	}
}
