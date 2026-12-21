package worldgen

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestOpen(t *testing.T) {
	l := New(testSeed, 2)
	g := l.Grid()
	at := func(n int) (float64, float64) { return g.Centre(hexgrid.Place(n)) }
	for _, tc := range []struct {
		name string
		n    int
		want bool
	}{
		{"the heart", 0, true}, {"player 1's land", 1, true}, {"player 2's land", 2, true},
		{"fogged land", 3, false}, {"fogged land in ring 2", 8, false}, {"no land", 13, false},
	} {
		x, z := at(tc.n)
		if got := l.Open(x, z); got != tc.want {
			t.Errorf("%s: Open = %v, want %v", tc.name, got, tc.want)
		}
	}
	// The border between player 1 and the fog beyond is the hexagon's edge.
	x, z := at(1)
	fx, fz := at(7)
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
	hx, hz := g.Centre(hexgrid.Hex{})
	// The endpoint of the heart/player-1 shared side is a concave vertex of
	// their union. This one-block square covers a sliver of the fogged hexagon
	// at that vertex even though all four corners belong to placed land.
	x := hx - g.Side/2 + 0.22
	z := hz - g.Across()/2 - 0.01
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
	ax, az := g.Centre(hexgrid.Place(1))
	bx, bz := g.Centre(hexgrid.Place(2))
	fx, fz := g.Centre(hexgrid.Place(4))
	// A place in player 1's land away from roads and the hearth: straight
	// away from the heart.
	ox, oz := int(ax+(ax-hx)*0.3), int(az+(az-hz)*0.3)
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
	for name, p := range map[string][2]float64{"the heart": {hx + 40, hz + 40}, "player 2's land": {bx + 40, bz}, "fogged land": {fx, fz}, "no land": {4, 4}} {
		x, z := int(p[0]), int(p[1])
		if l.MayEdit(1, x, l.Ground(x, z), z) {
			t.Errorf("player 1 may edit %s", name)
		}
	}
	if x, z := int(bx+40), int(bz); !l.MayEdit(2, x, l.Ground(x, z), z) {
		t.Error("player 2 may not edit their own land")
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

	// The road to the heart: the road, the ground under it and the air over
	// it are protected; above the clearance is free.
	length := math.Hypot(hx-ax, hz-az)
	ux, uz := (hx-ax)/length, (hz-az)/length
	for _, s := range []float64{30, 60, 100, length/2 - 2} {
		rx, rz := roadLine(ax, az, ux, uz, s, length)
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

func TestMist(t *testing.T) {
	l := New(testSeed, 1)
	g := l.Grid()
	for n := 0; n <= 1; n++ {
		x, z := g.Centre(hexgrid.Place(n))
		if l.Mist(x, z) != 0 || l.Mist(x+g.Side*0.9, z) != 0 {
			t.Errorf("there is fog on placed hexagon %d", n)
		}
	}
	// Out from the heart through the middle of a side into fogged land.
	hx, hz := g.Centre(hexgrid.Hex{})
	fx, fz := g.Centre(hexgrid.Place(4))
	ux, uz := (fx-hx)/g.Across(), (fz-hz)/g.Across()
	last := -1.0
	for _, tc := range []struct{ past, want float64 }{{-1, 0}, {-0.001, 0}, {0.001, MistEdge}, {MistDepth / 2, MistEdge + (1-MistEdge)/2}, {MistDepth, 1}, {MistDepth + 80, 1}} {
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
	// A place that is fogged for one player clears when a second is placed
	// there.
	px, pz := g.Centre(hexgrid.Place(2))
	if New(testSeed, 1).Mist(px, pz) != 1 || New(testSeed, 2).Mist(px, pz) != 0 {
		t.Error("placing a player does not lift the fog from their land")
	}
	if got := l.Placed(); len(got) != 2 || got[0] != [2]float64{hx, hz} {
		t.Errorf("Placed = %v", got)
	}
}

func TestJoin(t *testing.T) {
	l := New(testSeed, 2)
	w := l.Generate()
	g := l.Grid()

	// A player's changes: a tower well inside player 1's land, a chipped
	// block under it, and a wall across where the road to player 3 will
	// run through the heart.
	ax, az := g.Centre(hexgrid.Place(1))
	hx, hz := g.Centre(hexgrid.Hex{})
	tx, tz := int(ax+(ax-hx)*0.3), int(az+(az-hz)*0.3)
	ty := l.Ground(tx, tz)
	for y := ty; y < ty+9; y++ {
		w.Set(tx, y, tz, world.Brick)
	}
	if w.Carve(tx, ty-1, tz, func(sx, sy, sz int) bool { return sy > 3 }) == 0 {
		t.Fatal("the test could not chip a block")
	}
	nx, nz := g.Centre(hexgrid.Place(3))
	reach := math.Hypot(nx-hx, nz-hz)
	rx, rz := roadLine(hx, hz, (nx-hx)/reach, (nz-hz)/reach, reach*0.3, reach)
	wx, wz := int(rx), int(rz)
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
	// With this real seed, a tree rooted at the edge of player 3's new
	// fogged ring hangs leaves just beyond the hexagons' bounding box.
	const seed = 0
	const x, y, z = 955 + landShift, Lift + 40, 1381 + landShift
	l := New(seed, 2)
	w := l.Generate()
	fresh := New(seed, 3).Generate()
	if w.At(x, y, z) != world.Air || fresh.At(x, y, z) != world.Leaves {
		t.Fatalf("canopy fixture changed: before %v, after %v", w.At(x, y, z), fresh.At(x, y, z))
	}
	if _, ok := l.Join(w); !ok {
		t.Fatal("player 3 did not join")
	}
	if got := w.At(x, y, z); got != world.Leaves {
		t.Errorf("Join left %v where the new layout generates canopy leaves", got)
	}
}

// The second ring holds players 7 to 18. Each has a hexagon of their own,
// with a road to it, and fog past it.
func TestTheSecondRingOfPlayers(t *testing.T) {
	if MaxPlayers != 18 {
		t.Fatalf("there is room for %d players", MaxPlayers)
	}
	twelve := New(testSeed, 12)
	g := twelve.Grid()
	owned := map[hexgrid.Hex]int{}
	for n := 1; n <= 12; n++ {
		h := hexgrid.Place(n)
		if twelve.Kind(h) != Plot || twelve.Owner(h) != n {
			t.Errorf("player %d: the hexagon is %v, owned by %d", n, twelve.Kind(h), twelve.Owner(h))
		}
		if want := 1 + (n-1)/6; h.Ring() != want {
			t.Errorf("player %d is in ring %d, want %d", n, h.Ring(), want)
		}
		owned[h] = n
		// A player builds on their own land, and nobody else does.
		x, z := g.Centre(h)
		bx, bz := int(x)+40, int(z)+40
		for who := 1; who <= 12; who++ {
			if got := twelve.MayEdit(who, bx, twelve.Ground(bx, bz), bz); got != (who == n) && twelve.Owner(g.At(float64(bx)+0.5, float64(bz)+0.5)) == n {
				t.Errorf("player %d may build on player %d's land: %v", who, n, got)
			}
		}
		if !twelve.Open(x+30, z+30) {
			t.Errorf("player %d cannot walk on their own land", n)
		}
	}
	if len(owned) != 12 {
		t.Errorf("12 players have %d hexagons", len(owned))
	}
	// The thirteenth hexagon is not there yet: it is fog, beside the twelfth.
	if h := hexgrid.Place(13); twelve.Kind(h) != Fog || twelve.Owner(h) != 0 {
		t.Errorf("the hexagon of a player who has not come is %v", twelve.Kind(h))
	}
	// Past the second ring there is fog, and it fits the world.
	for _, h := range twelve.Hexes() {
		if h.Ring() > 3 {
			t.Errorf("land in ring %d", h.Ring())
		}
		for _, c := range g.Corners(h) {
			if c[0] < 0 || c[0] > world.WorldSizeX || c[1] < 0 || c[1] > world.WorldSizeZ {
				t.Fatalf("hexagon %v is outside the world", h)
			}
		}
	}
}

// A seventh player joins a full first ring: their land comes into being
// in the second, and what the others built is kept.
func TestJoiningIntoTheSecondRing(t *testing.T) {
	six := New(testSeed, 6)
	w := six.Generate()
	g := six.Grid()
	x, z := g.Centre(hexgrid.Place(2))
	bx, bz := int(x)+40, int(z)+40
	by := six.Ground(bx, bz) + 3
	w.Set(bx, by, bz, world.Brick)

	seven, ok := six.Join(w)
	if !ok || seven.Players != 7 {
		t.Fatalf("the seventh player did not join: %v, %d players", ok, seven.Players)
	}
	if !w.Same(func() *world.World { f := seven.Generate(); f.Set(bx, by, bz, world.Brick); return f }()) {
		t.Error("after joining, the world is not the land for seven with what was built")
	}
	hx, hz := g.Centre(hexgrid.Place(7))
	if six.Open(hx+30, hz+30) || !seven.Open(hx+30, hz+30) || !seven.MayEdit(7, int(hx)+40, seven.Ground(int(hx)+40, int(hz)+40), int(hz)+40) {
		t.Error("the seventh player's land is not theirs to walk and build on")
	}
	full := New(testSeed, MaxPlayers)
	if _, ok := full.Join(new(world.World)); ok {
		t.Error("a player joined a full world")
	}
}
