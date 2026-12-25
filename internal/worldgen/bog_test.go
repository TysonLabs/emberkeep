package worldgen

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// bogLands are made-up places for the bog: beside the Heart, beside a plot
// and its road, and out in the last ring. The last ones are the game's own.
var bogLands = []Land{
	New(testSeed, 1).WithBog(hexgrid.Hex{Q: 1, R: 3}, hexgrid.Hex{Q: 2, R: 2}),
	New(1, 2).WithBog(hexgrid.Old.Place(4), hexgrid.Old.Place(5)),
	New(7, 4).WithBog(hexgrid.Old.Place(5)),
	New(99, 3).WithBog(hexgrid.Old.Place(8), hexgrid.Old.Place(9)),
	New(4000000000, 18).WithBog(hexgrid.Hex{Q: 0, R: 5}, hexgrid.Hex{Q: 1, R: 4}),
	FreshOld(1, 1),
	FreshOld(7, 2),
	FreshOld(4000000000, MaxPlayers),
}

// bogWorld gives the world of bogLands[i], made once. Do not change it.
func bogWorld(i int) *world.World {
	bogOnce[i].Do(func() { bogMade[i] = bogLands[i].Generate() })
	return bogMade[i]
}

var (
	bogOnce [8]sync.Once
	bogMade [8]*world.World
)

// TestOnlyAFreshLandHasTheGamesBog: a world made now has the bog where the
// zones have it, on hexagons that no player's land ever comes on (#549). Any
// other land has none, or the one it was given, wherever the zones have it.
func TestOnlyAFreshLandHasTheGamesBog(t *testing.T) {
	t.Parallel()
	at := zoneBog()
	if len(at) == 0 {
		t.Fatal("the zones have no place for the bog")
	}
	if err := CheckBog(New(0, MaxPlayers), at); err != nil {
		t.Error(err)
	}
	for _, players := range []int{1, 4, MaxPlayers} {
		l, old := FreshOld(1, players), New(1, players)
		if !slices.Equal(l.BogHexes(), at) || l.Bog() == nil {
			t.Errorf("%d players: a world made now has its bog on %v, want %v", players, l.BogHexes(), at)
		}
		if old.BogHexes() != nil || old.Bog() != nil || old.BogLanterns() != nil {
			t.Errorf("%d players: a land has a bog that nothing gave it", players)
		}
		for _, h := range at {
			if l.Kind(h) != Bog || old.Kind(h) == Bog || l.Owner(h) != 0 {
				t.Errorf("%d players: %v is %v, and %v without the bog", players, h, l.Kind(h), old.Kind(h))
			}
		}
		if moved := l.WithBog(hexgrid.Hex{Q: 1, R: 3}); moved.Kind(at[0]) == Bog || moved.Kind(hexgrid.Hex{Q: 1, R: 3}) != Bog {
			t.Errorf("%d players: a bog that is elsewhere is still on %v", players, at[0])
		}
	}
}

func TestCheckBog(t *testing.T) {
	t.Parallel()
	h := func(q, r int) hexgrid.Hex { return hexgrid.Hex{Q: q, R: r} }
	for _, c := range []struct {
		what    string
		players int
		at      []hexgrid.Hex
		ok      bool
	}{
		{"none", 18, nil, true},
		{"one", 18, []hexgrid.Hex{h(3, 1)}, true},
		{"three in a row", 18, []hexgrid.Hex{h(1, 3), h(3, 1), h(2, 2)}, true},
		{"too many", 18, []hexgrid.Hex{h(1, 3), h(2, 2), h(3, 1), h(4, 0)}, false},
		{"one twice", 18, []hexgrid.Hex{h(2, 2), h(3, 1), h(2, 2)}, false},
		{"in two parts", 18, []hexgrid.Hex{h(1, 3), h(4, -2)}, false},
		{"the Heart", 18, []hexgrid.Hex{h(0, 0)}, false},
		{"a player's", 1, []hexgrid.Hex{hexgrid.Old.Place(1)}, false},
		{"a later player's", 18, []hexgrid.Hex{hexgrid.Old.Place(5)}, false},
		{"a place nobody has yet", 1, []hexgrid.Hex{hexgrid.Old.Place(5)}, true},
		{"off the land", 18, []hexgrid.Hex{h(1<<30, 1<<30)}, false},
	} {
		if err := CheckBog(New(0, c.players), c.at); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.what, err)
		}
	}
}

// TestBogLeavesItsNeighbours holds every column outside the bog, where land
// was already, to what it is without the bog.
func TestBogLeavesItsNeighbours(t *testing.T) {
	t.Parallel()
	for i, l := range bogLands {
		if i > 1 && i != 5 {
			continue // each takes two whole worlds
		}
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
		if doors == 0 && i != 4 {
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
	for _, l := range []Land{New(3, 1).WithBog(hexgrid.Old.Place(4), hexgrid.Old.Place(5)), FreshOld(3, 1)} {
		w := l.Generate()
		next, ok := l.Join(w)
		if !ok || next.Bog() != l.Bog() {
			t.Fatal("the bog changed when a player joined")
		}
		if digest(w) != digest(next.Generate()) {
			t.Errorf("the joined world of %v is not the world its land makes", l.BogHexes())
		}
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

// bogWays are the boardwalks that come into the bog from outside.
func bogWays(p *bog.Plan) (out []bog.Walk) {
	for _, w := range p.Walks {
		if !p.In(w.AX, w.AZ) {
			out = append(out, w)
		}
	}
	return out
}

// TestTheBogsWaysInAreWalked: in both layouts everybody goes in and out by
// every way without a jump, on its boards (#611).
func TestTheBogsWaysInAreWalked(t *testing.T) {
	t.Parallel()
	for i := range uint32(200) {
		seed := i*7919 + 3
		for _, l := range []Land{FreshOld(seed, 1), FreshHome(seed, 1)} {
			ways, want := bogWays(l.Bog()), 5
			if l.Layout == hexgrid.Home {
				want = 7
			}
			if len(ways) != want {
				t.Fatalf("seed %d, layout %d: %d ways in, want %d", seed, l.Layout, len(ways), want)
			}
			for _, w := range ways {
				if in, out := walkedAlong(l, w, false), walkedAlong(l, w, true); !in || !out {
					t.Errorf("seed %d, layout %d: the way at %.0f,%.0f is walked in %v, out %v", seed, l.Layout, w.AX, w.AZ, in, out)
				}
			}
		}
	}
}

// TestTheBogIsLockedButForItsWaysIn: Design has locked the bog's layout (#567),
// but for the slope of the ways in (#611). The digest is of 40 seeds as they
// were before that slope: the bog's height, its sites and boardwalks, and each
// column farther from a way in than its slope reaches. It is the same with
// GOARCH=arm64 and amd64.
func TestTheBogIsLockedButForItsWaysIn(t *testing.T) {
	t.Parallel()
	const want = "2c9a0fb1b70111f2"
	h := fnv.New64a()
	for i := range uint32(40) {
		for _, l := range []Land{FreshOld(i*7919+3, 1), FreshHome(i*7919+3, 1)} {
			p, g := l.Bog(), l.Grid()
			fmt.Fprint(h, p.Base, " ")
			for _, s := range slices.Concat(p.Sites, p.Ruin) {
				fmt.Fprint(h, s.ID, int(s.X), int(s.Z), s.Radius, " ")
			}
			for _, w := range p.Walks {
				for s := 0.0; s < w.Length; s += 3 {
					x, z := w.At(s)
					fmt.Fprint(h, int(x), int(z), " ")
				}
			}
			ways := bogWays(p)
			x0, z0, x1, z1 := bounds(g, p.Hexes)
			for x := x0; x < x1; x += 2 {
				for z := z0; z < z1; z += 2 {
					fx, fz := float64(x)+0.5, float64(z)+0.5
					if !p.In(fx, fz) || slices.ContainsFunc(ways, func(w bog.Walk) bool {
						d, _, _ := w.Near(fx, fz)
						return d <= 11
					}) {
						continue
					}
					c := p.At(fx, fz)
					fmt.Fprint(h, c.Ground, c.Deck, c.Is, " ")
				}
			}
		}
	}
	if got := fmt.Sprintf("%x", h.Sum64()); got != want {
		t.Errorf("the bog has the digest %s, want %s", got, want)
	}
}

// TestNoPoolUnderLowBoards: where a way in rises from low land past a pool
// beside a site, its boards take the pool's place. Seed 3057 has such a way.
func TestNoPoolUnderLowBoards(t *testing.T) {
	t.Parallel()
	for _, seed := range []uint32{3, 3057} {
		p := FreshOld(seed, 1).Bog()
		for _, w := range bogWays(p) {
			for s := 0.0; s < w.Length; s += 0.5 {
				x, z := w.At(s)
				if c := p.At(math.Floor(x)+0.5, math.Floor(z)+0.5); c.Is == bog.Pool && c.Deck > 0 && c.Deck-1 <= c.Ground {
					t.Errorf("seed %d: a pool at %.0f,%.0f in the boards at %d", seed, x, z, c.Deck)
				}
			}
		}
	}
}
