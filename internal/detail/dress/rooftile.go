package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// rooftile dresses every block of roof tile and of slate, the Keep's roofs
// and what players build: the tiles are laid in courses across the slope,
// each course a groove one small cube deep from the next, the tiles of a
// course half a tile along from those of the course below, and one tile
// in a few a lighter or a darker one. Red tiles are square and slates are
// longer and lower.
//
// The colours are one small cube deep over the roof's own colour, and the
// grooves one cube wide: at 12 cm a roof is one flat colour.
type rooftile struct{}

func init() { detail.RegisterBlock(rooftile{}, world.RoofTile, world.Slate) }

func (rooftile) Name() string { return "rooftile" }

func (rooftile) Claims(*detail.Context) bool { return true }

func (rooftile) Dress(c *detail.Context, out *detail.Block) { rooftileDress(c, &out.Grid) }

var (
	rooftileSlateLight = detail.Define(detail.MaterialDef{Name: "rooftile.slate_light", RGB: [3]uint8{102, 110, 126}})
	rooftileSlateDark  = detail.Define(detail.MaterialDef{Name: "rooftile.slate_dark", RGB: [3]uint8{68, 75, 90}})
)

// rooftileTiling is how one kind of roof is laid: its colours, and the size of a
// tile in small cubes, up the slope and along the ridge.
type rooftileTiling struct {
	body, light, dark detail.Material
	course, wide      int
}

func rooftileTilingOf(b world.BlockID) rooftileTiling {
	if b == world.Slate {
		return rooftileTiling{detail.Slate, rooftileSlateLight, rooftileSlateDark, 3, 6}
	}
	return rooftileTiling{detail.RoofTile, detail.RoofTileLit, detail.RoofTileDim, 4, 4}
}

// rooftileSlope gives the level axis a roof climbs along at c: 0 (east and
// west) or 2. A stepped roof has a block of its own kind a step up or
// down on that axis; a flat one climbs across its rows.
func rooftileSlope(c *detail.Context) int {
	x := c.Same(1, 1, 0) || c.Same(-1, 1, 0) || c.Same(1, -1, 0) || c.Same(-1, -1, 0)
	z := c.Same(0, 1, 1) || c.Same(0, 1, -1) || c.Same(0, -1, 1) || c.Same(0, -1, -1)
	if x != z {
		if x {
			return 0
		}
		return 2
	}
	if (c.Same(1, 0, 0) || c.Same(-1, 0, 0)) && !(c.Same(0, 0, 1) || c.Same(0, 0, -1)) {
		return 2
	}
	return 0
}

// rooftileDress fills g as a block of a roof.
func rooftileDress(c *detail.Context, g *detail.Grid) {
	t := rooftileTilingOf(c.Block)
	g.Fill(t.body)
	slope := rooftileSlope(c)
	ridge := 2 - slope
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	// tile gives the colour of the tile at r along the ridge in course k.
	tile := func(k, r int) detail.Material {
		n := fdiv(r+(k&1)*(t.wide/2), t.wide)
		switch h := detail.Hash(k, n, slope, 0x726f6f) % 16; {
		case h < 1:
			return t.light
		case h < 3:
			return t.dark
		}
		return t.body
	}
	// A groove at the edge of the block shows the side of the block next
	// to it. It is cut only where that is air or more roof: not where
	// the wall under the roof would show through it.
	clear := func(d [3]int) bool { return c.Open(d[0], d[1], d[2]) || c.Same(d[0], d[1], d[2]) }
	var down, up [3]int
	down[slope], up[slope] = -1, 1
	var p [3]int
	// The top: courses up the slope.
	if c.Open(0, 1, 0) {
		lowClear, highClear := clear(down), clear(up)
		p[1] = detail.Cubes - 1
		for i := 0; i < detail.Cubes; i++ {
			s := at[slope] + i
			groove := fmod(s, t.course) == 0 && (i > 0 || lowClear) && (i < detail.Cubes-1 || highClear)
			for j := 0; j < detail.Cubes; j++ {
				p[slope], p[ridge] = i, j
				m := detail.Empty
				if !groove {
					m = tile(fdiv(s, t.course), at[ridge]+j)
				}
				g.Set(p[0], p[1], p[2], m)
			}
		}
	}
	// The risers of the steps: courses up them.
	underClear, overClear := clear([3]int{0, -1, 0}), clear([3]int{0, 1, 0})
	for _, n := range [2][3]int{down, up} {
		if !c.Open(n[0], n[1], n[2]) {
			continue
		}
		p[slope] = 0
		if n[slope] > 0 {
			p[slope] = detail.Cubes - 1
		}
		for y := 0; y < detail.Cubes; y++ {
			s := at[1] + y
			groove := fmod(s, t.course) == 0 && (y > 0 || underClear) && (y < detail.Cubes-1 || overClear)
			for j := 0; j < detail.Cubes; j++ {
				p[1], p[ridge] = y, j
				m := detail.Empty
				if !groove {
					m = tile(fdiv(s, t.course)+7919, at[ridge]+j)
				}
				g.Set(p[0], p[1], p[2], m)
			}
		}
	}
}
