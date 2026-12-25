package world_test

import (
	"fmt"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// BenchmarkSnapshotOfAFullServer is the autosave of a server with 12
// keepers, each with 20 houses of blocks of 4 types on their real land:
// "first" is after a start, when nothing is packed yet, and "next" after an
// edit of one block. Every player waits while it runs (docs/fine-building.md,
// "What the server may spend").
func BenchmarkSnapshotOfAFullServer(b *testing.B) {
	s, err := server.New(server.Config{Capacity: 12, Seed: 1})
	if err != nil {
		b.Fatal(err)
	}
	w, seed := s.World(), uint32(1)
	types := []world.BlockID{world.Planks, world.Brick, world.Stone, world.Plaster}
	var at [3]int
	for p := range 12 {
		who, err := s.Join(proto.Hello{Version: proto.Version, Key: [32]byte{1, byte(p)}, Name: fmt.Sprintf("Keeper%c", 'A'+p)})
		if err != nil {
			b.Fatal(err)
		}
		s.Events(who)
		cx, cz := s.Land().Grid().Centre(hexgrid.Old.Place(who))
		at = [3]int{int(cx), w.Ceiling(int(cx), int(cz)) - 1, int(cz)}
		for w.At(at[0], at[1]-1, at[2]) == world.Air {
			at[1]--
		}
		for h := range 20 {
			x0, z0 := at[0]-40+h%5*16, at[2]-32+h/5*16
			for i := range 13 * 13 * 9 {
				x, y, z := i%13, i/169, i/13%13
				if x > 0 && x < 12 && z > 0 && z < 12 && y < 8 {
					continue
				}
				c := new(world.Cubes)
				for k := range c {
					seed = seed*1664525 + 1013904223
					c[k] = types[seed>>30]
				}
				w.PutCubes(x0+x, at[1]+y, z0+z, c)
			}
		}
	}
	s.Snapshot() // the water looks round every block built above: not what is measured
	b.Run("first", func(b *testing.B) {
		for b.Loop() {
			b.StopTimer()
			for _, c := range w.StoredChunks() { // a new chunk has no bytes kept
				if err := w.LoadChunk(c[0], c[1], c[2], w.AppendRuns(nil, c[0], c[1], c[2])); err != nil {
					b.Fatal(err)
				}
			}
			b.StartTimer()
			s.Snapshot()
		}
		b.ReportMetric(float64(len(w.StoredChunks())), "chunks")
	})
	b.Run("next", func(b *testing.B) {
		s.Snapshot()
		for b.Loop() {
			b.StopTimer()
			w.PaintCube(at[0]-40, at[1], at[2]-32, 0, 0, 0, types[seed>>30])
			seed = seed*1664525 + 1013904223
			b.StartTimer()
			s.Snapshot()
		}
	})
}
