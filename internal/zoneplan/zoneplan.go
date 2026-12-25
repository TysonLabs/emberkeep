// Package zoneplan has what the plans of the leveling zones share: places for
// encounters, the ways that join them, and numbers worked out from a seed.
// The Bubbling Bog (package bog) and the Mossy Meadowlands (package meadow)
// are laid out with it. A change to a number here changes their land.
//
// It does not use the graphics library.
package zoneplan

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// Site is one place for an encounter, as plain data: its middle and its
// radius in blocks. All of it is walkable ground, open to the sky.
type Site struct {
	ID, Role     string
	X, Z, Radius float64
}

// Walk is one way on foot: a line from A to B that sways to each side.
type Walk struct {
	AX, AZ, BX, BZ float64
	Length, sway   float64
}

// At is the point s blocks along the walk.
func (w Walk) At(s float64) (x, z float64) {
	ux, uz := (w.BX-w.AX)/w.Length, (w.BZ-w.AZ)/w.Length
	side := w.sway * math.Sin(2*math.Pi*s/w.Length)
	return w.AX + ux*s + uz*side, w.AZ + uz*s - ux*side
}

// Near gives how far a point is from the walk's middle line, and how far
// along the walk and how far to its side that is.
func (w Walk) Near(x, z float64) (dist, s, side float64) {
	ux, uz := (w.BX-w.AX)/w.Length, (w.BZ-w.AZ)/w.Length
	s = min(max((x-w.AX)*ux+(z-w.AZ)*uz, 0), w.Length)
	px, pz := w.At(s)
	dx, dz := x-px, z-pz
	return math.Hypot(dx, dz), s, dx*uz - dz*ux
}

// Doors gives the sides of the hexagons where a player may come in, each as
// the zone's hexagon and the open one beside it, and every hexagon round the
// zone. open says where a player may stand.
func Doors(hexes []hexgrid.Hex, open func(hexgrid.Hex) bool) (doors [][2]hexgrid.Hex, outside []hexgrid.Hex) {
	for _, h := range hexes {
		for _, n := range h.Neighbours() {
			if slices.Contains(hexes, n) {
				continue
			}
			if !slices.Contains(outside, n) {
				outside = append(outside, n)
			}
			if open(n) {
				doors = append(doors, [2]hexgrid.Hex{h, n})
			}
		}
	}
	return doors, outside
}

// Level is the mean height the land has at the doors, or round the whole
// border of a zone with none.
func Level(g hexgrid.Grid, hexes []hexgrid.Hex, doors [][2]hexgrid.Hex, natural func(x, z float64) float64) float64 {
	sum, n := 0.0, 0.0
	for _, h := range hexes {
		for _, o := range h.Neighbours() {
			if slices.Contains(hexes, o) || len(doors) > 0 && !slices.Contains(doors, [2]hexgrid.Hex{h, o}) {
				continue
			}
			mx, mz := Middle(g, h, o)
			sum, n = sum+natural(mx, mz), n+1
		}
	}
	return sum / max(n, 1)
}

// Middle is the middle of the side two neighbours share.
func Middle(g hexgrid.Grid, a, b hexgrid.Hex) (x, z float64) {
	ax, az := g.Centre(a)
	bx, bz := g.Centre(b)
	return (ax + bx) / 2, (az + bz) / 2
}

// snap rounds a number of blocks to 1/65536. Processors round the last digits
// of a sum differently: arm64 multiplies and adds in one step and amd64 in
// two. Two lengths that ought to be equal could so sort one way on a Mac and
// the other way on Windows, and the plan's ways came out different (#594).
// Whatever a plan compares to choose between things is snapped first.
// A number that lies right on the edge between two steps can still go either
// way: one seed in many millions, and what it costs is a light or a bubble
// out of place on a player's screen, as the blocks are the server's.
func snap(x float64) float64 { return math.Round(x*65536) / 65536 }

// Side gives the two ends of the side between two neighbours.
func Side(g hexgrid.Grid, in, out hexgrid.Hex) (a, b [2]float64) {
	mx, mz := Middle(g, in, out)
	c := g.Corners(in)
	slices.SortFunc(c[:], func(a, b [2]float64) int {
		return cmp.Compare(snap(math.Hypot(a[0]-mx, a[1]-mz)), snap(math.Hypot(b[0]-mx, b[1]-mz)))
	})
	return c[0], c[1]
}

// Join lays the ways between the stops: the shortest set that reaches every
// stop and door, and at most loops more that close a loop, so nobody has to
// turn back. sway is how far a way swings to each side. A way comes in at a
// door where the land there, natural, is nearest to high, the zone's own
// height.
func Join(g hexgrid.Grid, seed uint32, at [][2]float64, doors [][2]hexgrid.Hex, loops int, swing float64, natural func(x, z float64) float64, high float64) (walks []Walk) {
	type stop struct{ x, z float64 }
	var stops []stop
	for _, s := range at {
		stops = append(stops, stop{snap(s[0]), snap(s[1])})
	}
	inner := len(stops)
	type link struct {
		a, b int
		d    float64
	}
	var links []link
	for a := range stops {
		for b := a + 1; b < len(stops); b++ {
			links = append(links, link{a, b, snap(math.Hypot(stops[a].x-stops[b].x, stops[a].z-stops[b].z))})
		}
	}
	slices.SortStableFunc(links, func(a, b link) int { return cmp.Compare(a.d, b.d) })
	group := make([]int, len(stops))
	for i := range group {
		group[i] = i
	}
	clear := func(l link) bool { // passes no other site on its way
		for i, s := range stops[:inner] {
			if i == l.a || i == l.b {
				continue
			}
			w := Walk{AX: stops[l.a].x, AZ: stops[l.a].z, BX: stops[l.b].x, BZ: stops[l.b].z, Length: l.d}
			if d, _, _ := w.Near(s.x, s.z); d < 18 {
				return false
			}
		}
		return true
	}
	walk := func(a, b stop, sway float64) {
		walks = append(walks, Walk{AX: a.x, AZ: a.z, BX: b.x, BZ: b.z, Length: math.Hypot(a.x-b.x, a.z-b.z), sway: sway})
	}
	sway := func(i int) float64 { return math.Copysign(swing, Hash(i, len(stops), seed+3)-0.5) }
	var left []link
	for i, l := range links {
		if group[l.a] == group[l.b] {
			left = append(left, l)
			continue
		}
		old := group[l.a]
		for k := range group {
			if group[k] == old {
				group[k] = group[l.b]
			}
		}
		walk(stops[l.a], stops[l.b], sway(i))
	}
	for i, l := range left {
		if loops > 0 && l.d < 75 && clear(l) {
			walk(stops[l.a], stops[l.b], sway(i+len(links)))
			loops--
		}
	}
	for _, e := range doors {
		// It comes in where the land beside the zone is nearest to the zone's
		// own height, straight, to the nearest site.
		a, b := Side(g, e[0], e[1])
		best, at := math.Inf(1), stop{}
		from, to := 3, 7
		if e[1] == (hexgrid.Hex{}) {
			from, to = 5, 5 // the Home Hex's ways out are in the middle of its sides
		}
		for k := from; k <= to; k++ {
			t := float64(k) / 10
			x, z := a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t
			if off := snap(math.Abs(natural(x, z)-high) + math.Abs(t-0.5)); off < best {
				best, at = off, stop{x, z}
			}
		}
		site, d := stops[0], math.Inf(1)
		for _, s := range stops[:inner] {
			if n := snap(math.Hypot(s.x-at.x, s.z-at.z)); n < d {
				site, d = s, n
			}
		}
		// It starts a little outside, so it is whole at the border.
		cx, cz := g.Centre(e[0])
		ox, oz := g.Centre(e[1])
		n := math.Hypot(ox-cx, oz-cz)
		walk(stop{at.x + (ox-cx)/n*3, at.z + (oz-cz)/n*3}, site, 0)
	}
	return walks
}

// Smooth goes from 0 at e0 to 1 at e1, without a corner at either.
func Smooth(e0, e1, x float64) float64 {
	t := min(max((x-e0)/(e1-e0), 0), 1)
	return t * t * (3 - 2*t)
}

// Hash gives a number in [0, 1) from two whole numbers and a seed.
func Hash(x, y int, seed uint32) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + (seed+0xB06)*2246822519
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return float64(n&0xffffff) / 16777216
}

// Noise is Hash between whole numbers: it changes smoothly.
func Noise(x, y float64, seed uint32) float64 {
	xi, yi := math.Floor(x), math.Floor(y)
	fx, fy := Smooth(0, 1, x-xi), Smooth(0, 1, y-yi)
	ix, iy := int(xi), int(yi)
	a, b := Hash(ix, iy, seed), Hash(ix+1, iy, seed)
	c, d := Hash(ix, iy+1, seed), Hash(ix+1, iy+1, seed)
	return (a*(1-fx)+b*fx)*(1-fy) + (c*(1-fx)+d*fx)*fy
}
