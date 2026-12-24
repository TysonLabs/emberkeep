package dress

import (
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The caverns are cut through the land's own rock, so they are tested in
// a whole land and not in the Keep stamped alone.
var cavernsWorld struct {
	once sync.Once
	w    *world.World
	in   detail.Inputs
	v    *cavernsSite
	err  error
}

// cavernsLand gives a one-player land, detail's inputs for it with the
// caverns' recipes ALONE, and the caverns.
func cavernsLand(t testing.TB) (*world.World, detail.Inputs, *cavernsSite) {
	t.Helper()
	cavernsWorld.once.Do(func() {
		l := worldgen.New(1, 1)
		cavernsWorld.w = l.Generate()
		x, y, z := l.KeepOrigin()
		site := detail.Site{Plan: keep.MustShipped(), X: x, Y: y, Z: z}
		cavernsWorld.v = cavernsLay(site)
		lib, err := detail.ShippedPieces()
		cavernsWorld.err = err
		cavernsWorld.in = detail.Inputs{Pieces: lib, Set: detail.NewSetOf(
			map[world.BlockID]detail.Recipe{world.EmberOre: cavernsEmber{}}, cavernsPlaces(site)...)}
	})
	if cavernsWorld.err != nil {
		t.Fatal(cavernsWorld.err)
	}
	return cavernsWorld.w, cavernsWorld.in, cavernsWorld.v
}

// cavernsCells are cells of every part of the caverns.
func cavernsCells(v *cavernsSite) map[string]detail.Cell {
	return map[string]detail.Cell{
		"the shore":         detail.CellOf(v.x+90, v.floor, v.z-120),
		"the east wall":     detail.CellOf(v.x+190, v.floor, v.z-30),
		"the Root's foot":   detail.CellOf(v.root[0]+2, v.floor, v.root[1]+4),
		"the Root higher":   detail.CellOf(v.root[0]+8, v.floor+20, v.root[1]+4),
		"a stalactite":      detail.CellOf(v.x+4, v.top-20, v.z-100),
		"the tunnel":        detail.CellOf(v.x+188, v.floor, v.z-180),
		"the west tunnel":   detail.CellOf(v.x-188, v.floor, v.z-180),
		"a well's foot":     detail.CellOf(v.x+146, v.floor, v.z+84),
		"a well's shaft":    detail.CellOf(v.x+146, v.y-16, v.z+84),
		"a player's cavern": detail.CellOf(840, 144, 1524),
		"the causeway":      detail.CellOf(v.x, v.floor, v.z+97),
	}
}

func TestTheCavernsAreTheSameEveryTime(t *testing.T) {
	w, in, v := cavernsLand(t)
	for name, cell := range cavernsCells(v) {
		for _, level := range []detail.Level{detail.Full, detail.Fine, detail.Coarse} {
			first := detail.Build(w, in, cell, level)
			if level == detail.Full && (first.Blocks == 0 || first.Missing != 0) {
				t.Errorf("%s: %d blocks dressed, %d pieces missing", name, first.Blocks, first.Missing)
			}
			var wg sync.WaitGroup
			for i := 0; i < 4; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if again := detail.Build(w, in, cell, level); !reflect.DeepEqual(first, again) {
						t.Errorf("%s at %v: two builds differ", name, level)
					}
				}()
			}
			wg.Wait()
		}
	}
}

// Rule 3 and rule 4: small cubes are taken only from the outermost layer
// of a side that can be seen, and no piece stands in solid matter.
func TestTheCavernsStayWithinTheirDepth(t *testing.T) {
	w, in, v := cavernsLand(t)
	cells := map[detail.Cell]bool{}
	for _, c := range cavernsCells(v) {
		cells[c] = true
	}
	lo, hi := [3]int{v.root[0] - 20, v.floor, v.root[1] - 20}, [3]int{v.root[0] + 20, v.floor + 8, v.root[1] + 24}
	for _, c := range cellsOf(lo, hi) {
		cells[c] = true
	}
	for _, x := range []int{v.x + 128, v.x + 160, v.x + 200, v.x - 160} {
		for _, c := range cellsOf([3]int{x, v.floor - 1, v.z - 200}, [3]int{x + 24, v.floor + 14, v.z - 130}) {
			cells[c] = true
		}
	}
	blocks, gone, voxels := 0, 0, 0
	for c := range cells {
		b, g, n := checkDepth(t, w, in, c, nil)
		blocks, gone, voxels = blocks+b, gone+g, voxels+n
	}
	t.Logf("%d cells: %d blocks dressed, %d small cubes taken, %d voxels of pieces", len(cells), blocks, gone, voxels)
	if blocks == 0 || gone == 0 || voxels == 0 {
		t.Error("nothing was checked")
	}
}

// Ember keeps the rules and the budget of a block type's recipe.
func TestEmberKeepsARecipesRules(t *testing.T) { checkRecipe(t, world.EmberOre) }

// A wall of rock in detail has the colour of its tile, within 8 on each
// channel, so nothing changes colour where detail ends; and it is far
// under the budget.
func TestTheCavernsRockHasItsTilesColour(t *testing.T) {
	for _, k := range []struct {
		b world.BlockID
		t *cavernsTones
	}{{world.CragRock, &cavernsWarm}, {world.Stone, &cavernsCool}} {
		w, cell := wallCorner(k.b)
		place := &cavernsPlace{name: "wall", hi: [3]int{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ},
			claims: func(*detail.Context) bool { return true },
			dress:  func(c *detail.Context, out *detail.Block) { cavernsRock(c, &out.Grid, k.t, -1) }}
		m := detail.Build(w, detail.Inputs{Set: detail.NewSetOf(nil, place)}, cell, detail.Fine)
		if n := joined(m.Shell); 2*n > detail.ShellBudget[detail.Fine]*m.Faces {
			t.Errorf("%v: %d quads joined for %d sides: want under half the budget", k.b, n, m.Faces)
		}
		var sum [3]int
		area := 0
		for y := 200; y < 260; y++ {
			for x := 800; x < 864; x += 8 {
				c := detail.NewContext(w, x, y, x)
				for row := 0; row < detail.Cubes; row++ {
					m, _ := cavernsBedRow(c, k.t, row)
					for i, v := range m.Def().RGB {
						sum[i] += int(v)
					}
					area++
				}
			}
		}
		tile := detail.BaseOf(k.b).Def().RGB
		for i := range sum {
			if d := sum[i]/area - int(tile[i]); iabs(d) > 8 {
				t.Errorf("%v: the beds' mean on channel %d is %d and its tile's is %d", k.b, i, sum[i]/area, tile[i])
			}
		}
	}
}

// cavernsPieces calls do for every piece of the hall, the tunnels and
// the wells' feet, up to high blocks over the floor, with the block that
// places it.
func cavernsPieces(w *world.World, in detail.Inputs, v *cavernsSite, high int, do func(x, y, z int, p detail.Placement)) {
	for y := v.floor - 1; y < v.floor+high; y++ {
		for z := v.z - cavernsOut; z < v.z+cavernsOut; z++ {
			for x := v.x - cavernsOut; x < v.x+cavernsOut; x++ {
				if w.At(x, y, z) == world.Air {
					continue
				}
				r, c := in.Set.For(w, x, y, z)
				if r == nil {
					continue
				}
				b := detail.NewBlock(x, y, z)
				r.Dress(c, b)
				for _, p := range b.Places() {
					do(x, y, z, p)
				}
			}
		}
	}
}

// Every snail crawls towards the nearest way out, and there are enough of
// them to find one; behind every painting the wall is whole; and there
// is none in the caverns under the land, where the way out is not known.
// And nothing stands in a way in: the middle of a tunnel is clear up to
// 5 blocks but for pebbles, and on a well's stair there is only the rail.
func TestTheCavernsPaintAndTheirWays(t *testing.T) {
	w, in, v := cavernsLand(t)
	count := map[string]int{}
	cavernsPieces(w, in, v, 20, func(x, y, z int, p detail.Placement) {
		count[p.Piece]++
		piece := in.Pieces.Piece(p.Piece)
		if piece == nil {
			t.Fatalf("%q is not in data/pieces", p.Piece)
		}
		if !piece.Passable {
			t.Errorf("%q at %d, %d, %d stops a body", p.Piece, x, y, z)
		}
		low := strings.HasPrefix(p.Piece, "caverns_pebbles")
		for _, tun := range v.plan.Tunnels {
			for px := 0; px < piece.Size[0]; px++ {
				for pz := 0; pz < piece.Size[2]; pz++ {
					q := p.Voxel(piece.Anchor, px, 0, pz)
					off, along := cavernsTunnelWay(&tun, q[0]>>4-v.x, q[2]>>4-v.z)
					if !low && off < 3 && along > 0 && along < 110 && q[1]>>4 < v.floor+5 {
						t.Fatalf("%q at %d, %d, %d stands in the middle of a tunnel", p.Piece, x, y, z)
					}
				}
			}
		}
		if w.At(x, y, z) == world.Flagstone && p.Piece != "caverns_rail" {
			t.Errorf("%q stands on a well's stair at %d, %d, %d", p.Piece, x, y, z)
		}
		if p.Piece == "caverns_rail" {
			return
		}
		painted := map[string]bool{"caverns_snail": true, "caverns_hands": true, "caverns_boat": true, "caverns_family": true}[p.Piece]
		if !painted {
			return
		}
		b := detail.NewBlock(x, y, z)
		r, c := in.Set.For(w, x, y, z)
		r.Dress(c, b)
		side := -1
		for _, s := range walls {
			if turns[s].turn == int(p.Turn) {
				side = s
			}
		}
		if !b.Grid.Sealed(side) {
			t.Errorf("the wall behind %q at %d, %d, %d is not whole", p.Piece, x, y, z)
		}
		if p.Piece != "caverns_snail" {
			return
		}
		ex, ez, _ := v.wayOut(x, z)
		a, e := p.Voxel(piece.Anchor, 0, 0, 0), p.Voxel(piece.Anchor, 15, 0, 0)
		far := func(q [3]int) int { return iabs(q[0]-16*ex) + iabs(q[2]-16*ez) }
		if far(e) >= far(a) {
			t.Errorf("the snail at %d, %d, %d crawls away from the way out at %d, %d", x, y, z, ex, ez)
		}
	})
	t.Logf("pieces up to 20 blocks over the floor: %v", count)
	for name, least := range map[string]int{
		"caverns_snail": 20, "caverns_hands": 2, "caverns_boat": 1, "caverns_family": 1, "caverns_toe": 6,
		"caverns_wish_cup": 2, "caverns_wish_cup_tipped": 1, "caverns_oilcan": 1, "caverns_kettle": 1,
		"hearthfolk_stool": 1, "caverns_satchel": 1, "fourhalls_book_ladder": 1, "keepext_mug": 1,
		"caverns_jar_arm": 8, "caverns_knee": 8, "caverns_rail": 20, "caverns_tip_a": 100, "caverns_tip_dawn": 20,
		"caverns_pup": 50, "caverns_crumbs": 50, "caverns_cup": 5, "trees_glowcaps": 20, "caverns_collar": 20,
	} {
		if count[name] < least {
			t.Errorf("%d of %q, want %d at least", count[name], name, least)
		}
	}
	if count["caverns_toe"] != 6 {
		t.Errorf("the Root has %d toes, want 6", count["caverns_toe"])
	}
	deep := detail.Build(w, in, cavernsCells(v)["a player's cavern"], detail.Full)
	d := detail.Dress(w, in.Set, deep.Cell)
	for _, p := range d.Places {
		if p.Piece == "caverns_snail" {
			t.Error("a snail in a player's cavern: it cannot know the way out")
		}
	}
}

// The rope of the wishes goes right round the Root.
func TestTheRopeGoesRoundTheRoot(t *testing.T) {
	w, in, v := cavernsLand(t)
	y, sides := v.floor+cavernsRopeHigh, 0
	for z := v.root[1] - cavernsRootWide; z < v.root[1]+cavernsRootWide; z++ {
		for x := v.root[0] - cavernsRootWide; x < v.root[0]+cavernsRootWide; x++ {
			r, c := in.Set.For(w, x, y, z)
			if r == nil || r.Name() != "caverns_root" {
				continue
			}
			b := detail.NewBlock(x, y, z)
			r.Dress(c, b)
			for _, s := range walls {
				if !open(c, s) {
					continue
				}
				sides++
				for a := 0; a < detail.Cubes; a++ {
					if cx, cy, cz := face(s, a, 3, 0); b.Grid.At(cx, cy, cz) != cavernsRopeDark {
						t.Fatalf("no rope at %d, %d, %d", x, y, z)
					}
				}
			}
		}
	}
	if sides < 40 {
		t.Errorf("the rope passes %d sides, want the whole Root", sides)
	}
}

// What is not the caverns' stays as it is: blocks at water, the
// causeway's deck, the high roof, the Crag's cliff, the Hearthyard's
// parapets.
func TestTheCavernsClaimOnlyTheirOwn(t *testing.T) {
	w, in, v := cavernsLand(t)
	claimed := 0
	for y := v.floor - 34; y < v.y+4; y++ {
		for z := v.z - 300; z < v.z+300; z += 3 {
			for x := v.x - 300; x < v.x+300; x++ {
				b := w.At(x, y, z)
				if b == world.Air || b == world.EmberOre {
					continue
				}
				r, c := in.Set.For(w, x, y, z)
				if r == nil {
					continue
				}
				claimed++
				switch {
				case b == world.KeepStone:
					t.Fatalf("the causeway's deck at %d, %d, %d is claimed", x, y, z)
				case b == world.CragRock && y >= v.floor+cavernsHigh && cavernsSides(c) < 3 && r.Name() == "caverns_hall":
					t.Fatalf("the high rock at %d, %d, %d is claimed", x, y, z)
				case !cavernsWithin(x, z, v.x, v.z, cavernsOut+2):
					t.Fatalf("%v at %d, %d, %d is the Crag's, and %s claims it", b, x, y, z, r.Name())
				case y >= v.y-2:
					t.Fatalf("%v at %d, %d, %d is the Hearthyard's, and %s claims it", b, x, y, z, r.Name())
				}
				if n := in.Set.Claimers(w, x, y, z); len(n) > 1 {
					t.Fatalf("%v at %d, %d, %d is claimed by %v", b, x, y, z, n)
				}
			}
		}
	}
	t.Logf("%d blocks claimed in every third row", claimed)
}

// A chipped block is plain at once, and the blocks beside it stay
// dressed.
func TestAChippedBlockOfACavernIsPlain(t *testing.T) {
	_, in, _ := cavernsLand(t)
	w := new(world.World)
	for x := 1500; x < 1508; x++ {
		for z := 1500; z < 1508; z++ {
			w.Set(x, 100, z, world.Stone)
		}
	}
	w.Set(1503, 101, 1503, world.EmberOre)
	for _, p := range [][3]int{{1503, 100, 1505}, {1503, 101, 1503}} {
		if !in.Set.Dresses(w, p[0], p[1], p[2]) {
			t.Fatalf("the block at %v is not dressed", p)
		}
		w.Carve(p[0], p[1], p[2], func(x, y, z int) bool { return x == 0 && y == 7 && z == 0 })
		if in.Set.Dresses(w, p[0], p[1], p[2]) {
			t.Errorf("the chipped block at %v is still dressed", p)
		}
	}
	if !in.Set.Dresses(w, 1505, 100, 1505) {
		t.Error("a whole block near a chipped one is not dressed")
	}
}

// cavernsViews are places the quads the caverns hold are counted from:
// in the caverns, and over them, where nobody sees them.
var cavernsViews = []struct {
	name    string
	x, y, z int // from the Keep's middle and the hall's floor
	inside  bool
}{
	{"the causeway", 0, 2, 154, true},
	{"before the Root", 0, 2, -60, true},
	{"the east shore", 174, 2, -26, true},
	{"the tunnel's outer end", 199, 2, -199, true},
	{"the nook", 184, 2, -184, true},
	{"the well's foot", 156, 2, 68, true},
	{"a player's cavern", -66, -15, 626, true},
	{"over that cavern", -66, 24, 626, false},
	{"the Hearthyard's middle", 0, 151, 120, false},
	{"the baker's street", 45, 151, 150, false},
	{"the north ward", 0, 183, 30, false},
}

// The shares of Policy.MaxQuads the caverns may hold, in hundredths: in
// the caverns hardly anything else is near, and from over them nobody
// sees them.
const cavernsShareIn, cavernsShareOver = 60, 14

func TestTheCavernsHoldTheirShareOfTheQuads(t *testing.T) {
	if testing.Short() {
		t.Skip("builds every cell of the caverns round 11 views at three qualities")
	}
	w, in, v := cavernsLand(t)
	type built struct {
		cell  detail.Cell
		level detail.Level
	}
	type cost struct{ shell, pieces, faces int }
	quads := map[built]cost{}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
		policy := detail.PolicyFor(q)
		reach := policy.Reach[detail.Coarse]
		for _, view := range cavernsViews {
			ex, ey, ez := v.x+view.x, v.floor+view.y, v.z+view.z
			eye := [3]float64{float64(ex) + 0.5, float64(ey) + 0.6, float64(ez) + 0.5}
			lo, hi := detail.CellOf(ex-reach, max(ey-reach, 0), ez-reach), detail.CellOf(ex+reach, min(ey+reach, 511), ez+reach)
			var by [4]cost
			held := 0
			for cx := lo[0]; cx <= hi[0]; cx++ {
				for cy := lo[1]; cy <= hi[1]; cy++ {
					for cz := lo[2]; cz <= hi[2]; cz++ {
						cell := detail.Cell{cx, cy, cz}
						level := policy.LevelAt(cell.Distance(eye), detail.Plain)
						if level == detail.Plain {
							continue
						}
						k := built{cell, level}
						n, ok := quads[k]
						if !ok {
							m := detail.Build(w, in, cell, level)
							n = cost{len(m.Shell) + m.SheetQuads(), len(m.Pieces), m.Faces}
							quads[k] = n
						}
						by[level].shell += n.shell
						by[level].pieces += n.pieces
						by[level].faces += n.faces
						held += n.shell + n.pieces
					}
				}
			}
			share := cavernsShareIn
			if !view.inside {
				share = cavernsShareOver
			}
			t.Logf("%-6v %-24s %7d of %7d (%2d%%, share %d%%): full %v, fine %v, coarse %v (shell, pieces, sides)", q, view.name, held, policy.MaxQuads, held*100/policy.MaxQuads, share, by[detail.Full], by[detail.Fine], by[detail.Coarse])
			if held*100 > policy.MaxQuads*share {
				t.Errorf("at %v from %s the caverns hold %d quads: over %d%% of %d", q, view.name, held, share, policy.MaxQuads)
			}
		}
	}
}
