package worldgen

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// plotsRing is how many places the ring of plots, round the Heart, has.
var plotsRing = 6 * (hexgrid.Old.HeartRings() + 1)

// outward is a place in hexagon h, k of its side out from its middle,
// straight away from the heart: clear of its hearth and of its roads,
// which run along the ring and in to the Heart.
func outward(g hexgrid.Grid, h hexgrid.Hex, k float64) (float64, float64) {
	x, z := g.Centre(h)
	hx, hz := g.Centre(hexgrid.Hex{})
	d := math.Hypot(x-hx, z-hz)
	return x + (x-hx)/d*g.Side*k, z + (z-hz)/d*g.Side*k
}

func TestOpen(t *testing.T) {
	l := New(testSeed, 2)
	g := l.Grid()
	at := func(n int) (float64, float64) { return g.Centre(hexgrid.Old.Place(n)) }
	for _, tc := range []struct {
		name string
		n    int
		want bool
	}{
		{"the heart", 0, true}, {"player 1's land", 1, true}, {"player 2's land", 2, true},
		{"fogged land", 3, false}, {"fogged land in the plots' ring", 12, false}, {"fogged land in the ring past", plotsRing + 1, false}, {"no land", plotsRing + 15, false},
	} {
		x, z := at(tc.n)
		if got := l.Open(x, z); got != tc.want {
			t.Errorf("%s: Open = %v, want %v", tc.name, got, tc.want)
		}
	}
	// The whole Heart is open: its rings too.
	for _, h := range hexgrid.Old.Heart() {
		if x, z := g.Centre(h); !l.Open(x, z) {
			t.Errorf("the Heart's hexagon %v is closed", h)
		}
	}
	// The border between player 1 and the fog beyond is the hexagon's edge.
	x, z := at(1)
	fx, fz := at(plotsRing + 1)
	for _, tc := range []struct {
		k    float64
		want bool
	}{{0.49, true}, {0.51, false}} {
		if got := l.Open(x+(fx-x)*tc.k, z+(fz-z)*tc.k); got != tc.want {
			t.Errorf("%v of the way to the fogged hexagon: Open = %v", tc.k, got)
		}
	}
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if l.Open(bad, z) || l.Open(x, bad) {
			t.Errorf("Open(%v) is true", bad)
		}
	}
	if l.Open(-5, -5) || l.Open(1e9, 1e9) {
		t.Error("a place outside the world is open")
	}
}

func TestFitsOpenFindsAClosedNotchBetweenOpenCorners(t *testing.T) {
	l := New(testSeed, 1)
	g := l.Grid()
	// Player 1's hexagon touches the Heart to the north, and the fogged
	// hexagon of the player to come to the north-west. Its corner between
	// the three is a concave vertex of the placed land. This one-block
	// square covers a sliver of the fogged hexagon at that vertex even
	// though all four corners belong to placed land.
	px, pz := g.Centre(hexgrid.Old.Place(1))
	x := px - g.Side/2 + 0.22
	z := pz - g.Across()/2 - 0.01
	for _, dx := range []float64{-0.5, 0.5} {
		for _, dz := range []float64{-0.5, 0.5} {
			if !l.Open(x+dx, z+dz) {
				t.Fatal("concave-border fixture does not have four open corners")
			}
		}
	}
	if l.FitsOpen(x, z, 0.5) {
		t.Fatal("a body covering a closed notch was reported wholly open")
	}
}

func TestMayEdit(t *testing.T) {
	l := New(testSeed, 2)
	g := l.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	ax, az := g.Centre(hexgrid.Old.Place(1))
	fx, fz := g.Centre(hexgrid.Old.Place(4))
	// A place in player 1's land away from roads and the hearth: straight
	// away from the heart.
	px, pz := outward(g, hexgrid.Old.Place(1), 0.45)
	ox, oz := int(px), int(pz)
	y := l.Ground(ox, oz)
	if !l.MayEdit(1, ox, y, oz) || !l.MayEdit(1, ox, y-1, oz) || !l.MayEdit(1, ox, 0, oz) || !l.MayEdit(1, ox, world.WorldSizeY-1, oz) {
		t.Fatal("player 1 may not edit open ground on their own land")
	}
	if l.MayEdit(2, ox, y, oz) || l.MayEdit(0, ox, y, oz) || l.MayEdit(-1, ox, y, oz) || l.MayEdit(3, ox, y, oz) {
		t.Error("someone else may edit player 1's land")
	}
	if l.MayEdit(1, ox, -1, oz) || l.MayEdit(1, ox, world.WorldSizeY, oz) {
		t.Error("a block outside the world may be edited")
	}
	ox2, oz2 := outward(g, hexgrid.Old.Place(2), 0.45)
	for name, p := range map[string][2]float64{"the heart": {hx + 40, hz + 40}, "player 2's land": {ox2, oz2}, "fogged land": {fx, fz}, "no land": {4, 4}} {
		x, z := int(p[0]), int(p[1])
		if l.MayEdit(1, x, l.Ground(x, z), z) {
			t.Errorf("player 1 may edit %s", name)
		}
	}
	if x, z := int(ox2), int(oz2); !l.MayEdit(2, x, l.Ground(x, z), z) {
		t.Error("player 2 may not edit their own land")
	}
	// Nobody may change any of the Heart's hexagons, at any height: not
	// the middle, not its rings, not where it meets a plot.
	for _, h := range hexgrid.Old.Heart() {
		cx, cz := g.Centre(h)
		for _, d := range [][2]float64{{0, 0}, {50, 30}, {-60, -20}, {g.Side * 0.95, 0}} {
			x, z := int(cx+d[0]), int(cz+d[1])
			if l.HexAt(x, z) != h {
				continue
			}
			for who := 0; who <= MaxPlayers; who++ {
				for _, y := range []int{0, l.Ground(x, z) - 1, l.Ground(x, z), world.WorldSizeY - 1} {
					if l.MayEdit(who, x, y, z) {
						t.Fatalf("player %d may edit the Heart's hexagon %v at (%d, %d, %d)", who, h, x, y, z)
					}
				}
			}
		}
	}

	// The hearth and its floor are protected, at every height.
	cx, cz := int(ax), int(az)
	for _, d := range [][2]int{{0, 0}, {2, 0}, {0, -4}, {3, 2}} {
		for _, dy := range []int{-3, 0, 1, 30} {
			if l.MayEdit(1, cx+d[0], l.Ground(cx, cz)+dy, cz+d[1]) {
				t.Errorf("the hearth may be edited %v from its middle, %d above the floor", d, dy)
			}
		}
	}
	if !l.MayEdit(1, cx+7, l.Ground(cx+7, cz)+3, cz+7) && !l.MayEdit(1, cx-7, l.Ground(cx-7, cz)+3, cz+7) {
		t.Error("nothing may be built beside the hearth")
	}

	// The road in to the Rim Road: the road, the ground under it and the
	// air over it are protected; above the clearance is free.
	length := math.Hypot(hx-ax, hz-az) - RimRoad
	ux, uz := (hx-ax)/(length+RimRoad), (hz-az)/(length+RimRoad)
	for _, s := range []float64{20, 40, g.Across()/2 - 10} {
		rx, rz := ax+ux*s, az+uz*s
		x, z := int(rx), int(rz)
		top := l.Ground(x, z)
		for _, y := range []int{0, top - 1, top, top + roadClearance - 1} {
			if l.MayEdit(1, x, y, z) {
				t.Errorf("%v along the road, the block at height %d (road top %d) may be edited", s, y, top)
			}
		}
		if !l.MayEdit(1, x, top+roadClearance, z) {
			t.Errorf("%v along the road, nothing may be built above the clearance", s)
		}
		// Well to the side of the road the land is free again.
		sx, sz := int(rx+uz*(roadHalfWidth+3)), int(rz-ux*(roadHalfWidth+3))
		if !l.MayEdit(1, sx, l.Ground(sx, sz), sz) {
			t.Errorf("%v along the road, the ground beside it may not be edited", s)
		}
	}
}

// OnHearth is the floor nobody may build on, and only where a hearth stands.
func TestOnHearth(t *testing.T) {
	l := New(testSeed, 2)
	g := l.Grid()
	for n := 1; n <= 3; n++ {
		cx, cz := g.Centre(hexgrid.Old.Place(n))
		floor := 0
		for x := int(cx) - 8; x <= int(cx)+8; x++ {
			for z := int(cz) - 8; z <= int(cz)+8; z++ {
				on := l.OnHearth(x, z)
				if on {
					floor++
				}
				if n <= l.Players && on != (l.columnAt(g, x, z).top == world.Flagstone) {
					t.Fatalf("plot %d: OnHearth(%d, %d) is %v, but the floor there is not", n, x, z, on)
				}
				if on && l.MayEdit(n, x, l.Ground(x, z), z) {
					t.Fatalf("plot %d: (%d, %d) is on the hearth and may be edited", n, x, z)
				}
			}
		}
		if (floor > 0) != (n <= l.Players) {
			t.Errorf("plot %d has %d columns of hearth, with %d players", n, floor, l.Players)
		}
	}
}

func TestMist(t *testing.T) {
	l := New(testSeed, 1)
	g := l.Grid()
	for n := 0; n <= 1; n++ {
		x, z := g.Centre(hexgrid.Old.Place(n))
		if l.Mist(x, z) != 0 || l.Mist(x+g.Side*0.9, z) != 0 {
			t.Errorf("there is fog on placed hexagon %d", n)
		}
	}
	// The Heart's rings are placed too.
	for _, h := range hexgrid.Old.Heart() {
		if x, z := g.Centre(h); l.Mist(x, z) != 0 {
			t.Errorf("there is fog on the Heart's hexagon %v", h)
		}
	}
	// Out from player 1 through the middle of a side into fogged land.
	hx, hz := g.Centre(hexgrid.Old.Place(1))
	fx, fz := g.Centre(hexgrid.Old.Place(plotsRing + 1))
	ux, uz := (fx-hx)/g.Across(), (fz-hz)/g.Across()
	last := -1.0
	for _, tc := range []struct{ past, want float64 }{{-1, 0}, {-0.001, 0}, {0.001, 0}, {MistBlend / 2, MistEdge/2 + (1-MistEdge)*MistBlend/2/MistDepth}, {MistDepth / 2, MistEdge + (1-MistEdge)/2}, {MistDepth, 1}, {MistDepth + 80, 1}} {
		d := g.Across()/2 + tc.past
		got := l.Mist(hx+ux*d, hz+uz*d)
		if math.Abs(got-tc.want) > 1e-4 {
			t.Errorf("%v blocks into the fog: Mist = %v, want %v", tc.past, got, tc.want)
		}
		if got < last {
			t.Errorf("the fog thins going in")
		}
		last = got
	}
	// No step anywhere on the way in: a step is a hard line down the view.
	for past := -1.0; past < MistDepth+2; past++ {
		here, next := g.Across()/2+past, g.Across()/2+past+1
		if step := l.Mist(hx+ux*next, hz+uz*next) - l.Mist(hx+ux*here, hz+uz*here); step > 0.02 {
			t.Errorf("the fog thickens by %v in one block, %v blocks past the border", step, past)
		}
	}
	// A place that is fogged for one player clears when a second is placed
	// there.
	px, pz := g.Centre(hexgrid.Old.Place(2))
	if New(testSeed, 1).Mist(px, pz) <= MistEdge || New(testSeed, 2).Mist(px, pz) != 0 {
		t.Error("placing a player does not lift the fog from their land")
	}
	mx, mz := g.Centre(hexgrid.Hex{})
	if got := l.Placed(); len(got) != hexgrid.Old.HeartHexes()+1 || got[0] != [2]float64{mx, mz} || got[hexgrid.Old.HeartHexes()] != [2]float64{hx, hz} {
		t.Errorf("Placed = %v", got)
	}
	zone := len(zoneBog()) + len(zoneMeadow()) + len(zoneCrags()) + len(zoneAmberwood()) + len(zoneMountain())
	if got := FreshOld(testSeed, MaxPlayers).Placed(); len(got) != hexgrid.Old.HeartHexes()+MaxPlayers+zone || len(got) > MaxPlaced {
		t.Errorf("a full land has %d placed hexagons, want the Heart's, every plot and the zones' %d, and %d at most", len(got), zone, MaxPlaced)
	}
	// Hearths stand in the Keep's Hearthyard and on each plot, not in the
	// middle of the Heart or on its rings.
	kx, _, kz, ok := l.KeepHearth()
	if got := l.Hearths(); !ok || len(got) != 2 || got[0] != [2]float64{float64(kx) + 0.5, float64(kz) + 0.5} || got[1] != [2]float64{hx, hz} {
		t.Errorf("Hearths = %v", got)
	}
}

func TestJoin(t *testing.T) {
	l := New(testSeed, 2)
	w := l.Generate()
	g := l.Grid()

	// A player's changes: a tower well inside player 1's land, a chipped
	// block under it, and a wall across where the road from player 3 will
	// run in through the Heart to the Rim Road.
	hx, hz := g.Centre(hexgrid.Hex{})
	px, pz := outward(g, hexgrid.Old.Place(1), 0.45)
	tx, tz := int(px), int(pz)
	ty := l.Ground(tx, tz)
	for y := ty; y < ty+9; y++ {
		w.Set(tx, y, tz, world.Brick)
	}
	if w.Carve(tx, ty-1, tz, func(sx, sy, sz int) bool { return sy > 3 }) == 0 {
		t.Fatal("the test could not chip a block")
	}
	nx, nz := g.Centre(hexgrid.Old.Place(3))
	reach := math.Hypot(nx-hx, nz-hz)
	rx, rz := nx+(hx-nx)/reach*(reach-RimRoad)*0.8, nz+(hz-nz)/reach*(reach-RimRoad)*0.8
	wx, wz := int(rx), int(rz)
	if !hexgrid.Old.InHeart(l.HexAt(wx, wz)) {
		t.Fatal("the wall is not in the Heart")
	}
	wy := New(testSeed, 3).Ground(wx, wz)
	for y := wy; y < wy+5; y++ {
		w.Set(wx, y, wz, world.Brick)
	}
	// And a chipped block deep under that road, which stays stone.
	if w.At(wx, Lift+2, wz) != world.Stone || w.Carve(wx, Lift+2, wz, func(sx, sy, sz int) bool { return sx == 0 }) == 0 {
		t.Fatal("the test could not chip a block under the road")
	}

	next, ok := l.Join(w)
	if !ok || next.Players != 3 || next.Seed != l.Seed {
		t.Fatalf("Join gave %+v, %v", next, ok)
	}
	// The tower and the chipped block are still there.
	for y := ty; y < ty+9; y++ {
		if w.At(tx, y, tz) != world.Brick {
			t.Fatalf("the tower lost its block at height %d", y)
		}
	}
	if w.PartAt(tx, ty-1, tz) == nil {
		t.Error("the chipped block was made whole")
	}
	// The wall in the road's way is gone, and the road is there.
	if w.At(wx, wy, wz) != world.Air || w.At(wx, wy-1, wz) != world.Dirt {
		t.Errorf("where the new road runs there is %v on %v", w.At(wx, wy, wz), w.At(wx, wy-1, wz))
	}
	if w.PartAt(wx, Lift+2, wz) != nil {
		t.Error("a chipped block in a column the road replaced was not made whole")
	}
	// But for those changes, the world is the one the new layout generates.
	fresh := next.Generate()
	for y := ty; y < ty+9; y++ {
		fresh.Set(tx, y, tz, world.Brick)
	}
	fresh.Carve(tx, ty-1, tz, func(sx, sy, sz int) bool { return sy > 3 })
	if !w.Same(fresh) {
		t.Error("after Join the world is not the new layout's world with the player's changes")
	}

	// A full land takes no more.
	full := New(testSeed, MaxPlayers)
	if got, ok := full.Join(w); ok || got != full {
		t.Errorf("a full land took another player: %+v", got)
	}
}

func TestJoinIncludesCanopiesPastTheLandBounds(t *testing.T) {
	// With this real seed, a tree rooted at the edge of player 12's new
	// fogged land hangs leaves just beyond the hexagons' bounding box.
	const seed = 1
	const x, y, z = 588 + landShift, Lift + 43, 1 + landShift
	l := New(seed, 11)
	w := l.Generate()
	fresh := New(seed, 12).Generate()
	if w.At(x, y, z) != world.Air || fresh.At(x, y, z) != world.Leaves {
		t.Fatalf("canopy fixture changed: before %v, after %v", w.At(x, y, z), fresh.At(x, y, z))
	}
	if _, ok := l.Join(w); !ok {
		t.Fatal("player 12 did not join")
	}
	if got := w.At(x, y, z); got != world.Leaves {
		t.Errorf("Join left %v where the new layout generates canopy leaves", got)
	}
}

// The ring round the Heart holds players 1 to 18. Each has a hexagon of
// their own, with a road to it, and fog past it.
func TestTheRingsOfPlayers(t *testing.T) {
	if MaxPlayers != 18 {
		t.Fatalf("there is room for %d players", MaxPlayers)
	}
	full := New(testSeed, MaxPlayers)
	g := full.Grid()
	owned := map[hexgrid.Hex]int{}
	for n := 1; n <= MaxPlayers; n++ {
		h := hexgrid.Old.Place(n)
		if full.Kind(h) != Plot || full.Owner(h) != n {
			t.Errorf("player %d: the hexagon is %v, owned by %d", n, full.Kind(h), full.Owner(h))
		}
		if want := hexgrid.Old.HeartRings() + 1; h.Ring() != want {
			t.Errorf("player %d is in ring %d, want %d", n, h.Ring(), want)
		}
		owned[h] = n
		// A player builds on their own land, and nobody else does.
		x, z := g.Centre(h)
		px, pz := outward(g, h, 0.45)
		bx, bz := int(px), int(pz)
		for who := 1; who <= MaxPlayers; who++ {
			if got := full.MayEdit(who, bx, full.Ground(bx, bz), bz); got != (who == n) && full.Owner(g.At(float64(bx)+0.5, float64(bz)+0.5)) == n {
				t.Errorf("player %d may build on player %d's land: %v", who, n, got)
			}
		}
		if !full.Open(x+30, z+30) {
			t.Errorf("player %d cannot walk on their own land", n)
		}
	}
	if len(owned) != MaxPlayers {
		t.Errorf("%d players have %d hexagons", MaxPlayers, len(owned))
	}
	// The next hexagon is not there yet: it is fog, beside the last.
	if h := hexgrid.Old.Place(MaxPlayers + 1); full.Kind(h) != Fog || full.Owner(h) != 0 {
		t.Errorf("the hexagon of a player who cannot come is %v", full.Kind(h))
	}
	// Past the plots there is fog, one ring further, and it fits the world.
	fogRing := hexgrid.Old.HeartRings() + 2
	for _, h := range full.Hexes() {
		if h.Ring() > fogRing {
			t.Errorf("land in ring %d", h.Ring())
		}
		for _, c := range g.Corners(h) {
			if c[0] < 0 || c[0] > world.WorldSizeX || c[1] < 0 || c[1] > world.WorldSizeZ {
				t.Fatalf("hexagon %v is outside the world", h)
			}
		}
	}
	// Every hexagon of that ring would fit the world, whichever plots are
	// placed.
	for q := -fogRing; q <= fogRing; q++ {
		for r := -fogRing; r <= fogRing; r++ {
			if h := (hexgrid.Hex{Q: q, R: r}); h.Ring() == fogRing {
				for _, c := range g.Corners(h) {
					if c[0] < 0 || c[0] > world.WorldSizeX || c[1] < 0 || c[1] > world.WorldSizeZ {
						t.Fatalf("the fogged ring's hexagon %v is outside the world", h)
					}
				}
			}
		}
	}
}

// A thirteenth player joins past a corner of the ring: their land comes
// into being, and what the others built is kept.
func TestJoiningPastACornerOfTheRing(t *testing.T) {
	twelve := New(testSeed, 12)
	w := twelve.Generate()
	g := twelve.Grid()
	x, z := outward(g, hexgrid.Old.Place(2), 0.45)
	bx, bz := int(x), int(z)
	by := twelve.Ground(bx, bz) + 3
	w.Set(bx, by, bz, world.Brick)

	next, ok := twelve.Join(w)
	if !ok || next.Players != 13 {
		t.Fatalf("the thirteenth player did not join: %v, %d players", ok, next.Players)
	}
	if !w.Same(func() *world.World { f := next.Generate(); f.Set(bx, by, bz, world.Brick); return f }()) {
		t.Error("after joining, the world is not the land for thirteen with what was built")
	}
	hx, hz := outward(g, hexgrid.Old.Place(13), 0.45)
	if twelve.Open(hx, hz) || !next.Open(hx, hz) || !next.MayEdit(13, int(hx), next.Ground(int(hx), int(hz)), int(hz)) {
		t.Error("the thirteenth player's land is not theirs to walk and build on")
	}
	full := New(testSeed, MaxPlayers)
	if _, ok := full.Join(new(world.World)); ok {
		t.Error("a player joined a full world")
	}
}
