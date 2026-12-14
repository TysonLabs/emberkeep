package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The rules of the land: where a player may go, and what they may change.
// They are here, with the layout they depend on, so that a server can apply
// them. The client applies them too, to answer at once.

const (
	// roadClearance is how high above a road nothing may be built, in
	// blocks: room for a rider and a cart.
	roadClearance = 10
	// MistDepth is how far into fogged land, in blocks, the fog becomes
	// complete.
	MistDepth = 110.0
	// MistEdge is how thick the fog is at once past the border, so that the
	// edge of the placed land shows.
	MistEdge = 0.3
)

// Open reports whether players may stand at (x, z): on the heart or on any
// player's land. Fogged land, and where there is no land, are closed.
func (l Land) Open(x, z float64) bool {
	if math.IsNaN(x) || math.IsNaN(z) || math.IsInf(x, 0) || math.IsInf(z, 0) {
		return false
	}
	k := l.Kind(l.Grid().At(x, z))
	return k == Heart || k == Plot
}

// MayEdit reports whether a player, numbered from 1, may change the block
// at (x, y, z). A player changes blocks only in their own hexagon, and not
// the roads through it, the air a road needs, or the hearth at its middle.
func (l Land) MayEdit(player, x, y, z int) bool {
	if player < 1 || !world.InWorld(x, y, z) {
		return false
	}
	g := l.Grid()
	fx, fz := float64(x)+0.5, float64(z)+0.5
	hex := g.At(fx, fz)
	if l.Owner(hex) != player {
		return false
	}
	c := l.columnAt(g, x, z)
	cx, cz := g.Centre(hex)
	if math.Hypot(fx-cx, fz-cz) <= hearthFloor {
		return false
	}
	if d, _ := l.road(g, hex, fx, fz); d <= roadHalfWidth {
		return y >= c.height+roadClearance
	}
	return true
}

// Mist returns how much fog lies over the land at (x, z), from 0 for none to
// 1 for land that cannot be seen. Placed land has none. Past its border the
// fog is MistEdge thick at once, thickens with the distance from the
// nearest placed hexagon, and is complete MistDepth blocks from it.
//
// The block shader works out the same number for every point it draws.
func (l Land) Mist(x, z float64) float64 {
	g := l.Grid()
	nearest := math.Inf(1)
	for n := 0; n <= l.Players; n++ {
		nearest = math.Min(nearest, g.Outside(hexgrid.Place(n), x, z))
	}
	if nearest <= 0 {
		return 0
	}
	return MistEdge + (1-MistEdge)*math.Min(1, nearest/MistDepth)
}

// Placed lists the middles of the placed hexagons: the heart, then each
// player's, in order.
func (l Land) Placed() [][2]float64 {
	g := l.Grid()
	out := make([][2]float64, 0, l.Players+1)
	for n := 0; n <= l.Players; n++ {
		x, z := g.Centre(hexgrid.Place(n))
		out = append(out, [2]float64{x, z})
	}
	return out
}

// Join places one more player, and changes the world w to match. w must be
// a world this land generated, with any changes players have made since.
// It returns the new land, and false with nothing changed when the land is
// full.
//
// Every column that the new layout generates differently is replaced: the
// new player's hexagon, the fogged land that comes into being, and a strip
// where each new road runs. What players built there is lost: a road goes
// through. Every other column keeps the changes players have made.
func (l Land) Join(w *world.World) (Land, bool) {
	if l.Players >= MaxPlayers {
		return l, false
	}
	next := Land{Seed: l.Seed, Players: l.Players + 1}
	before, after := l.Generate(), next.Generate()
	x0, z0, x1, z1 := bounds(next.Grid(), next.Hexes())
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			same := true
			for y := 0; y < world.WorldSizeY && same; y++ {
				same = before.At(x, y, z) == after.At(x, y, z)
			}
			if same {
				continue
			}
			for y := 0; y < world.WorldSizeY; y++ {
				if b := after.At(x, y, z); w.At(x, y, z) != b || w.PartAt(x, y, z) != nil {
					w.Set(x, y, z, b)
				}
			}
		}
	}
	return next, true
}
