package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// hearthstone is the ring of stones round one hearth: the one at the middle
// of each player's plot, the first thing they see of the land, and the
// Hearthyard's (worldgen's buildHearth). Twelve boulders, no two in a row
// alike, each rounded off by a small cube; every other one that is seen
// has a sign cut in it, a flame, a leaf or a house.
//
// Where a hearth stands is the land's own geometry; whether a block is a
// stone of it is read from the block, and from the paving under it, so a
// ring with a gap in it has a gap.
type hearthstone struct{ x, z int }

func init() { detail.RegisterPlace("hearthstone", hearthstones) }

func hearthstones(s detail.Site) []detail.Place {
	var out []detail.Place
	add := func(x, z int) { out = append(out, &hearthstone{s.X + x, s.Z + z}) }
	if x, _, z, ok := s.Plan.HearthAt(); ok {
		add(x, z)
	}
	g, _ := hexgrid.ForAcres(hexgrid.PlotAcres, 0, 0)
	for n := 1; n <= worldgen.MaxPlayers; n++ {
		x, z := g.Centre(hexgrid.Layout(s.Layout).Place(n))
		// As the land rounds it: from the world's corner, not the Keep's.
		out = append(out, &hearthstone{int(float64(s.X) + x), int(float64(s.Z) + z)})
	}
	return out
}

func (*hearthstone) Name() string { return "hearthstone" }

func (h *hearthstone) Bounds() (lo, hi [3]int) {
	return [3]int{h.x - 2, 1, h.z - 2}, [3]int{h.x + 3, world.WorldSizeY, h.z + 3}
}

func (h *hearthstone) Claims(c *detail.Context) bool {
	dx, dz := c.X-h.x, c.Z-h.z
	d := dx*dx + dz*dz
	return c.Block == world.Stone && d >= 4 && d <= 5 && (c.At(0, -1, 0) == world.Flagstone || c.At(0, -1, 0) == world.Brick)
}

// The stones' colours, round the tile of stone's own mean.
var (
	hearthstoneBody = [3]detail.Material{
		hearthstoneDefine("grey", 122, 121, 120),
		hearthstoneDefine("warm", 136, 125, 110),
		hearthstoneDefine("cool", 108, 112, 122),
	}
	hearthstoneTop  = hearthstoneDefine("worn", 148, 144, 136)
	hearthstoneMoss = hearthstoneDefine("moss", 94, 118, 64)
	hearthstoneCut  = hearthstoneDefine("cut", 62, 60, 62)
)

func hearthstoneDefine(name string, r, g, b uint8) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "hearthstone." + name, RGB: [3]uint8{r, g, b}, Grain: detail.Speckle(14)})
}

// hearthstoneSigns are what is cut in the stones, from the top row down.
var hearthstoneSigns = [3][detail.Cubes]string{
	{"........", "....#...", "...##...", "..####..", "..####..", "..####..", "...##...", "........"}, // a flame
	{"........", ".....##.", "...####.", "..####..", "..###...", "..##....", ".#......", "........"}, // a leaf
	{"........", "...##...", "..####..", ".######.", "..####..", "..#..#..", "..#..#..", "........"}, // a house
}

// sign gives the sign on a stone, or -1: on the four in the middle of each
// side, and on one of the pair between, so plain stones stand between.
func (h *hearthstone) sign(dx, dz int) int {
	switch {
	case dx == 0:
		return 0
	case dz == 0:
		return 1
	case dx*dz == 2:
		return 2
	}
	return -1
}

func (h *hearthstone) Dress(c *detail.Context, out *detail.Block) {
	const last = detail.Cubes - 1
	g := &out.Grid
	dx, dz := c.X-h.x, c.Z-h.z
	body := hearthstoneBody[fmod(2*dx+dz, 3)]
	g.Fill(body)
	// Round it: its upright corners, so a groove parts it from the next, and
	// the top's edge.
	top := c.Open(0, 1, 0)
	for y := 0; y < detail.Cubes; y++ {
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				edges := 0
				if x == 0 || x == last {
					edges++
				}
				if z == 0 || z == last {
					edges++
				}
				if top && y == last {
					edges++
				}
				if edges > 1 {
					g.Set(x, y, z, detail.Empty)
				}
			}
		}
	}
	if top {
		moss := c.Hash(0x68730001)
		for z := 1; z < last; z++ {
			for x := 1; x < last; x++ {
				m := hearthstoneTop
				if detail.Hash(int(moss%8)+x/2, c.X, z/2+c.Z, 0x68730002)%5 == 0 {
					m = hearthstoneMoss
				}
				g.Set(x, last, z, m)
			}
		}
	}
	n := h.sign(dx, dz)
	if n < 0 {
		return
	}
	for _, side := range walls {
		s := &detail.Sides[side].Normal
		// Only the way out from the fire.
		if !open(c, side) || s[0]*dx+s[2]*dz < 2 {
			continue
		}
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				if hearthstoneSigns[n][last-b][a] == '#' {
					x, y, z := face(side, a, b, 0)
					g.Set(x, y, z, detail.Empty)
					x, y, z = face(side, a, b, 1)
					g.Set(x, y, z, hearthstoneCut)
				}
			}
		}
	}
}
