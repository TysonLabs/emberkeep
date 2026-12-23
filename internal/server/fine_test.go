package server

import (
	"bytes"
	"compress/gzip"
	"runtime"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A fitting may be on the build bar; one the game does not have may not.
func TestAFittingOnTheBar(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	bar := proto.DefaultBar()
	bar[7] = proto.BarSlot{Kind: proto.BarFitting, Index: int(world.LitFitting)}
	s.Handle(ann.who, proto.SetBar{Seq: 1, Slots: bar})
	if s.at(ann.who).bar != bar {
		t.Error("a lamp was not kept on the bar")
	}
	bad := bar
	bad[0] = proto.BarSlot{Kind: proto.BarFitting, Index: 2999}
	s.Handle(ann.who, proto.SetBar{Seq: 2, Slots: bad})
	if s.at(ann.who).bar != bar {
		t.Error("a fitting there is not was put on the bar")
	}
}

// What a plot costs in memory, on the wire and in the save, as built plain,
// carved and in dense mixes (docs/fine-building.md has the numbers; -v shows
// them). The plot is a real one with 20 houses of 13 by 13 by 9 blocks,
// walls and roof, 11,060 blocks built. Carved: every one has a corner of 2
// by 2 by 2 cubes off. Mixed: every one has 4 types in a pattern of its own
// and the plot is full of fittings. It is as dense as a plot is likely to
// be, not as dense as one can be. The memory is right only when the test
// runs alone.
func TestWhatAPlotCosts(t *testing.T) {
	t.Parallel()
	base := newServer(t, 1)
	at := own(base, 1)
	limits := map[string]int{"plain": 32 << 10, "carved": 128 << 10, "mixed": 2 << 20}
	for _, kind := range []string{"plain", "carved", "mixed"} {
		w := base.world.Clone()
		var before, after runtime.MemStats
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&before)
		blocks := 0
		chunks := map[[3]int]bool{}
		for h := range 20 {
			x0, z0 := at[0]-40+h%5*16, at[2]-32+h/5*16
			for i := range 13 * 13 * 9 {
				x, y, z := i%13, i/169, i/13%13
				if x > 0 && x < 12 && z > 0 && z < 12 && y < 8 {
					continue
				}
				wx, wy, wz := x0+x, at[1]+y, z0+z
				blocks++
				chunks[[3]int{wx / world.ChunkSize, wy / world.ChunkSize, wz / world.ChunkSize}] = true
				w.Set(wx, wy, wz, []world.BlockID{world.Planks, world.Brick}[y/8])
				switch kind {
				case "carved":
					w.Carve(wx, wy, wz, func(sx, sy, sz int) bool { return sx < 2 && sy < 2 && sz < 2 })
				case "mixed":
					c := w.CubesAt(wx, wy, wz)
					seed := uint32(i*7919 + h*104729)
					for k := range c {
						seed = seed*1664525 + 1013904223
						c[k] = []world.BlockID{world.Planks, world.Brick, world.Stone, world.Plaster}[seed>>30]
					}
					w.PutCubes(wx, wy, wz, c)
				}
			}
		}
		fittings := 0
		if kind == "mixed" {
			for i := 0; i < 1<<17 && fittings < build.MaxPlotFittings; i++ {
				x, z, y := at[0]-40+i%80, at[2]-32+i/80%64, at[1]+i/5120
				if w.At(x, y, z) == world.Air && w.AddFitting(x, y, z, world.Fitting{ID: world.FittingID(1 + i%11), At: [3]uint8{uint8(i % 16), 0, uint8(i % 7)}, Turn: uint8(i % 4)}) {
					fittings++
					chunks[[3]int{x / world.ChunkSize, y / world.ChunkSize, z / world.ChunkSize}] = true
				}
			}
		}
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&after)
		var runs, wire, most int
		var saved bytes.Buffer
		z, _ := gzip.NewWriterLevel(&saved, gzip.BestSpeed)
		began := time.Now()
		for c := range chunks {
			b := w.AppendChunk(nil, c[0], c[1], c[2])
			wire, most = wire+len(b), max(most, len(b))
		}
		packing := time.Since(began)
		for c := range chunks {
			b := w.AppendRuns(nil, c[0], c[1], c[2])
			runs += len(b)
			z.Write(b)
		}
		z.Close()
		one := w.AppendCell(nil, at[0]-40, at[1], at[2]-32)
		t.Logf("%s: %d blocks, %d fittings, %d chunks: %d KiB more in memory, %d KiB as runs, %d KiB on the wire (the most for one chunk %d KiB, %v to pack them all), %d KiB in the save; one block %d bytes",
			kind, blocks, fittings, len(chunks), (int64(after.HeapAlloc)-int64(before.HeapAlloc))>>10, runs>>10, wire>>10, most>>10, packing.Round(time.Millisecond), saved.Len()>>10, len(one))
		if wire > limits[kind] {
			t.Errorf("%s: a plot is %d bytes on the wire, over %d", kind, wire, limits[kind])
		}
		runtime.KeepAlive(w)
	}
}
