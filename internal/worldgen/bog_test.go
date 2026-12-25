package worldgen

import (
	"math"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// bogLands are made-up places for the bog: beside the Heart, beside a plot
// and its road, and out in the last ring. None is a decision (#549).
var bogLands = []Land{
	New(testSeed, 1).WithBog(hexgrid.Hex{Q: 1, R: 3}, hexgrid.Hex{Q: 2, R: 2}),
	New(1, 2).WithBog(hexgrid.Place(4), hexgrid.Place(5)),
	New(7, 4).WithBog(hexgrid.Place(5)),
	New(99, 3).WithBog(hexgrid.Place(8), hexgrid.Place(9)),
	New(4000000000, 18).WithBog(hexgrid.Hex{Q: 0, R: 5}, hexgrid.Hex{Q: 1, R: 4}),
}

// bogWorld gives the world of bogLands[i], made once. Do not change it.
func bogWorld(i int) *world.World {
	bogOnce[i].Do(func() { bogMade[i] = bogLands[i].Generate() })
	return bogMade[i]
}

var (
	bogOnce [5]sync.Once
	bogMade [5]*world.World
)

// TestNoBogYet holds the game's own zone to hexagons that a bog can lie on
// for good: it has none now, and any it gets may not be a plot's (#549).
func TestNoBogYet(t *testing.T) {
	t.Parallel()
	for _, z := range zones.Built().All() {
		if z.ID != bog.ZoneID {
			continue
		}
		if len(z.Hexes) > bog.MaxHexes {
			t.Errorf("the bog has %d hexagons, more than bog.MaxHexes", len(z.Hexes))
		}
		for _, h := range z.Hexes {
			if k := New(1, MaxPlayers).WithBog().Kind(h); k != Fog {
				t.Errorf("the bog's hexagon %v is the Heart's or can become a player's plot", h)
			}
		}
	}
	if l := New(1, 4); len(l.bogLand()) == 0 && l.Bog() != nil {
		t.Error("a land with no bog has a plan for one")
	}
}

// TestBogLeavesItsNeighbours holds every column outside the bog, where land
// was already, to what it is without the bog.
func TestBogLeavesItsNeighbours(t *testing.T) {
	t.Parallel()
	for i, l := range bogLands[:2] {
		plain := l.WithBog()
		with, without := bogWorld(i), plain.Generate()
		g := l.Grid()
		x0, z0, x1, z1 := bounds(g, l.Hexes())
		bad := 0
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				h := g.At(float64(x)+0.5, float64(z)+0.5)
				kind := plain.Kind(h)
				if l.inBog(h) || kind == Beyond {
					continue // the bog, or the fogged land that is made behind it
				}
				for y := 0; y < world.WorldSizeY; y++ {
					if a, b := with.At(x, y, z), without.At(x, y, z); a != b {
						if kind == Fog && a == world.Leaves && b == world.Air {
							continue // a tree of the land behind the bog reaches into the fog
						}
						if bad++; bad < 4 {
							t.Errorf("land %d: (%d, %d, %d) is %v with the bog and %v without", i, x, y, z, a, b)
						}
					}
				}
			}
		}
	}
}

// floors gives where something can stand in each column: the highest floor
// with room over it that is not in the trees.
func bogFloor(w *world.World, l Land, x, z int) int {
	y := l.Ground(x, z)
	for h := 0; h < 6; h++ {
		if w.At(x, y+h, z).Solid() {
			return -1
		}
	}
	return y
}

// TestBogIsReached walks from outside each way in, one block up or down at
// a time and with room for a wide creature, and must come to every site.
func TestBogIsReached(t *testing.T) {
	t.Parallel()
	for i, l := range bogLands {
		w, p, g := bogWorld(i), l.Bog(), l.Grid()
		x0, z0, x1, z1 := bounds(g, p.Hexes)
		floor := map[[2]int]int{}
		for x := x0 - 12; x < x1+12; x++ {
			for z := z0 - 12; z < z1+12; z++ {
				if h := g.At(float64(x)+0.5, float64(z)+0.5); l.Kind(h) != Beyond {
					floor[[2]int{x, z}] = bogFloor(w, l, x, z)
				}
			}
		}
		// Three blocks wide: every column round it is a step away at most.
		fits := func(x, z int) bool {
			y, ok := floor[[2]int{x, z}]
			if !ok || y < 0 {
				return false
			}
			if fx, fz := float64(x)+0.5, float64(z)+0.5; !p.In(fx, fz) || p.Inside(fx, fz) < 4 {
				return true // the neighbour's hillside is as steep as it is: a keeper's width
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
		doors := 0
		for _, k := range p.Walks {
			if p.In(k.AX, k.AZ) {
				continue
			}
			doors++
			start := [2]int{int(k.AX), int(k.AZ)}
			seen := map[[2]int]bool{start: true}
			queue := [][2]int{start}
			for len(queue) > 0 {
				c := queue[0]
				queue = queue[1:]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					n := [2]int{c[0] + d[0], c[1] + d[1]}
					if seen[n] || !fits(n[0], n[1]) || floor[n]-floor[c] > 1 || floor[c]-floor[n] > 1 {
						continue
					}
					// Only by the boardwalks and the islands: not through a pool.
					if w.At(n[0], floor[n], n[1]) == world.BogPool {
						continue
					}
					seen[n] = true
					queue = append(queue, n)
				}
			}
			for _, s := range p.Sites {
				if !seen[[2]int{int(s.X), int(s.Z)}] {
					t.Errorf("land %d: %s is not reached from the way in at (%.0f, %.0f)", i, s.ID, k.AX, k.AZ)
				}
			}
		}
		if doors == 0 && i < 4 {
			t.Errorf("land %d: no way into the bog", i)
		}
	}
}

// TestBogSites holds each encounter's ground flat, dry, open and clear, and
// the sites apart.
func TestBogSites(t *testing.T) {
	t.Parallel()
	for i, l := range bogLands {
		w, p := bogWorld(i), l.Bog()
		arenas := 0
		for k, s := range p.Sites {
			if s.Role == bog.Arena {
				arenas++
			}
			if !strings.HasPrefix(s.ID, "bog_"+s.Role) || !l.Open(s.X, s.Z) {
				t.Errorf("land %d: %+v is misnamed or closed", i, s)
			}
			for _, o := range p.Sites[k+1:] {
				if gap := math.Hypot(s.X-o.X, s.Z-o.Z) - s.Radius - o.Radius; gap < 16 {
					t.Errorf("land %d: %s and %s are %.0f blocks apart", i, s.ID, o.ID, gap)
				}
			}
			r := int(s.Radius)
			for dx := -r; dx <= r; dx++ {
				for dz := -r; dz <= r; dz++ {
					x, z := int(s.X)+dx, int(s.Z)+dz
					if math.Hypot(float64(x)+0.5-s.X, float64(z)+0.5-s.Z) > s.Radius {
						continue
					}
					floor := p.Base + bog.Island
					if !w.At(x, floor-1, z).Solid() {
						t.Fatalf("land %d: %s missing floor at %d,%d", i, s.ID, x, z)
					}
					for y := floor; y < world.WorldSizeY; y++ {
						if id := w.At(x, y, z); id != world.Air {
							t.Fatalf("land %d: %s has %v at %d,%d,%d", i, s.ID, id, x, y, z)
						}
					}
				}
			}
		}
		if arenas != 1 {
			t.Errorf("land %d has %d arenas", i, arenas)
		}
	}
}

// TestBogStaysWhenAPlayerJoins: a new player's land beside the bog leaves
// the bog as it was.
func TestBogStaysWhenAPlayerJoins(t *testing.T) {
	t.Parallel()
	l := New(3, 1).WithBog(hexgrid.Place(4), hexgrid.Place(5))
	w := l.Generate()
	next, ok := l.Join(w)
	if !ok || next.Bog() != l.Bog() {
		t.Fatal("the bog changed when a player joined")
	}
	if digest(w) != digest(next.Generate()) {
		t.Error("the joined world is not the world its land makes")
	}
}

// TestBogIsMade counts what the epic asks for, in blocks.
func TestBogIsMade(t *testing.T) {
	t.Parallel()
	l := bogLands[0]
	w, g := bogWorld(0), l.Grid()
	n := map[world.BlockID]int{}
	x0, z0, x1, z1 := bounds(g, l.Bog().Hexes)
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			for y := l.Bog().Base - 1; y < l.Bog().Base+50; y++ {
				n[w.At(x, y, z)]++
			}
		}
	}
	for b := world.Peat; b <= world.LilyPad; b++ {
		if n[b] == 0 {
			t.Errorf("the bog has no %v", b)
		}
		t.Logf("%v: %d", b, n[b])
	}
}

func TestBogBoardwalkClearance(t *testing.T) {
	t.Parallel()
	for i, l := range bogLands {
		w, p := bogWorld(i), l.Bog()
		x0, z0, x1, z1 := bounds(l.Grid(), p.Hexes)
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				if !l.inBog(l.HexAt(x, z)) {
					continue
				}
				deck := p.At(float64(x)+0.5, float64(z)+0.5).Deck
				if deck == 0 {
					continue
				}
				for y := deck; y < deck+walkRoom; y++ {
					if id := w.At(x, y, z); id != world.Air {
						t.Fatalf("land %d: %v at %d,%d,%d over deck %d", i, id, x, y, z, deck)
					}
				}
			}
		}
	}
}

// TestBogHasLandBehindIt: a keeper on the bog's far side looks at fogged
// land and not over the edge of the world, however few players there are.
func TestBogHasLandBehindIt(t *testing.T) {
	t.Parallel()
	for i, l := range bogLands {
		for _, h := range l.Bog().Hexes {
			for _, n := range h.Neighbours() {
				if l.Kind(n) == Beyond || !slices.Contains(l.Hexes(), n) {
					t.Errorf("land %d: nothing lies at %v, beside the bog's %v", i, n, h)
				}
			}
		}
	}
}
