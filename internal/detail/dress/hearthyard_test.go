package dress

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The recipe is proved on the shipped Keep's own yard, stamped as the
// game stamps it.

// yardPlaces gives the recipe's places in the stamped Keep.
func yardPlaces(t testing.TB) []detail.Place {
	t.Helper()
	_, _, plan := stampedKeep(t)
	return hearthyard(*keepSite(plan))
}

// eachBlock calls f for every block of a place's box.
func eachBlock(p detail.Place, f func(x, y, z int)) {
	lo, hi := p.Bounds()
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				f(x, y, z)
			}
		}
	}
}

// eachDressed runs the recipe on every block of the yard that detail
// dresses with it.
func eachDressed(t testing.TB, f func(p detail.Place, x, y, z int, b *detail.Block)) {
	t.Helper()
	w, in, _ := stampedKeep(t)
	for _, p := range in.Set.Places() {
		if p.Name() != "hearthyard" {
			continue
		}
		eachBlock(p, func(x, y, z int) {
			r, c := in.Set.For(w, x, y, z)
			if r != detail.Recipe(p) {
				return
			}
			b := detail.NewBlock(x, y, z)
			r.Dress(c, b)
			f(p, x, y, z, b)
		})
	}
}

// yardCells lists the cells of the yard, each once.
func yardCells(t testing.TB) []detail.Cell {
	t.Helper()
	seen := map[detail.Cell]bool{}
	var out []detail.Cell
	for _, p := range yardPlaces(t) {
		lo, hi := p.Bounds()
		for _, c := range cellsOf(lo, hi) {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out
}

func TestTheHearthyardKnowsItsPieces(t *testing.T) {
	_, in, _ := stampedKeep(t)
	for name, s := range hearthyardPieceSizes {
		p := in.Pieces.Piece(name)
		if p == nil {
			t.Errorf("%s is not in data/pieces", name)
			continue
		}
		if got := (hearthyardSize{p.Size[0], p.Size[2], p.Anchor[0], p.Anchor[1], p.Anchor[2]}); got != s {
			t.Errorf("%s: the recipe says %v, the file %v", name, s, got)
		}
	}
}

// Every piece the recipe places is known to it, and every piece made for
// the yard stands somewhere in it.
func TestEveryPieceOfTheHearthyardIsPlaced(t *testing.T) {
	_, in, _ := stampedKeep(t)
	placed := map[string]int{}
	eachDressed(t, func(_ detail.Place, x, y, z int, b *detail.Block) {
		for _, pl := range b.Places() {
			placed[pl.Piece]++
			if _, ok := hearthyardPieceSizes[pl.Piece]; !ok {
				t.Errorf("%s is placed and has no size in hearthyardPieceSizes", pl.Piece)
			}
		}
	})
	n := 0
	for _, name := range in.Pieces.Names() {
		if strings.HasPrefix(name, "hearthyard_") {
			n++
			if placed[name] == 0 {
				t.Errorf("%s stands nowhere", name)
			}
		}
	}
	if n < 87 {
		t.Errorf("only %d pieces of the yard were found", n)
	}
}

// Each block of the yard that the plan's parts say is theirs is the block
// the Keep stamped: a stall's counter, a bench, an arch's doors. A part
// that finds few of its blocks has lost its place.
func TestTheHearthyardKnowsItsBlocks(t *testing.T) {
	w, _, plan := stampedKeep(t)
	want := map[string]int{"crates": 0, "barrels": 0, "bench": 0, "lamp": 0, "cart": 0, "bed": 0, "brazier": 0}
	stalls, arches := 0, 0
	check := func(what string, p detail.Place, f func(x, y, z int) world.BlockID) {
		has, miss := 0, 0
		eachBlock(p, func(x, y, z int) {
			if b := f(x, y, z); b != world.Air {
				if w.At(x, y, z) == b {
					has++
				} else {
					miss++
				}
			}
		})
		if has == 0 || miss > 1 && miss*50 > has {
			lo, _ := p.Bounds()
			t.Errorf("%s at %d, %d: %d of its blocks are as the plan laid them and %d are not", what, lo[0]-keepMid, lo[2]-keepMid, has, miss)
		}
	}
	for _, p := range yardPlaces(t) {
		switch p := p.(type) {
		case *hearthyardProp:
			want[p.kind]++
			check(p.kind, p, func(x, y, z int) world.BlockID { return p.want(p.local(x, y, z)) })
		case *hearthyardStall:
			stalls++
			check("stall", p, func(x, y, z int) world.BlockID { return p.want(p.local(x, y, z)) })
		case *hearthyardArch:
			arches++
			check("arch "+p.arch.Name, p, func(x, y, z int) world.BlockID {
				_, b := p.want(p.local(x, y, z))
				return b
			})
		}
	}
	for kind, n := range want {
		if n == 0 {
			t.Errorf("the recipe has no %s", kind)
		}
	}
	if stalls != 4 {
		t.Errorf("%d stalls are dressed, want the 4 that stand clear of the gate's tower", stalls)
	}
	if arches != len(plan.Arches) || arches != 4 {
		t.Errorf("%d arches are dressed of %d", arches, len(plan.Arches))
	}
}

// The paving's table is worked out from the plan as keep lays it. Every
// block it claims is paving with air or a thing of the yard over it, and
// no column of the plan's paths that shows is left out. The second is asked
// south of 82 and within 120 of the middle: the flagstones outside that
// which the table leaves alone are the floors of the Keep's corridors,
// rooms and towers (keep/inside.go, keep/secret.go), not the yard's.
func TestThePavingIsWhereTheKeepLaidIt(t *testing.T) {
	w, _, plan := stampedKeep(t)
	places := yardPlaces(t)
	p := places[len(places)-1].(*hearthyardPaving)
	claimed, wrong, missed := 0, 0, 0
	eachBlock(p, func(x, y, z int) {
		b := w.At(x, y, z)
		g := p.at(x, z)
		if !w.At(x, y+1, z).Opaque() && g != hearthyardNone {
			want := world.Flagstone
			switch g {
			case hearthyardEdge:
				want = world.KeepStoneDark
			case hearthyardInlay:
				want = world.KeepStonePale
			}
			if b == want {
				claimed++
			} else if b == world.Flagstone || b == world.KeepStoneDark {
				wrong++
			}
		}
		if b == world.Flagstone && g == hearthyardNone && z-keepMid > 82 && iabs(x-keepMid) < 120 && !w.At(x, y+1, z).Opaque() {
			missed++
		}
	})
	t.Logf("%d stones of paving claimed", claimed)
	if claimed < 8000 || wrong != 0 || missed != 0 {
		t.Errorf("%d stones of paving are claimed, %d are another part of it than the table says, and %d flagstones are left out", claimed, wrong, missed)
	}
	if plan.Base()-1 != p.oy {
		t.Errorf("the paving is at %d, want the ground's top %d", p.oy, plan.Base()-1)
	}
}

func TestTheHearthyardIsTheSameEveryTime(t *testing.T) {
	w, in, plan := stampedKeep(t)
	again := in
	again.Set = detail.NewSet(keepSite(plan))
	for i, c := range yardCells(t) {
		if i%5 != 0 {
			continue
		}
		for _, l := range []detail.Level{detail.Full, detail.Fine} {
			if !reflect.DeepEqual(detail.Build(w, in, c, l), detail.Build(w, again, c, l)) {
				t.Fatalf("two builds of the cell %v at %v differ", c, l)
			}
		}
	}
}

// yardOnly gives inputs that dress the yard's places alone, so that its
// quads can be counted by themselves.
func yardOnly(t testing.TB) detail.Inputs {
	_, in, _ := stampedKeep(t)
	in.Set = detail.NewSetOf(nil, yardPlaces(t)...)
	return in
}

// The yard's quads a side, over each cell with enough of it: the hard
// limit every recipe keeps. The yard is its own tiles at Coarse, and so
// costs nothing there.
func TestTheHearthyardKeepsItsShellBudget(t *testing.T) {
	w, _, _ := stampedKeep(t)
	in := yardOnly(t)
	worst, shell, pieces, faces := 0.0, 0, 0, 0
	for _, c := range yardCells(t) {
		if m := detail.Build(w, in, c, detail.Coarse); m.Quads() != 0 {
			t.Fatalf("the cell %v has %d quads at Coarse, want none", c, m.Quads())
		}
		m := detail.Build(w, in, c, detail.Full)
		if m.Missing != 0 {
			t.Errorf("the cell %v places %d pieces that are not in data/pieces", c, m.Missing)
		}
		shell, pieces, faces = shell+len(m.Shell)+m.SheetQuads(), pieces+len(m.Pieces), faces+m.Faces
		if m.Faces < 60 {
			continue
		}
		each := float64(len(m.Shell)) / float64(m.Faces)
		worst = math.Max(worst, each)
	}
	kinds := map[string][3]int{}
	for _, p := range yardPlaces(t) {
		one := in
		one.Set = detail.NewSetOf(nil, p)
		what := reflect.TypeOf(p).String()
		if h, ok := p.(*hearthyardProp); ok {
			what = h.kind
		}
		lo, hi := p.Bounds()
		for _, c := range cellsOf(lo, hi) {
			m := detail.Build(w, one, c, detail.Full)
			k := kinds[what]
			kinds[what] = [3]int{k[0] + m.Faces, k[1] + len(m.Shell) + m.SheetQuads(), k[2] + len(m.Pieces)}
		}
	}
	for what, k := range kinds {
		t.Logf("%-28s %6d sides %6d shell %6d pieces", what, k[0], k[1], k[2])
	}
	mean := float64(shell) / float64(faces)
	t.Logf("%d sides: %d quads of shell (%.2f a side, the worst cell %.2f) and %d of pieces at Full", faces, shell, mean, worst, pieces)
	if mean > float64(detail.ShellBudget[detail.Full]) {
		t.Errorf("the yard's shell is %.2f quads a side, over the %d of the budget", mean, detail.ShellBudget[detail.Full])
	}
}

// hearthyardShare is the yard's part of the 12 hundredths that it, the
// roads and the bridges have of MaxQuads (docs/detail.md, "The quads,
// shared"): the most it may hold from any of the fixed views.
const hearthyardShare = 10

func TestTheHearthyardFitsItsShareOfTheQuads(t *testing.T) {
	w, _, plan := stampedKeep(t)
	in := yardOnly(t)
	cells := yardCells(t)
	type key struct {
		c detail.Cell
		l detail.Level
	}
	made := map[key]int{}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
		policy := detail.PolicyFor(q)
		for _, v := range kitViews {
			eye := [3]float64{float64(keepMid+v.x) + 0.5, float64(plan.Base()+v.y) + 0.6, float64(keepMid+v.z) + 0.5}
			held := 0
			for _, c := range cells {
				l := policy.LevelAt(c.Distance(eye), detail.Plain)
				if l == detail.Plain {
					continue
				}
				n, ok := made[key{c, l}]
				if !ok {
					n = detail.Build(w, in, c, l).Quads()
					made[key{c, l}] = n
				}
				held += n
			}
			t.Logf("%-6v %-24s %6d quads of the yard held: %.1f%% of %d", q, v.name, held, float64(held)*100/float64(policy.MaxQuads), policy.MaxQuads)
			if held*100 > policy.MaxQuads*hearthyardShare {
				t.Errorf("at %v from %s the yard holds %d quads, over %d%% of %d", q, v.name, held, hearthyardShare, policy.MaxQuads)
			}
		}
	}
}

// What is seen stays within a small cube of what a body meets, and no
// piece is in solid matter.
func TestTheHearthyardStaysWithinItsDepth(t *testing.T) {
	w, _, _ := stampedKeep(t)
	in := yardOnly(t)
	blocks, voxels := 0, 0
	for _, c := range yardCells(t) {
		b, _, v := checkDepth(t, w, in, c, nil)
		blocks, voxels = blocks+b, voxels+v
	}
	t.Logf("%d blocks, %d voxels of pieces", blocks, voxels)
}

// No piece stands in an open doorway: the mouth and passage of a dungeon
// arch, or a house's door and the columns before it. In an arch only what
// is flat on its doors and brackets is allowed.
func TestTheHearthyardLeavesDoorwaysOpen(t *testing.T) {
	_, in, plan := stampedKeep(t)
	site := *keepSite(plan)
	flat := map[string]bool{"hearthyard_ring_handle": true, "hearthyard_strap": true, "hearthyard_tooth": true}
	for i := range hearthyardEmblems {
		flat[hearthyardEmblems[i].piece] = true
	}
	eachDressed(t, func(_ detail.Place, x, y, z int, b *detail.Block) {
		for _, pl := range b.Places() {
			p := in.Pieces.Piece(pl.Piece)
			for i := range p.Size[0] * p.Size[1] * p.Size[2] {
				px, py, pz := i%p.Size[0], i/p.Size[0]/p.Size[2], i/p.Size[0]%p.Size[2]
				if p.At(px, py, pz) == detail.Empty {
					continue
				}
				v := pl.Voxel(p.Anchor, px, py, pz)
				bx, by, bz := v[0]>>4, v[1]>>4, v[2]>>4
				for _, a := range plan.Arches {
					f := hearthyardFrameAt(site, a.At, a.Base, a.Facing)
					u, up, d := f.local(bx, by, bz)
					if u >= -a.Width/2 && u < a.Width/2 && up >= 0 && up < a.Height && d >= -a.Depth && d <= 3 && !flat[pl.Piece] {
						if v[1] >= (f.y*detail.Voxels)+2 { // a leaf lies on the floor
							t.Fatalf("%s stands in the mouth of %s", pl.Piece, a.Name)
						}
					}
				}
				for _, h := range plan.Yard.Houses {
					hx, hy, hz := bx-site.X, by-site.Y-h.Base, bz-site.Z
					if hy < 0 || hy >= 4 || v[1] < (site.Y+h.Base)*detail.Voxels+4 {
						continue
					}
					for _, o := range [5][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						if h.DoorAt(hx+o[0], hz+o[1]) {
							t.Fatalf("%s stands in the doorway of %s", pl.Piece, h.Name)
						}
					}
				}
			}
		}
	})
}

// A block of the yard that is changed, or has lost a piece, is not the
// yard's any more: it is drawn as its type is, or plain.
func TestAnEditedBlockOfTheYardFallsBackToPlain(t *testing.T) {
	_, in, plan := stampedKeep(t)
	// A world of its own: the shared one is not written to.
	w := new(world.World)
	stamp := func(p detail.Place) {
		src, _, _ := stampedKeep(t)
		lo, hi := p.Bounds()
		for y := lo[1] - 1; y <= hi[1]; y++ {
			for z := lo[2] - 1; z <= hi[2]; z++ {
				for x := lo[0] - 1; x <= hi[0]; x++ {
					w.Set(x, y, z, src.At(x, y, z))
				}
			}
		}
	}
	done := map[string]bool{}
	for _, p := range hearthyard(*keepSite(plan)) {
		what := reflect.TypeOf(p).String()
		if h, ok := p.(*hearthyardProp); ok {
			what = h.kind
		}
		if done[what] {
			continue
		}
		stamp(p)
		found := false
		eachBlock(p, func(x, y, z int) {
			r, _ := in.Set.For(w, x, y, z)
			if found || r == nil || r.Name() != "hearthyard" {
				return
			}
			found = true
			old := w.At(x, y, z)
			w.Set(x, y, z, world.Brick)
			if r, _ := in.Set.For(w, x, y, z); r != nil && r.Name() == "hearthyard" {
				t.Errorf("%s: a block changed to brick is still dressed by the yard", what)
			}
			w.Set(x, y, z, old)
			w.Carve(x, y, z, func(sx, sy, sz int) bool { return sx+sy+sz == 0 })
			if r, _ := in.Set.For(w, x, y, z); r != nil {
				t.Errorf("%s: a chipped block is still dressed", what)
			}
		})
		if !found {
			t.Errorf("%s: the yard dresses no block of it", what)
		}
		done[what] = true
	}
	if len(done) != 12 {
		t.Errorf("%d kinds of thing were tried, want 12: %v", len(done), done)
	}
}

// Every stone of the rims has its coping once, the wet ones too, so the
// rim is one ring with no seam.
func TestEveryRimStoneHasOneCoping(t *testing.T) {
	_, _, plan := stampedKeep(t)
	at := map[[3]int]int{}
	eachDressed(t, func(p detail.Place, _, _, _ int, b *detail.Block) {
		if _, ok := p.(*hearthyardFountain); !ok {
			return
		}
		for _, pl := range b.Places() {
			if pl.Piece == "hearthyard_coping_a" || pl.Piece == "hearthyard_coping_b" {
				at[[3]int{int(pl.At[0]), int(pl.At[1]), int(pl.At[2])}]++
			}
		}
	})
	f := hearthyardFountainNew(plan.Yard.Fountains[0], *keepSite(plan))
	rims := 0
	for x := -f.f.Radius; x < f.f.Radius; x++ {
		for z := -f.f.Radius; z < f.f.Radius; z++ {
			up := 0
			switch f.part(x, z) {
			case hearthyardWall:
				up = 1
			case hearthyardRim:
			default:
				continue
			}
			rims++
			if n := at[[3]int{(f.x + x) * 16, (f.y + up + 1) * 16, (f.z + z) * 16}]; n != 1 {
				t.Errorf("the rim's stone at %d, %d has %d copings", x, z, n)
			}
		}
	}
	if rims != 176+108 || len(at) != rims {
		t.Errorf("%d stones of rim and %d copings, want 284 of each", rims, len(at))
	}
}

// The trail: 24 stones, each whole on the paths' flagstones, and each
// kind's last stone before its own arch.
func TestTheTrailLeadsToTheArches(t *testing.T) {
	w, _, plan := stampedKeep(t)
	places := yardPlaces(t)
	p := places[len(places)-1].(*hearthyardPaving)
	last := map[int]hearthyardStone{}
	if len(p.stones) != 24 {
		t.Fatalf("the trail has %d stones, want 24", len(p.stones))
	}
	for i, s := range p.stones {
		for z := s.z; z < s.z+hearthyardStoneWide; z++ {
			for x := s.x; x < s.x+hearthyardStoneWide; x++ {
				bx, bz := p.ox+fdiv(x, 8), p.oz+fdiv(z, 8)
				if b, over := w.At(bx, p.oy, bz), w.At(bx, p.oy+1, bz); b != world.Flagstone || over != world.Air {
					t.Fatalf("stone %d (%s) lies on %v under %v", i, hearthyardEmblems[s.emblem].dungeon, b, over)
				}
			}
		}
		last[s.emblem] = s
	}
	for _, a := range plan.Arches {
		for e, s := range last {
			if hearthyardEmblems[e].dungeon == a.Dungeon {
				if dx, dz := (s.x+6)/8-a.At[0], s.z/8-a.At[1]; iabs(dx) > 2 || dz < 0 || dz > 7 {
					t.Errorf("the last stone of %s is %d, %d from its arch", a.Dungeon, dx, dz)
				}
			}
		}
	}
}

func TestTheHearthyardsEmblemPiecesAreThePictures(t *testing.T) {
	_, in, _ := stampedKeep(t)
	for _, e := range hearthyardEmblems {
		p := in.Pieces.Piece(e.piece)
		for row, line := range e.rows {
			for col := range line {
				ch := line[col]
				if ch == '.' {
					continue
				}
				want := hearthyardInk[ch].Def().RGB
				x, y := 2+2*col, 2+2*(11-row)
				got := p.At(x, y, p.Size[2]-1)
				if got == detail.Empty {
					got = p.At(x, y, 0)
				}
				if got.Def().RGB != want {
					t.Errorf("%s at %d, %d: the piece is %v, the picture %v", e.piece, col, row, got.Def().RGB, want)
				}
			}
		}
	}
}

// A lamp stands before the board, over columns 15 to 16 of the plan: no
// paper is pinned behind it, and no two lie one over the other.
func TestThePapersOnTheBoardShow(t *testing.T) {
	_, in, _ := stampedKeep(t)
	type rect struct {
		name           string
		a0, a1, y0, y1 int
	}
	var all []rect
	for _, k := range hearthyardPapers {
		if !strings.Contains(k.piece, "paper") && !strings.Contains(k.piece, "notice") {
			continue
		}
		s := in.Pieces.Piece(k.piece).Size
		r := rect{k.piece, k.a, k.a + s[0], k.up, k.up + s[1]}
		if r.a1 > -16 && r.a0 < 0 {
			t.Errorf("%s hangs behind the lamp", k.piece)
		}
		if r.a0 < -70 || r.a1 > 78 || r.y0 < 34 || r.y1 > 110 {
			t.Errorf("%s hangs over the board's frame", k.piece)
		}
		for _, o := range all {
			if r.a0 < o.a1 && o.a0 < r.a1 && r.y0 < o.y1 && o.y0 < r.y1 {
				t.Errorf("%s hangs over %s", k.piece, o.name)
			}
		}
		all = append(all, r)
	}
}
