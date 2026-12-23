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

func (plaster) Dress(c *detail.Context, out *detail.Block) { dressPlaster(c, &out.Grid) }

// walls are the four sides a wall can face, as indexes into detail.Sides:
// east, west, south, north.
var walls = [4]int{0, 1, 4, 5}

// open reports whether the block on a side of c's hides nothing.
func open(c *detail.Context, side int) bool {
	n := &detail.Sides[side].Normal
	return c.Open(n[0], n[1], n[2])
}

// face gives the cube at (a, b) of the layer depth cubes in from a side
// of a block: a runs along the side's level axis (east for a side that
// faces north or south, south for one that faces east or west; east and
// south for the top and the bottom) and b along the other (up, or south).
func face(side, a, b, depth int) (x, y, z int) {
	s := &detail.Sides[side]
	var p [3]int
	p[s.Axis] = depth
	if s.Normal[s.Axis] > 0 {
		p[s.Axis] = detail.Cubes - 1 - depth
	}
	switch s.Axis {
	case 0:
		p[2], p[1] = a, b
	case 1:
		p[0], p[2] = a, b
	default:
		p[0], p[1] = a, b
	}
	return p[0], p[1], p[2]
}

// along gives the level axis a wall's side runs along: 2 (south) for a
// side that faces east or west, 0 (east) for one that faces north or
// south.
func along(side int) int { return 2 - detail.Sides[side].Axis }

// worn reports whether the plaster at the small cube (h, y) of a wall,
// counted on the world's grid along the wall and up it, is a worn patch:
// one wall in four has a patch for each two blocks of its length.
func worn(h, y, axis int) bool {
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

// dressPlaster fills g as a block of plaster.
func dressPlaster(c *detail.Context, g *detail.Grid) {
	g.Fill(detail.Plaster)
	setBack(c, g)
}

// setBack takes the plaster out of the outermost layer of each side of a
// wall that can be seen, and wears the plaster behind it. Cubes of any
// other material (a brace, a beam) stay, and so stand proud.
func setBack(c *detail.Context, g *detail.Grid) {
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		ax := along(side)
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				if x, y, z := face(side, a, b, 1); g.At(x, y, z) == detail.Plaster && worn(at[ax]+a, at[1]+b, ax) {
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

// fdiv and fmod divide rounding down, so a pattern counted on the world's
// grid has no seam at 0.
func fdiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func fmod(a, b int) int { return a - fdiv(a, b)*b }
