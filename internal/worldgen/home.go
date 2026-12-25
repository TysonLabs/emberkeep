package worldgen

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// The Home layout (#549 Phase 2, hexgrid.Home): the Home Hex alone in the
// middle, the players' plots round it, the five leveling zones on the
// hexagons of docs/world_hex_map.md, and wild land everywhere else in rings
// 1 to 4. Ring 5 is fog, but for the mountain. Until the last part of the
// phase it is a preview: new worlds have the Old layout.

// MaxKeepStage is the last stage of the Home Keep's rebuilding.
const MaxKeepStage = 4

const (
	// homeOpen is how many hexagons the middle and rings 1 to 4 have.
	homeOpen = 1 + 3*4*(4+1)
	// homeRev names the Home Hex this land makes, as KeepRev names the
	// Keep: change it when the Home Hex changes, and a saved world's is
	// made again.
	homeRev = "home-hex/1"
	// The Home Hex is level homeLevel blocks round its middle, and eases to
	// the land beside it by homeEase, inside its sides.
	homeLevel, homeEase = 42.0, 74.0
)

// homeZones is where the zones are in the Home layout, by docs/world_hex_map.md.
// It is in code beside the plots' order (hexgrid.homePlots), since neither
// may move onto the other and the roads go round it. The hexes in
// data/world/zones.json are the Old layout's, which new worlds have today: a
// second list there would be a format to read and check for one release.
var homeZones = []zonefile.Placing{
	{ID: bog.ZoneID, Hexes: [][2]int{{3, 1}, {4, 0}, {4, -1}}},
	{ID: meadow.ZoneID, Hexes: [][2]int{{0, 1}, {-1, 1}, {-1, 2}}},
	{ID: crags.ZoneID, Hexes: [][2]int{{-2, 1}, {-2, 0}, {-3, 1}}},
	{ID: amberwood.ZoneID, Hexes: [][2]int{{1, -3}, {2, -3}, {1, -4}}},
	{ID: mountain.ZoneID, Hexes: [][2]int{{0, -5}}},
}

// FreshHome returns the land of a world made now with the Home layout.
func FreshHome(seed uint32, players int) Land {
	l, err := Make(seed, players, hexgrid.Home, 0, homeZones)
	if err != nil {
		panic(err) // not reached: TestTheHomeLayout
	}
	return l
}

var previewHome bool

// PreviewHome has every Land made after it by Fresh have the Home layout.
// Only the preview flag -home calls it, before any world is made.
func PreviewHome(on bool) { previewHome = on }

// Make returns the land of a world that is there already, from all that its
// save and the server's Welcome say of it. It says no to a layout, a stage or
// zones this game does not know.
func Make(seed uint32, players int, layout hexgrid.Layout, stage uint8, zones []zonefile.Placing) (Land, error) {
	l := New(seed, players)
	switch {
	case !layout.Known():
		return l, fmt.Errorf("this game has no layout %d of the land", layout)
	case stage > MaxKeepStage, layout == hexgrid.Old && stage != 0:
		return l, fmt.Errorf("the Home Keep has no stage %d in layout %d", stage, layout)
	}
	l.Layout, l.KeepStage = layout, stage
	land, err := l.WithZones(zones)
	if err != nil || layout != hexgrid.Home {
		return land, err
	}
	// The roads and the plots are laid out round these exact places. A zone
	// added to homeZones once Home worlds are kept needs a rule for the older
	// ones, or they are refused here.
	got := land.Zones()
	for i, want := range homeZones {
		if i >= len(got) || got[i].ID != want.ID || !slices.Equal(got[i].Hexes, want.Hexes) {
			return l, fmt.Errorf("the Home layout has the wrong land for %s", want.ID)
		}
	}
	return land, nil
}

// wild reports whether a hexagon is common land that is nobody's yet.
func (l Land) wild(h hexgrid.Hex) bool {
	return l.Layout == hexgrid.Home && h.Ring() <= plotRings && !l.placed(h) && !l.inZone(h)
}

// openHexes lists every hexagon players may stand in: the Heart's, the
// players', the zones', then the wild ones, ring by ring.
func (l Land) openHexes() []hexgrid.Hex {
	out := append(l.placedHexes(), l.zoneLand()...)
	if l.Layout != hexgrid.Home {
		return out
	}
	for ring := 1; ring <= plotRings; ring++ {
		for q := -ring; q <= ring; q++ {
			for r := -ring; r <= ring; r++ {
				if h := (hexgrid.Hex{Q: q, R: r}); h.Ring() == ring && l.wild(h) {
					out = append(out, h)
				}
			}
		}
	}
	return out
}

// common reports whether a hexagon is land that is no zone's and that
// players may come to stand in, however many there are now: a way into a zone
// comes from there.
func (l Land) common(h hexgrid.Hex) bool {
	if l.Layout == hexgrid.Home {
		full := l
		full.Players = MaxPlayers
		return h.Ring() <= plotRings && !full.inZone(h)
	}
	return l.Layout.InHeart(h) || h.Ring() <= plotRings && l.Layout.Index(h) <= MaxPlayers
}

// zoneKey is what every zone's plan depends on beside its own hexagons and
// those of the zones it names: in the Home layout, on all zones' (common).
type zoneKey struct {
	seed   uint32
	layout hexgrid.Layout
	all    [5][3]hexgrid.Hex
}

func (l Land) zoneKey() zoneKey {
	k := zoneKey{seed: l.Seed, layout: l.Layout}
	if l.Layout == hexgrid.Home {
		full := l
		full.Players = MaxPlayers
		for i, at := range [][]hexgrid.Hex{full.bogLand(), full.meadowLand(), full.cragsLand(), full.amberLand(), full.mountainLand()} {
			copy(k.all[i][:], at)
		}
	}
	return k
}

// homeGround is the ground of the Home Hex, h where nothing were done to it:
// level and dry in the middle, and the land's own at the sides.
func (l Land) homeGround(g hexgrid.Grid, h, fx, fz float64) float64 {
	cx, cz := g.Centre(hexgrid.Hex{})
	level := math.Max(WaterLevel+beachHeight+1, natural(l.Seed, cx, cz)) // grass, not sand
	return level + (h-level)*smoothstep(homeLevel, homeEase, math.Hypot(fx-cx, fz-cz))
}

// buildHomeHex builds what stands in the Home Hex. Its ground is laid, level
// at Ground of the middle for homeLevel blocks round it; the hearth is lit in
// the middle after this. Nothing stands there yet: part P3 of #549 builds the
// ruins here, by l.KeepStage, and changes homeRev with them.
func (l Land) buildHomeHex(*world.World) {}

// homeRoad is a stretch of the Home layout's roads, between the middles of
// two neighbours, from the one farther from home.
type homeRoad struct {
	from, to hexgrid.Hex
	first    int // the first player whose road home it is
}

// homeRoads gives the Home layout's roads by each hexagon they touch. Each
// plot has one road to the Home Hex, over as few hexagons as may be. It goes
// round every zone but the meadow, the beginners': there the road stops at the
// border and the meadow's own trails lead on. Of two ways as short it takes
// the one by an earlier plot, then the one by wild land. The roads depend on
// the layout alone, so a road is never taken away.
var homeRoads = sync.OnceValue(func() map[hexgrid.Hex][]homeRoad {
	const (
		beginners = 1
		closed    = 2
	)
	zone := map[hexgrid.Hex]int{}
	for _, z := range homeZones {
		for _, h := range z.Hexes {
			zone[hexgrid.Hex{Q: h[0], R: h[1]}] = closed
			if z.ID == meadow.ZoneID {
				zone[hexgrid.Hex{Q: h[0], R: h[1]}] = beginners
			}
		}
	}
	rank := func(h hexgrid.Hex) int {
		if n := hexgrid.Home.Index(h); n > 0 {
			return n
		}
		return MaxPlayers + 1 + zone[h]
	}
	next := map[hexgrid.Hex]hexgrid.Hex{}
	for at, seen := []hexgrid.Hex{{}}, map[hexgrid.Hex]bool{{}: true}; len(at) > 0; {
		var far []hexgrid.Hex
		for _, h := range at {
			for _, n := range h.Neighbours() {
				if seen[n] || n.Ring() > plotRings || zone[n] == closed {
					continue
				}
				if old, ok := next[n]; !ok {
					far, next[n] = append(far, n), h
				} else if rank(h) < rank(old) {
					next[n] = h
				}
			}
		}
		for _, h := range far {
			seen[h] = true
		}
		at = far
	}
	out := map[hexgrid.Hex][]homeRoad{}
	laid := map[hexgrid.Hex]bool{}
	for n := 1; n <= MaxPlayers; n++ {
		for h := hexgrid.Home.Place(n); h != (hexgrid.Hex{}) && !laid[h]; h = next[h] {
			laid[h] = true
			r := homeRoad{from: h, to: next[h], first: n}
			out[r.from], out[r.to] = append(out[r.from], r), append(out[r.to], r)
		}
	}
	return out
})

// homeStretches is stretches in the Home layout.
func (l Land) homeStretches(g hexgrid.Grid, hex hexgrid.Hex) []stretch {
	var out []stretch
	for _, r := range homeRoads()[hex] {
		if r.first > l.Players {
			continue
		}
		ax, az := g.Centre(r.from)
		bx, bz := g.Centre(r.to)
		out = append(out, stretch{ax: ax, az: az, bx: bx, bz: bz, sways: true, flatA: !l.hearth(r.from), flatB: !l.hearth(r.to)})
	}
	return out
}
