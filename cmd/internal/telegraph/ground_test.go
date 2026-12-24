package telegraph

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// #506: on a stair a warning shape looks from above as it does on flat
// ground, its fill, stripes, edge and spikes, and each part of it lies just
// over the step under it.
func TestATelegraphOnAStairReadsAsOnFlatGround(t *testing.T) {
	w := &world.World{}
	step := func(x int) int { return 20 + x/2 }
	for x := range 40 {
		for z := range 40 {
			for y := range step(x) {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	at := [3]float32{20.5, float32(step(20)), 20.5}
	for _, sh := range []Shape{
		{Form: Circle, At: at, Radius: 3}, {Form: Rect, At: at, Length: 7, Width: 2, Facing: 0.4},
		{Form: Sector, At: at, Radius: 5, Arc: 1.4, Facing: 3}, {Form: Ring, At: at, Radius: 5, Inner: 2},
	} {
		flat := Telegraph{Shape: sh, WindUp: 1}
		laid := flat
		lo, hi := sh.Bounds()
		laid.On = footing.Lay(w, [3]float64{float64(at[0]), float64(at[1]), float64(at[2])}, lo, hi)
		for _, now := range []float64{0.5, 0.95} {
			for x := lo[0]; x < hi[0]; x += 0.217 {
				for z := lo[1]; z < hi[1]; z += 0.231 {
					// The side of a step leans out by a hair at its foot, so there
					// two parts of the shape are over each other from above.
					if d := math.Mod(x, 2); d < 0.06 || d > 1.94 {
						continue
					}
					a, b := render([]Telegraph{flat}, now, pt{x, z}, sand), render([]Telegraph{laid}, now, pt{x, z}, sand)
					if !samePixel(a, b) {
						t.Fatalf("form %d at %v, %v at %v: %v on the stair, %v on flat ground", sh.Form, x, z, now, b, a)
					}
				}
			}
			for _, p := range plan([]Telegraph{laid}, now) {
				for _, q := range p.tris {
					for _, v := range q.p {
						over := float64(v[1]) - float64(step(int(math.Floor(float64(v[0])))))
						if over < -1-1e-4 || over > 1+EdgeLift+1e-4 {
							t.Fatalf("form %d, %s: %v is %v over its step", sh.Form, p.name, v, over)
						}
					}
				}
			}
		}
	}
}
