package meadow

import (
	"math"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// final is where the meadow is to lie once the Heart is [0, 0] alone (#549,
// docs/meadow.md): three hexagons that all touch, two of them beside it.
var final = []hexgrid.Hex{{Q: 0, R: 1}, {Q: -1, R: 1}, {Q: -1, R: 2}}

type layout struct {
	name  string
	hexes []hexgrid.Hex
	open  []hexgrid.Hex
	doors int
}

var layouts = []layout{
	{"the final three", final, []hexgrid.Hex{{Q: 0, R: 0}}, 2},
	{"the preview's two", []hexgrid.Hex{{Q: 1, R: 3}, {Q: 2, R: 2}}, []hexgrid.Hex{{Q: 1, R: 2}, {Q: 0, R: 3}, {Q: 2, R: 1}}, 0},
	{"one", final[:1], []hexgrid.Hex{{Q: 0, R: 0}}, 1},
	{"three in a row", []hexgrid.Hex{{Q: 0, R: 1}, {Q: 0, R: 2}, {Q: 0, R: 3}}, []hexgrid.Hex{{Q: 0, R: 0}}, 1},
}

// hilly stands in for the land round the meadow.
func hilly(x, z float64) float64 { return 192 + 5*math.Sin(x/40) + 4*math.Cos(z/33) }

func planned(l layout, seed uint32) *Plan {
	g := hexgrid.Grid{CentreX: 640, CentreZ: 640, Side: 88}
	return New(seed, g, l.hexes, func(h hexgrid.Hex) bool {
		for _, o := range l.open {
			if o == h {
				return true
			}
		}
		return false
	}, hilly, 189)
}

func count(p *Plan, role string) (n int) {
	for _, s := range p.Sites {
		if s.Role == role {
			n++
		}
	}
	return n
}

// TestPlan holds the meadow's parts for one to three hexagons: what is in
// it, how far apart, dry sites, streams that hold their water, and a way on
// foot from every way in to every site.
func TestPlan(t *testing.T) {
	t.Parallel()
	for _, l := range layouts {
		for seed := uint32(1); seed <= 12; seed++ {
			p := planned(l, seed)
			n := len(l.hexes)
			if count(p, Arena) != 1 || count(p, Conservatory) != 1 || len(p.Streams) != n || count(p, StreamBank) != n || count(p, Pocket) < n || count(p, Roam) < 1 {
				t.Errorf("%s, seed %d: sites %+v", l.name, seed, p.Sites)
			}
			for i, a := range p.Sites {
				if in := p.Inside(a.X, a.Z); in < a.Radius+4 {
					t.Errorf("%s, seed %d: %s is %.0f blocks from the border", l.name, seed, a.ID, in)
				}
				// More than an encounter's clear_reach (28), so that a
				// keeper at one never holds back the next one's return.
				for _, b := range p.Sites[i+1:] {
					if gap := math.Hypot(a.X-b.X, a.Z-b.Z) - a.Radius - b.Radius; gap < 30 {
						t.Errorf("%s, seed %d: %s and %s are %.1f blocks apart", l.name, seed, a.ID, b.ID, gap)
					}
				}
			}
			if seed <= 4 {
				walk(t, l, seed, p)
			}
		}
	}
}

func walk(t *testing.T, l layout, seed uint32, p *Plan) {
	t.Helper()
	type at = [2]int
	cols := map[at]Column{}
	for x := 0; x < 1400; x++ {
		for z := 0; z < 1400; z++ {
			if fx, fz := float64(x)+0.5, float64(z)+0.5; p.In(fx, fz) {
				cols[at{x, z}] = p.At(fx, fz)
			}
		}
	}
	steps := []at{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for c, k := range cols {
		fx, fz := float64(c[0])+0.5, float64(c[1])+0.5
		if k.Is == Water {
			for _, d := range steps {
				o, ok := cols[at{c[0] + d[0], c[1] + d[1]}]
				if !ok || o.Is != Water && o.Ground < p.Base {
					t.Fatalf("%s, seed %d: the water at %v runs out", l.name, seed, c)
				}
			}
		}
		for _, s := range p.Sites {
			if math.Hypot(fx-s.X, fz-s.Z) <= s.Radius && (k.Ground != p.Base || k.Is == Water) {
				t.Fatalf("%s, seed %d: %s is %+v at %v", l.name, seed, s.ID, k, c)
			}
		}
	}
	doors := 0
	for _, w := range p.Walks {
		if p.In(w.AX, w.AZ) {
			continue
		}
		doors++
		seen := map[at]bool{}
		var queue []at
		for s := 0.0; s < 12 && len(queue) == 0; s++ {
			if x, z := w.At(s); p.In(x, z) {
				queue = append(queue, at{int(x), int(z)})
				seen[queue[0]] = true
			}
		}
		for len(queue) > 0 {
			c := queue[0]
			queue = queue[1:]
			for _, d := range steps {
				o := at{c[0] + d[0], c[1] + d[1]}
				k, ok := cols[o]
				if ok && !seen[o] && k.Hill == 0 && k.Ground-cols[c].Ground <= 1 && cols[c].Ground-k.Ground <= 1 {
					seen[o] = true
					queue = append(queue, o)
				}
			}
		}
		for _, s := range p.Sites {
			if !seen[at{int(s.X), int(s.Z)}] {
				t.Errorf("%s, seed %d: %s is not reached", l.name, seed, s.ID)
			}
		}
	}
	if l.doors > 0 && doors != l.doors || doors == 0 {
		t.Errorf("%s, seed %d: %d ways in, want %d", l.name, seed, doors, l.doors)
	}
}

// TestPlanIsRepeatable: the server and every client lay out the same one.
func TestPlanIsRepeatable(t *testing.T) {
	t.Parallel()
	a, b := planned(layouts[0], 9), planned(layouts[0], 9)
	if !reflect.DeepEqual(a.Sites, b.Sites) || !reflect.DeepEqual(a.Streams, b.Streams) || !reflect.DeepEqual(a.Walks, b.Walks) {
		t.Error("two meadows of one seed are not the same")
	}
}
