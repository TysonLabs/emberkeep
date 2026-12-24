package dress

import (
	"reflect"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The budgets of a hall, in quads as the meshers join them under one even
// light: all of it at Full, and the most the four may hold together at a
// client's eye, in hundredths of Policy.MaxQuads. The ward buildings share
// 12 hundredths with the Keep's outside, and take half.
const (
	fourhallsBudget = 26_000
	fourhallsShare  = 6
)

func fourhallsAll(t testing.TB) []*fourhalls {
	t.Helper()
	_, in, _ := stampedKeep(t)
	var out []*fourhalls
	for _, p := range in.Set.Places() {
		if h, ok := p.(*fourhalls); ok {
			out = append(out, h)
		}
	}
	if len(out) != 4 {
		t.Fatalf("the Keep has %d stone halls, want 4", len(out))
	}
	return out
}

// each calls f for every block of a hall that has a role, in the plan's
// columns and over the hall's floor.
func (p *fourhalls) each(f func(x, y, z int, s *fourhallsSpot)) {
	for y := p.lo[1]; y < p.lo[1]+p.size[1]; y++ {
		for z := p.lo[2]; z < p.lo[2]+p.size[2]; z++ {
			for x := p.lo[0]; x < p.lo[0]+p.size[0]; x++ {
				if s := p.at(x, y, z); s.role != fourhallsNone {
					f(x, y, z, s)
				}
			}
		}
	}
}

func (p *fourhalls) block(t testing.TB, w *world.World, x, y, z int) *detail.Block {
	t.Helper()
	x, y, z = x+p.g.ox, y+p.g.oy, z+p.g.oz
	c := detail.NewContext(w, x, y, z)
	if !p.Claims(c) {
		return nil
	}
	out := detail.NewBlock(x, y, z)
	p.Dress(c, out)
	return out
}

// Every block a hall has a role for is the block the Keep stamped there,
// furniture and all, but where a tower stands in the wall of the library
// and of the chapel.
func TestTheHallsKnowTheirBlocks(t *testing.T) {
	w, in, _ := stampedKeep(t)
	for _, p := range fourhallsAll(t) {
		roles := map[fourhallsRole]int{}
		right, wrong := 0, 0
		p.each(func(x, y, z int, s *fourhallsSpot) {
			wx, wy, wz := x+p.g.ox, y+p.g.oy, z+p.g.oz
			if got := w.At(wx, wy, wz); got != s.block {
				tower := z > p.g.h.Max[1]-10 && (p.kind == fourhallsLibrary && x < p.g.h.Min[0]+4 || p.kind == fourhallsChapel && x > p.g.h.Max[0]-5)
				if got == world.BannerBlue && s.role == fourhallsChart {
					return // the blue square in the map: the model of the Keep stands on it
				} else if !tower {
					t.Errorf("%s: at %d, %d, %d the recipe expects %v (role %d) and the Keep has %v", p.g.h.Name, x, y, z, s.block, s.role, got)
				}
				wrong++
				return
			}
			right++
			roles[s.role]++
			if r, _ := in.Set.For(w, wx, wy, wz); r != nil && r != detail.Recipe(p) {
				t.Errorf("%s: the block at %d, %d, %d is dressed by %q", p.g.h.Name, x, y, z, r.Name())
			}
		})
		for r := fourhallsWall; r <= fourhallsRidge; r++ {
			if roles[r] == 0 {
				t.Errorf("%s: no block has role %d", p.g.h.Name, r)
			}
		}
		t.Logf("%s: %d blocks known, %d of a tower", p.g.h.Name, right, wrong)
	}
}

// The same world gives the same halls, quad for quad, on a second build
// and from recipes made again.
func TestTheHallsAreTheSameEveryTime(t *testing.T) {
	w, in, plan := stampedKeep(t)
	again := detail.Inputs{Set: detail.NewSet(keepSite(plan)), Pieces: in.Pieces}
	for _, p := range fourhallsAll(t) {
		lo, hi := p.Bounds()
		for _, c := range cellsOf(lo, hi) {
			if a, b := detail.Build(w, in, c, detail.Full), detail.Build(w, again, c, detail.Full); !reflect.DeepEqual(a, b) {
				t.Fatalf("%s: two builds of cell %v differ", p.g.h.Name, c)
			}
		}
	}
}

// fourhallsOnly is detail with the four halls' recipe and no other, so
// that every quad is theirs.
func fourhallsOnly(t testing.TB) detail.Inputs {
	_, in, _ := stampedKeep(t)
	var places []detail.Place
	for _, p := range fourhallsAll(t) {
		places = append(places, p)
	}
	return detail.Inputs{Set: detail.NewSetOf(nil, places...), Pieces: in.Pieces}
}

func TestAHallIsWithinItsBudget(t *testing.T) {
	w, _, _ := stampedKeep(t)
	in := fourhallsOnly(t)
	for _, p := range fourhallsAll(t) {
		lo, hi := p.Bounds()
		for _, level := range []detail.Level{detail.Full, detail.Fine, detail.Coarse} {
			shell, pieces, faces, missing := 0, 0, 0, 0
			for _, c := range cellsOf(lo, hi) {
				m := detail.Build(w, in, c, level)
				shell, pieces, faces, missing = shell+len(m.Shell), pieces+len(m.Pieces), faces+m.Faces, missing+m.Missing
			}
			t.Logf("%s at %v: %d sides, %d quads of shell and %d of pieces", p.g.h.Name, level, faces, shell, pieces)
			if missing > 0 {
				t.Errorf("%s: %d pieces are not in data/pieces", p.g.h.Name, missing)
			}
			if n := shell + pieces; n > fourhallsBudget || level == detail.Coarse && n > 0 {
				t.Errorf("%s at %v is %d quads, over the budget of %d (none at Coarse)", p.g.h.Name, level, n, fourhallsBudget)
			}
		}
	}
}

// What a client holds of the halls, at each quality, from the places of
// the ward where most of them is near, fits their share of MaxQuads.
func TestTheHallsFitTheirShareAtEveryQuality(t *testing.T) {
	w, _, plan := stampedKeep(t)
	in := fourhallsOnly(t)
	type built struct {
		cell  detail.Cell
		level detail.Level
	}
	quads := map[built]int{}
	eyes := []struct {
		name string
		x, z int
	}{
		{"in the barracks", -48, 29}, {"in the armoury", 48, 29}, {"in the library", -112, -29}, {"in the chapel", 112, -29},
		{"before the barracks", -28, 30}, {"between barracks and library", -80, 0}, {"the ward's middle", 0, 30},
	}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
		policy := detail.PolicyFor(q)
		for _, e := range eyes {
			eye := [3]float64{keepMid + float64(e.x) + 0.5, float64(plan.Base()) + 35.4, keepMid + float64(e.z) + 0.5}
			held := 0
			for _, p := range fourhallsAll(t) {
				lo, hi := p.Bounds()
				for _, c := range cellsOf(lo, hi) {
					level := policy.LevelAt(c.Distance(eye), detail.Plain)
					if level == detail.Plain {
						continue
					}
					k := built{c, level}
					n, ok := quads[k]
					if !ok {
						n = detail.Build(w, in, c, level).Quads()
						quads[k] = n
					}
					held += n
				}
			}
			t.Logf("%-6v %-28s %6d quads, of a share of %d", q, e.name, held, policy.MaxQuads*fourhallsShare/100)
			if held*100 > policy.MaxQuads*fourhallsShare {
				t.Errorf("at %v %s the halls hold %d quads, over their %d hundredths of %d", q, e.name, held, fourhallsShare, policy.MaxQuads)
			}
		}
	}
}

// voxels calls f for every voxel of a hall's pieces, by the world's
// voxels, with the piece's number.
func (p *fourhalls) voxels(t testing.TB, w *world.World, lib *detail.Library, f func(n int, name string, v [3]int)) (pieces map[string]int) {
	pieces = map[string]int{}
	n := 0
	p.each(func(x, y, z int, s *fourhallsSpot) {
		b := p.block(t, w, x, y, z)
		if b == nil {
			return
		}
		for _, pl := range b.Places() {
			q := lib.Piece(pl.Piece)
			if q == nil {
				t.Fatalf("%q is not in data/pieces", pl.Piece)
			}
			if !q.Passable {
				t.Errorf("%q stands in a hall and a body cannot pass it", pl.Piece)
			}
			pieces[pl.Piece]++
			n++
			for vy := 0; vy < q.Size[1]; vy++ {
				for vz := 0; vz < q.Size[2]; vz++ {
					for vx := 0; vx < q.Size[0]; vx++ {
						if q.At(vx, vy, vz) != detail.Empty {
							f(n, pl.Piece, pl.Voxel(q.Anchor, vx, vy, vz))
						}
					}
				}
			}
		}
	})
	return pieces
}

// fourhallsTucked reports whether a piece may run into a block of b, where
// it is not seen: a quilt's edge is tucked into its bed, and an attic
// window's back is in the slope of the roof.
func fourhallsTucked(piece string, b world.BlockID) bool {
	return strings.HasPrefix(piece, "fourhalls_quilt") && (b == world.Timber || b == world.BannerBlue) ||
		piece == "fourhalls_dormer" && (b == world.Slate || b == world.KeepStone)
}

// No piece stands in solid matter or in another piece, no doorway and no
// room's middle has a piece a keeper would walk through, and every piece
// made for the halls is used.
func TestTheHallsPiecesStandClear(t *testing.T) {
	w, in, _ := stampedKeep(t)
	used := map[string]int{}
	for _, p := range fourhallsAll(t) {
		type owner struct {
			n    int
			name string
		}
		taken := map[[3]int]owner{}
		told := map[string]bool{}
		fail := func(what, a, b string, v [3]int) {
			if k := what + a + b; !told[k] {
				told[k] = true
				t.Errorf("%s: %s %s %s, at voxel %d, %d, %d of the block %d, %d, %d", p.g.h.Name, a, what, b, v[0]&15, v[1]&15, v[2]&15, v[0]>>4-p.g.ox, v[1]>>4-p.g.oy, v[2]>>4-p.g.oz)
			}
		}
		h := &p.g.h
		mx, mz := (h.Min[0]+h.Max[0])/2, (h.Min[1]+h.Max[1])/2
		jamb := map[int]bool{}
		for name, n := range p.voxels(t, w, in.Pieces, func(n int, name string, v [3]int) {
			x, y, z := v[0]>>4-p.g.ox, v[1]>>4-p.g.oy, v[2]>>4-p.g.oz
			if b := w.At(v[0]>>4, v[1]>>4, v[2]>>4); w.Covers(v[0]>>4, v[1]>>4, v[2]>>4) {
				if !fourhallsTucked(name, b) {
					fail("stands in", name, b.String(), v)
				}
			}
			if o, both := taken[v]; both && o.n != n {
				fail("meets", name, o.name, v)
			}
			taken[v] = owner{n, name}
			if y < 4 && y >= 0 && z >= mz-1 && z < mz+1 && !p.room(x, y, z) {
				// The doorway, and the way to it: only a leaf against a jamb.
				if name != "fourhalls_door_leaf" {
					fail("is in the", name, "doorway", v)
				}
				jamb[v[2]-(mz-1+p.g.oz)*16] = true
			}
			if y >= 0 && y < 4 && x >= mx-4 && x < mx+4 && z >= mz-3 && z < mz+4 && p.kind != fourhallsLibrary {
				fail("stands in the", name, "room's middle", v)
			}
		}) {
			used[name] += n
		}
		if len(jamb) == 0 || len(jamb) > 5 {
			t.Errorf("%s: the leaf in the doorway takes %d voxels of its 32, want 5 at most", h.Name, len(jamb))
		}
	}
	for _, name := range in.Pieces.Names() {
		if strings.HasPrefix(name, "fourhalls_") && used[name] == 0 {
			t.Errorf("%s is placed nowhere", name)
		}
	}
	t.Logf("%d kinds of piece: %v", len(used), used)
}

// Rule 3 and rule 4 of docs/detail.md, on every block of the four halls.
func TestTheHallsStayWithinTheirDepth(t *testing.T) {
	w, in, _ := stampedKeep(t)
	for _, p := range fourhallsAll(t) {
		lo, hi := p.Bounds()
		blocks := 0
		for _, c := range cellsOf(lo, hi) {
			b, _, _ := checkDepth(t, w, in, c, func(x, y, z int) bool {
				x, y, z = x-p.g.ox, y-p.g.oy, z-p.g.oz
				for _, q := range p.placed[[3]int{x, y, z}] {
					if fourhallsTucked(q.piece, world.Slate) || fourhallsTucked(q.piece, world.Timber) {
						return false // TestTheHallsPiecesStandClear looks at these
					}
				}
				s := p.at(x, y, z)
				return s != nil && s.role != fourhallsNone
			})
			blocks += b
		}
		if blocks < 3000 {
			t.Errorf("%s: only %d blocks were looked at", p.g.h.Name, blocks)
		}
	}
}

// Nothing is dressed in an open doorway, and both of its leaves stand open
// beside it; a doorway that is filled has none.
func TestTheHallsDoorwaysStayOpen(t *testing.T) {
	_, in, plan := stampedKeep(t)
	w := new(world.World)
	plan.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	leaves := func(p *fourhalls) int {
		return p.voxels(t, w, in.Pieces, func(int, string, [3]int) {})["fourhalls_door_leaf"]
	}
	for _, p := range fourhallsAll(t) {
		h := &p.g.h
		var way [][3]int
		for x := h.Min[0]; x < h.Max[0]; x++ {
			for z := h.Min[1]; z < h.Max[1]; z++ {
				for y := 0; y < 4 && p.g.door(x, z); y++ {
					at := [3]int{x + p.g.ox, y + p.g.oy, z + p.g.oz}
					way = append(way, at)
					if b := w.At(at[0], at[1], at[2]); b != world.Air || in.Set.Dresses(w, at[0], at[1], at[2]) {
						t.Errorf("%s: its doorway has %v in it", h.Name, b)
					}
				}
			}
		}
		if len(way) != 8 {
			t.Fatalf("%s: a doorway of %d blocks, want 8", h.Name, len(way))
		}
		if n := leaves(p); n != 2 {
			t.Errorf("%s: %d leaves at an open doorway, want 2", h.Name, n)
		}
		for _, at := range way {
			w.Set(at[0], at[1], at[2], world.KeepStone)
		}
		if n := leaves(p); n != 0 {
			t.Errorf("%s: %d leaves at a doorway of stone", h.Name, n)
		}
	}
}

// A block that is changed is no longer the hall's, and its pieces go with
// it; a chipped one is drawn as the plain block.
func TestAChangedBlockOfAHallFallsBack(t *testing.T) {
	_, in, plan := stampedKeep(t)
	w := new(world.World)
	plan.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	p := fourhallsAll(t)[0]
	at := func(b [3]int) (x, y, z int) { return b[0] + p.g.ox, b[1] + p.g.oy, b[2] + p.g.oz }
	for _, q := range fourhallsTables[p.kind] {
		x, y, z := at(q.on)
		if r, _ := in.Set.For(w, x, y, z); r != detail.Recipe(p) {
			t.Fatalf("%s: the block at %v under %s is not the hall's", p.g.h.Name, q.on, q.piece)
		}
		was := w.At(x, y, z)
		w.Set(x, y, z, world.Stone)
		if r, _ := in.Set.For(w, x, y, z); r != nil && r.Name() == "fourhalls" {
			t.Errorf("a changed block at %v is still the hall's", q.on)
		}
		w.Set(x, y, z, was)
		// A chip out of it.
		w.Carve(x, y, z, func(sx, sy, sz int) bool { return sx < 2 && sy < 2 && sz < 2 })
		if in.Set.Dresses(w, x, y, z) {
			t.Errorf("a chipped block at %v is still dressed", q.on)
		}
		w.Set(x, y, z, was)
	}
}

// The chapel's windows: every picture is used, and no window has the
// picture of the one beside it.
func TestTheChapelsWindowsDiffer(t *testing.T) {
	p := fourhallsAll(t)[3]
	if p.kind != fourhallsChapel {
		t.Fatalf("the fourth hall is %s", p.g.h.Name)
	}
	seen := map[int]int{}
	last := map[[2]int]int{}
	windows := 0
	p.each(func(x, y, z int, s *fourhallsSpot) {
		if s.block != world.LitWindow || y%2 != 0 {
			return
		}
		side := int(s.side)
		a := x
		if along(side) == 2 {
			a = z
		}
		n := fourhallsPicture(a, y, along(side))
		seen[n]++
		windows++
		k := [2]int{side, y}
		if before, ok := last[k]; ok && before == n {
			t.Errorf("two windows side by side on side %d at %d, %d, %d have picture %d", side, x, y, z, n)
		}
		last[k] = n
	})
	if len(seen) != len(fourhallsGlass) {
		t.Errorf("%d windows show %d of the %d pictures: %v", windows, len(seen), len(fourhallsGlass), seen)
	}
}

// A side that only the sealed room sees is of one material: it is seen by
// nobody and may cost nothing.
func TestTheSealedRoomIsFlat(t *testing.T) {
	w, _, _ := stampedKeep(t)
	for _, p := range fourhallsAll(t) {
		sides := 0
		p.each(func(x, y, z int, s *fourhallsSpot) {
			b := p.block(t, w, x, y, z)
			if b == nil {
				return
			}
			for i := range detail.Sides {
				n := &detail.Sides[i].Normal
				if !p.sealed(x+n[0], y+n[1], z+n[2]) || w.Covers(x+n[0]+p.g.ox, y+n[1]+p.g.oy, z+n[2]+p.g.oz) {
					continue
				}
				sides++
				for u := 0; u < detail.Cubes; u++ {
					for v := 0; v < detail.Cubes; v++ {
						// The outermost edges may be the ward's side too.
						if cx, cy, cz := face(i, u, v, 0); b.Grid.At(cx, cy, cz) != fourhallsFlat {
							t.Fatalf("%s: the side %d of %d, %d, %d in the sealed room has %s", p.g.h.Name, i, x, y, z, b.Grid.At(cx, cy, cz).Def().Name)
						}
					}
				}
			}
		})
		if sides < 2000 {
			t.Errorf("%s: only %d sides look into the sealed room", p.g.h.Name, sides)
		}
	}
}

// TestDrawTheHalls draws the halls from the mesher's own quads, whole and
// cut open (EMBERKEEP_HOUSE_SHOTS). It is not a check: look at it.
func TestDrawTheHalls(t *testing.T) {
	dir := shotsDir(t)
	w, in, _ := stampedKeep(t)
	for _, p := range fourhallsAll(t) {
		lo, hi := p.Bounds()
		var all []drawn
		for _, c := range cellsOf([3]int{lo[0] - 3, lo[1], lo[2] - 3}, [3]int{hi[0] + 3, hi[1] + 5, hi[2] + 3}) {
			all = append(all, quadsOf(w, in, c, detail.Full)...)
		}
		// cut keeps the faces in a box of the plan.
		cut := func(x0, y0, z0, x1, y1, z1 float64) []drawn {
			var out []drawn
			a := [3]float64{x0 + float64(p.g.ox), y0 + float64(p.g.oy), z0 + float64(p.g.oz)}
			b := [3]float64{x1 + float64(p.g.ox), y1 + float64(p.g.oy), z1 + float64(p.g.oz)}
			for _, f := range all {
				ok := true
				for i := range a {
					m := (f.corners[0][i] + f.corners[2][i]) / 2
					ok = ok && m >= a[i] && m <= b[i]
				}
				if ok {
					out = append(out, f)
				}
			}
			return out
		}
		h := &p.g.h
		x0, x1, z0, z1 := float64(h.Min[0]), float64(h.Max[0]), float64(h.Min[1]), float64(h.Max[1])
		name := strings.TrimPrefix(h.Name, "the ")
		mid := [3]float64{float64(p.g.ox) + (x0+x1)/2, float64(p.g.oy) + 21, float64(p.g.oz) + (z0+z1)/2}
		out := 1.0
		if p.g.doorSide == 1 {
			out = -1
		}
		savePNG(t, dir, name+"-out", draw(cut(x0-5, -1, z0-5, x1+5, 52, z1+5), shot{middle: mid, eye: [3]float64{out * 0.85, 0.35, 0.6}, scale: 30, w: 1500, h: 1700}))
		door := [3]float64{float64(p.g.ox) + x1, float64(p.g.oy) + 6, float64(p.g.oz) + (z0+z1)/2}
		if out < 0 {
			door[0] = float64(p.g.ox) + x0
		}
		savePNG(t, dir, name+"-door", draw(cut(x0-5, -1, z0-5, x1+5, 52, z1+5), shot{middle: door, eye: [3]float64{out * 0.9, 0.2, 0.35}, scale: 90, w: 1700, h: 1300}))
		floor := [3]float64{mid[0], float64(p.g.oy) + 4, mid[2]}
		savePNG(t, dir, name+"-north", draw(cut(x0, -1, z0, x1, 11.3, z1-1.2), shot{middle: floor, eye: [3]float64{0.25, 0.55, 1}, scale: 56, w: 1800, h: 1300}))
		savePNG(t, dir, name+"-south", draw(cut(x0, -1, z0+1.2, x1, 11.3, z1), shot{middle: floor, eye: [3]float64{-0.25, 0.55, -1}, scale: 56, w: 1800, h: 1300}))
		savePNG(t, dir, name+"-west", draw(cut(x0, -1, z0, x1-1.2, 11.3, z1), shot{middle: floor, eye: [3]float64{1, 0.45, 0.2}, scale: 56, w: 1700, h: 1300}))
		savePNG(t, dir, name+"-east", draw(cut(x0+1.2, -1, z0, x1, 11.3, z1), shot{middle: floor, eye: [3]float64{-1, 0.45, 0.2}, scale: 56, w: 1700, h: 1300}))
	}
}
