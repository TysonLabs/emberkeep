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
	// MistEdge is the fog that gathers in the first MistBlend blocks past
	// the border, on top of the fog that thickens all the way to MistDepth,
	// so that the edge of the placed land shows.
	MistEdge = 0.3
	// MistBlend is how many blocks MistEdge takes to gather. It is not
	// there at once: from a distance that is a hard line down the view.
	MistBlend = 48.0
)

// Open reports whether players may stand at (x, z): in the Heart, on any
// player's land, in a leveling zone or in the wild. Fogged land, and where there is no land, are closed.
func (l Land) Open(x, z float64) bool {
	if math.IsNaN(x) || math.IsNaN(z) || math.IsInf(x, 0) || math.IsInf(z, 0) {
		return false
	}
	k := l.Kind(l.Grid().At(x, z))
	return k != Beyond && k != Fog
}

// FitsOpen reports whether an axis-aligned square centred at (x, z) lies
// wholly on open land. half is the distance from its centre to each side.
// Checking only its corners is insufficient at a concave vertex where two
// placed hexagons meet and a closed hexagon forms a narrow notch between
// them.
func (l Land) FitsOpen(x, z, half float64) bool {
	if !(half >= 0) || math.IsInf(half, 0) || !l.Open(x, z) {
		return false
	}
	for _, dx := range []float64{-half, half} {
		for _, dz := range []float64{-half, half} {
			if !l.Open(x+dx, z+dz) {
				return false
			}
		}
	}
	// A straight hexagon edge cannot enter and leave a square without
	// putting one of its corners on the closed side. The remaining case is
	// a grid vertex inside the square. Probe its six incident sectors.
	g := l.Grid()
	for _, v := range g.Corners(g.At(x, z)) {
		if math.Abs(v[0]-x) >= half || math.Abs(v[1]-z) >= half {
			continue
		}
		const probe = 1e-4
		for i := 0; i < 6; i++ {
			a := (float64(i) + 0.5) * math.Pi / 3
			if !l.Open(v[0]+probe*math.Cos(a), v[1]+probe*math.Sin(a)) {
				return false
			}
		}
	}
	return true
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

// OnHearth reports whether the column at (x, z) is on the floor of a hearth
// that stands: the brick circle, which nobody may build on.
func (l Land) OnHearth(x, z int) bool {
	g := l.Grid()
	fx, fz := float64(x)+0.5, float64(z)+0.5
	hex := g.At(fx, fz)
	if !l.hearth(hex) {
		return false
	}
	cx, cz := g.Centre(hex)
	return math.Hypot(fx-cx, fz-cz) <= hearthFloor
}

// Mist returns how much fog lies over the land at (x, z), from 0 for none to
// 1 for land that cannot be seen. Placed land has none. Past its border the
// fog begins at nothing, gathers quickly over the first MistBlend blocks,
// thickens with the distance from the nearest placed hexagon, and is
// complete MistDepth blocks from it.
//
// The block shader works out the same number for every point it draws.
func (l Land) Mist(x, z float64) float64 {
	g := l.Grid()
	nearest := math.Inf(1)
	for _, h := range l.openHexes() {
		nearest = math.Min(nearest, g.Outside(h, x, z))
	}
	if nearest <= 0 {
		return 0
	}
	t := math.Min(1, nearest/MistBlend)
	return MistEdge*t*t*(3-2*t) + (1-MistEdge)*math.Min(1, nearest/MistDepth)
}

// Placed lists the middles of the placed hexagons: the Heart's, the
// middle first, then each player's, in order, then the bog's, the meadow's, the crags', the Amberwood's and the mountain's, then the wild ones. There are at most MaxPlaced.
func (l Land) Placed() [][2]float64 {
	g := l.Grid()
	hexes := l.openHexes()
	out := make([][2]float64, 0, len(hexes))
	for _, h := range hexes {
		x, z := g.Centre(h)
		out = append(out, [2]float64{x, z})
	}
	return out
}

// Homes lists the middle of each player's hexagon, in order.
func (l Land) Homes() [][2]float64 {
	g := l.Grid()
	out := make([][2]float64, 0, l.Players)
	for n := 1; n <= l.Players; n++ {
		x, z := g.Centre(l.Layout.Place(n))
		out = append(out, [2]float64{x, z})
	}
	return out
}

// Hearths lists the hearth in the Keep's Hearthyard, or in the middle of the
// Home Hex, then the middle of
// each player's hexagon, in order.
func (l Land) Hearths() [][2]float64 {
	g := l.Grid()
	var out [][2]float64
	if x, _, z, ok := l.KeepHearth(); ok {
		out = append(out, [2]float64{float64(x) + 0.5, float64(z) + 0.5}) // the embers' middle
	} else if !l.HasKeep() {
		x, z := g.Centre(hexgrid.Hex{})
		out = append(out, [2]float64{x, z})
	}
	for _, h := range l.placedHexes() {
		if !l.Layout.InHeart(h) && l.hearth(h) {
			x, z := g.Centre(h)
			out = append(out, [2]float64{x, z})
		}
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
// where each new road runs. Every other column keeps the changes players have
// made. In the Old layout what players built where a road comes is lost: the
// road goes through. In the Home layout a road can cross an earlier player's
// plot, so there it goes round every block they changed.
func (l Land) Join(w *world.World) (Land, bool) {
	if l.Players >= MaxPlayers {
		return l, false
	}
	next := l
	next.Players++
	before, after := l.Generate(), next.Generate()
	x0, z0, x1, z1 := bounds(next.Grid(), next.Hexes())
	// Trees rooted in the outermost hexagons can hang over these bounds.
	// Include their whole canopy so Join also installs or removes those
	// generated leaves.
	x0, z0 = max(0, x0-maxTreeReach), max(0, z0-maxTreeReach)
	x1, z1 = min(world.WorldSizeX, x1+maxTreeReach), min(world.WorldSizeZ, z1+maxTreeReach)
	// The rock under the land fills whole chunks (see fill), so it reaches
	// to the edges of the chunks the land touches.
	const n = world.ChunkSize
	x0, z0 = x0/n*n, z0/n*n
	x1, z1 = min(world.WorldSizeX, (x1+n-1)/n*n), min(world.WorldSizeZ, (z1+n-1)/n*n)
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
				if l.Layout == hexgrid.Home && (w.At(x, y, z) != before.At(x, y, z) || w.PartAt(x, y, z) != nil || len(w.Fittings(x, y, z)) != 0) {
					continue
				}
				if b := after.At(x, y, z); w.At(x, y, z) != b || w.PartAt(x, y, z) != nil {
					w.Set(x, y, z, b)
				}
			}
		}
	}
	w.Settle(x0/n, z0/n, x1/n, z1/n)
	return next, true
}
