package worldgen

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// amberPreviewAt is the preview's wood: three hexagons that all touch, none
// of which can ever be a plot. amberCragsAt touches it. The two after that
// are apart from both.
var (
	amberPreviewAt = []hexgrid.Hex{{Q: 3, R: 1}, {Q: 4, R: 0}, {Q: 4, R: -1}}
	amberCragsAt   = []hexgrid.Hex{{Q: 1, R: 3}, {Q: 2, R: 2}, {Q: 2, R: 3}}
	amberMeadowAt  = hexgrid.Hex{Q: 4, R: -2}
	amberBogAt     = hexgrid.Hex{Q: 5, R: -3}
)

var amberLands = []Land{
	New(testSeed, 1).WithAmberwood(amberPreviewAt...),
	New(1, 2).WithCrags(amberCragsAt...).WithAmberwood(amberPreviewAt...),
	New(7, 3).WithAmberwood(hexgrid.Old.Place(4), hexgrid.Old.Place(5)), // beside a plot
	New(5, 1).WithAmberwood(hexgrid.Hex{Q: 4, R: -2}),
}

var (
	amberOnce [4]sync.Once
	amberMade [4]*world.World
)

// amberWorld gives the world of amberLands[i], made once. Do not change it.
func amberWorld(i int) *world.World {
	amberOnce[i].Do(func() { amberMade[i] = amberLands[i].Generate() })
	return amberMade[i]
}

// TestNoAmberwoodYet holds the game's own zone to no hexagons: its final
// ones, [1, -3], [2, -3] and [1, -4], are the Heart's and a player's until
// #549 makes the Heart smaller, and the wood is never made over the Heart, a
// plot or another zone.
func TestNoAmberwoodYet(t *testing.T) {
	t.Parallel()
	found := false
	for _, z := range zones.Built().All() {
		if z.ID == amberwood.ZoneID {
			found = true
			if len(z.Hexes) != 0 {
				t.Errorf("the wood has the hexagons %v", z.Hexes)
			}
		}
	}
	if !found {
		t.Errorf("no zone is called %s", amberwood.ZoneID)
	}
	l := New(1, 18)
	if l.Amberwood() != nil || len(l.amberLand()) != 0 {
		t.Error("a land with no wood has a plan for it")
	}
	final := []hexgrid.Hex{{Q: 1, R: -3}, {Q: 2, R: -3}, {Q: 1, R: -4}}
	if l := l.WithAmberwood(final...); l.Amberwood() != nil || !slices.Equal(l.Hexes(), New(1, 18).Hexes()) {
		t.Error("the wood lies over the Heart or a plot")
	}
	l = New(1, 4).WithBog(amberBogAt).WithMeadow(amberMeadowAt).WithCrags(amberCragsAt[0])
	for _, h := range []hexgrid.Hex{hexgrid.Old.Place(1), amberBogAt, amberMeadowAt, amberCragsAt[0]} {
		if l := l.WithAmberwood(h); l.Kind(h) == Amberwood {
			t.Errorf("the wood lies on %v, which is another's", h)
		}
	}
}

// TestAmberwoodLeavesItsNeighbours holds every column outside the wood,
// where land was already, to what it is without it: the crags beside it too.
func TestAmberwoodLeavesItsNeighbours(t *testing.T) {
	t.Parallel()
	l := amberLands[1]
	plain := l.WithAmberwood()
	with, without := amberWorld(1), plain.Generate()
	if l.Crags() != plain.Crags() {
		t.Error("the crags' plan changed")
	}
	g := l.Grid()
	x0, z0, x1, z1 := bounds(g, l.Hexes())
	bad := 0
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			h := g.At(float64(x)+0.5, float64(z)+0.5)
			kind := plain.Kind(h)
			if l.Kind(h) == Amberwood || kind == Beyond {
				continue
			}
			for y := range world.WorldSizeY {
				a, b := with.At(x, y, z), without.At(x, y, z)
				if a == b || kind == Fog && a == world.Leaves && b == world.Air {
					continue // a tree of the land made behind the wood reaches into the fog
				}
				if bad++; bad < 4 {
					t.Errorf("(%d, %d, %d) is %v with the wood and %v without", x, y, z, a, b)
				}
			}
		}
	}
}

// TestAmberwoodIsReached walks in the made world from each way in, one block up
// or down at a time and three blocks wide, and must come to every site.
func TestAmberwoodIsReached(t *testing.T) {
	t.Parallel()
	for i, l := range amberLands {
		w, p, g := amberWorld(i), l.Amberwood(), l.Grid()
		x0, z0, x1, z1 := bounds(g, p.Hexes)
		floor := map[[2]int]int{}
		for x := x0 - 12; x < x1+12; x++ {
			for z := z0 - 12; z < z1+12; z++ {
				if l.Kind(g.At(float64(x)+0.5, float64(z)+0.5)) != Beyond {
					floor[[2]int{x, z}] = meadowOpen(w, l, x, z)
				}
			}
		}
		fits := func(x, z int) bool {
			y, ok := floor[[2]int{x, z}]
			if !ok || y < 0 {
				return false
			}
			if fx, fz := float64(x)+0.5, float64(z)+0.5; !p.In(fx, fz) || p.Inside(fx, fz) < 4 {
				return true // the neighbour's hillside: a keeper's width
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
		doors, fromCrags := 0, false
		for _, k := range p.Walks {
			if p.In(k.AX, k.AZ) {
				continue
			}
			doors++
			fromCrags = fromCrags || l.inCrags(g.At(k.AX, k.AZ))
			start := [2]int{int(k.AX), int(k.AZ)}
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
					t.Errorf("land %d: %s is not reached from the way in at (%.0f, %.0f)", i, s.ID, k.AX, k.AZ)
				}
			}
		}
		if doors == 0 || fromCrags != (i == 1) {
			t.Errorf("land %d: %d ways in, one of them from the crags: %v", i, doors, fromCrags)
		}
	}
}

// TestAmberwoodSites holds each encounter's ground flat, dry and clear to the
// sky, so the owlbear (2.5 blocks wide, 3.3 tall) and the treant (3 wide, 3.6
// tall) have all of theirs, to its edge.
func TestAmberwoodSites(t *testing.T) {
	t.Parallel()
	for i, l := range amberLands {
		w, p := amberWorld(i), l.Amberwood()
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
			if s.Role == amberwood.Arena && s.Radius < 3*2.6 || s.Role == amberwood.Roam && s.Radius < 3*3 {
				t.Errorf("%s is too narrow at %.0f", s.ID, s.Radius)
			}
		}
	}
}

// TestAmberwoodPathsAreClear: nothing stands on a path or over it.
func TestAmberwoodPathsAreClear(t *testing.T) {
	t.Parallel()
	for i, l := range amberLands {
		w, p := amberWorld(i), l.Amberwood()
		x0, z0, x1, z1 := bounds(l.Grid(), p.Hexes)
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				fx, fz := float64(x)+0.5, float64(z)+0.5
				if !p.In(fx, fz) {
					continue
				}
				c := p.At(fx, fz)
				if !c.Path {
					continue
				}
				for y := c.Ground; y < c.Ground+walkRoom; y++ {
					if id := w.At(x, y, z); id != world.Air && !(id == world.Water && y < WaterLevel && p.Inside(fx, fz) < 20) { // a neighbour's pond
						t.Fatalf("land %d: %v at %d,%d,%d over a path", i, id, x, y, z)
					}
				}
			}
		}
	}
}

// TestAmberwoodStayWhenAPlayerJoins: a new player's land leaves the wood as
// it was.
func TestAmberwoodStayWhenAPlayerJoins(t *testing.T) {
	t.Parallel()
	l := New(3, 1).WithCrags(amberCragsAt...).WithAmberwood(amberPreviewAt...)
	w := l.Generate()
	next, ok := l.Join(w)
	if !ok || next.Amberwood() != l.Amberwood() || next.Crags() != l.Crags() {
		t.Fatal("the wood or the crags changed when a player joined")
	}
	if digest(w) != digest(next.Generate()) {
		t.Error("the joined world is not the world its land makes")
	}
}

// TestAmberwoodIsMade: every block of the wood's own is in it, and the land
// goes on behind it.
func TestAmberwoodIsMade(t *testing.T) {
	t.Parallel()
	for i, l := range amberLands {
		w, p, g := amberWorld(i), l.Amberwood(), l.Grid()
		n := map[world.BlockID]int{}
		x0, z0, x1, z1 := bounds(g, p.Hexes)
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				if !p.In(float64(x)+0.5, float64(z)+0.5) {
					continue
				}
				for y := p.Base - 6; y < p.Base+50; y++ {
					n[w.At(x, y, z)]++
				}
			}
		}
		for b := world.BlockID(world.AmberLitter); b <= world.AmberFern; b++ {
			if n[b] == 0 {
				t.Errorf("land %d: the wood has no %v", i, b)
			}
		}
		for _, h := range p.Hexes {
			for _, o := range h.Neighbours() {
				if l.Kind(o) == Beyond || !slices.Contains(l.Hexes(), o) {
					t.Errorf("land %d: nothing lies at %v, beside the wood's %v", i, o, h)
				}
			}
		}
	}
}

// TestAmberwoodBridges: under the middle of a bridge there is air, and water
// or a bed below, and its deck is whole.
func TestAmberwoodBridges(t *testing.T) {
	t.Parallel()
	for i, l := range amberLands {
		w, p, g := amberWorld(i), l.Amberwood(), l.Grid()
		open := 0
		x0, z0, x1, z1 := bounds(g, p.Hexes)
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				fx, fz := float64(x)+0.5, float64(z)+0.5
				if !p.In(fx, fz) {
					continue
				}
				c := p.At(fx, fz)
				if !c.Bridge {
					continue
				}
				for y := c.Ground - bridgeDeck; y < c.Ground; y++ {
					if !w.At(x, y, z).Solid() {
						t.Fatalf("land %d: a hole in a bridge at %d,%d,%d", i, x, y, z)
					}
				}
				if c.Brook && w.At(x, c.Bed, z) != world.Water {
					t.Fatalf("land %d: no brook under the bridge at %d,%d", i, x, z)
				}
				if w.At(x, c.Ground-bridgeDeck-1, z) == world.Air {
					open++
				}
			}
		}
		if open < 40 {
			t.Errorf("land %d: only %d columns are open under the bridges", i, open)
		}
	}
}

// TestAmberwoodHeightsAreWhole: no wall of the wood's own stands at their
// border: the ground there is the neighbour's, to a block or two.
func TestAmberwoodHeightsAreWhole(t *testing.T) {
	t.Parallel()
	for i, l := range amberLands {
		p, g := l.Amberwood(), l.Grid()
		x0, z0, x1, z1 := bounds(g, p.Hexes)
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				fx, fz := float64(x)+0.5, float64(z)+0.5
				if !p.In(fx, fz) || p.Inside(fx, fz) > 1.5 {
					continue
				}
				if walk, _, _ := p.WalkDist(fx, fz); walk < amberwood.WalkHalf+8 {
					continue // a path is cut into the neighbour's hillside
				}
				if d := float64(l.Ground(x, z)) - natural(l.Seed, fx, fz); math.Abs(d) > 3 {
					t.Errorf("land %d: the border at %d,%d is %.1f blocks off the land's own height", i, x, z, d)
				}
			}
		}
	}
}

// amberPlansOf are the woods of one seed: the preview's three hexagons, two
// beside a plot, one, and the three where the zone is to lie, which only a
// plan can have before #549 makes the Heart smaller.
func amberPlansOf(seed uint32) []*amberwood.Plan {
	l := New(seed, 1)
	final := []hexgrid.Hex{{Q: 1, R: -3}, {Q: 2, R: -3}, {Q: 1, R: -4}}
	return []*amberwood.Plan{
		l.WithAmberwood(amberPreviewAt...).Amberwood(),
		New(seed, 3).WithAmberwood(hexgrid.Old.Place(4), hexgrid.Old.Place(5)).Amberwood(),
		l.WithAmberwood(amberMeadowAt).Amberwood(),
		amberwood.New(seed, l.Grid(), final, func(h hexgrid.Hex) bool { return h.Ring() < 3 }, func(x, z float64) float64 {
			return natural(seed, x, z)
		}, WaterLevel+beachHeight+amberwood.HollowDeep+2),
	}
}

// TestAmberwoodSteps: on the generator's own hills no path steps more than
// one block, along it, onto a site, over a bridge or at the border. The land
// beside the wood has a few steps of two of its own, so one of the five
// columns of a way in may have one.
func TestAmberwoodSteps(t *testing.T) {
	t.Parallel()
	for seed := range uint32(40) {
		for i, p := range amberPlansOf(seed) {
			amberSteps(t, seed, i, p)
		}
	}
}

func amberSteps(t *testing.T, seed uint32, which int, p *amberwood.Plan) {
	t.Helper()
	type at = [2]int
	step := func(a, b int) bool { return a-b > 1 || b-a > 1 }
	ground := func(k at) (y int, on, in bool) {
		x, z := float64(k[0])+0.5, float64(k[1])+0.5
		if !p.In(x, z) {
			return Height(seed, k[0], k[1]), true, false
		}
		c := p.At(x, z)
		return c.Ground, c.Path || p.SiteDist(x, z) <= 0, true
	}
	seen := map[at]bool{}
	for _, w := range p.Walks {
		across := map[at]bool{}
		for s := 0.0; s < w.Length; s++ {
			x, z := w.At(s)
			for dx := -3; dx <= 3; dx++ {
				for dz := -3; dz <= 3; dz++ {
					k := at{int(x) + dx, int(z) + dz}
					if seen[k] {
						continue
					}
					seen[k] = true
					y, on, in := ground(k)
					if !on || !in {
						continue
					}
					for _, d := range []at{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						n, also, inside := ground(at{k[0] + d[0], k[1] + d[1]})
						if also && step(y, n) {
							if !inside {
								across[k] = true
								continue
							}
							t.Errorf("seed %d, wood %d: a path steps from %d to %d at %v", seed, which, y, n, k)
						}
					}
				}
			}
		}
		if len(across) > 1 {
			t.Errorf("seed %d, wood %d: a way in steps two blocks at the border: %v", seed, which, across)
		}
	}
}

// TestAmberwoodOnEveryMachine: the digest of the woods of 40 seeds, the same
// with GOARCH=arm64 and amd64, so that all players get one land. A change to
// the layout changes it: run the test on both before you write the new one.
func TestAmberwoodOnEveryMachine(t *testing.T) {
	t.Parallel()
	const want = "4ddb129a183106d6"
	h := fnv.New64a()
	for seed := range uint32(40) {
		for _, p := range amberPlansOf(seed) {
			for _, w := range p.Walks {
				for s := 0.0; s < w.Length; s += 3 {
					x, z := w.At(s)
					fmt.Fprint(h, int(x), int(z), " ")
					if p.In(x, z) {
						fmt.Fprint(h, p.At(math.Floor(x)+0.5, math.Floor(z)+0.5).Ground, " ")
					}
				}
			}
			for _, a := range p.Trees {
				fmt.Fprint(h, int(a.X), int(a.Z), a.Clear, a.Colour, " ")
			}
			for _, a := range p.Lamps {
				fmt.Fprint(h, int(a.X), a.Y, int(a.Z), a.Drop, " ")
			}
		}
	}
	if got := fmt.Sprintf("%x", h.Sum64()); got != want {
		t.Errorf("the woods have the digest %s, want %s", got, want)
	}
}
