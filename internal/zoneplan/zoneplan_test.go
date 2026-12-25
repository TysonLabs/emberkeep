package zoneplan

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// TestJoinIsTheSameOnEveryProcessor moves every stop by less than any
// processor's rounding could matter to a player, and wants the same ways
// (#594). Stops on a ring round a middle have many links of equal length,
// which is where the order used to depend on the last digits.
func TestJoinIsTheSameOnEveryProcessor(t *testing.T) {
	t.Parallel()
	g := hexgrid.Grid{CentreX: 500, CentreZ: 500, Side: 88}
	flat := func(x, z float64) float64 { return 20 }
	for seed := uint32(1); seed <= 40; seed++ {
		turn := 2 * math.Pi * Hash(1, 2, seed)
		var at, moved [][2]float64
		for i := range 7 {
			x, z := 500.0, 500.0
			if i > 0 {
				a := turn + 2*math.Pi*float64(i)/6
				x, z = x+48*math.Cos(a), z+48*math.Sin(a)
			}
			at = append(at, [2]float64{x, z})
			off := 1e-11 * (Hash(i, 3, seed) - 0.5)
			moved = append(moved, [2]float64{x + off, z - off})
		}
		doors := [][2]hexgrid.Hex{{{}, {Q: 1}}, {{}, {R: 1}}}
		a := Join(g, seed, at, doors, 2, 4, flat, 20)
		b := Join(g, seed, moved, doors, 2, 4, flat, 20)
		if len(a) != len(b) {
			t.Fatalf("seed %d: %d ways, and %d with the stops a hair away", seed, len(a), len(b))
		}
		for i := range a {
			if math.Hypot(a[i].AX-b[i].AX, a[i].AZ-b[i].AZ) > 0.01 || math.Hypot(a[i].BX-b[i].BX, a[i].BZ-b[i].BZ) > 0.01 || a[i].sway != b[i].sway {
				t.Errorf("seed %d: way %d is %+v, and %+v with the stops a hair away", seed, i, a[i], b[i])
			}
		}
	}
}
