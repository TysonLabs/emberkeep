package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// plaster dresses every block of plaster, the panels of the Keep's houses
// and what players build: on each side of a wall that can be seen it is
// set back one small cube, so the timbers beside it stand proud, and here
// and there it has a worn patch. Its top and its foot stay where they
// are: it is walked on as before.
//
// At 12 cm the step is gone and plaster is one flat cream with a few worn
// patches.
type plaster struct{}

func init() { detail.RegisterBlock(plaster{}, world.Plaster) }

func (plaster) Name() string { return "plaster" }

func (plaster) Claims(*detail.Context) bool { return true }

func (plaster) Dress(c *detail.Context, out *detail.Block) { plasterDress(c, &out.Grid) }

// worn reports whether the plaster at the small cube (h, y) of a wall,
// counted on the world's grid along the wall and up it, is a worn patch:
// one wall in four has a patch for each two blocks of its length.
func plasterWorn(h, y, axis int) bool {
	const wide, tall = 2 * detail.Cubes, detail.Cubes
	k := detail.Hash(fdiv(h, wide), fdiv(y, tall), axis, 0x706c61)
	if k&3 != 0 {
		return false
	}
	x0, w := int(k>>4%10), 3+int(k>>8%4)
	y0, t := int(k>>12%5), 2+int(k>>16%2)
	u, v := fmod(h, wide), fmod(y, tall)
	return u >= x0 && u < x0+w && v >= y0 && v < y0+t
}

// plasterDress fills g as a block of plaster.
func plasterDress(c *detail.Context, g *detail.Grid) {
	g.Fill(detail.Plaster)
	plasterSetBack(c, g)
}

// plasterSetBack takes the plaster out of the outermost layer of each side of a
// wall that can be seen, and wears the plaster behind it. Cubes of any
// other material (a brace, a beam) stay, and so stand proud.
func plasterSetBack(c *detail.Context, g *detail.Grid) {
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		ax := along(side)
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				if x, y, z := face(side, a, b, 1); g.At(x, y, z) == detail.Plaster && plasterWorn(at[ax]+a, at[1]+b, ax) {
					g.Set(x, y, z, detail.PlasterWorn)
				}
			}
		}
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				if x, y, z := face(side, a, b, 0); g.At(x, y, z) == detail.Plaster || g.At(x, y, z) == detail.PlasterWorn {
					g.Set(x, y, z, detail.Empty)
				}
			}
		}
	}
}
