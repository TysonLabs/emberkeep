package questbot

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// dodge does a step that is about getting out of danger shapes
// (quest.Defeat.Dodges): it stands by the nearest foe, strikes nothing, and
// runs out of the shape as it shows.
func (k *keeper) dodge() {
	if k.p.now < k.dangerTo {
		mid := k.danger.At
		if k.danger.Length > 0 {
			mid[0] += math.Cos(k.danger.Facing) * k.danger.Length / 2
			mid[2] += math.Sin(k.danger.Facing) * k.danger.Length / 2
		}
		x, z := k.pos[0]-mid[0], k.pos[2]-mid[2]
		if d := math.Hypot(x, z); d > 0.1 {
			x, z = x/d, z/d
		} else {
			x, z = 1, 0
		}
		far := max(k.danger.Radius, k.danger.Length, k.danger.Width) + 2
		k.walk([3]float64{mid[0] + x*far, k.pos[1], mid[2] + z*far}, 0.2)
		return
	}
	foe, far := proto.Thing{}, math.Inf(1)
	for _, f := range k.foes {
		if d := apart(k.pos, f.Pos); d < far && d < 48 {
			foe, far = f, d
		}
	}
	if foe.ID == 0 {
		k.toMark(4)
		return
	}
	k.walk(foe.Pos, near)
}
