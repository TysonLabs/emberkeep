package crags

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// final is where the crags are to lie once the Heart is smaller (#549 Phase
// 2, docs/crags.md): three hexagons that all touch.
var final = []hexgrid.Hex{{Q: -2, R: 1}, {Q: -2, R: 0}, {Q: -3, R: 1}}

var layouts = []struct {
	name        string
	hexes, open []hexgrid.Hex
	doors       int
}{
	// Its neighbours: the Meadowlands' [-1, 1], [-1, 0], which touches two of the three, and one outside.
	{"the final three", final, []hexgrid.Hex{{Q: -1, R: 1}, {Q: -1, R: 0}, {Q: -2, R: 2}}, 4},
	{"the final three, from the meadow only", final, []hexgrid.Hex{{Q: -1, R: 1}}, 1},
	{"the preview's three", []hexgrid.Hex{{Q: 4, R: -2}, {Q: 4, R: -3}, {Q: 5, R: -3}}, []hexgrid.Hex{{Q: 3, R: -1}, {Q: 3, R: -2}, {Q: 3, R: -3}, {Q: 4, R: -1}}, 0},
	{"three in an arc", []hexgrid.Hex{{Q: 3, R: 1}, {Q: 4, R: 0}, {Q: 4, R: -1}}, []hexgrid.Hex{{Q: 3, R: 0}}, 0},
	{"one", final[:1], []hexgrid.Hex{{Q: -1, R: 1}}, 1},
}

// hilly stands in for the land round the crags.
func hilly(x, z float64) float64 { return 192 + 5*math.Sin(x/40) + 4*math.Cos(z/33) }

func planned(i int, seed uint32) *Plan {
	g := hexgrid.Grid{CentreX: 640, CentreZ: 640, Side: 88}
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

// TestPlan holds the parts of the crags: what is in them, the one arena in
// the last hexagon, the encounters far enough apart for each to come back
// while keepers are at the next, and a way on foot to every one.
func TestPlan(t *testing.T) {
	t.Parallel()
	apart := 0.0
	for _, tune := range encounter.Built() {
		if tune.Zone == ZoneID {
			apart = tune.ClearReach
		}
	}
	if apart == 0 {
		t.Fatal("the crags have no pockets")
	}
	for i, l := range layouts {
		nearest := math.Inf(1)
		for seed := uint32(1); seed <= 12; seed++ {
			p, n := planned(i, seed), len(l.hexes)
			if count(p, Arena) != 1 || count(p, Roam) != n || count(p, Pocket) != 4*n-2 || len(p.Marks) != n {
				t.Errorf("%s, seed %d: sites %+v", l.name, seed, p.Sites)
			}
			for k, a := range p.Sites {
				if in := p.Inside(a.X, a.Z); in < a.Radius+4 {
					t.Errorf("%s, seed %d: %s is %.0f blocks from the border", l.name, seed, a.ID, in)
				}
				if a.Role == Arena && p.grid.At(a.X, a.Z) != l.hexes[n-1] {
					t.Errorf("%s, seed %d: the arena is not in the quarry", l.name, seed)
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
	tall := 0
	for x := range 1400 {
		for z := range 1400 {
			if fx, fz := float64(x)+0.5, float64(z)+0.5; p.In(fx, fz) {
				cols[at{x, z}] = p.At(fx, fz)
				tall = max(tall, cols[at{x, z}].Cliff)
			}
		}
	}
	if tall < 15 {
		t.Errorf("%s, seed %d: the tallest cliff is %d blocks", name, seed, tall)
	}
	for _, s := range p.Sites {
		level := cols[at{int(s.X), int(s.Z)}].Ground
		for c, k := range cols {
			if math.Hypot(float64(c[0])+0.5-s.X, float64(c[1])+0.5-s.Z) <= s.Radius && (k.Ground != level || k.Cliff != 0) {
				t.Fatalf("%s, seed %d: %s is %+v at %v, not flat at %d", name, seed, s.ID, k, c, level)
			}
		}
	}
	doors := 0
	for _, w := range p.Walks {
		if p.In(w.AX, w.AZ) {
			continue
		}
		doors++
		seen, queue := map[at]bool{}, []at(nil)
		for s := 0.0; s < 12 && len(queue) == 0; s++ {
			x, z := w.At(s)
			if c := (at{int(x), int(z)}); cols[c].Ground > 0 {
				queue, seen[c] = append(queue, c), true
			}
		}
		for ; len(queue) > 0; queue = queue[1:] {
			c := queue[0]
			for _, d := range []at{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				o := at{c[0] + d[0], c[1] + d[1]}
				k, ok := cols[o]
				if ok && !seen[o] && k.Cliff == 0 && k.Ground-cols[c].Ground <= 1 && cols[c].Ground-k.Ground <= 1 {
					seen[o] = true
					queue = append(queue, o)
				}
			}
		}
		for _, s := range p.Sites {
			if !seen[at{int(s.X), int(s.Z)}] {
				t.Errorf("%s, seed %d: %s is not reached", name, seed, s.ID)
			}
		}
	}
	if want > 0 && doors != want || doors == 0 {
		t.Errorf("%s, seed %d: %d ways in, want %d", name, seed, doors, want)
	}
}

// TestProps holds what stands beside the paths clear of them, of the sites
// and of each other, and every hexagon to its own things.
func TestProps(t *testing.T) {
	t.Parallel()
	for i := range 3 {
		for seed := uint32(1); seed <= 6; seed++ {
			p := planned(i, seed)
			n := map[string]int{}
			for k, a := range p.Props {
				n[a.Role]++
				for _, s := range p.Sites {
					if math.Hypot(a.X-s.X, a.Z-s.Z) < s.Radius+a.Radius {
						t.Errorf("%s, seed %d: a %s stands on %s", layouts[i].name, seed, a.Role, s.ID)
					}
				}
				for _, b := range p.Props[k+1:] {
					if math.Hypot(a.X-b.X, a.Z-b.Z) < a.Radius+b.Radius {
						t.Errorf("%s, seed %d: a %s stands in a %s", layouts[i].name, seed, a.Role, b.Role)
					}
				}
				hex := slices.Index(p.Hexes, p.grid.At(a.X, a.Z))
				if a.Role == Crystal && hex != Quarry || (a.Role == Tent || a.Role == Tower || a.Role == Fire) && hex != Timbercamp {
					t.Errorf("%s, seed %d: a %s in hexagon %d", layouts[i].name, seed, a.Role, hex)
				}
			}
			if n[Tower] < 2 || n[Tent] < 6 || n[Fire] < 3 || n[Scrap] < 8 || n[Crystal] < 20 || n[Barricade] < 4 {
				t.Errorf("%s, seed %d: %v", layouts[i].name, seed, n)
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
