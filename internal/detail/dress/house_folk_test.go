package dress

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What each of the Keep's 18 timber houses must be: its trade's, whole,
// the same every time, within its budget, and open at the door.

// folkHouses gives every timber house of the plan, in the plan's order.
func folkHouses(t testing.TB) []*house {
	t.Helper()
	_, _, plan := stampedKeep(t)
	var out []*house
	for _, h := range plan.Yard.Houses {
		if !h.Stone {
			out = append(out, houseNew(h, *keepSite(plan)))
		}
	}
	return out
}

// pieces calls f for each piece the house and its roof place.
func (p *house) pieces(f func(own [3]int, it houseItem)) {
	for _, m := range []map[[3]int][]houseItem{p.items, p.roofItems} {
		keys := make([][3]int, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			a, b := keys[i], keys[j]
			return a[0] < b[0] || a[0] == b[0] && (a[1] < b[1] || a[1] == b[1] && a[2] < b[2])
		})
		for _, k := range keys {
			for _, it := range m[k] {
				f(k, it)
			}
		}
	}
}

// voxels calls f for each voxel of an item, in voxels of the world.
func (it houseItem) voxels(p *house, lib *detail.Library, f func(v [3]int)) {
	piece := lib.Piece(it.name)
	pl := detail.Placement{At: [3]int32{int32(it.at[0] + p.ox*detail.Voxels), int32(it.at[1] + p.oy*detail.Voxels), int32(it.at[2] + p.oz*detail.Voxels)}, Turn: uint8(it.turn), Mirror: it.mirror}
	for y := 0; y < piece.Size[1]; y++ {
		for z := 0; z < piece.Size[2]; z++ {
			for x := 0; x < piece.Size[0]; x++ {
				if piece.At(x, y, z) != detail.Empty {
					f(pl.Voxel(piece.Anchor, x, y, z))
				}
			}
		}
	}
}

func TestEveryTimberHouseHasItsTrade(t *testing.T) {
	houses := folkHouses(t)
	if len(houses) != len(houseFolks) {
		t.Errorf("the plan has %d timber houses and %d have a trade", len(houses), len(houseFolks))
	}
	trades := map[string]string{}
	for _, p := range houses {
		if houseFolks[p.h.Name] == nil {
			t.Errorf("%s has no trade", p.h.Name)
			continue
		}
		if other := trades[p.folk.trade]; other != "" {
			t.Errorf("%s and %s are both the %s's", p.h.Name, other, p.folk.trade)
		}
		trades[p.folk.trade] = p.h.Name
		if houseArts[p.folk.trade] == nil {
			t.Errorf("%s has no pictures", p.h.Name)
		}
		if _, ok := houseDyes[p.folk.dye]; !ok {
			t.Errorf("%s: no dye is named %q", p.h.Name, p.folk.dye)
		}
	}
	for trade, art := range houseArts {
		for _, row := range append(art.badge[:], art.brace[:]...) {
			if len(row) != 12 {
				t.Errorf("the %s's picture has the row %q, want 12 letters", trade, row)
			}
		}
		for _, row := range art.badge {
			for _, c := range row {
				if c != '.' && houseInk[c] == detail.Empty {
					t.Errorf("the %s's badge has the letter %c, which has no colour", trade, c)
				}
			}
		}
	}
	// Two houses that stand side by side never share a dye.
	for i, p := range houses {
		for _, q := range houses[i+1:] {
			dx, dz := p.h.Min[0]-q.h.Min[0], p.h.Min[1]-q.h.Min[1]
			if p.folk.dye == q.folk.dye && dx*dx+dz*dz < 25*25 {
				t.Errorf("%s and %s are neighbours and both are %s", p.h.Name, q.h.Name, p.folk.dye)
			}
		}
	}
}

func TestTheHousesKnowTheirPiecesSizes(t *testing.T) {
	_, in, _ := stampedKeep(t)
	for name, want := range houseSizes {
		p := in.Pieces.Piece(name)
		if p == nil {
			t.Errorf("%s is not in data/pieces", name)
			continue
		}
		if p.Size != want.size || p.Anchor != want.anchor {
			t.Errorf("%s: houseSizes says %v, and the file says %v with its anchor at %v", name, want, p.Size, p.Anchor)
		}
		if !p.Passable && name != "house_window_bars" && name != "house_doorstep" {
			t.Errorf("%s stands where a keeper walks and cannot be passed through", name)
		}
	}
}

// Every piece of every house is placed, once, by a block that is dressed;
// none is missing from data/pieces; every piece made for the houses is in
// use; and each house has one brass mouse, that sits on something.
func TestEveryPieceOfTheHousesIsPlacedOnce(t *testing.T) {
	w, in, _ := stampedKeep(t)
	used, want := map[string]bool{}, map[detail.Placement]int{}
	for _, p := range folkHouses(t) {
		mice := 0
		p.pieces(func(own [3]int, it houseItem) {
			used[it.name] = true
			want[detail.Placement{Piece: it.name, At: [3]int32{int32(it.at[0] + p.ox*detail.Voxels), int32(it.at[1] + p.oy*detail.Voxels), int32(it.at[2] + p.oz*detail.Voxels)}, Turn: uint8(it.turn), Mirror: it.mirror}]++
			if it.name == houseMouse || it.name == houseMouse+"_bandaged" {
				mice++
				if !restsOn(w, in.Pieces, p, it) {
					t.Errorf("%s: its mouse stands on nothing", p.h.Name)
				}
			}
		})
		if mice != 1 {
			t.Errorf("%s has %d brass mice, want 1", p.h.Name, mice)
		}
	}
	seen := map[[3]int]bool{}
	for _, p := range folkHouses(t) {
		lo, hi := p.Bounds()
		for y := lo[1]; y < hi[1]; y++ {
			for z := lo[2]; z < hi[2]; z++ {
				for x := lo[0]; x < hi[0]; x++ {
					r, c := in.Set.For(w, x, y, z)
					if at := [3]int{x, y, z}; r == nil || r.Name() != "house" && r.Name() != "house_roof" || seen[at] {
						continue
					} else {
						seen[at] = true
					}
					b := detail.NewBlock(x, y, z)
					r.Dress(c, b)
					for _, pl := range b.Places() {
						if want[pl] > 0 {
							want[pl]--
						} else if pl.Piece != "house_bracket" && pl.Piece != "house_chimney_cap" {
							t.Errorf("the block at %d, %d, %d of the plan places %+v, which is in no house's list", x-p.ox, y-p.oy, z-p.oz, pl)
						}
					}
				}
			}
		}
	}
	for pl, n := range want {
		if n > 0 {
			t.Errorf("%s at %v is never placed: the block that should place it is not dressed", pl.Piece, pl.At)
		}
	}
	for _, name := range in.Pieces.Names() {
		if strings.HasPrefix(name, "hearthfolk_") && !used[name] {
			t.Errorf("%s is in data/pieces and no house places it", name)
		}
	}
}

// restsOn reports whether something is under an item: a block, or a voxel
// of another piece of the house no more than a small cube below it.
func restsOn(w *world.World, lib *detail.Library, p *house, it houseItem) bool {
	foot := map[[2]int]int{}
	it.voxels(p, lib, func(v [3]int) {
		k := [2]int{v[0], v[2]}
		if y, ok := foot[k]; !ok || v[1] < y {
			foot[k] = v[1]
		}
	})
	low := 1 << 30
	for _, y := range foot {
		low = min(low, y)
	}
	rests := false
	for k := range foot {
		rests = rests || w.Covers(k[0]>>4, (low-1)>>4, k[1]>>4)
	}
	p.pieces(func(_ [3]int, o houseItem) {
		if rests || o == it {
			return
		}
		o.voxels(p, lib, func(v [3]int) {
			if y, ok := foot[[2]int{v[0], v[2]}]; ok && y == low && v[1] < low && v[1] >= low-2 {
				rests = true
			}
		})
	})
	return rests
}

// No doorway has anything in it: no block, and no voxel of any piece but
// the step's, from four blocks into the room to six before the front. What
// lies flat (the step, the rug) is walked over.
func TestNoHousesDoorwayHasAnythingInIt(t *testing.T) {
	w, in, _ := stampedKeep(t)
	for _, p := range folkHouses(t) {
		s := &detail.Sides[p.doorSide]
		ax := along(p.doorSide)
		lo, hi := [3]int{p.ox + p.h.Min[0], p.oy, p.oz + p.h.Min[1]}, [3]int{p.ox + p.h.Max[0], p.oy, p.oz + p.h.Max[1]}
		a0, a1 := (lo[ax]+p.doorA0)*detail.Voxels, (lo[ax]+p.doorA1+1)*detail.Voxels
		near := lo[s.Axis] * detail.Voxels
		out := -1
		if s.Normal[s.Axis] > 0 {
			near, out = hi[s.Axis]*detail.Voxels, 1
		}
		open := 0
		for a := p.doorA0; a <= p.doorA1; a++ {
			for y := 0; y < 4; y++ {
				at := lo
				at[ax] += a
				at[1] += y
				if out > 0 {
					at[s.Axis] = hi[s.Axis] - 1
				}
				if w.At(at[0], at[1], at[2]) == world.Air && !in.Set.Dresses(w, at[0], at[1], at[2]) {
					open++
				}
			}
		}
		if open != 8 {
			t.Errorf("%s: %d of the 8 blocks of its doorway are open", p.h.Name, open)
		}
		for _, q := range folkHouses(t) {
			q.pieces(func(_ [3]int, it houseItem) {
				bad := false
				it.voxels(q, in.Pieces, func(v [3]int) {
					d := (v[s.Axis] - near) * out
					bad = bad || v[ax] >= a0 && v[ax] < a1 && d >= -4*detail.Voxels && d < 6*detail.Voxels && v[1] >= p.oy*detail.Voxels+2 && v[1] < (p.oy+4)*detail.Voxels
				})
				if bad {
					t.Errorf("%s: %s of %s stands in the way of its door", p.h.Name, it.name, q.h.Name)
				}
			})
		}
	}
}

// Rules 3 and 4 of docs/detail.md on every timber house: no cube is taken
// but from the outermost layer of an open side, and no voxel of a piece is
// in solid matter. Of the roof's pieces, those at a chimney and where the
// roofs of two neighbours meet run on into the stone or the other roof,
// which hides them.
func TestTheHousesStayWithinTheirDepth(t *testing.T) {
	w, in, _ := stampedKeep(t)
	for _, p := range folkHouses(t) {
		gone := 0
		lo, hi := p.Bounds()
		for i := 0; i < (hi[0]-lo[0])*(hi[1]-lo[1])*(hi[2]-lo[2]); i++ {
			x, y, z := lo[0]+i%(hi[0]-lo[0]), lo[1]+i/(hi[0]-lo[0])/(hi[2]-lo[2]), lo[2]+i/(hi[0]-lo[0])%(hi[2]-lo[2])
			r, c := in.Set.For(w, x, y, z)
			if r == nil || r.Name() != "house" && r.Name() != "house_roof" {
				continue
			}
			b := detail.NewBlock(x, y, z)
			r.Dress(c, b)
			for q := 0; q < detail.Cubes*detail.Cubes*detail.Cubes; q++ {
				at := [3]int{q & 7, q >> 3 & 7, q >> 6}
				if b.Grid.At(at[0], at[1], at[2]) != detail.Empty {
					continue
				}
				gone++
				ok := false
				for k := range detail.Sides {
					s := &detail.Sides[k]
					layer := 0
					if s.Normal[s.Axis] > 0 {
						layer = detail.Cubes - 1
					}
					ok = ok || at[s.Axis] == layer && open(c, k)
				}
				if !ok {
					t.Fatalf("%s: the block at %d, %d, %d of the plan has lost the cube %v, which is not in the outermost layer of an open side", p.h.Name, x-p.ox, y-p.oy, z-p.oz, at)
				}
			}
		}
		if gone < 10_000 {
			t.Errorf("%s: only %d cubes are taken: its plaster is not set back", p.h.Name, gone)
		}
		roof := map[houseItem]bool{}
		for _, items := range p.roofItems {
			for _, it := range items {
				roof[it] = true
			}
		}
		p.pieces(func(_ [3]int, it houseItem) {
			in0, all := map[world.BlockID]int{}, 0
			it.voxels(p, in.Pieces, func(v [3]int) {
				all++
				x, y, z := v[0]>>4, v[1]>>4, v[2]>>4
				if !w.Covers(x, y, z) {
					return
				}
				if r, c := in.Set.For(w, x, y, z); r != nil {
					b := detail.NewBlock(x, y, z)
					r.Dress(c, b)
					if b.Grid.At(v[0]&15>>1, v[1]&15>>1, v[2]&15>>1) == detail.Empty {
						return
					}
				}
				in0[w.At(x, y, z)]++
			})
			if roof[it] {
				delete(in0, world.KeepStone)
				delete(in0, world.RoofTile)
				delete(in0, world.Slate)
			}
			for b, n := range in0 {
				if strings.HasPrefix(it.name, "hearthfolk_barge") || strings.HasPrefix(it.name, "hearthfolk_verge") {
					continue // where two gables meet
				}
				t.Errorf("%s: %d of the %d voxels of %s at %v are in %v", p.h.Name, n, all, it.name, it.at, b)
			}
		})
	}
}

// What stands on the ground stands on ground: grass or the house's floor,
// not in the air, and not on the paving where people walk. (A bench may
// stand on the paving, against the wall.)
func TestWhatStandsAtAHouseStandsOnTheGround(t *testing.T) {
	w, in, _ := stampedKeep(t)
	for _, p := range folkHouses(t) {
		p.pieces(func(_ [3]int, it houseItem) {
			lo, _ := it.box()
			if lo[1] != 0 {
				return
			}
			seen := map[[2]int]bool{}
			it.voxels(p, in.Pieces, func(v [3]int) {
				k := [2]int{v[0] >> 4, v[2] >> 4}
				if v[1] != p.oy*detail.Voxels || seen[k] {
					return
				}
				seen[k] = true
				b := w.At(k[0], p.oy-1, k[1])
				if it.name == "bench" && (b == world.Flagstone || b == world.KeepStoneDark) {
					return
				}
				if b != world.Grass && b != world.Planks && b != world.Dirt {
					t.Errorf("%s: %s stands on %v at %d, %d of the plan", p.h.Name, it.name, b, k[0]-p.ox, k[1]-p.oz)
				}
			})
		})
	}
}

// folkBudget is the most quads one timber house may cost at a level, with
// its pieces and its roof, joined as the meshers join them under one even
// light.
var folkBudget = map[detail.Level]int{detail.Full: 48_000, detail.Fine: 44_000, detail.Coarse: 5_000}

func TestEveryTimberHouseIsInItsBudget(t *testing.T) {
	w, in, _ := stampedKeep(t)
	sum := map[detail.Level]int{}
	for _, p := range folkHouses(t) {
		lo, hi := p.reach()
		for _, level := range []detail.Level{detail.Full, detail.Fine, detail.Coarse} {
			shell, pieces, cells, faces := 0, 0, 0, 0
			for _, m := range p.build(w, in, level) {
				shell += len(inBox(m.Cell, m.Shell, lo, hi))
				pieces += len(inBox(m.Cell, m.Pieces, lo, hi))
				if m.Missing != 0 {
					t.Errorf("%s at %v: %d pieces are not in data/pieces", p.h.Name, level, m.Missing)
				}
				cells += len(m.Shell)
				faces += m.Faces
			}
			// Over the house's cells together: one that holds no more than
			// the foot of a chimney has too few sides to share its cost.
			if cells > detail.ShellBudget[level]*faces {
				t.Errorf("%s at %v: %d shell quads for %d sides seen", p.h.Name, level, cells, faces)
			}
			t.Logf("%-24s %-6v %6d quads: shell %6d, pieces %6d", p.h.Name, level, shell+pieces, shell, pieces)
			sum[level] += shell + pieces
			if shell+pieces > folkBudget[level] {
				t.Errorf("%s at %v is %d quads, over %d", p.h.Name, level, shell+pieces, folkBudget[level])
			}
		}
	}
	t.Logf("all of them: %v", sum)
}

// The same world gives the same houses, quad for quad, on a second build
// and in a second world set up from nothing.
func TestTheTimberHousesAreTheSameEveryTime(t *testing.T) {
	w, in, plan := stampedKeep(t)
	w2 := new(world.World)
	plan.Stamp(w2, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	in2 := detail.Inputs{Set: detail.NewSet(keepSite(plan)), Pieces: in.Pieces}
	for _, p := range folkHouses(t) {
		first := p.build(w, in, detail.Full)
		if !reflect.DeepEqual(first, p.build(w2, in2, detail.Full)) {
			t.Errorf("%s differs in a second world with the same Keep", p.h.Name)
		}
	}
}

// A block of a house that was changed is no longer the house's: its type's
// recipe dresses it, without the house's pieces; and one that has lost a
// cube is drawn plain.
func TestAChangedBlockOfAHouseFallsBack(t *testing.T) {
	_, _, plan := stampedKeep(t)
	w := new(world.World)
	plan.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	set := detail.NewSet(keepSite(plan))
	p := houseNamed(t, bakers)
	roof := p.top(p.slope(0), 9, 4)
	for _, at := range []struct {
		x, y, z  int
		was, now string
	}{
		{p.h.Max[0], p.h.Storey + 2, p.h.Min[1] - houseJetty + 6, "house", "stone"},
		{roof[0], roof[1], roof[2], "house_roof", "stone"},
	} {
		x, y, z := p.ox+at.x, p.oy+at.y, p.oz+at.z
		if r, _ := set.For(w, x, y, z); r == nil || r.Name() != at.was {
			t.Fatalf("the block at %d, %d, %d of the plan is not the %s's", at.x, at.y, at.z, at.was)
		}
		was := w.At(x, y, z)
		w.Set(x, y, z, world.KeepStone)
		if r, _ := set.For(w, x, y, z); r == nil || r.Name() != at.now {
			t.Errorf("a block of the %s changed to stone is dressed by %v, want %s", at.was, r, at.now)
		}
		w.Set(x, y, z, was)
		w.Carve(x, y, z, func(sx, sy, sz int) bool { return sx == 7 && sy == 7 && sz == 7 })
		if r, _ := set.For(w, x, y, z); r != nil {
			t.Errorf("a block of the %s that has lost a cube is dressed by %s, want today's drawing", at.was, r.Name())
		}
	}
}

// A wall's pictures read the right way round to somebody before it,
// whichever way it faces: the braces are the trade's figure and the gable
// its badge, picture for picture.
func TestTheWallsShowTheTradesPictures(t *testing.T) {
	w, _, _ := stampedKeep(t)
	figures, badges := 0, 0
	for _, p := range folkHouses(t) {
		art := houseArts[p.folk.trade]
		// face reads a cube of a wall's outer layer: u from the left of
		// somebody before it.
		type cube struct{ side, u, v int }
		brace, gable := map[cube]detail.Material{}, map[cube]detail.Material{}
		p.each(func(x, y, z int, s houseSpot) {
			if s.role != houseRoleBrace && s.role != houseRoleGable || w.At(x, y, z) != s.block {
				return
			}
			b := p.dressed(t, w, x, y, z)
			for j := 0; j < detail.Cubes; j++ {
				for i := 0; i < detail.Cubes; i++ {
					gx, gy, gz := face(s.side, i, j, 0)
					u := s.a*detail.Cubes + i
					if !turns[s.side].with {
						u = s.n*detail.Cubes - 1 - u
					}
					k := cube{s.side, u, s.k*detail.Cubes + j}
					if s.role == houseRoleBrace {
						brace[k] = b.Grid.At(gx, gy, gz)
					} else {
						gable[k] = b.Grid.At(gx, gy, gz)
					}
				}
			}
		})
		tall := (p.h.Walls - 1 - p.h.Storey) * detail.Cubes
		for _, side := range walls {
			n := p.h.Max[0] - p.h.Min[0] + 2
			if along(side) == 2 {
				n = p.h.Max[1] - p.h.Min[1] + 2
			}
			for a0 := 5; a0+2 <= n-2; a0 += 8 {
				left := a0 * detail.Cubes
				if !turns[side].with {
					left = (n - a0 - 3) * detail.Cubes
				}
				if _, ok := brace[cube{side, left + 1, 4}]; !ok {
					continue // the chimney stands before it
				}
				whole := true
				for row := range art.brace {
					for col := 0; col < 12; col++ {
						m, ok := brace[cube{side, left + 2*col, (tall-32)/2 + 2*(15-row)}]
						if !ok {
							whole = false
							continue
						}
						if (m == detail.Timber) != (art.brace[row][col] == '#') {
							t.Fatalf("%s: the brace on side %d is not the %s's figure at row %d, column %d", p.h.Name, side, p.folk.trade, row, col)
						}
					}
				}
				if whole {
					figures++
				}
			}
			if _, ok := gable[cube{side, n * detail.Cubes / 2, houseBadgeFoot}]; !ok || p.h.Chimney && side == p.stackSide() {
				continue
			}
			badges++
			for row := range art.badge {
				for col := 0; col < 12; col++ {
					want := houseInk[art.badge[row][col]]
					if want == detail.Empty {
						want = p.folk.wash.plain
					}
					if got := gable[cube{side, n*detail.Cubes/2 - 12 + 2*col, houseBadgeFoot + 2*(11-row)}]; got != want {
						t.Fatalf("%s: the badge on side %d has %s at row %d, column %d, want %s", p.h.Name, side, got.Def().Name, row, col, want.Def().Name)
					}
				}
			}
		}
	}
	if figures < 80 || badges != 18*2-8 {
		t.Errorf("only %d figures and %d badges were read", figures, badges)
	}
}

// The roof is one slope: over every column of it there are tiles, up to
// the course the slope has there, and nothing of it is drawn past Fine's
// reach, where the plain block has the courses.
func TestTheRoofsAreOneSlope(t *testing.T) {
	w, in, _ := stampedKeep(t)
	for _, p := range folkHouses(t) {
		top := map[[2]int]int{}
		p.pieces(func(_ [3]int, it houseItem) {
			if strings.HasPrefix(it.name, "hearthfolk_roof_tile_") || strings.HasPrefix(it.name, "hearthfolk_roof_slate_") {
				it.voxels(p, in.Pieces, func(v [3]int) {
					k := [2]int{v[0], v[2]}
					top[k] = max(top[k], v[1]+1)
				})
			}
		})
		for _, side := range p.slopes() {
			s := p.slope(side)
			for i := 0; i < s.deep; i++ {
				for a := 0; a < s.long; a++ {
					at := p.top(s, a, i)
					if p.spot(at[0], at[1], at[2]).role != houseRoleRoof {
						continue // the chimney
					}
					for c := 0; c < houseCourses; c++ {
						var v [3]int
						v[s.ax] = (at[s.ax])*detail.Voxels + 8
						v[s.across] = s.edge*detail.Voxels + s.inner*(16*i+4*c+1)
						if s.inner < 0 {
							v[s.across]--
						}
						got := top[[2]int{v[0] + p.ox*detail.Voxels, v[2] + p.oz*detail.Voxels}] - p.oy*detail.Voxels
						if want := p.houseSurface(4*i + c); got != want && got != want+2 {
							t.Fatalf("%s: the tiles %d along and %d in lie at %d, want %d", p.h.Name, a, 4*i+c, got, want)
						}
					}
				}
			}
		}
		at := p.top(p.slope(p.slopes()[0]), 3, 2)
		if d := in.Set.Dressing(w, p.ox+at[0], p.oy+at[1], p.oz+at[2]); d != detail.DressedNear {
			t.Errorf("%s: its roof is dressed %v, want near only", p.h.Name, d)
		}
	}
}
