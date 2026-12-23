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

// What the trees may hold of MaxQuads, in hundredths. In the Keep they
// have their part of the 26 that ground, water and trees share. Deep in a
// wood there is no house, no hall and no street, so the 56 of those are
// free, and the trees may take more (docs/trees.md, "What it costs").
const (
	treesShare     = 16
	treesWoodShare = 36
)

// treesViews are the places the trees are counted from: the two thickest
// woods found, a new keeper's own hearth, and the foot of the old oak.
var treesViews = []struct {
	name  string
	x, z  int
	share int
}{
	{"the Heartwood", 896, 1300, treesWoodShare},
	{"player 1's hearth", 896, 1498, treesShare},
	{"the mouse's wood", 881, 1405, treesWoodShare},
	{"the old oak", 856, 1062, treesShare},
}

var treesLand struct {
	once sync.Once
	land worldgen.Land
	w    *world.World
	site *detail.Site
	lib  *detail.Library
	err  error
}

// treesWorld gives the land of seed 1 for one player, made once, and the
// inputs that dress it with the trees alone.
func treesWorld(t testing.TB) (worldgen.Land, *world.World, detail.Inputs) {
	t.Helper()
	l := &treesLand
	l.once.Do(func() {
		l.land = worldgen.New(1, 1)
		l.w = l.land.Generate()
		x, y, z := l.land.KeepOrigin()
		l.site = &detail.Site{Plan: keep.MustShipped(), X: x, Y: y, Z: z}
		l.lib, l.err = detail.ShippedPieces()
	})
	if l.err != nil {
		t.Fatal(l.err)
	}
	set := detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Log: trees{}, world.Leaves: trees{}}, treesPlaces(*l.site)...)
	return l.land, l.w, detail.Inputs{Set: set, Pieces: l.lib}
}

// What a client holds for the trees alone, from each view and at every
// quality, fits their share.
func TestTheTreesFitTheirShareOfTheQuads(t *testing.T) {
	if testing.Short() {
		t.Skip("builds every cell of leaves round four views at three qualities")
	}
	land, w, in := treesWorld(t)
	type built struct {
		cell  detail.Cell
		level detail.Level
	}
	made := map[built]*detail.CellMesh{}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
		policy := detail.PolicyFor(q)
		reach := policy.Reach[detail.Coarse]
		for _, v := range treesViews {
			ey := treesTop(land, w, v.x, v.z)
			eye := [3]float64{float64(v.x) + 0.5, float64(ey) + 3.2, float64(v.z) + 0.5}
			var shell, pieces, faces [4]int
			held := 0
			for _, cell := range cellsOf([3]int{v.x - reach, max(ey-reach, 0), v.z - reach}, [3]int{v.x + reach, min(ey+reach, world.WorldSizeY), v.z + reach}) {
				level := policy.LevelAt(cell.Distance(eye), detail.Plain)
				if level == detail.Plain {
					continue
				}
				k := built{cell, level}
				m, ok := made[k]
				if !ok {
					m = detail.Build(w, in, cell, level)
					made[k] = m
				}
				held += m.Quads()
				shell[level] += m.Quads() - len(m.Pieces)
				pieces[level] += len(m.Pieces)
				faces[level] += m.Faces
			}
			t.Logf("%-6v %-18s %7d quads of %7d (%2d%%): shell %v pieces %v sides %v", q, v.name, held, policy.MaxQuads, held*100/policy.MaxQuads, shell[1:], pieces[1:], faces[1:])
			if held*100 > policy.MaxQuads*v.share {
				t.Errorf("at %v from %s the trees hold %d quads: over their %d%% of %d", q, v.name, held, v.share, policy.MaxQuads)
			}
		}
	}
}

// treesTop gives the height of the ground in a column, under any leaves.
func treesTop(land worldgen.Land, w *world.World, x, z int) int {
	for y := w.Ceiling(x, z) - 1; y > 0; y-- {
		if b := w.At(x, y, z); b != world.Air && b != world.Leaves && b != world.Log {
			return y + 1
		}
	}
	return land.Ground(x, z)
}

func TestTheTreesKeepTheRulesOfARecipe(t *testing.T) {
	checkRecipe(t, world.Log)
	checkRecipe(t, world.Leaves)
}

// treesTrunks lists the feet of the wild trees in a box of the land: a log
// on soil with more trunk over it, standing free.
func treesTrunks(w *world.World, x0, z0, x1, z1 int) (out [][3]int) {
	for z := z0; z < z1; z++ {
		for x := x0; x < x1; x++ {
			for y := w.Ceiling(x, z) - 1; y > 0; y-- {
				if w.At(x, y, z) == world.Log && treesSoil(w.At(x, y-1, z)) {
					out = append(out, [3]int{x, y, z})
					break
				}
			}
		}
	}
	return out
}

// A wood of the real land, cell by cell: two builds are the same, every
// piece is there, every cube that is gone is from the outermost layer of a
// side that can be seen, and no voxel of a piece is in solid matter.
func TestAWoodIsSoundAndTheSameEveryTime(t *testing.T) {
	_, w, in := treesWorld(t)
	kinds := map[string]int{}
	for _, cell := range cellsOf([3]int{864, 192, 1296}, [3]int{912, 256, 1344}) {
		m := detail.Build(w, in, cell, detail.Full)
		if m.Blocks == 0 {
			continue
		}
		if m.Missing != 0 {
			t.Errorf("cell %v names %d pieces that are not in data/pieces", cell, m.Missing)
		}
		if !reflect.DeepEqual(m, detail.Build(w, in, cell, detail.Full)) {
			t.Errorf("two builds of cell %v differ", cell)
		}
		checkDepth(t, w, in, cell, func(x, y, z int) bool {
			// A bough's block and a toadstool's may meet the slope beside
			// them; what may not is counted here, piece by piece.
			r, c := in.Set.For(w, x, y, z)
			b := detail.NewBlock(x, y, z)
			r.Dress(c, b)
			for _, pl := range b.Places() {
				kinds[pl.Piece]++
			}
			return true
		})
	}
	t.Logf("%v", kinds)
	for _, name := range []string{"trees_root_a", "trees_root_b", "trees_flare", "trees_bough", "trees_toadstools", "trees_shelf", "keepext_ivy_spray"} {
		if kinds[name] == 0 {
			t.Errorf("no %s in the Heartwood", name)
		}
	}
}

// One tree in nine or so is a mouse's home: its door is at the foot, on
// the ground, and its windows are up the same side.
func TestAMouseHasItsDoorAndItsWindows(t *testing.T) {
	_, w, in := treesWorld(t)
	trunks := treesTrunks(w, 780, 1240, 1010, 1560)
	doors, windows := 0, 0
	for _, f := range trunks {
		for y := f[1]; w.At(f[0], y, f[2]) == world.Log; y++ {
			r, c := in.Set.For(w, f[0], y, f[2])
			if r == nil {
				continue
			}
			b := detail.NewBlock(f[0], y, f[2])
			r.Dress(c, b)
			for _, pl := range b.Places() {
				switch pl.Piece {
				case "trees_mouse_door":
					doors++
					if doors <= 6 {
						t.Logf("a mouse's door at %v, side %d", f, treesDoor(f[0], f[2]))
					}
					n := detail.Sides[treesDoor(f[0], f[2])].Normal
					if y != f[1] || !w.Covers(f[0]+n[0], y-1, f[2]+n[2]) {
						t.Errorf("the door of the tree at %v is not on the ground", f)
					}
				case "trees_mouse_window":
					windows++
					if treesDoor(f[0], f[2]) < 0 {
						t.Errorf("the tree at %v has a window and no door", f)
					}
				}
			}
		}
	}
	t.Logf("%d trees, %d doors, %d windows", len(trunks), doors, windows)
	if doors*18 < len(trunks) || doors*5 > len(trunks) || windows < doors/2 {
		t.Errorf("%d doors and %d windows in %d trees: want about one door in nine, and windows", doors, windows, len(trunks))
	}
}

// A log that people built with grows nothing where it would be in the way:
// posts of a doorway in a wall, a post on planks or stone, a beam.
func TestBuiltLogsGrowNoRoots(t *testing.T) {
	const x, y, z = 900, 100, 900
	places := func(w *world.World, bx, by, bz int) []detail.Placement {
		b := detail.NewBlock(bx, by, bz)
		trees{}.Dress(detail.NewContext(w, bx, by, bz), b)
		return b.Places()
	}
	lawn := func(under world.BlockID) *world.World {
		w := new(world.World)
		for dz := -4; dz <= 4; dz++ {
			for dx := -4; dx <= 4; dx++ {
				w.Set(x+dx, y-1, z+dz, under)
			}
		}
		return w
	}
	post := func(w *world.World, bx, bz int) {
		for h := 0; h < 4; h++ {
			w.Set(bx, y+h, bz, world.Log)
		}
	}
	w := lawn(world.Grass)
	post(w, x, z)
	if len(places(w, x, y, z)) == 0 {
		t.Error("a trunk that stands free on grass has no roots")
	}
	for _, wall := range []world.BlockID{world.Log, world.Planks, world.Plaster, world.KeepStone} {
		w := lawn(world.Grass)
		// A wall along x with a doorway one block wide between two posts.
		post(w, x-1, z)
		post(w, x+1, z)
		for h := 0; h < 4; h++ {
			w.Set(x-2, y+h, z, wall)
			w.Set(x+2, y+h, z, wall)
		}
		w.Set(x, y+3, z, world.Log)
		for h := 0; h < 3; h++ {
			for _, bx := range []int{x - 1, x + 1} {
				if got := places(w, bx, y+h, z); len(got) != 0 {
					t.Errorf("%v wall: the door post at height %d places %v", wall, h, got)
				}
			}
		}
	}
	for _, under := range []world.BlockID{world.Planks, world.KeepStone, world.Flagstone} {
		w := lawn(under)
		post(w, x, z)
		if got := places(w, x, y, z); len(got) != 0 {
			for _, pl := range got {
				if strings.HasPrefix(pl.Piece, "trees_root") || pl.Piece == "trees_flare" || pl.Piece == "trees_mouse_door" {
					t.Errorf("a post on %v places %s", under, pl.Piece)
				}
			}
		}
	}
}

// Nothing of the trees stands in a doorway of the Keep's houses, or in
// the two columns before it.
func TestNoTreeStandsInADoorway(t *testing.T) {
	w, in, plan := stampedKeep(t)
	base := plan.Base()
	near := map[[3]int]string{}
	for _, h := range plan.Yard.Houses {
		for x := h.Min[0] - 1; x <= h.Max[0]; x++ {
			for z := h.Min[1] - 1; z <= h.Max[1]; z++ {
				if !h.DoorAt(x, z) {
					continue
				}
				for d := -2; d <= 2; d++ {
					for y := 0; y < 4; y++ {
						for _, at := range [][2]int{{x + d, z}, {x, z + d}} {
							near[[3]int{keepMid + at[0], base + h.Base + y, keepMid + at[1]}] = h.Name
						}
					}
				}
			}
		}
	}
	if len(near) < 100 {
		t.Fatalf("only %d blocks of doorways found", len(near))
	}
	for _, cell := range cellsOf([3]int{keepMid - 170, base - 2, keepMid - 60}, [3]int{keepMid + 170, base + 60, keepMid + 230}) {
		o := cell.Origin()
		for i := 0; i < detail.CellSize*detail.CellSize*detail.CellSize; i++ {
			x, y, z := o[0]+i%16, o[1]+i/16%16, o[2]+i/256
			if b := w.At(x, y, z); b != world.Log && b != world.Leaves {
				continue
			}
			r, c := in.Set.For(w, x, y, z)
			if r == nil {
				continue
			}
			b := detail.NewBlock(x, y, z)
			r.Dress(c, b)
			for _, pl := range b.Places() {
				treesEach(in, pl, func(v [3]int) bool {
					if h, bad := near[[3]int{v[0] >> 4, v[1] >> 4, v[2] >> 4}]; bad {
						t.Errorf("%s of the %v at %d, %d, %d stands in the doorway of %s", pl.Piece, w.At(x, y, z), x, y, z, h)
						return false
					}
					return true
				})
			}
		}
	}
}

// treesEach calls f for every voxel of a placed piece, in the world's
// voxels, until f says to stop.
func treesEach(in detail.Inputs, pl detail.Placement, f func(v [3]int) bool) {
	p := in.Pieces.Piece(pl.Piece)
	if p == nil {
		return
	}
	for y := 0; y < p.Size[1]; y++ {
		for z := 0; z < p.Size[2]; z++ {
			for x := 0; x < p.Size[0]; x++ {
				if p.At(x, y, z) != detail.Empty && !f(pl.Voxel(p.Anchor, x, y, z)) {
					return
				}
			}
		}
	}
}

// What belongs to a named tree hangs and stands in free air, though it may
// be far from the block that places it: the swing, the lanterns, the
// ladder and the basket. Every one of them is placed, from a block that is
// really there, and a keeper walks under the lanterns.
func TestWhatHangsFromANamedTreeHangsFree(t *testing.T) {
	w, in, plan := stampedKeep(t)
	for _, place := range treesPlaces(*keepSite(plan)) {
		p := place.(*treesNamed)
		for at, list := range p.extras {
			x, y, z := p.ox+at[0], p.oy+at[1], p.oz+at[2]
			r, c := in.Set.For(w, x, y, z)
			if r == nil || r.Name() != "trees_named" {
				t.Errorf("%s: the block at %v that places %s is %v, and not the tree's", p.tree.Name, at, list[0].piece, w.At(x, y, z))
				continue
			}
			b := detail.NewBlock(x, y, z)
			r.Dress(c, b)
			placed := map[string]int{}
			for _, pl := range b.Places() {
				placed[pl.Piece]++
			}
			for _, e := range list {
				if placed[e.piece] == 0 {
					t.Errorf("%s: %s is not placed at %v", p.tree.Name, e.piece, at)
				}
			}
			for _, pl := range b.Places() {
				own := false
				for _, e := range list {
					own = own || e.piece == pl.Piece
				}
				if !own {
					continue
				}
				treesEach(in, pl, func(v [3]int) bool {
					bx, by, bz := v[0]>>4, v[1]>>4, v[2]>>4
					if w.Covers(bx, by, bz) {
						t.Errorf("%s: %s placed at %v is inside the %v at %d, %d, %d from the tree's foot", p.tree.Name, pl.Piece, at, w.At(bx, by, bz), bx-p.ox, by-p.oy, bz-p.oz)
						return false
					}
					if pl.Piece == "trees_lantern" && by-p.oy < 7 {
						t.Errorf("a lantern hangs %d blocks over the ground, want 7 or more", by-p.oy)
						return false
					}
					return true
				})
			}
			// A rope hangs from leaves.
			if list[0].piece == "trees_rope" && (w.At(x, y, z) != world.Leaves || w.At(x, y-1, z) != world.Air) {
				t.Errorf("the rope at %v hangs from %v over %v", at, w.At(x, y, z), w.At(x, y-1, z))
			}
		}
	}
}

// Each named tree is one kind, claims its own logs and leaves and no
// others, and the oak with all that hangs on it keeps to its budget.
func TestTheNamedTreesAreWhole(t *testing.T) {
	w, in, plan := stampedKeep(t)
	places := treesPlaces(*keepSite(plan))
	if len(places) != 5 {
		t.Fatalf("%d named trees, want 5", len(places))
	}
	for _, place := range places {
		p := place.(*treesNamed)
		lo, hi := p.Bounds()
		quads, claimed, roots := 0, 0, 0
		for _, cell := range cellsOf(lo, hi) {
			m := detail.Build(w, in, cell, detail.Full)
			quads += len(inBox(cell, m.Shell, lo, hi)) + len(inBox(cell, m.Pieces, lo, hi))
		}
		for x := lo[0]; x < hi[0]; x++ {
			for y := lo[1]; y < hi[1]; y++ {
				for z := lo[2]; z < hi[2]; z++ {
					if r, c := in.Set.For(w, x, y, z); r != nil && r.Name() == "trees_named" && p.Claims(c) {
						claimed++
						if y == p.oy && p.rootAt(x-p.ox, z-p.oz) > 0 {
							roots++
						}
					}
				}
			}
		}
		t.Logf("%s: %d blocks claimed, %d of roots, %d quads in its box at Full", p.tree.Name, claimed, roots, quads)
		if roots < 9 || claimed < 200 {
			t.Errorf("%s: %d blocks claimed, %d of roots: the plan's tree is not the one the recipe expects", p.tree.Name, claimed, roots)
		}
		if quads > 40_000 {
			t.Errorf("%s holds %d quads, over 40,000", p.tree.Name, quads)
		}
	}
}

// Chop a log out of a trunk, and only the cells near it change; carve one,
// and it is drawn as the plain block at once.
func TestAnEditedTreeFallsBackToPlain(t *testing.T) {
	_, shared, in := treesWorld(t)
	w := treesCopy(shared, [3]int{864, 192, 1296}, [3]int{912, 256, 1344})
	trunks := treesTrunks(w, 876, 1308, 900, 1332)
	if len(trunks) == 0 {
		t.Fatal("no tree in the middle of the copy")
	}
	f := trunks[0]
	at := [3]int{f[0], f[1] + 3, f[2]}
	cells := cellsOf([3]int{864, 192, 1296}, [3]int{912, 256, 1344})
	before := map[detail.Cell]*detail.CellMesh{}
	for _, c := range cells {
		before[c] = detail.Build(w, in, c, detail.Full)
	}
	if r, _ := in.Set.For(w, at[0], at[1], at[2]); r == nil {
		t.Fatal("the trunk is not dressed before the edit")
	}
	w.Set(at[0], at[1], at[2], world.Air)
	near := map[detail.Cell]bool{}
	for _, c := range detail.CellsNear([][3]int{at}) {
		near[c] = true
	}
	changed := false
	for _, c := range cells {
		same := reflect.DeepEqual(before[c], detail.Build(w, in, c, detail.Full))
		if !near[c] && !same {
			t.Errorf("cell %v is not near the edit and changed", c)
		}
		changed = changed || !same
	}
	if !changed {
		t.Error("chopping a log changed nothing")
	}
	for _, y := range []int{at[1] - 1, at[1] + 4} {
		if w.Carve(at[0], y, at[2], func(sx, sy, sz int) bool { return sx+sy+sz == 0 }) == 0 {
			t.Fatal("nothing was chipped")
		}
		if r, _ := in.Set.For(w, at[0], y, at[2]); r != nil {
			t.Errorf("a chipped %v is still dressed by %q", w.At(at[0], y, at[2]), r.Name())
		}
	}
}

// treesCopy copies a box of a world, with two blocks round it, into one of
// its own.
func treesCopy(from *world.World, lo, hi [3]int) *world.World {
	w := new(world.World)
	for x := lo[0] - 2; x < hi[0]+2; x++ {
		for y := lo[1] - 2; y < hi[1]+2; y++ {
			for z := lo[2] - 2; z < hi[2]+2; z++ {
				if b := from.At(x, y, z); b != world.Air {
					w.Set(x, y, z, b)
				}
			}
		}
	}
	return w
}

// The mean colour of what is seen of each kind's log and leaves, by area,
// is within 20 of 255 of the block's own tile, so a tree does not change
// colour in front of a keeper where detail ends.
func TestATreeKeepsItsColourWhereDetailEnds(t *testing.T) {
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []world.BlockID{world.Log, world.Leaves} {
		w, cell := wallCorner(b)
		want := detail.BaseOf(b).Def().RGB
		for kind := range treesOf {
			set := detail.NewSetOf(map[world.BlockID]detail.Recipe{b: treesOnly(kind)})
			m := detail.Build(w, detail.Inputs{Set: set, Pieces: lib}, cell, detail.Fine)
			var sum [3]float64
			area := 0.0
			for _, q := range m.Shell {
				if q.Side == 2 || q.Side == 3 {
					continue
				}
				a := float64(q.W) * float64(q.H)
				area += a
				for i, v := range q.Mat.Def().RGB {
					sum[i] += a * float64(v)
				}
			}
			var got [3]int
			for i := range sum {
				got[i] = int(sum[i]/area + 0.5)
				if iabs(got[i]-int(want[i])) > 20 {
					t.Errorf("%v of kind %s: the mean colour is %v and the tile's %v", b, treesPieceKind[kind], got, want)
					break
				}
			}
			t.Logf("%v, %s: mean %v, tile %v", b, treesPieceKind[kind], got, want)
		}
	}
}

// treesOnly dresses every log and leaf as one kind, for a test.
type treesOnly int

func (treesOnly) Name() string                { return "trees_only" }
func (treesOnly) Claims(*detail.Context) bool { return true }
func (k treesOnly) Dress(c *detail.Context, out *detail.Block) {
	if c.Block == world.Leaves {
		treesLeaves(c, out, int(k))
	} else {
		treesLog(c, out, int(k), treesAxis(c), false)
	}
}
