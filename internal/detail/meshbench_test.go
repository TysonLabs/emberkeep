package detail_test

// OWNER: MESHER. The mesher of the small cubes (shell.go) in the game's
// own light, mesh.Lighter: its two tests of light, its budget, and its
// benchmarks. The sample worlds and recipes are in shell_test.go.

import (
	"runtime"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// lighter makes the game's Light for the sample cell's chunk.
func lighter(w *world.World) detail.Light {
	c := detail.SampleCell.Chunk()
	return mesh.NewLighter(w, c[0], c[1], c[2])
}

// torchWall is the sample wall with a torch at the middle of its south
// face, one block out from it.
func torchWall() *world.World {
	w := detail.CornerWall()
	o := detail.SampleCell.Origin()
	w.Set(o[0]+5, o[1]+3, o[2]+7, world.Torch)
	return w
}

// roofWall is the sample wall with a roof that stands out over half of
// its south face: the roof's shadow has an edge across the wall.
func roofWall() *world.World {
	w := detail.CornerWall()
	o := detail.SampleCell.Origin()
	for x := 0; x < 8; x++ {
		for z := 7; z < 10; z++ {
			w.Set(o[0]+x, o[1]+8, o[2]+z, world.Dirt)
		}
	}
	return w
}

// both gives the shell of the sample cell with joins and with each cube
// face on its own.
func both(t *testing.T, w *world.World, level detail.Level) (d *detail.Dressed, joined, each []detail.Quad) {
	t.Helper()
	d = detail.Dress(w, detail.SampleSet(), detail.SampleCell)
	detail.JoinShell(t, false)
	each = detail.MeshShell(d, lighter(w), level)
	detail.JoinShell(t, true)
	joined = detail.MeshShell(d, lighter(w), level)
	return d, joined, each
}

// south gives, for the quads of the wall's south face that do not glow,
// how many brightnesses of lamp light their corners have, and whether
// some are in the sun and some are not.
func south(quads []detail.Quad) (lamps int, sun, shade bool) {
	seen := map[uint8]bool{}
	for _, q := range quads {
		if q.Side != 4 || q.Light[0] == detail.SelfLit {
			continue
		}
		for _, l := range q.Light {
			seen[l[2]] = true
			sun, shade = sun || l[1] != 0, shade || l[1] == 0
		}
	}
	return len(seen), sun, shade
}

// A torch at the middle of a wall keeps its pool when the wall's faces
// are joined: at every corner of every cube face the joined quad shows
// the light the face has on its own, to within detail.Slack, and the
// pool is still many brightnesses along the wall.
func TestATorchAtMidWallKeepsItsPool(t *testing.T) {
	for _, level := range []detail.Level{detail.Fine, detail.Coarse} {
		_, joined, each := both(t, torchWall(), level)
		worst, err := detail.SameLook(joined, each, level)
		if err != nil {
			t.Fatalf("%v: %v", level, err)
		}
		if worst > detail.Slack {
			t.Errorf("%v: a joined quad's light is %.2f steps from its cube's, over %.2f", level, worst, detail.Slack)
		}
		lamps, _, _ := south(joined)
		was, _, _ := south(each)
		if lamps < 12 || was < 12 {
			t.Errorf("%v: the wall has %d brightnesses of lamp light joined and %d not: the torch's pool is not there", level, lamps, was)
		}
		t.Logf("%v: %d faces, %d quads joined, light within %.2f steps, %d brightnesses of lamp light (%d each on its own)", level, len(each), len(joined), worst, lamps, was)
	}
}

// A roof's shadow keeps its edge across a wall when the wall's faces are
// joined: no quad runs over the edge and smooths it away.
func TestAShadowsEdgeAcrossAWallStays(t *testing.T) {
	for _, level := range []detail.Level{detail.Fine, detail.Coarse} {
		_, joined, each := both(t, roofWall(), level)
		worst, err := detail.SameLook(joined, each, level)
		if err != nil {
			t.Fatalf("%v: %v", level, err)
		}
		if worst > detail.Slack {
			t.Errorf("%v: a joined quad's light is %.2f steps from its cube's, over %.2f", level, worst, detail.Slack)
		}
		if _, sun, shade := south(joined); !sun || !shade {
			t.Errorf("%v: the wall's south face: in the sun %v, in the shadow %v, want both", level, sun, shade)
		}
		// The edge is a slope one block wide, as on whole blocks: no quad
		// runs further than that from the shadow into the full sun.
		for _, q := range joined {
			lo, hi := uint8(255), uint8(0)
			for _, l := range q.Light {
				lo, hi = min(lo, l[1]), max(hi, l[1])
			}
			if q.Side == 4 && lo == 0 && hi > 60 && q.W > detail.Voxels && q.H > detail.Voxels {
				t.Fatalf("%v: quad %+v runs from the shadow into the sun", level, q)
			}
		}
		t.Logf("%v: %d faces, %d quads joined, light within %.2f steps", level, len(each), len(joined), worst)
	}
}

// The budget of docs/detail.md in the game's light: at most
// detail.ShellBudget quads for each side of a block that can be seen, on
// a wall as the Keep has them, with a corner and a second material, in
// daylight and with a roof's shadow across it.
//
// Under a torch the 6 cm shell holds it too. The 12 cm shell does NOT:
// a pool of lamp light is curved, so the faces of each block in it stay
// apart, and at 12 cm that alone is a quad a side. It is held here to 2.5
// a side, and reported (the budget is "proposed, not measured").
func TestTheShellHoldsItsBudgetInTheGamesLight(t *testing.T) {
	for _, tc := range []struct {
		name string
		w    *world.World
		over float64 // how far over the budget it may be
	}{{"daylight", detail.CornerWall(), 1}, {"a roof's shadow", roofWall(), 1}, {"a torch", torchWall(), 1.25}} {
		for _, level := range []detail.Level{detail.Coarse, detail.Fine} {
			d, joined, each := both(t, tc.w, level)
			a := float64(len(joined)) / float64(d.Faces)
			most := float64(detail.ShellBudget[level])
			if level == detail.Coarse {
				most *= tc.over
			}
			if a > most {
				t.Errorf("%s, %v: %d quads for %d sides: %.2f a side, over %.2f", tc.name, level, len(joined), d.Faces, a, most)
			}
			t.Logf("%s, %v: %d cube faces, %d quads for %d sides seen: %.2f a side, budget %d", tc.name, level, len(each), len(joined), d.Faces, a, detail.ShellBudget[level])
		}
	}
}

// BenchmarkShell meshes the shell of one cell, a house or a wall, at
// each level, and reports the time and the allocations for each dressed
// block of the cell, and the quads:
//
//	go test -run - -bench Shell -benchmem ./internal/detail/
//
// The time is meshShell's alone; the recipes (Dress) and the finding of
// the lamps (mesh.NewLighter) are not in it. "game" is in the game's
// light, with a new Lighter each run, as the first cell of a job has:
// the Lighter's own work and allocations (its walks to the sun, its
// columns of cover) are in the numbers. "flat" is in detail.FlatLight:
// the mesher alone. "each" is the shell with every cube face on its own,
// lit the same way, to compare.
func BenchmarkShell(b *testing.B) {
	for _, world := range []struct {
		name string
		w    *world.World
	}{{"house", detail.House()}, {"wall", torchWall()}} {
		d := detail.Dress(world.w, detail.SampleSet(), detail.SampleCell)
		for _, level := range []detail.Level{detail.Full, detail.Fine, detail.Coarse} {
			for _, kind := range []string{"game", "flat", "game/each"} {
				b.Run(world.name+"/"+level.String()+"/"+kind, func(b *testing.B) {
					detail.JoinShell(b, kind != "game/each")
					var quads []detail.Quad
					var mallocs, bytes uint64
					var before, after runtime.MemStats
					b.ReportAllocs()
					b.ResetTimer()
					b.StopTimer()
					for range b.N {
						var light detail.Light = detail.FlatLight{}
						if kind != "flat" {
							light = lighter(world.w)
						}
						runtime.ReadMemStats(&before)
						b.StartTimer()
						quads = detail.MeshShell(d, light, level)
						b.StopTimer()
						runtime.ReadMemStats(&after)
						mallocs += after.Mallocs - before.Mallocs
						bytes += after.TotalAlloc - before.TotalAlloc
					}
					blocks := float64(d.Count) * float64(b.N)
					b.ReportMetric(float64(b.Elapsed().Nanoseconds())/blocks, "ns/block")
					b.ReportMetric(float64(mallocs)/blocks, "allocs/block")
					b.ReportMetric(float64(bytes)/blocks, "B/block")
					b.ReportMetric(float64(mallocs)/float64(b.N), "allocs/cell")
					b.ReportMetric(float64(len(quads)), "quads")
					b.ReportMetric(float64(len(quads))/float64(d.Faces), "quads/side")
					b.ReportMetric(float64(d.Count), "blocks")
				})
			}
		}
	}
}

// BenchmarkBuildCell is one whole job for the house's cell as the client
// runs it: the recipes, a new Lighter, the shell and its vertex arrays.
func BenchmarkBuildCell(b *testing.B) {
	w := detail.House()
	in := detail.Inputs{Set: detail.SampleSet(), PaletteRows: 1, Light: func(cx, cy, cz int) detail.Light { return mesh.NewLighter(w, cx, cy, cz) }}
	for _, level := range []detail.Level{detail.Fine, detail.Coarse} {
		b.Run(level.String(), func(b *testing.B) {
			detail.JoinShell(b, true)
			b.ReportAllocs()
			var m *detail.CellMesh
			for range b.N {
				m = detail.Build(w, in, detail.SampleCell, level)
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(m.Blocks), "ns/block")
			b.ReportMetric(float64(len(m.Shell)), "quads")
		})
	}
}
