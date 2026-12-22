package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The cost of drawing the grounds again after carving (#203): a chunk's
// mesh with and without its light, on the grounds as made and with every
// carved block the cap allows. Run with
//
//	go test -run '^$' -bench Grounds ./internal/server/
//
// and write the numbers in docs/architecture.md ("Carving").

// carvedGrounds gives the grounds carved by slams all over the sand until
// the cap is reached, and the number of carved blocks.
func carvedGrounds(tb testing.TB) (*world.World, int) {
	w := buildGrounds()
	r := carve.MustBuiltIn()
	g := carve.NewGround(r, r.Grounds, 1, w, carve.Spots{}, nil)
	now := 0.0
	for i := 0; i < 2000 && g.Carved() < r.Grounds.MostBlocks; i++ {
		now += 0.06
		a := float64(i) * 2.399 // the golden angle: spread over the disc
		d := 11 * math.Sqrt(float64(i%97)/97)
		at := [3]float64{groundsX + 0.5 + d*math.Cos(a), groundsFloor, groundsZ + 0.5 + d*math.Sin(a)}
		g.Carve(now, carve.Hit{Move: carve.Slam, Origin: at, Facing: a, BlowLength: 6, BlowWidth: 3}, 0)
	}
	return w, g.Carved()
}

// groundsChunk is the chunk of the grounds with the most sand.
var groundsChunk = [3]int{groundsX / world.ChunkSize, (groundsFloor - 1) / world.ChunkSize, groundsZ / world.ChunkSize}

func benchChunk(b *testing.B, w *world.World, lit bool) {
	b.ReportAllocs()
	for b.Loop() {
		if lit {
			mesh.BuildLit(w, groundsChunk[0], groundsChunk[1], groundsChunk[2])
		} else {
			mesh.Build(w, groundsChunk[0], groundsChunk[1], groundsChunk[2])
		}
	}
}

func BenchmarkGroundsChunkMade(b *testing.B)    { benchChunk(b, buildGrounds(), false) }
func BenchmarkGroundsChunkMadeLit(b *testing.B) { benchChunk(b, buildGrounds(), true) }

func BenchmarkGroundsChunkCarved(b *testing.B) {
	w, n := carvedGrounds(b)
	b.Logf("%d carved blocks, %d in the chunk", n, carvedIn(w, groundsChunk))
	benchChunk(b, w, false)
}

func BenchmarkGroundsChunkCarvedLit(b *testing.B) {
	w, _ := carvedGrounds(b)
	benchChunk(b, w, true)
}

func carvedIn(w *world.World, c [3]int) int {
	n := 0
	for x := c[0] * world.ChunkSize; x < (c[0]+1)*world.ChunkSize; x++ {
		for z := c[2] * world.ChunkSize; z < (c[2]+1)*world.ChunkSize; z++ {
			if w.PartAt(x, groundsFloor-1, z) != nil {
				n++
			}
		}
	}
	return n
}

// TestTheCarvedGroundsAreMeshed checks the benchmark's carved grounds are
// carved, and that a carved chunk has more faces than a plain one: the
// small cubes of the carved tops.
func TestTheCarvedGroundsAreMeshed(t *testing.T) {
	t.Parallel()
	w, n := carvedGrounds(t)
	if n < 200 {
		t.Fatalf("only %d blocks carved", n)
	}
	plain := mesh.Build(buildGrounds(), groundsChunk[0], groundsChunk[1], groundsChunk[2])
	carved := mesh.Build(w, groundsChunk[0], groundsChunk[1], groundsChunk[2])
	if carved.Opaque.VertexCount() <= plain.Opaque.VertexCount() {
		t.Errorf("a carved chunk has %d vertices, a plain one %d", carved.Opaque.VertexCount(), plain.Opaque.VertexCount())
	}
	lit := mesh.BuildLit(buildGrounds(), groundsChunk[0], groundsChunk[1], groundsChunk[2])
	carvedLit := mesh.BuildLit(w, groundsChunk[0], groundsChunk[1], groundsChunk[2])
	t.Logf("vertices: plain %d, carved %d; lit %d, carved %d (%d carved blocks in the chunk)", plain.Opaque.VertexCount(), carved.Opaque.VertexCount(),
		lit.Opaque.VertexCount(), carvedLit.Opaque.VertexCount(), carvedIn(w, groundsChunk))
}
