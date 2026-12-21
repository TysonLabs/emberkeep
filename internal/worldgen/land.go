package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// MaxPlayers is how many players' hexagons the world has room for: the two
// rings round the heart, of 6 and of 12. The ring after them is room for the
// fogged land.
const MaxPlayers = 18

// plotRings is how many rings round the heart hold players' hexagons.
const plotRings = 2

// Kind is what a hexagon of land is.
type Kind uint8

const (
	// Beyond is land that does not exist: nothing is generated there.
	Beyond Kind = iota
	// Heart is the server's own hexagon in the middle.
	Heart
	// Plot is a player's hexagon.
	Plot
	// Fog is generated land that nobody controls, next to a placed hexagon.
	// It is seen through fog and cannot be entered or changed.
	Fog
)

// Roads and hearths, in blocks.
const (
	// roadHalfWidth makes a road 6 blocks, 3 m, wide.
	roadHalfWidth = 3.0
	// roadShoulder is how far the ground beside a road is eased towards it.
	roadShoulder = 4.0
	// roadSway is how far a road swings to each side of the straight line.
	roadSway = 9.0
	// roadSmooth is how far along a road its height is averaged, each way.
	roadSmooth = 12
	// hearthFlat is the radius of the level ground at the middle of a
	// placed hexagon, and hearthEase how far beyond it the ground is eased.
	hearthFlat, hearthEase = 9.0, 18.0
	// hearthFloor is the radius of the brick floor at the middle.
	hearthFloor = 4.6
	// dry is the lowest height a road or a hearth stands at: its surface
	// is one block above the water.
	dry = WaterLevel + 2
)

// Land is the layout of a world: which hexagons exist, and whose they are.
// The zero value is a world with the heart alone and seed 0.
type Land struct {
	Seed    uint32
	Players int // hexagons placed after the heart, at most MaxPlayers
}

// New returns the land for a seed and a number of players. The number is
// brought into the range from 0 to MaxPlayers.
func New(seed uint32, players int) Land {
	return Land{Seed: seed, Players: min(max(players, 0), MaxPlayers)}
}

// Grid returns the layout of the hexagons. The heart is in the middle of the
// world.
func (l Land) Grid() hexgrid.Grid {
	g, _ := hexgrid.ForAcres(hexgrid.PlotAcres, world.WorldSizeX/2, world.WorldSizeZ/2)
	return g
}

// placed reports whether a hexagon is the heart or a player's.
func (l Land) placed(h hexgrid.Hex) bool {
	return h.Ring() <= plotRings && hexgrid.Index(h) <= l.Players
}

// Kind returns what a hexagon is.
func (l Land) Kind(h hexgrid.Hex) Kind {
	switch {
	case h == hexgrid.Hex{}:
		return Heart
	case l.placed(h):
		return Plot
	}
	for _, n := range h.Neighbours() {
		if l.placed(n) {
			return Fog
		}
	}
	return Beyond
}

// Owner returns the number of the player who owns a hexagon, from 1. It
// returns 0 for a hexagon that is no player's.
func (l Land) Owner(h hexgrid.Hex) int {
	if h != (hexgrid.Hex{}) && l.placed(h) {
		return hexgrid.Index(h)
	}
	return 0
}

// HexAt returns the hexagon that holds the column at block coordinates
// (x, z).
func (l Land) HexAt(x, z int) hexgrid.Hex {
	return l.Grid().At(float64(x)+0.5, float64(z)+0.5)
}

// KindAt returns what the land is at the column (x, z).
func (l Land) KindAt(x, z int) Kind { return l.Kind(l.HexAt(x, z)) }

// column is what the generator decided for one column of land.
type column struct {
	height int           // solid blocks; the surface block is at height-1
	top    world.BlockID // the surface block
	bridge bool          // the surface is a deck over water, with water under it
}

// eased is the natural height with the ground levelled round the middle of
// a placed hexagon, where its hearth stands.
func (l Land) eased(g hexgrid.Grid, fx, fz float64) float64 {
	h := natural(l.Seed, fx, fz)
	hex := g.At(fx, fz)
	if !l.placed(hex) {
		return h
	}
	cx, cz := g.Centre(hex)
	level := math.Max(dry, natural(l.Seed, cx, cz))
	return level + (h-level)*smoothstep(hearthFlat, hearthFlat+hearthEase, math.Hypot(fx-cx, fz-cz))
}

// road finds the road nearest to a point in a placed hexagon. It returns how
// far the point is from the road's middle line, and the height of the road
// there. With no road, the distance is infinite.
//
// A road joins the middles of two placed neighbours. Its line is the same
// whichever of the two it is worked out from, so the two halves meet at the
// border.
func (l Land) road(g hexgrid.Grid, hex hexgrid.Hex, fx, fz float64) (dist, height float64) {
	dist = math.Inf(1)
	for _, n := range hex.Neighbours() {
		if !l.placed(n) {
			continue
		}
		ax, az := g.Centre(hex)
		bx, bz := g.Centre(n)
		length := math.Hypot(bx-ax, bz-az)
		ux, uz := (bx-ax)/length, (bz-az)/length
		along := (fx-ax)*ux + (fz-az)*uz
		if along < -roadHalfWidth-roadShoulder || along > length+roadHalfWidth+roadShoulder {
			continue
		}
		s := math.Min(length, math.Max(0, along))
		side := (fx-ax)*uz - (fz-az)*ux - sway(s, length)
		d := math.Hypot(side, along-s)
		if d >= dist {
			continue
		}
		// The road's height: the ground along its middle line, averaged so
		// that it rises and falls gently, and never under water.
		sum, count := 0.0, 0.0
		for k := -roadSmooth; k <= roadSmooth; k += 2 {
			t := math.Min(length, math.Max(0, s+float64(k)))
			px, pz := roadLine(ax, az, ux, uz, t, length)
			sum += math.Max(dry, l.eased(g, px, pz))
			count++
		}
		dist, height = d, sum/count
	}
	return dist, height
}

// sway is how far a road is to the side of the straight line, s blocks along
// a line of the given length. The road sways once to each side, and is on
// the straight line at both ends and at the border in the middle. Seen from
// the other end the sway is the same line.
func sway(s, length float64) float64 { return roadSway * math.Sin(2*math.Pi*s/length) }

// roadLine is the point on a road's middle line s blocks along it, for a
// road that starts at (ax, az) and runs along the unit vector (ux, uz).
func roadLine(ax, az, ux, uz, s, length float64) (x, z float64) {
	return ax + ux*s + uz*sway(s, length), az + uz*s - ux*sway(s, length)
}

// columnAt works out the column at (x, z). The land must exist there.
func (l Land) columnAt(g hexgrid.Grid, x, z int) column {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	hex := g.At(fx, fz)
	h := l.eased(g, fx, fz)
	c := column{height: int(h)}
	c.top = surface(l.Seed, x, z, c.height)
	if !l.placed(hex) {
		return c
	}
	cx, cz := g.Centre(hex)
	fromHearth := math.Hypot(fx-cx, fz-cz)
	// The level ground round a hearth stays level: there a road is only a
	// change of surface.
	level := fromHearth <= hearthFlat
	if d, road := l.road(g, hex, fx, fz); d <= roadHalfWidth {
		c.top = world.Dirt
		if !level {
			c.height = int(road)
		}
		if h < WaterLevel {
			// Over water the road is a deck, with the water left under it.
			c.top, c.bridge = world.Planks, true
		}
	} else if d < roadHalfWidth+roadShoulder && h >= WaterLevel && !level {
		// Beside a road the ground is eased up or down to meet it.
		c.height = int(road + (h-road)*smoothstep(roadHalfWidth, roadHalfWidth+roadShoulder, d))
		c.top = surface(l.Seed, x, z, c.height)
	}
	if fromHearth <= hearthFloor {
		c.top, c.bridge = world.Brick, false
	}
	return c
}

// Ground returns the number of solid blocks in the column at (x, z), with
// roads and hearths counted: the surface block is at Ground-1. Trees, water
// and the hearth's stones are not counted. Where no land exists it gives
// the natural height, as Height does.
func (l Land) Ground(x, z int) int {
	g := l.Grid()
	if l.Kind(g.At(float64(x)+0.5, float64(z)+0.5)) == Beyond {
		return Height(l.Seed, x, z)
	}
	return l.columnAt(g, x, z).height
}

// bounds returns the box of columns that holds every hexagon in the list,
// cut to the world.
func bounds(g hexgrid.Grid, hexes []hexgrid.Hex) (x0, z0, x1, z1 int) {
	x0, z0, x1, z1 = world.WorldSizeX, world.WorldSizeZ, 0, 0
	for _, h := range hexes {
		cx, cz := g.Centre(h)
		x0, x1 = min(x0, int(cx-g.Side)-1), max(x1, int(cx+g.Side)+2)
		z0, z1 = min(z0, int(cz-g.Across()/2)-1), max(z1, int(cz+g.Across()/2)+2)
	}
	return max(x0, 0), max(z0, 0), min(x1, world.WorldSizeX), min(z1, world.WorldSizeZ)
}

// Hexes lists every hexagon that exists: the heart, the players' hexagons in
// the order they were placed, then the fogged ones.
func (l Land) Hexes() []hexgrid.Hex {
	var out, fog []hexgrid.Hex
	seen := map[hexgrid.Hex]bool{}
	for n := 0; n <= l.Players; n++ {
		out = append(out, hexgrid.Place(n))
		seen[hexgrid.Place(n)] = true
	}
	for _, h := range out {
		for _, n := range h.Neighbours() {
			if !seen[n] {
				seen[n] = true
				fog = append(fog, n)
			}
		}
	}
	return append(out, fog...)
}

// Generate builds the whole world.
func (l Land) Generate() *world.World {
	w := new(world.World)
	l.fill(w, l.Hexes())
	return w
}

// RockChunks is how many layers of chunks the rock under the land fills
// to the brim: every block below Lift is Stone. Lift is a whole number of
// chunks, so a world made before the land was lifted is lifted by moving
// its chunks up (see LayRock).
const RockChunks = Lift / world.ChunkSize

// LayRock fills every chunk under Lift, in a column of chunks where land
// stands on Lift, with Stone, stored as Stone alone, unless the chunk
// holds blocks already: the rock fill lays under the land. Land stands on
// Lift where the block there is not Air; a canopy hanging past the land's
// edge does not. A world saved before the land was lifted (#368) has its
// chunks moved up by RockChunks, and then this lays the rock under them,
// so it is the world the land makes now.
func LayRock(w *world.World) {
	const n = world.ChunkSize
	for cx := range world.WorldChunksX {
		for cz := range world.WorldChunksZ {
			if w.Chunk(cx, RockChunks, cz) == nil {
				continue
			}
			land := false
			for i := 0; i < n*n && !land; i++ {
				land = w.At(cx*n+i%n, Lift, cz*n+i/n) != world.Air
			}
			for cy := range RockChunks {
				if land && w.Chunk(cx, cy, cz) == nil {
					w.FillChunk(cx, cy, cz, world.Stone)
				}
			}
		}
	}
}

// fill generates the land of the listed hexagons into w. Columns outside
// them are left alone, except under Lift: there the rock fills every chunk
// the land reaches into, whole, so it is stored as Stone alone
// (world.Chunk) and the land's edge has a straight foot. A chunk of the
// rock that holds blocks already is left as it is.
func (l Land) fill(w *world.World, hexes []hexgrid.Hex) {
	g := l.Grid()
	want := map[hexgrid.Hex]bool{}
	for _, h := range hexes {
		want[h] = true
	}
	x0, z0, x1, z1 := bounds(g, hexes)
	var reached [world.WorldChunksZ]bool // in this row of chunks
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if !want[g.At(float64(x)+0.5, float64(z)+0.5)] {
				continue
			}
			reached[z/world.ChunkSize] = true
			c := l.columnAt(g, x, z)
			for y := Lift; y < max(c.height, WaterLevel); y++ {
				b := blockAt(c.top, c.height, y)
				if c.bridge && y < c.height-1 {
					b = world.Air
					if y < WaterLevel {
						b = world.Water
					}
					if bed := Height(l.Seed, x, z); y < bed {
						// The bed of the pond, sand over the rock.
						b = blockAt(world.Sand, bed, y)
					}
				}
				w.Set(x, y, z, b)
			}
		}
		if (x+1)%world.ChunkSize == 0 || x+1 == x1 {
			// This row of chunks is done: lay the rock under it, and store
			// the chunks that are all one block as that block alone.
			cx := x / world.ChunkSize
			for cz, in := range reached {
				for cy := range RockChunks {
					if in && w.Chunk(cx, cy, cz) == nil {
						w.FillChunk(cx, cy, cz, world.Stone)
					}
				}
			}
			reached = [world.WorldChunksZ]bool{}
			w.Settle(cx, z0/world.ChunkSize, cx+1, (z1-1)/world.ChunkSize+1)
		}
	}
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if want[g.At(float64(x)+0.5, float64(z)+0.5)] && hash(x-landShift, z-landShift, l.Seed+saltTree) < treeChance {
				l.plantTree(w, x, z)
			}
		}
	}
	for _, h := range hexes {
		if l.placed(h) {
			l.buildHearth(w, g, h)
		}
	}
}

// buildHearth stands a hearth at the middle of a placed hexagon: a ring of
// stones on the brick floor, with logs laid in it.
func (l Land) buildHearth(w *world.World, g hexgrid.Grid, h hexgrid.Hex) {
	cx, cz := g.Centre(h)
	x, z := int(cx), int(cz)
	y := l.Ground(x, z)
	for dx := -2; dx <= 2; dx++ {
		for dz := -2; dz <= 2; dz++ {
			switch d := dx*dx + dz*dz; {
			case d <= 1:
				w.Set(x+dx, y, z+dz, world.Log)
			case d >= 4 && d <= 5:
				w.Set(x+dx, y, z+dz, world.Stone)
			}
		}
	}
}

// Top returns what the column at (x, z) shows from above, as the land is
// generated: the number of solid blocks, with roads and hearths counted,
// the surface block, and whether a tree grows from it. Water lies over a
// column lower than WaterLevel, except where a road is a deck over it.
// Changes players made are not counted. A picture of the land is drawn
// from it; nothing that runs the world uses it.
func (l Land) Top(g hexgrid.Grid, x, z int) (height int, top world.BlockID, tree bool) {
	c := l.columnAt(g, x, z)
	tree = c.top == world.Grass && hash(x-landShift, z-landShift, l.Seed+saltTree) < treeChance
	return c.height, c.top, tree
}
