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
	case p.Stands == OnGround:
		if y, ok := ground(w, at); ok {
			return float64(y)
		}
	case p.Stands == OnTop:
		y, ok := ground(w, at)
		if !ok {
			break
		}
		for _, dx := range [2]float64{-astride, astride} {
			for _, dz := range [2]float64{-astride, astride} {
				if open(w, int(math.Floor(at[0]+dx)), y+1, int(math.Floor(at[2]+dz))) {
					return float64(y + 1)
				}
			}
		}
		return float64(y)
	default:
		if y, ok := other(p.Stands); ok {
			return y
		}
	}
	return at[1]
}

// astride is how far from the middle of a part that is OnTop a ledge still
// is under it: about half a block, and never the next one of a part in the
// middle of its own.
const astride = 0.49

// open says whether a thing can stand at a height: on a block, in none.
func open(w *world.World, x, y, z int) bool {
	return w.At(x, y-1, z).Solid() && !w.At(x, y, z).Solid()
}

// ground gives the height of the ground nearest to a place, over or under it.
func ground(w *world.World, at [3]float64) (int, bool) {
	x, y, z := int(math.Floor(at[0])), int(math.Round(at[1])), int(math.Floor(at[2]))
	for d := range standsMost + 1 {
		for _, up := range [2]int{d, -d} {
			if open(w, x, y+up, z) {
				return y + up, true
			}
		}
	}
	return 0, false
}
