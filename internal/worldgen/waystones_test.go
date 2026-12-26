package worldgen

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Each waystone stands clear on solid ground, where one arrives too, in every
// kind of land, whoever plays, at every stage of the Home Keep. Nobody may
// build at either.
func TestWaystonesStandOnFreeGround(t *testing.T) {
	var lands []Land
	for _, seed := range []uint32{1, 7, 42} {
		lands = append(lands, FreshHome(seed, 4))
	}
	for stage := uint8(1); stage <= MaxKeepStage; stage++ {
		l := FreshHome(7, 1)
		l.KeepStage = stage
		lands = append(lands, l)
	}
	old, err := FreshOld(7, 3).WithZones(FreshOld(7, 3).Zones())
	if err != nil {
		t.Fatal(err)
	}
	lands = append(lands, old)
	for _, l := range lands {
		w, all := l.Generate(), l.Waystones()
		if want := 1 + len(l.Zones()); len(all) != want {
			t.Fatalf("seed %d stage %d: %d waystones, not %d", l.Seed, l.KeepStage, len(all), want)
		}
		for i, one := range all {
			if (i == 0) != (one.Zone == "") {
				t.Errorf("waystone %d is of %q", i, one.Zone)
			}
			for _, at := range [][3]float64{one.Pos, one.Arrive} {
				x, y, z := int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))
				if !w.At(x, y-1, z).Solid() {
					t.Errorf("seed %d %v stage %d %q: %v stands on %v", l.Seed, l.Layout, l.KeepStage, one.Zone, at, w.At(x, y-1, z))
				}
				for up := range 5 {
					if b := w.At(x, y+up, z); b != world.Air {
						t.Errorf("seed %d %v stage %d %q: %v has %v %d up", l.Seed, l.Layout, l.KeepStage, one.Zone, at, b, up)
					}
					for who := 1; who <= l.Players; who++ {
						if l.MayEdit(who, x, y+up, z) {
							t.Errorf("%q: player %d may build at it", one.Zone, who)
						}
					}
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
