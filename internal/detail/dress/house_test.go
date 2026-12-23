package dress

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The house's recipe is proved on the baker's and the weaver's houses of
// the shipped Keep (data/keep/keep.json), stamped into a world as the game
// stamps it, and in house_folk_test.go on every timber house.

const bakers, weavers = "the baker's house", "the weaver's house"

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
		want := []houseRole{houseRoleFoot, houseRoleWindow, houseRoleJoist}
		if h.Stone {
			want = append(want, houseRoleVerge)
		} else {
			want = append(want, houseRoleBrace, houseRoleGable, houseRolePanel, houseRolePost, houseRoleRoof)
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
