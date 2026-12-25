package worldgen

import (
	"fmt"
	"math"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const testSeed = 7

// A world takes a moment to build, so the tests share these.
var (
	three     = New(testSeed, 3)
	land      = sync.OnceValue(func() *world.World { return three.Generate() })
	two       = sync.OnceValue(func() *world.World { return New(testSeed, 2).Generate() })
	isRoadTop = map[world.BlockID]bool{world.Dirt: true, world.Planks: true, world.Flagstone: true}
)

func isTree(b world.BlockID) bool { return b == world.Log || b == world.Leaves }

// isCavern reports whether b is a block the caverns put in the rock.
func isCavern(b world.BlockID) bool {
	return b == world.Air || b.Liquid() || b == world.EmberOre
}

// wayColumns lists the columns a land's ways in change: the tunnel, and
// the boulders by its mouth.
func wayColumns(l Land) map[[2]int]bool {
	out := map[[2]int]bool{}
	for _, w := range l.caverns().ways {
		x0, z0, x1, z1 := w.reach()
		for x := int(x0); x <= int(x1); x++ {
			for z := int(z0); z <= int(z1); z++ {
				if lo, hi := w.carve(x, z, 1); hi > lo || w.boulder(x, z) > 0 {
					out[[2]int{x, z}] = true
				}
			}
		}
	}
	return out
}

// grounds is three.Ground for every column, worked out once on every core.
var grounds = sync.OnceValue(func() []int16 {
	out := make([]int16, world.WorldSizeX*world.WorldSizeZ)
	var wg sync.WaitGroup
	const strip = 64
	for x0 := 0; x0 < world.WorldSizeX; x0 += strip {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for x := x0; x < x0+strip; x++ {
				for z := 0; z < world.WorldSizeZ; z++ {
					out[x*world.WorldSizeZ+z] = int16(three.Ground(x, z))
				}
			}
		}()
	}
	wg.Wait()
	return out
})

func groundOf(x, z int) int { return int(grounds()[x*world.WorldSizeZ+z]) }

// eachColumn calls visit for every stepth column of the world.
func eachColumn(step int, visit func(x, z int)) {
	for x := 0; x < world.WorldSizeX; x += step {
		for z := 0; z < world.WorldSizeZ; z += step {
			visit(x, z)
		}
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	if !three.Generate().Same(land()) {
		t.Error("the same seed and players gave two different worlds")
	}
	if two().Same(land()) {
		t.Error("two different numbers of players gave the same world")
	}
	// Seeds are compared on the smallest world, to save time.
	if New(testSeed+1, 0).Generate().Same(New(testSeed, 0).Generate()) {
		t.Error("two different seeds gave the same world")
	}
}

func TestKindsOfHexagon(t *testing.T) {
	if New(1, -4).Players != 0 || New(1, 99).Players != MaxPlayers {
		t.Fatal("the number of players is not brought into range")
	}
	l := New(1, 2)
	one, two, next := hexgrid.Old.Place(1), hexgrid.Old.Place(2), hexgrid.Old.Place(3)
	// plotsRing is how many places the ring of plots has.
	plotsRing := 6 * (hexgrid.Old.HeartRings() + 1)
	for _, tc := range []struct {
		hex   hexgrid.Hex
		kind  Kind
		owner int
	}{
		{hexgrid.Hex{}, Heart, 0},
		{hexgrid.Hex{Q: 1}, Heart, 0}, // the Heart's first ring
		{hexgrid.Hex{R: -1}, Heart, 0},
		{hexgrid.Hex{Q: hexgrid.Old.HeartRings()}, Heart, 0}, // its last ring
		{one, Plot, 1},
		{two, Plot, 2},
		{next, Fog, 0},                                   // the plots' ring, touches the Heart
		{hexgrid.Old.Place(12), Fog, 0},                  // the plots' ring, on the far side
		{hexgrid.Old.Place(plotsRing + 1), Fog, 0},       // the ring past, touches the first plot
		{hexgrid.Old.Place(plotsRing + 15), Beyond, 0},   // the ring past, away from the plots
		{hexgrid.Old.Place(2*plotsRing + 13), Beyond, 0}, // two rings past
		{hexgrid.Hex{Q: 40, R: -3}, Beyond, 0},
	} {
		if got := l.Kind(tc.hex); got != tc.kind {
			t.Errorf("Kind(%v) = %v, want %v", tc.hex, got, tc.kind)
		}
		if got := l.Owner(tc.hex); got != tc.owner {
			t.Errorf("Owner(%v) = %v, want %v", tc.hex, got, tc.owner)
		}
	}
	// Every fogged hexagon touches a placed one, and every neighbour of a
	// placed one exists.
	hexes := l.Hexes()
	heart := hexgrid.Old.HeartHexes()
	if len(hexes) < heart+2 || hexes[0] != (hexgrid.Hex{}) || hexes[heart] != one || hexes[heart+1] != two {
		t.Fatalf("Hexes starts %v", hexes[:min(heart+2, len(hexes))])
	}
	seen := map[hexgrid.Hex]bool{}
	for i, h := range hexes {
		if seen[h] {
			t.Fatalf("Hexes lists %v twice", h)
		}
		seen[h] = true
		want := Fog
		switch {
		case i < heart:
			want = Heart
		case i < heart+2:
			want = Plot
		}
		if l.Kind(h) != want {
			t.Errorf("hexagon %d, %v, is %v, want %v", i, h, l.Kind(h), want)
		}
	}
	for _, h := range hexes[:heart+2] {
		for _, n := range h.Neighbours() {
			if !seen[n] {
				t.Errorf("%v, next to %v, does not exist", n, h)
			}
		}
	}
	// With the Heart alone there are the Heart and the fogged ring
	// round it.
	if got := len(New(1, 0).Hexes()); got != hexgrid.Old.HeartHexes()+plotsRing {
		t.Errorf("an empty world has %d hexagons, want %d", got, hexgrid.Old.HeartHexes()+plotsRing)
	}
	// With every player the Heart and the plots' ring exist, and the
	// part of the next ring that touches the 18 plots, and it fits the
	// world. The 18 plots run from the south corner of their ring round
	// four more of its corners (a corner every HeartRings+1 places): 18
	// hexagons of the next ring touch them along their sides, one more
	// at each of the five corners, and one at the end.
	full := New(1, MaxPlayers)
	corners := (MaxPlayers-1)/(hexgrid.Old.HeartRings()+1) + 1
	if want := hexgrid.Old.HeartHexes() + plotsRing + MaxPlayers + corners + 1; len(full.Hexes()) != want {
		t.Errorf("a full world has %d hexagons, want %d", len(full.Hexes()), want)
	}
	g := full.Grid()
	for _, h := range full.Hexes() {
		for _, c := range g.Corners(h) {
			if c[0] < 0 || c[0] > world.WorldSizeX || c[1] < 0 || c[1] > world.WorldSizeZ {
				t.Fatalf("a corner of %v is outside the world: %v", h, c)
			}
		}
	}
}

func TestHeightRange(t *testing.T) {
	low, high := maxHeight, 0
	eachColumn(3, func(x, z int) {
		h := Height(testSeed, x, z)
		if h < 1 || h > maxHeight {
			t.Fatalf("Height(%d,%d) = %d, want 1..%d", x, z, h, maxHeight)
		}
		low, high = min(low, h), max(high, h)
	})
	// There is water to swim in and a hill to climb, and room above the
	// highest ground for a tree and a tower.
	if low >= WaterLevel-3 || high < rockLine+4 || high > Lift+96 {
		t.Errorf("heights run from %d to %d", low, high)
	}
	// Under the lowest ground's soil there is rock down past Lift, so all
	// that is under Lift is stone (see fill).
	if low-1-soilDepth <= Lift {
		t.Errorf("the lowest ground, %d, has soil at or under Lift (%d)", low, Lift)
	}
}

func TestLayers(t *testing.T) {
	cases := []struct {
		top       world.BlockID
		height, y int
		want      world.BlockID
	}{
		{world.Grass, 40, 45, world.Air},
		{world.Grass, 40, 40, world.Air},
		{world.Grass, 40, 39, world.Grass},
		{world.Grass, 40, 38, world.Dirt},
		{world.Grass, 40, 33, world.Dirt},
		{world.Grass, 40, 32, world.Stone},
		{world.Grass, 40, 0, world.Stone},
		{world.Grass, 40, -Lift, world.Stone},
		{world.Dirt, 40, 39, world.Dirt},
		{world.Dirt, 40, 36, world.Dirt},
		{world.Brick, 40, 39, world.Brick},
		{world.Brick, 40, 38, world.Dirt},
		{world.Sand, 20, 19, world.Sand},
		{world.Sand, 20, 13, world.Sand},
		{world.Sand, 20, 12, world.Stone},
		{world.Sand, 20, 20, world.Water},
		{world.Sand, 20, WaterLevel - Lift - 1, world.Water},
		{world.Sand, 20, WaterLevel - Lift, world.Air},
		{world.Stone, 90, 89, world.Stone},
		{world.Stone, 90, 88, world.Stone},
	}
	for _, tc := range cases {
		// The heights are above the rock under the land.
		if got := blockAt(tc.top, Lift+tc.height, Lift+tc.y); got != tc.want {
			t.Errorf("blockAt(%v, height Lift+%d, y Lift+%d) = %v, want %v", tc.top, tc.height, tc.y, got, tc.want)
		}
	}
}

// Every column must match Ground and its kind: nothing where no land exists;
// elsewhere ground, then water up to the surface, then only air, trees or a
// hearth. Under caveTop the rock may hold caverns; the ways in down to them
// are left out.
func TestColumnsMatchTheLand(t *testing.T) {
	w := land()
	g := three.Grid()
	ways := wayColumns(three)
	tops := map[world.BlockID]int{}
	kinds := map[Kind]int{}
	eachColumn(2, func(x, z int) {
		if ways[[2]int{x, z}] {
			return
		}
		kind := three.KindAt(x, z)
		kinds[kind]++
		if underKeep(x, z) {
			return // the Keep's Crag (keep_test.go)
		}
		if kind == Beyond {
			for y := 0; y < world.WorldSizeY; y++ {
				// A tree at the edge may hang its leaves over the edge,
				// and the rock under the land fills the chunks it reaches.
				if b := w.At(x, y, z); b != world.Air && b != world.Leaves && (y >= Lift || b != world.Stone) {
					t.Fatalf("column (%d,%d) is beyond the land and holds %v at y=%d", x, z, b, y)
				}
			}
			return
		}
		h := groundOf(x, z)
		top := w.At(x, h-1, z)
		tops[top]++
		hex := three.HexAt(x, z)
		cx, cz := g.Centre(hex)
		hearth := three.placed(hex) && math.Hypot(float64(x)+0.5-cx, float64(z)+0.5-cz) < 4
		switch top {
		case world.Grass, world.Sand, world.Stone:
		case world.Dirt, world.Planks, world.Flagstone:
			if kind == Fog {
				t.Fatalf("column (%d,%d) is fogged land with a road or hearth: %v", x, z, top)
			}
			if h-1 <= WaterLevel {
				t.Fatalf("column (%d,%d): a road or hearth at height %d is not above the water", x, z, h)
			}
		default:
			t.Fatalf("column (%d,%d): surface block is %v", x, z, top)
		}
		bridge := top == world.Planks
		for y := 0; y < world.WorldSizeY; y++ {
			b := w.At(x, y, z)
			switch {
			case y == h-1:
			case y < h && bridge:
				// Under a deck: the pond and its bed.
				want := world.Air
				if y < WaterLevel {
					want = world.Water
				}
				if bed := Height(testSeed, x, z); y >= bed-1-soilDepth && y < bed {
					want = world.Sand
				} else if y < bed {
					want = world.Stone // the rock under the bed
				}
				if y < caveTop && isCavern(b) {
					want = b
				}
				if b != want {
					t.Fatalf("column (%d,%d): under the bridge at y=%d is %v, want %v", x, z, y, b, want)
				}
			case y < caveTop:
				if !isCavern(b) && b != world.Stone {
					t.Fatalf("column (%d,%d) height %d: rock at y=%d is %v", x, z, h, y, b)
				}
			case y < h:
				if !b.Opaque() || isTree(b) {
					t.Fatalf("column (%d,%d) height %d: ground block at y=%d is %v", x, z, h, y, b)
				}
			case y < WaterLevel:
				if b != world.Water {
					t.Fatalf("column (%d,%d) height %d: block at y=%d is %v, want water", x, z, h, y, b)
				}
			default:
				if b != world.Air && !isTree(b) && !(hearth && y == h && (b == world.Stone || b == world.Embers)) {
					t.Fatalf("column (%d,%d) height %d: block at y=%d is %v, want air or tree", x, z, h, y, b)
				}
			}
		}
	})
	for _, b := range []world.BlockID{world.Grass, world.Sand, world.Stone, world.Dirt, world.Planks, world.Flagstone} {
		if tops[b] == 0 {
			t.Errorf("no column has a %v surface", b)
		}
	}
	for _, k := range []Kind{Beyond, Heart, Plot, Fog} {
		if kinds[k] == 0 {
			t.Errorf("no column is of kind %v", k)
		}
	}
}

// A road joins the middles of every two neighbouring plots, and each plot
// next to the Heart to the Rim Road, and a path runs from the Rim Road to
// the heart's hearth: every hearth can be reached from every other on road
// blocks alone, never stepping more than one block up or down, and never
// under water.
func TestRoadsJoinEveryPlacedNeighbour(t *testing.T) {
	w := land()
	g := three.Grid()
	// Every column whose surface is road, deck or hearth floor.
	type col struct{ x, z int }
	road := map[col]int{}
	eachColumn(1, func(x, z int) {
		if k := three.KindAt(x, z); k != Heart && k != Plot {
			return
		}
		h := groundOf(x, z)
		fx, fz := float64(x)+0.5, float64(z)+0.5
		if w.At(x, h-1, z) == world.Flagstone && three.KindAt(x, z) == Heart {
			return // the Keep's own paving, not the land's
		}
		if b := w.At(x, h-1, z); isRoadTop[b] || b == world.Stone && three.onRim(g, g.At(fx, fz), fx, fz) {
			road[col{x, z}] = h
		}
	})
	// Flood from the Rim Road due south of the Heart's middle, where the
	// Keep's Causeway leaves it, by steps a player can take.
	cx, cz := g.Centre(hexgrid.Hex{})
	start := col{int(cx), int(cz + RimRoad)}
	if _, ok := road[start]; !ok {
		t.Fatal("the Rim Road south of the Heart's middle is not paved")
	}
	reached := map[col]bool{start: true}
	queue := []col{start}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [4]col{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := col{c.x + d.x, c.z + d.z}
			h, ok := road[n]
			if !ok || reached[n] || h-road[c] > 1 || road[c]-h > 1 {
				continue
			}
			reached[n] = true
			queue = append(queue, n)
		}
	}
	for n := 1; n <= three.Players; n++ {
		px, pz := g.Centre(hexgrid.Old.Place(n))
		if !reached[col{int(px), int(pz)}] {
			t.Errorf("no road reaches the middle of player %d's hexagon from the Rim Road", n)
		}
	}
	// Nearly all the road is on that one network: a road is not left in
	// pieces by steps too high to take.
	if len(reached) < len(road)*98/100 {
		t.Errorf("%d of %d road columns can be reached from the heart", len(reached), len(road))
	}
	// Roads are narrow: they take a small part of the land.
	placed := hexgrid.Old.HeartHexes() + three.Players
	area := float64(placed) * three.Grid().Acres() * 4046.86 * 4 // blocks in the placed hexagons
	if share := float64(len(road)) / area; share < 0.005 || share > 0.04 {
		t.Errorf("roads cover %.1f%% of the placed land", share*100)
	}
	// Inside the Rim Road, where the Keep's Chasm and Crag are, there is
	// no road: the Keep's Causeway leaves the Rim Road there.
	reach := roadHalfWidth + roadShoulder
	for c := range road {
		fx, fz := float64(c.x)+0.5-cx, float64(c.z)+0.5-cz
		if math.Hypot(fx, fz) < RimRoad-reach {
			t.Fatalf("a road at (%d, %d) is inside the Rim Road", c.x, c.z)
		}
	}
	// The Rim Road goes all the way round.
	for a := 0.0; a < 2*math.Pi; a += 0.05 {
		c := col{int(cx + RimRoad*math.Cos(a)), int(cz + RimRoad*math.Sin(a))}
		if !reached[c] {
			t.Errorf("the Rim Road at %.2f radians, (%d, %d), cannot be reached from the heart", a, c.x, c.z)
		}
	}
	// Neighbours placed later than each other are joined too: player 1 and
	// player 2 touch, so a road crosses their border.
	one, two := hexgrid.Old.Place(1), hexgrid.Old.Place(2)
	ax, az := g.Centre(one)
	bx, bz := g.Centre(two)
	mid := col{int((ax + bx) / 2), int((az + bz) / 2)}
	found := false
	for dx := -3; dx <= 3; dx++ {
		for dz := -3; dz <= 3; dz++ {
			found = found || reached[col{mid.x + dx, mid.z + dz}]
		}
	}
	if !found {
		t.Error("no road crosses the border between players 1 and 2")
	}
}

// A road is gentler than the ground it crosses, and the ground beside it is
// eased to meet it.
func TestRoadsAreGentleAndTheGroundMeetsThem(t *testing.T) {
	g := three.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	check := func(name string, along func(s float64) (x, z, ux, uz float64), from, to float64) {
		t.Helper()
		roadClimb, groundClimb, cliff, step := 0, 0, 0, 0
		last, lastGround := -1, -1
		for s := from; s < to; s++ {
			x, z, ux, uz := along(s)
			// The ground: the land's own, with the Heart's Rise.
			h, natural := groundOf(int(x), int(z)), int(three.eased(g, math.Floor(x)+0.5, math.Floor(z)+0.5))
			if last >= 0 {
				step = max(step, h-last, last-h)
				roadClimb += max(h-last, last-h)
				groundClimb += max(natural-lastGround, lastGround-natural)
			}
			last, lastGround = h, natural
			// Step off the road to each side, to just past its edge and on
			// across the shoulder: no step is a cliff.
			for _, side := range [2]float64{1, -1} {
				// Where the ground itself is steep, the shoulder may step
				// one block more than it, not more.
				prev, prevNatural := h, -1
				for d := roadHalfWidth + 0.5; d <= roadHalfWidth+maxShoulder+1; d++ {
					px, pz := x+uz*side*d, z-ux*side*d
					natural := Height(testSeed, int(px), int(pz))
					if natural < WaterLevel {
						break // a bridge has no shoulder
					}
					here := groundOf(int(px), int(pz))
					jump := max(here-prev, prev-here)
					if prevNatural >= 0 && jump > 2 && jump <= max(natural-prevNatural, prevNatural-natural)+1 {
						jump = 0
					}
					cliff = max(cliff, jump)
					prev, prevNatural = here, natural
				}
			}
		}
		// A road is never bumpier than the ground, and every step on it
		// can be walked without a jump. (A long climb stays a climb.)
		if roadClimb > groundClimb || step > 1 {
			t.Errorf("%s goes up and down %d blocks, and the ground under it %d, with steps of up to %d: the road is not gentler", name, roadClimb, groundClimb, step)
		}
		if cliff > 2 {
			t.Errorf("beside %s the ground steps %d blocks at once", name, cliff)
		}
	}
	for n := 1; n <= three.Players; n++ {
		// The road from the plot's hearth in to the Rim Road.
		ax, az := g.Centre(hexgrid.Old.Place(n))
		full := math.Hypot(hx-ax, hz-az)
		length := full - RimRoad
		ux, uz := (hx-ax)/full, (hz-az)/full
		check(fmt.Sprintf("the road from player %d", n), func(s float64) (float64, float64, float64, float64) {
			return ax + ux*s, az + uz*s, ux, uz
		}, hearthFlat+hearthEase, length-2*roadSmooth)
	}
	// The Rim Road, all the way round.
	check("the Rim Road", func(s float64) (float64, float64, float64, float64) {
		a := s / RimRoad
		// Along the ring, (ux, uz) is the way it runs.
		return hx + RimRoad*math.Cos(a), hz + RimRoad*math.Sin(a), -math.Sin(a), math.Cos(a)
	}, 0, 2*math.Pi*RimRoad)
}

// Placing a player changes the land only in their hexagon, in the fogged
// land that comes into being round it, and where new roads run.
func TestANewPlayerChangesOnlyTheirLandAndTheRoadsToIt(t *testing.T) {
	before, after := New(testSeed, 2), three
	old, w := two(), land()
	g := three.Grid()
	newcomer := hexgrid.Old.Place(3)
	changed, inOldLand := 0, 0
	eachColumn(1, func(x, z int) {
		same := true
		for y := 0; y < world.WorldSizeY && same; y++ {
			same = old.At(x, y, z) == w.At(x, y, z)
		}
		if same {
			return
		}
		changed++
		hex := after.HexAt(x, z)
		switch {
		case hex == newcomer, before.Kind(hex) == Beyond:
		case before.placed(hex):
			// Only a new road, with its shoulders, may change placed land,
			// and trees give way to it.
			inOldLand++
			cx, cz := g.Centre(hex)
			nx, nz := g.Centre(newcomer)
			reach := roadSway + roadHalfWidth + maxShoulder + 8
			switch {
			case hexgrid.Old.InHeart(hex):
				// The newcomer's straight road in to the Rim Road.
				cx, cz = g.Centre(hexgrid.Hex{})
				reach = roadHalfWidth + maxShoulder + 8
			case hexgrid.Old.Index(hex) != 2:
				t.Fatalf("column (%d,%d) changed in %v, which does not touch the new hexagon", x, z, hex)
			}
			// Within the road's reach of the straight line to the newcomer.
			ux, uz := (nx-cx)/math.Hypot(nx-cx, nz-cz), (nz-cz)/math.Hypot(nx-cx, nz-cz)
			off := math.Abs((float64(x)+0.5-cx)*uz - (float64(z)+0.5-cz)*ux)
			if off > reach {
				t.Fatalf("column (%d,%d) changed %v blocks from the line of the new road", x, z, off)
			}
		default:
			// Fogged land that stays fogged does not change, but for the
			// leaves of trees that stood across the border.
			for y := 0; y < world.WorldSizeY; y++ {
				a, b := old.At(x, y, z), w.At(x, y, z)
				if a != b && a != world.Leaves && b != world.Leaves {
					t.Fatalf("column (%d,%d) in fogged %v changed %v to %v at y=%d", x, z, hex, a, b, y)
				}
			}
		}
	})
	if changed == 0 || inOldLand == 0 {
		t.Fatalf("%d columns changed, %d of them in land placed before", changed, inOldLand)
	}
}

func TestHearths(t *testing.T) {
	w := land()
	g := three.Grid()
	// The heart's own hearth is under the Keep's Crag until part K2 moves
	// it to the Hearthyard (docs/keep.md).
	for n := 1; n <= three.Players; n++ {
		cx, cz := g.Centre(hexgrid.Old.Place(n))
		x, z := int(cx), int(cz)
		h := groundOf(x, z)
		if h-1 <= WaterLevel {
			t.Errorf("the hearth of hexagon %d is at height %d, not above the water", n, h)
		}
		if w.At(x, h-1, z) != world.Flagstone || w.At(x, h, z) != world.Embers || w.At(x+1, h, z) != world.Log || w.At(x, h+1, z) != world.Air {
			t.Errorf("hexagon %d has no hearth at its middle, burning (#400)", n)
		}
		if w.At(x+2, h, z) != world.Stone || w.At(x, h, z-2) != world.Stone {
			t.Errorf("the hearth of hexagon %d has no ring of stones", n)
		}
		// The ground round it is level.
		for _, d := range [][2]int{{6, 0}, {-6, 0}, {0, 6}, {0, -6}, {4, 4}} {
			if got := three.Ground(x+d[0], z+d[1]); got != h {
				t.Errorf("hexagon %d: the ground %v from the hearth is at %d, not %d", n, d, got, h)
			}
		}
	}
	// A fogged hexagon has none.
	fx, fz := g.Centre(hexgrid.Old.Place(4))
	x, z := int(fx), int(fz)
	if h := groundOf(x, z); w.At(x, h-1, z) == world.Flagstone || w.At(x, h, z) == world.Embers {
		t.Error("a fogged hexagon has a hearth")
	}
}

func TestTrees(t *testing.T) {
	w := land()
	trunks, leaves := 0, 0
	eachColumn(1, func(x, z int) {
		if three.KindAt(x, z) == Beyond {
			return
		}
		h := groundOf(x, z)
		if w.At(x, h-1, z) == world.Flagstone {
			return // the hearth's logs are not a tree
		}
		for y := h; y < world.WorldSizeY; y++ {
			switch w.At(x, y, z) {
			case world.Leaves:
				leaves++
			case world.Log:
				if y != h {
					continue
				}
				trunks++
				if below := w.At(x, h-1, z); below != world.Grass {
					t.Fatalf("trunk at (%d,%d) stands on %v, want grass", x, z, below)
				}
				if h <= WaterLevel {
					t.Fatalf("trunk at (%d,%d) starts under water", x, z)
				}
				// A trunk is one unbroken column, at least 8 blocks tall.
				for dy := 0; dy < 8; dy++ {
					if got := w.At(x, h+dy, z); got != world.Log {
						t.Fatalf("trunk at (%d,%d) has %v at height +%d", x, z, got, dy)
					}
				}
			}
		}
	})
	if trunks < 1000 {
		t.Errorf("%d trees on the land, want at least 1000", trunks)
	}
	if leaves < trunks*50 {
		t.Errorf("%d leaf blocks for %d trees: canopies are missing", leaves, trunks)
	}
}

// TestLeavesLeaveHeadroom checks that no canopy hangs low enough to stop a
// player walking under it, including where the ground rises under the tree
// and where a road passes.
func TestLeavesLeaveHeadroom(t *testing.T) {
	w := land()
	leaves := 0
	eachColumn(1, func(x, z int) {
		h := groundOf(x, z)
		for y := h; y < world.WorldSizeY; y++ {
			if w.At(x, y, z) != world.Leaves {
				continue
			}
			leaves++
			if y < h+LeafClearance {
				t.Fatalf("leaves at (%d,%d,%d) are %d blocks above the ground, want at least %d", x, y, z, y-h, LeafClearance)
			}
		}
	})
	if leaves == 0 {
		t.Fatal("the land has no leaves, so the test checked nothing")
	}
}

// Top, which a picture of the land is drawn from, says what the generated
// world has: the surface block at the top of the ground, and a trunk on
// each column it says grows a tree.
func TestTopIsTheGeneratedSurface(t *testing.T) {
	w, g := land(), three.Grid()
	cx, cz := g.Centre(hexgrid.Hex{})
	trees := 0
	for x := int(cx) - 500; x < int(cx)+500; x++ {
		for _, z := range []int{int(cz) - 40, int(cz), int(cz) + 90} {
			if three.KindAt(x, z) == Beyond || underKeep(x, z) {
				continue // nothing there, or the Keep (keep_test.go)
			}
			h, top, tree := three.Top(g, x, z)
			if got := w.At(x, h-1, z); got != top {
				t.Fatalf("at %d,%d: Top says %v at %d, the world has %v", x, z, top, h-1, got)
			}
			if tree {
				trees++
				if w.At(x, h, z) != world.Log {
					t.Fatalf("at %d,%d: Top says a tree, the world has %v", x, z, w.At(x, h, z))
				}
			}
		}
	}
	if trees == 0 {
		t.Log("no tree on the lines looked at")
	}
}

// Under the land is rock: every chunk under Lift in a column of chunks the
// land reaches into is Stone, stored as Stone alone, so the deep rock
// costs next to no memory, and nothing else is there (#368); but under
// the Keep's Crag, where its own caverns are (package keep).
func TestTheRockUnderTheLand(t *testing.T) {
	if Lift%world.ChunkSize != 0 || RockChunks < 1 {
		t.Fatalf("Lift (%d) is not a whole number of chunks", Lift)
	}
	w := land()
	reached := map[[2]int]bool{}
	eachColumn(1, func(x, z int) {
		if three.KindAt(x, z) != Beyond {
			reached[[2]int{x / world.ChunkSize, z / world.ChunkSize}] = true
		}
	})
	whole, carved := 0, 0
	for cx := range world.WorldChunksX {
		for cz := range world.WorldChunksZ {
			for cy := range RockChunks {
				c := w.Chunk(cx, cy, cz)
				n := world.ChunkSize
				if reached[[2]int{cx, cz}] && c != nil && underCrag(cx*n+n/2, cz*n+n/2) {
					continue
				}
				if !reached[[2]int{cx, cz}] {
					if c != nil {
						t.Fatalf("chunk (%d, %d, %d) holds rock where no land is", cx, cy, cz)
					}
					continue
				}
				if c == nil {
					t.Fatalf("chunk (%d, %d, %d) under the land holds nothing", cx, cy, cz)
				}
				if b, one := c.Uniform(); one {
					if b != world.Stone {
						t.Fatalf("chunk (%d, %d, %d) under the land is %v alone", cx, cy, cz, b)
					}
					whole++
					continue
				}
				carved++
				// The caverns carve the rock, and put water and ember ore
				// in it; nothing else.
				for i := range world.ChunkSize * world.ChunkSize * world.ChunkSize {
					n := world.ChunkSize
					if b := c.At(i%n, i/(n*n), i/n%n); b != world.Stone && !isCavern(b) {
						t.Fatalf("chunk (%d, %d, %d) under the land holds %v", cx, cy, cz, b)
					}
				}
			}
		}
	}
	if len(reached) == 0 {
		t.Fatal("no land")
	}
	// Most of the rock is whole, stored as Stone alone (#368's memory).
	if carved == 0 || carved*5 > whole {
		t.Fatalf("%d chunks of the rock are carved and %d whole: want some, and at most one in six", carved, whole)
	}
}
