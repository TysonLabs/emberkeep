package dress

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// greatStamped gives the stamped Keep and the tables of the recipe's
// places, by name.
func greatStamped(t testing.TB) (*world.World, detail.Inputs, *keep.Plan, []*greatBuild) {
	t.Helper()
	w, in, p := stampedKeep(t)
	return w, in, p, greatBuilds(*keepSite(p))
}

func greatNamed(t testing.TB, builds []*greatBuild, name string) *greatBuild {
	t.Helper()
	for _, b := range builds {
		if b.name == name {
			return b
		}
	}
	t.Fatalf("no place %q", name)
	return nil
}

// world gives the world's block of one of the plan's.
func (b *greatBuild) world(at [3]int) (x, y, z int) { return at[0] + b.ox, at[1] + b.oy, at[2] + b.oz }

// keys gives the items' places in an order that does not change.
func (b *greatBuild) keys() [][3]int {
	out := make([][3]int, 0, len(b.items))
	for k := range b.items {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		a, c := out[i], out[j]
		for _, n := range []int{1, 2, 0} {
			if a[n] != c[n] {
				return a[n] < c[n]
			}
		}
		return false
	})
	return out
}

// each calls f with every piece of a place, where the world has it.
func (b *greatBuild) each(f func(block [3]int, p detail.Placement)) {
	for _, k := range b.keys() {
		x, y, z := b.world(k)
		out := detail.NewBlock(x, y, z)
		for _, q := range b.items[k].puts {
			out.Place(q.piece, q.at[0], q.at[1], q.at[2], q.turn, q.mirror)
		}
		for _, p := range out.Places() {
			f(k, p)
		}
	}
}

// voxels calls f with every voxel of a placed piece, in the world's.
func greatVoxels(lib *detail.Library, p detail.Placement, f func(v [3]int)) {
	pc := lib.Piece(p.Piece)
	for y := 0; y < pc.Size[1]; y++ {
		for z := 0; z < pc.Size[2]; z++ {
			for x := 0; x < pc.Size[0]; x++ {
				if pc.At(x, y, z) != detail.Empty {
					f(p.Voxel(pc.Anchor, x, y, z))
				}
			}
		}
	}
}

// There is a place for the hall, the gallery, its two ways in, the four
// towers with a stair, and the twelve hidden rooms.
func TestGreatHallHasTwentyPlaces(t *testing.T) {
	_, _, _, builds := greatStamped(t)
	if len(builds) != 20 {
		t.Errorf("%d places, want 20", len(builds))
	}
	for _, id := range keep.MustShipped().Secrets.Rooms {
		if greatRooms[id.ID].dress == nil {
			t.Errorf("the hidden room %q is not dressed", id.ID)
		}
	}
}

// Every block the tables name is the block the Keep stamped there, in
// its place's box, and can be seen: the plan and the recipe agree.
func TestGreatHallKnowsItsBlocks(t *testing.T) {
	w, in, _, builds := greatStamped(t)
	for _, b := range builds {
		wrong, hidden, carry := 0, 0, 0
		for _, k := range b.keys() {
			it := b.items[k]
			x, y, z := b.world(k)
			for a := range k {
				if k[a] < b.lo[a] || k[a] >= b.hi[a] {
					t.Fatalf("%s: the block %v is outside its box", b.name, k)
				}
			}
			if got := w.At(x, y, z); got != it.block {
				if wrong++; wrong <= 5 {
					t.Errorf("%s: at %v the table has %v and the Keep %v (%d pictures, pieces %v)", b.name, k, it.block, got, len(it.pics), it.puts)
				}
				continue
			}
			if r, _ := in.Set.For(w, x, y, z); r == nil || !strings.HasPrefix(r.Name(), "great_hall") {
				hidden++
				if len(it.puts) > 0 {
					carry++
					t.Errorf("%s: the block %v carries %v and is not dressed: no side of it can be seen", b.name, k, it.puts)
				}
			}
		}
		if wrong > 0 {
			t.Errorf("%s: %d of %d blocks are not what the Keep stamped", b.name, wrong, len(b.items))
		}
		t.Logf("%-32s %5d blocks of its own, %d of them behind something", b.name, len(b.items), hidden)
	}
}

// Every piece is in data/pieces, and there are exactly twenty mouse
// doors, each different, with a side open before it and none beside a
// hidden door.
func TestThereAreTwentyMouseDoors(t *testing.T) {
	w, in, plan, builds := greatStamped(t)
	doors := map[string]string{}
	for _, b := range builds {
		b.each(func(k [3]int, p detail.Placement) {
			pc := in.Pieces.Piece(p.Piece)
			if pc == nil {
				t.Fatalf("%s: %q is not in data/pieces", b.name, p.Piece)
			}
			if !pc.Passable {
				if p.Piece != "door_mat" {
					t.Errorf("%s: %q stops a body, and every thing here is passable", b.name, p.Piece)
				}
			}
			if !strings.HasPrefix(p.Piece, "great_hall_mouse_door_") {
				return
			}
			if was := doors[p.Piece]; was != "" {
				t.Errorf("%q is in %s and in %s", p.Piece, was, b.name)
			}
			doors[p.Piece] = b.name
			x, y, z := b.world(k)
			side := map[uint8][3]int{0: {0, 0, 1}, 1: {-1, 0, 0}, 2: {0, 0, -1}, 3: {1, 0, 0}}[p.Turn]
			if w.Covers(x+side[0], y, z+side[2]) {
				t.Errorf("%s: the mouse door at %v opens into a %v", b.name, k, w.At(x+side[0], y, z+side[2]))
			}
			if !w.Covers(x+side[0], y-1, z+side[2]) {
				t.Errorf("%s: the mouse door at %v opens over nothing", b.name, k)
			}
		})
	}
	if len(doors) != 20 {
		t.Errorf("%d mouse doors, want exactly 20", len(doors))
	}
	for _, r := range plan.Secrets.Rooms {
		for _, c := range r.DoorCells() {
			for _, b := range builds {
				for _, d := range [][3]int{{}, {1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
					if it := b.items[[3]int{c.X + d[0], c.Y + d[1], c.Z + d[2]}]; it != nil && len(it.puts) > 0 {
						t.Errorf("%s: a piece is on a block beside the hidden door of %s, which moves", b.name, r.Name)
					}
				}
			}
		}
	}
}

// greatWays are the boxes that must stay clear, in the plan's blocks: the
// doorways, the aisle, and the way from each hidden room's door to where
// its loot chest stands.
func greatWays(p *keep.Plan) map[string][2][3]int {
	out := map[string][2][3]int{}
	for _, h := range p.Halls {
		for _, d := range h.Doors {
			mid := (h.Min[0] + h.Max[0]) / 2
			out["the hall's door"] = [2][3]int{{mid - d.Width/2, h.Base, h.Max[1] - h.Wall}, {mid + d.Width/2, h.Base + d.Height, h.Max[1]}}
			out["the aisle"] = [2][3]int{{mid - 4, h.Base, h.Min[1] + h.Wall + 10}, {mid + 4, h.Base + 20, h.Max[1]}}
		}
	}
	for _, t := range p.Towers {
		if t.Stair == 0 {
			continue
		}
		in := t.Radius - t.Wall
		for i, d := range t.Doors {
			lo, hi := [3]int{t.At[0] - d.Width/2, t.Base + d.Y, t.At[1] - d.Width/2}, [3]int{t.At[0] + d.Width/2, t.Base + d.Y + d.Height, t.At[1] + d.Width/2}
			switch d.Way {
			case "north":
				lo[2], hi[2] = t.At[1]-t.Radius, t.At[1]-in+3
			case "south":
				lo[2], hi[2] = t.At[1]+in-3, t.At[1]+t.Radius
			case "west":
				lo[0], hi[0] = t.At[0]-t.Radius, t.At[0]-in+3
			case "east":
				lo[0], hi[0] = t.At[0]+in-3, t.At[0]+t.Radius
			}
			out[fmt.Sprintf("door %d of the %s", i, t.Name)] = [2][3]int{lo, hi}
		}
	}
	for _, c := range p.Corridors {
		if c.Cells == 0 {
			x := c.From[0]
			out[c.Name] = [2][3]int{{x - 1, c.Base, min(c.From[1], c.To[1])}, {x + 1, c.Base + 5, max(c.From[1], c.To[1])}}
		} else {
			z := c.From[1]
			out[c.Name] = [2][3]int{{min(c.From[0], c.To[0]), c.Base, z - 1}, {max(c.From[0], c.To[0]), c.Base + 5, z + 1}}
		}
	}
	for i := range p.Secrets.Rooms {
		r := &p.Secrets.Rooms[i]
		x0, y0, z0, x1, _, z1 := r.Inside()
		fx, fz := r.Front()
		lo, hi := [3]int{min(x0, fx), y0, min(z0, fz)}, [3]int{max(x1, fx+1), y0 + keep.DoorTall, max(z1, fz+1)}
		if r.Facing == "north" || r.Facing == "south" {
			lo[0], hi[0] = r.At[0]-1, r.At[0]+2
		} else {
			lo[2], hi[2] = r.At[1]-1, r.At[1]+2
		}
		// The first three blocks out from the back wall are the
		// dressing's: the plan's own chests, books and pedestal stand
		// there.
		switch r.Facing {
		case "south":
			lo[2] = z0 + 4
		case "north":
			hi[2] = z1 - 4
		case "east":
			lo[0] = x0 + 4
		default:
			hi[0] = x1 - 4
		}
		out["the way into "+r.Name] = [2][3]int{lo, hi}
	}
	return out
}

// Nothing stands in a way: no voxel of a piece is in a doorway, in the
// hall's aisle, in the middle of a passage or in the way from a hidden
// door, but what lies flat (a mat, a tassel: 2 voxels) or hangs over a
// keeper's head (3 blocks up).
func TestGreatHallKeepsItsWaysClear(t *testing.T) {
	_, in, plan, builds := greatStamped(t)
	ways := greatWays(plan)
	if len(ways) < 20 {
		t.Fatalf("only %d ways", len(ways))
	}
	check := func(p detail.Placement, b *greatBuild) string {
		bad := ""
		greatVoxels(in.Pieces, p, func(v [3]int) {
			for name, box := range ways {
				inside := true
				for a, o := range [3]int{b.ox, b.oy, b.oz} {
					u := v[a] - o*detail.Voxels
					lo, hi := box[0][a]*detail.Voxels, box[1][a]*detail.Voxels
					if a == 1 {
						lo, hi = lo+2, min(hi, lo+3*detail.Voxels)
					}
					inside = inside && u >= lo && u < hi
				}
				if inside {
					bad = name
				}
			}
		})
		return bad
	}
	for _, b := range builds {
		b.each(func(k [3]int, p detail.Placement) {
			if name := check(p, b); name != "" {
				t.Errorf("%s: %q on %v stands in %s", b.name, p.Piece, k, name)
			}
		})
	}
	// The check finds a barrel in the great door.
	b := builds[0]
	at := detail.Placement{Piece: "barrel", At: [3]int32{int32(b.ox * 16), int32((b.oy + 64) * 16), int32((b.oz - 12) * 16)}}
	if check(at, b) == "" {
		t.Error("a barrel in the great door was not found")
	}
}

// Every cube cut is in the outermost layer of a side that can be seen,
// every block has a cube, and no voxel of a piece is in solid matter.
func TestGreatHallStaysWithinItsDepth(t *testing.T) {
	w, in, _, builds := greatStamped(t)
	mine := func(x, y, z int) bool {
		r, _ := in.Set.For(w, x, y, z)
		return r != nil && strings.HasPrefix(r.Name(), "great_hall")
	}
	done := map[detail.Cell]bool{}
	blocks, voxels := 0, 0
	for _, b := range builds {
		lo, hi := (&greatPlace{b: b}).Bounds()
		for _, c := range cellsOf(lo, hi) {
			if done[c] {
				continue
			}
			done[c] = true
			n, _, v := checkDepth(t, w, in, c, mine)
			blocks, voxels = blocks+n, voxels+v
		}
	}
	t.Logf("%d blocks, %d voxels of pieces", blocks, voxels)
}

// No two things stand in each other, but a flame in a log and a rope in
// what it holds.
func TestGreatHallsThingsDoNotMeet(t *testing.T) {
	_, in, _, builds := greatStamped(t)
	for _, b := range builds {
		type who struct {
			piece string
			n     int
		}
		taken := map[[3]int]who{}
		n := 0
		meet := map[string]int{}
		b.each(func(_ [3]int, p detail.Placement) {
			n++
			greatVoxels(in.Pieces, p, func(v [3]int) {
				if o, ok := taken[v]; ok && o.n != n {
					meet[o.piece+" and "+p.Piece]++
				}
				taken[v] = who{p.Piece, n}
			})
		})
		for pair, k := range meet {
			if strings.Contains(pair, "flame_low") && strings.Contains(pair, "log_burning") {
				continue // a log burns
			}
			if k > 16 && !strings.Contains(pair, "rope_long") { // a rope is tied into what it holds
				t.Errorf("%s: %s share %d voxels", b.name, pair, k)
			}
		}
	}
}

// Two builds of the same cell are the same, quad for quad: a table of
// the hall, a window, a larder and a hidden room.
func TestGreatHallIsTheSameEveryTime(t *testing.T) {
	w, in, plan, builds := greatStamped(t)
	hall, toys := greatNamed(t, builds, "the great hall"), greatNamed(t, builds, "the Giant Child's Toy Room")
	gallery := greatNamed(t, builds, "the gallery")
	for _, q := range []struct {
		b  *greatBuild
		at [3]int
	}{{hall, [3]int{-34, 67, -41}}, {hall, [3]int{0, 90, -65}}, {hall, [3]int{0, 108, -38}}, {gallery, [3]int{-73, 0, 47}}, {toys, [3]int{-73, 33, -170}}} {
		x, y, z := q.b.world(q.at)
		cell := detail.CellOf(x, y, z)
		// Tables made twice, not one table asked twice.
		again := detail.Inputs{Set: detail.NewSet(keepSite(plan)), Pieces: in.Pieces}
		for _, l := range []detail.Level{detail.Full, detail.Coarse} {
			one, two := detail.Build(w, in, cell, l), detail.Build(w, again, cell, l)
			if !reflect.DeepEqual(one, two) {
				t.Errorf("%s: two builds of the cell at %v differ at %v", q.b.name, q.at, l)
			}
			if l == detail.Full && one.Quads() == 0 {
				t.Errorf("%s: the cell at %v has nothing in it", q.b.name, q.at)
			}
			if one.Missing != 0 {
				t.Errorf("%s: %d pieces are missing at %v", q.b.name, one.Missing, q.at)
			}
		}
	}
}

// A changed block falls back at once, with what it carried: the board
// under a pie, a pane of a window, the wall by a mouse door.
func TestAnEditedBlockOfTheGreatHallIsPlain(t *testing.T) {
	_, _, plan := stampedKeep(t)
	w := new(world.World)
	plan.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	set := detail.NewSet(keepSite(plan))
	tried := 0
	for _, b := range greatBuilds(*keepSite(plan)) {
		seen := map[world.BlockID]int{}
		for _, k := range b.keys() {
			it := b.items[k]
			if seen[it.block]++; seen[it.block] > 6 {
				continue
			}
			x, y, z := b.world(k)
			if r, _ := set.For(w, x, y, z); r == nil {
				continue
			}
			tried++
			for _, to := range []world.BlockID{world.Brick, world.Plaster} {
				w.Set(x, y, z, to)
				if r, _ := set.For(w, x, y, z); r != nil && strings.HasPrefix(r.Name(), "great_hall") {
					t.Errorf("%s: the block %v is %v now and is still dressed by %s", b.name, k, to, r.Name())
				}
			}
			w.Set(x, y, z, it.block)
			if r, _ := set.For(w, x, y, z); r == nil || !strings.HasPrefix(r.Name(), "great_hall") {
				t.Errorf("%s: the block %v is as it was and is not dressed", b.name, k)
			}
		}
	}
	if tried < 60 {
		t.Errorf("only %d blocks were tried", tried)
	}
}

// Every letter of every picture is a material, and the windows are the
// windows' size.
func TestTheGreatPicturesAreWhole(t *testing.T) {
	_, _, _, builds := greatStamped(t)
	seen := map[*greatArt]bool{}
	for _, b := range builds {
		for _, k := range b.keys() {
			for _, p := range b.items[k].pics {
				if seen[p.art] {
					continue
				}
				seen[p.art] = true
				if p.key == &greatGlass && (p.art.wide != 24 || p.art.high != 72) {
					t.Errorf("a window of %d by %d", p.art.wide, p.art.high)
				}
				amber := 0
				for _, l := range p.art.px {
					if l == '.' || l == '_' {
						if p.key == &greatGlass {
							t.Errorf("a window has a hole")
							break
						}
						continue
					}
					if p.key[l] == detail.Empty {
						t.Errorf("%s: the letter %q has no material", b.name, l)
					}
					if strings.ContainsRune("aAyo", rune(l)) {
						amber++
					}
				}
			}
		}
	}
	if len(seen) < 50 {
		t.Errorf("only %d pictures", len(seen))
	}
	windows := 0
	for a := range seen {
		if a.wide == 24 && a.high == 72 {
			windows++
		}
	}
	if windows != 15 {
		t.Errorf("%d windows, want fifteen stories, each its own", windows)
	}
}

// The ceiling has a star for each hidden room where the room really is,
// one tenth as far from the Keep's middle, and the room's sign beside it;
// the same sign is on the room's own back wall.
func TestTheStarsAreWhereTheRoomsAre(t *testing.T) {
	_, _, plan, builds := greatStamped(t)
	const wide, deep = 92, 48
	a := greatStarMap(plan, wide, deep)
	for i := range plan.Secrets.Rooms {
		r := &plan.Secrets.Rooms[i]
		x0, _, z0, x1, _, z1 := r.Inside()
		x, z := wide*2+4*((x0+x1)/2)/greatMapScale, deep*2+4*((z0+z1)/2)/greatMapScale
		stars := 0
		for dx := -5; dx <= 5; dx++ {
			for dz := -5; dz <= 5; dz++ {
				if a.at(x+dx, z+dz) == '*' {
					stars++
				}
			}
		}
		if stars < 20 {
			t.Errorf("%s has no star at %d, %d of the ceiling (%d stitches)", r.Name, x, z, stars)
		}
		if greatSigns[r.ID] == nil {
			t.Errorf("%s has no sign", r.Name)
			continue
		}
		b := greatNamed(t, builds, r.Name)
		gold := 0
		for _, k := range b.keys() {
			for _, p := range b.items[k].pics {
				if p.art.high == 10 && p.art.at(0, 0) == '*' {
					gold++
				}
			}
		}
		if gold == 0 {
			t.Errorf("%s: its sign is not on its wall", r.Name)
		}
	}
}

// The windows inside the towers stand where a lit slit is in the wall
// behind them.
func TestTheInnerWindowsHaveASlitBehindThem(t *testing.T) {
	w, _, plan, builds := greatStamped(t)
	panes := 0
	for i := range plan.Towers {
		tw := &plan.Towers[i]
		if tw.Stair == 0 {
			continue
		}
		b := greatNamed(t, builds, "the "+tw.Name)
		for _, k := range b.keys() {
			if b.items[k].block != world.KeepStone || b.items[k].draw == nil {
				continue
			}
			panes++
			lit := false
			for dx := -tw.Wall; dx <= tw.Wall; dx++ {
				for dz := -tw.Wall; dz <= tw.Wall; dz++ {
					x, y, z := b.world([3]int{k[0] + dx, k[1], k[2] + dz})
					lit = lit || w.At(x, y, z) == world.LitWindow
				}
			}
			if !lit {
				t.Fatalf("%s: the window inside at %v has no lit slit behind it", b.name, k)
			}
		}
	}
	if panes < 200 {
		t.Errorf("only %d blocks of window inside the towers", panes)
	}
}

// greatMost is the most quads each kind of place may cost at Full, shell
// and pieces, with everything else in its box (docs/great-hall.md).
var greatMost = []struct {
	name string
	most int
}{
	{"the great hall", 60_000}, {"the gallery", 44_000}, {"way in", 2_000}, {"tower", 23_000}, {"", 5_500},
}

// The budget: what each place costs at Full, and that a player anywhere
// in it holds no more of the recipe's quads than its share of MaxQuads,
// at every quality (greatShare).
func TestGreatHallHoldsItsBudget(t *testing.T) {
	w, in, _, builds := greatStamped(t)
	sum := 0
	for _, b := range builds {
		quads := greatCounter(w, in, []*greatBuild{b})
		lo, hi := (&greatPlace{b: b}).Bounds()
		var n [4]int
		var faces, shell [4]int
		worst := 0
		for _, c := range cellsOf(lo, hi) {
			for l := detail.Coarse; l <= detail.Full; l++ {
				q := quads(c, l)
				n[l] += q.all
				faces[l] += q.faces
				shell[l] += q.shell
				if l == detail.Full {
					worst = max(worst, q.all)
				}
			}
		}
		t.Logf("%-32s full %6d, fine %6d, coarse %6d; the shell is %.2f a side at fine, %.2f at coarse; the most in a cell %d", b.name, n[detail.Full], n[detail.Fine], n[detail.Coarse],
			float64(shell[detail.Fine])/float64(max(faces[detail.Fine], 1)), float64(shell[detail.Coarse])/float64(max(faces[detail.Coarse], 1)), worst)
		sum += n[detail.Full]
		for _, m := range greatMost {
			if strings.Contains(b.name, m.name) {
				if n[detail.Full] > m.most {
					t.Errorf("%s costs %d quads at Full, over %d", b.name, n[detail.Full], m.most)
				}
				break
			}
		}
		for _, l := range []detail.Level{detail.Fine, detail.Coarse} {
			if shell[l] > detail.ShellBudget[l]*faces[l] {
				t.Errorf("%s: the shell is %d quads for %d sides at %v: over %d a side", b.name, shell[l], faces[l], l, detail.ShellBudget[l])
			}
		}
	}
	t.Logf("all of it at Full: %d quads", sum)
}

type greatCount struct{ all, shell, faces int }

// greatCounter counts the quads of the recipe's own blocks: cells built
// with a Set of its places alone.
func greatCounter(w *world.World, in detail.Inputs, builds []*greatBuild) func(detail.Cell, detail.Level) greatCount {
	var places []detail.Place
	for _, b := range builds {
		places = append(places, &greatPlace{b, true}, &greatPlace{b, false})
	}
	own := detail.Inputs{Set: detail.NewSetOf(nil, places...), Pieces: in.Pieces}
	type key struct {
		c detail.Cell
		l detail.Level
	}
	seen := map[key]greatCount{}
	return func(c detail.Cell, l detail.Level) greatCount {
		k := key{c, l}
		n, ok := seen[k]
		if !ok {
			m := detail.Build(w, own, c, l)
			n = greatCount{m.Quads(), len(m.Shell) + m.SheetQuads(), m.Faces}
			seen[k] = n
		}
		return n
	}
}

// greatShare is the recipe's share of MaxQuads from the six fixed views,
// in hundredths (docs/detail.md, "The quads, shared"): it is out of the
// tenth kept free. greatInside is its share for a player who stands in
// one of its places, where walls hide the ward and its ground.
const greatShare, greatInside = 6, 20

func TestGreatHallFitsItsShareOfTheQuads(t *testing.T) {
	if testing.Short() {
		t.Skip("builds every cell of the Keep's insides at three levels")
	}
	w, in, plan, builds := greatStamped(t)
	quads := greatCounter(w, in, builds)
	cells := map[detail.Cell]bool{}
	for _, b := range builds {
		lo, hi := (&greatPlace{b: b}).Bounds()
		for _, c := range cellsOf(lo, hi) {
			cells[c] = true
		}
	}
	type view struct {
		name    string
		x, y, z int
		share   int
	}
	var views []view
	for _, v := range kitViews {
		views = append(views, view{v.name, v.x, v.y, v.z, greatShare})
	}
	views = append(views, view{"the hall's door", 0, 66, -18, greatInside}, view{"the hall's middle", -16, 66, -36, greatInside},
		view{"the gallery", -40, 2, 52, greatInside}, view{"the south-east tower", 115, 62, 200, greatInside}, view{"the middle west tower", -73, 74, 76, greatInside}, view{"the toy room", -73, 34, -168, greatInside})
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
		policy := detail.PolicyFor(q)
		for _, v := range views {
			eye := [3]float64{float64(keepMid+v.x) + 0.5, float64(plan.Base()+v.y) + 0.6, float64(keepMid+v.z) + 0.5}
			held := 0
			for c := range cells {
				if l := policy.LevelAt(c.Distance(eye), detail.Plain); l != detail.Plain {
					held += quads(c, l).all
				}
			}
			t.Logf("%-6v %-24s %7d of %7d (%2d%%)", q, v.name, held, policy.MaxQuads, held*100/policy.MaxQuads)
			if held*100 > policy.MaxQuads*v.share {
				t.Errorf("at %v from %s %d quads are held: over %d hundredths of %d", q, v.name, held, v.share, policy.MaxQuads)
			}
		}
	}
}
