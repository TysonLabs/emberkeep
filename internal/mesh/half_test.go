package mesh

import (
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// noisy fills a box with blocks whose cubes are of four types, or gone
// where share says, in noise that is the same every time.
func noisy(w *world.World, lo, hi [3]int, gone float64) {
	r := rand.New(rand.NewSource(7))
	types := []world.BlockID{world.Planks, world.Brick, world.Stone, world.Plaster}
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				c := new(world.Cubes)
				for i := range c {
					if r.Float64() >= gone {
						c[i] = types[r.Intn(4)]
					}
				}
				w.PutCubes(x, y, z, c)
			}
		}
	}
}

// Options.Apart moves the faces of the blocks with a Part out of Opaque, to
// the part of their cell, and changes none of them where every cell round is
// drawn with every small cube.
func TestPartedBlocksComeApartByCell(t *testing.T) {
	w := new(world.World)
	noisy(w, [3]int{36, 36, 36}, [3]int{39, 39, 39}, 0.3) // inside one cell
	noisy(w, [3]int{52, 36, 36}, [3]int{53, 37, 37}, 0)
	w.Set(40, 36, 36, world.Stone)
	w.Set(42, 36, 36, world.Torch)
	for _, plain := range []bool{true, false} {
		all, apart := BuildWith(w, 1, 1, 1, Options{Plain: plain}), BuildWith(w, 1, 1, 1, Options{Plain: plain, Apart: true})
		n := apart.Opaque.VertexCount()
		for i := range apart.Parted {
			got, half := apart.Parted[i].VertexCount(), apart.Coarse[i].VertexCount()
			if want := i == DressedPart(4, 4, 4) || i == DressedPart(20, 4, 4); (got > 0) != want || (half > 0) != want {
				t.Errorf("part %d has %d and %d vertices", i, got, half)
			}
			n += got
		}
		if n != all.Opaque.VertexCount() {
			t.Errorf("%d vertices apart, %d together", n, all.Opaque.VertexCount())
		}
		if all.Empty() || apart.Empty() || !new(ChunkMesh).Empty() {
			t.Error("Empty is wrong")
		}
		if !reflect.DeepEqual(apart, BuildWith(w, 1, 1, 1, Options{Plain: plain, Apart: true})) {
			t.Error("the same world gives another mesh")
		}
	}
	only := new(world.World)
	noisy(only, [3]int{36, 36, 36}, [3]int{37, 37, 37}, 0.3)
	if m := BuildWith(only, 1, 1, 1, Options{Apart: true}); m.Empty() {
		t.Error("a chunk with one mixed block is empty")
	}
}

// A half-fine cube is of the type most of its eight are, and is there from
// two on.
func TestHalfFineness(t *testing.T) {
	w := new(world.World)
	c := new(world.Cubes)
	set := func(x, y, z int, b world.BlockID) { *c.At(x, y, z) = b }
	for i := range 8 { // three of brick, five of planks
		b := world.Planks
		if i < 3 {
			b = world.Brick
		}
		set(i&1, i>>1&1, i>>2, b)
	}
	for y := range world.Parts { // a post one cube thick
		set(6, y, 6, world.Timber)
	}
	set(4, 0, 0, world.Stone) // a knob
	w.PutCubes(40, 40, 40, c)
	h := halfOf(w.At(40, 40, 40), w.PartAt(40, 40, 40))
	for y := range halfSide {
		for z := range halfSide {
			for x := range halfSide {
				want := world.Air
				switch {
				case x == 0 && y == 0 && z == 0:
					want = world.Planks
				case x == 3 && z == 3:
					want = world.Timber
				}
				if got := h.at(x, y, z); got != want {
					t.Errorf("cube %d %d %d is %v, want %v", x, y, z, got, want)
				}
			}
		}
	}
	if got := commonest([]world.BlockID{world.Stone, world.Brick, world.Brick, world.Stone}); got != min(world.Stone, world.Brick) {
		t.Errorf("a tie gives %v", got)
	}
}

// Whichever cells are drawn at half fineness, no face is missing: from
// every open small cube, a look at a cube that is there meets a face. It
// is held at the border of two cells, both ways, for blocks full of holes.
func TestHalfAndWholeFinenessCloseAgainstEachOther(t *testing.T) {
	w := new(world.World)
	noisy(w, [3]int{46, 40, 40}, [3]int{50, 44, 44}, 0.75) // cells meet at x 48
	apart := BuildWith(w, 1, 1, 1, Options{Plain: true, Apart: true})
	left, right := DressedPart(15, 8, 8), DressedPart(16, 8, 8)
	const n = world.Parts
	for _, coarse := range [][2]bool{{false, false}, {false, true}, {true, false}, {true, true}} {
		// there tells whether the small cube at p, in small cubes of the
		// world, is there as its cell is drawn.
		there := func(p [3]int) bool {
			b := [3]int{p[0] / n, p[1] / n, p[2] / n}
			q := w.PartAt(b[0], b[1], b[2])
			if q == nil {
				return w.At(b[0], b[1], b[2]).Opaque()
			}
			if side := b[0] >= 48; coarse[map[bool]int{false: 0, true: 1}[side]] {
				return halfOf(w.At(b[0], b[1], b[2]), q).at(p[0]%n/2, p[1]%n/2, p[2]%n/2) != world.Air
			}
			return q.Has(p[0]%n, p[1]%n, p[2]%n)
		}
		type face struct {
			at   [3]int // the small cube in front of it
			side int
		}
		drawn := map[face]bool{}
		for k, part := range [2]int{left, right} {
			m := &apart.Parted[part]
			if coarse[k] {
				m = &apart.Coarse[part]
			}
			for v := 0; v < m.VertexCount(); v += 6 {
				lo, hi := vec{1e9, 1e9, 1e9}, vec{-1e9, -1e9, -1e9}
				for i := v; i < v+6; i++ {
					for a := range lo {
						lo[a], hi[a] = min(lo[a], m.Positions[i*3+a]), max(hi[a], m.Positions[i*3+a])
					}
				}
				var from, to [3]int
				side := -1
				for i := range sides {
					if sides[i].normal == (vec{m.Normals[v*3], m.Normals[v*3+1], m.Normals[v*3+2]}) {
						side = i
					}
				}
				for a := range from {
					from[a] = int(math.Round(float64(lo[a]*n))) + world.ChunkSize*n
					to[a] = int(math.Round(float64(hi[a]*n))) + world.ChunkSize*n
					if from[a] == to[a] {
						if sides[side].normal[a] < 0 {
							from[a]--
						}
						to[a] = from[a] + 1
					}
				}
				for y := from[1]; y < to[1]; y++ {
					for z := from[2]; z < to[2]; z++ {
						for x := from[0]; x < to[0]; x++ {
							drawn[face{[3]int{x, y, z}, side}] = true
						}
					}
				}
			}
		}
		missing := 0
		for x := 46 * n; x < 50*n; x++ {
			for y := 40 * n; y < 44*n; y++ {
				for z := 40 * n; z < 44*n; z++ {
					if !there([3]int{x, y, z}) {
						continue
					}
					for i := range sides {
						o := sides[i].offset
						front := [3]int{x + o[0], y + o[1], z + o[2]}
						if !there(front) && !drawn[face{front, i}] {
							missing++
						}
					}
				}
			}
		}
		if missing > 0 {
			t.Errorf("coarse %v: %d faces are missing", coarse, missing)
		}
	}
}

// A chunk that is stopped gives nothing, and one that is not is whole.
func TestAChunkCanBeStopped(t *testing.T) {
	w := new(world.World)
	noisy(w, [3]int{36, 36, 36}, [3]int{40, 40, 40}, 0)
	asked := 0
	count := Options{Stop: func() bool { asked++; return false }}
	if m := BuildWith(w, 1, 1, 1, count); m == nil || !reflect.DeepEqual(m, BuildLit(w, 1, 1, 1)) {
		t.Fatal("a chunk nobody stopped is not whole")
	}
	for _, at := range []int{1, asked / 2, asked} {
		n := 0
		if BuildWith(w, 1, 1, 1, Options{Stop: func() bool { n++; return n >= at }}) != nil {
			t.Errorf("stopped at question %d of %d, it gives a mesh", at, asked)
		}
	}
	stopped := func(w *world.World, cx, cy, cz int) *ChunkMesh { return nil }
	for r := range BuildAsyncWith(t.Context(), w, [][3]int{{1, 1, 1}}, 1, stopped) {
		t.Errorf("a stopped chunk came as %+v", r)
	}
}

// The budget of docs/fine-building.md: a plot of 11,060 blocks of noise is at most
// 300,000 faces at half fineness. It is measured on a house of
// TestWhatAPlotCosts, of which a plot has 20.
func TestAPlotOfNoiseIsWithinItsFacesFromAfar(t *testing.T) {
	w := new(world.World)
	r := rand.New(rand.NewSource(3))
	types := []world.BlockID{world.Planks, world.Brick, world.Stone, world.Plaster}
	blocks := 0
	for i := range 13 * 13 * 9 {
		x, y, z := i%13, i/169, i/13%13
		if x > 0 && x < 12 && z > 0 && z < 12 && y < 8 && y != 4 {
			continue
		}
		c := new(world.Cubes)
		for k := range c {
			c[k] = types[r.Intn(4)]
		}
		w.PutCubes(40+x, 40+y, 40+z, c)
		blocks++
	}
	m := BuildWith(w, 1, 1, 1, Options{Apart: true})
	near, far := 0, 0
	for i := range m.Parted {
		near += m.Parted[i].VertexCount() / 6
		far += m.Coarse[i].VertexCount() / 6
	}
	plot := far * 11060 / blocks
	t.Logf("%d blocks: %.1f faces a block near by, %.1f from afar: %d a plot", blocks, float64(near)/float64(blocks), float64(far)/float64(blocks), plot)
	if plot > 300_000 {
		t.Errorf("a plot of noise is %d faces from afar, over 300,000", plot)
	}
}
