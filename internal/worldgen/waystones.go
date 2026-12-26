package worldgen

import (
	"math"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// The waystones (#633): one beside the Central Hearth and one in each zone the
// land has. They are props and no blocks, so saved land is never made again
// for them. Where they stand comes only from the plans of the Home Hex and of
// the zones, so the server and every game find the same places. Nobody may
// build in either, so nobody builds over one.

// Waystone is one waystone of a land.
type Waystone struct {
	Zone string // the zone's id, "" for the one at home
	// Pos is its foot, in the middle of a column, and Arrive where one who
	// travels to it comes, before the server looks whether that is free.
	Pos, Arrive [3]float64
}

const (
	// waystoneAside is how far a zone's waystone is from the middle line of
	// its path: on the path's edge, where the ground is level and free.
	waystoneAside = 1.5
	// waystoneOn is how far on along the path one arrives.
	waystoneOn = 3.0
	// waystoneRim is how far inside the zone it is, along the path.
	waystoneRim = 6.0
	// waystoneCalm is how far it is from an encounter's site: about as far as
	// its creatures notice a keeper. They follow one farther, but fight nobody
	// on the quiet ground there (internal/server, waystoneQuiet).
	waystoneCalm = 14.0
)

var waystonesOf sync.Map // Land to []Waystone

// Waystones gives the waystones of the land, the one at home first. The list
// is shared: do not change it.
func (l Land) Waystones() []Waystone {
	l.KeepStage = 0 // they stand in the same places at every stage
	if w, ok := waystonesOf.Load(l); ok {
		return w.([]Waystone)
	}
	var out []Waystone
	if x, y, z, ok := l.KeepHearth(); ok {
		at := func(s homehex.Spot) [3]float64 {
			return [3]float64{float64(x+s.X) + 0.5, float64(y), float64(z+s.Z) + 0.5}
		}
		out = append(out, Waystone{Pos: at(homehex.Waystone), Arrive: at(homehex.WaystoneArrive)})
	}
	add := func(zone string, sites []zoneplan.Site, walks []zoneplan.Walk) {
		if w, ok := l.zoneWaystone(sites, walks); ok {
			w.Zone = zone
			out = append(out, w)
		}
	}
	if p := l.Bog(); p != nil {
		add(bog.ZoneID, p.Sites, p.Walks)
	}
	if p := l.Meadow(); p != nil {
		add(meadow.ZoneID, p.Sites, p.Walks)
	}
	if p := l.Crags(); p != nil {
		add(crags.ZoneID, p.Sites, p.Walks)
	}
	if p := l.Amberwood(); p != nil {
		add(amberwood.ZoneID, p.Sites, p.Walks)
	}
	if p := l.Mountain(); p != nil {
		var walks []zoneplan.Walk
		for _, w := range p.Walks {
			walks = append(walks, w.Walk)
		}
		add(mountain.ZoneID, p.Sites, walks)
	}
	got, _ := waystonesOf.LoadOrStore(l, out)
	return got.([]Waystone)
}

// zoneWaystone finds the waystone's place by the paths of a zone: of the level
// places well away from every site the one nearest to the Home Hex, and where
// there is none the one farthest from the sites.
func (l Land) zoneWaystone(sites []zoneplan.Site, walks []zoneplan.Walk) (best Waystone, ok bool) {
	g := l.Grid()
	hx, hz := homeOrigin()
	most := math.Inf(-1)
	for _, w := range walks {
		in := l.zoneWalks(g.At(w.BX, w.BZ)) != nil
		for s := 0.0; in && s+waystoneOn <= w.Length; s++ {
			x, z := w.At(s)
			if bx, bz := w.At(max(0, s-waystoneRim)); l.zoneWalks(g.At(bx, bz)) == nil {
				continue // too near the zone's border
			}
			ax, az := w.At(s + waystoneOn)
			// Its column is on the side of the path.
			ux, uz := (w.BX-w.AX)/w.Length, (w.BZ-w.AZ)/w.Length
			calm := math.Inf(1)
			for _, one := range sites {
				calm = min(calm, math.Hypot(ax-one.X, az-one.Z)-one.Radius)
			}
			score := calm - 1e6
			if calm >= waystoneCalm {
				score = -math.Hypot(x-float64(hx), z-float64(hz))
			}
			// Rounded, so every processor finds the same one.
			if score = math.Round(score*64) / 64; score <= most {
				continue
			}
			at := Waystone{Pos: l.onColumn(x+uz*waystoneAside, z-ux*waystoneAside), Arrive: l.onColumn(ax, az)}
			if l.levelAt(at.Pos, 0) && l.levelAt(at.Arrive, 1) && math.Abs(at.Pos[1]-at.Arrive[1]) <= 1 {
				most, best, ok = score, at, true
			}
		}
	}
	return best, ok
}

// onColumn gives the ground in the middle of the column at a place.
func (l Land) onColumn(x, z float64) [3]float64 {
	cx, cz := math.Floor(x), math.Floor(z)
	return [3]float64{cx + 0.5, float64(l.Ground(int(cx), int(cz))), cz + 0.5}
}

// levelAt says whether no column round a place is more than a step under it,
// or more than up over it.
func (l Land) levelAt(at [3]float64, up float64) bool {
	for dx := -1.0; dx <= 1; dx++ {
		for dz := -1.0; dz <= 1; dz++ {
			if d := l.onColumn(at[0]+dx, at[2]+dz)[1] - at[1]; d < -1 || d > up {
				return false
			}
		}
	}
	return true
}
