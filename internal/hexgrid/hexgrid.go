// Package hexgrid divides the land into hexagons. Each player owns one, and
// the server owns the Heart in the middle: the middle hexagon and the rings
// round it. It only does the geometry: which
// hexagon a place is in, where hexagons are, and the order they are placed
// in. It does not depend on a graphics library.
//
// Hexagons have flat tops: two of the six sides run along the X axis.
// Positions are in blocks, on the ground plane (X and Z).
package hexgrid

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// squareMetresPerAcre is the size of an acre.
const squareMetresPerAcre = 4046.8564224

// PlotAcres is the size of one hexagon, a player's plot or one of the
// Heart's: about 76 m (153 blocks) from side to side (#368, Tyson
// 20 December 2026: half the width of the first plots, 5 acres).
const PlotAcres = 1.25

// Hex names one hexagon by its axial coordinates. The zero value is the
// heart. Q counts hexagons along +X, and R along +Z.
type Hex struct{ Q, R int }

// Grid is a layout of hexagons of one size round a middle point.
type Grid struct {
	Side             float64 // the length of a hexagon's side, and of the line from its middle to a corner
	CentreX, CentreZ float64 // the middle of the heart
}

// ForAcres returns a grid of hexagons of the given area, with the heart at
// (x, z). It reports false for an area that is not a positive number.
func ForAcres(acres, x, z float64) (Grid, bool) {
	if !(acres > 0) || math.IsInf(acres, 0) || math.IsNaN(x) || math.IsNaN(z) || math.IsInf(x, 0) || math.IsInf(z, 0) {
		return Grid{}, false
	}
	// A hexagon of side s has area 3√3/2 · s². One metre is BlocksPerMetre
	// blocks.
	metres := math.Sqrt(acres * squareMetresPerAcre / (1.5 * math.Sqrt(3)))
	return Grid{Side: metres * world.BlocksPerMetre, CentreX: x, CentreZ: z}, true
}

// Acres returns the area of one hexagon.
func (g Grid) Acres() float64 {
	metres := g.Side / world.BlocksPerMetre
	return 1.5 * math.Sqrt(3) * metres * metres / squareMetresPerAcre
}

// Across returns the distance between two opposite sides of a hexagon, which
// is also the distance between the middles of two neighbours.
func (g Grid) Across() float64 { return math.Sqrt(3) * g.Side }

// Centre returns the middle of a hexagon.
func (g Grid) Centre(h Hex) (x, z float64) {
	return g.CentreX + g.Side*1.5*float64(h.Q), g.CentreZ + g.Side*math.Sqrt(3)*(float64(h.R)+float64(h.Q)/2)
}

// At returns the hexagon that holds the point (x, z). A point exactly on a
// border belongs to one of the hexagons that meet there, always the same
// one.
func (g Grid) At(x, z float64) Hex {
	x, z = x-g.CentreX, z-g.CentreZ
	// Axial coordinates as fractions, then rounded to the nearest hexagon
	// by way of cube coordinates, whose three parts always sum to zero.
	q := (2.0 / 3 * x) / g.Side
	r := (-1.0/3*x + math.Sqrt(3)/3*z) / g.Side
	s := -q - r
	rq, rr, rs := math.Round(q), math.Round(r), math.Round(s)
	dq, dr, ds := math.Abs(rq-q), math.Abs(rr-r), math.Abs(rs-s)
	switch {
	case dq > dr && dq > ds:
		rq = -rr - rs
	case dr > ds:
		rr = -rq - rs
	}
	return Hex{int(rq), int(rr)}
}

// Corners returns the six corners of a hexagon, in order round it.
func (g Grid) Corners(h Hex) [6][2]float64 {
	cx, cz := g.Centre(h)
	var out [6][2]float64
	for i := range out {
		a := float64(i) * math.Pi / 3
		out[i] = [2]float64{cx + g.Side*math.Cos(a), cz + g.Side*math.Sin(a)}
	}
	return out
}

// steps are the six directions to a neighbour, in order round a hexagon.
var steps = [6]Hex{{1, 0}, {0, 1}, {-1, 1}, {-1, 0}, {0, -1}, {1, -1}}

// Neighbours returns the six hexagons that share a side with h.
func (h Hex) Neighbours() [6]Hex {
	var out [6]Hex
	for i, s := range steps {
		out[i] = Hex{h.Q + s.Q, h.R + s.R}
	}
	return out
}

// Ring returns how many hexagons h is from the heart: 0 for the heart, 1
// for the six round it, and so on.
func (h Hex) Ring() int {
	return max(abs(h.Q), abs(h.R), abs(h.Q+h.R))
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Layout says which hexagons are the Heart's and which are the players'.
// A world keeps the layout it was made with, so whoever needs one asks the
// land (worldgen.Land.Layout). There is no layout to fall back on.
type Layout uint8

// Old is the first layout (#368, docs/keep.md): the Heart is the middle and
// three rings, 37 hexagons, about 1070 blocks across, room for the Keep. The
// plots wind outwards from ring 4. Every world from before #549 Phase 2 has
// it, and a stored layout of 0 means it. The numbers are saved: keep them.
const Old Layout = 0

// Home is the layout of #549 Phase 2 (docs/world_hex_map.md): the Heart is
// the middle hexagon alone, the Home Hex, and the plots are homePlots.
const Home Layout = 1

// homePlots is where the Home layout's players live, the first to come
// first. A saved world depends on the order: never change it, only add to
// its end.
//
//   - None is a leveling zone's hexagon (docs/world_hex_map.md).
//   - The first 14 touch no zone but the Mossy Meadowlands, Lv 1 to 3: a new
//     keeper's home has nothing stronger beside it. They are all there are in
//     rings 1 to 3. The nearest come first, and the first five lie together,
//     each touching two of the others, so a family lives side by side.
//   - The last four touch the Goblin Crags, Lv 4 to 6, the next zone up, and
//     none above it.
var homePlots = [...]Hex{
	{0, -1}, {1, -1}, {1, 0}, {2, -1}, {2, 0},
	{1, 1}, {0, 2}, {1, 2}, {0, 3}, {-1, 3}, {-2, 3}, {-3, 3}, {3, -2}, {-1, -2},
	{-1, 0}, {-1, -1}, {-2, 2}, {-2, -1},
}

// Known reports whether there is such a layout.
func (l Layout) Known() bool { return l <= Home }

// oldRings is how many rings round the middle hexagon the Heart of the Old
// layout has with it.
const oldRings = 3

// MostHeart is how many hexagons the largest Heart of any layout has.
const MostHeart = 1 + 3*oldRings*(oldRings+1)

// HeartRings is how many rings round the middle hexagon belong to the Heart
// with it. Nobody's plot is in it.
func (l Layout) HeartRings() int {
	if l == Home {
		return 0
	}
	return oldRings
}

// HeartHexes is how many hexagons the Heart has.
func (l Layout) HeartHexes() int { k := l.HeartRings(); return 1 + 3*k*(k+1) }

// InHeart reports whether h is one of the Heart's hexagons.
func (l Layout) InHeart(h Hex) bool { return h.Ring() <= l.HeartRings() }

// Heart lists the Heart's hexagons: the middle, then each of its rings
// from the inside out, each from its south corner, as plots are placed.
func (l Layout) Heart() []Hex {
	out := make([]Hex, 0, l.HeartHexes())
	out = append(out, Hex{})
	for k := 1; k <= l.HeartRings(); k++ {
		walk(k, func(h Hex) bool {
			out = append(out, h)
			return false
		})
	}
	return out
}

// firstCorner is the corner each ring of plots starts at: steps[1]·k, the
// hexagon straight south of the middle (towards +Z), where the Keep's gate
// faces. The ring is walked from it the way round that steps go.
const firstCorner = 1

// Place returns the hexagon given to the nth to arrive. Place(0) is the
// heart. After it the plots wind outwards in a spiral, ring by ring,
// starting in the first ring past the Heart (ring HeartRings+1), so the
// land stays compact and every new hexagon touches one placed before it
// or the Heart. Each ring starts at its south corner. The Home layout has a
// list of its own instead (homePlots). A negative n gives the heart, and so
// does one past the end of that list.
func (l Layout) Place(n int) Hex {
	if n <= 0 {
		return Hex{}
	}
	if l == Home {
		if n > len(homePlots) {
			return Hex{}
		}
		return homePlots[n-1]
	}
	// Ring k holds 6k hexagons, and rings 1 to k hold 3k(k+1); the plots
	// skip the Heart's rings.
	n += l.HeartHexes() - 1
	ring := 1
	for 3*ring*(ring+1) < n {
		ring++
	}
	i := n - 3*(ring-1)*ring - 1 // the place in the ring, from 0
	h, ok := walk(ring, func(at Hex) bool {
		if i == 0 {
			return true
		}
		i--
		return false
	})
	if !ok {
		panic("hexgrid: a ring is walked past its end") // not reached
	}
	return h
}

// walk goes round ring k from its first corner, calling stop for each
// hexagon in order until it returns true. It returns that hexagon.
func walk(k int, stop func(Hex) bool) (Hex, bool) {
	c := steps[firstCorner]
	h := Hex{c.Q * k, c.R * k}
	for side := 0; side < 6; side++ {
		// From the corner steps[j]·k the side runs along steps[j+2].
		d := steps[(firstCorner+2+side)%6]
		for step := 0; step < k; step++ {
			if stop(h) {
				return h, true
			}
			h = Hex{h.Q + d.Q, h.R + d.R}
		}
	}
	return Hex{}, false
}

// Index returns the place of a hexagon in the order of placing: the n for
// which Place(n) is h. Every hexagon of the Heart gives 0, as the heart
// does: none is a plot. In the Home layout every hexagon that is no plot
// gives 0.
func (l Layout) Index(h Hex) int {
	if l == Home {
		return slices.Index(homePlots[:], h) + 1
	}
	ring := h.Ring()
	if ring <= l.HeartRings() {
		return 0
	}
	n := 3*(ring-1)*ring + 1 - (l.HeartHexes() - 1)
	walk(ring, func(at Hex) bool {
		if at == h {
			return true
		}
		n++
		return false
	})
	return n
}

// Outside returns how far the point (x, z) is outside a hexagon, in blocks:
// the distance to the nearest of the lines its sides lie on that the point
// is beyond. It is negative inside, by the distance to the nearest side.
// Near a corner, outside, it is a little less than the true distance.
//
// The block shader works out the same number, to draw fog over land that is
// not placed.
func (g Grid) Outside(h Hex, x, z float64) float64 {
	cx, cz := g.Centre(h)
	x, z = math.Abs(x-cx), math.Abs(z-cz)
	half := g.Across() / 2
	// Two of the sides are level with the X axis. The others slope.
	return math.Max(z-half, x*math.Sqrt(3)/2+z/2-half)
}
