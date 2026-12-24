package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// planks dresses every block of planks, the Keep's floors and what
// players build: boards that run east to west, each two small cubes
// across and one of two browns, cut into lengths with a dark joint. The
// block stays full, so it is walked on and bumped into exactly as before.
// A torch or a lantern hung in the air beside it gets an iron arm.
//
// It is the pattern for a block type's recipe: no state, the look taken
// from the world's own grid of small cubes so that boards run on from
// block to block, and every choice from a hash of the place.
type planks struct{}

func init() { detail.RegisterBlock(planks{}, world.Planks) }

func (planks) Name() string { return "planks" }

func (planks) Claims(*detail.Context) bool { return true }

// planksBoardLength is how long a board is, in small cubes, before a joint.
const planksBoardLength = 20

func (planks) Dress(c *detail.Context, out *detail.Block) {
	for y := 0; y < detail.Cubes; y++ {
		for z := 0; z < detail.Cubes; z++ {
			// The board this cube is in, counted in the world's small
			// cubes, so the pattern does not start again at each block.
			by, bz := (c.Y*detail.Cubes+y)/2, (c.Z*detail.Cubes+z)/2
			h := detail.Hash(0, by, bz, 0x706c)
			tone := detail.Plank
			if h&3 == 0 {
				tone = detail.PlankDark
			}
			shift := int(h >> 8 % planksBoardLength)
			for x := 0; x < detail.Cubes; x++ {
				m := tone
				if (c.X*detail.Cubes+x+shift)%planksBoardLength == 0 && tone != detail.PlankDark {
					m = detail.PlankDark // the joint between two lengths
				}
				out.Grid.Set(x, y, z, m)
			}
		}
	}
	buildsArms(c, out) // what holds a torch hung in the air (builds.go)
}
