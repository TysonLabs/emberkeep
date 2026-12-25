package worldgen

import (
	"math"
	"reflect"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// trailLine gives the points of a trail's middle line, from the round by the
// Central Hearth, along a way out of the Home Hex, to the way in of its zone,
// a quarter of a block apart.
func trailLine(l Land, t homeTrail) (line [][2]float64) {
	g := l.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	nx, nz := g.Centre(t.by[1])
	ux, uz := (nx-hx)/g.Across(), (nz-hz)/g.Across()
	for s := 12.0; s < g.Across()/2; s += 0.25 {
		line = append(line, [2]float64{hx + ux*s, hz + uz*s})
	}
	for i, h := range t.by[1:] {
		for _, n := range l.homeWays().by[h] {
			if n.from != h || n.to != t.by[i] {
				continue
			}
			length := math.Hypot(n.bx-n.ax, n.bz-n.az)
			for s := length; s >= 0; s -= 0.25 {
				x, z := n.point((n.bx-n.ax)/length, (n.bz-n.az)/length, s, length)
				line = append(line, [2]float64{x, z})
			}
		}
	}
	return line
}

// Each of the six ways out of the Home Hex leads to a zone, along land that
// is no other zone's, and the higher a zone's level the longer the way.
func TestTheTrailsGoOutward(t *testing.T) {
	t.Parallel()
	out, zones, last := map[hexgrid.Hex]bool{}, map[string]bool{}, 0
	for _, tr := range homeTrails {
		out[tr.by[1]], zones[tr.zone] = true, true
		if len(tr.by) < last {
			t.Errorf("the trail to %s is shorter than one to a lower zone", tr.zone)
		}
		last = len(tr.by)
		for i, h := range tr.by {
			if i > 0 && h.Ring() != i {
				t.Errorf("the trail to %s does not go outward at %v", tr.zone, h)
			}
			if got := homeZoneAt(h); i < len(tr.by)-1 && got != "" || i == len(tr.by)-1 && got != tr.zone {
				t.Errorf("the trail to %s passes %v, of zone %q", tr.zone, h, got)
			}
		}
	}
	if len(out) != 6 || len(zones) != len(homeZones) {
		t.Errorf("%d ways out lead to %d zones", len(out), len(zones))
	}
}

// A keeper follows each trail from the Central Hearth over its lanes and bridges
// and on along the zone's own path to a site, or onto the bog's boardwalk,
// with no step higher than a block and no wet feet, whether the hexagons on
// the way are plots or wild.
func TestATrailIsWalkedToEveryZone(t *testing.T) {
	t.Parallel()
	// The rest have the steepest ways to the meadow, or a low shore at the bog.
	seeds := []uint32{83, 151, 165, 259, 264, 267, 284}
	for seed := range uint32(24) {
		seeds = append(seeds, seed)
	}
	for _, seed := range seeds {
		for _, players := range []int{1, MaxPlayers} {
			l := FreshHome(seed, players)
			g := l.Grid()
			for _, tr := range homeTrails {
				in, o := tr.by[len(tr.by)-1], tr.by[len(tr.by)-2]
				line := trailLine(l, tr)
				dx, dz, _ := zoneDoor(g, l.zoneWalks(in), in, o)
				for _, w := range l.zoneWalks(in) {
					if g.At(w.AX, w.AZ) != o || math.Hypot(w.AX-dx, w.AZ-dz) > 8 {
						continue
					}
					door, end := math.Hypot(w.AX-dx, w.AZ-dz), w.Length
					if l.inBog(in) {
						end = door + 6 // its boardwalks are not the trails' to change (#567)
					}
					for s := door; s < end; s += 0.25 {
						x, z := w.At(s)
						line = append(line, [2]float64{x, z})
					}
				}
				if last := line[len(line)-1]; g.At(last[0], last[1]) == o {
					t.Errorf("seed %d: no path of %s meets the trail at %.0f, %.0f", seed, tr.zone, dx, dz)
					continue
				}
				for k := 1; k < len(line); k++ {
					if d := math.Hypot(line[k][0]-line[k-1][0], line[k][1]-line[k-1][1]); d > 1 {
						t.Errorf("seed %d: a gap of %.1f blocks on the way to %s at %.0f, %.0f", seed, d, tr.zone, line[k][0], line[k][1])
					}
				}
				for side := -1.0; side <= 1; side++ {
					trailWalk(t, l, g, tr.zone, line, side)
				}
			}
		}
	}
}

func trailWalk(t *testing.T, l Land, g hexgrid.Grid, zone string, line [][2]float64, side float64) {
	var px, pz, high int
	at := func(x, z int) int { return l.columnAt(g, x, z).height }
	// steps reports whether a keeper gets from a column to the next, over one
	// of the two between them where they touch at a corner.
	near := func(ax, az, bx, bz int) bool { d := at(ax, az) - at(bx, bz); return d >= -1 && d <= 1 }
	steps := func(ax, az, bx, bz int) bool {
		return near(ax, az, bx, az) && near(bx, az, bx, bz) || near(ax, az, ax, bz) && near(ax, bz, bx, bz)
	}
	for i := 1; i < len(line)-1; i++ {
		a, b := line[i-1], line[i+1]
		d := math.Hypot(b[0]-a[0], b[1]-a[1])
		if d == 0 {
			continue
		}
		x, z := int(line[i][0]+(b[1]-a[1])/d*side), int(line[i][1]-(b[0]-a[0])/d*side)
		if i > 1 && x == px && z == pz {
			continue
		}
		c := l.columnAt(g, x, z)
		if i > 1 && math.Hypot(float64(x-px), float64(z-pz)) < 1.5 && !steps(px, pz, x, z) {
			t.Errorf("seed %d, %d players: a step from %d to %d on the way to %s at %d, %d in %v", l.Seed, l.Players, high, c.height, zone, x, z, g.At(float64(x)+0.5, float64(z)+0.5))
			return
		}
		if c.height < WaterLevel || c.top == world.Water {
			t.Errorf("seed %d, %d players: under water at %d on the way to %s at %d, %d in %v", l.Seed, l.Players, c.height, zone, x, z, g.At(float64(x)+0.5, float64(z)+0.5))
			return
		}
		px, pz, high = x, z, c.height
	}
}

// Every trail has its lanterns, the meadow's at its way in, and none stands in
// water or in the Home Hex.
func TestTheTrailsAreLit(t *testing.T) {
	t.Parallel()
	for seed := range uint32(4) {
		l := FreshHome(seed, 3)
		g, w := l.Grid(), l.Generate()
		lit := map[hexgrid.Hex]int{}
		for _, p := range l.homeWays().lamps {
			h := g.At(float64(p.x)+0.5, float64(p.z)+0.5)
			lit[h]++
			y := l.columnAt(g, p.x, p.z).height
			if h == (hexgrid.Hex{}) || w.At(p.x, y+trailPost, p.z) != world.Lantern || !w.At(p.x, y-1, p.z).Solid() {
				t.Errorf("seed %d: no lantern stands at %d, %d in %v", seed, p.x, p.z, h)
			}
		}
		for _, tr := range homeTrails {
			for i, h := range tr.by[1:] {
				if (i < len(tr.by)-2 || len(tr.by) == 2) && lit[h] < 2 {
					t.Errorf("seed %d: %d lanterns in %v on the way to %s", seed, lit[h], h, tr.zone)
				}
			}
		}
	}
}

// Nothing of a zone stands on or hangs over the Home Hex or a plot, and no
// tree stands on a road.
func TestNoZoneHangsOverAHome(t *testing.T) {
	t.Parallel()
	for seed := range uint32(6) {
		l := FreshHome(seed, MaxPlayers)
		g := l.Grid()
		with := l.Generate()
		without := l.WithBog().WithMeadow().WithCrags().WithAmberwood().WithMountain().Generate()
		found := 0
		for x := range world.WorldSizeX {
			for z := range world.WorldSizeZ {
				h := g.At(float64(x)+0.5, float64(z)+0.5)
				if h != (hexgrid.Hex{}) && l.Kind(h) != Plot {
					continue
				}
				for y := Lift; y < world.WorldSizeY; y++ {
					b := with.At(x, y, z)
					if b != without.At(x, y, z) && b != world.Air && b != world.Leaves {
						if found++; found < 4 {
							t.Errorf("seed %d: %v at %d, %d, %d on %v, which is not a zone's", seed, b, x, y, z, h)
						}
					}
				}
			}
		}
		if found > 0 {
			t.Errorf("seed %d: %d blocks", seed, found)
		}
	}
}

// The plan of a zone, its ways in with it, is worked out from the seed and
// the layout alone: it is the same before a wild hexagon beside it is a plot
// and after.
func TestAZonesPlanStaysWhenPlayersCome(t *testing.T) {
	t.Parallel()
	for seed := range uint32(3) {
		var first [5]any
		for _, n := range []int{1, 2, 7, MaxPlayers} {
			for _, kept := range []*sync.Map{&bogPlans, &meadowPlans, &cragsPlans, &amberPlans, &mountainPlans} {
				kept.Clear() // so that each is worked out again
			}
			l := FreshHome(seed, n)
			plans := [5]any{l.Bog().Walks, l.Meadow().Walks, l.Crags().Walks, l.Amberwood().Walks, l.Mountain().Walks}
			if n == 1 {
				first = plans
			} else if !reflect.DeepEqual(plans, first) {
				t.Errorf("seed %d: with %d players the zones have other ways in", seed, n)
			}
		}
	}
}

func TestTrailGateLightsClearTheRamp(t *testing.T) {
	l := FreshHome(0, 3)
	g, ways := l.Grid(), l.homeWays()
	for _, lamp := range ways.lamps {
		x, z := float64(lamp.x)+0.5, float64(lamp.z)+0.5
		h := g.At(x, z)
		if !l.inMeadow(h) {
			continue
		}
		for _, r := range ways.ramps[h] {
			s := (x-r.ax)*r.ux + (z-r.az)*r.uz
			side := (x-r.ax)*r.uz - (z-r.az)*r.ux
			if s >= -roadHalfWidth && s <= float64(len(r.profile)-1) && math.Abs(side) <= r.half {
				t.Errorf("gate light at %d,%d stands on the meadow ramp", lamp.x, lamp.z)
			}
		}
	}
}
