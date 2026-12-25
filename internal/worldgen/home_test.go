package worldgen

import (
	"math"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// homeZoneAt gives the ID of the zone the Home layout has on a hexagon.
func homeZoneAt(h hexgrid.Hex) string {
	for _, z := range homeZones {
		if slices.Contains(z.Hexes, [2]int{h.Q, h.R}) {
			return z.ID
		}
	}
	return ""
}

// The Home layout has the five zones on the hexagons of
// docs/world_hex_map.md, whoever plays, and every other hexagon of rings 1 to
// 4 is one player's or wild.
func TestTheHomeLayout(t *testing.T) {
	t.Parallel()
	zoneKind := map[string]Kind{"bubbling_bog": Bog, meadow.ZoneID: Meadow, crags.ZoneID: Crags, "whispering_amberwood": Amberwood, mountain.ZoneID: Mountain}
	for players := 1; players <= MaxPlayers; players++ {
		l := FreshHome(testSeed, players)
		if l.Layout != hexgrid.Home || l.KeepStage != 0 || l.Players != players || l.HasKeep() {
			t.Fatalf("%d players: the land is %+v", players, l)
		}
		mountainSide := hexgrid.Hex{Q: 0, R: -5}.Neighbours()
		g := l.Grid()
		owned, count := map[int]hexgrid.Hex{}, map[Kind]int{}
		seen := map[hexgrid.Hex]bool{}
		for _, h := range l.Hexes() {
			k := l.Kind(h)
			if seen[h] {
				t.Errorf("%d players: %v is listed twice", players, h)
			}
			seen[h] = true
			count[k]++
			if n := l.Owner(h); (n > 0) != (k == Plot) {
				t.Errorf("%d players: %v is %v and player %d's", players, h, k, n)
			} else if n > 0 {
				if o, ok := owned[n]; ok {
					t.Errorf("%d players: player %d has %v and %v", players, n, o, h)
				}
				owned[n] = h
			}
			want := Wild
			switch id := homeZoneAt(h); {
			case h == hexgrid.Hex{}:
				want = Heart
			case id != "":
				want = zoneKind[id]
			case h.Ring() == 5, h.Ring() == 6 && slices.Contains(mountainSide[:], h):
				want = Fog
			case l.Layout.Index(h) > 0 && l.Layout.Index(h) <= players:
				want = Plot
			}
			if k != want {
				t.Errorf("%d players: %v is %v, want %v", players, h, k, want)
			}
			// Behind the mountain the fog goes on past the world's side.
			for _, c := range g.Corners(h) {
				if h.Ring() <= 5 && (c[0] < 0 || c[0] > world.WorldSizeX || c[1] < 0 || c[1] > world.WorldSizeZ) {
					t.Fatalf("hexagon %v is outside the world", h)
				}
			}
		}
		if len(seen) != 1+3*5*6+3 || len(owned) != players || count[Wild] != 1+3*4*5-1-12-players {
			t.Errorf("%d players: %d hexagons, %d players' and %d wild", players, len(seen), len(owned), count[Wild])
		}
		if n := len(l.Placed()); n != 62 || n > MaxPlaced {
			t.Errorf("%d players: %d hexagons are open, and there is room for %d", players, n, MaxPlaced)
		}
	}
}

// The order of the plots is what a saved world has: the list here is a copy
// on purpose. The first 14 touch no zone but the beginners' meadow, the last
// four none but it and the crags.
func TestHomePlotsStayWhereTheyAre(t *testing.T) {
	want := []hexgrid.Hex{
		{Q: 0, R: -1}, {Q: 1, R: -1}, {Q: 1, R: 0}, {Q: 2, R: -1}, {Q: 2, R: 0}, {Q: 1, R: 1},
		{Q: 0, R: 2}, {Q: 1, R: 2}, {Q: 0, R: 3}, {Q: -1, R: 3}, {Q: -2, R: 3}, {Q: -3, R: 3},
		{Q: 3, R: -2}, {Q: -1, R: -2}, {Q: -1, R: 0}, {Q: -1, R: -1}, {Q: -2, R: 2}, {Q: -2, R: -1},
	}
	if len(want) != MaxPlayers {
		t.Fatalf("%d plots for %d players", len(want), MaxPlayers)
	}
	for i, h := range want {
		n := i + 1
		if got := hexgrid.Home.Place(n); got != h || hexgrid.Home.Index(h) != n {
			t.Errorf("plot %d is %v, want %v", n, got, h)
		}
		if homeZoneAt(h) != "" {
			t.Errorf("plot %d is a zone's", n)
		}
		for _, o := range h.Neighbours() {
			if id := homeZoneAt(o); id != "" && id != meadow.ZoneID && (n <= 14 || id != crags.ZoneID) {
				t.Errorf("plot %d touches %s", n, id)
			}
		}
	}
	if hexgrid.Home.Place(MaxPlayers+1) != (hexgrid.Hex{}) || hexgrid.Home.Index(hexgrid.Hex{Q: 0, R: -2}) != 0 {
		t.Error("there is a plot past the last")
	}
}

// homeStart is the way in to every walk: on the Home Hex, off its hearth.
func homeStart(w *world.World, l Land) [3]int {
	x, z := l.Grid().Centre(hexgrid.Hex{})
	return standOn(w, int(x)+8, int(z))
}

// homeWalk gives every place a keeper comes to on foot from start: up one
// block without a jump, down six.
func homeWalk(w *world.World, start [3]int) func(x, y, z int) bool {
	seen := make([]uint64, world.WorldSizeX*world.WorldSizeY*world.WorldSizeZ/64+1)
	at := func(x, y, z int) (int, uint64) {
		i := (y*world.WorldSizeZ+z)*world.WorldSizeX + x
		return i / 64, 1 << (i % 64)
	}
	free := func(x, y, z int) bool { return !w.At(x, y, z).Solid() }
	stands := func(x, y, z int) bool {
		return y > 0 && !free(x, y-1, z) && free(x, y, z) && free(x, y+1, z) && free(x, y+2, z)
	}
	has := func(x, y, z int) bool {
		if !world.InWorld(x, y, z) {
			return false
		}
		i, bit := at(x, y, z)
		return seen[i]&bit != 0
	}
	queue := [][3]int32{{int32(start[0]), int32(start[1]), int32(start[2])}}
	for len(queue) > 0 {
		q := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		c := [3]int{int(q[0]), int(q[1]), int(q[2])}
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, z := c[0]+d[0], c[2]+d[1]
			for y := c[1] + 1; y >= c[1]-6; y-- {
				if !world.InWorld(x, y+2, z) || !stands(x, y, z) || y > c[1] && !free(c[0], c[1]+3, c[2]) || y < c[1] && !free(x, c[1]+2, z) {
					continue
				}
				if i, bit := at(x, y, z); seen[i]&bit == 0 {
					seen[i] |= bit
					queue = append(queue, [3]int32{int32(x), int32(y), int32(z)})
				}
				break
			}
		}
	}
	return has
}

// With one player, a family and a full world, everybody walks from the Home
// Hex to every plot, every wild hexagon, every site of every zone and into
// every dungeon arch, round the ruin and round the whole Keep. With
// EMBERKEEP_HOME_SEEDS=24 it tries that many seeds, each with 1 and 18
// players.
func TestEveryHomeZoneIsWalkedTo(t *testing.T) {
	t.Parallel()
	lands := []Land{FreshHome(testSeed+1, 1), FreshHome(testSeed+4, 4), FreshHome(testSeed+MaxPlayers, MaxPlayers)}
	if n, _ := strconv.Atoi(os.Getenv("EMBERKEEP_HOME_SEEDS")); n > 0 {
		lands = nil
		for seed := range uint32(n) {
			lands = append(lands, FreshHome(seed, 1), FreshHome(seed, MaxPlayers))
		}
	}
	for _, l := range lands {
		w := l.Generate()
		everyHomeWalk(t, l, w)
		l.KeepStage = MaxKeepStage
		l.Restamp(w)
		everyHomeWalk(t, l, w)
	}
}

func everyHomeWalk(t *testing.T, l Land, w *world.World) {
	t.Helper()
	g := l.Grid()
	walked := homeWalk(w, homeStart(w, l))
	if arches := l.KeepArches(); len(arches) != 4 {
		t.Errorf("%d arches", len(arches))
	} else {
		for _, a := range arches {
			if !walked((a.X0+a.X1)/2, a.Y0, a.Z1-3) {
				t.Errorf("seed %d, %d players, stage %d: nobody walks into %s", l.Seed, l.Players, l.KeepStage, a.Name)
			}
		}
	}
	near := func(x, z float64) bool {
		for dx := -6; dx <= 6; dx++ {
			for dz := -6; dz <= 6; dz++ {
				for y := 1; y < world.WorldSizeY; y++ {
					if walked(int(x)+dx, y, int(z)+dz) {
						return true
					}
				}
			}
		}
		return false
	}
	for _, h := range l.openHexes() {
		if x, z := g.Centre(h); (l.Kind(h) == Plot || l.Kind(h) == Wild) && !near(x, z) {
			t.Errorf("seed %d, %d players, stage %d: nobody walks to %v, %v", l.Seed, l.Players, l.KeepStage, l.Kind(h), h)
		}
	}
	sites := map[string][][2]float64{}
	for _, s := range l.Bog().Sites {
		sites["bog"] = append(sites["bog"], [2]float64{s.X, s.Z})
	}
	for _, s := range l.Meadow().Sites {
		sites["meadow"] = append(sites["meadow"], [2]float64{s.X, s.Z})
	}
	for _, s := range l.Crags().Sites {
		sites["crags"] = append(sites["crags"], [2]float64{s.X, s.Z})
	}
	for _, s := range l.Amberwood().Sites {
		sites["amberwood"] = append(sites["amberwood"], [2]float64{s.X, s.Z})
	}
	for _, s := range l.Mountain().Sites {
		sites["mountain"] = append(sites["mountain"], [2]float64{s.X, s.Z})
	}
	if len(sites) != 5 {
		t.Fatalf("seed %d, %d players: %d zones have sites", l.Seed, l.Players, len(sites))
	}
	for zone, all := range sites {
		for i, s := range all {
			if !near(s[0], s[1]) {
				t.Errorf("seed %d, %d players, stage %d: nobody walks to site %d of the %s", l.Seed, l.Players, l.KeepStage, i, zone)
			}
		}
	}
}

// A player changes blocks on their own plot alone: nobody on the Home Hex,
// the wild, a zone, a road, or in the fog.
func TestHomeEditRules(t *testing.T) {
	t.Parallel()
	l := FreshHome(testSeed, 3)
	g := l.Grid()
	for _, h := range l.Hexes() {
		x, z := outward(g, h, 0.45)
		if h == (hexgrid.Hex{}) {
			x, z = g.Centre(h)
			x += 25
		}
		bx, bz := int(x), int(z)
		y := l.Ground(bx, bz) + roadClearance + 1 // over any road
		for who := 0; who <= MaxPlayers; who++ {
			if got, want := l.MayEdit(who, bx, y, bz), l.Kind(h) == Plot && l.Owner(h) == who; got != want {
				t.Errorf("player %d may build on %v, %v: %v", who, h, l.Kind(h), got)
			}
		}
		if got, want := l.Open(x, z), l.Kind(h) != Fog; got != want {
			t.Errorf("%v, %v, is open: %v", h, l.Kind(h), got)
		}
	}
	// Plot 1's road to the Home Hex, in the middle of its shared side.
	ax, az := g.Centre(hexgrid.Home.Place(1))
	bx, bz := g.Centre(hexgrid.Hex{})
	x, z := int(ax+0.4*(bx-ax)), int(az+0.4*(bz-az))
	road := 0
	for dx := -20; dx <= 20; dx++ {
		if !l.MayEdit(1, x+dx, l.Ground(x+dx, z), z) {
			road++
		}
	}
	if road < 4 {
		t.Errorf("%d blocks across plot 1 are a road's", road)
	}
}

// A new player gets the wild hexagon that is the next plot: with its hearth
// and its road, and nothing else changed.
func TestHomeJoinTakesTheWild(t *testing.T) {
	t.Parallel()
	l := FreshHome(testSeed, 4)
	w, g := l.Generate(), l.Grid()
	h := hexgrid.Home.Place(5)
	if l.Kind(h) != Wild {
		t.Fatalf("the next plot is %v", l.Kind(h))
	}
	px, pz := outward(g, hexgrid.Home.Place(4), 0.45)
	y := l.Ground(int(px), int(pz))
	w.Set(int(px), y, int(pz), world.Brick)
	// Plot 5's road will cross plot 3. A player can already build above it.
	ax, az := g.Centre(h)
	bx, bz := g.Centre(hexgrid.Home.Place(3))
	d := math.Hypot(bx-ax, bz-az)
	rx, rz := roadLine(ax, az, (bx-ax)/d, (bz-az)/d, d-40, d)
	x, z := int(rx), int(rz)
	top := l.Ground(x, z) + 20
	if !l.MayEdit(3, x, top, z) {
		t.Fatal("expected an editable plot")
	}
	w.Set(x, top, z, world.Brick)
	next, ok := l.Join(w)
	if !ok || next != FreshHome(testSeed, 5) || next.Kind(h) != Plot || next.Owner(h) != 5 {
		t.Fatalf("Join gave %+v, %v", next, ok)
	}
	if next.MayEdit(3, x, next.Ground(x, z), z) {
		t.Fatal("missing new road")
	}
	want := next.Generate()
	want.Set(x, top, z, world.Brick)
	want.Set(int(px), y, int(pz), world.Brick)
	if !w.Same(want) {
		t.Error("after Join the world is not the new land's with the player's changes")
	}
	if hearths := next.Hearths(); len(hearths) != 6 {
		t.Errorf("there are %d hearths for the Home Hex and five players", len(hearths))
	}
}

// The Home Hex is level in the middle, and has its hearth.
func TestTheHomeHexIsLevel(t *testing.T) {
	t.Parallel()
	for seed := range uint32(20) {
		l := FreshHome(seed, 1)
		cx, cz := l.Grid().Centre(hexgrid.Hex{})
		want := l.Ground(int(cx)+7, int(cz))
		if c := l.homeColumn(int(cx)+homehex.Flat, int(cz)); want < int(dry) || c.top != world.Grass {
			t.Errorf("seed %d: the Home Hex is at %d, of %v", seed, want, c.top)
		}
		for a := range 32 {
			for r := hearthFloor + 2.0; r <= homehex.Flat-1; r += 4 {
				x, z := cx+r*math.Cos(float64(a)*math.Pi/16), cz+r*math.Sin(float64(a)*math.Pi/16)
				if got := l.Ground(int(x), int(z)); got != want {
					t.Fatalf("seed %d: the ground is %d at (%.0f, %.0f) and %d in the middle", seed, got, x-cx, z-cz, want)
				}
			}
		}
		if hearths := l.Hearths(); hearths[0] != [2]float64{cx + 0.5, cz + 0.5} {
			t.Errorf("seed %d: the first hearth is at %v", seed, hearths[0])
		}
	}
}

func TestMakeRefusesWhatItDoesNotKnow(t *testing.T) {
	for name, c := range map[string]struct {
		layout hexgrid.Layout
		stage  uint8
		zones  []zonefile.Placing
		good   bool
	}{
		"old":                {hexgrid.Old, 0, nil, true},
		"home":               {hexgrid.Home, 0, homeZones, true},
		"the last stage":     {hexgrid.Home, MaxKeepStage, homeZones, true},
		"a later layout":     {hexgrid.Home + 1, 0, nil, false},
		"a later stage":      {hexgrid.Home, MaxKeepStage + 1, homeZones, false},
		"a stage in the old": {hexgrid.Old, 1, nil, false},
		"a zone on a plot":   {hexgrid.Home, 0, []zonefile.Placing{{ID: mountain.ZoneID, Hexes: [][2]int{{0, -1}}}}, false},
	} {
		l, err := Make(testSeed, 1, c.layout, c.stage, c.zones)
		if (err == nil) != c.good {
			t.Errorf("%s: %v", name, err)
		}
		if c.good && (l.Layout != c.layout || l.KeepStage != c.stage || len(l.Zones()) != len(c.zones)) {
			t.Errorf("%s gave %+v", name, l)
		}
	}
}

func TestMakeRefusesImpossibleHomeZones(t *testing.T) {
	for _, zones := range [][]zonefile.Placing{nil, homeZones[:4], {{ID: mountain.ZoneID, Hexes: [][2]int{{1, -1}}}}} {
		if _, err := Make(7, 1, hexgrid.Home, 0, zones); err == nil {
			t.Errorf("accepted %v", zones)
		}
	}
}

func TestHomeLevelIncludesRoadShoulders(t *testing.T) {
	l := FreshHome(0, MaxPlayers)
	cx, cz := l.Grid().Centre(hexgrid.Hex{})
	want := l.Ground(int(cx), int(cz))
	for dx := -homehex.Flat; dx < homehex.Flat; dx++ {
		for dz := -homehex.Flat; dz < homehex.Flat; dz++ {
			if math.Hypot(float64(dx)+0.5, float64(dz)+0.5) > homehex.Flat-1 {
				continue
			}
			if got := l.Ground(int(cx)+dx, int(cz)+dz); got != want {
				t.Fatalf("%d,%d height %d want %d", dx, dz, got, want)
			}
		}
	}
}

// Design has locked the Bubbling Bog's layout (#567). In a Home world its
// height, its sites and all its boardwalks, the five ways in with them, are
// those of an Old world of the same seed. Two more hexagons beside it are open,
// [2,2] and [4,-2], so two more ways in come after those. Its land differs from
// the Old world's only beside these two, and each is walked in and out without a jump.
func TestTheBogOfAHomeWorldIsLaidOutAsBefore(t *testing.T) {
	t.Parallel()
	hexes := []hexgrid.Hex{{Q: 3, R: 1}, {Q: 4, R: 0}, {Q: 4, R: -1}}
	for i := range uint32(40) {
		seed := i*7919 + 3
		oldLand, homeLand := New(seed, 1).WithBog(hexes...), FreshHome(seed, 1)
		old, home, g := oldLand.Bog(), homeLand.Bog(), homeLand.Grid()
		if old.Base != home.Base {
			t.Errorf("seed %d: the bog lies at %d, want %d", seed, home.Base, old.Base)
		}
		if !slices.Equal(old.Sites, home.Sites) || !slices.Equal(old.Ruin, home.Ruin) {
			t.Errorf("seed %d: the sites differ", seed)
		}
		n := len(old.Walks)
		if len(home.Walks) != n+2 || !slices.Equal(old.Walks, home.Walks[:n]) {
			t.Fatalf("seed %d: the boardwalks differ", seed)
		}
		ways := home.Walks[n:]
		off := func(x, z int) (d float64) {
			d = math.Inf(1)
			for _, w := range ways {
				n, _, _ := w.Near(float64(x)+0.5, float64(z)+0.5)
				d = min(d, n)
			}
			return d
		}
		// The slope beside a boardwalk reaches 11 blocks from its middle.
		x0, z0, x1, z1 := bounds(g, hexes)
		for x := x0; x < x1; x += 3 {
			for z := z0; z < z1; z += 3 {
				if slices.Contains(hexes, g.At(float64(x)+0.5, float64(z)+0.5)) && off(x, z) > 11 &&
					oldLand.columnAt(g, x, z) != homeLand.columnAt(g, x, z) {
					t.Fatalf("seed %d: the land at %d,%d differs, %.0f blocks from a new way in", seed, x, z, off(x, z))
				}
			}
		}
		for _, w := range ways {
			if in, out := walkedAlong(homeLand, w, false), walkedAlong(homeLand, w, true); !in || !out {
				t.Errorf("seed %d: nobody walks both in and out by the way at %.0f,%.0f", seed, w.AX, w.AZ)
			}
		}
	}
}

// walkedAlong says whether a keeper gets from a walk's start outside the bog to
// its end, or back, without a jump and without leaving its boards. The land
// before the bog has none: there they go 8 blocks to each side.
func walkedAlong(l Land, w bog.Walk, back bool) bool {
	g := l.Grid()
	at := func(x, z float64) [2]int { return [2]int{int(math.Floor(x)), int(math.Floor(z))} }
	start, end := at(w.AX, w.AZ), at(w.BX, w.BZ)
	height := func(c [2]int) int { return max(l.columnAt(g, c[0], c[1]).height, WaterLevel) }
	if back {
		start, end = end, start
	}
	seen, queue := map[[2]int]bool{start: true}, [][2]int{start}
	for len(queue) > 0 && !seen[end] {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if off, _, _ := w.Near(float64(n[0])+0.5, float64(n[1])+0.5); seen[n] || height(n) > height(c)+1 ||
				off > bog.WalkHalf && (off > 8 || l.Bog().In(float64(n[0])+0.5, float64(n[1])+0.5)) {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	return seen[end]
}

// Every world made now has the Home layout, its five zones and a ruined Keep
// (#549). The flag -old-land gives the land from before.
func TestAWorldMadeNowHasTheHomeLayout(t *testing.T) {
	for _, players := range []int{1, MaxPlayers} {
		if got := Fresh(7, players); got != FreshHome(7, players) || got.Layout != hexgrid.Home || got.KeepStage != 0 || len(got.Zones()) != len(homeZones) {
			t.Errorf("a world for %d made now has the land %+v", players, got)
		}
	}
	if got := FreshOld(7, 2); got.Layout != hexgrid.Old || !got.HasKeep() || len(got.Zones()) != 1 {
		t.Errorf("the land from before is %+v", got)
	}
}
