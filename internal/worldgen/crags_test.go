package worldgen

import (
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// previewCragsAt is the preview's crags: three hexagons that all touch, free
// until the last player's place is taken. meadowNextDoor touches the first.
var (
	previewCragsAt = []hexgrid.Hex{{Q: 4, R: -2}, {Q: 4, R: -3}, {Q: 5, R: -3}}
	meadowNextDoor = []hexgrid.Hex{{Q: 4, R: -1}}
)

var cragsLands = []Land{
	New(testSeed, 1).WithCrags(previewCragsAt...),
	New(1, 2).WithMeadow(meadowNextDoor...).WithCrags(previewCragsAt...),
	New(7, 3).WithCrags(hexgrid.Old.Place(4), hexgrid.Old.Place(5), hexgrid.Old.Place(6)), // beside a plot
}

var (
	cragsOnce [3]sync.Once
	cragsMade [3]*world.World
)

// cragsWorld gives the world of cragsLands[i], made once. Do not change it.
func cragsWorld(i int) *world.World {
	cragsOnce[i].Do(func() { cragsMade[i] = cragsLands[i].Generate() })
	return cragsMade[i]
}

// TestNoCragsYet holds the game's own zone to no hexagons: its final ones,
// [-2, 1], [-2, 0] and [-3, 1], are the Heart's until #549 makes it smaller,
// and the crags are never made over the Heart, a plot, the bog or the meadow.
func TestNoCragsYet(t *testing.T) {
	t.Parallel()
	found := false
	for _, z := range zones.Built().All() {
		if z.ID == crags.ZoneID {
			found = true
			if len(z.Hexes) != 0 {
				t.Errorf("the crags have the hexagons %v", z.Hexes)
			}
		}
	}
	if !found {
		t.Errorf("no zone is called %s", crags.ZoneID)
	}
	if l := FreshOld(1, 4); l.Crags() != nil || l.CragsHexes() != nil {
		t.Error("a world made now has crags")
	}
	l := New(1, 4)
	if l.Crags() != nil || len(l.cragsLand()) != 0 {
		t.Error("a land with no crags has a plan for them")
	}
	final := []hexgrid.Hex{{Q: -2, R: 1}, {Q: -2, R: 0}, {Q: -3, R: 1}}
	if l := l.WithCrags(final...); l.Crags() != nil || !slices.Equal(l.Hexes(), New(1, 4).Hexes()) {
		t.Error("the crags lie over the Heart")
	}
	for _, h := range []hexgrid.Hex{hexgrid.Old.Place(1), bogNextDoor[1], meadowNextDoor[0]} {
		if l := l.WithBog(bogNextDoor[1:]...).WithMeadow(meadowNextDoor...).WithCrags(h); l.Kind(h) == Crags {
			t.Errorf("the crags lie on %v, a player's, the bog's or the meadow's", h)
		}
	}
}

// TestCragsLeaveTheirNeighbours holds every column outside the crags, where
// land was already, to what it is without them: the meadow beside them too.
func TestCragsLeaveTheirNeighbours(t *testing.T) {
	t.Parallel()
	l := cragsLands[1]
	plain := l.WithCrags()
	with, without := cragsWorld(1), plain.Generate()
	if l.Meadow() != plain.Meadow() {
		t.Error("the meadow's plan changed")
	}
	g := l.Grid()
	x0, z0, x1, z1 := bounds(g, l.Hexes())
	bad := 0
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			h := g.At(float64(x)+0.5, float64(z)+0.5)
			kind := plain.Kind(h)
			if l.Kind(h) == Crags || kind == Beyond {
				continue
			}
			for y := range world.WorldSizeY {
				a, b := with.At(x, y, z), without.At(x, y, z)
				if a == b || kind == Fog && a == world.Leaves && b == world.Air {
					continue // a tree of the land made behind the crags reaches into the fog
				}
				if bad++; bad < 4 {
					t.Errorf("(%d, %d, %d) is %v with the crags and %v without", x, y, z, a, b)
				}
			}
		}
	}
}

// TestCragsAreReached walks in the made world from each way in, one block up
// or down at a time and three blocks wide, and must come to every site.
func TestCragsAreReached(t *testing.T) {
	t.Parallel()
	for i, l := range cragsLands {
		w, p, g := cragsWorld(i), l.Crags(), l.Grid()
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
		doors, fromMeadow := 0, false
		for _, k := range p.Walks {
			if p.In(k.AX, k.AZ) {
				continue
			}
			doors++
			fromMeadow = fromMeadow || l.inMeadow(g.At(k.AX, k.AZ))
			start := [2]int{int(k.AX), int(k.AZ)}
			for step := 0.5; step <= 3 && !fits(start[0], start[1]); step += 0.5 {
				x, z := k.At(step) // a tree of the neighbour's stands on the first block
				start = [2]int{int(x), int(z)}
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
					t.Errorf("land %d: %s is not reached from the way in at (%.0f, %.0f)", i, s.ID, k.AX, k.AZ)
				}
			}
			for _, m := range p.Marks { // the camp is entered, and the others can be walked round
				r := m.Radius - 1.6
				if m.Role == crags.Camp {
					r = 7
				}
				if !slices.ContainsFunc([][2]float64{{r, 0}, {-r, 0}, {0, r}, {0, -r}}, func(d [2]float64) bool {
					return seen[[2]int{int(m.X + d[0]), int(m.Z + d[1])}]
				}) {
					t.Errorf("land %d: the %s is not reached", i, m.Role)
				}
			}
		}
		if doors == 0 || fromMeadow != (i == 1) {
			t.Errorf("land %d: %d ways in, one of them from the meadow: %v", i, doors, fromMeadow)
		}
	}
}

// TestCragsSites holds each encounter's ground flat, dry and clear to the
// sky, so the boss (4.3 blocks wide, 4.1 tall) and the Crag Troll (3.3 wide)
// have all of theirs, to its edge.
func TestCragsSites(t *testing.T) {
	t.Parallel()
	for i, l := range cragsLands {
		w, p := cragsWorld(i), l.Crags()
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
			if s.Role == crags.Arena && s.Radius < 3*4.3 || s.Role == crags.Roam && s.Radius < 3*3.3 {
				t.Errorf("%s is too narrow at %.0f", s.ID, s.Radius)
			}
		}
	}
}

// TestCragsPathsAreClear: nothing stands on a path or over it.
func TestCragsPathsAreClear(t *testing.T) {
	t.Parallel()
	for i, l := range cragsLands {
		w, p := cragsWorld(i), l.Crags()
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

// TestCragsStayWhenAPlayerJoins: a new player's land leaves the crags as
// they were.
func TestCragsStayWhenAPlayerJoins(t *testing.T) {
	t.Parallel()
	l := New(3, 1).WithMeadow(meadowNextDoor...).WithCrags(previewCragsAt...)
	w := l.Generate()
	next, ok := l.Join(w)
	if !ok || next.Crags() != l.Crags() || next.Meadow() != l.Meadow() {
		t.Fatal("the crags or the meadow changed when a player joined")
	}
	if digest(w) != digest(next.Generate()) {
		t.Error("the joined world is not the world its land makes")
	}
}

// TestCragsAreMade: every block of the crags' own is in them, each hexagon
// has its own look, and the land goes on behind them.
func TestCragsAreMade(t *testing.T) {
	t.Parallel()
	l, w := cragsLands[1], cragsWorld(1)
	p, g := l.Crags(), l.Grid()
	var n [crags.MaxHexes]map[world.BlockID]int
	for i := range n {
		n[i] = map[world.BlockID]int{}
	}
	x0, z0, x1, z1 := bounds(g, p.Hexes)
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			i := slices.Index(p.Hexes, g.At(float64(x)+0.5, float64(z)+0.5))
			if i < 0 {
				continue
			}
			for y := p.Base - 3; y < p.Base+50; y++ {
				n[i][w.At(x, y, z)]++
			}
		}
	}
	for b := world.BlockID(world.CragEarth); b <= world.StakeTip; b++ {
		if n[0][b]+n[1][b]+n[2][b] == 0 {
			t.Errorf("the crags have no %v", b)
		}
	}
	for what, ok := range map[string]bool{
		"terracotta in the foothills": n[crags.Foothills][world.Terracotta] > 20000,
		"slate in the quarry":         n[crags.Quarry][world.QuarrySlate] > 20000 && n[crags.Quarry][world.Terracotta] < 6000,
		"crystal in the quarry only":  n[crags.Quarry][world.CyanCrystal] > 1500 && n[crags.Foothills][world.CyanCrystal]+n[crags.Timbercamp][world.CyanCrystal] < 40, // a cluster may lean over the side they share
		"a palisade in the camp":      n[crags.Timbercamp][world.StakeTip] > 80 && n[crags.Timbercamp][world.TentHide] > 200,
		"scrap in the foothills":      n[crags.Foothills][world.ScrapMetal] > 300,
	} {
		if !ok {
			t.Errorf("there is not enough: %s", what)
		}
	}
	for i, l := range cragsLands {
		for _, h := range l.Crags().Hexes {
			for _, o := range h.Neighbours() {
				if l.Kind(o) == Beyond || !slices.Contains(l.Hexes(), o) {
					t.Errorf("land %d: nothing lies at %v, beside the crags' %v", i, o, h)
				}
			}
		}
	}
}

// TestCragsHeightsAreWhole: no wall of the crags' own stands at their
// border: the ground there is the neighbour's, to a block or two.
func TestCragsHeightsAreWhole(t *testing.T) {
	t.Parallel()
	for i, l := range cragsLands {
		p, g := l.Crags(), l.Grid()
		x0, z0, x1, z1 := bounds(g, p.Hexes)
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				fx, fz := float64(x)+0.5, float64(z)+0.5
				if !p.In(fx, fz) || p.Inside(fx, fz) > 1.5 {
					continue
				}
				if walk, _, _ := p.WalkDist(fx, fz); walk < crags.WalkHalf+8 {
					continue // a path is cut into the neighbour's hillside
				}
				if d := float64(l.Ground(x, z)) - natural(l.Seed, fx, fz); math.Abs(d) > 3 {
					t.Errorf("land %d: the border at %d,%d is %.1f blocks off the land's own height", i, x, z, d)
				}
			}
		}
	}
}

// Fused and separate multiply-add used to give seed 4 different loops.
// Check the bends of the three extra paths in the shipped preview.
func TestCragsPreviewLoops(t *testing.T) {
	t.Parallel()
	p := New(4, 1).WithCrags(previewCragsAt...).Crags()
	first := len(p.Sites) + len(p.Marks) - 1
	for i, want := range [][2]int{{1395, 771}, {1376, 753}, {1385, 901}} {
		w := p.Walks[first+i]
		x, z := w.At(w.Length / 4)
		if got := [2]int{int(math.Round(x)), int(math.Round(z))}; got != want {
			t.Errorf("loop %d bends through %v, want %v", i, got, want)
		}
	}
}

// TestCragsEntrySteps: a way in climbs one block at a time from the border to
// its site, on many seeds: one in five had a step of two.
func TestCragsEntrySteps(t *testing.T) {
	t.Parallel()
	for seed := range uint32(40) {
		cragsEntrySteps(t, seed)
	}
}

func cragsEntrySteps(t *testing.T, seed uint32) {
	p := New(seed, 1).WithCrags(previewCragsAt...).Crags()
	for _, w := range p.Walks {
		if p.In(w.AX, w.AZ) {
			continue
		}
		for k := 0.; k < w.Length; k++ {
			x, z := w.At(k)
			x, z = math.Floor(x)+0.5, math.Floor(z)+0.5
			if !p.In(x, z) {
				continue
			}
			c := p.At(x, z)
			for _, d := range [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
				a, b := x+d[0], z+d[1]
				if !p.In(a, b) {
					continue
				}
				n := p.At(a, b)
				if c.Path && n.Path && math.Abs(float64(c.Ground-n.Ground)) > 1 {
					t.Errorf("seed %d: a way in steps from %d at %.1f,%.1f to %d at %.1f,%.1f", seed, c.Ground, x, z, n.Ground, a, b)
				}
			}
		}
	}
}

// A land's record of its zones gives the same crags again, with their parts in
// the same order, and crags where no world can have them are refused.
func TestZonesOfTheCrags(t *testing.T) {
	t.Parallel()
	plain := New(testSeed, 1)
	turned := []hexgrid.Hex{previewCragsAt[2], previewCragsAt[0], previewCragsAt[1]}
	all := plain.WithBog(bogNextDoor...).WithMeadow(hexgrid.Hex{Q: 5, R: -4}).WithCrags(previewCragsAt...)
	for _, l := range []Land{plain, plain.WithCrags(previewCragsAt...), plain.WithCrags(turned...), all, FreshOld(testSeed, 1)} {
		if got, err := cragsLands[1].WithZones(l.Zones()); err != nil || got.bog != l.bog || got.meadow != l.meadow || got.crags != l.crags {
			t.Errorf("%v: %+v, %v", l.Zones(), got, err)
		}
	}
	at := func(h ...[2]int) zonefile.Placing { return zonefile.Placing{ID: crags.ZoneID, Hexes: h} }
	bogs := zonefile.Placing{ID: bog.ZoneID, Hexes: [][2]int{{4, -1}}}
	meadows := zonefile.Placing{ID: meadow.ZoneID, Hexes: [][2]int{{5, -4}}}
	for what, all := range map[string][]zonefile.Placing{
		"none":                 {at()},
		"twice":                {at([2]int{4, -2}), at([2]int{4, -3})},
		"one twice":            {at([2]int{4, -2}, [2]int{4, -2})},
		"the Heart's":          {at([2]int{-2, 1}, [2]int{-2, 0}, [2]int{-3, 1})},
		"on the bog":           {bogs, at([2]int{4, -1})},
		"on the bog, first":    {at([2]int{4, -1}), bogs},
		"on the meadow":        {meadows, at([2]int{4, -3}, [2]int{5, -4})},
		"on the meadow, first": {at([2]int{4, -3}, [2]int{5, -4}), meadows},
		"apart":                {at([2]int{4, -2}, [2]int{1, 3})},
		"four":                 {at([2]int{1, 3}, [2]int{2, 2}, [2]int{3, 1}, [2]int{4, 0})},
		"where no land is":     {at([2]int{20, 0})},
	} {
		if l, err := plain.WithZones(all); err == nil || l != plain {
			t.Errorf("%s: accepted", what)
		}
	}
}
