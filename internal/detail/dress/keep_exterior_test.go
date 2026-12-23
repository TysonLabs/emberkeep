package dress

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// keepExtTiles gives the places of the Keep's outside in the stamped Keep.
func keepExtTiles(t testing.TB) []*keepExtTile {
	t.Helper()
	_, in, _ := stampedKeep(t)
	var out []*keepExtTile
	for _, p := range in.Set.Places() {
		if q, ok := p.(*keepExtTile); ok {
			out = append(out, q)
		}
	}
	if len(out) == 0 {
		t.Fatal("the Keep has no place keep_exterior")
	}
	return out
}

// keepExtWorld gives a plan's block in the stamped world.
func keepExtWorld(p *keep.Plan, x, y, z int) (int, int, int) {
	return keepMid + x, p.Base() + y, keepMid + z
}

// Every piece the outside hangs is in data/pieces, and the block it hangs
// on is there, of the type the layout says, and can be seen: or the piece
// would never be drawn.
func TestTheKeepsOutsideHangsItsPiecesOnBlocksThatAreThere(t *testing.T) {
	w, in, _ := stampedKeep(t)
	n, pieces := 0, map[string]int{}
	for _, q := range keepExtTiles(t) {
		for at, list := range q.things {
			x, y, z := q.k.ox+int(at[0]), q.k.oy+int(at[1]), q.k.oz+int(at[2])
			r, _ := in.Set.For(w, x, y, z)
			for _, h := range list {
				n++
				pieces[h.piece]++
				if in.Pieces.Piece(h.piece) == nil {
					t.Errorf("%q is not in data/pieces", h.piece)
				}
				if r != detail.Recipe(q) && r != detail.Recipe(keepExtNear{q}) {
					t.Errorf("%q hangs on the %v at plan %v, and that block is not dressed by the outside", h.piece, w.At(x, y, z), at)
				}
			}
		}
	}
	t.Logf("%d pieces hung: %v", n, pieces)
	for _, want := range []string{"keepext_leaf_foot", "keepext_wicket", "keepext_haunch", "keepext_tooth", "keepext_vane", "keepext_badge_bell", "keepext_badge_whale", "keepext_scarf_end", "keepext_crest", "keepext_tine", "keepext_fork", "keepext_bridge_lamp", "keepext_spyglass", "great_hall_kite", "keepext_pennon_red"} {
		if pieces[want] == 0 {
			t.Errorf("no %q hangs anywhere", want)
		}
	}
}

// TestDrawTheKeepsOutside draws parts of the outside from the mesher's own
// quads. It is not a check: look at what it draws. It needs no window.
func TestDrawTheKeepsOutside(t *testing.T) {
	dir := os.Getenv("EMBERKEEP_KEEP_SHOTS")
	if dir == "" {
		t.Skip("set EMBERKEEP_KEEP_SHOTS to a folder to draw the pictures")
	}
	only := os.Getenv("EMBERKEEP_KEEP_ONLY")
	w, in, plan := stampedKeep(t)
	for _, s := range []struct {
		name     string
		lo, hi   [3]int // the plan's blocks
		eye      [3]float64
		scale    float64
		wide, up int
		level    detail.Level
	}{
		{"face", [3]int{18, -22, 280}, [3]int{40, 8, 306}, [3]float64{0.15, -0.1, 1}, 40, 1000, 1200, detail.Full},
		{"facewest", [3]int{-40, -22, 280}, [3]int{-16, 8, 306}, [3]float64{0.15, -0.1, 1}, 40, 1000, 1200, detail.Full},
		{"guardian", [3]int{8, -110, 270}, [3]int{48, 8, 306}, [3]float64{-0.3, 0.05, 1}, 13, 900, 1600, detail.Full},
		{"guardiancoarse", [3]int{8, -110, 270}, [3]int{48, 8, 306}, [3]float64{-0.3, 0.05, 1}, 13, 900, 1600, detail.Coarse},
		{"back", [3]int{-48, -84, 270}, [3]int{-8, 8, 306}, [3]float64{0.2, 0.1, -1}, 14, 900, 1400, detail.Full},
		{"gate", [3]int{-34, -1, 182}, [3]int{34, 62, 222}, [3]float64{-0.35, 0.15, 1}, 20, 1500, 1400, detail.Full},
		{"gatein", [3]int{-14, 0, 194}, [3]int{14, 40, 206}, [3]float64{-0.8, 0.0, 1}, 32, 1100, 1400, detail.Full},
		{"wall", [3]int{44, 20, 180}, [3]int{100, 70, 214}, [3]float64{0.3, 0.45, 1}, 26, 1600, 1300, detail.Full},
		{"wallin", [3]int{44, 0, 180}, [3]int{100, 70, 206}, [3]float64{0.3, 0.45, -1}, 24, 1600, 1500, detail.Full},
		{"tower", [3]int{88, 0, 172}, [3]int{142, 152, 226}, [3]float64{-0.4, 0.3, -1}, 11, 900, 1900, detail.Full},
		{"towercoarse", [3]int{88, 0, 172}, [3]int{142, 152, 226}, [3]float64{-0.4, 0.3, -1}, 11, 900, 1900, detail.Coarse},
		{"spire", [3]int{-52, 64, -126}, [3]int{52, 212, -62}, [3]float64{0.5, 0.3, -1}, 11, 1200, 1800, detail.Full},
		{"hall", [3]int{-52, 62, -70}, [3]int{52, 152, -6}, [3]float64{0.4, 0.3, 1}, 13, 1600, 1500, detail.Full},
		{"giant", [3]int{-14, 4, 135}, [3]int{16, 48, 160}, [3]float64{0.3, 0.0, 1}, 26, 900, 1300, detail.Full},
		{"giantface", [3]int{-8, 30, 135}, [3]int{10, 48, 160}, [3]float64{0.15, -0.2, 1}, 60, 900, 1000, detail.Fine},
		{"giantbelow", [3]int{-8, 30, 135}, [3]int{10, 48, 160}, [3]float64{0.0, -0.8, 1}, 60, 900, 1000, detail.Full},
		{"lowergate", [3]int{-16, -90, 246}, [3]int{16, -54, 270}, [3]float64{0.0, -0.1, 1}, 36, 1150, 1300, detail.Full},
		{"chart", [3]int{-34, 0, 206}, [3]int{-20, 16, 220}, [3]float64{0.1, 0.0, 1}, 70, 1000, 1150, detail.Full},
	} {
		if only != "" && !strings.Contains(","+only+",", ","+s.name+",") {
			continue
		}
		var lo, hi [3]int
		lo[0], lo[1], lo[2] = keepExtWorld(plan, s.lo[0], s.lo[1], s.lo[2])
		hi[0], hi[1], hi[2] = keepExtWorld(plan, s.hi[0], s.hi[1], s.hi[2])
		var faces []drawn
		for _, c := range cellsOf(lo, hi) {
			for _, f := range quadsOf(w, in, c, s.level) {
				keep := true
				for a := range lo {
					m := (f.corners[0][a] + f.corners[2][a]) / 2
					keep = keep && m >= float64(lo[a]) && m <= float64(hi[a])
				}
				if keep {
					faces = append(faces, f)
				}
			}
		}
		mid := [3]float64{float64(lo[0]+hi[0]) / 2, float64(lo[1]+hi[1]) / 2, float64(lo[2]+hi[2]) / 2}
		t.Logf("%s: %d faces", s.name, len(faces))
		savePNG(t, dir, s.name, draw(faces, shot{middle: mid, eye: s.eye, scale: s.scale, w: s.wide, h: s.up}))
	}
}

// What the outside adds to what a client holds at the six fixed views, at
// every quality: it must fit its share (docs/detail.md, "The quads,
// shared"). The share is the outside's and the ward buildings' together;
// the outside keeps to ten of its twelve hundredths.
func TestTheKeepsOutsideFitsItsShareOfTheQuads(t *testing.T) {
	if testing.Short() {
		t.Skip("builds every cell round six views at three qualities")
	}
	const share = 10
	w, in, plan := stampedKeep(t)
	var others []detail.Place
	for _, p := range in.Set.Places() {
		if p.Name() != "keep_exterior" {
			others = append(others, p)
		}
	}
	types := keepExtTypes()
	for b, name := range detail.BlockOwners() {
		if r := types[b]; r == nil || r.Name() != name {
			t.Fatalf("keepExtTypes has no row for %v (%s): its quads would be counted as the outside's", b, name)
		}
	}
	without := detail.Inputs{Set: detail.NewSetOf(types, others...), Pieces: in.Pieces}
	type built struct {
		cell  detail.Cell
		level detail.Level
	}
	adds := map[built]int{}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
		policy := detail.PolicyFor(q)
		reach := policy.Reach[detail.Coarse]
		for _, v := range kitViews {
			ex, ey, ez := keepExtWorld(plan, v.x, v.y, v.z)
			eye := [3]float64{float64(ex) + 0.5, float64(ey) + 0.6, float64(ez) + 0.5}
			held := 0
			var by [4]int
			for _, c := range cellsOf([3]int{ex - reach, max(ey-reach, 0), ez - reach}, [3]int{ex + reach + 1, min(ey+reach+1, 512), ez + reach + 1}) {
				level := policy.LevelAt(c.Distance(eye), detail.Plain)
				if level == detail.Plain {
					continue
				}
				k := built{c, level}
				n, ok := adds[k]
				if !ok {
					n = detail.Build(w, in, c, level).Quads() - detail.Build(w, without, c, level).Quads()
					adds[k] = n
				}
				held += n
				by[level] += n
			}
			t.Logf("%-6v %-24s %7d quads more of %7d (%.1f%%): full %d, fine %d, coarse %d", q, v.name, held, policy.MaxQuads, float64(held)*100/float64(policy.MaxQuads), by[detail.Full], by[detail.Fine], by[detail.Coarse])
			if held*100 > policy.MaxQuads*share {
				t.Errorf("at %v from %s the outside adds %d quads: over %d%% of %d", q, v.name, held, share, policy.MaxQuads)
			}
		}
	}
}

// keepExtTypes gives the block types' recipes as they are registered.
func keepExtTypes() map[world.BlockID]detail.Recipe {
	return map[world.BlockID]detail.Recipe{
		world.KeepStone: stone{}, world.KeepStoneDark: stone{}, world.KeepStonePale: stone{}, world.LitWindow: stone{},
		world.Timber: timber{}, world.Plaster: plaster{}, world.RoofTile: rooftile{}, world.Slate: rooftile{}, world.Planks: planks{},
		world.Log: trees{}, world.Leaves: trees{}, world.Flagstone: roadsFlag{}, world.EmberOre: cavernsEmber{},
		world.Grass: ground{}, world.Dirt: ground{}, world.Sand: ground{},
		world.Brick: builds{}, world.Stone: builds{},
	}
}

// keepExtEach calls f for every block the outside claims in the stamped
// Keep, with its place in the plan and its role. It stops when f says no.
func keepExtEach(t testing.TB, f func(q *keepExtTile, c *detail.Context, x, y, z int, r keepExtRole, e *keepExtEntry)) {
	t.Helper()
	w, _, _ := stampedKeep(t)
	for _, q := range keepExtTiles(t) {
		for wy := q.lo[1]; wy < q.hi[1]; wy++ {
			for wz := q.lo[2]; wz < q.hi[2]; wz++ {
				for wx := q.lo[0]; wx < q.hi[0]; wx++ {
					switch w.At(wx, wy, wz) {
					case world.Air, world.Grass, world.Dirt, world.Stone:
						continue
					}
					c := detail.NewContext(w, wx, wy, wz)
					if q.what(c) == keepExtIsNot {
						continue
					}
					x, y, z, i := q.at(c)
					e, r := q.entry(i, y), keepExtPlain
					if e != nil {
						r = q.k.role(e, x, y, z, c)
					}
					f(q, c, x, y, z, r, e)
				}
			}
		}
	}
}

// keepExtDressed dresses one block of the outside.
func keepExtDressed(q *keepExtTile, c *detail.Context) *detail.Block {
	out := detail.NewBlock(c.X, c.Y, c.Z)
	q.Dress(c, out)
	return out
}

// The outside works its shapes out from the plan's numbers, as
// internal/keep lays them. Where it is wrong it claims nothing, for it asks
// the block's type too: so what must hold is that every kind of trim is
// there, in number, and that all of a guardian is claimed.
func TestTheKeepsOutsideKnowsItsBlocks(t *testing.T) {
	w, _, plan := stampedKeep(t)
	roles := map[keepExtRole]int{}
	figure := map[int]int{}
	keepExtEach(t, func(q *keepExtTile, c *detail.Context, x, y, z int, r keepExtRole, e *keepExtEntry) {
		roles[r]++
		if r == keepExtFigureR {
			figure[int(e.i)]++
		}
		if c.Block == world.CrackedStone || c.Block == world.LitWindow {
			t.Fatalf("the outside claims the %v at plan %d, %d, %d", c.Block, x, y, z)
		}
	})
	for r := keepExtPlain + 1; r <= keepExtReliefR; r++ {
		if roles[r] < 4 {
			t.Errorf("role %d is on %d blocks", r, roles[r])
		}
	}
	t.Logf("blocks of each role: %v", roles)
	for i, s := range plan.Statues {
		// Every block of the figure that is stone and can be seen.
		n, r := 0, s.Height*300/1000+2
		for y := s.Base; y < s.Base+s.Height; y++ {
			for z := s.At[1] - r; z < s.At[1]+r; z++ {
				for x := s.At[0] - r; x < s.At[0]+r; x++ {
					wx, wy, wz := keepExtWorld(plan, x, y, z)
					if w.At(wx, wy, wz) != world.KeepStonePale {
						continue
					}
					c := detail.NewContext(w, wx, wy, wz)
					for _, d := range detail.Sides {
						if c.Open(d.Normal[0], d.Normal[1], d.Normal[2]) {
							n++
							break
						}
					}
				}
			}
		}
		if n == 0 || figure[i] < n {
			t.Errorf("%s: %d blocks of the figure can be seen and %d are claimed", s.Name, n, figure[i])
		}
	}
}

// The same world gives the same outside: built twice, from two goroutines,
// and in a second world set up from nothing.
func TestTheKeepsOutsideIsTheSameEveryTime(t *testing.T) {
	w, in, plan := stampedKeep(t)
	var cells []detail.Cell
	for _, box := range [][2][3]int{{{-34, 0, 190}, {34, 60, 214}}, {{8, -20, 270}, {48, 8, 306}}, {{88, 0, 180}, {110, 40, 214}}} {
		var lo, hi [3]int
		lo[0], lo[1], lo[2] = keepExtWorld(plan, box[0][0], box[0][1], box[0][2])
		hi[0], hi[1], hi[2] = keepExtWorld(plan, box[1][0], box[1][1], box[1][2])
		cells = append(cells, cellsOf(lo, hi)...)
	}
	build := func(w *world.World, in detail.Inputs) (out []*detail.CellMesh) {
		for i, c := range cells {
			out = append(out, detail.Build(w, in, c, []detail.Level{detail.Full, detail.Fine, detail.Coarse}[i%3]))
		}
		return out
	}
	first := build(w, in)
	quads := 0
	for _, m := range first {
		quads += m.Quads()
	}
	if quads < 20_000 {
		t.Fatalf("%d quads: nothing to compare", quads)
	}
	both := make(chan []*detail.CellMesh, 2)
	for range 2 {
		go func() { both <- build(w, in) }()
	}
	for range 2 {
		if !reflect.DeepEqual(first, <-both) {
			t.Error("two builds of the outside differ")
		}
	}
	w2 := new(world.World)
	plan.Stamp(w2, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	if !reflect.DeepEqual(first, build(w2, detail.Inputs{Set: detail.NewSet(keepSite(plan)), Pieces: in.Pieces})) {
		t.Error("the outside differs in a second world with the same Keep")
	}
}

// Every way in stays open: no voxel of a piece is in a doorway where a
// body walks, three blocks high, and the portcullis's teeth hang well over
// a rider's head. At the sides of a gate its leaves stand open: they take
// no more than ten voxels.
func TestTheKeepsOutsideLeavesEveryDoorwayOpen(t *testing.T) {
	w, in, plan := stampedKeep(t)
	// The doorways: for each, whether a voxel of the plan is in the way.
	type way struct {
		name   string
		lo, hi [3]int // voxels
		n      int    // open blocks found in it
	}
	var ways []*way
	add := func(name string, x, y, z, halfx, halfz int) {
		o := &way{name: name, lo: [3]int{(x-halfx)*keepExtV + 10, y * keepExtV, (z-halfz)*keepExtV + 10}, hi: [3]int{(x+halfx)*keepExtV - 10, (y + 3) * keepExtV, (z+halfz)*keepExtV - 10}}
		for by := y; by < y+3; by++ {
			for bz := z - halfz; bz < z+halfz; bz++ {
				for bx := x - halfx; bx < x+halfx; bx++ {
					wx, wy, wz := keepExtWorld(plan, bx, by, bz)
					if !w.Covers(wx, wy, wz) {
						o.n++
					}
					if in.Set.Dresses(w, wx, wy, wz) && w.At(wx, wy, wz) == world.Air {
						t.Errorf("%s: the air at plan %d, %d, %d is dressed", name, bx, by, bz)
					}
				}
			}
		}
		if o.n < 3*4*halfx*halfz*3/4 {
			t.Errorf("%s: only %d of the %d blocks of its way are open: the test looks at the wrong place", name, o.n, 3*4*halfx*halfz)
		}
		ways = append(ways, o)
	}
	for _, v := range plan.Walls {
		for _, g := range v.Gates {
			hx, hz := g.Width/2, v.Thickness/2
			// The gates of a wall that runs north and south are turned.
			if wx, wy, wz := keepExtWorld(plan, g.At[0]+hx-1, v.Base+1, g.At[1]); w.Covers(wx, wy, wz) {
				hx, hz = hz, hx
			}
			add(v.Name+"'s gate", g.At[0], v.Base, g.At[1], hx, hz)
		}
	}
	for _, v := range plan.Towers {
		for _, d := range v.Doors {
			fx, fz := keepExtFacing(d.Way)
			mid := v.Radius - v.Wall/2 - 1
			hx, hz := max(d.Width/2, 1), max(v.Wall/2-1, 1)
			if fx != 0 {
				hx, hz = hz, hx
			}
			add(v.Name+"'s door", v.At[0]+fx*mid, v.Base+d.Y, v.At[1]+fz*mid, hx, hz)
		}
	}
	for _, h := range plan.Halls {
		if h.Name != "great hall" {
			continue
		}
		for _, d := range h.Doors {
			if d.Side == "south" {
				add("the Great Hall's door", (h.Min[0]+h.Max[0])/2, h.Base, h.Max[1]-1, d.Width/2, 1)
			}
		}
	}
	if len(ways) < 15 {
		t.Errorf("only %d doorways looked at", len(ways))
	}
	low, looked := 1<<20, 0
	keepExtEach(t, func(q *keepExtTile, c *detail.Context, x, y, z int, _ keepExtRole, _ *keepExtEntry) {
		for _, pl := range keepExtDressed(q, c).Places() {
			p := in.Pieces.Piece(pl.Piece)
			for v := range p.Size[0] * p.Size[1] * p.Size[2] {
				px, py, pz := v%p.Size[0], v/p.Size[0]%p.Size[1], v/p.Size[0]/p.Size[1]
				if p.At(px, py, pz) == detail.Empty {
					continue
				}
				looked++
				at := pl.Voxel(p.Anchor, px, py, pz)
				at[0], at[1], at[2] = at[0]-q.k.ox*keepExtV, at[1]-q.k.oy*keepExtV, at[2]-q.k.oz*keepExtV
				if pl.Piece == "keepext_tooth" && y >= 0 && y < 60 {
					low = min(low, at[1])
				}
				for _, o := range ways {
					in := true
					for a := range at {
						in = in && at[a] >= o.lo[a] && at[a] < o.hi[a]
					}
					if in {
						t.Fatalf("%s: %q, hung at plan %d, %d, %d, is in the way at voxel %v", o.name, pl.Piece, x, y, z, at)
					}
				}
			}
		}
	})
	if low < 9*keepExtV {
		t.Errorf("the lowest tooth of a portcullis is %d voxels over the yard, want nine blocks", low)
	}
	t.Logf("%d doorways, %d voxels of pieces, lowest tooth %d blocks up", len(ways), looked, low/keepExtV)
}

// Rule 3 and rule 4 of docs/detail.md, round one of each kind of thing.
func TestTheKeepsOutsideStaysWithinItsDepth(t *testing.T) {
	w, in, plan := stampedKeep(t)
	for name, b := range map[string][2][3]int{
		"the great gate":    {{-32, -1, 186}, {32, 70, 216}},
		"the east guardian": {{8, -60, 270}, {48, 10, 310}},
		"the west one":      {{-48, -60, 270}, {-8, 10, 310}},
		"a stretch of wall": {{44, 0, 186}, {90, 70, 216}},
		"a corner tower":    {{88, 0, 172}, {142, 152, 226}},
		"the Spire's top":   {{-20, 170, -110}, {20, 203, -60}},
		"the Hall":          {{-52, 64, -60}, {52, 150, -6}},
	} {
		var lo, hi [3]int
		lo[0], lo[1], lo[2] = keepExtWorld(plan, b[0][0], b[0][1], b[0][2])
		hi[0], hi[1], hi[2] = keepExtWorld(plan, b[1][0], b[1][1], b[1][2])
		blocks := 0
		for _, c := range cellsOf(lo, hi) {
			n, _, _ := checkDepth(t, w, in, c, func(x, y, z int) bool {
				if x < lo[0] || x >= hi[0] || y < lo[1] || y >= hi[1] || z < lo[2] || z >= hi[2] {
					return false
				}
				r, k := in.Set.For(w, x, y, z)
				if r == nil || r.Name() != "keep_exterior" {
					return false
				}
				// A dormer is a small house pushed into the roof: its
				// back is in the slates on purpose, and is never seen.
				out := detail.NewBlock(x, y, z)
				r.Dress(k, out)
				return !slices.ContainsFunc(out.Places(), func(p detail.Placement) bool {
					return strings.HasPrefix(p.Piece, "keepext_dormer")
				})
			})
			blocks += n
		}
		if blocks < 100 {
			t.Errorf("%s: only %d blocks of the outside", name, blocks)
		}
	}
}

// A block of the outside that was changed is its new type's, one that lost
// a small cube is today's drawing, and what hung on either is gone.
func TestAnEditedBlockIsNoLongerTheKeepsOutside(t *testing.T) {
	_, _, plan := stampedKeep(t)
	w := new(world.World)
	plan.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	set := detail.NewSet(keepSite(plan))
	places := func(x, y, z int) int {
		r, c := set.For(w, x, y, z)
		if r == nil {
			return 0
		}
		b := detail.NewBlock(x, y, z)
		r.Dress(c, b)
		return len(b.Places())
	}
	seen := map[keepExtRole]bool{}
	keepExtEach(t, func(q *keepExtTile, c *detail.Context, px, py, pz int, r keepExtRole, _ *keepExtEntry) {
		x, y, z := c.X, c.Y, c.Z
		hung := q.hangs(px, py, pz, (pz-q.tz)*keepExtSide+px-q.tx, c.Block) != nil
		if seen[r] && !(hung && !seen[100+r]) {
			return
		}
		seen[r] = true
		if hung {
			seen[100+r] = true
			if places(x, y, z) == 0 {
				t.Errorf("nothing stands on the block at plan %d, %d, %d", px, py, pz)
			}
		}
		was := w.At(x, y, z)
		w.Set(x, y, z, world.Planks)
		if got, _ := set.For(w, x, y, z); got == nil || got.Name() != "planks" || places(x, y, z) != 0 {
			t.Errorf("role %d changed to planks is dressed by %v", r, got)
		}
		w.Set(x, y, z, world.Air)
		if got, _ := set.For(w, x, y, z); got != nil {
			t.Errorf("role %d taken away is dressed by %v", r, got.Name())
		}
		w.Set(x, y, z, was)
		if got, _ := set.For(w, x, y, z); got == nil || got.Name() != "keep_exterior" {
			t.Errorf("role %d put back is dressed by %v", r, got)
		}
		w.Carve(x, y, z, func(sx, sy, sz int) bool { return sx == 7 && sy == 7 && sz == 7 })
		if got, _ := set.For(w, x, y, z); got != nil {
			t.Errorf("role %d that lost a small cube is dressed by %s, want today's drawing", r, got.Name())
		}
	})
	if len(seen) < 30 {
		t.Errorf("only %d kinds of block tried", len(seen))
	}
}

// Nothing the outside hangs tells of a hidden room: no piece stands within
// four blocks of a room's door. And nothing is at the world's very top,
// where the client keeps no detail.
func TestTheKeepsOutsideKeepsItsSecrets(t *testing.T) {
	_, in, plan := stampedKeep(t)
	if plan.Secrets == nil || len(plan.Secrets.Rooms) == 0 {
		t.Fatal("the Keep has no hidden rooms")
	}
	const base = 308 // the plan's zero where the world's land puts it
	for _, q := range keepExtTiles(t) {
		for at, list := range q.things {
			for _, h := range list {
				for _, r := range plan.Secrets.Rooms {
					if iabs(int(at[0])-r.At[0]) <= 4 && iabs(int(at[2])-r.At[1]) <= 4 && iabs(int(at[1])-r.Base) <= 4 {
						t.Errorf("%q hangs at plan %v, by the door of %s", h.piece, at, r.Name)
					}
				}
				p := in.Pieces.Piece(h.piece)
				if top := int(h.at[1]) + p.Size[1] - p.Anchor[1]; top > (511-base)*keepExtV {
					t.Errorf("%q at plan %v reaches %d voxels: over the world's top", h.piece, at, top)
				}
			}
		}
	}
}

// The Keep is even about its middle, and its outside is: but for what is
// one keeper's own (the scarf, the beard, the hands, the ivy that is
// itself not even) and the lines that run on round a corner.
func TestTheKeepsOutsideIsEvenAboutItsMiddle(t *testing.T) {
	w, in, plan := stampedKeep(t)
	even := map[keepExtRole]bool{keepExtBand: true, keepExtStep: true, keepExtFrame: true, keepExtKey: true, keepExtBars: true, keepExtCoping: true, keepExtLoop: true, keepExtCap: true, keepExtSpike: true, keepExtGroove: true, keepExtHood: true}
	n, bad, why := 0, 0, map[[2]int]int{}
	keepExtEach(t, func(q *keepExtTile, c *detail.Context, x, y, z int, r keepExtRole, _ *keepExtEntry) {
		if x < 0 || !even[r] {
			return
		}
		wx, wy, wz := keepExtWorld(plan, -1-x, y, z)
		if w.At(wx, wy, wz) != c.Block || !in.Set.Dresses(w, c.X, c.Y, c.Z) {
			return
		}
		n++
		o, _ := in.Set.For(w, wx, wy, wz)
		if o == nil || o.Name() != "keep_exterior" {
			// What is beside it may not be even: a house, an ivy.
			bad++
			why[[2]int{int(r), y / 20}]++
		}
	})
	if n < 3000 || bad*100 > n {
		t.Errorf("%d of %d blocks have no mirror image", bad, n)
	}
	t.Logf("%d of %d blocks have no mirror image: %v", bad, n, why)
}

// The Old Keeper hid nine of his Two Hands on the outside. And a guardian
// has a face from as far as detail goes.
func TestTheKeepsOutsideHasNineHandsAndTwoFaces(t *testing.T) {
	w, in, plan := stampedKeep(t)
	hands, panels := 0, keepExtTiles(t)[0].k.panels
	drawn := map[int]int{}
	keepExtEach(t, func(_ *keepExtTile, _ *detail.Context, _, _, _ int, r keepExtRole, e *keepExtEntry) {
		if r == keepExtReliefR {
			drawn[int(e.i)]++
		}
	})
	for i, p := range panels {
		if !p.chart {
			hands++
		}
		if drawn[i] < p.wide*p.high*3/4 {
			t.Errorf("panel %d (%+v) is on %d of its %d blocks", i, p, drawn[i], p.wide*p.high)
		}
	}
	if hands != 9 {
		t.Errorf("%d Two Hands, want nine", hands)
	}
	for _, s := range plan.Statues {
		if s.Pose == keep.PoseFlame {
			continue
		}
		var lo, hi [3]int
		lo[0], lo[1], lo[2] = keepExtWorld(plan, s.At[0]-8, s.Base+s.Height-26, s.At[1])
		hi[0], hi[1], hi[2] = keepExtWorld(plan, s.At[0]+8, s.Base+s.Height, s.At[1]+16)
		colours := map[detail.Material]int{}
		for _, c := range cellsOf(lo, hi) {
			for _, f := range quadsOf(w, in, c, detail.Coarse) {
				in := true
				for a := range lo {
					m := (f.corners[0][a] + f.corners[2][a]) / 2
					in = in && m >= float64(lo[a]) && m <= float64(hi[a])
				}
				if in {
					colours[f.mat]++
				}
			}
		}
		if len(colours) < 3 {
			t.Errorf("%s has a face of %d colours from afar", s.Name, len(colours))
		}
	}
}

// The quads a side of what the outside and the stone round it take, after
// joining under one even light (detail.ShellBudget), as the mean over each
// kind of thing.
func TestTheKeepsOutsideIsInItsBudget(t *testing.T) {
	w, in, plan := stampedKeep(t)
	for name, b := range map[string][2][3]int{
		"the great gate":    {{-32, 0, 186}, {32, 64, 220}},
		"a guardian":        {{8, -96, 270}, {48, 10, 310}},
		"a stretch of wall": {{48, 0, 190}, {88, 68, 214}},
		"a corner tower":    {{92, 0, 176}, {138, 150, 224}},
		"the Spire":         {{-26, 64, -116}, {26, 202, -64}},
		"the Hall":          {{-52, 64, -60}, {52, 150, -6}},
	} {
		var lo, hi [3]int
		lo[0], lo[1], lo[2] = keepExtWorld(plan, b[0][0], b[0][1], b[0][2])
		hi[0], hi[1], hi[2] = keepExtWorld(plan, b[1][0], b[1][1], b[1][2])
		for _, level := range []detail.Level{detail.Fine, detail.Coarse} {
			quads, faces := 0, 0
			for _, c := range cellsOf(lo, hi) {
				m := detail.Build(w, in, c, level)
				quads, faces = quads+joined(m.Shell), faces+m.Faces
			}
			t.Logf("%s at %v: %.2f quads a side over %d sides", name, level, float64(quads)/float64(faces), faces)
			if quads > detail.ShellBudget[level]*faces {
				t.Errorf("%s at %v: %d quads for %d sides: over %d a side", name, level, quads, faces, detail.ShellBudget[level])
			}
		}
	}
}
