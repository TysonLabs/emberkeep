package worldgen

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// underKeep reports whether a column is under the Keep of the tests' land,
// where the land's own shape gives way to the Keep's: on its Crag, in its
// Chasm, or under the Causeway's end on the land.
func underKeep(x, z int) bool {
	s := three.keepSite()
	p := keep.MustShipped()
	r := p.Crag.Radius + 1
	if p.Chasm != nil {
		r = p.Chasm.Outer + 1
	}
	dx, dz := x-s.X, z-s.Z
	return dx*dx+dz*dz < r*r || dx >= -8 && dx < 8 && dz >= 0 && dz < int(RimRoad)
}

// underCrag reports whether a column is under the Keep's Crag, where the
// rock under the land holds the Keep's own caverns (part K7, package
// keep): the land's caverns stay out of the Heart.
func underCrag(x, z int) bool {
	s := three.keepSite()
	r := keep.MustShipped().Crag.Radius
	dx, dz := x-s.X, z-s.Z
	return dx*dx+dz*dz < r*r
}

// Package keep knows the lowest the land at the heart's middle can be, so
// a plan is checked against the top of the world without the layout. It
// is the layout's.
func TestTheKeepKnowsTheLowestLand(t *testing.T) {
	if keep.LowestGround != dry {
		t.Errorf("keep.LowestGround %d, the layout's dry %d", keep.LowestGround, dry)
	}
}

// Every column of the Keep's stone is in the Heart, by the land's own test
// of the Heart (KindAt), with one player or all; and the Crag stands
// inside the Rim Road, which goes all the way round it
// (TestRoadsJoinEveryPlacedNeighbour).
func TestTheKeepFitsTheHeart(t *testing.T) {
	for _, l := range []Land{New(testSeed, 1), New(testSeed, MaxPlayers)} {
		if n := l.KeepOutside(); n != 0 {
			t.Errorf("with %d players, %d columns of the Keep's stone are outside the Heart", l.Players, n)
		}
	}
	if r := keep.MustShipped().Crag.Radius; float64(r) >= RimRoad-roadHalfWidth-maxShoulder {
		t.Errorf("the Crag's radius %d reaches the Rim Road at %g", r, RimRoad)
	}
}

// The Keep stands in the Heart as the land is made: the Crag, the curtain
// with its gate, the corner towers, the Spire and the Great Hall, at the
// same heights in every world.
func TestTheKeepStandsInTheHeart(t *testing.T) {
	w := land()
	p := keep.MustShipped()
	s := three.keepSite()
	base := p.Base()
	at := func(x, y, z int) world.BlockID { return w.At(s.X+x, base+y, s.Z+z) }
	if base != keep.LowestGround+p.Crag.Height {
		t.Errorf("the Crag's top is at %d, want %d", base, keep.LowestGround+p.Crag.Height)
	}
	// The Crag: grass on its top, its rock under.
	if at(0, -1, 0) != world.Grass || at(-100, -1, 100) != world.Grass || at(-100, -10, 100) != world.CragRock {
		t.Error("no Crag under the Keep")
	}
	built := func(b world.BlockID) bool { return b != world.Air && b.Solid() }
	// The Spire's ring up to block 510, the Great Hall's west wall, and
	// the open floor of the hall, on the citadel 64 over the Crag: the
	// aisle's cloth down the middle (K6), flagstone beside it.
	if !built(at(4, 202, -112)) || !built(at(-49, 104, -30)) || at(0, 65, -30) != world.Air ||
		at(0, 63, -30) != world.Banner || at(10, 63, -30) != world.Flagstone {
		t.Error("the Spire or the Great Hall is not there")
	}
	// The curtain's wall on the south side, the gate open in it, and the
	// east corner tower.
	if !built(at(60, 45, 200)) || at(0, 1, 200) != world.Air || !built(at(0, 40, 200)) || !built(at(231-19, 90, 0)) {
		t.Error("the curtain, its gate or the east tower is not there")
	}
	// Nothing over the Heartfire's block.
	for x := -30; x < 30; x++ {
		for z := -90 - 30; z < -90+30; z++ {
			if w.At(s.X+x, keep.Heartfire, s.Z+z) != world.Air {
				t.Fatalf("stone in the Heartfire's block at %d, %d", x, z)
			}
		}
	}
	if rev := three.KeepRev(); !strings.HasPrefix(rev, p.Rev()+"/heart-") || rev != New(testSeed+1, 9).KeepRev() {
		t.Errorf("KeepRev %q is not the plan's and the same for every land with the same Heart", rev)
	}
}

// Nobody may build, break or chip the Keep: the heart is nobody's.
func TestNobodyMayEditTheKeep(t *testing.T) {
	full := New(testSeed, MaxPlayers)
	s := full.keepSite()
	base := keep.MustShipped().Base()
	for _, c := range [][3]int{{-49, 104, -30}, {4, 202, -112}, {0, -1, 0}, {0, 1, 0}, {140, -1, 0}, {28, -40, 288}, {0, -89, 280}} {
		for player := 1; player <= MaxPlayers+1; player++ {
			if full.MayEdit(player, s.X+c[0], base+c[1], s.Z+c[2]) {
				t.Fatalf("player %d may edit the Keep at %v", player, c)
			}
		}
	}
}

// Restamp makes the heart again as the land makes it now: a world saved
// with another Keep, or none, gets this one. What players built outside the
// heart stays.
func TestRestampMakesTheHeartAgain(t *testing.T) {
	l := New(testSeed, 2)
	w := l.Generate()
	s := l.keepSite()
	base := keep.MustShipped().Base()
	// An older Keep: a hole in the Great Hall's wall, a block that is not
	// the Keep's, and a chipped one.
	for y := base; y < base+20; y++ {
		w.Set(s.X-79, y, s.Z-20, world.Air)
	}
	w.Set(s.X, base+5, s.Z, world.Brick)
	if w.Carve(s.X-30, base-1, s.Z+60, func(sx, sy, sz int) bool { return sy > 3 }) == 0 {
		t.Fatal("the test could not chip the Crag")
	}
	// A player's tower on their own land.
	px, pz := l.Grid().Centre(hexgrid.Old.Place(1))
	tx, tz := int(px)+20, int(pz)
	ty := l.Ground(tx, tz)
	for y := ty; y < ty+6; y++ {
		w.Set(tx, y, tz, world.Brick)
	}
	x0, z0, x1, z1 := l.Restamp(w)
	if x0 > s.X-300 || x1 < s.X+300 || z0 > s.Z-300 || z1 < s.Z+300 {
		t.Errorf("Restamp gave the box %d,%d to %d,%d, not the Heart's", x0, z0, x1, z1)
	}
	fresh := l.Generate()
	for y := ty; y < ty+6; y++ {
		fresh.Set(tx, y, tz, world.Brick)
	}
	if !w.Same(fresh) {
		t.Error("after Restamp the world is not the land's with the player's tower")
	}
}

// The Spire's top can be seen over the curtain from where player 1 starts,
// due south of the Keep and facing its gate (docs/keep.md "Built so far"):
// lines from the keeper's eye to the top of the Spire's middle reach the
// Spire before any other block.
func TestTheSpireIsSeenFromPlayerOnesStart(t *testing.T) {
	l := New(testSeed, 1)
	w := l.Generate()
	p, s := keep.MustShipped(), l.keepSite()
	var spire keep.Tower
	for _, tw := range p.Towers {
		if tw.Name == "spire" {
			spire = tw
		}
	}
	g := l.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	x, z := g.Centre(hexgrid.Old.Place(1))
	d := math.Hypot(hx-x, hz-z)
	x, z = x+(hx-x)/d*9, z+(hz-z)/d*9 // where the server starts player 1
	eye := [3]float64{x, float64(l.Ground(int(x), int(z))) + physics.EyeHeight, z}
	ax, az := float64(s.X+spire.At[0]), float64(s.Z+spire.At[1])
	seen := 0
	for y := p.Base() + p.Top() - 1; y > p.Base(); y-- {
		dir := [3]float64{ax - eye[0], float64(y) + 0.5 - eye[1], az - eye[2]}
		n := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
		for i := range dir {
			dir[i] /= n
		}
		hit, _, ok := view.Pick(w, eye, dir, n+1)
		if !ok || math.Hypot(float64(hit[0])+0.5-ax, float64(hit[2])+0.5-az) > float64(spire.Radius)+1 {
			break
		}
		seen++
	}
	if seen < 6 {
		t.Errorf("from player 1's start %d blocks of the Spire's top are seen, want at least 6 (3 m)", seen)
	}
	t.Logf("from player 1's start, %.0f blocks away, the top %d blocks of the Spire are seen", math.Hypot(ax-x, az-z), seen)
}

// walkable finds whether a keeper can walk from start to a place goal
// accepts, in the box of blocks lo to hi (not included), with the steps a
// keeper takes: up one block without a jump, down any height, a keeper 3
// blocks tall standing on a solid block.
func walkable(w *world.World, start [3]int, goal func(x, y, z int) bool, lo, hi [3]int) bool {
	sx, sy, sz := hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2]
	seen := make([]bool, sx*sy*sz)
	index := func(x, y, z int) int { return ((y-lo[1])*sz+(z-lo[2]))*sx + x - lo[0] }
	inBox := func(x, y, z int) bool {
		return x >= lo[0] && x < hi[0] && y >= lo[1] && y < hi[1] && z >= lo[2] && z < hi[2]
	}
	free := func(x, y, z int) bool { return !w.At(x, y, z).Solid() }
	stands := func(x, y, z int) bool {
		return w.At(x, y-1, z).Solid() && free(x, y, z) && free(x, y+1, z) && free(x, y+2, z)
	}
	if !stands(start[0], start[1], start[2]) {
		return false
	}
	queue := [][3]int{start}
	seen[index(start[0], start[1], start[2])] = true
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if goal(c[0], c[1], c[2]) {
			return true
		}
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, z := c[0]+d[0], c[2]+d[1]
			for y := c[1] + 1; y >= c[1]-6; y-- {
				if !inBox(x, y, z) || !stands(x, y, z) {
					continue
				}
				// Up a step needs room over the head; down, room to step
				// off before falling.
				if y > c[1] && !free(c[0], c[1]+3, c[2]) || y < c[1] && !(free(x, c[1], z) && free(x, c[1]+1, z) && free(x, c[1]+2, z)) {
					continue
				}
				if i := index(x, y, z); !seen[i] {
					seen[i] = true
					queue = append(queue, [3]int{x, y, z})
				}
				break
			}
		}
	}
	return false
}

// standOn gives the first place a keeper stands at the column, from the
// top of the world down.
func standOn(w *world.World, x, z int) [3]int {
	for y := world.WorldSizeY - 3; y > 0; y-- {
		if w.At(x, y-1, z).Solid() {
			return [3]int{x, y, z}
		}
	}
	return [3]int{x, 0, z}
}

// A keeper walks from the Rim Road, due south of the Keep, over the
// Causeway's bridge between the guardians, up the switchbacks of the cliff
// through the three gatehouses, east or west, to the great gate; and from
// the gate up the stairs of the three rings to the Great Hall's door
// (docs/keep.md "The approach"). Every step is one block up at most.
func TestAKeeperWalksFromTheRimRoadToTheGreatHall(t *testing.T) {
	w := land()
	p := keep.MustShipped()
	s := three.keepSite()
	base := p.Base()
	start := standOn(w, s.X, s.Z+int(RimRoad))
	atGate := func(x, y, z int) bool { return y == base && z-s.Z >= 196 && z-s.Z < 204 && x-s.X >= -8 && x-s.X < 8 }
	lo, hi := [3]int{s.X - 140, base - 150, s.Z + 190}, [3]int{s.X + 140, base + 10, s.Z + 330}
	if !walkable(w, start, atGate, lo, hi) {
		t.Fatalf("a keeper cannot walk from the Rim Road at %v to the great gate", start)
	}
	gate := [3]int{s.X, base, s.Z + 198}
	hall := func(x, y, z int) bool { return y == base+64 && z-s.Z < -12 && z-s.Z > -30 && x-s.X >= -8 && x-s.X < 8 }
	if !walkable(w, gate, hall, [3]int{s.X - 60, base - 2, s.Z - 40}, [3]int{s.X + 60, base + 70, s.Z + 205}) {
		t.Fatal("a keeper cannot walk from the great gate up the three rings to the Great Hall")
	}
}

// A keeper walks into the caverns (docs/keep.md "The caverns"): from the
// Chasm's floor through the north-east tunnel onto the Underlake's shore,
// round the shore and over the causeway to the Ember Root's island; and
// from the tunnel round the shore into the east well and up its stair to
// the Hearthyard. Every step is one block up at most.
func TestAKeeperWalksIntoTheCaverns(t *testing.T) {
	w := land()
	p := keep.MustShipped()
	s := three.keepSite()
	base, c := p.Base(), p.Caverns
	floor := base + c.Layers[1].Y[0]
	tunnel := c.Tunnels[0]
	start := [3]int{s.X + tunnel.From[0], floor, s.Z + tunnel.From[1]}
	if tunnel.From[0] <= 0 || tunnel.From[1] >= 0 {
		t.Fatalf("the first tunnel starts at %v, not to the north-east", tunnel.From)
	}
	root := c.Root
	onIsland := func(x, y, z int) bool {
		dx, dz := x-s.X-root.At[0], z-s.Z-root.At[1]
		return y == floor && dx*dx+dz*dz < (root.Radius+8)*(root.Radius+8)
	}
	if !walkable(w, start, onIsland, [3]int{s.X - 240, floor - 2, s.Z - 240}, [3]int{s.X + 240, floor + 24, s.Z + 240}) {
		t.Fatalf("a keeper cannot walk from the Chasm at %v to the Ember Root's island", start)
	}
	well := c.Wells[0]
	if well.At[0] <= 0 {
		t.Fatalf("the first well is at %v, not to the east", well.At)
	}
	inYard := func(x, y, z int) bool {
		d := max(math.Abs(float64(x-s.X-well.At[0])), math.Abs(float64(z-s.Z-well.At[1])))
		return y == base && d > float64(well.Size/2+1) && d < float64(well.Size)
	}
	if !walkable(w, start, inYard, [3]int{s.X - 240, floor - 2, s.Z - 240}, [3]int{s.X + 240, base + 6, s.Z + 240}) {
		t.Fatalf("a keeper cannot walk from the Chasm at %v up the east well to the Hearthyard", start)
	}
}

// keepSeen looks from an eye at the Keep, over a fan of lines across it
// and up it, from level to 75° up: whether the land of the Heart (or a
// tree) is in the way of a line to the Keep, and the highest block of the
// Keep seen, over the Crag's top.
func keepSeen(w *world.World, l Land, eye [3]float64) (hidden bool, highest int) {
	p, s := keep.MustShipped(), l.keepSite()
	cx, cz := float64(s.X)+0.5, float64(s.Z)+0.5
	reach := float64(p.Chasm.Outer)
	toward := math.Atan2(cz-eye[2], cx-eye[0])
	far := math.Hypot(cx-eye[0], cz-eye[2])
	spread := math.Asin(float64(p.Crag.Radius) / far)
	highest = math.MinInt
	for a := -spread; a <= spread; a += spread / 20 {
		for up := 0.0; up < 75; up += 0.5 {
			r := up * math.Pi / 180
			dir := [3]float64{math.Cos(toward+a) * math.Cos(r), math.Sin(r), math.Sin(toward+a) * math.Cos(r)}
			hit, _, ok := view.Pick(w, eye, dir, 2*far)
			if !ok {
				continue
			}
			if math.Hypot(float64(hit[0])+0.5-cx, float64(hit[2])+0.5-cz) > reach {
				hidden = hidden || hit[1] >= p.Base()-p.Crag.Height/2
				continue
			}
			highest = max(highest, hit[1]-p.Base())
		}
	}
	return hidden, highest
}

// Every road in from a plot climbs the Rise and comes out of the trees on
// its crest, and there the whole Keep appears at once: nothing of the land
// hides it from the Crag's top up, and its towers stand high over the
// Crag (docs/keep.md "The Rise and the reveal").
func TestTheKeepAppearsFromEveryRoadsCrest(t *testing.T) {
	l := New(testSeed, MaxPlayers)
	w := l.Generate()
	g := l.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	least := math.MaxInt
	for n := 1; n <= MaxPlayers; n++ {
		px, pz := g.Centre(hexgrid.Old.Place(n))
		d := math.Hypot(px-hx, pz-hz)
		x, z := hx+(px-hx)/d*riseCrest, hz+(pz-hz)/d*riseCrest
		eye := [3]float64{x, float64(l.Ground(int(x), int(z))) + physics.EyeHeight, z}
		hidden, highest := keepSeen(w, l, eye)
		if hidden {
			t.Errorf("from the crest of player %d's road the land hides the Keep", n)
		}
		least = min(least, highest)
		if highest < 100 {
			t.Errorf("from the crest of player %d's road the Keep is seen up to %d blocks over the Crag, want at least 100 (50 m)", n, highest)
		}
	}
	t.Logf("from every road's crest the Keep is seen up to at least %d blocks over the Crag", least)
}

// The Heartwood: no tree in the Heart inside the Rise's crest, and thick
// woods outside it.
func TestTheHeartwoodStopsBeforeTheCrest(t *testing.T) {
	w, g := land(), three.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	inside, wood, woodArea := 0, 0, 0
	eachColumn(1, func(x, z int) {
		if three.KindAt(x, z) != Heart {
			return
		}
		d := math.Hypot(float64(x)+0.5-hx, float64(z)+0.5-hz)
		trunk := w.At(x, three.Ground(x, z), z) == world.Log
		switch {
		case d < riseCrest+treesBack && d > float64(keep.MustShipped().Chasm.Outer):
			if trunk {
				inside++
			}
		case d >= riseCrest+treesBack:
			woodArea++
			if trunk {
				wood++
			}
		}
	})
	if inside > 0 {
		t.Errorf("%d trees grow inside the Rise's crest", inside)
	}
	if share := float64(wood) / float64(woodArea); share < treeChance*heartwood*0.7 {
		t.Errorf("the Heartwood has a tree on %.4f of its columns, want about %.4f", share, treeChance*heartwood)
	}
}

// Each dungeon arch's passage is open from its floor to a keeper's head
// over its middle, up to the iron doors at its end, so a keeper walks in
// from the Hearthyard, and has a floor under it (#429).
func TestTheDungeonArchesAreWalkedInto(t *testing.T) {
	w := land()
	arches := three.KeepArches()
	if len(arches) == 0 {
		t.Fatal("the Keep has no arches")
	}
	for _, a := range arches {
		x := (a.X0 + a.X1) / 2
		for z := a.Z0; z < a.Z1; z++ {
			if !w.At(x, a.Y0-1, z).Solid() {
				t.Errorf("arch %q: no floor at z %d", a.Name, z)
			}
			for y := a.Y0; y < a.Y0+4; y++ {
				if b := w.At(x, y, z); b.Solid() && z > a.Z0 && z < a.Z1-1 {
					t.Errorf("arch %q: %v at %d, %d, %d in the passage", a.Name, b, x, y, z)
				}
			}
		}
	}
}

// keepScree is how high the scree at the Crag's foot may rise.
const keepScree = 24

// The Heart's hearth burns in the Hearthyard; the Chasm goes down to its
// floor round the Crag.
func TestTheHearthyardAndTheChasm(t *testing.T) {
	w := land()
	p := keep.MustShipped()
	s := three.keepSite()
	x, y, z, ok := three.KeepHearth()
	if !ok || w.At(x, y, z) != world.Embers || y != p.Base() || z-s.Z != 172 {
		t.Errorf("the Heart's hearth: %v at %d, %d, %d", w.At(x, y, z), x-s.X, y, z-s.Z)
	}
	floor := p.Base() + p.Chasm.Floor
	for _, c := range [][2]int{{286, 0}, {-286, 0}, {0, -286}, {200, -190}} {
		cx, cz := s.X+c[0], s.Z+c[1]
		// Open over the scree and the pools at its floor (K3), and floored.
		if w.At(cx, floor+keepScree, cz) != world.Air || w.At(cx, floor+40, cz) != world.Air || !w.At(cx, floor-1, cz).Solid() {
			t.Errorf("the Chasm at %v is not open down to %d over its floor at %d", c, floor+keepScree, floor)
		}
	}
}

// The world map asks Hearths for every fire it draws. The Heart's entry is
// the plan's Hearthyard fire, not its old place at the Heart's middle.
func TestHearthsListsTheKeepHearth(t *testing.T) {
	x, _, z, ok := three.KeepHearth()
	got := three.Hearths()
	if !ok || len(got) == 0 || got[0] != [2]float64{float64(x) + 0.5, float64(z) + 0.5} {
		t.Fatalf("Hearths = %v, KeepHearth = (%d, %d, %v)", got, x, z, ok)
	}
	hx, hz := three.Grid().Centre(hexgrid.Hex{})
	if got[0] == [2]float64{hx, hz} {
		t.Fatal("the Keep's hearth is still reported at the Heart's middle")
	}
}

// The shader measures its Chasm ring in world coordinates. The Keep's
// middle is the corner shared by its four middle columns, not the centre of
// any one of them, so the mist must use the Site's integer middle exactly.
func TestKeepMistIsCentredOnTheKeep(t *testing.T) {
	x, z, _, _, _, _, ok := three.KeepMist()
	s := three.keepSite()
	if !ok || x != float32(s.X) || z != float32(s.Z) {
		t.Fatalf("KeepMist middle = (%v, %v, %v), Keep Site = (%d, %d)", x, z, ok, s.X, s.Z)
	}
}

// The Heartfire is seen from every plot (docs/keep.md "The far view",
// K4): from where each of 18 players starts, or a few steps aside when a
// tree stands in front, the line from the keeper's
// eye to the Heartfire's light meets no block. Its flame, drawn from block
// keep.Heartfire up as tall as its size, stands behind the Keep's own
// towers from about half the plots; the column of light the game draws
// over it by night is seen from them all, within heartfireSeen blocks over
// the flame's foot (the glow in the air over the flame is drawn over what
// hides it).
func TestTheHeartfireIsSeenFromEveryPlot(t *testing.T) {
	l := New(testSeed, MaxPlayers)
	w := l.Generate()
	fx, fy, fz, ok := l.KeepHeartfire()
	if !ok {
		t.Fatal("the Keep has no Heartfire")
	}
	g := l.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	flames := 0
	for i := 1; i <= MaxPlayers; i++ {
		x, z := g.Centre(hexgrid.Old.Place(i))
		d := math.Hypot(hx-x, hz-z)
		x, z = x+(hx-x)/d*9, z+(hz-z)/d*9 // where the server starts player i
		seen := -1.0
		// From the start, or a few steps aside when a tree stands in
		// front of it.
		for _, aside := range []float64{0, 4, -4, 8, -8} {
			if seen >= 0 {
				break
			}
			ex, ez := x-(hz-z)/d*aside, z+(hx-x)/d*aside
			eye := [3]float64{ex, float64(l.Ground(int(ex), int(ez))) + physics.EyeHeight, ez}
			for up := heartfireFlame / 2.0; up <= heartfireSeen; up += 4 {
				to := [3]float64{fx, fy + up, fz}
				dir := [3]float64{to[0] - eye[0], to[1] - eye[1], to[2] - eye[2]}
				n := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
				for a := range dir {
					dir[a] /= n
				}
				if _, _, hit := view.Pick(w, eye, dir, n); !hit {
					seen = up
					break
				}
			}
		}
		switch {
		case seen < 0:
			t.Errorf("from player %d's start, %.0f blocks away, the Heartfire's light is hidden up to %d blocks over it", i, math.Hypot(fx-x, fz-z), heartfireSeen)
		case seen <= heartfireFlame:
			flames++
		default:
			t.Logf("from player %d's start, %.0f blocks away, the flame is hidden and its light seen from %.0f blocks over it", i, math.Hypot(fx-x, fz-z), seen)
		}
	}
	t.Logf("the flame itself is seen from %d of %d starts", flames, MaxPlayers)
}

// heartfireFlame is how tall the Heartfire's flame is drawn, in blocks (the
// game's farBeacon size, docs/keep.md "The Heartfire").
const heartfireFlame = 28

// heartfireSeen is how far over the flame's foot, in blocks, the
// Heartfire's light must be seen from every start.
const heartfireSeen = 160

// Every secret of the Keep (K8) is found on foot: a keeper walks from the
// Hearthyard to the front of every hidden room's door, to every lever and
// to every key's rest; with the doors open, into every room. Every secret
// is in the Heart, where nobody but the server changes a block.
func TestEverySecretIsWalkedTo(t *testing.T) {
	w := land()
	p := keep.MustShipped()
	sec := three.KeepSecrets()
	if len(sec.Rooms) == 0 || len(sec.Levers) == 0 || len(sec.Rests) == 0 {
		t.Fatalf("the Keep has %d rooms, %d levers and %d key rests", len(sec.Rooms), len(sec.Levers), len(sec.Rests))
	}
	s := three.keepSite()
	base, r := p.Base(), p.Crag.Radius
	lo, hi := [3]int{s.X - r, base - 2, s.Z - r}, [3]int{s.X + r, base + 72, s.Z + r}
	lx, lz, ok := three.KeepLanding()
	if !ok {
		t.Fatal("the Keep has no landing")
	}
	start := standOn(w, int(lx), int(lz))
	near := func(at [3]int, by int) func(x, y, z int) bool {
		return func(x, y, z int) bool {
			return y == at[1] && x-at[0] <= by && at[0]-x <= by && z-at[2] <= by && at[2]-z <= by
		}
	}
	heart := func(what string, x, z int) {
		if three.KindAt(x, z) != Heart {
			t.Errorf("%s at %d, %d is not in the Heart", what, x, z)
		}
	}
	for _, room := range sec.Rooms {
		if !walkable(w, start, near(room.Front, 0), lo, hi) {
			t.Errorf("room %q: no way from the Hearthyard to its door at %v", room.ID, room.Front)
		}
		for _, c := range [][2]int{{room.X0, room.Z0}, {room.X1 - 1, room.Z1 - 1}, {room.Front[0], room.Front[2]}} {
			heart("room "+room.ID, c[0], c[1])
		}
		for _, c := range room.Door {
			if got := w.At(c.X, c.Y, c.Z); got != c.Block {
				t.Errorf("room %q: its closed door has %v at %d, %d, %d, want %v", room.ID, got, c.X, c.Y, c.Z, c.Block)
			}
		}
		// With its door open, a keeper walks in.
		for _, c := range room.Door {
			w.Set(c.X, c.Y, c.Z, world.Air)
		}
		in := func(x, y, z int) bool {
			return x >= room.X0 && x < room.X1 && z >= room.Z0 && z < room.Z1 && y == room.Y0
		}
		if !walkable(w, room.Front, in, lo, hi) {
			t.Errorf("room %q: with its door open, no way in from %v", room.ID, room.Front)
		}
		for _, c := range room.Door {
			w.Set(c.X, c.Y, c.Z, c.Block)
		}
	}
	for _, l := range sec.Levers {
		if got := w.At(l.At[0], l.At[1], l.At[2]); got != world.Lever {
			t.Errorf("lever %q: %v at its cell", l.ID, got)
		}
		if !walkable(w, start, near(l.At, 2), lo, hi) {
			t.Errorf("lever %q: no way from the Hearthyard to it at %v", l.ID, l.At)
		}
		heart("lever "+l.ID, l.At[0], l.At[2])
	}
	for _, k := range sec.Rests {
		if got := w.At(k.At[0], k.At[1], k.At[2]); got != world.GoldKey {
			t.Errorf("key %q: %v on its rest", k.Key, got)
		}
		floor := [3]int{k.At[0], k.At[1] - 1, k.At[2]}
		if !walkable(w, start, near(floor, 2), lo, hi) {
			t.Errorf("key %q: no way from the Hearthyard to its rest at %v", k.Key, k.At)
		}
		heart("key "+k.Key, k.At[0], k.At[2])
	}
}
