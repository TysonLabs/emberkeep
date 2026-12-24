package flow

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The land as worldgen makes it is at rest: its ponds, its lakes and its
// cavern lakes, waterfalls and their sources and pools stay as they are
// when the water is woken, so a keeper's edit beside water only moves the
// water the edit opened, and still water costs nothing.
func TestGeneratedWaterIsAtRest(t *testing.T) {
	l := worldgen.New(1, 2)
	w := l.Generate()
	f := New(w, func(x, z int) bool { return l.KindAt(x, z) != worldgen.Beyond })
	const n = world.ChunkSize
	woken, falls := 0, 0
	for _, at := range w.StoredChunks() {
		ch := w.Chunk(at[0], at[1], at[2])
		if b, one := ch.Uniform(); one && !b.Liquid() {
			continue
		}
		for i := range n * n * n {
			lx, ly, lz := i%n, i/(n*n), i/n%n
			b := ch.At(lx, ly, lz)
			if !b.Liquid() {
				continue
			}
			if b == world.Falling {
				falls++
			}
			f.touched = append(f.touched, change{at: cell{at[0]*n + lx, at[1]*n + ly, at[2]*n + lz}})
			woken++
		}
	}
	f.spread(math.MaxInt, math.MaxInt)
	if falls == 0 {
		t.Fatal("the land has no waterfalls: the test does not reach them")
	}
	if f.Pending() == 0 {
		t.Fatal("nothing was woken")
	}
	for steps := 0; f.Pending() > 0; steps++ {
		if steps > 1000 {
			t.Fatalf("the water is still moving after %d steps", steps)
		}
		if changed := f.Step(); len(changed) > 0 {
			c := changed[0]
			t.Fatalf("%d cells of the generated land changed, the first (%d %d %d) to %v", len(changed), c[0], c[1], c[2], w.At(c[0], c[1], c[2]))
		}
	}
	t.Logf("%d cells of water, %d of them falling, are at rest", woken, falls)
}
