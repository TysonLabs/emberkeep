package mesh_test

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// BenchmarkClickNearALamp meshes what one click draws again in a house
// of mixed blocks in stripes, near a lamp where eight chunks meet: "now" is what must be drawn in the frame of the click, "all" is that
// and what may follow (build.Edit). It is on one core; "corner" is a whole
// block at the corner of its chunk, whose neighbours' faces change too. The
// limits are in docs/fine-building.md, "One click".
func BenchmarkClickNearALamp(b *testing.B) {
	w := new(world.World)
	for x := 40; x < 88; x++ {
		for z := 40; z < 88; z++ {
			for y := 40; y < 60; y++ {
				w.Set(x, y, z, world.Dirt)
			}
		}
	}
	// A house of 13 by 13 by 9 blocks with one floor inside, as the plot of
	// TestWhatAPlotCosts has.
	for i := range 13 * 13 * 9 {
		x, y, z := i%13, i/169, i/13%13
		if x > 0 && x < 12 && z > 0 && z < 12 && y < 8 && y != 4 {
			continue
		}
		c := new(world.Cubes)
		for i := range c {
			c[i] = []world.BlockID{world.Plaster, world.Timber}[i/(2*world.Parts*world.Parts)%2]
		}
		w.PutCubes(57+x, 60+y, 57+z, c)
	}
	w.AddFitting(65, 65, 65, world.Fitting{ID: world.LitFitting})
	for _, r := range []struct {
		name string
		at   [3]int
	}{{"inside", [3]int{67, 65, 67}}, {"corner", [3]int{63, 63, 63}}} {
		c := r.at
		w.Set(c[0], c[1], c[2], world.Air)
		e := build.PlaceIf(w, c, 1, world.Stone, nil)
		if e.Changed != 1 {
			b.Fatal("nothing was placed")
		}
		for name, chunks := range map[string][][3]int{"now": e.Now(), "all": e.Chunks} {
			b.Run(r.name+"/"+name, func(b *testing.B) {
				for b.Loop() {
					for _, q := range chunks {
						mesh.BuildLit(w, q[0], q[1], q[2])
					}
				}
				b.ReportMetric(float64(len(chunks)), "chunks")
			})
		}
	}
}
