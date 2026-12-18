package build

import (
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// faces are the six faces of the block at hit, each with a point on it a
// little towards the low corner of the face (lean low) or the high corner.
func faces(hit [3]int, high bool) []Face {
	frac := 0.25
	if high {
		frac = 0.75
	}
	var out []Face
	for a := 0; a < 3; a++ {
		for _, s := range []int{1, -1} {
			f := Face{Hit: hit}
			f.Normal[a] = s
			for b := range f.At {
				f.At[b] = float64(hit[b]) + frac
			}
			if s > 0 {
				f.At[a] = float64(hit[a] + 1)
			} else {
				f.At[a] = float64(hit[a])
			}
			out = append(out, f)
		}
	}
	return out
}

func normalAxis(f Face) int {
	a, _ := f.axis()
	return a
}

func TestABrushOfOneIsTheCellInFrontAndTheHitBlock(t *testing.T) {
	hit := [3]int{20, 21, 22}
	for _, high := range []bool{false, true} {
		for _, f := range faces(hit, high) {
			lo, ok := PlaceCorner(f, 1)
			want := [3]int{hit[0] + f.Normal[0], hit[1] + f.Normal[1], hit[2] + f.Normal[2]}
			if !ok || lo != want {
				t.Errorf("place 1 on face %v: %v %v, want %v", f.Normal, lo, ok, want)
			}
			if lo, ok := BreakCorner(f, 1); !ok || lo != hit {
				t.Errorf("break 1 on face %v: %v %v, want the hit block", f.Normal, lo, ok)
			}
		}
	}
}

// TestAPlaceGrowsOutOfTheAimedFace checks every face, size and lean: the
// cube's first layer lies on the face, outside the hit block; across the
// face it holds the hit block's column, centred, leaning towards the point.
func TestAPlaceGrowsOutOfTheAimedFace(t *testing.T) {
	hit := [3]int{20, 21, 22}
	for _, size := range []int{1, 2, 4} {
		for _, high := range []bool{false, true} {
			for _, f := range faces(hit, high) {
				lo, ok := PlaceCorner(f, size)
				if !ok {
					t.Fatalf("face %v refused", f.Normal)
				}
				n := normalAxis(f)
				// The layer next to the face is one step out from the hit block.
				near := lo[n]
				if f.Normal[n] < 0 {
					near = lo[n] + size - 1
				}
				if near != hit[n]+f.Normal[n] {
					t.Errorf("size %d face %v: the near layer is at %d, want %d", size, f.Normal, near, hit[n]+f.Normal[n])
				}
				for a := 0; a < 3; a++ {
					if a == n {
						continue
					}
					want := hit[a] - size/2
					if size%2 == 0 && high {
						want++
					}
					if size == 1 {
						want = hit[a]
					}
					if lo[a] != want {
						t.Errorf("size %d face %v high %v: axis %d starts at %d, want %d", size, f.Normal, high, a, lo[a], want)
					}
					if hit[a] < lo[a] || hit[a] >= lo[a]+size {
						t.Errorf("size %d face %v: the hit block's column is not in the cube", size, f.Normal)
					}
				}
			}
		}
	}
}

func TestABreakDigsIntoTheAimedFace(t *testing.T) {
	hit := [3]int{20, 21, 22}
	for _, size := range []int{1, 2, 4} {
		for _, high := range []bool{false, true} {
			for _, f := range faces(hit, high) {
				lo, ok := BreakCorner(f, size)
				if !ok {
					t.Fatalf("face %v refused", f.Normal)
				}
				n := normalAxis(f)
				// The hit block is the layer at the face, and the rest is behind it.
				for i := 0; i < size; i++ {
					c := hit[n] - f.Normal[n]*i
					if c < lo[n] || c >= lo[n]+size {
						t.Errorf("size %d face %v: layer %d (at %d) is not in the cube from %d", size, f.Normal, i, c, lo[n])
					}
				}
				for a := 0; a < 3; a++ {
					if a == n {
						continue
					}
					if place, _ := PlaceCorner(f, size); lo[a] != place[a] {
						t.Errorf("size %d face %v: across the face a break starts at %d and a place at %d", size, f.Normal, lo[a], place[a])
					}
				}
			}
		}
	}
}

func TestAFaceThatIsNotOneStepIsRefused(t *testing.T) {
	for _, n := range [][3]int{{0, 0, 0}, {1, 1, 0}, {2, 0, 0}, {0, -1, 1}} {
		f := Face{Hit: [3]int{5, 5, 5}, Normal: n}
		if f.Valid() {
			t.Errorf("normal %v is valid", n)
		}
		if _, ok := PlaceCorner(f, 2); ok {
			t.Errorf("place on normal %v", n)
		}
		if _, ok := BreakCorner(f, 2); ok {
			t.Errorf("break on normal %v", n)
		}
	}
	// A point that is not a number leans low and does not panic.
	f := Face{Hit: [3]int{5, 5, 5}, Normal: [3]int{0, 1, 0}, At: [3]float64{math.NaN(), 6, math.Inf(1)}}
	if lo, ok := PlaceCorner(f, 2); !ok || lo != [3]int{4, 6, 5} {
		t.Errorf("a point that is not a number places from %v %v", lo, ok)
	}
}

func TestAPlaceOnTheGridIsNoLongerSnapped(t *testing.T) {
	// The old brush filled the grid cube round the cell in front; on an odd
	// cell that was a cube that did not touch the face.
	w := &world.World{}
	fill(w, 40, 40, 40, 50, 41, 50, world.Stone) // a floor, its top at y 41
	f := Face{Hit: [3]int{45, 40, 45}, Normal: [3]int{0, 1, 0}, At: [3]float64{45.7, 41, 45.7}}
	lo, _ := PlaceCorner(f, 2)
	p := PlanPlace(w, lo, 2, world.Brick, nil)
	if len(p.Cells) != 8 {
		t.Fatalf("planned %d cells, want 8", len(p.Cells))
	}
	for _, c := range p.Cells {
		if c[1] != 41 && c[1] != 42 {
			t.Errorf("cell %v is not in the two layers on the floor", c)
		}
		if c[0] < 45 || c[0] > 46 || c[2] < 45 || c[2] > 46 {
			t.Errorf("cell %v is not by the aimed block, leaning to the point", c)
		}
	}
}

func TestAPlanSaysWhatIsRefused(t *testing.T) {
	w := &world.World{}
	fill(w, 40, 40, 40, 50, 41, 50, world.Stone)
	mine := func(x, y, z int) bool { return x < 46 }
	// Across a border: the cells over it are barred, the rest placed.
	p := PlanPlace(w, [3]int{45, 41, 45}, 2, world.Brick, mine)
	if len(p.Cells) != 4 || len(p.Barred) != 4 || p.Blocked || p.Refused() || !p.Changes() {
		t.Errorf("across a border: %d cells, %d barred, blocked %v", len(p.Cells), len(p.Barred), p.Blocked)
	}
	// Wholly over it: refused.
	p = PlanPlace(w, [3]int{47, 41, 45}, 2, world.Brick, mine)
	if len(p.Cells) != 0 || !p.Refused() || p.Changes() {
		t.Errorf("over the border: %+v", p)
	}
	// Into a body: blocked, and doing it changes nothing.
	body := Box{Min: [3]float64{45.2, 41, 45.2}, Max: [3]float64{45.8, 44, 45.8}}
	p = PlanPlace(w, [3]int{44, 41, 44}, 2, world.Brick, nil, body)
	if !p.Blocked || !p.Refused() || p.Changes() {
		t.Errorf("into a body: %+v", p)
	}
	if e := p.Do(w, world.Brick); e.Changed != 0 || w.At(44, 41, 44) != world.Air {
		t.Errorf("a blocked plan changed %d blocks", e.Changed)
	}
	// Nothing to do is not refused: the cells are full.
	p = PlanPlace(w, [3]int{44, 40, 44}, 1, world.Brick, nil)
	if p.Refused() || p.Changes() {
		t.Errorf("a full cell: %+v", p)
	}
	// A break of what may not be changed is refused; of air, it is not.
	if p := PlanBreak(w, [3]int{47, 40, 45}, 1, mine); !p.Refused() {
		t.Errorf("a break over the border: %+v", p)
	}
	if p := PlanBreak(w, [3]int{44, 45, 44}, 2, nil); p.Refused() || p.Changes() {
		t.Errorf("a break of air: %+v", p)
	}
}

func TestCubesSplitABrushIntoGridCubes(t *testing.T) {
	for _, size := range []int{1, 2, 4} {
		for ox := -3; ox <= 3; ox++ {
			for oy := 0; oy < 4; oy++ {
				lo := [3]int{100 + ox, 50 + oy, 77}
				seen := map[[3]int]int{}
				for _, c := range Cubes(lo, size) {
					if Group(c.Cell, c.Size) != c.Cell {
						t.Fatalf("lo %v size %d: cube %v is not on its grid", lo, size, c)
					}
					cube(c.Cell, c.Size, func(x, y, z int) { seen[[3]int{x, y, z}]++ })
				}
				want := 0
				cube(lo, size, func(x, y, z int) {
					want++
					if seen[[3]int{x, y, z}] != 1 {
						t.Errorf("lo %v size %d: cell %d,%d,%d is in %d cubes", lo, size, x, y, z, seen[[3]int{x, y, z}])
					}
				})
				if len(seen) != want {
					t.Errorf("lo %v size %d: the cubes hold %d cells, want %d", lo, size, len(seen), want)
				}
			}
		}
	}
	// On the grid a brush is one cube, as before.
	if got := Cubes([3]int{8, 4, 12}, 4); !reflect.DeepEqual(got, []Cube{{Cell: [3]int{8, 4, 12}, Size: 4}}) {
		t.Errorf("a brush on the grid splits into %v", got)
	}
}

// TestAServerAskedForTheCubesDoesWhatThePlanDid: a game edits its own copy
// with the plan and asks the server for the grid cubes (Cubes). The
// server's PlaceIf and BreakIf on those must leave the same world.
func TestAServerAskedForTheCubesDoesWhatThePlanDid(t *testing.T) {
	r := rand.New(rand.NewSource(280))
	mine := func(x, y, z int) bool { return x < 66 }
	for i := 0; i < 300; i++ {
		game, server := &world.World{}, &world.World{}
		for n := 0; n < 40; n++ {
			x, y, z := 56+r.Intn(16), 40+r.Intn(16), 56+r.Intn(16)
			game.Set(x, y, z, world.Stone)
			server.Set(x, y, z, world.Stone)
		}
		size := []int{1, 2, 4}[r.Intn(3)]
		lo := [3]int{58 + r.Intn(10), 42 + r.Intn(10), 58 + r.Intn(10)}
		place := r.Intn(2) == 0
		var e Edit
		if place {
			e = PlanPlace(game, lo, size, world.Brick, mine).Do(game, world.Brick)
		} else {
			e = PlanBreak(game, lo, size, mine).Do(game, world.Air)
		}
		total := 0
		for _, c := range Cubes(lo, size) {
			if place {
				total += PlaceIf(server, c.Cell, c.Size, world.Brick, mine).Changed
			} else {
				total += BreakIf(server, c.Cell, c.Size, mine).Changed
			}
		}
		if total != e.Changed {
			t.Fatalf("try %d: the server changed %d blocks, the game %d", i, total, e.Changed)
		}
		for x := 50; x < 80; x++ {
			for y := 36; y < 60; y++ {
				for z := 50; z < 80; z++ {
					if game.At(x, y, z) != server.At(x, y, z) {
						t.Fatalf("try %d: at %d,%d,%d the game has %v and the server %v", i, x, y, z, game.At(x, y, z), server.At(x, y, z))
					}
				}
			}
		}
	}
}
