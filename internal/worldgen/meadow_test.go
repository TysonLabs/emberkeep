package worldgen

import (
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// previewMeadowAt is the preview's meadow and bogNextDoor the bog's three
// hexagons: neither can ever be a plot, and [2, 2] and [3, 1] share a side.
var (
	previewMeadowAt = []hexgrid.Hex{{Q: 1, R: 3}, {Q: 2, R: 2}}
	bogNextDoor     = []hexgrid.Hex{{Q: 3, R: 1}, {Q: 4, R: 0}, {Q: 4, R: -1}}
)

var meadowLands = []Land{
	New(testSeed, 1).WithMeadow(previewMeadowAt...),
	New(1, 2).WithBog(bogNextDoor...).WithMeadow(previewMeadowAt...),
	New(7, 3).WithMeadow(hexgrid.Old.Place(4), hexgrid.Old.Place(5)), // beside a plot
}

var (
	meadowOnce [3]sync.Once
	meadowMade [3]*world.World
)

// meadowWorld gives the world of meadowLands[i], made once. Do not change it.
func meadowWorld(i int) *world.World {
	meadowOnce[i].Do(func() { meadowMade[i] = meadowLands[i].Generate() })
	return meadowMade[i]
}

// TestNoMeadowYet holds the game's own zone to no hexagons: its final ones,
// [0, 1], [-1, 1] and [-1, 2], are the Heart's until #549 makes it smaller,
// and a meadow is never made over the Heart, a plot or the bog.
func TestNoMeadowYet(t *testing.T) {
	t.Parallel()
	found := false
	for _, z := range zones.Built().All() {
		if z.ID == meadow.ZoneID {
			found = true
			if len(z.Hexes) != 0 {
				t.Errorf("the meadow has the hexagons %v", z.Hexes)
			}
		}
	}
	if !found {
		t.Errorf("no zone is called %s", meadow.ZoneID)
	}
	l := New(1, 4)
	if l.Meadow() != nil || len(l.meadowLand()) != 0 {
		t.Error("a land with no meadow has a plan for one")
	}
	final := []hexgrid.Hex{{Q: 0, R: 1}, {Q: -1, R: 1}, {Q: -1, R: 2}}
	if l := l.WithMeadow(final...); l.Meadow() != nil || !slices.Equal(l.Hexes(), New(1, 4).Hexes()) {
		t.Error("a meadow lies over the Heart")
	}
	for _, h := range []hexgrid.Hex{hexgrid.Old.Place(1), bogNextDoor[0]} {
		if l := l.WithBog(bogNextDoor...).WithMeadow(h); l.Kind(h) == Meadow {
			t.Errorf("a meadow lies on %v, a player's or the bog's", h)
		}
	}
}

// TestMeadowLeavesItsNeighbours holds every column outside the meadow, where
// land was already, to what it is without the meadow: the bog beside it too.
func TestMeadowLeavesItsNeighbours(t *testing.T) {
	t.Parallel()
	l := meadowLands[1]
	plain := l.WithMeadow()
	with, without := meadowWorld(1), plain.Generate()
	if l.Bog() != plain.Bog() {
		t.Error("the bog's plan changed")
	}
	g := l.Grid()
	x0, z0, x1, z1 := bounds(g, l.Hexes())
	bad := 0
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			kind := plain.Kind(g.At(float64(x)+0.5, float64(z)+0.5))
			if l.Kind(g.At(float64(x)+0.5, float64(z)+0.5)) == Meadow || kind == Beyond {
				continue
			}
			for y := range world.WorldSizeY {
				a, b := with.At(x, y, z), without.At(x, y, z)
				if a == b || kind == Fog && a == world.Leaves && b == world.Air {
					continue // a tree of the land made behind the meadow reaches into the fog
				}
				if bad++; bad < 4 {
					t.Errorf("(%d, %d, %d) is %v with the meadow and %v without", x, y, z, a, b)
				}
			}
		}
	}
}

// meadowOpen says whether a keeper can stand in a column of the world: the
// height of its floor, or -1.
func meadowOpen(w *world.World, l Land, x, z int) int {
	y := l.Ground(x, z)
	for h := range 6 {
		if w.At(x, y+h, z).Solid() {
			return -1
		}
	}
	return y
}

// TestMeadowIsReached walks in the made world from each way in, one block up
// or down at a time and three blocks wide, and must come to every site, and
// along each stream's bank to both its ponds.
func TestMeadowIsReached(t *testing.T) {
	t.Parallel()
	for i, l := range meadowLands {
		w, p, g := meadowWorld(i), l.Meadow(), l.Grid()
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
		doors := 0
		for _, k := range p.Walks {
			if p.In(k.AX, k.AZ) {
				continue
			}
			doors++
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
			for n, s := range p.Streams {
				for _, at := range s.Points {
					if !seen[[2]int{int(at[0]), int(at[1])}] {
						t.Errorf("land %d: stream %d is not reached at (%.0f, %.0f)", i, n, at[0], at[1])
						break
					}
				}
			}
			for _, m := range p.Marks {
				if m.Role == meadow.Cellar && !seen[[2]int{int(m.X) + 5*m.DX, int(m.Z) + 5*m.DZ}] {
					t.Errorf("land %d: the cellar's front is not reached", i)
				}
			}
		}
		if doors == 0 {
			t.Errorf("land %d: no way into the meadow", i)
		}
	}
}

// TestMeadowSites holds each encounter's ground flat, dry and clear: to the
// sky, or under the glass dome to more than a keeper's jump.
func TestMeadowSites(t *testing.T) {
	t.Parallel()
	for i, l := range meadowLands {
		w, p := meadowWorld(i), l.Meadow()
		for _, s := range p.Sites {
			if !l.Open(s.X, s.Z) {
				t.Errorf("land %d: %s is closed to keepers", i, s.ID)
			}
			top := world.WorldSizeY
			if s.Role == meadow.Conservatory {
				top = p.Base + walkRoom
			}
			r := int(s.Radius) + 1
			for x := int(s.X) - r; x <= int(s.X)+r; x++ {
				for z := int(s.Z) - r; z <= int(s.Z)+r; z++ {
					if math.Hypot(float64(x)+0.5-s.X, float64(z)+0.5-s.Z) > s.Radius {
						continue
					}
					if !w.At(x, p.Base-1, z).Solid() {
						t.Fatalf("land %d: %s has no floor at %d,%d", i, s.ID, x, z)
					}
					for y := p.Base; y < top; y++ {
						if id := w.At(x, y, z); id != world.Air {
							t.Fatalf("land %d: %s has %v at %d,%d,%d", i, s.ID, id, x, y, z)
						}
					}
				}
			}
		}
	}
}

// TestMeadowTrailsAreClear: nothing stands on a trail, but for the well,
// which the trails go round.
func TestMeadowTrailsAreClear(t *testing.T) {
	t.Parallel()
	for i, l := range meadowLands {
		w, p := meadowWorld(i), l.Meadow()
		x0, z0, x1, z1 := bounds(l.Grid(), p.Hexes)
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				fx, fz := float64(x)+0.5, float64(z)+0.5
				if !p.In(fx, fz) {
					continue
				}
				c := p.At(fx, fz)
				if c.Is != meadow.Trail && c.Is != meadow.Step {
					continue
				}
				for y := c.Ground; y < c.Ground+walkRoom; y++ {
					if id := w.At(x, y, z); id != world.Air && !(id == world.Water && y < WaterLevel && p.Inside(fx, fz) < 20) { // a neighbour's pond
						t.Fatalf("land %d: %v at %d,%d,%d over a trail", i, id, x, y, z)
					}
				}
			}
		}
	}
}

// TestMeadowStreamsAreShallow: the water made is one block deep, and stays
// where the plan has it.
func TestMeadowStreamsAreShallow(t *testing.T) {
	t.Parallel()
	for i, l := range meadowLands {
		w, p := meadowWorld(i), l.Meadow()
		for _, s := range p.Streams {
			for _, at := range s.Points {
				x, z := int(at[0]), int(at[1])
				if w.At(x, p.Base-1, z) != world.Water || !w.At(x, p.Base-2, z).Solid() {
					t.Fatalf("land %d: no shallow water at %d,%d: %v over %v", i, x, z, w.At(x, p.Base-1, z), w.At(x, p.Base-2, z))
				}
			}
		}
		x0, z0, x1, z1 := bounds(l.Grid(), p.Hexes)
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				if b := w.At(x, p.Base-1, z); l.inMeadow(l.HexAt(x, z)) && b.Liquid() && b != world.Water {
					t.Fatalf("land %d: water runs at %d,%d", i, x, z)
				}
			}
		}
	}
}

// TestMeadowStaysWhenAPlayerJoins: a new player's land beside the meadow
// leaves the meadow as it was.
func TestMeadowStaysWhenAPlayerJoins(t *testing.T) {
	t.Parallel()
	l := New(3, 1).WithBog(bogNextDoor...).WithMeadow(previewMeadowAt...)
	w := l.Generate()
	next, ok := l.Join(w)
	if !ok || next.Meadow() != l.Meadow() || next.Bog() != l.Bog() {
		t.Fatal("the meadow or the bog changed when a player joined")
	}
	if digest(w) != digest(next.Generate()) {
		t.Error("the joined world is not the world its land makes")
	}
}

// TestMeadowIsMade: every block of the meadow's own is in it, and the land
// goes on behind it, however few players there are.
func TestMeadowIsMade(t *testing.T) {
	t.Parallel()
	l, w := meadowLands[1], meadowWorld(1)
	n := map[world.BlockID]int{}
	x0, z0, x1, z1 := bounds(l.Grid(), l.Meadow().Hexes)
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			for y := l.Meadow().Base - 3; y < l.Meadow().Base+30; y++ {
				n[w.At(x, y, z)]++
			}
		}
	}
	for b := world.BlockID(world.Clover); b <= world.GlassGold; b++ {
		if n[b] == 0 {
			t.Errorf("the meadow has no %v", b)
		}
	}
	for i, l := range meadowLands {
		for _, h := range l.Meadow().Hexes {
			for _, o := range h.Neighbours() {
				if l.Kind(o) == Beyond || !slices.Contains(l.Hexes(), o) {
					t.Errorf("land %d: nothing lies at %v, beside the meadow's %v", i, o, h)
				}
			}
		}
	}
	if len(l.Bog().Hexes) != bog.MaxHexes {
		t.Error("the bog beside it is not whole")
	}
}

// TestMeadowNoTrailToBog holds that no trail leads to a bog beside the
// meadow, also where the bog lies on a hexagon a player could have.
func TestMeadowNoTrailToBog(t *testing.T) {
	t.Parallel()
	h := hexgrid.Old.Place(2)
	l := New(1, 1).WithMeadow(hexgrid.Old.Place(3))
	for _, land := range []Land{l, l.WithBog(h)} {
		found := slices.ContainsFunc(land.Meadow().Walks, func(w meadow.Walk) bool {
			return land.Grid().At(w.AX, w.AZ) == h
		})
		if found == land.inBog(h) {
			t.Errorf("a trail to %v: %v, the bog there: %v", h, found, land.inBog(h))
		}
	}
}

// A land's zones are what WithZones makes the same land from: the bog, the
// meadow, both or neither. It takes away what the land had, and says no to a
// meadow no land can have.
func TestZonesOfTheMeadow(t *testing.T) {
	t.Parallel()
	plain := New(testSeed, 1)
	for _, l := range []Land{plain, plain.WithBog(bogNextDoor...), plain.WithMeadow(previewMeadowAt...), plain.WithBog(bogNextDoor...).WithMeadow(previewMeadowAt...)} {
		if got, err := meadowLands[1].WithZones(l.Zones()); err != nil || got.bog != l.bog || got.meadow != l.meadow {
			t.Errorf("%v: %+v, %v", l.Zones(), got, err)
		}
	}
	if plain.Meadow() != nil || plain.Zones() != nil || FreshOld(testSeed, 1).Meadow() != nil {
		t.Error("the game has a meadow already")
	}
	at := func(h ...[2]int) zonefile.Placing { return zonefile.Placing{ID: meadow.ZoneID, Hexes: h} }
	bogs := zonefile.Placing{ID: bog.ZoneID, Hexes: [][2]int{{3, 1}}}
	for what, all := range map[string][]zonefile.Placing{
		"none":              {at()},
		"twice":             {at([2]int{1, 3}), at([2]int{2, 2})},
		"one twice":         {at([2]int{1, 3}, [2]int{1, 3})},
		"the Heart's":       {at([2]int{0, 1})},
		"on the bog":        {bogs, at([2]int{3, 1})},
		"on the bog, first": {at([2]int{3, 1}), bogs},
		"apart":             {at([2]int{1, 3}, [2]int{4, -1})},
		"four":              {at([2]int{1, 3}, [2]int{2, 2}, [2]int{3, 1}, [2]int{4, 0})},
		"where no land is":  {at([2]int{20, 0})},
		"another zone":      {{ID: "sunlit_glassgardens", Hexes: [][2]int{{1, 3}}}},
	} {
		if l, err := plain.WithZones(all); err == nil || l != plain {
			t.Errorf("%s: accepted", what)
		}
	}
	if _, err := plain.WithZones([]zonefile.Placing{at([2]int{2, 2}), bogs}); err != nil {
		t.Errorf("a meadow beside the bog: %v", err)
	}
}
