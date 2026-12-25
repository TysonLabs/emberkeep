package worldgen

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The caverns of #368 part 7.

// Caverns lie under the plots and the fogged land, never under the Heart,
// and never near the surface but for the ways in.
func TestCavernsLieUnderPlotsAndFog(t *testing.T) {
	w := land()
	ways := wayColumns(three)
	carved := map[Kind]int{}
	ore := 0
	eachColumn(2, func(x, z int) {
		kind := three.KindAt(x, z)
		if w.Chunk(x/world.ChunkSize, 0, z/world.ChunkSize) == nil || underCrag(x, z) {
			return // no rock: no land here; or the Keep's own caverns
		}
		for y := 0; y < Lift; y++ {
			switch b := w.At(x, y, z); {
			case b == world.EmberOre:
				ore++
				fallthrough
			case b == world.Air || b.Liquid():
				if kind == Heart || kind == Beyond {
					t.Fatalf("column (%d,%d) of the %v holds %v at y=%d: its rock must be whole", x, z, kind, b, y)
				}
				if y >= caveTop && !ways[[2]int{x, z}] {
					t.Fatalf("column (%d,%d) holds %v at y=%d, over caveTop", x, z, b, y)
				}
				if y < caveBottom {
					t.Fatalf("column (%d,%d) holds %v at y=%d, under caveBottom", x, z, b, y)
				}
				carved[kind]++
			}
		}
	})
	if carved[Plot] == 0 || carved[Fog] == 0 || ore == 0 {
		t.Fatalf("carved blocks by kind %v and %d of ember ore: want caverns under plots and fog, with ore", carved, ore)
	}
}

// What players' hexagons are placed changes no cavern under land that
// exists in both worlds, but for the ways in of the new plot.
func TestCavernsAreTheSameWhateverIsPlaced(t *testing.T) {
	before, after := New(testSeed, 2), three
	old, w := two(), land()
	ways := wayColumns(after)
	eachColumn(2, func(x, z int) {
		if before.KindAt(x, z) == Beyond || ways[[2]int{x, z}] {
			return
		}
		for y := 0; y < caveTop; y++ {
			if a, b := old.At(x, y, z), w.At(x, y, z); a != b {
				t.Fatalf("column (%d,%d) at y=%d is %v with 2 players and %v with 3", x, z, y, a, b)
			}
		}
	})
}

// Water in the rock stays where it is: nothing under it is open, and beside
// it only a waterfall meets the air.
func TestCaveWaterIsHeld(t *testing.T) {
	for _, l := range []Land{three, New(1, 1)} {
		w := land()
		if l != three {
			w = l.Generate()
		}
		c := l.caverns()
		inFall := func(x, z int) bool {
			for _, ch := range c.nearChambers[[2]int{x / world.ChunkSize, z / world.ChunkSize}] {
				for _, f := range ch.falls {
					if f.in(x, z) {
						return true
					}
				}
			}
			return false
		}
		lakes, falls := 0, 0
		const n = world.ChunkSize
		for _, at := range w.StoredChunks() {
			ch := w.Chunk(at[0], at[1], at[2])
			if _, one := ch.Uniform(); one || at[1]*n >= caveTop {
				continue
			}
			for i := range n * n * n {
				lx, ly, lz := i%n, i/(n*n), i/n%n
				if !ch.At(lx, ly, lz).Liquid() {
					continue
				}
				x, y, z := at[0]*n+lx, at[1]*n+ly, at[2]*n+lz
				if w.At(x, y-1, z) == world.Air {
					t.Fatalf("seed %d: water at (%d,%d,%d) is over air", l.Seed, x, y, z)
				}
				if inFall(x, z) {
					falls++
					continue
				}
				lakes++
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					if w.At(x+d[0], y, z+d[1]) == world.Air && !inFall(x+d[0], z+d[1]) {
						t.Fatalf("seed %d: water at (%d,%d,%d) has air beside it", l.Seed, x, y, z)
					}
				}
			}
		}
		if lakes == 0 || falls == 0 {
			t.Errorf("seed %d: %d blocks of lake water and %d of waterfall: want both", l.Seed, lakes, falls)
		}
	}
}

// Waterfalls, like the caverns round them, do not change under existing
// land when another player's plot is placed. Join relies on that to keep
// player changes in columns outside the new plot and its roads.
func TestWaterfallsAreTheSameWhateverIsPlaced(t *testing.T) {
	before := New(12, 16).caverns()
	after := New(12, 17).caverns()
	if len(before.chambers) != len(after.chambers) {
		t.Fatalf("chamber counts are %d before and %d after the join", len(before.chambers), len(after.chambers))
	}
	for i := range before.chambers {
		a, b := before.chambers[i].falls, after.chambers[i].falls
		if len(a) != len(b) {
			t.Fatalf("chamber %d has %d waterfalls before and %d after the join", i, len(a), len(b))
		}
		for j := range a {
			if a[j] != b[j] {
				t.Fatalf("waterfall %d of chamber %d is %+v before and %+v after the join", j, i, a[j], b[j])
			}
		}
	}
}

// Every waterfall pours from a source, a pocket of still water in the rock
// over the roof, into a pool in the floor, so it stays as it is while water
// flows (#388): the top of the fall has still water all round it, the fall
// is falling water, and its foot is in the pool.
func TestWaterfallsHaveASourceAndAPool(t *testing.T) {
	l := New(1, 1)
	w := l.Generate()
	n := 0
	for _, ch := range l.caverns().chambers {
		for _, f := range ch.falls {
			if kind := l.KindAt(f.x, f.z); kind != Plot && kind != Fog {
				continue // this seed-stable fall is not under placed land yet
			}
			n++
			for x := f.x; x < f.x+f.size; x++ {
				for z := f.z; z < f.z+f.size; z++ {
					top := f.top + f.deep - 1
					for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						if b := w.At(x+d[0], top, z+d[1]); b != world.Water {
							t.Fatalf("the fall at (%d,%d) has %v beside its source at (%d,%d,%d)", f.x, f.z, b, x+d[0], top, z+d[1])
						}
					}
					if b := w.At(x, top+1, z); b == world.Air || b.Liquid() {
						t.Fatalf("the source of the fall at (%d,%d) has %v over it", f.x, f.z, b)
					}
					y := top - f.deep + 1
					if b := w.At(x, y-1, z); b != world.Falling {
						t.Fatalf("the fall at (%d,%d) is %v under its source", f.x, f.z, b)
					}
					for w.At(x, y-1, z) == world.Falling {
						y--
					}
					for w.At(x, y-1, z) == world.Water {
						y--
					}
					if y >= f.pool.level {
						t.Fatalf("the fall at (%d,%d) ends at y=%d, over its pool at %d", f.x, f.z, y, f.pool.level)
					}
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no waterfalls")
	}
}

// Ember ore is in the caverns' roofs and floors: every block of it is next
// to their air or water.
func TestEmberOreLinesTheCaverns(t *testing.T) {
	w := land()
	n := 0
	eachColumn(1, func(x, z int) {
		for y := 0; y < Lift; y++ {
			if w.At(x, y, z) != world.EmberOre {
				continue
			}
			n++
			open := false
			for _, d := range [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
				b := w.At(x+d[0], y+d[1], z+d[2])
				open = open || b == world.Air || b.Liquid()
			}
			if !open {
				t.Fatalf("ember ore at (%d,%d,%d) is buried in the rock", x, y, z)
			}
		}
	})
	if n == 0 {
		t.Fatal("no ember ore")
	}
}

// Every plot of a full world has ways in, as a rule. None of them comes
// near a hearth, or under any road a plot can ever have, but deep under
// the ground: with every player placed, every road there can be is
// there.
func TestWaysInKeepClearOfHearthsAndRoads(t *testing.T) {
	for _, seed := range []uint32{1, 2, testSeed} {
		l := New(seed, MaxPlayers)
		g := l.Grid()
		none := 0
		for n := 1; n <= MaxPlayers; n++ {
			h := hexgrid.Old.Place(n)
			ways := l.waysIn(g, h)
			if len(ways) == 0 {
				none++
			}
			cx, cz := g.Centre(h)
			for _, w := range ways {
				x0, z0, x1, z1 := w.reach()
				for x := int(x0); x <= int(x1); x++ {
					for z := int(z0); z <= int(z1); z++ {
						lo, hi := w.carve(x, z, 1)
						if hi <= lo && w.boulder(x, z) == 0 {
							continue
						}
						fx, fz := float64(x)+0.5, float64(z)+0.5
						if l.HexAt(x, z) != h {
							t.Fatalf("seed %d: a way in of %v reaches (%d,%d), out of its plot", seed, h, x, z)
						}
						// Near the ground it keeps clear; deeper, there is
						// rock enough over it.
						top := math.Max(float64(hi), float64(w.boulder(x, z)))
						cover := float64(l.Ground(x, z)) - top
						if d := math.Hypot(fx-cx, fz-cz); d < hearthFlat+hearthEase && cover < 8 {
							t.Fatalf("seed %d: a way in of %v reaches (%d,%d), %.0f blocks from its hearth, %.0f under the ground", seed, h, x, z, d, cover)
						}
						if d, _ := l.road(g, h, fx, fz); d < roadHalfWidth+roadShoulder+1 && cover < 8 {
							t.Fatalf("seed %d: a way in of %v reaches (%d,%d), %.1f blocks from a road, %.0f under the ground", seed, h, x, z, d, cover)
						}
					}
				}
			}
		}
		if none > 2 {
			t.Errorf("seed %d: %d of %d plots have no way in", seed, none, MaxPlayers)
		}
	}
}

// A way in leads from the open air down to the great cavern of its plot:
// the air under the ground joins them.
func TestAWayInLeadsToTheGreatCavern(t *testing.T) {
	l := New(1, 1)
	w := l.Generate()
	g := l.Grid()
	h := hexgrid.Old.Place(1)
	ways := l.WaysIn(h)
	if len(ways) == 0 {
		t.Fatal("plot 1 has no way in")
	}
	gc := l.greatCavern(g, h)
	cx, cz := g.Centre(h)
	target := [3]int{int(gc.x), int(gc.floor) + 1, int(gc.z)}
	if w.At(target[0], target[1], target[2]) != world.Air {
		t.Fatalf("the middle of the great cavern, %v, is %v", target, w.At(target[0], target[1], target[2]))
	}
	for _, way := range ways {
		// Along its floor, each column is at most a step from the one
		// beside it.
		a, b := way[0], way[1]
		steps := 4 * int(math.Hypot(b[0]-a[0], b[2]-a[2]))
		last, lx, lz := -1, 0, 0
		for i := 0; i <= steps; i++ {
			x := int(a[0] + (b[0]-a[0])*float64(i)/float64(steps))
			z := int(a[2] + (b[2]-a[2])*float64(i)/float64(steps))
			if last >= 0 && (x == lx && z == lz || x != lx && z != lz) {
				if x != lx && z != lz {
					last = -1 // a corner: the column beside it comes next time
				}
				continue
			}
			// The floor: air over something, about where the way's
			// floor runs here.
			at := float64(i) / float64(steps)
			y := int(a[1]+(b[1]-a[1])*at) + 4
			for y > 0 && !(w.At(x, y, z) == world.Air && w.At(x, y-1, z) != world.Air) {
				y--
			}
			if last >= 0 && math.Abs(float64(y-last)) > 1 {
				t.Fatalf("the way in from %v steps from %d to %d at (%d,%d)", a, last, y, x, z)
			}
			last, lx, lz = y, x, z
		}
		// The air under the ground, from a little way down it.
		start := [3]int{int(a[0] + (b[0]-a[0])*0.3), 0, int(a[2] + (b[2]-a[2])*0.3)}
		start[1] = int(a[1] + (b[1]-a[1])*0.3)
		for w.At(start[0], start[1], start[2]) != world.Air {
			start[1]++
		}
		seen := map[[3]int]bool{start: true}
		queue := [][3]int{start}
		found := false
		for len(queue) > 0 && !found {
			p := queue[0]
			queue = queue[1:]
			for _, d := range [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
				q := [3]int{p[0] + d[0], p[1] + d[1], p[2] + d[2]}
				if seen[q] || q[1] >= Height(l.Seed, q[0], q[2]) || math.Hypot(float64(q[0])-cx, float64(q[2])-cz) > 150 {
					continue
				}
				if b := w.At(q[0], q[1], q[2]); b != world.Air && !b.Liquid() {
					continue
				}
				seen[q] = true
				found = found || q == target
				queue = append(queue, q)
			}
		}
		if !found {
			t.Errorf("the way in from %v does not lead to the great cavern (%d blocks of air reached)", a, len(seen))
		}
	}
}

// A way's end chamber meets its last steps without opening a drop that
// cannot be walked back up.
func TestWayInMeetsEndChamberWalkably(t *testing.T) {
	l := New(2, 16)
	w := l.Generate()
	h := hexgrid.Old.Place(16)
	ways := l.WaysIn(h)
	if len(ways) == 0 {
		t.Fatal("plot 16 has no way in")
	}
	for _, way := range ways {
		a, b := way[0], way[1]
		steps := 4 * int(math.Hypot(b[0]-a[0], b[2]-a[2]))
		last, lx, lz := -1, 0, 0
		for i := 0; i <= steps; i++ {
			x := int(a[0] + (b[0]-a[0])*float64(i)/float64(steps))
			z := int(a[2] + (b[2]-a[2])*float64(i)/float64(steps))
			if last >= 0 && (x == lx && z == lz || x != lx && z != lz) {
				if x != lx && z != lz {
					last = -1
				}
				continue
			}
			at := float64(i) / float64(steps)
			y := int(a[1]+(b[1]-a[1])*at) + 4
			for y > 0 && !(w.At(x, y, z) == world.Air && w.At(x, y-1, z) != world.Air) {
				y--
			}
			if last >= 0 && math.Abs(float64(y-last)) > 1 {
				t.Fatalf("the way in from %v steps from %d to %d at (%d,%d)", a, last, y, x, z)
			}
			last, lx, lz = y, x, z
		}
	}
}

// A candidate whose descent crosses the Heart-side cavern fade is not a
// way in: the fade cuts its tunnels apart even though both end chambers
// are carved.
func TestCavernDescentStaysOutOfNarrowing(t *testing.T) {
	l := New(69, 4)
	w := l.Generate()
	g := l.Grid()
	h := hexgrid.Old.Place(4)
	cx, cz := g.Centre(h)
	gc := l.greatCavern(g, h)
	target := [3]int{int(gc.x), int(gc.floor) + 1, int(gc.z)}
	ways := l.WaysIn(h)
	if len(ways) == 0 {
		t.Fatal("plot 4 has no way in")
	}
	for _, way := range ways {
		a, b := way[0], way[1]
		start := [3]int{int(a[0] + (b[0]-a[0])*0.3), int(a[1] + (b[1]-a[1])*0.3), int(a[2] + (b[2]-a[2])*0.3)}
		for w.At(start[0], start[1], start[2]) != world.Air {
			start[1]++
		}
		seen := map[[3]int]bool{start: true}
		queue := [][3]int{start}
		found := false
		for len(queue) > 0 && !found {
			p := queue[0]
			queue = queue[1:]
			for _, d := range [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
				q := [3]int{p[0] + d[0], p[1] + d[1], p[2] + d[2]}
				if seen[q] || q[1] >= Height(l.Seed, q[0], q[2]) || math.Hypot(float64(q[0])-cx, float64(q[2])-cz) > 150 {
					continue
				}
				if block := w.At(q[0], q[1], q[2]); block != world.Air && !block.Liquid() {
					continue
				}
				seen[q] = true
				found = q == target
				queue = append(queue, q)
			}
		}
		if !found {
			t.Fatalf("the way in from %v does not lead to the great cavern (%d blocks of air reached)", a, len(seen))
		}
	}
}
