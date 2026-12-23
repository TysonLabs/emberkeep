package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// timber dresses every block of timber, the frames of the Keep's houses
// and what players build: the block stays full, so a frame stands proud
// of the plaster set back beside it, and a few dark lines of grain run
// along it. The grain follows the timber: up a post, along a beam; and
// so does the fine grain the shader draws, since a beam is of the timber
// whose grain runs its way (detail.TimberEast, detail.TimberSouth).
//
// The lines are thin and one material, so a post or a beam joins into a
// few long faces, and at 12 cm they are gone: timber is then one flat
// brown.
type timber struct{}

func init() { detail.RegisterBlock(timber{}, world.Timber) }

func (timber) Name() string { return "timber" }

func (timber) Claims(*detail.Context) bool { return true }

func (timber) Dress(c *detail.Context, out *detail.Block) { timberDress(c, &out.Grid) }

// timberGrainEvery is how rare a line of grain is: one in so many of the lines
// of small cubes that run along a timber.
const timberGrainEvery = 23

// grain gives the axis a timber's grain runs along: 0 east, 1 up, 2 south.
// A block with timber beside it on one level axis is part of a beam; one
// with timber over or under it and no beam through it is a post.
func timberGrain(c *detail.Context) int {
	x := c.Same(1, 0, 0) || c.Same(-1, 0, 0)
	z := c.Same(0, 0, 1) || c.Same(0, 0, -1)
	switch {
	case x && !z:
		return 0
	case z && !x:
		return 2
	case c.Same(0, 1, 0) || c.Same(0, -1, 0):
		return 1
	}
	return 0
}

// timberDress fills g as a block of timber.
func timberDress(c *detail.Context, g *detail.Grid) {
	axis := timberGrain(c)
	g.Fill([3]detail.Material{detail.TimberEast, detail.Timber, detail.TimberSouth}[axis])
	p, q := (axis+1)%3, (axis+2)%3
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for i := 0; i < detail.Cubes; i++ {
		for j := 0; j < detail.Cubes; j++ {
			// A line is one small cube across and runs the whole way
			// along the timber, counted on the world's grid so that it
			// runs on from block to block.
			if detail.Hash(at[p]+i, axis, at[q]+j, 0x7462)%timberGrainEvery != 0 {
				continue
			}
			var lo, hi [3]int
			lo[p], lo[q] = i, j
			hi[p], hi[q], hi[axis] = i+1, j+1, detail.Cubes
			g.Box(lo, hi, detail.TimberDark)
		}
	}
}
