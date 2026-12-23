package dress

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The house's recipe is proved on the baker's house of the shipped Keep
// (data/keep/keep.json), stamped into a world as the game stamps it. Its
// doorway is proved on the weaver's house next door: the plan puts the
// baker's chimney in the baker's own doorway (see
// TestTheDoorwayStaysOpenWithItsLeavesBesideIt).

const bakers, weavers = "the baker's house", "the weaver's house"

// HouseBudget is the most quads one house may cost at Full, pieces
// included: docs/detail.md's first target for HOUSE.
const houseBudget = 25_000

// each calls f for every block of a house's box.
func (p *house) each(f func(x, y, z int, s houseSpot)) {
	lo, hi := p.Bounds()
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				f(x, y, z, p.spot(x-p.ox, y-p.oy, z-p.oz))
			}
		}
	}
}

// dressed runs the house's recipe on one of its blocks.
func (p *house) dressed(t *testing.T, w *world.World, x, y, z int) *detail.Block {
	t.Helper()
	c := detail.NewContext(w, x, y, z)
	if !p.Claims(c) {
		t.Fatalf("the house does not claim the %v at %d, %d, %d", c.Block, x-p.ox, y-p.oy, z-p.oz)
	}
	out := detail.NewBlock(x, y, z)
	p.Dress(c, out)
	return out
}

// The recipe works out what each block of a house is for from the plan's
// numbers, as keep.House.spans lays them. Every block it has a use for
// must be the block the Keep stamped there: all of them on the baker's
// and the weaver's houses, and on every other house of the plan all but
// the few the plan itself laid something else over (the roof of the house
// next door, a thing inside a ward building).
func TestTheHouseKnowsItsBlocks(t *testing.T) {
	w, _, plan := stampedKeep(t)
	for _, h := range plan.Yard.Houses {
		p := houseNew(h, *keepSite(plan))
		roles := map[houseRole]int{}
		right, wrong := 0, 0
		p.each(func(x, y, z int, s houseSpot) {
			if s.role == houseRoleNone {
				return
			}
			if got := w.At(x, y, z); got != s.block {
				if wrong++; wrong <= 3 {
					t.Logf("%s: at %d, %d, %d the recipe expects %v for role %d, and the Keep has %v", h.Name, x-p.ox, y-p.oy, z-p.oz, s.block, s.role, got)
				}
				return
			}
			right++
			roles[s.role]++
		})
		most := right / 100
		if h.Name == bakers || h.Name == weavers {
			most = 0
		}
		if wrong > most {
			t.Errorf("%s: %d of the %d blocks the recipe has a use for are not what the Keep stamped", h.Name, wrong, right+wrong)
		}
		want := []houseRole{houseRoleFoot, houseRoleWindow, houseRoleJoist, houseRoleVerge}
		if !h.Stone {
			want = append(want, houseRoleBrace, houseRoleGable)
		}
		if h.Chimney {
			want = append(want, houseRoleChimney)
		}
		for _, r := range want {
			if roles[r] == 0 {
				t.Errorf("%s: no block has role %d", h.Name, r)
			}
		}
	}
}

// The braces of the upper storey are true diagonals: across a panel of
// whole blocks the timber moves over a small cube at a time, not a block
// at a time, and it stands proud of plaster that is set back.
func TestTheBracesAreTrueDiagonals(t *testing.T) {
	w, _, _ := stampedKeep(t)
	p := houseNamed(t, bakers)
	// The second panel of the east wall's upper storey: 5 to 7 along it.
	x := p.ox + p.h.Max[0] + houseJetty - 1
	tall := (p.h.Walls - 1 - p.h.Storey) * detail.Cubes
	wide := 3 * detail.Cubes
	timber := make([][]bool, tall)
	blocks := 0
	for k := 0; k < p.h.Walls-1-p.h.Storey; k++ {
		for a := 5; a <= 7; a++ {
			y, z := p.oy+p.h.Storey+k, p.oz+p.h.Min[1]-houseJetty+a
			if s := p.spot(x-p.ox, y-p.oy, z-p.oz); s.role != houseRoleBrace || s.side != 0 {
				t.Fatalf("the block %d along and %d up the east wall has role %d on side %d, want a braced panel facing east", a, k, s.role, s.side)
			}
			if w.At(x, y, z) == world.Timber {
				blocks++
			}
			b := p.dressed(t, w, x, y, z)
			for j := 0; j < detail.Cubes; j++ {
				row := k*detail.Cubes + j
				if timber[row] == nil {
					timber[row] = make([]bool, wide)
				}
				for i := 0; i < detail.Cubes; i++ {
					switch m := b.Grid.At(7, j, i); m {
					case detail.Timber:
						timber[row][(a-5)*detail.Cubes+i] = true
					case detail.Empty:
						// plaster, set back; behind it is plaster.
						if in := b.Grid.At(6, j, i); in != detail.Plaster && in != detail.PlasterWorn {
							t.Fatalf("behind the gap at %d, %d of the panel is %s", (a-5)*detail.Cubes+i, row, in.Def().Name)
						}
					default:
						t.Fatalf("the panel's face has %s at %d, %d", m.Def().Name, (a-5)*detail.Cubes+i, row)
					}
				}
			}
		}
	}
	if blocks == 0 {
		t.Fatal("the plan laid no brace of whole blocks in this panel: the test looks at the wrong one")
	}
	// Each row of small cubes has a little timber (one or two braces, two
	// cubes wide), and where the first brace is moves at most two cubes
	// from row to row.
	places := map[int]bool{}
	last := -1
	for row, r := range timber {
		n, first := 0, -1
		for u, is := range r {
			if is {
				n++
				if first < 0 {
					first = u
				}
			}
		}
		if n < 2 || n > 4 {
			t.Fatalf("row %d of the panel has %d cubes of timber, want 2 to 4", row, n)
		}
		if last >= 0 && iabs(first-last) > 2 {
			t.Fatalf("the brace jumps from %d to %d at row %d: it is not a diagonal", last, first, row)
		}
		last = first
		places[first] = true
	}
	// A brace of whole blocks is in 3 places across the panel; a true
	// diagonal is in many more.
	if len(places) < 8 {
		t.Errorf("the brace is in only %d places across the panel", len(places))
	}
}

// A window of the house has a dark frame and glass set back (the lit
// window's own recipe), iron bars in the recess, a shutter in the
// plaster's recess either side, and under some a box of flowers.
func TestTheWindowsAreFramedBarredAndShuttered(t *testing.T) {
	w, in, _ := stampedKeep(t)
	p := houseNamed(t, bakers)
	windows, bars, shut, flowers := 0, 0, 0, 0
	p.each(func(x, y, z int, s houseSpot) {
		if s.role != houseRoleWindow {
			return
		}
		b := p.dressed(t, w, x, y, z)
		gx, gy, gz := face(s.side, 3, 3, 0)
		if b.Grid.At(gx, gy, gz) != detail.Empty {
			t.Fatalf("the glass of the window at %d, %d, %d is not set back", x-p.ox, y-p.oy, z-p.oz)
		}
		if gx, gy, gz = face(s.side, 0, 3, 0); b.Grid.At(gx, gy, gz) != detail.TimberDark {
			t.Fatalf("the window at %d, %d, %d has no frame against the wall", x-p.ox, y-p.oy, z-p.oz)
		}
		if s.k != 2 {
			if len(b.Places()) != 0 {
				t.Fatalf("the upper block of a window places %d pieces: the lower one places them all", len(b.Places()))
			}
			return
		}
		windows++
		for _, pl := range b.Places() {
			piece := in.Pieces.Piece(pl.Piece)
			if piece == nil {
				t.Fatalf("a window places %q, which is not in data/pieces", pl.Piece)
			}
			switch {
			case pl.Piece == "house_window_bars":
				bars++
			case pl.Piece == houseShutters[p.style.shutter]:
				shut++
			case piece.Passable:
				flowers++
			default:
				t.Errorf("a window places %q", pl.Piece)
			}
		}
	})
	if windows < 15 {
		t.Fatalf("the baker's house has %d windows, want all of them", windows)
	}
	if bars != windows {
		t.Errorf("%d of %d windows have bars", bars, windows)
	}
	if shut < windows || shut > 2*windows {
		t.Errorf("%d houseShutters for %d windows", shut, windows)
	}
	if flowers == 0 || flowers >= windows {
		t.Errorf("%d of %d windows have a box of flowers, want some and not all", flowers, windows)
	}
}

// The rest of the house's dress: a stone foot laid stone by stone, the
// jetty's joists with a bracket at each post, the barge boards, the
// gable's timbers, the chimney's stones and its cap, and the sign.
func TestTheHouseHasItsStoneFootJoistsGableAndChimney(t *testing.T) {
	w, _, _ := stampedKeep(t)
	p := houseNamed(t, bakers)
	placed := map[string]int{}
	houseGableTimber, gablePlaster := 0, 0
	foot := map[detail.Material]int{}
	p.each(func(x, y, z int, s houseSpot) {
		if s.role == houseRoleNone {
			return
		}
		b := p.dressed(t, w, x, y, z)
		for _, pl := range b.Places() {
			placed[pl.Piece]++
		}
		count := map[detail.Material]int{}
		for b2 := 0; b2 < detail.Cubes; b2++ {
			for a := 0; a < detail.Cubes; a++ {
				cx, cy, cz := face(s.side, a, b2, 0)
				count[b.Grid.At(cx, cy, cz)]++
			}
		}
		at := [3]int{x - p.ox, y - p.oy, z - p.oz}
		switch s.role {
		case houseRoleFoot:
			for m, n := range count {
				foot[m] += n
			}
			if count[detail.Empty] < detail.Cubes {
				t.Fatalf("the foot at %v has no joint set back: its face is %v", at, count)
			}
		case houseRoleJoist:
			// The joists' ends, with gaps between; a beam over them.
			if count[detail.Empty] == 0 || count[detail.Timber] < 24 {
				t.Fatalf("the houseJetty at %v shows no joists: its face is %v", at, count)
			}
		case houseRoleVerge:
			if open(detail.NewContext(w, x, y, z), s.side) && count[detail.TimberDark] != detail.Cubes*detail.Cubes {
				t.Fatalf("the roof's end at %v has no barge board: its face is %v", at, count)
			}
		case houseRoleGable:
			houseGableTimber += count[detail.Timber]
			gablePlaster += count[detail.Empty]
		case houseRoleChimney:
			if b.Grid.Count() != detail.Cubes*detail.Cubes*detail.Cubes {
				t.Fatalf("the chimney at %v is not full blocks", at)
			}
		}
	})
	// Stones of three colours, and between a quarter and three quarters
	// of the face set back: the joints, and some stones.
	all := 0
	for _, n := range foot {
		all += n
	}
	if len(foot) < 4 || 4*foot[detail.Empty] < all || 4*foot[detail.Empty] > 3*all {
		t.Errorf("the foot is not laid stone by stone: its faces are %v", foot)
	}
	if houseGableTimber == 0 || gablePlaster < 10*houseGableTimber/2 {
		t.Errorf("the gables have %d cubes of timber in %d of plaster: want thin timbers across plaster", houseGableTimber, gablePlaster)
	}
	if placed["house_bracket"] < 8 {
		t.Errorf("%d brackets under the houseJetty, want one at each post", placed["house_bracket"])
	}
	if placed["house_chimney_cap"] != 1 {
		t.Errorf("%d chimney caps, want 1", placed["house_chimney_cap"])
	}
	// The baker hangs the bread sign, and what the study has at its
	// front stands there: the bench with the cat on it, the loaves, the
	// basket and the barrel.
	for _, name := range []string{"sign_bread", "bench", "cat_sleeping", "crate_loaves", "basket", "barrel"} {
		if placed[name] != 1 {
			t.Errorf("%d of %s at the baker's house, want 1", placed[name], name)
		}
	}
	if placed[houseSigns[p.style.sign]] != 0 {
		t.Errorf("the baker hangs %d plain houseSigns beside the bread sign", placed[houseSigns[p.style.sign]])
	}
	t.Logf("the baker's house places %v", placed)
}

// A doorway that is open today stays open: nothing is dressed in it. Its
// two leaves stand open before it, as pieces a body passes through, with
// a step and a lantern.
//
// It is proved on the weaver's house. The baker's house has no doorway to
// prove it on: the plan puts its chimney (at the north gable, in the
// middle) in the columns of its north door, so the Keep stamps stone
// there. The recipe sees that from the blocks and places no leaf.
func TestTheDoorwayStaysOpenWithItsLeavesBesideIt(t *testing.T) {
	w, in, _ := stampedKeep(t)
	p := houseNamed(t, weavers)
	placed := map[string]int{}
	doorway := 0
	p.each(func(x, y, z int, s houseSpot) {
		lx, lz := x-p.ox, z-p.oz
		if y-p.oy < 4 && y >= p.oy && p.door(lx, lz) {
			doorway++
			if b := w.At(x, y, z); b != world.Air {
				t.Fatalf("the weaver's doorway has %v in it", b)
			}
			if in.Set.Dresses(w, x, y, z) {
				t.Fatal("a block of the doorway is dressed")
			}
		}
		if s.door == 0 && s.role != houseRoleLintel {
			return
		}
		for _, pl := range p.dressed(t, w, x, y, z).Places() {
			placed[pl.Piece]++
			piece := in.Pieces.Piece(pl.Piece)
			if piece == nil {
				t.Fatalf("%q is not in data/pieces", pl.Piece)
			}
			if !piece.Passable && pl.Piece != "house_doorstep" && s.role != houseRoleWindow {
				t.Errorf("%q by the doorway cannot be passed through", pl.Piece)
			}
		}
	})
	if doorway != 8 {
		t.Fatalf("the weaver's doorway is %d blocks, want 2 wide and 4 high", doorway)
	}
	if n := placed["house_door_a"] + placed["house_door_b"]; n != 8 {
		t.Errorf("%d blocks of door leaf, want two leaves of four", n)
	}
	if placed["house_doorstep"] != 2 || placed["house_lantern"] != 1 {
		t.Errorf("by the door: %v, want a step before each column and one lantern", placed)
	}
	for _, name := range []string{"house_door_a", "house_door_b", "house_lantern"} {
		if !in.Pieces.Piece(name).Passable {
			t.Errorf("%s is not passable: it stands where a keeper walks", name)
		}
	}

	// The baker's doorway is walled up by its own chimney, in the plan.
	baker := houseNamed(t, bakers)
	leaves := 0
	baker.each(func(x, y, z int, s houseSpot) {
		if s.door == 0 || w.At(x, y, z) != s.block {
			return
		}
		for _, pl := range baker.dressed(t, w, x, y, z).Places() {
			if pl.Piece == "house_door_a" || pl.Piece == "house_door_b" || pl.Piece == "house_doorstep" {
				leaves++
			}
		}
	})
	stone := 0
	for a := baker.doorA0; a <= baker.doorA1; a++ {
		if w.At(baker.ox+baker.h.Min[0]+a, baker.oy+1, baker.oz+baker.h.Min[1]) == world.KeepStone {
			stone++
		}
	}
	if stone != 2 {
		t.Errorf("the baker's doorway has stone in %d of its columns: the plan changed, prove the door on the baker's house now", stone)
	} else if leaves != 0 {
		t.Errorf("the baker's doorway is full of chimney, and %d door pieces are placed by it", leaves)
	}
}

// Rule 3 and rule 4 of docs/detail.md, on every block of the baker's
// house and on the weaver's door: no cube is taken but from the outermost
// layer of a side that can be seen, no piece stands in solid matter, and
// a piece that cannot be passed through stays within a small cube of a
// whole block.
func TestTheHouseStaysWithinItsDepth(t *testing.T) {
	w, in, _ := stampedKeep(t)
	for _, name := range []string{bakers, weavers} {
		p := houseNamed(t, name)
		lo, hi := p.Bounds()
		var blocks, gone, voxels int
		for _, c := range cellsOf(lo, hi) {
			b, g, v := checkDepth(t, w, in, c, func(x, y, z int) bool {
				return x >= lo[0] && x < hi[0] && y >= lo[1] && y < hi[1] && z >= lo[2] && z < hi[2]
			})
			blocks, gone, voxels = blocks+b, gone+g, voxels+v
		}
		if blocks < 1500 || gone < 20_000 || voxels < 5_000 {
			t.Errorf("%s: only %d blocks, %d cubes taken and %d voxels of pieces were looked at", name, blocks, gone, voxels)
		}
		t.Logf("%s: %d dressed blocks, %d small cubes taken, %d voxels of pieces: all within the depth allowed", name, blocks, gone, voxels)
	}
}

// build makes the detail of every cell of a house.
func (p *house) build(w *world.World, in detail.Inputs, level detail.Level) []*detail.CellMesh {
	lo, hi := p.reach()
	var out []*detail.CellMesh
	for _, c := range cellsOf(lo, hi) {
		out = append(out, detail.Build(w, in, c, level))
	}
	return out
}

// The same world gives the same house, quad for quad: on a second build,
// and in a second world stamped and set up from nothing.
func TestTheHouseIsTheSameEveryTime(t *testing.T) {
	w, in, plan := stampedKeep(t)
	p := houseNamed(t, bakers)
	first := p.build(w, in, detail.Full)
	quads := 0
	for _, m := range first {
		quads += m.Quads()
	}
	if quads < 10_000 { // 334,386 before the meshers joined faces, about 50,000 since
		t.Fatalf("the baker's house is %d quads: nothing to compare", quads)
	}
	if !reflect.DeepEqual(first, p.build(w, in, detail.Full)) {
		t.Fatal("two builds of the baker's house differ")
	}
	w2 := new(world.World)
	plan.Stamp(w2, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	in2 := detail.Inputs{Set: detail.NewSet(keepSite(plan)), Pieces: in.Pieces}
	if !reflect.DeepEqual(first, p.build(w2, in2, detail.Full)) {
		t.Fatal("the baker's house differs in a second world with the same Keep")
	}
}

// The face budget. docs/detail.md gives HOUSE 25,000 quads a house at
// Full, pieces included, and every shell detail.ShellBudget quads a side
// that can be seen, as the mean over a cell.
//
// Those are budgets after joining, and the meshers that join (MESHER's
// shell, PIECES's pieces) are not merged: today's draw one quad for every
// face of every cube and voxel, and no recipe can hold a budget with
// them. So the budgets are held here on the quads joined as
// internal/mesh/join.go joins (joined), under one even light. What the
// meshers of today draw is logged beside it.
func TestTheHouseIsInItsBudget(t *testing.T) {
	w, in, _ := stampedKeep(t)
	p := houseNamed(t, bakers)
	lo, hi := p.reach()
	for _, level := range []detail.Level{detail.Full, detail.Fine, detail.Coarse} {
		var shell, pieces, shellNow, piecesNow, missing int
		for _, m := range p.build(w, in, level) {
			s, pc := inBox(m.Cell, m.Shell, lo, hi), inBox(m.Cell, m.Pieces, lo, hi)
			shellNow, piecesNow = shellNow+len(s), piecesNow+len(pc)
			shell, pieces = shell+joined(s), pieces+joined(pc)
			missing += m.Missing
			if m.Faces == 0 {
				continue
			}
			if n := joined(m.Shell); n > detail.ShellBudget[level]*m.Faces {
				t.Errorf("at %v the cell %v has %d shell quads joined for %d sides seen: over the budget of %d a side", level, m.Cell, n, m.Faces, detail.ShellBudget[level])
			}
		}
		t.Logf("the baker's house at %v: %d quads joined (shell %d, pieces %d); as the meshers are now %d (shell %d, pieces %d)", level, shell+pieces, shell, pieces, shellNow+piecesNow, shellNow, piecesNow)
		if missing != 0 {
			t.Errorf("at %v %d placed pieces are not in data/pieces", level, missing)
		}
		if shell+pieces > houseBudget {
			t.Errorf("at %v the baker's house is %d quads joined: over the budget of %d", level, shell+pieces, houseBudget)
		}
		if level == detail.Coarse && pieces != 0 {
			t.Errorf("at 12 cm the house has %d quads of pieces", pieces)
		}
	}
}

// No two houses of the Keep match: each name picks its own shutters,
// braces, gable, flowers, sign and ivy.
func TestNoTwoHousesMatch(t *testing.T) {
	_, _, plan := stampedKeep(t)
	seen := map[houseStyle]string{}
	kinds := map[int]bool{}
	for _, h := range plan.Yard.Houses {
		s := houseStyleOf(h.Name)
		if s != houseStyleOf(h.Name) {
			t.Fatalf("%s: its style is not the same twice", h.Name)
		}
		s.seed = 0 // the seed alone is not a look
		if other, ok := seen[s]; ok {
			t.Errorf("%s and %s have the same style: %+v", h.Name, other, s)
		}
		seen[s] = h.Name
		kinds[s.shutter] = true
	}
	if len(kinds) < 4 {
		t.Errorf("the Keep's houses have houseShutters of %d colours, want most of the %d", len(kinds), len(houseShutters))
	}
	// And it shows: the baker's and the weaver's place different pieces.
	w, _, _ := stampedKeep(t)
	pieces := func(name string) map[string]bool {
		p := houseNamed(t, name)
		out := map[string]bool{}
		p.each(func(x, y, z int, s houseSpot) {
			if s.role != houseRoleNone && w.At(x, y, z) == s.block {
				for _, pl := range p.dressed(t, w, x, y, z).Places() {
					out[pl.Piece] = true
				}
			}
		})
		return out
	}
	if a, b := pieces(bakers), pieces(weavers); reflect.DeepEqual(a, b) {
		t.Errorf("the baker's and the weaver's houses place the same pieces: %v", a)
	}
}

// What stands before a house and its trade's sign are in data/pieces,
// and a keeper can walk through each.
func TestWhatStandsBeforeAHouseIsShipped(t *testing.T) {
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range houseProps() {
		if p := lib.Piece(name); p == nil {
			t.Errorf("%s is not in data/pieces", name)
		} else if !p.Passable {
			t.Errorf("%s stands where a keeper walks and cannot be passed through", name)
		}
	}
	// Each house that has something of its own is a house of the plan,
	// and the baker's, the study's front, has its whole kit.
	_, _, plan := stampedKeep(t)
	known := map[string]bool{}
	for _, h := range plan.Yard.Houses {
		known[h.Name] = true
	}
	for name, own := range houseOwns {
		if !known[name] {
			t.Errorf("%q is furnished and is not a house of the Keep's plan", name)
		}
		if own.sign != "" && lib.Piece(own.sign) == nil {
			t.Errorf("%s: its sign %s is not in data/pieces", name, own.sign)
		}
	}
	if own := houseOwns[bakers]; own.sign != "sign_bread" || len(own.kit) != 4 {
		t.Errorf("the baker's house has the sign %q and %d columns of things, want the loaf and 4", own.sign, len(own.kit))
	}
}

// Every piece the house may place is in data/pieces, and only the pieces
// that lie against the wall cannot be passed through.
func TestTheHousesPiecesAreShipped(t *testing.T) {
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	solid := map[string]bool{"house_window_bars": true, "house_doorstep": true}
	for _, s := range houseShutters {
		solid[s] = true
	}
	for _, name := range housePieces() {
		p := lib.Piece(name)
		if p == nil {
			t.Errorf("%s is not in data/pieces", name)
			continue
		}
		if p.Passable == solid[name] {
			t.Errorf("%s: passable is %v", name, p.Passable)
		}
		if p.Anchor != [3]int{} {
			t.Errorf("%s: its anchor is %v; put needs it at the lowest corner", name, p.Anchor)
		}
	}
}

// A block of a house that was changed is no longer the house's: it falls
// to its type's recipe, and one that has lost pieces to today's drawing.
func TestAChangedBlockIsNoLongerTheHouses(t *testing.T) {
	_, _, plan := stampedKeep(t)
	w := new(world.World)
	plan.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	set := detail.NewSet(keepSite(plan))
	p := houseNamed(t, bakers)
	// A block of a braced panel on the east wall.
	x, y, z := p.ox+p.h.Max[0], p.oy+p.h.Storey+2, p.oz+p.h.Min[1]-houseJetty+6
	if r, _ := set.For(w, x, y, z); r == nil || r.Name() != "house" {
		t.Fatalf("the brace at %d, %d, %d is not the house's", x, y, z)
	}
	was := w.At(x, y, z)
	w.Set(x, y, z, world.KeepStone)
	if r, _ := set.For(w, x, y, z); r == nil || r.Name() != "stone" {
		t.Errorf("a brace changed to stone is dressed by %v, want the stone's recipe", r)
	}
	w.Set(x, y, z, was)
	if r, _ := set.For(w, x, y, z); r == nil || r.Name() != "house" {
		t.Errorf("the brace put back is dressed by %v, want the house's", r)
	}
	w.Carve(x, y, z, func(sx, sy, sz int) bool { return sx == 7 && sy == 7 && sz == 7 })
	if r, _ := set.For(w, x, y, z); r != nil {
		t.Errorf("a block that has lost a cube is dressed by %s, want today's drawing", r.Name())
	}
}
