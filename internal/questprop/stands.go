package questprop

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// standsMost is how many blocks over or under its thing's floor the ground
// under a part is looked for.
const standsMost = 12

// Floor gives the height a part's At counts from, in blocks. at is where the
// part is if that is the floor of its thing: the floor is at[1] then, and
// for most parts. In a Home world, home, a part that Stands on something is
// over that. other gives the floor of another thing of the quest.
func (p Part) Floor(w *world.World, home bool, at [3]float64, other func(prop string) (y float64, ok bool)) float64 {
	switch {
	case !home || p.Stands == "" || w == nil:
	case p.Stands != OnGround:
		if y, ok := other(p.Stands); ok {
			return y
		}
	default:
		x, y, z := int(math.Floor(at[0])), int(math.Round(at[1])), int(math.Floor(at[2]))
		for d := range standsMost + 1 {
			for _, up := range [2]int{d, -d} {
				if w.At(x, y+up-1, z).Solid() && !w.At(x, y+up, z).Solid() {
					return float64(y + up)
				}
			}
		}
	}
	return at[1]
}
