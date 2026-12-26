package worldgen

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The rack stands clear on solid ground, with room before it to stand, in
// every kind of land and at every stage of the Home Keep. Nobody may build
// there, so it stands on nobody's work.
func TestTheRackStandsOnFreeGround(t *testing.T) {
	lands := []Land{FreshHome(7, 4), FreshHome(42, 4), FreshOld(7, 3)}
	for stage := uint8(1); stage <= MaxKeepStage; stage++ {
		l := FreshHome(7, 1)
		l.KeepStage = stage
		lands = append(lands, l)
	}
	for _, l := range lands {
		t.Run(fmt.Sprintf("seed %d layout %v stage %d", l.Seed, l.Layout, l.KeepStage), func(t *testing.T) {
			t.Parallel()
			at, ok := l.StarterRack()
			if !ok {
				t.Fatal("there is no rack")
			}
			w := l.Generate()
			x, y, z := int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))
			for dx := -homehex.RackWide / 2; dx <= homehex.RackWide/2; dx++ {
				for dz := range 3 { // it, and where one stands before it
					if b := w.At(x+dx, y-1, z+dz); !b.Solid() {
						t.Errorf("%d, %d stands on %v", dx, dz, b)
					}
					for up := range 4 {
						if b := w.At(x+dx, y+up, z+dz); b != world.Air {
							t.Errorf("%d, %d has %v %d up", dx, dz, b, up)
						}
						for who := 1; who <= l.Players; who++ {
							if l.MayEdit(who, x+dx, y+up, z+dz) {
								t.Errorf("player %d may build at %d, %d", who, dx, dz)
							}
						}
					}
				}
			}
			home := l.Waystones()[0]
			for _, o := range [][3]float64{home.Pos, home.Arrive} {
				if far := math.Hypot(at[0]-o[0], at[2]-o[2]); far < homehex.RackWide/2+3 {
					t.Errorf("it is %.1f blocks from the waystone's %v", far, o)
				}
			}
		})
	}
}
