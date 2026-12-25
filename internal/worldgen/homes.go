package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The look proposed for a player's own hexagon beside the wild meadow
// (#570, docs/meadow.md "The home beside it"): a flagstone plaza round the
// hearth, a paved path with lanterns, a fence and hedges. It is for pictures
// only: no world that is kept is made with it.

// The sizes of the look, in blocks from the hearth. They are tuning values.
const (
	homePlaza  = 8.6  // the plaza's edge
	homeFence  = 21.0 // the ring of fence and hedge
	homePath   = 44.0 // where the paving of the road ends
	homeGate   = 4.5  // the gap in the ring, each way from a road's middle
	homeLamps  = 8.0  // from one pair of lanterns to the next
	homePoints = 1440 // places looked at round a ring
)

var previewHomes bool

// PreviewHomes has every Land made after it by New dress the players'
// hexagons. Only a picture or a measurement calls it (-meadow).
func PreviewHomes(on bool) { previewHomes = on }

// dressHome dresses the hexagon h of a player round its hearth.
func (l Land) dressHome(w *world.World, g hexgrid.Grid, h hexgrid.Hex) {
	cx, cz := g.Centre(h)
	// at gives the height of the land in a column, and how far its road is.
	at := func(x, z int) (y int, road float64, ok bool) {
		fx, fz := float64(x)+0.5, float64(z)+0.5
		if g.At(fx, fz) != h {
			return 0, 0, false
		}
		c := l.columnAt(g, x, z)
		road, _ = l.road(g, h, fx, fz)
		return c.height, road, !c.bridge && c.height > WaterLevel
	}
	put := func(x, y, z int, b world.BlockID) {
		if w.At(x, y, z) == world.Air {
			w.Set(x, y, z, b)
		}
	}
	for dx := -int(homePath); dx <= int(homePath); dx++ {
		for dz := -int(homePath); dz <= int(homePath); dz++ {
			x, z := int(cx)+dx, int(cz)+dz
			d := math.Hypot(float64(x)+0.5-cx, float64(z)+0.5-cz)
			y, road, ok := at(x, z)
			if !ok || d > homePath {
				continue
			}
			switch {
			case d <= homePlaza-1.2:
				w.Set(x, y-1, z, world.Flagstone)
			case d <= homePlaza:
				w.Set(x, y-1, z, world.KeepStonePale) // its kerb
			case road <= roadHalfWidth-0.8:
				w.Set(x, y-1, z, world.Flagstone)
			case math.Abs(d-homeFence) <= 0.7 && road > homeGate:
				// Four stretches of hedge, and a fence between them.
				turn := math.Mod(math.Atan2(float64(dz), float64(dx))+2*math.Pi, math.Pi/2) / (math.Pi / 2)
				if turn > 0.25 && turn < 0.75 {
					put(x, y, z, world.Leaves)
					put(x, y+1, z, world.Leaves)
				} else {
					if (x+z)%4 == 0 {
						put(x, y, z, world.Timber)
					}
					put(x, y+1, z, world.Timber)
				}
			}
		}
	}
	// A post with a lantern on each side of the path.
	for r := homePlaza + 4; r < homePath; r += homeLamps {
		before := math.Inf(1)
		for i := range homePoints + 1 {
			a := 2 * math.Pi * float64(i) / homePoints
			x, z := int(math.Floor(cx+r*math.Cos(a))), int(math.Floor(cz+r*math.Sin(a)))
			y, road, ok := at(x, z)
			if i > 0 && ok && (before < roadHalfWidth+0.6) != (road < roadHalfWidth+0.6) {
				for up := range 3 {
					put(x, y+up, z, world.Timber)
				}
				put(x, y+3, z, world.Lantern)
			}
			before = road
		}
	}
}
