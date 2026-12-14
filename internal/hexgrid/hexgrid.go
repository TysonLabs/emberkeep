// Package hexgrid divides the land into hexagons. Each player owns one, and
// the server owns the heart in the middle. It only does the geometry: which
// hexagon a place is in, where hexagons are, and the order they are placed
// in. It does not depend on a graphics library.
//
// Hexagons have flat tops: two of the six sides run along the X axis.
// Positions are in blocks, on the ground plane (X and Z).
package hexgrid

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// squareMetresPerAcre is the size of an acre.
const squareMetresPerAcre = 4046.8564224

// PlotAcres is the size of one player's hexagon: 153 m from side to side.
const PlotAcres = 5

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

// Place returns the hexagon given to the nth to arrive. Place(0) is the
// heart. After it the hexagons wind outwards in a spiral, ring by ring, so
// the land stays compact and every new hexagon touches one placed before
// it. A negative n gives the heart.
func Place(n int) Hex {
	if n <= 0 {
		return Hex{}
	}
	// Ring k holds 6k hexagons, and rings 1 to k hold 3k(k+1).
	ring := 1
	for 3*ring*(ring+1) < n {
		ring++
	}
	i := n - 3*(ring-1)*ring - 1 // the place in the ring, from 0
	// A ring starts at its corner in the last direction, and each of its
	// six sides runs in one of the directions in turn.
	h := Hex{steps[4].Q * ring, steps[4].R * ring}
	for side := 0; side < 6; side++ {
		for step := 0; step < ring; step++ {
			if i == 0 {
				return h
			}
			h = Hex{h.Q + steps[side].Q, h.R + steps[side].R}
			i--
		}
	}
	return h
}

// Index returns the place of a hexagon in the order of placing: the n for
// which Place(n) is h. The heart is 0.
func Index(h Hex) int {
	ring := h.Ring()
	if ring == 0 {
		return 0
	}
	// Walk the ring as Place does, counting.
	n := 3*(ring-1)*ring + 1
	at := Hex{steps[4].Q * ring, steps[4].R * ring}
	for side := 0; side < 6; side++ {
		for step := 0; step < ring; step++ {
			if at == h {
				return n
			}
			at = Hex{at.Q + steps[side].Q, at.R + steps[side].R}
			n++
		}
	}
	return n // not reached: every hexagon of a ring is on the walk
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
