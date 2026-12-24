package dress

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// OWNER: ARCHITECT. What every recipe's test may use: the Keep stamped
// once, the wall a block type's recipe is held to its budget on, and the
// checks of the rules of docs/detail.md.

// keepMid is where the tests stamp the Keep.
const keepMid = 1024

var stamped struct {
	once sync.Once
	w    *world.World
	in   detail.Inputs
	plan *keep.Plan
	err  error
}

// stampedKeep gives a world with the shipped Keep in it, and detail's
// inputs for it: every registered recipe, and the game's pieces.
func stampedKeep(t testing.TB) (*world.World, detail.Inputs, *keep.Plan) {
	t.Helper()
	stamped.once.Do(func() {
		p := keep.MustShipped()
		w := new(world.World)
		p.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
		lib, err := detail.ShippedPieces()
		stamped.w, stamped.plan, stamped.err = w, p, err
		stamped.in = detail.Inputs{Set: detail.NewSet(keepSite(p)), Pieces: lib}
	})
	if stamped.err != nil {
		t.Fatal(stamped.err)
	}
	return stamped.w, stamped.in, stamped.plan
}

func keepSite(p *keep.Plan) *detail.Site {
	return &detail.Site{Plan: p, X: keepMid, Y: p.Base(), Z: keepMid}
}

// cellsOf lists the cells that hold a box of blocks, hi not included.
func cellsOf(lo, hi [3]int) []detail.Cell {
	a, b := detail.CellOf(lo[0], lo[1], lo[2]), detail.CellOf(hi[0]-1, hi[1]-1, hi[2]-1)
	var out []detail.Cell
	for y := a[1]; y <= b[1]; y++ {
		for z := a[2]; z <= b[2]; z++ {
			for x := a[0]; x <= b[0]; x++ {
				out = append(out, detail.Cell{x, y, z})
			}
		}
	}
	return out
}

// inBox keeps the quads of a cell's mesh that lie in a box of blocks.
func inBox(cell detail.Cell, quads []detail.Quad, lo, hi [3]int) []detail.Quad {
	o := cell.Origin()
	var out []detail.Quad
	for _, q := range quads {
		ok := true
		for a := 0; a < 3; a++ {
			v := o[a]*detail.Voxels + int(q.At[a])
			ok = ok && v >= lo[a]*detail.Voxels && v <= hi[a]*detail.Voxels
		}
		if ok {
			out = append(out, q)
		}
	}
	return out
}

// joined counts the quads a mesher would draw for these if it joined the
// faces of one material that lie side by side in one plane into
// rectangles, as large as they go (internal/mesh/join.go's greedy rule),
// under one even light. MESHER's joins and PIECES' are not merged yet;
// until they are, this is the measure the budgets are held to. The real
// mesher joins only where the light allows, so it will draw somewhat
// more.
func joined(quads []detail.Quad) int {
	type plane struct {
		side uint8
		at   int16
		mat  detail.Material
	}
	planes := map[plane]map[[2]int16]bool{}
	var order []plane
	for i := range quads {
		q := &quads[i]
		s := &detail.Sides[q.Side]
		k := plane{q.Side, q.At[s.Axis], q.Mat}
		m := planes[k]
		if m == nil {
			m = map[[2]int16]bool{}
			planes[k] = m
			order = append(order, k)
		}
		var size [3]int16
		size[s.RightAxis], size[s.UpAxis] = int16(q.W), int16(q.H)
		a, b := s.RightAxis, s.UpAxis
		for v := q.At[b]; v < q.At[b]+size[b]; v++ {
			for u := q.At[a]; u < q.At[a]+size[a]; u++ {
				m[[2]int16{u, v}] = true
			}
		}
	}
	n := 0
	for _, k := range order {
		m := planes[k]
		cells := make([][2]int16, 0, len(m))
		for c := range m {
			cells = append(cells, c)
		}
		sort.Slice(cells, func(i, j int) bool {
			if cells[i][1] != cells[j][1] {
				return cells[i][1] < cells[j][1]
			}
			return cells[i][0] < cells[j][0]
		})
		for _, c := range cells {
			if !m[c] {
				continue
			}
			w := int16(1)
			for m[[2]int16{c[0] + w, c[1]}] {
				w++
			}
			h := int16(1)
		grow:
			for {
				for u := int16(0); u < w; u++ {
					if !m[[2]int16{c[0] + u, c[1] + h}] {
						break grow
					}
				}
				h++
			}
			for v := int16(0); v < h; v++ {
				for u := int16(0); u < w; u++ {
					m[[2]int16{c[0] + u, c[1] + v}] = false
				}
			}
			n++
		}
	}
	return n
}

// wallCorner gives a world with two walls of one block type, each 16
// blocks square and one thick, that cross in the middle of a cell: the
// wall every block type's recipe is held to its budget on (docs/detail.md,
// rule 9).
func wallCorner(b world.BlockID) (*world.World, detail.Cell) {
	w := new(world.World)
	cell := detail.Cell{56, 4, 56}
	o := cell.Origin()
	for y := 0; y < detail.CellSize; y++ {
		for a := 0; a < detail.CellSize; a++ {
			w.Set(o[0]+a, o[1]+y, o[2]+8, b)
			w.Set(o[0]+8, o[1]+y, o[2]+a, b)
		}
	}
	return w, cell
}

// checkRecipe holds a block type's recipe to what every recipe must keep,
// on wallCorner: two builds are the same; it names no piece that is not
// in data/pieces; the shell's quads, joined, are within detail.ShellBudget
// at 6 cm and at 12 cm (a recipe that is plain when Coarse has nothing at
// 12 cm); and no small cube is taken but from the outermost
// layer of a side that can be seen.
func checkRecipe(t *testing.T, b world.BlockID) {
	t.Helper()
	w, cell := wallCorner(b)
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	in := detail.Inputs{Set: detail.NewSet(nil), Pieces: lib}
	for _, level := range []detail.Level{detail.Fine, detail.Coarse} {
		m, again := detail.Build(w, in, cell, level), detail.Build(w, in, cell, level)
		if !reflect.DeepEqual(m, again) {
			t.Errorf("%v at %v: two builds of the same wall differ", b, level)
		}
		// Both walls, but the blocks inside the corner that no side of
		// can be seen.
		o := cell.Origin()
		r, _ := in.Set.For(w, o[0]+8, o[1]+4, o[2]+2)
		if far, ok := r.(detail.PlainWhenCoarse); ok && far.PlainWhenCoarse() && level == detail.Coarse {
			// The recipe gives 12 cm to the plain block: nothing of it.
			if m.Blocks != 0 || m.Quads() != 0 {
				t.Errorf("%v at 12 cm is plain when Coarse and has %d blocks dressed in %d quads", b, m.Blocks, m.Quads())
			}
			continue
		}
		if m.Blocks < 2*detail.CellSize*detail.CellSize-2*detail.CellSize {
			t.Fatalf("%v: %d blocks dressed, want both walls", b, m.Blocks)
		}
		if m.Missing != 0 {
			t.Errorf("%v at %v: %d pieces are not in data/pieces", b, level, m.Missing)
		}
		n := joined(m.Shell)
		t.Logf("%v at %v: %d sides seen, %d quads as the mesher is now, %d joined (%.2f a side, the budget is %d)", b, level, m.Faces, len(m.Shell), n, float64(n)/float64(m.Faces), detail.ShellBudget[level])
		if n > detail.ShellBudget[level]*m.Faces {
			t.Errorf("%v at %v: %d quads joined for %d sides: over the budget of %d a side", b, level, n, m.Faces, detail.ShellBudget[level])
		}
	}
	checkDepth(t, w, in, cell, nil)
}

// checkDepth holds a cell to rule 3 and rule 4 of docs/detail.md. Of
// every dressed block for which in reports true (nil: all of the cell):
// a small cube is missing only from the outermost layer of a side that
// can be seen, so detail is never more than 1/8 block inside the solid
// block and never outside it. Of every piece those blocks place: each
// voxel is in a block that hides nothing, or in the gap a recipe took
// from a dressed block, never in solid matter; and a piece a body cannot
// pass through stays within one small cube of a whole block.
func checkDepth(t *testing.T, w *world.World, in detail.Inputs, cell detail.Cell, within func(x, y, z int) bool) (blocks, gone, voxels int) {
	t.Helper()
	d := detail.Dress(w, in.Set, cell)
	o := cell.Origin()
	// empty reports whether the voxel v of the world is in no solid
	// matter: in a block that hides nothing, or in a gap of a dressed one.
	grids := map[[3]int]*detail.Grid{}
	gridAt := func(x, y, z int) *detail.Grid {
		k := [3]int{x, y, z}
		g, ok := grids[k]
		if !ok {
			if r, c := in.Set.For(w, x, y, z); r != nil {
				b := detail.NewBlock(x, y, z)
				r.Dress(c, b)
				g = &b.Grid
			}
			grids[k] = g
		}
		return g
	}
	empty := func(v [3]int) bool {
		x, y, z := v[0]>>4, v[1]>>4, v[2]>>4
		if !w.Covers(x, y, z) {
			return true
		}
		g := gridAt(x, y, z)
		return g != nil && g.At(v[0]&15>>1, v[1]&15>>1, v[2]&15>>1) == detail.Empty
	}
	bad := 0
	fail := func(format string, args ...any) {
		if bad++; bad <= 8 {
			t.Errorf(format, args...)
		}
	}
	for y := 0; y < detail.CellSize; y++ {
		for z := 0; z < detail.CellSize; z++ {
			for x := 0; x < detail.CellSize; x++ {
				wx, wy, wz := o[0]+x, o[1]+y, o[2]+z
				b := d.Block(x, y, z)
				if b == nil || within != nil && !within(wx, wy, wz) {
					continue
				}
				blocks++
				if b.Grid.Count() == 0 {
					fail("the block at %d, %d, %d has no cube", wx, wy, wz)
				}
				for cy := 0; cy < detail.Cubes; cy++ {
					for cz := 0; cz < detail.Cubes; cz++ {
						for cx := 0; cx < detail.Cubes; cx++ {
							if b.Grid.At(cx, cy, cz) != detail.Empty {
								continue
							}
							gone++
							ok := false
							for i := range detail.Sides {
								s := &detail.Sides[i]
								n := s.Normal
								layer := 0
								if n[s.Axis] > 0 {
									layer = detail.Cubes - 1
								}
								ok = ok || [3]int{cx, cy, cz}[s.Axis] == layer && !w.Covers(wx+n[0], wy+n[1], wz+n[2])
							}
							if !ok {
								fail("the %v at %d, %d, %d has lost the cube %d, %d, %d, which is not in the outermost layer of a side that can be seen", w.At(wx, wy, wz), wx, wy, wz, cx, cy, cz)
							}
						}
					}
				}
				for _, pl := range b.Places() {
					p := in.Pieces.Piece(pl.Piece)
					if p == nil {
						fail("the block at %d, %d, %d places %q, which is not in data/pieces", wx, wy, wz, pl.Piece)
						continue
					}
					for py := 0; py < p.Size[1]; py++ {
						for pz := 0; pz < p.Size[2]; pz++ {
							for px := 0; px < p.Size[0]; px++ {
								if p.At(px, py, pz) == detail.Empty {
									continue
								}
								voxels++
								v := pl.Voxel(p.Anchor, px, py, pz)
								if !empty(v) {
									fail("%q of the block at %d, %d, %d has a voxel in solid matter, at voxel %v (block %d, %d, %d, %v)", pl.Piece, wx, wy, wz, v, v[0]>>4, v[1]>>4, v[2]>>4, w.At(v[0]>>4, v[1]>>4, v[2]>>4))
								}
								if p.Passable {
									continue
								}
								// Within one small cube (two voxels) of a
								// whole block.
								near := false
								for i := range detail.Sides {
									n := detail.Sides[i].Normal
									for step := 0; step <= 2 && !near; step++ {
										q := [3]int{v[0] + n[0]*step, v[1] + n[1]*step, v[2] + n[2]*step}
										near = w.Covers(q[0]>>4, q[1]>>4, q[2]>>4)
									}
								}
								if !near {
									fail("%q of the block at %d, %d, %d cannot be passed through, and its voxel %v is more than a small cube from any whole block", pl.Piece, wx, wy, wz, v)
								}
							}
						}
					}
				}
			}
		}
	}
	if bad > 8 {
		t.Errorf("and %d more", bad-8)
	}
	return blocks, gone, voxels
}

// Every package-level name of a recipe's file begins with the recipe's
// name: the file's name up to its first underscore (house.go and
// house_baker.go are "house"). Only kit.go, the architect's, declares
// names without one. So two builders, each with a file of their own,
// never declare one name, and their branches build when they meet.
func TestEveryNameHasItsRecipesPrefix(t *testing.T) {
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no files: %v", err)
	}
	checked := 0
	for _, name := range files {
		base := strings.TrimSuffix(name, ".go")
		if strings.HasSuffix(base, "_test") || base == "kit" || base == "doc" {
			continue
		}
		prefix, _, _ := strings.Cut(base, "_")
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		check := func(id *ast.Ident) {
			checked++
			if id.Name != "_" && !strings.HasPrefix(strings.ToLower(id.Name), prefix) {
				t.Errorf("%s: %s does not begin with %q (docs/detail.md, \"Who owns which files\")", fset.Position(id.Pos()), id.Name, prefix)
			}
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.Name != "init" {
					check(d.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						check(spec.Name)
					case *ast.ValueSpec:
						for _, id := range spec.Names {
							check(id)
						}
					}
				}
			}
		}
	}
	if checked < 40 {
		t.Errorf("only %d names were checked: the recipes' files were not found", checked)
	}
}

// OWNERS is the table of docs/detail.md, "Who owns which blocks": each
// block type that is dressed has one recipe, and so one owner. A builder
// who registers a block type adds its row here and in the doc, in the
// same change; a type in two rows cannot be written, and a type
// registered without a row fails this test. The architect merges the
// rows.
var kitBlockOwners = map[world.BlockID]string{
	world.KeepStone:     "stone",
	world.KeepStoneDark: "stone",
	world.KeepStonePale: "stone",
	world.LitWindow:     "stone",
	world.Timber:        "timber",
	world.Plaster:       "plaster",
	world.RoofTile:      "rooftile",
	world.Slate:         "rooftile",
	world.Planks:        "planks",
	world.Brick:         "builds",
	world.Stone:         "builds",
	world.Log:           "trees",
	world.Leaves:        "trees",
	world.Flagstone:     "roads_flag",
	world.EmberOre:      "ember_ore",
	world.Grass:         "ground",
	world.Dirt:          "ground",
	world.Sand:          "ground",
}

func TestEveryDressedBlockTypeHasItsOwnerWritten(t *testing.T) {
	got := detail.BlockOwners()
	for b, name := range got {
		if kitBlockOwners[b] != name {
			t.Errorf("%v is dressed by %q and the table of owners says %q: write its row (docs/detail.md, \"Who owns which blocks\")", b, name, kitBlockOwners[b])
		}
	}
	for b, name := range kitBlockOwners {
		if got[b] != name {
			t.Errorf("the table of owners gives %v to %q, and %q dresses it", b, name, got[b])
		}
	}
}

// No block of the Keep is claimed by two places: where two places' boxes
// overlap, each block in both boxes has one claimer at most. Two builders
// whose places meet (a house and the street before it) find it here, not
// in a picture where one of them is missing.
func TestNoTwoPlacesClaimOneBlock(t *testing.T) {
	w, in, _ := stampedKeep(t)
	places := in.Set.Places()
	if len(places) < 20 {
		t.Fatalf("the Keep has %d places, want its houses", len(places))
	}
	pairs, blocks := 0, 0
	for i, a := range places {
		alo, ahi := a.Bounds()
		for _, b := range places[i+1:] {
			blo, bhi := b.Bounds()
			var lo, hi [3]int
			empty := false
			for k := range lo {
				lo[k], hi[k] = max(alo[k], blo[k]), min(ahi[k], bhi[k])
				empty = empty || lo[k] >= hi[k]
			}
			if empty {
				continue
			}
			pairs++
			for x := lo[0]; x < hi[0]; x++ {
				for y := lo[1]; y < hi[1]; y++ {
					for z := lo[2]; z < hi[2]; z++ {
						if w.At(x, y, z) == world.Air {
							continue
						}
						blocks++
						if who := in.Set.Claimers(w, x, y, z); len(who) > 1 {
							t.Fatalf("the %v at %d, %d, %d is claimed by %d places (%v): one block has one place", w.At(x, y, z), x, y, z, len(who), who)
						}
					}
				}
			}
		}
	}
	t.Logf("%d places; %d pairs of boxes overlap, over %d blocks", len(places), pairs, blocks)
}

// kitViews are the fixed places the quads held are counted from, in the
// Keep's plan (blocks east and south of its middle, and up from its
// base): the same for every builder, so a builder's numbers can be laid
// beside another's.
var kitViews = []struct {
	name    string
	x, y, z int
}{
	{"the baker's street", 45, 3, 150},
	{"the weaver's door", 84, 3, 160},
	{"the Hearthyard's middle", 0, 3, 120},
	{"the smith's row", 118, 3, 132},
	{"before the great gate", 0, 3, 215},
	{"the north ward", 0, 35, 30},
}

// kitAllotment is how MaxQuads is shared between the builders, in
// hundredths (docs/detail.md, "The quads, shared"): what is built today
// must fit in the share of the houses and the Keep's stone, from every
// view and at every quality, and the shares sum to no more than the
// whole.
var kitAllotment = map[string]int{
	"houses, and the Keep's stone and roofs (built)": 32,
	"the Keep's outside and its ward buildings":      12,
	"the Hearthyard, roads and bridges":              12,
	"ground, water, trees":                           26,
	"life and light, players' builds":                8,
	"kept free":                                      10,
}

const kitBuiltShare = 32

// What a client holds at a view is every cell within Coarse's reach at
// its level; this counts it as the client does (Policy.LevelAt on
// Cell.Distance, CellMesh.Quads), with the meshers as they are and one
// even light. The whole Keep in sun and lamp light holds a little more.
func TestTheQuadsHeldAtTheViewsFitTheirShare(t *testing.T) {
	if testing.Short() {
		t.Skip("builds every cell round six views at three qualities")
	}
	sum := 0
	for _, share := range kitAllotment {
		sum += share
	}
	if sum > 100 || kitAllotment["houses, and the Keep's stone and roofs (built)"] != kitBuiltShare {
		t.Fatalf("the shares sum to %d hundredths of MaxQuads, want 100 at most", sum)
	}
	w, in, plan := stampedKeep(t)
	// Only what the built share is for: every other builder counts their own
	// recipes against their own share (TestTheTreesFitTheirShareOfTheQuads).
	in.Set = detail.NewSetOf(map[world.BlockID]detail.Recipe{
		world.KeepStone: stone{}, world.KeepStoneDark: stone{}, world.KeepStonePale: stone{}, world.LitWindow: stone{},
		world.Timber: timber{}, world.Plaster: plaster{}, world.RoofTile: rooftile{}, world.Slate: rooftile{}, world.Planks: planks{},
	}, houses(*keepSite(plan))...)
	type built struct {
		cell  detail.Cell
		level detail.Level
	}
	quads := map[built]int{}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
		policy := detail.PolicyFor(q)
		reach := policy.Reach[detail.Coarse]
		for _, v := range kitViews {
			ex, ey, ez := keepMid+v.x, plan.Base()+v.y, keepMid+v.z
			eye := [3]float64{float64(ex) + 0.5, float64(ey) + 0.6, float64(ez) + 0.5}
			lo, hi := detail.CellOf(ex-reach, max(ey-reach, 0), ez-reach), detail.CellOf(ex+reach, min(ey+reach, 511), ez+reach)
			held := 0
			var by [4]int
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
							n = detail.Build(w, in, cell, level).Quads()
							quads[k] = n
						}
						held += n
						by[level] += n
					}
				}
			}
			t.Logf("%-6v %-24s %7d quads held of %7d (%2d%%): full %d, fine %d, coarse %d", q, v.name, held, policy.MaxQuads, held*100/policy.MaxQuads, by[detail.Full], by[detail.Fine], by[detail.Coarse])
			if held*100 > policy.MaxQuads*kitBuiltShare {
				t.Errorf("at %v from %s %d quads are held: over the %d%% of %d that what is built may hold", q, v.name, held, kitBuiltShare, policy.MaxQuads)
			}
		}
	}
}
