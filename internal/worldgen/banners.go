package worldgen

import (
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// The Heroic Challenge banners (#635): one on the way to each boss of
// world/heroic.json. They are props and no blocks, as the waystones are, and
// where they stand comes only from the zones' plans. Nobody may build in a
// zone, so nobody builds over one.

// Banner is one Heroic Challenge banner of a land.
type Banner struct {
	Boss string // the creature's id
	Site string // the id of the site whose boss it is for
	// Pos is its foot, in the middle of a column, and Facing the way its front
	// looks: along the path, away from the site.
	Pos    [3]float64
	Facing float64
}

const (
	// bannerCalm is how far it is from every site: as a waystone, out of what
	// any creature there follows a keeper to.
	bannerCalm = waystoneCalm
	// bannerOut is how far it is from the sites of its boss's role: past
	// every clear_reach of world/encounters.json, so the boss can come back
	// while a keeper waits at the banner.
	bannerOut = 29.0
	// bannerApart is how far it is from a waystone, so F is only for one.
	bannerApart = 12.0
	// bannerFree is how far it is from the edge of a shrine or a landmark.
	bannerFree = 2.0
	// bannerBank is how far a bridge reaches out over the banks of a hollow.
	bannerBank = 4.0
	// bannerAside is how far it is from the middle line of its path.
	bannerAside = 1.5
)

var bannersOf sync.Map // Land to []Banner

// Banners gives the Heroic Challenge banners of the land, in the order of
// world/heroic.json. The list is shared: do not change it.
func (l Land) Banners() []Banner {
	l.KeepStage = 0 // they stand in the same places at every stage
	if b, ok := bannersOf.Load(l); ok {
		return b.([]Banner)
	}
	var out []Banner
	for _, boss := range heroic.Built().Bosses {
		sites, walks, free := l.zonePlan(boss.Zone)
		if b, ok := l.banner(boss.Site, sites, walks, free); ok {
			b.Boss = boss.Creature
			out = append(out, b)
		}
	}
	got, _ := bannersOf.LoadOrStore(l, out)
	return got.([]Banner)
}

// zonePlan gives the sites and paths of a zone that may have a Heroic boss,
// and how far a point is outside what is built beside the paths.
func (l Land) zonePlan(zone string) (sites []zoneplan.Site, walks []zoneplan.Walk, free func(x, z float64) float64) {
	var built [][3]float64 // x, z, radius
	beside := func(x, z float64) float64 {
		out := math.Inf(1)
		for _, b := range built {
			out = min(out, math.Hypot(x-b[0], z-b[1])-b[2])
		}
		return out
	}
	switch zone {
	case bog.ZoneID:
		if p := l.Bog(); p != nil {
			for _, r := range p.Ruin {
				built = append(built, [3]float64{r.X, r.Z, r.Radius})
			}
			return p.Sites, p.Walks, beside
		}
	case crags.ZoneID:
		if p := l.Crags(); p != nil {
			for _, m := range p.Marks {
				built = append(built, [3]float64{m.X, m.Z, m.Radius})
			}
			for _, o := range p.Props {
				built = append(built, [3]float64{o.X, o.Z, o.Radius})
			}
			return p.Sites, p.Walks, beside
		}
	case amberwood.ZoneID:
		if p := l.Amberwood(); p != nil {
			for _, o := range p.Shrines {
				built = append(built, [3]float64{o.X, o.Z, o.Radius})
			}
			// Its hollows have bridges, with a wall at each side.
			return p.Sites, p.Walks, func(x, z float64) float64 { return min(beside(x, z), p.HollowDist(x, z)-bannerBank) }
		}
	case mountain.ZoneID:
		if p := l.Mountain(); p != nil {
			for _, w := range p.Walks {
				walks = append(walks, w.Walk)
			}
			for _, o := range p.Props {
				built = append(built, [3]float64{o.X, o.Z, o.Radius})
			}
			return p.Sites, walks, beside
		}
	}
	return nil, nil, nil
}

// banner finds the place by the zone's paths that is nearest to a site of a
// role, past bannerOut, well away from every site and beside what is built.
func (l Land) banner(role string, sites []zoneplan.Site, walks []zoneplan.Walk, free func(x, z float64) float64) (best Banner, ok bool) {
	g := l.Grid()
	least := math.Inf(1)
	for _, w := range walks {
		if w.Length <= 0 {
			continue
		}
		ux, uz := (w.BX-w.AX)/w.Length, (w.BZ-w.AZ)/w.Length
		for s := 0.0; s <= w.Length; s++ {
			x, z := w.At(s)
			for _, side := range [...]float64{1, -1} {
				px, pz := x+side*uz*bannerAside, z-side*ux*bannerAside
				if l.zoneWalks(g.At(px, pz)) == nil {
					continue
				}
				near, of := math.Inf(1), -1
				calm := math.Inf(1)
				for i, one := range sites {
					away := math.Hypot(px-one.X, pz-one.Z) - one.Radius
					if calm = min(calm, away); one.Role == role && away < near {
						near, of = away, i
					}
				}
				// Rounded, so every processor finds the same one.
				score := math.Round(near*64) / 64
				if near < bannerOut || calm < bannerCalm || score >= least || free(px, pz) < bannerFree {
					continue
				}
				at := l.onColumn(px, pz)
				if !l.levelAt(at, 0) || slices.ContainsFunc(l.Waystones(), func(o Waystone) bool {
					return math.Hypot(o.Pos[0]-at[0], o.Pos[2]-at[2]) < bannerApart
				}) {
					continue
				}
				facing := math.Atan2(uz, ux)
				if ux*(sites[of].X-x)+uz*(sites[of].Z-z) > 0 {
					facing = math.Atan2(-uz, -ux)
				}
				least, best, ok = score, Banner{Site: sites[of].ID, Pos: at, Facing: facing}, true
			}
		}
	}
	return best, ok
}
