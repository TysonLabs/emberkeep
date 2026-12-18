package buildfx

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// cube gives the cells of a side×side×side cube from a corner.
func cube(at [3]int, side int) [][3]int {
	var out [][3]int
	for x := range side {
		for y := range side {
			for z := range side {
				out = append(out, [3]int{at[0] + x, at[1] + y, at[2] + z})
			}
		}
	}
	return out
}

// placed gives a world with a block in the cells.
func placed(cells [][3]int, b world.BlockID) *world.World {
	w := &world.World{}
	for _, c := range cells {
		w.Set(c[0], c[1], c[2], b)
	}
	return w
}

func TestThePopGrowsFromTheStartScaleToWhole(t *testing.T) {
	v := impact.TunedVFX().BuildPop
	if v.StartScale != 0.85 || v.GrowMS != 60 {
		t.Fatalf("build_pop is %+v; the tests below expect the shipped 0.85 over 60 ms", v)
	}
	if s := Scale(0); math.Abs(s-0.85) > 1e-9 {
		t.Errorf("a pop starts at %v, want 0.85", s)
	}
	if s := Scale(0.06); s != 1 {
		t.Errorf("a pop is %v at its end, want 1", s)
	}
	if s := Scale(1); s != 1 {
		t.Errorf("a pop is %v after its end, want 1", s)
	}
	last := Scale(0)
	for ms := 1; ms <= 60; ms++ {
		s := Scale(float64(ms) / 1000)
		if s < last || s > 1 {
			t.Fatalf("the pop is %v at %d ms after %v: it must grow to 1 and no further", s, ms, last)
		}
		last = s
	}
}

// The chunks a place changes are drawn by the pop alone while it grows,
// and by the chunks alone once it is over: never both, never neither.
func TestAPopHoldsItsChunksBackUntilItEnds(t *testing.T) {
	cells := cube([3]int{40, 20, 40}, 2)
	w := placed(cells, world.Stone)
	var p Pops
	if !p.Add(w, cells, 10, nil) {
		t.Fatal("the pop did not start")
	}
	own := [3]int{40 / world.ChunkSize, 20 / world.ChunkSize, 40 / world.ChunkSize}
	far := [3]int{own[0] + 3, own[1], own[2]}
	if now := p.Hold([][3]int{own, far}); len(now) != 1 || now[0] != far {
		t.Fatalf("Hold gave %v to mesh now, want only the chunk no pop covers, %v", now, far)
	}
	if out := p.Release(10.03); len(out) != 0 || p.Len() != 1 {
		t.Fatalf("halfway through, Release gave %v and %d pops: the pop must go on holding", out, p.Len())
	}
	if g := p.Geometry(10.03); g.VertexCount() == 0 {
		t.Fatal("the pop drew nothing while it held its chunk: a gap")
	}
	out := p.Release(10.06)
	if len(out) != 1 || out[0] != own || p.Len() != 0 {
		t.Fatalf("at its end Release gave %v and left %d pops, want %v and none", out, p.Len(), own)
	}
	if g := p.Geometry(10.06); g.VertexCount() != 0 {
		t.Fatal("the pop still draws as its chunk is meshed again: drawn twice")
	}
	if out := p.Release(11); len(out) != 0 {
		t.Fatalf("a chunk was given back twice: %v", out)
	}
}

// Two placements can land in the same chunk less than grow_ms apart (two
// separate clicks at the game's 120 fps). The first placed block must keep
// drawing after its own pop ends while the second still holds their old
// chunk mesh, or it disappears for the rest of the second pop.
func TestOverlappingPopsFinishTogether(t *testing.T) {
	first := [][3]int{{40, 20, 40}}
	second := [][3]int{{41, 20, 40}}
	w := placed(append(append([][3]int(nil), first...), second...), world.Stone)
	var p Pops
	p.Add(w, first, 10, nil)
	p.Add(w, second, 10.03, nil)
	own := [3]int{40 / world.ChunkSize, 20 / world.ChunkSize, 40 / world.ChunkSize}
	if now := p.Hold([][3]int{own}); len(now) != 0 {
		t.Fatalf("the shared chunk was not held: %v", now)
	}
	if out := p.Release(10.06); len(out) != 0 || p.Len() != 2 {
		t.Fatalf("when the first pop ended, Release gave %v and left %d pops; both must stay until the newer pop ends", out, p.Len())
	}
	if g := p.Geometry(10.06); g.VertexCount() != 2*6*6 {
		t.Fatalf("while the newer pop held the old mesh, the two placed blocks drew %d corners, want %d", g.VertexCount(), 2*6*6)
	}
	if out := p.Release(10.09); len(out) != 1 || out[0] != own || p.Len() != 0 {
		t.Fatalf("when both pops ended, Release gave %v and left %d pops, want %v and none", out, p.Len(), own)
	}
}

func TestEndingThePopsGivesTheirChunksBackAtOnce(t *testing.T) {
	cells := cube([3]int{40, 20, 40}, 1)
	var p Pops
	p.Add(placed(cells, world.Planks), cells, 0, nil)
	own := [3]int{40 / world.ChunkSize, 20 / world.ChunkSize, 40 / world.ChunkSize}
	p.Hold([][3]int{own})
	p.End()
	if now := p.Hold([][3]int{own}); len(now) != 1 {
		t.Fatalf("after End a chunk is still held: %v", now)
	}
	if out := p.Release(0.001); len(out) != 1 || out[0] != own {
		t.Fatalf("after End Release gave %v, want the chunk held before, %v", out, own)
	}
	if g := p.Geometry(0.001); g.VertexCount() != 0 {
		t.Fatal("an ended pop still draws")
	}
}

func TestAPopOnAChunkBorderHoldsTheChunkNextDoor(t *testing.T) {
	c := [3]int{world.ChunkSize, 20, 5} // the first cell of a chunk, along x
	var p Pops
	p.Add(placed([][3]int{c}, world.Stone), [][3]int{c}, 0, nil)
	next := [3]int{0, 20 / world.ChunkSize, 0}
	if now := p.Hold([][3]int{next}); len(now) != 0 {
		t.Fatal("the chunk next door, whose face against the placed block goes, was meshed during the pop")
	}
}

func TestAPopDrawsOnlyTheOuterFacesScaledAboutItsMiddle(t *testing.T) {
	cells := cube([3]int{40, 20, 40}, 2)
	var p Pops
	p.Add(placed(cells, world.Stone), cells, 0, nil)
	g := p.Geometry(0)
	if want := 6 * 4 * 6; g.VertexCount() != want { // 6 sides of 4 faces, 6 corners each
		t.Fatalf("a 2x2x2 pop has %d corners, want %d: only the outside shows", g.VertexCount(), want)
	}
	lo, hi := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	for i := 0; i < len(g.Positions); i += 3 {
		lo, hi = min(lo, g.Positions[i]), max(hi, g.Positions[i])
	}
	if math.Abs(float64(lo)-(41-0.85)) > 1e-4 || math.Abs(float64(hi)-(41+0.85)) > 1e-4 {
		t.Errorf("at its start the pop spans x %v to %v, want 85%% of 40 to 42 about 41", lo, hi)
	}
}

func TestNothingPopsWithoutAGrowTime(t *testing.T) {
	v := impact.TunedVFX()
	defer impact.UseVFX(v)
	off := v
	off.BuildPop.GrowMS = 0
	impact.UseVFX(off)
	cells := cube([3]int{40, 20, 40}, 1)
	var p Pops
	if p.Add(placed(cells, world.Stone), cells, 0, nil) {
		t.Fatal("a pop started with grow_ms 0")
	}
}

func TestAPopLeavesOutAirAndRepeats(t *testing.T) {
	cells := [][3]int{{40, 20, 40}, {40, 20, 40}, {41, 20, 40}}
	w := placed(cells[:1], world.Stone) // 41 stays air
	var p Pops
	p.Add(w, cells, 0, nil)
	if g := p.Geometry(0); g.VertexCount() != 6*6 {
		t.Fatalf("one placed block drew %d corners, want %d", g.VertexCount(), 6*6)
	}
}

func TestABreakThrowsUpBitsOfTheBlock(t *testing.T) {
	q := impact.CurrentQuality()
	defer impact.SetQuality(q)
	cells := cube([3]int{40, 20, 40}, 2)
	for _, b := range []world.BlockID{world.Stone, world.Planks} {
		h, ok := BreakHit(cells, b, 7)
		if !ok {
			t.Fatalf("no hit for a break of %v", b)
		}
		if h.Move != impact.MoveBuildBreak || h.Ground(41, 41) != b {
			t.Fatalf("the break's hit is move %v of block %v, want build_break of %v", h.Move, h.Ground(41, 41), b)
		}
		if h.At != [3]float64{41, 20, 41} || len(h.Shape.Squares) != 4 {
			t.Fatalf("the bits come from %v over %d squares, want the middle of the bottom, 41,20,41, over 4", h.At, len(h.Shape.Squares))
		}
		impact.SetQuality(impact.High)
		var e impact.Effects
		e.Emit(h)
		e.Pass(0.05) // past the longest delay
		if n, _, _ := e.Counts(); n < 6 || n > 10 {
			t.Errorf("a break of %v threw %d bits, want 6 to 10", b, n)
		}
		impact.SetQuality(impact.EffectsOff)
		var off impact.Effects
		off.Emit(h)
		off.Pass(0.05)
		if n, _, _ := off.Counts(); n != 0 {
			t.Errorf("with the effects off a break threw %d bits", n)
		}
	}
	if _, ok := BreakHit(nil, world.Stone, 1); ok {
		t.Error("a break of no cells threw bits")
	}
	if _, ok := BreakHit(cells, world.Air, 1); ok {
		t.Error("a break of air threw bits")
	}
}
