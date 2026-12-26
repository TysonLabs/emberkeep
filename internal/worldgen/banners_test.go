package worldgen

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Every Heroic boss has one banner on free, level ground, where nobody may
// build, at every stage of the Home Keep.
func TestHeroicBannersStandOnFreeGround(t *testing.T) {
	lands := []Land{FreshHome(7, 4), FreshHome(42, 4), FreshHome(203, 4)}
	last := FreshHome(7, 1)
	last.KeepStage = MaxKeepStage
	for _, l := range append(lands, last) {
		t.Run(fmt.Sprintf("seed %d stage %d", l.Seed, l.KeepStage), func(t *testing.T) {
			t.Parallel()
			w, all := l.Generate(), l.Banners()
			if want := len(heroic.Built().Bosses); len(all) != want {
				t.Fatalf("%d banners, not %d", len(all), want)
			}
			for i, b := range all {
				if b.Boss != heroic.Built().Bosses[i].Creature {
					t.Errorf("banner %d is of %q", i, b.Boss)
				}
				x, y, z := int(math.Floor(b.Pos[0])), int(b.Pos[1]), int(math.Floor(b.Pos[2]))
				if on := w.At(x, y-1, z); !on.Solid() {
					t.Errorf("%s: it stands on %v", b.Boss, on)
				}
				for dx := -1; dx <= 1; dx++ {
					for dz := -1; dz <= 1; dz++ {
						for up := range 5 {
							in := w.At(x+dx, y+up, z+dz)
							if in == world.CypressLog && dx != 0 && dz != 0 {
								continue // a root of a tree may reach a corner
							}
							if in.Solid() || in != world.Air && dx == 0 && dz == 0 {
								t.Errorf("%s: %v is in it, %d %d %d from its foot", b.Boss, in, dx, up, dz)
							}
							for who := 1; who <= l.Players; who++ {
								if l.MayEdit(who, x+dx, y+up, z+dz) {
									t.Fatalf("%s: player %d may build at it", b.Boss, who)
								}
							}
						}
					}
				}
			}
		})
	}
}

// A banner is by its own boss's site, away from the creatures of every site
// and from the waystones, whatever the seed.
func TestHeroicBannersAreOnTheWayToTheBoss(t *testing.T) {
	tunes := encounter.Built()
	for seed := uint32(100); seed < 112; seed++ {
		l := FreshHome(seed, 4)
		all := l.Banners()
		if len(all) != len(heroic.Built().Bosses) {
			t.Errorf("seed %d: %d banners", seed, len(all))
		}
		for _, b := range all {
			boss := heroic.Built().Boss(b.Boss)
			sites, _, _ := l.zonePlan(boss.Zone)
			for _, s := range sites {
				far := math.Hypot(b.Pos[0]-s.X, b.Pos[2]-s.Z) - s.Radius
				if far < bannerCalm-1 {
					t.Errorf("seed %d: %s is %.1f from %s", seed, b.Boss, far, s.ID)
				}
				// The bog's paths pass some of its roams at a distance.
				most := 40.0
				if boss.Site == encounter.Roam {
					most = 50
				}
				if s.ID == b.Site && far <= tunes[slices.IndexFunc(tunes, func(t *encounter.Tuning) bool { return t.Zone == boss.Zone })].ClearReach {
					t.Errorf("seed %d: %s cannot come back while a keeper is at its banner, %.1f away", seed, b.Boss, far)
				}
				if s.ID == b.Site && (s.Role != boss.Site || far > most) {
					t.Errorf("seed %d: %s is %.1f from its %s", seed, b.Boss, far, s.Role)
				}
			}
			if slices.ContainsFunc(l.Waystones(), func(w Waystone) bool { return math.Hypot(b.Pos[0]-w.Pos[0], b.Pos[2]-w.Pos[2]) < bannerApart-1 }) {
				t.Errorf("seed %d: %s is by a waystone", seed, b.Boss)
			}
		}
	}
}

func TestHeroicBannersStayAsPlayersJoin(t *testing.T) {
	if few, many := FreshHome(7, 1).Banners(), FreshHome(7, MaxPlayers).Banners(); !slices.Equal(few, many) {
		t.Errorf("they moved from %v to %v", few, many)
	}
}
