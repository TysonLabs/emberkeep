package dress

import (
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// roadsLand is a whole generated world with the shipped Keep, the roads'
// recipes alone and the game's pieces: made once for each seed and number
// of players.
type roadsLand struct {
	land    worldgen.Land
	w       *world.World
	in      detail.Inputs
	places  []*roads
	x, y, z int
}

var roadsLands = struct {
	sync.Mutex
	made map[[2]int]*roadsLand
}{made: map[[2]int]*roadsLand{}}

func roadsWorld(t testing.TB, seed, players int) *roadsLand {
	t.Helper()
	if testing.Short() {
		t.Skip("generates a whole world")
	}
	roadsLands.Lock()
	defer roadsLands.Unlock()
	k := [2]int{seed, players}
	if l := roadsLands.made[k]; l != nil {
		return l
	}
	l := &roadsLand{land: worldgen.New(uint32(seed), players)}
	l.w = l.land.Generate()
	l.x, l.y, l.z = l.land.KeepOrigin()
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	places := roadsMake(detail.Site{Plan: keep.MustShipped(), X: l.x, Y: l.y, Z: l.z})
	for _, p := range places {
		l.places = append(l.places, p.(*roads))
	}
	l.in = detail.Inputs{Set: detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Flagstone: roadsFlag{}}, places...), Pieces: lib}
	roadsLands.made[k] = l
	return l
}

// top gives the highest block of a column that is ground, under trees and
// over nothing: the land's own.
func (l *roadsLand) top(px, pz int) (y int, b world.BlockID) {
	y = l.land.Ground(l.x+px, l.z+pz) - 1
	return y, l.w.At(l.x+px, y, l.z+pz)
}

// cell gives the cell that holds the road at a column of the plan.
func (l *roadsLand) cell(px, pz int) detail.Cell {
	y, _ := l.top(px, pz)
	return detail.CellOf(l.x+px, y, l.z+pz)
}

// samples are cells of every kind of road.
func (l *roadsLand) samples() map[string]detail.Cell {
	line := func(n int, r float64) detail.Cell {
		w := l.places[0].way
		for i := range w.lines {
			if a := &w.lines[i]; a.n == n {
				x, z := a.at(a.length + worldgen.RimRoad - r)
				return l.cell(int(math.Floor(x)), int(math.Floor(z)))
			}
		}
		panic("no such lane")
	}
	deck := roadsRingColumn(186, true)
	rim := roadsRingColumn(62, true)
	return map[string]detail.Cell{
		"rim":           l.cell(rim[0], rim[1]),
		"the Rose":      l.cell(0, 321),
		"a lane":        line(1, 390),
		"a slant lane":  line(3, 390),
		"a lane's foot": line(2, 330),
		"a deck":        l.cell(deck[0], deck[1]),
		"the Causeway":  detail.CellOf(l.x, l.causeway(290), l.z+290),
		"a ledge":       detail.CellOf(l.x+60, l.y-72, l.z+247),
		"a sky bridge":  detail.CellOf(l.x+185, l.y+81, l.z-27),
	}
}

// causeway gives the height of the Causeway's deck at plan z.
func (l *roadsLand) causeway(pz int) int {
	for y := l.y - 60; y > worldgen.Lift; y-- {
		if l.w.At(l.x, y, l.z+pz) == world.Flagstone {
			return y
		}
	}
	return -1
}

// Every block the land lays as road is dressed as road, and nothing else
// is: this holds the geometry the recipe copies to worldgen's and keep's.
func TestTheRoadsAreWhereTheLandLaysThem(t *testing.T) {
	for _, k := range [][2]int{{1, 18}, {2, 5}, {7, 1}} {
		l := roadsWorld(t, k[0], k[1])
		claims := func(x, y, z int) bool { return len(l.in.Set.Claimers(l.w, x, y, z)) > 0 }
		count := map[string]int{}
		for px := -700; px < 700; px++ {
			for pz := -700; pz < 700; pz++ {
				kind := l.land.KindAt(l.x+px, l.z+pz)
				if kind != worldgen.Heart && kind != worldgen.Plot || px*px+pz*pz < 317*317 {
					continue
				}
				y, b := l.top(px, pz)
				if l.w.Covers(l.x+px, y+1, l.z+pz) || b == world.Flagstone {
					continue // a tree's trunk, a hearth's stone
				}
				road := b == world.Dirt || b == world.Planks || b == world.Stone && roadsOnRim(px, pz) || roadsThreshold(px, pz)
				if got := claims(l.x+px, y, l.z+pz); got != road {
					t.Fatalf("seed %d, %d players: the %v at plan %d, %d, %d from the middle: claimed %v, want %v", k[0], k[1], b, px, pz, int(math.Hypot(float64(px), float64(pz))), got, road)
				}
				if road {
					count[b.String()]++
				}
			}
		}
		if count["stone"] < 9000 || count["dirt"] < 1000 {
			t.Errorf("seed %d, %d players: only %v columns of road were seen", k[0], k[1], count)
		}
		t.Logf("seed %d, %d players: road by its surface: %v", k[0], k[1], count)
	}
	// The Keep's ways: every flagstone of a ledge, the Causeway and a sky
	// bridge has its place, and every parapet its coping.
	l := roadsWorld(t, 1, 18)
	seen := map[roadsKind]int{}
	for _, p := range l.places {
		if p.kind < roadsCauseway {
			continue
		}
		for x := p.lo[0]; x < p.hi[0]; x++ {
			for z := p.lo[2]; z < p.hi[2]; z++ {
				for y := p.lo[1]; y < p.hi[1]; y++ {
					if n := len(l.in.Set.Claimers(l.w, x, y, z)); n > 1 {
						t.Fatalf("the block at %d, %d, %d is claimed %d times", x, y, z, n)
					} else if n == 1 {
						seen[p.kind]++
					}
				}
			}
		}
	}
	if seen[roadsCauseway] < 800 || seen[roadsClimb] < 5500 || seen[roadsSky] < 1500 {
		t.Errorf("blocks dressed: %d of the Causeway, %d of the climb, %d of the sky bridges", seen[roadsCauseway], seen[roadsClimb], seen[roadsSky])
	}
	t.Logf("blocks dressed: %d of the Causeway, %d of the climb, %d of the sky bridges", seen[roadsCauseway], seen[roadsClimb], seen[roadsSky])
}

// Two builds of one place are the same, and a second making of the places
// gives them again. Every piece named is in data/pieces.
func TestTheRoadsAreTheSameTwice(t *testing.T) {
	l := roadsWorld(t, 1, 18)
	again := l.in
	again.Set = detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Flagstone: roadsFlag{}}, roadsMake(detail.Site{Plan: keep.MustShipped(), X: l.x, Y: l.y, Z: l.z})...)
	for name, cell := range l.samples() {
		for _, level := range []detail.Level{detail.Full, detail.Coarse} {
			a, b := detail.Build(l.w, l.in, cell, level), detail.Build(l.w, again, cell, level)
			if !reflect.DeepEqual(a, b) {
				t.Errorf("%s at %v: two builds differ", name, level)
			}
			if a.Blocks == 0 && level == detail.Full || a.Missing != 0 {
				t.Errorf("%s at %v: %d blocks dressed, %d pieces missing", name, level, a.Blocks, a.Missing)
			}
		}
	}
}

// Each kind of road is within the ceiling of quads a side, under even
// light as every recipe is counted (detail.ShellBudget), and has nothing
// at 12 cm. What the sun and the shade of leaves add is logged.
func TestTheRoadsFitTheirBudget(t *testing.T) {
	l := roadsWorld(t, 1, 18)
	in := l.in
	in.Light = func(cx, cy, cz int) detail.Light { return mesh.NewLighter(l.w, cx, cy, cz) }
	for name, cell := range l.samples() {
		even, lit := detail.Build(l.w, l.in, cell, detail.Full), detail.Build(l.w, in, cell, detail.Full)
		t.Logf("%-14s %4d sides: %5d quads of shell in even light (%.1f a side), %5d in the land's (%.1f), %5d of pieces", name, even.Faces, len(even.Shell), float64(len(even.Shell))/float64(even.Faces), len(lit.Shell), float64(len(lit.Shell))/float64(lit.Faces), len(lit.Pieces))
		if len(even.Shell) > detail.ShellBudget[detail.Full]*even.Faces {
			t.Errorf("%s: %d quads for %d sides, over %d a side", name, len(even.Shell), even.Faces, detail.ShellBudget[detail.Full])
		}
		if n := detail.Build(l.w, in, cell, detail.Coarse).Quads(); n != 0 {
			t.Errorf("%s: %d quads at 12 cm, where a road is plain", name, n)
		}
	}
	checkRecipe(t, world.Flagstone)
}

// roadsShare is the roads' part of MaxQuads, in hundredths: half of what
// docs/detail.md gives the Hearthyard, roads and bridges.
const roadsShare = 6

// From where a keeper stands on the roads, and from the six fixed views,
// what a client holds of the roads fits their share at every quality.
func TestTheQuadsOfTheRoadsFitTheirShare(t *testing.T) {
	l := roadsWorld(t, 1, 18)
	in := l.in
	in.Light = func(cx, cy, cz int) detail.Light { return mesh.NewLighter(l.w, cx, cy, cz) }
	type view struct {
		name    string
		x, y, z int
	}
	views := []view{}
	for _, v := range kitViews {
		views = append(views, view{v.name, v.x, l.y + v.y, v.z})
	}
	ground := func(name string, px, pz int) {
		y, _ := l.top(px, pz)
		views = append(views, view{name, px, y + 3, pz})
	}
	ground("the Causeway's foot", 0, 330)
	ground("the owls' signpost", -76, 324)
	ground("the Long Deck", 12, -322)
	ground("the crest", 0, 376)
	views = append(views, view{"half way up the climb", 44, l.y - 70, 254}, view{"a sky bridge", 160, l.y + 85, -42})
	type built struct {
		cell  detail.Cell
		level detail.Level
	}
	quads := map[built]int{}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High, detail.Ultra} {
		policy := detail.PolicyFor(q)
		reach := policy.Reach[detail.Coarse]
		for _, v := range views {
			ex, ey, ez := l.x+v.x, v.y, l.z+v.z
			eye := [3]float64{float64(ex) + 0.5, float64(ey) + 0.6, float64(ez) + 0.5}
			held := 0
			var by [4]int
			for _, cell := range cellsOf([3]int{ex - reach, max(ey-reach, 0), ez - reach}, [3]int{ex + reach, min(ey+reach, 511), ez + reach}) {
				level := policy.LevelAt(cell.Distance(eye), detail.Plain)
				if level == detail.Plain {
					continue
				}
				k := built{cell, level}
				n, ok := quads[k]
				if !ok {
					n = detail.Build(l.w, in, cell, level).Quads()
					quads[k] = n
				}
				held += n
				by[level] += n
			}
			t.Logf("%-6v %-24s %7d of %7d (%4.1f%%): full %d, fine %d, coarse %d", q, v.name, held, policy.MaxQuads, float64(held)*100/float64(policy.MaxQuads), by[detail.Full], by[detail.Fine], by[detail.Coarse])
			if held*100 > policy.MaxQuads*roadsShare {
				t.Errorf("at %v from %s the roads hold %d quads: over %d%% of %d", q, v.name, held, roadsShare, policy.MaxQuads)
			}
		}
	}
}

// roadsEach calls f for every piece the roads place in a world.
func (l *roadsLand) each(f func(p *roads, x, y, z int, pl detail.Placement)) {
	for _, p := range l.places {
		marks := p.marks
		if p.kind == roadsRim || p.kind == roadsLane {
			marks = p.way.marks
		}
		for x := p.lo[0]; x < p.hi[0]; x++ {
			for z := p.lo[2]; z < p.hi[2]; z++ {
				_, marked := marks[[2]int{x - l.x, z - l.z}]
				for y := p.lo[1]; y < p.hi[1]; y++ {
					b := l.w.At(x, y, z)
					if p.kind != roadsCauseway && !marked && b != world.Planks || !b.Opaque() {
						continue
					}
					r, c := l.in.Set.For(l.w, x, y, z)
					if r != detail.Recipe(p) {
						continue
					}
					out := detail.NewBlock(x, y, z)
					r.Dress(c, out)
					for _, pl := range out.Places() {
						f(p, x, y, z, pl)
					}
				}
			}
		}
	}
}

// No piece is on a keeper's land; none is in the middle of a way, or in a
// doorway, but the arm of a signpost, over a keeper's head; and what
// should stand does.
func TestNothingStandsInTheWay(t *testing.T) {
	l := roadsWorld(t, 1, 18)
	plan := keep.MustShipped()
	count := map[string]int{}
	inside := 0
	towers := func(v [3]int) bool {
		x, y, z := v[0]>>4-l.x, v[1]>>4-l.y, v[2]>>4-l.z
		for _, tw := range plan.Towers {
			if dx, dz := x-tw.At[0], z-tw.At[1]; dx*dx+dz*dz <= tw.Radius*tw.Radius && y >= tw.Base && y < tw.Base+tw.Height {
				return true
			}
		}
		return false
	}
	l.each(func(p *roads, x, y, z int, pl detail.Placement) {
		count[pl.Piece]++
		piece := l.in.Pieces.Piece(pl.Piece)
		if piece == nil {
			t.Fatalf("%q is not in data/pieces", pl.Piece)
		}
		for vy := 0; vy < piece.Size[1]; vy++ {
			for vz := 0; vz < piece.Size[2]; vz++ {
				for vx := 0; vx < piece.Size[0]; vx++ {
					if piece.At(vx, vy, vz) == detail.Empty {
						continue
					}
					v := pl.Voxel(piece.Anchor, vx, vy, vz)
					bx, by, bz := v[0]>>4, v[1]>>4, v[2]>>4
					if k := l.land.KindAt(bx, bz); k != worldgen.Heart && pl.Piece != "road_toe" {
						t.Fatalf("%q at %d, %d, %d stands on a keeper's land", pl.Piece, x, y, z)
					}
					if l.w.Covers(bx, by, bz) && (pl.Piece != "road_pile" || l.w.At(bx, by, bz) == world.Planks) { // a pile is driven into the lake's bed
						inside++
						if inside <= 12 {
							t.Errorf("%q at plan %d, %d has a voxel in the %v at %d, %d, %d", pl.Piece, x-l.x, z-l.z, l.w.At(bx, by, bz), bx-l.x, by, bz-l.z)
						}
						return
					}
					if towers(v) {
						t.Fatalf("%q at plan %d, %d, %d reaches into a tower, where a bridge's doorway is", pl.Piece, x-l.x, y-l.y, z-l.z)
					}
					// The middle two metres of the way.
					fx, fz := float64(v[0])/16-float64(l.x), float64(v[2])/16-float64(l.z)
					mid := false
					switch p.kind {
					case roadsRim:
						mid = math.Abs(math.Hypot(fx, fz)-worldgen.RimRoad) < 1
					case roadsLane:
						_, d, _ := roadsNearest(p.lines, fx, fz)
						mid = d < 1.1 && math.Hypot(fx, fz) > 325
					case roadsCauseway:
						mid = math.Abs(fx) < 4
					case roadsClimb:
						r := math.Hypot(fx, fz)
						mid = r < float64(p.ledge.Outer)-5
					case roadsSky:
						in, edge := roadsBridgeAt(&p.ramp, bx-l.x, bz-l.z)
						in2, edge2 := roadsBridgeAt(&p.ramp, bx-l.x+1, bz-l.z+1)
						mid = in && in2 && !edge && !edge2 && math.Abs((fx-float64(p.ramp.From[0]))*float64(p.ramp.To[2]-p.ramp.From[2])-(fz-float64(p.ramp.From[2]))*float64(p.ramp.To[0]-p.ramp.From[0]))/math.Hypot(float64(p.ramp.To[0]-p.ramp.From[0]), float64(p.ramp.To[2]-p.ramp.From[2])) < 2
					}
					if over := v[1] - (y+1)*16; mid && over < 40 {
						t.Fatalf("%q at plan %d, %d stands in the middle of the way, %d voxels over it", pl.Piece, x-l.x, z-l.z, over)
					}
				}
			}
		}
	})
	if inside > 12 {
		t.Errorf("and %d more in solid ground", inside-12)
	}
	t.Logf("pieces placed: %v", count)
	lit := 0
	for i := 0; i < roadsStones; i++ {
		lit += roadsLit(i)
	}
	for name, want := range map[string]int{"road_ringstone": roadsStones, "road_emberdot": lit + 6, "road_arrow": roadsStones, "cat_sleeping": 1, "road_post": 18, "road_arm_keep": 18, "road_arm": 18, "road_arm_ring": 17, "road_border": 36, "road_newel": 2} {
		if count[name] != want {
			t.Errorf("%d of %q stand, want %d", count[name], name, want)
		}
	}
	for n := 1; n <= roadsLanes; n++ {
		// Two on the post, four on the border stones, one on the Causeway.
		if got := count[roadsSign(n, false)]; got != 7 {
			t.Errorf("lane %d's sign is painted %d times, want 7", n, got)
		}
		if count[roadsSign(n, true)] != 1 {
			t.Errorf("lane %d's sign is carved %d times on the climb, want 1", n, count[roadsSign(n, true)])
		}
	}
	for _, name := range []string{"bench", "road_trough", "road_planter", "road_barrow", "road_settpile", "road_mallet", "road_rod", "road_ribbons_a", "road_tally", "road_pile", "road_pile_rope", "road_lamp", "road_toe", "road_bootjack", "road_pinwheel", "keepext_spyglass", "bird_house"} {
		if count[name] == 0 {
			t.Errorf("no %q stands anywhere", name)
		}
	}
}

// With five keepers five lanes have a signpost.
func TestAPostStandsOnlyWhereALaneIs(t *testing.T) {
	l := roadsWorld(t, 2, 5)
	posts := map[string]int{}
	l.each(func(p *roads, x, y, z int, pl detail.Placement) {
		if pl.Piece == "road_post" || strings.HasPrefix(pl.Piece, "road_sign_") && p.kind == roadsLane {
			posts[pl.Piece]++
		}
	})
	if posts["road_post"] != 5 || len(posts) != 6 {
		t.Errorf("with 5 keepers there stand %v, want 5 posts and 5 lanes' signs", posts)
	}
}

// The ring stones count up to the Causeway from both sides, and point the
// shorter way; none stands near a lane's mouth.
func TestTheRingStonesGetWarmer(t *testing.T) {
	want := []int{12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	w := &roadsWay{marks: map[[2]int]roadsMark{}}
	w.layLines()
	for i, n := range want {
		if roadsLit(i) != n {
			t.Errorf("stone %d has %d embers lit, want %d", i, roadsLit(i), n)
		}
		at := roadsRingColumn(7.5+15*float64(i), true)
		for k := range w.lines {
			l := &w.lines[k]
			if _, d, _ := l.from(float64(at[0]), float64(at[1])); l.n > 0 && d < 25 {
				t.Errorf("stone %d is %.0f blocks from lane %d", i, d, l.n)
			}
		}
	}
	for y, row := range roadsRose {
		if len(row) != 24 || strings.Trim(row, ".dkrgoe") != "" {
			t.Errorf("row %d of the Rose is %q", y, row)
		}
	}
}

// The Causeway and the climb are the same either side of the mirror line,
// but for their signs.
func TestTheGiantsWaysAreMirrored(t *testing.T) {
	l := roadsWorld(t, 1, 18)
	checked := 0
	for px := 0; px < 100; px++ {
		for pz := 236; pz < 319; pz++ {
			for y := l.y - 125; y < l.y-20; y++ {
				x, z := l.x+px, l.z+pz
				a, ca := l.in.Set.For(l.w, x, y, z)
				b, cb := l.in.Set.For(l.w, l.x-1-px, y, z)
				ra, ok := a.(*roads)
				if !ok || ra.kind < roadsCauseway {
					continue
				}
				if b == nil {
					t.Fatalf("plan %d, %d, %d is dressed and its mirror is not", px, y-l.y, pz)
				}
				ga, gb := detail.NewBlock(x, y, z), detail.NewBlock(l.x-1-px, y, z)
				a.Dress(ca, ga)
				b.Dress(cb, gb)
				checked++
				for i := 0; i < 512; i++ {
					cx, cy, cz := i&7, i>>3&7, i>>6
					if m, n := ga.Grid.At(cx, cy, cz), gb.Grid.At(7-cx, cy, cz); m != n {
						t.Fatalf("plan %d, %d, %d: cube %d, %d, %d is %v, and in the mirror %v", px, y-l.y, pz, cx, cy, cz, m.Def().Name, n.Def().Name)
					}
				}
			}
		}
	}
	if checked < 2200 {
		t.Errorf("only %d blocks were compared", checked)
	}
}

// Cubes are taken only from the outermost layer of a side that can be
// seen (docs/detail.md, rule 3).
func TestTheRoadsStayInTheirBlocks(t *testing.T) {
	l := roadsWorld(t, 1, 18)
	for name, cell := range l.samples() {
		if blocks, _, _ := checkDepth(t, l.w, l.in, cell, nil); blocks == 0 {
			t.Errorf("%s: no block was checked", name)
		}
	}
}

// An edit in a lane: another block there falls to its own type's drawing,
// the floor of a hole is only earth, and no cell changes but those near.
func TestAnEditedRoadIsPlain(t *testing.T) {
	land := worldgen.New(1, 1)
	w := land.Generate()
	x0, y0, z0 := land.KeepOrigin()
	set := detail.NewSetOf(nil, roadsMake(detail.Site{Plan: keep.MustShipped(), X: x0, Y: y0, Z: z0})...)
	in := detail.Inputs{Set: set}
	x, z := x0, z0+560 // on the first keeper's land
	y := land.Ground(x, z) - 1
	if !set.Dresses(w, x, y, z) {
		t.Fatalf("the lane at %d, %d, %d (%v) is not dressed", x, y, z, w.At(x, y, z))
	}
	near := map[detail.Cell]bool{}
	for _, c := range detail.CellsNear([][3]int{{x, y, z}}) {
		near[c] = true
	}
	o := detail.CellOf(x, y, z)
	before := map[detail.Cell]*detail.CellMesh{}
	for dx := -1; dx <= 1; dx++ {
		for dz := -1; dz <= 1; dz++ {
			c := detail.Cell{o[0] + dx, o[1], o[2] + dz}
			before[c] = detail.Build(w, in, c, detail.Full)
		}
	}
	for _, b := range []world.BlockID{world.Stone, world.Brick, world.Grass} {
		w.Set(x, y, z, b)
		if set.Dresses(w, x, y, z) {
			t.Errorf("a %v laid in the lane is dressed as road", b)
		}
	}
	for c, m := range before {
		if same := reflect.DeepEqual(m, detail.Build(w, in, c, detail.Full)); !same && !near[c] {
			t.Errorf("cell %v changed with an edit that is not near it", c)
		}
	}
	w.Set(x, y, z, world.Air)
	r, c := set.For(w, x, y-1, z)
	if r == nil {
		return // plain
	}
	out := detail.NewBlock(x, y-1, z)
	r.Dress(c, out)
	for i := 0; i < 512; i++ {
		if out.Grid.At(i&7, i>>3&7, i>>6) != roadsEarth {
			t.Fatal("the floor of a hole in the lane is drawn as a road")
		}
	}
	// A block chipped by a tool is drawn as today at once.
	x++
	if y = land.Ground(x, z) - 1; w.Carve(x, y, z, func(sx, sy, sz int) bool { return sx == 0 }) == 0 {
		t.Fatal("nothing was carved")
	}
	if set.Dresses(w, x, y, z) {
		t.Error("a carved block of the lane is still dressed")
	}
}

func BenchmarkRoadsClaims(b *testing.B) {
	l := roadsWorld(b, 1, 18)
	at := roadsRingColumn(62, true)
	y, _ := l.top(at[0], at[1])
	n := 0
	for i := 0; i < b.N; i++ {
		if l.in.Set.Dresses(l.w, l.x+at[0]-i&31, y, l.z+at[1]+i>>5&31-16) {
			n++
		}
	}
}
