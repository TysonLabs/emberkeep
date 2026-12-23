package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// stone dresses the Keep's three stones and its lit windows, in the Keep
// and in what players build.
//
// Stone is most of what there is to see of the Keep, so it is the
// cheapest recipe (docs/detail.md, rule 8): great ashlar blocks, a course
// to each block of height and two or three blocks long, with mortar
// joints one small cube wide and one stone in five a shade warmer or
// cooler. A top that can be seen is paved: setts in rows, each row's
// joints where it likes, in the same three shades, so a floor, a wall
// walk and a stair's tread are laid stone by stone. The block stays
// full: joints and shades are one cube deep over the stone's own colour.
//
// Its colours are the tiles' own (the mean of a block's tile, a little
// lighter for the stones and darker for the joints), so a wall does not
// change colour where detail ends.
//
// At 12 cm a joint one small cube wide is gone and stone would be one
// flat grey, less than its tile shows: stone is plain at Coarse
// (PlainWhenCoarse), and costs nothing past Fine's reach.
//
// A lit window has a dark frame where it meets the wall, and its glass
// set back one small cube on each side of the wall that can be seen.
type stone struct{}

func init() {
	detail.RegisterBlock(stone{}, world.KeepStone, world.KeepStoneDark, world.KeepStonePale, world.LitWindow)
}

func (stone) Name() string { return "stone" }

func (stone) Claims(*detail.Context) bool { return true }

// PlainWhenCoarse: the tile has the courses and the panes that 12 cm
// cubes cannot show.
func (stone) PlainWhenCoarse() bool { return true }

func (stone) Dress(c *detail.Context, out *detail.Block) {
	if c.Block == world.LitWindow {
		stoneWindow(c, &out.Grid)
		return
	}
	stoneDress(c, &out.Grid)
}

// stoneKind is the colours of one of the Keep's stones: its own, two
// shades of single stones, and its joints.
type stoneKind struct {
	body, warm, cool, mortar detail.Material
}

func stoneDefine(name string, rgb [3]uint8, grain int) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "stone." + name, RGB: rgb, Grain: detail.Speckle(grain)})
}

// The three stones. Each body is a little lighter than the mean of the
// block's tile (83, 56 and 116 of grey), and its joints darker, so a
// wall of detail has the tile's mean. The shades are defined after the
// bodies: where a shade and the stone behind it tie, the stone wins.
var (
	stoneKeep = stoneKind{
		body:   stoneDefine("keep", [3]uint8{89, 89, 94}, 16),
		warm:   stoneDefine("warm", [3]uint8{99, 95, 91}, 16),
		cool:   stoneDefine("cool", [3]uint8{79, 82, 92}, 16),
		mortar: stoneDefine("keep_joint", [3]uint8{58, 58, 63}, 10),
	}
	stoneDark = stoneKind{
		body:   stoneDefine("dark", [3]uint8{61, 61, 66}, 18),
		warm:   stoneDefine("dark_warm", [3]uint8{70, 66, 63}, 18),
		cool:   stoneDefine("dark_deep", [3]uint8{51, 52, 60}, 18),
		mortar: stoneDefine("dark_joint", [3]uint8{38, 38, 43}, 10),
	}
	stonePale = stoneKind{
		body:   stoneDefine("pale", [3]uint8{124, 122, 119}, 14),
		warm:   stoneDefine("pale_warm", [3]uint8{136, 130, 120}, 14),
		cool:   stoneDefine("pale_cool", [3]uint8{111, 114, 121}, 14),
		mortar: stoneDefine("pale_joint", [3]uint8{84, 83, 82}, 10),
	}
)

// stoneTones gives a stone's colours.
func stoneTones(b world.BlockID) *stoneKind {
	switch b {
	case world.KeepStoneDark:
		return &stoneDark
	case world.KeepStonePale:
		return &stonePale
	}
	return &stoneKeep
}

// A sett of the paving is stoneSettLong small cubes long (east) and
// stoneSettDeep deep (south), its joints included: the study's cobbles.
const stoneSettLong, stoneSettDeep = 8, 6

// stoneDress fills g as a block of the Keep's stone.
func stoneDress(c *detail.Context, g *detail.Grid) {
	k := stoneTones(c.Block)
	g.Fill(k.body)
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		ax := along(side)
		// At a corner of the wall the last small cube is on two faces. It
		// keeps the stone's own colour, so a corner is a whole stone.
		var low, high [3]int
		low[ax], high[ax] = -1, 1
		first, last := 0, detail.Cubes-1
		if c.Open(low[0], 0, low[2]) {
			first++
		}
		if c.Open(high[0], 0, high[2]) {
			last--
		}
		for b := 0; b < detail.Cubes; b++ {
			y := at[1] + b
			// A course is one block high. Its stones are 12, 16 or 20
			// small cubes long, and start somewhere of their own.
			course := fdiv(y, detail.Cubes)
			hk := detail.Hash(course, ax, 0, 0x7374)
			long, shift := 12+4*int(hk%3), int(hk>>8%20)
			for a := first; a <= last; a++ {
				h := at[ax] + a + shift
				m := k.body
				switch {
				case fmod(y, detail.Cubes) == 0 || fmod(h, long) == 0:
					m = k.mortar
				default:
					switch detail.Hash(course, fdiv(h, long), ax, 0x7375) % 10 {
					case 0:
						m = k.warm
					case 1:
						m = k.cool
					}
				}
				if m != k.body {
					x, y, z := face(side, a, b, 0)
					g.Set(x, y, z, m)
				}
			}
		}
	}
	if c.Open(0, 1, 0) {
		stonePave(c, g, k)
	}
}

// stonePave lays the top of a block as paving: rows of setts that run
// east, each row's joints set off from the next row's, flush joints one
// small cube wide, and two stones in five a shade warmer or cooler. It
// is counted on the world's grid, so a floor is one paving. The outer
// ring of the top keeps what the walls' sides gave it.
func stonePave(c *detail.Context, g *detail.Grid, k *stoneKind) {
	x0, z0 := c.X*detail.Cubes, c.Z*detail.Cubes
	for z := 0; z < detail.Cubes; z++ {
		row := fdiv(z0+z, stoneSettDeep)
		shift := int(detail.Hash(row, 0, 1, 0x70617665) >> 8 % stoneSettLong)
		for x := 0; x < detail.Cubes; x++ {
			// The edge of a top that ends at a wall's side is the top
			// course of that side.
			if (x == 0 && c.Open(-1, 0, 0)) || (x == detail.Cubes-1 && c.Open(1, 0, 0)) || (z == 0 && c.Open(0, 0, -1)) || (z == detail.Cubes-1 && c.Open(0, 0, 1)) {
				continue
			}
			h := x0 + x + shift
			m := k.body
			switch {
			case fmod(z0+z, stoneSettDeep) == 0 || fmod(h, stoneSettLong) == 0:
				m = k.mortar
			default:
				switch detail.Hash(row, fdiv(h, stoneSettLong), 2, 0x70617666) % 5 {
				case 0:
					m = k.warm
				case 1:
					m = k.cool
				}
			}
			g.Set(x, detail.Cubes-1, z, m)
		}
	}
}

// stoneWindow fills g as a block of lit window: lit glass, a dark frame
// one small cube wide against each block of the wall round it, and the
// glass set back on each side of the wall that can be seen.
func stoneWindow(c *detail.Context, g *detail.Grid) {
	g.Fill(detail.GlassLit)
	for i := range detail.Sides {
		n := &detail.Sides[i].Normal
		if c.Same(n[0], n[1], n[2]) || c.Open(n[0], n[1], n[2]) {
			continue
		}
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				x, y, z := face(i, a, b, 0)
				g.Set(x, y, z, detail.TimberDark)
			}
		}
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				if x, y, z := face(side, a, b, 0); g.At(x, y, z) == detail.GlassLit {
					g.Set(x, y, z, detail.Empty)
				}
			}
		}
	}
}
