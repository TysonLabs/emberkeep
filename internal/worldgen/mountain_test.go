package worldgen

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The mountain's hexagon, near the north edge of the world, and the plot at
// its south side, which holds its way in.
var (
	mountainAt   = hexgrid.Hex{Q: 0, R: -5}
	mountainPlot = hexgrid.Hex{Q: 0, R: -4}
)

var mountainLands = []Land{
	New(testSeed, 1).WithMountain(mountainAt), // the plot is fogged land
	New(1, MaxPlayers).WithMountain(mountainAt),
	New(7, hexgrid.Old.Index(mountainPlot)).WithMountain(mountainAt), // its player is the last to join
}

var (
	mountainOnce [3]sync.Once
	mountainMade [3]*world.World
)

// mountainWorld gives the world of mountainLands[i], made once. Do not change it.
func mountainWorld(i int) *world.World {
	mountainOnce[i].Do(func() { mountainMade[i] = mountainLands[i].Generate() })
	return mountainMade[i]
}

// mountainEach calls do for every column of the mountain.
func mountainEach(l Land, do func(x, z int, fx, fz float64)) {
	p := l.Mountain()
	x0, z0, x1, z1 := bounds(l.Grid(), p.Hexes)
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if fx, fz := float64(x)+0.5, float64(z)+0.5; p.In(fx, fz) {
				do(x, z, fx, fz)
			}
		}
	}
}

// TestNoMountainYet holds the game's own zone to no hexagon, and the mountain
// off the Heart, a plot and the other zones.
func TestNoMountainYet(t *testing.T) {
	t.Parallel()
	found := false
	for _, z := range zones.Built().All() {
		if z.ID == mountain.ZoneID {
			found = true
			if len(z.Hexes) != 0 {
				t.Errorf("the mountain has the hexagons %v", z.Hexes)
			}
		}
	}
	if !found {
		t.Errorf("no zone is called %s", mountain.ZoneID)
	}
	l := New(1, MaxPlayers)
	if l.Mountain() != nil || len(l.mountainLand()) != 0 {
		t.Error("a land with no mountain has a plan for it")
	}
	if l.WithMountain(mountainPlot).Mountain() != nil || l.WithMountain(hexgrid.Hex{}).Mountain() != nil {
		t.Error("the mountain lies on a plot or on the Heart")
	}
	for _, l := range []Land{l.WithBog(mountainAt), l.WithMeadow(mountainAt), l.WithCrags(mountainAt), l.WithAmberwood(mountainAt)} {
		if l.WithMountain(mountainAt).Kind(mountainAt) == Mountain {
			t.Error("the mountain lies on another zone")
		}
	}
}

// TestMountainLeavesItsNeighbours holds every column outside the mountain,
// where land was already, to what it is without it, with the plot beside it
// placed and not.
func TestMountainLeavesItsNeighbours(t *testing.T) {
	t.Parallel()
	for i, l := range mountainLands[:2] {
		plain := l.WithMountain()
		with, without := mountainWorld(i), plain.Generate()
		g := l.Grid()
		x0, z0, x1, z1 := bounds(g, plain.Hexes())
		bad := 0
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				h := g.At(float64(x)+0.5, float64(z)+0.5)
				kind := plain.Kind(h)
				if h == mountainAt || kind == Beyond {
					continue
				}
				for y := range world.WorldSizeY {
					a, b := with.At(x, y, z), without.At(x, y, z)
					if a == b || kind == Fog && a == world.Leaves && b == world.Air {
						continue // a tree of the land made round the mountain reaches into the fog
					}
					if bad++; bad < 4 {
						t.Errorf("land %d: (%d, %d, %d) is %v with the mountain and %v without", i, x, y, z, a, b)
					}
				}
			}
		}
	}
}

// TestMountainIsReached walks from the way in, one block up or down at a time
// and three blocks wide, and must come to every site and to the summit gate.
func TestMountainIsReached(t *testing.T) {
	t.Parallel()
	for i, l := range mountainLands {
		w, p := mountainWorld(i), l.Mountain()
		floor := map[[2]int]int{}
		mountainEach(l, func(x, z int, fx, fz float64) {
			if p.Inside(fx, fz) > 1 {
				floor[[2]int{x, z}] = meadowOpen(w, l, x, z)
			}
		})
		fits := func(x, z int) bool {
			y, ok := floor[[2]int{x, z}]
			if !ok || y < 0 {
				return false
			}
			for dx := -1; dx <= 1; dx++ {
				for dz := -1; dz <= 1; dz++ {
					if f, ok := floor[[2]int{x + dx, z + dz}]; !ok || f < 0 || f > y+1 {
						return false
					}
				}
			}
			return true
		}
		in := p.Walks[0]
		start := [2]int{int(in.AX), int(in.AZ) - 6}
		if p.In(in.AX, in.AZ) || !fits(start[0], start[1]) {
			t.Fatalf("land %d: the way in does not start at the border", i)
		}
		seen := map[[2]int]bool{start: true}
		for queue := [][2]int{start}; len(queue) > 0; queue = queue[1:] {
			c := queue[0]
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				n := [2]int{c[0] + d[0], c[1] + d[1]}
				if !seen[n] && fits(n[0], n[1]) && floor[n]-floor[c] <= 1 && floor[c]-floor[n] <= 1 {
					seen[n] = true
					queue = append(queue, n)
				}
			}
		}
		for _, s := range p.Sites {
			if !seen[[2]int{int(s.X), int(s.Z)}] {
				t.Errorf("land %d: %s is not reached", i, s.ID)
			}
		}
		if !seen[[2]int{int(p.X), int(p.Z + mountain.SummitGate + 4)}] {
			t.Errorf("land %d: the summit gate is not reached", i)
		}
	}
}

// mountainStand is a place to stand: a column, the height of the feet, and
// the free room over them.
type mountainStand struct{ x, z, y, room int }

// TestNobodyIsStuckOnTheMountain finds every place a keeper can get to, with
// jumps of two blocks up and falls of any height, over the bridge and under
// it, and must find a way back from each to the way in.
func TestNobodyIsStuckOnTheMountain(t *testing.T) {
	t.Parallel()
	const body, jump = 3, 2
	check := func(l Land, w *world.World) {
		p := l.Mountain()
		at := map[[2]int][]int{} // a column's places
		var all []mountainStand
		mountainEach(l, func(x, z int, _, _ float64) {
			from := -1
			for y := Lift; y < world.WorldSizeY; y++ {
				if w.At(x, y, z).Solid() {
					if from >= 0 && y-from >= body {
						at[[2]int{x, z}] = append(at[[2]int{x, z}], len(all))
						all = append(all, mountainStand{x, z, from, y - from})
					}
					from = -1
				} else if from < 0 && w.At(x, y-1, z).Solid() {
					from = y
				}
			}
			if from >= 0 {
				at[[2]int{x, z}] = append(at[[2]int{x, z}], len(all))
				all = append(all, mountainStand{x, z, from, world.WorldSizeY - from})
			}
		})
		goes := func(a, b mountainStand) bool { // the body passes over the higher of the two
			high := max(a.y, b.y)
			return b.y-a.y <= jump && high+body <= a.y+a.room && high+body <= b.y+b.room
		}
		flood := func(back bool) []bool {
			start := -1
			for _, k := range at[[2]int{int(p.Walks[0].AX), int(p.Walks[0].AZ) - 6}] {
				start = k
			}
			seen := make([]bool, len(all))
			seen[start] = true
			for queue := []int{start}; len(queue) > 0; queue = queue[1:] {
				a := all[queue[0]]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					for _, k := range at[[2]int{a.x + d[0], a.z + d[1]}] {
						if b := all[k]; !seen[k] && (back && goes(b, a) || !back && goes(a, b)) {
							seen[k] = true
							queue = append(queue, k)
						}
					}
				}
			}
			return seen
		}
		there, home := flood(false), flood(true)
		n, bad := 0, 0
		for k, s := range all {
			if there[k] {
				n++
				if !home[k] {
					if bad++; bad < 4 {
						t.Errorf("seed %d: a keeper cannot leave %.0f,%.0f at height %d", l.Seed, float64(s.x)-p.X, float64(s.z)-p.Z, s.y)
					}
				}
			}
		}
		under := at[[2]int{int(p.X), int(p.Z) + 50}]
		if bad > 0 || len(under) < 2 || !there[under[0]] || !there[under[len(under)-1]] {
			t.Errorf("seed %d: %d of %d places have no way back; the ground under the bridge: %v", l.Seed, bad, n, under)
		}
	}

	for i, l := range mountainLands {
		check(l, mountainWorld(i))
	}
	// The battlement and stair posts can close off hollows in the rock.
	for _, seed := range []uint32{0, 2} {
		l := New(seed, 1).WithMountain(mountainAt)
		w := new(world.World)
		l.replaceMountain(w, map[hexgrid.Hex]bool{mountainAt: true})
		check(l, w)
	}
}

// TestMountainSites holds each encounter's ground flat, dry and clear to the sky.
func TestMountainSites(t *testing.T) {
	t.Parallel()
	for i, l := range mountainLands {
		w, p := mountainWorld(i), l.Mountain()
		for _, s := range p.Sites {
			if !l.Open(s.X, s.Z) {
				t.Errorf("land %d: %s is closed to keepers", i, s.ID)
			}
			base := l.Ground(int(s.X), int(s.Z))
			around(s.X, s.Z, s.Radius, func(x, z int, _ float64) {
				if !w.At(x, base-1, z).Solid() {
					t.Errorf("land %d: %s has no floor at %d,%d", i, s.ID, x, z)
				}
				for y := base; y < world.WorldSizeY; y++ {
					if id := w.At(x, y, z); id != world.Air {
						t.Errorf("land %d: %s has %v at %d,%d,%d", i, s.ID, id, x, y, z)
						return
					}
				}
			})
		}
	}
}

// TestMountainWaysAreClear: nothing stands on a way or over it.
func TestMountainWaysAreClear(t *testing.T) {
	t.Parallel()
	for i, l := range mountainLands {
		w, p := mountainWorld(i), l.Mountain()
		mountainEach(l, func(x, z int, fx, fz float64) {
			if d, _, _ := p.WalkDist(fx, fz); d > 0 {
				return
			}
			g := p.At(fx, fz).Ground
			for y := g; y < g+walkRoom; y++ {
				if id := w.At(x, y, z); id != world.Air && !(id == world.Water && p.Inside(fx, fz) < 7) { // a neighbour's pond
					t.Fatalf("land %d: %v at %.0f,%.0f, %d over a way", i, id, fx-p.X, fz-p.Z, y-g)
				}
			}
		})
	}
}

// TestMountainStaysWhenAPlayerJoins: the player of the plot beside it leaves
// the mountain as it was, block for block.
func TestMountainStaysWhenAPlayerJoins(t *testing.T) {
	t.Parallel()
	l := New(3, hexgrid.Old.Index(mountainPlot)-1).WithMountain(mountainAt)
	w := l.Generate()
	next, ok := l.Join(w)
	if !ok || next.Kind(mountainPlot) != Plot || next.Mountain() != l.Mountain() {
		t.Fatal("the mountain changed when a player joined")
	}
	if digest(w) != digest(next.Generate()) {
		t.Error("the joined world is not the world its land makes")
	}
}

// TestMountainIsMade: every block of its own is in it, its peak stands far
// over the land, and the land goes on behind it to the edge of the world.
func TestMountainIsMade(t *testing.T) {
	t.Parallel()
	for i, l := range mountainLands {
		w, p, g := mountainWorld(i), l.Mountain(), l.Grid()
		for _, q := range p.Props {
			if q.Role != mountain.Brazier {
				continue
			}
			x, y, z := int(q.X), int(p.Height(q.X, q.Z)+q.High), int(q.Z)
			if w.At(x, y, z) != world.FireBowl {
				t.Errorf("seed %d: the flame at %v,%v has no bowl", l.Seed, q.X, q.Z)
			}
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if w.At(x+d[0], y, z+d[1]) != world.DragonHorn {
					t.Errorf("seed %d: the bowl at %.1f,%.1f has no horn at %v", l.Seed, q.X-p.X, q.Z-p.Z, d)
				}
			}
		}
		n, top := map[world.BlockID]int{}, 0
		mountainEach(l, func(x, z int, _, _ float64) {
			top = max(top, w.Ceiling(x, z))
			for y := p.Chasm - 4; y < w.Ceiling(x, z); y++ {
				n[w.At(x, y, z)]++
			}
		})
		for b := world.BlockID(world.Basalt); b <= world.AshTuft; b++ {
			if n[b] == 0 {
				t.Errorf("land %d: the mountain has no %v", i, b)
			}
		}
		if top < p.Summit+45 {
			t.Errorf("land %d: the highest peak is %d over the summit gate", i, top-p.Summit)
		}
		for _, o := range mountainAt.Neighbours() {
			if l.Kind(o) == Beyond || !slices.Contains(l.Hexes(), o) {
				t.Errorf("land %d: nothing lies at %v, beside the mountain", i, o)
			}
		}
		// Behind it the fogged land runs to the world's own edge, and a
		// keeper before the summit gate sees the peaks and the gate, not that edge.
		eye := float64(p.Summit) + 3
		for u := -45.0; u <= 45; u += 3 {
			edge := 0
			for x := int(p.X + u); edge < world.WorldSizeZ && w.Ceiling(x, edge) == 0; {
				edge++
			}
			if k := l.Kind(g.At(p.X+u, float64(edge)+0.5)); edge > 2 || k != Fog {
				t.Errorf("land %d: the land behind the mountain ends at z %d (kind %v)", i, edge, k)
			}
			from := p.Z + mountain.SummitGate + 8
			hidden := false
			for z := from; z > 1; z-- {
				s := (from - z) / (from - 1) // along the line from the keeper's eye to the land's edge
				y := eye + (float64(l.Ground(int(p.X+u), 1))-eye)*s
				if w.At(int(p.X+u*s), int(y), int(z)).Solid() {
					hidden = true
				}
			}
			if !hidden {
				t.Errorf("land %d: the edge of the world shows %.0f east of the summit gate", i, u)
			}
		}
	}
}

// TestMountainHeightsAreWhole: no wall of the mountain's own stands at its
// border: the ground there is the neighbour's, to a block or two.
func TestMountainHeightsAreWhole(t *testing.T) {
	t.Parallel()
	for i, l := range mountainLands {
		p := l.Mountain()
		mountainEach(l, func(x, z int, fx, fz float64) {
			if p.Inside(fx, fz) > 1.5 {
				return
			}
			if d, _, _ := p.WalkDist(fx, fz); d < 7 {
				return // the way is cut into the neighbour's hillside
			}
			if d := float64(l.Ground(x, z)) - natural(l.Seed, fx, fz); math.Abs(d) > 4 {
				t.Errorf("land %d: the border at %d,%d is %.1f blocks off the land's own height", i, x, z, d)
			}
		})
	}
}

// TestMountainOnEveryMachine: the digest of the mountains of 40 seeds, the
// same with GOARCH=arm64 and amd64, so that all players get one land. A change
// to the layout changes it: run the test on both before you write the new one.
func TestMountainOnEveryMachine(t *testing.T) {
	t.Parallel()
	const want = "70bb3173d2819568"
	h := fnv.New64a()
	for seed := range uint32(40) {
		l := New(seed, 1).WithMountain(mountainAt)
		p := l.Mountain()
		mountainEach(l, func(x, z int, fx, fz float64) {
			c := p.At(fx, fz)
			fmt.Fprint(h, c.Ground, c.Floor, c.Is, " ")
		})
		for _, s := range p.Sites {
			fmt.Fprint(h, s.ID, int(s.X), int(s.Z), " ")
		}
		for _, w := range p.Walks {
			for s := 0.0; s < w.Length; s += 3 {
				x, z := w.At(s)
				fmt.Fprint(h, int(x), int(z), " ")
			}
		}
		for _, a := range p.Props {
			fmt.Fprint(h, a.Role, int(a.X), int(a.Z), a.DX, a.DZ, " ")
		}
	}
	if got := fmt.Sprintf("%x", h.Sum64()); got != want {
		t.Errorf("the mountains have the digest %s, want %s", got, want)
	}
}

// TestMountainWalkSteps: no way steps more than one block, nor does the way
// in where it crosses the border, with the plot beside it fogged and placed.
// Seed 1 had such a step on a ramp, and seeds 9 and 27271 at the border.
func TestMountainWalkSteps(t *testing.T) {
	t.Parallel()
	for _, seed := range []uint32{1, 9, 11, 27271} {
		for _, players := range []int{1, hexgrid.Old.Index(mountainPlot)} {
			l := New(seed, players).WithMountain(mountainAt)
			p := l.Mountain()
			in := p.Walks[0]
			way := func(x, z int) (int, bool) { // where a keeper walks, or swims in a neighbour's pond
				fx, fz := float64(x)+0.5, float64(z)+0.5
				d, _, _ := p.WalkDist(fx, fz)
				return max(l.Ground(x, z), WaterLevel), d <= 0 && (p.In(fx, fz) || fz < in.AZ)
			}
			for x := int(p.X) - 80; x < int(p.X)+80; x++ {
				for z := int(p.Z) - 80; z < int(p.Z)+80; z++ {
					a, on := way(x, z)
					for _, d := range [2][2]int{{1, 0}, {0, 1}} {
						if b, next := way(x+d[0], z+d[1]); on && next && (a-b > 1 || b-a > 1) {
							t.Errorf("seed %d, %d players: a way steps from %d to %d at %.0f,%.0f", seed, players, a, b, float64(x)-p.X, float64(z)-p.Z)
						}
					}
				}
			}
		}
	}
}

// TestMountainIsTheSameOnEveryCPU: arm64 joins a product and a sum with one
// rounding and amd64 with two, so the plan keeps no number that they differ in
// to its last bit.
func TestMountainIsTheSameOnEveryCPU(t *testing.T) {
	t.Parallel()
	p := New(4, 1).WithMountain(mountainAt).Mountain()
	whole := func(what string, at ...float64) {
		for _, x := range at {
			if x*65536 != math.Trunc(x*65536) {
				t.Errorf("%s holds %v, which is not snapped", what, x)
			}
		}
	}
	for _, s := range p.Sites {
		whole(s.ID, s.X, s.Z, s.Radius)
	}
	for _, w := range p.Walks {
		whole("a walk", w.AX, w.BX, w.BZ, w.AY, w.BY)
	}
	for _, q := range p.Props {
		whole(q.Role, q.X, q.Z, q.Radius, q.High)
	}
}
