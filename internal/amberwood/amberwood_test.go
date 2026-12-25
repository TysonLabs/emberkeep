package amberwood

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// final is where the wood is to lie once the Heart is smaller (#549 Phase 2,
// docs/amberwood.md): three hexagons that all touch.
var final = []hexgrid.Hex{{Q: 1, R: -3}, {Q: 2, R: -3}, {Q: 1, R: -4}}

var layouts = []struct {
	name        string
	hexes, open []hexgrid.Hex
	doors, den  int // den is the arena's hexagon, -1 for any
}{
	{"the final three", final, []hexgrid.Hex{{Q: 1, R: -2}, {Q: 2, R: -2}, {Q: 0, R: -2}}, 4, 2},
	// Ways in on every side but the outer one: the arena stays farthest out.
	{"the final three, open to the west too", final, []hexgrid.Hex{{Q: 1, R: -2}, {Q: 2, R: -2}, {Q: 0, R: -2}, {Q: 0, R: -3}, {Q: 3, R: -3}, {Q: 3, R: -4}}, 0, 2},
	{"three that touch", []hexgrid.Hex{{Q: 1, R: 3}, {Q: 2, R: 2}, {Q: 2, R: 3}}, []hexgrid.Hex{{Q: 1, R: 2}, {Q: 0, R: 3}, {Q: 2, R: 1}}, 0, 2},
	{"three in an arc", []hexgrid.Hex{{Q: 3, R: 1}, {Q: 4, R: 0}, {Q: 4, R: -1}}, []hexgrid.Hex{{Q: 3, R: 0}}, 0, -1},
	{"two", final[:2], []hexgrid.Hex{{Q: 1, R: -2}}, 0, 0},
	{"one", final[:1], []hexgrid.Hex{{Q: 1, R: -2}}, 1, 0},
}

// hilly stands in for the land round the wood.
func hilly(x, z float64) float64 { return 192 + 5*math.Sin(x/40) + 4*math.Cos(z/33) }

func planned(i int, seed uint32) *Plan {
	g := hexgrid.Grid{CentreX: 800, CentreZ: 800, Side: 88}
	return New(seed, g, layouts[i].hexes, func(h hexgrid.Hex) bool { return slices.Contains(layouts[i].open, h) }, hilly, 189)
}

func count(p *Plan, role string) (n int) {
	for _, s := range p.Sites {
		if s.Role == role {
			n++
		}
	}
	return n
}

// TestPlan holds the parts of the wood: what is in it, the one arena in the
// hexagon farthest from the ways in, the encounters far enough apart for
// each to come back while keepers are at the next, a shrine for the wisps in
// every hexagon, and a way on foot to every site.
func TestPlan(t *testing.T) {
	t.Parallel()
	apart := 0.0
	for _, tune := range encounter.Built() {
		apart = max(apart, tune.ClearReach)
	}
	for i, l := range layouts {
		nearest := math.Inf(1)
		for seed := uint32(1); seed <= 12; seed++ {
			p, n := planned(i, seed), len(l.hexes)
			if count(p, Arena) != 1 || count(p, Roam) != n || count(p, Pocket) != 4*n-2 || len(p.Hollows) != n {
				t.Errorf("%s, seed %d: sites %+v", l.name, seed, p.Sites)
			}
			if len(p.Shrines) != 2*n {
				t.Errorf("%s, seed %d: %d shrines", l.name, seed, len(p.Shrines))
			}
			for _, q := range p.Shrines[n:] {
				k := slices.IndexFunc(p.Sites, func(s Site) bool { return s.ID == q.Site && s.Role == Pocket })
				if k < 0 || math.Hypot(p.Sites[k].X-q.X, p.Sites[k].Z-q.Z) > pocketRadius+smallShrine+3 {
					t.Errorf("%s, seed %d: the shrine %+v is beside no pocket", l.name, seed, q)
				}
			}
			for k, a := range p.Sites {
				if in := p.Inside(a.X, a.Z); in < a.Radius+4 {
					t.Errorf("%s, seed %d: %s is %.0f blocks from the border", l.name, seed, a.ID, in)
				}
				if a.Role == Arena && l.den >= 0 && p.grid.At(a.X, a.Z) != l.hexes[l.den] {
					t.Errorf("%s, seed %d: the arena is in %v", l.name, seed, p.grid.At(a.X, a.Z))
				}
				for _, b := range p.Sites[k+1:] {
					gap := math.Hypot(a.X-b.X, a.Z-b.Z) - a.Radius - b.Radius
					nearest = min(nearest, gap)
					if gap < apart+1 {
						t.Errorf("%s, seed %d: %s and %s are %.1f blocks apart", l.name, seed, a.ID, b.ID, gap)
					}
				}
			}
			if seed <= 4 {
				walk(t, l.name, l.doors, seed, p)
			}
		}
		t.Logf("%s: the nearest two sites are %.1f blocks apart", l.name, nearest)
	}
}

func walk(t *testing.T, name string, want int, seed uint32, p *Plan) {
	t.Helper()
	type at = [2]int
	cols := map[at]Column{}
	bridges, brook := 0, 0
	for x := range 1500 {
		for z := range 1500 {
			if fx, fz := float64(x)+0.5, float64(z)+0.5; p.In(fx, fz) {
				c := p.At(fx, fz)
				cols[at{x, z}] = c
				if c.Bridge && c.Ground-c.Bed >= 6 {
					bridges++
				}
				if c.Brook {
					brook++
				}
			}
		}
	}
	if n := len(p.Hexes); bridges < 20*n || brook < 60*n {
		t.Errorf("%s, seed %d: %d columns high over a hollow, %d of brook", name, seed, bridges, brook)
	}
	for _, s := range p.Sites {
		level := cols[at{int(s.X), int(s.Z)}].Ground
		for c, k := range cols {
			if math.Hypot(float64(c[0])+0.5-s.X, float64(c[1])+0.5-s.Z) <= s.Radius && (k.Ground != level || k.Bridge || k.Brook) {
				t.Fatalf("%s, seed %d: %s is %+v at %v, not flat at %d", name, seed, s.ID, k, c, level)
			}
		}
	}
	// Along a path no step is higher than a block: over the bridges too.
	for c, k := range cols {
		if !k.Path {
			continue
		}
		for _, d := range []at{{1, 0}, {0, 1}} {
			if o, ok := cols[at{c[0] + d[0], c[1] + d[1]}]; ok && o.Path && max(o.Ground-k.Ground, k.Ground-o.Ground) > 1 {
				t.Errorf("%s, seed %d: a path steps from %d to %d at %v", name, seed, k.Ground, o.Ground, c)
			}
		}
	}
	// flood gives every column a keeper comes to on foot from one.
	flood := func(from at, level func(Column) int) map[at]bool {
		seen, queue := map[at]bool{from: true}, []at{from}
		for ; len(queue) > 0; queue = queue[1:] {
			c := queue[0]
			for _, d := range []at{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				o := at{c[0] + d[0], c[1] + d[1]}
				k, ok := cols[o]
				if ok && !seen[o] && max(level(k)-level(cols[c]), level(cols[c])-level(k)) <= 1 {
					seen[o] = true
					queue = append(queue, o)
				}
			}
		}
		return seen
	}
	doors := 0
	for _, w := range p.Walks {
		if p.In(w.AX, w.AZ) {
			continue
		}
		doors++
		for s := 0.0; s < 12; s++ {
			x, z := w.At(s)
			if _, ok := cols[at{int(x), int(z)}]; !ok {
				continue
			}
			seen := flood(at{int(x), int(z)}, func(c Column) int { return c.Ground })
			for _, s := range p.Sites {
				if !seen[at{int(s.X), int(s.Z)}] {
					t.Errorf("%s, seed %d: %s is not reached", name, seed, s.ID)
				}
			}
			break
		}
	}
	if want > 0 && doors != want || doors == 0 {
		t.Errorf("%s, seed %d: %d ways in, want %d", name, seed, doors, want)
	}
	// Whoever drops into a hollow walks out of it again.
	home := at{int(p.Sites[0].X), int(p.Sites[0].Z)}
	out := flood(home, func(c Column) int {
		if c.Bridge {
			return -9 // the banks are climbed beside the bridges
		}
		return c.Ground
	})
	for c, k := range cols {
		if k.Brook && !k.Bridge && !out[c] && len(p.Hexes) == 1 {
			t.Fatalf("%s, seed %d: nobody climbs out of the hollow at %v", name, seed, c)
		}
	}
}

// TestTrees holds the trees clear of the paths, the sites, the bridges and
// each other, and every crown and hanging mushroom high enough to see and
// fight under.
func TestTrees(t *testing.T) {
	t.Parallel()
	for i, l := range layouts {
		for seed := uint32(1); seed <= 6; seed++ {
			p := planned(i, seed)
			if n := len(l.hexes); len(p.Trees) < 50*n || len(p.Lamps) < 25*n {
				t.Errorf("%s, seed %d: %d trees, %d lamps", l.name, seed, len(p.Trees), len(p.Lamps))
			}
			var colours [3]int
			for k, a := range p.Trees {
				colours[a.Colour]++
				if d, _, _ := p.WalkDist(a.X, a.Z); d < WalkHalf+a.Trunk+1 || p.SiteDist(a.X, a.Z) < a.Trunk || p.HollowDist(a.X, a.Z) < a.Trunk || a.Clear < CrownClear || p.Inside(a.X, a.Z) < a.Crown {
					t.Errorf("%s, seed %d: a tree has no room: %+v", l.name, seed, a)
				}
				for _, b := range p.Trees[k+1:] {
					if math.Hypot(a.X-b.X, a.Z-b.Z) < treeGap {
						t.Errorf("%s, seed %d: two trees stand in each other", l.name, seed)
					}
				}
			}
			if colours[0] == 0 || colours[1] == 0 || colours[2] == 0 {
				t.Errorf("%s, seed %d: trees of the colours %v", l.name, seed, colours)
			}
			for _, a := range p.Lamps {
				if a.Y-p.At(a.X, a.Z).Ground < LampClear || p.SiteDist(a.X, a.Z) < 1 {
					t.Errorf("%s, seed %d: a lantern mushroom hangs too low: %+v", l.name, seed, a)
				}
			}
		}
	}
}

// TestPlanIsRepeatable: the server and every client lay out the same one.
func TestPlanIsRepeatable(t *testing.T) {
	t.Parallel()
	a, b := planned(0, 9), planned(0, 9)
	a.natural, b.natural = nil, nil
	if !reflect.DeepEqual(a, b) {
		t.Error("two plans of one seed are not the same")
	}
}
