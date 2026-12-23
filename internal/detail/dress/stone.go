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
// cooler. The block stays full. Joints and shades are one cube deep over
// the stone's own colour, so at 12 cm a wall is one flat grey.
//
// A lit window has a dark frame where it meets the wall, and its glass
// set back one small cube on each side of the wall that can be seen.
type stone struct{}

func init() {
	detail.RegisterBlock(stone{}, world.KeepStone, world.KeepStoneDark, world.KeepStonePale, world.LitWindow)
}

func (stone) Name() string { return "stone" }

func (stone) Claims(*detail.Context) bool { return true }

func (stone) Dress(c *detail.Context, out *detail.Block) {
	if c.Block == world.LitWindow {
		stoneWindow(c, &out.Grid)
		return
	}
	stoneDress(c, &out.Grid)
}

// The shades of single stones. They are defined after the shared stones,
// so at 12 cm, where a shade and the stone behind it tie, the stone wins.
var (
	stoneWarm     = detail.Define(detail.MaterialDef{Name: "stone.warm", RGB: [3]uint8{134, 128, 120}})
	stoneCool     = detail.Define(detail.MaterialDef{Name: "stone.cool", RGB: [3]uint8{108, 111, 120}})
	stoneDarkWarm = detail.Define(detail.MaterialDef{Name: "stone.dark_warm", RGB: [3]uint8{102, 97, 93}})
	stoneDarkDeep = detail.Define(detail.MaterialDef{Name: "stone.dark_deep", RGB: [3]uint8{80, 80, 88}})
	stonePaleWarm = detail.Define(detail.MaterialDef{Name: "stone.pale_warm", RGB: [3]uint8{162, 155, 144}})
	stonePaleCool = detail.Define(detail.MaterialDef{Name: "stone.pale_cool", RGB: [3]uint8{136, 139, 146}})
)

// stoneTones gives a stone's own colour and its two shades.
func stoneTones(b world.BlockID) (body, a, b2 detail.Material) {
	switch b {
	case world.KeepStoneDark:
		return detail.StoneDark, stoneDarkWarm, stoneDarkDeep
	case world.KeepStonePale:
		return detail.StoneLight, stonePaleWarm, stonePaleCool
	}
	return detail.Stone, stoneWarm, stoneCool
}

// stoneDress fills g as a block of the Keep's stone.
func stoneDress(c *detail.Context, g *detail.Grid) {
	body, warm, cool := stoneTones(c.Block)
	g.Fill(body)
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		ax := along(side)
		// At a corner of the wall the last small cube is on two faces. It
		// keeps the stone's own colour, so that at 12 cm, where two cubes
		// are one, the joints of two faces never outweigh the stone.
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
			k := fdiv(y, detail.Cubes)
			hk := detail.Hash(k, ax, 0, 0x7374)
			long, shift := 12+4*int(hk%3), int(hk>>8%20)
			for a := first; a <= last; a++ {
				h := at[ax] + a + shift
				m := body
				switch {
				case fmod(y, detail.Cubes) == 0 || fmod(h, long) == 0:
					m = detail.Mortar
				default:
					switch detail.Hash(k, fdiv(h, long), ax, 0x7375) % 10 {
					case 0:
						m = warm
					case 1:
						m = cool
					}
				}
				if m != body {
					x, y, z := face(side, a, b, 0)
					g.Set(x, y, z, m)
				}
			}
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
