package mesh

import (
	"bytes"
	"compress/gzip"
	"os"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// TestMeasureLand prints what a world costs, as #368's spike measured it:
// the time to generate it, the Go heap after, the chunks that hold blocks,
// the bytes of every chunk a joining player is sent (before the wire), the
// chunks gzipped as a save is, and the time and faces to mesh it all with
// light. It runs only when asked:
//
//	EMBERKEEP_MEASURE=1,18 go test -run MeasureLand -v ./internal/mesh/
//
// The numbers after the 1 are the players' hexagons placed (default 1 and
// 18).
func TestMeasureLand(t *testing.T) {
	ask := os.Getenv("EMBERKEEP_MEASURE")
	if ask == "" {
		t.Skip("set EMBERKEEP_MEASURE to measure")
	}
	players := []int{1, 18}
	if ask != "1" {
		players = nil
		for _, s := range bytes.Split([]byte(ask), []byte(",")) {
			n, err := strconv.Atoi(string(s))
			if err != nil {
				t.Fatalf("EMBERKEEP_MEASURE: %v", err)
			}
			players = append(players, n)
		}
	}
	for _, n := range players {
		runtime.GC()
		began := time.Now()
		w := worldgen.New(1, n).Generate()
		made := time.Since(began)
		runtime.GC()
		var after runtime.MemStats
		runtime.ReadMemStats(&after)

		stored := w.StoredChunks()
		var join int
		var save bytes.Buffer
		zw := gzip.NewWriter(&save)
		var buf []byte
		for _, c := range stored {
			// Joining sends each chunk as AppendChunk writes it (packed
			// when that is shorter, chunk form 4); the save gzips its runs
			// whole (AppendRuns).
			buf = w.AppendChunk(buf[:0], c[0], c[1], c[2])
			join += len(buf)
			buf = w.AppendRuns(buf[:0], c[0], c[1], c[2])
			zw.Write(buf)
		}
		zw.Close()

		began = time.Now()
		faces := meshAll(w, stored)
		meshed := time.Since(began)
		t.Logf("players %2d: generate %.2f s, heap %.0f MB, chunks %d, join %.2f MB, save %.2f MB, mesh all %.2f s, faces %.2f M",
			n, made.Seconds(), float64(after.HeapAlloc)/1e6,
			w.Chunks(), float64(join)/1e6, float64(save.Len())/1e6, meshed.Seconds(), float64(faces)/1e6)
		runtime.KeepAlive(w)
	}
}

// meshAll meshes every stored chunk with light on all but one core and
// returns the faces made.
func meshAll(w *world.World, chunks [][3]int) int {
	workers := max(1, runtime.NumCPU()-1)
	var mu sync.Mutex
	var wg sync.WaitGroup
	faces := 0
	next := make(chan [3]int)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n := 0
			for c := range next {
				m := BuildLit(w, c[0], c[1], c[2])
				n += (m.Opaque.VertexCount() + m.Water.VertexCount()) / 6
			}
			mu.Lock()
			faces += n
			mu.Unlock()
		}()
	}
	for _, c := range chunks {
		next <- c
	}
	close(next)
	wg.Wait()
	return faces
}
