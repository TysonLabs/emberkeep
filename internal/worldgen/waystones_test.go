package worldgen

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Each waystone stands clear on solid ground, where one arrives too, in every
// kind of land, whoever plays, at every stage of the Home Keep. Nobody may
// build at either.
func TestWaystonesStandOnFreeGround(t *testing.T) {
	lands := []Land{FreshHome(7, 4), FreshHome(42, 4)}
	for stage := uint8(1); stage <= MaxKeepStage; stage++ {
		l := FreshHome(7, 1)
		l.KeepStage = stage
		lands = append(lands, l)
	}
	lands = append(lands, FreshOld(7, 3))
	for _, l := range lands {
		t.Run(fmt.Sprintf("seed %d layout %v stage %d", l.Seed, l.Layout, l.KeepStage), func(t *testing.T) {
			t.Parallel()
			w, all := l.Generate(), l.Waystones()
			if want := 1 + len(l.Zones()); len(all) != want {
				t.Fatalf("%d waystones, not %d", len(all), want)
			}
			for i, one := range all {
				if (i == 0) != (one.Zone == "") {
					t.Errorf("waystone %d is of %q", i, one.Zone)
				}
				// The pillar is wider than its column.
				for dx := -1; dx <= 1; dx++ {
					for dz := -1; dz <= 1; dz++ {
						if b := w.At(int(one.Pos[0])+dx, int(one.Pos[1]), int(one.Pos[2])+dz); b != world.Air {
							t.Errorf("%v is in the foot of %q", b, one.Zone)
						}
					}
				}
				for _, at := range [][3]float64{one.Pos, one.Arrive} {
					x, y, z := int(at[0]), int(at[1]), int(at[2])
					if b := w.At(x, y-1, z); !b.Solid() {
						t.Errorf("%q: %v stands on %v", one.Zone, at, b)
					}
					for up := range 5 {
						if b := w.At(x, y+up, z); b != world.Air {
							t.Errorf("%q: %v has %v %d up", one.Zone, at, b, up)
						}
						for who := 1; who <= l.Players; who++ {
							if l.MayEdit(who, x, y+up, z) {
								t.Errorf("%q: player %d may build at it", one.Zone, who)
							}
						}
					}
				}
			}
		})
	}
}

// No waystone is by an encounter's site, whatever the seed.
func TestWaystonesAreAwayFromTheCreatures(t *testing.T) {
	for seed := uint32(100); seed < 112; seed++ {
		l := FreshHome(seed, 4)
		sites := slices.Concat(l.Bog().Sites, l.Meadow().Sites, l.Crags().Sites, l.Amberwood().Sites, l.Mountain().Sites)
		for _, w := range l.Waystones() {
			for _, s := range sites {
				if far := math.Hypot(w.Arrive[0]-s.X, w.Arrive[2]-s.Z) - s.Radius; far < waystoneCalm-1 {
					t.Errorf("seed %d: one arrives at %q %.1f from %s", seed, w.Zone, far, s.ID)
				}
			}
		}
	}
}

// A zone's waystone never moves as players join.
func TestWaystonesStayAsPlayersJoin(t *testing.T) {
	few, many := FreshHome(7, 1).Waystones(), FreshHome(7, MaxPlayers).Waystones()
	for i := range few {
		if few[i] != many[i] {
			t.Errorf("%q moved from %v to %v", few[i].Zone, few[i], many[i])
		}
	}
}
