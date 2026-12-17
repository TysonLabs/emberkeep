package carving

import (
	"math"
	"math/bits"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A block of sand carved as a slam leaves it: one layer gone over half its
// top, two over a quarter.
var (
	block       = [3]int{70, 9, 70}
	cutTop      = uint64(0x00000000FFFFFFFF)
	cutSecond   = uint64(0x000000000000FFFF)
	blockChunk  = [3]int{2, 0, 2}
	otherChunks = [3]int{3, 0, 2}
)

func carved(t *testing.T) *world.World {
	t.Helper()
	w := new(world.World)
	for x := 64; x < 80; x++ {
		for z := 64; z < 80; z++ {
			w.Set(x, 9, z, world.Sand)
		}
	}
	if !w.SetTopLayers(block[0], block[1], block[2], cutTop, cutSecond) {
		t.Fatal("the block did not carve")
	}
	return w
}

// tops gives the area of the upward squares of a mesh at each height in
// parts above the block's bottom, in columns.
func tops(m *mesh.Mesh) map[float64]float64 {
	out := map[float64]float64{}
	for i := 0; i < m.VertexCount(); i += 6 {
		if m.Normals[i*3+1] != 1 {
			continue
		}
		p := func(k int) [3]float32 {
			return [3]float32{m.Positions[(i+k)*3], m.Positions[(i+k)*3+1], m.Positions[(i+k)*3+2]}
		}
		a, b, c := p(0), p(1), p(2)
		area := math.Abs(float64(b[0]-a[0])) * math.Abs(float64(c[2]-b[2])) * parts * parts
		y := math.Round((float64(a[1])-float64(block[1]))*parts*1000) / 1000
		out[y] += math.Round(area*1000) / 1000
	}
	return out
}

func TestCarvedGroundRisesLowerLayerFirst(t *testing.T) {
	w := carved(t)
	var r Regrow
	r.Start(w, [][3]int{block, {71, 9, 70}}, 10, PlainLight) // the second is whole: nothing grows
	if r.Len() != 1 || !r.Growing(block) {
		t.Fatalf("%d growing, the carved block %v", r.Len(), r.Growing(block))
	}
	grow := carve.Tuned().Regrow.GrowMs / 1000
	two := float64(bits.OnesCount64(cutSecond))
	one := float64(bits.OnesCount64(cutTop)) - two
	for _, c := range []struct {
		at   float64
		want map[float64]float64
	}{
		{0, map[float64]float64{}},
		// A quarter of the way: the lower layer is half up.
		{grow / 4, map[float64]float64{6.5: two}},
		// Half way: the lower layer is up, level with the columns that
		// lost only the top layer; the top layer has not started.
		{grow / 2, map[float64]float64{7: two}},
		// Three quarters: every carved column is half way up the top layer.
		{grow * 3 / 4, map[float64]float64{7.5: two + one}},
	} {
		solid, _ := r.Geometry(10 + c.at)
		if got := tops(solid); !reflect.DeepEqual(got, c.want) {
			t.Errorf("at %.0f ms the tops are %v, want %v", c.at*1000, got, c.want)
		}
	}
	if due := r.Due(10 + grow - 0.001); len(due) != 0 {
		t.Errorf("before the end, due: %v", due)
	}
	if due := r.Due(10 + grow); !reflect.DeepEqual(due, [][3]int{block}) {
		t.Fatalf("at the end, due: %v", due)
	}
	if due := r.Due(10 + grow + 1); len(due) != 0 {
		t.Errorf("a block was due twice: %v", due)
	}
	// Whole until its chunk is drawn again, with no shimmer.
	solid, shimmer := r.Geometry(10 + grow + 1)
	if got := tops(solid); !reflect.DeepEqual(got, map[float64]float64{8: two + one}) || shimmer.VertexCount() != 0 {
		t.Errorf("healed, waiting to be drawn: tops %v, %d shimmer vertices", got, shimmer.VertexCount())
	}
	r.Drawn(otherChunks)
	if r.Len() != 1 {
		t.Fatal("drawing another chunk let the block go")
	}
	r.Drawn(blockChunk)
	if r.Len() != 0 {
		t.Error("drawing the block's chunk did not let it go")
	}
}

func TestACarveStopsTheGrowing(t *testing.T) {
	w := carved(t)
	var r Regrow
	r.Start(w, [][3]int{block}, 0, PlainLight)
	r.Start(w, [][3]int{block}, 0.5, PlainLight) // told again: the first start holds
	r.Cancel([][3]int{block})
	if r.Len() != 0 || len(r.Due(100)) != 0 {
		t.Error("a carved block still grows back")
	}
	r.Start(w, [][3]int{block}, 0, PlainLight)
	r.Clear()
	if r.Len() != 0 {
		t.Error("Clear left blocks growing")
	}
}

func TestTheMendShimmer(t *testing.T) {
	w := carved(t)
	var r Regrow
	r.Start(w, [][3]int{block}, 0, PlainLight)
	rules := carve.Tuned().Regrow
	grow := rules.GrowMs / 1000
	want := rules.Shimmer()
	_, shimmer := r.Geometry(grow / 2)
	if shimmer.VertexCount() == 0 {
		t.Fatal("no shimmer half way")
	}
	if c := shimmer.Colors[:4]; c[0] != want[0] || c[1] != want[1] || c[2] != want[2] || math.Abs(float64(c[3])-rules.ShimmerShare*255) > 1 {
		t.Errorf("the shimmer is %v, want %v at %.0f%%", c, want, rules.ShimmerShare*100)
	}
	// It covers the columns growing back, a little above them.
	if got := tops(shimmer); len(got) == 0 {
		t.Error("the shimmer has no top")
	} else {
		total := 0.0
		for _, a := range got {
			total += a
		}
		if want := float64(bits.OnesCount64(cutTop)); total != want {
			t.Errorf("the shimmer covers %v columns, want %v", total, want)
		}
	}
	for _, at := range []float64{0, grow} {
		if _, s := r.Geometry(at); s.VertexCount() != 0 && shimmerShare(at, rules) != 0 {
			t.Errorf("the shimmer shows at %.0f ms", at*1000)
		}
	}
	if a := shimmerShare(rules.ShimmerFadeMs/2000, rules); math.Abs(a-rules.ShimmerShare/2) > 1e-9 {
		t.Errorf("half way through its fade in, the shimmer is %v", a)
	}
}

// TestTheRisingPartsAreClosed: the rising parts have a side wherever they
// stand above the ground next to them, so no gap shows.
func TestTheRisingPartsAreClosed(t *testing.T) {
	w := carved(t)
	var r Regrow
	r.Start(w, [][3]int{block}, 0, PlainLight)
	grow := carve.Tuned().Regrow.GrowMs / 1000
	solid, _ := r.Geometry(grow / 4)
	// Half a part up over the two-deep columns, an 8 × 2 strip (bits 0
	// to 15: z 0 and 1): a side of half a part at each end of its two
	// rows and along its edge at z 0, which is the block's edge. Towards
	// z 2 the one-deep columns stand higher still: no side shows there.
	var sides float64
	for i := 0; i < solid.VertexCount(); i += 6 {
		if solid.Normals[i*3+1] != 0 {
			continue
		}
		a, b, c := i*3, (i+1)*3, (i+2)*3
		wide := math.Hypot(float64(solid.Positions[b]-solid.Positions[a]), float64(solid.Positions[b+2]-solid.Positions[a+2]))
		high := float64(solid.Positions[c+1] - solid.Positions[b+1])
		sides += wide * high * parts * parts
	}
	if want := (2 + 2 + 8) * 0.5; math.Abs(sides-want) > 1e-3 {
		t.Errorf("the sides cover %v small faces, want %v", sides, want)
	}
}

// TestRisingPartsShowTheInside: below the old top a rising column shows
// the same tinted inside as the carved floor round it; only at the old top
// does it show the block's own top.
func TestRisingPartsShowTheInside(t *testing.T) {
	w := carved(t)
	var r Regrow
	r.Start(w, [][3]int{block}, 0, PlainLight)
	grow := carve.Tuned().Regrow.GrowMs / 1000
	tileAt := func(m *mesh.Mesh, i int) world.Tile {
		u, v := m.UVs[i*2], m.UVs[i*2+1]
		for tl := world.Tile(0); tl < world.TileCount; tl++ {
			if u0, v0, u1, v1 := atlas.UV(tl); u >= u0 && u <= u1 && v >= v0 && v <= v1 {
				return tl
			}
		}
		return world.TileMissing
	}
	for _, c := range []struct {
		at   float64
		want world.Tile
	}{{grow / 4, world.TileSandExposed}, {grow, world.TileSand}} {
		solid, _ := r.Geometry(c.at)
		if solid.VertexCount() == 0 {
			t.Fatalf("at %.2f s nothing rises", c.at)
		}
		for i := 0; i < solid.VertexCount(); i++ {
			// Tops only: walls are always the inside.
			if solid.Normals[i*3+1] != 1 {
				if got := tileAt(solid, i); got != world.TileSandExposed {
					t.Fatalf("at %.2f s a wall shows tile %d, want %d", c.at, got, world.TileSandExposed)
				}
				continue
			}
			if got := tileAt(solid, i); got != c.want {
				t.Fatalf("at %.2f s a rising top shows tile %d, want %d", c.at, got, c.want)
			}
		}
	}
}
