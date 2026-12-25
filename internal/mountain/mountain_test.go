package mountain

import (
	"math"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

const testLowest = 189

var testHex = hexgrid.Hex{Q: 0, R: -5}

func mountainHills(x, z float64) float64 {
	return 195 + 9*math.Sin(x/37)*math.Cos(z/29)
}

func mountainPlan(seed uint32) *Plan {
	return New(seed, hexgrid.Grid{CentreX: 896, CentreZ: 896, Side: 88.3}, []hexgrid.Hex{testHex}, mountainHills, testLowest)
}

func TestMountainPlanRepeats(t *testing.T) {
	t.Parallel()
	a, b := mountainPlan(7), mountainPlan(7)
	a.natural, b.natural = nil, nil
	if !reflect.DeepEqual(a, b) {
		t.Error("one seed gave two mountains")
	}
	if none := New(7, a.grid, nil, mountainHills, testLowest); len(none.Sites) != 0 || none.In(a.X, a.Z) {
		t.Error("a mountain with no hexagon has land")
	}
}

func TestMountainSites(t *testing.T) {
	t.Parallel()
	clearReach := 0.0 // a keeper at one site is out of reach of the next
	for _, tune := range encounter.Built() {
		if tune.Zone == ZoneID {
			clearReach = tune.ClearReach
		}
	}
	want := map[string]int{Bridge: 1, Vent: 4, Wall: 1, Court: 1, Pocket: 2}
	radius := map[string]float64{"mountain_court_1": courtRadius, "mountain_vent_3": highRadius, "mountain_vent_4": highRadius}
	for seed := range uint32(8) {
		p := mountainPlan(seed)
		n, least := map[string]int{}, math.Inf(1)
		for i, s := range p.Sites {
			n[s.Role]++
			if s.Role == Pocket {
				radius[s.ID] = chasmRadius
			}
			if r := radius[s.ID]; s.Radius != r && !(r == 0 && s.Radius == siteRadius) {
				t.Errorf("%s has radius %v", s.ID, s.Radius)
			}
			if in := p.Inside(s.X, s.Z) - s.Radius; !p.In(s.X, s.Z) || in < 7 {
				t.Errorf("%s is %.1f blocks inside the border", s.ID, in)
			}
			for _, o := range p.Sites[:i] {
				least = min(least, math.Hypot(s.X-o.X, s.Z-o.Z)-s.Radius-o.Radius)
			}
			for a := 0.0; a < 2*math.Pi; a += 0.1 {
				for r := 0.0; r <= s.Radius; r++ {
					if x, z := s.X+r*math.Cos(a), s.Z+r*math.Sin(a); p.Height(x, z) != p.Height(s.X, s.Z) {
						t.Fatalf("seed %d: %s is not level at %.0f,%.0f: %v and %v", seed, s.ID, x-p.X, z-p.Z, p.Height(x, z), p.Height(s.X, s.Z))
					}
				}
			}
		}
		if !reflect.DeepEqual(n, want) {
			t.Errorf("the sites are %v, not %v", n, want)
		}
		if least < clearReach+2 {
			t.Errorf("two sites are %.1f blocks apart, want %v", least, clearReach+2)
		} else if seed == 0 {
			t.Logf("the least distance between two sites' edges is %.1f", least)
		}
	}
}

// TestMountainWays follows every way in steps of one block at most, three
// blocks wide.
func TestMountainWays(t *testing.T) {
	t.Parallel()
	for seed := range uint32(8) {
		p := mountainPlan(seed)
		for i, w := range p.Walks {
			ux, uz := (w.BX-w.AX)/w.Length, (w.BZ-w.AZ)/w.Length
			for _, side := range []float64{-1.2, 0, 1.2} {
				last := 0.0
				for s := 0.0; s <= w.Length; s += 0.25 {
					x, z := w.AX+ux*s-uz*side, w.AZ+uz*s+ux*side
					if !p.In(x, z) {
						continue
					}
					y := p.Height(x, z)
					if last > 0 && math.Abs(y-last) > 1 {
						t.Fatalf("seed %d: way %d steps from %v to %v at %.1f,%.1f", seed, i, last, y, x-p.X, z-p.Z)
					}
					last = y
				}
			}
		}
	}
}

// TestMountainPropsLeaveTheWays has nothing stand on a way or in a site.
func TestMountainPropsLeaveTheWays(t *testing.T) {
	t.Parallel()
	for seed := range uint32(8) {
		p := mountainPlan(seed)
		cones := map[string]int{}
		for _, o := range p.Props {
			if o.Role == Crater {
				continue
			}
			if d, _, _ := p.WalkDist(o.X, o.Z); d < o.Radius || p.SiteDist(o.X, o.Z) < o.Radius {
				t.Errorf("seed %d: a %s stands in the way at %.1f,%.1f", seed, o.Role, o.X-p.X, o.Z-p.Z)
			}
			for _, s := range p.Sites {
				if o.Role == Cone && math.Hypot(o.X-s.X, o.Z-s.Z) < s.Radius+8 {
					cones[s.ID]++
				}
			}
		}
		if cones["mountain_vent_1"] < 3 || cones["mountain_vent_2"] < 3 || cones["mountain_vent_3"] < 1 || cones["mountain_vent_4"] < 1 {
			t.Errorf("seed %d: too few vents: %v", seed, cones)
		}
	}
}
