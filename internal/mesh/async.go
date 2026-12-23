package mesh

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Result is the mesh of one chunk, with the chunk's coordinates.
type Result struct {
	CX, CY, CZ int
	Mesh       *ChunkMesh
}

// BuildAsync meshes the listed chunks on background workers. Chunks are
// started in the order given, so list the ones wanted first at the front;
// results arrive in roughly that order. The channel is closed when every
// chunk is done, or soon after ctx is cancelled.
//
// The channel holds every result, so workers never wait for the reader, and
// a caller that stops reading leaks nothing.
//
// Nothing may write to the world until the channel is closed.
func BuildAsync(ctx context.Context, w *world.World, chunks [][3]int, workers int) <-chan Result {
	return BuildAsyncWith(ctx, w, chunks, workers, Build)
}

// Builder meshes one chunk: Build, or BuildLit. It gives nil when it was
// stopped (Options.Stop): BuildAsyncWith then sends nothing for the chunk.
type Builder func(w *world.World, cx, cy, cz int) *ChunkMesh

// BuildAsyncWith is BuildAsync with a choice of how chunks are meshed.
func BuildAsyncWith(ctx context.Context, w *world.World, chunks [][3]int, workers int, build Builder) <-chan Result {
	if workers < 1 {
		workers = 1
	}
	results := make(chan Result, len(chunks))
	var next atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				n := int(next.Add(1)) - 1
				if n >= len(chunks) {
					return
				}
				c := chunks[n]
				if m := build(w, c[0], c[1], c[2]); m != nil {
					results <- Result{c[0], c[1], c[2], m}
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}
