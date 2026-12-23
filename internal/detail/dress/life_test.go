package dress

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func lifeEven(x, y, z int) ([3]uint8, uint8) { return [3]uint8{255, 255, 255}, 0 }

// lifeKeep is the life of the stamped Keep.
func lifeKeep(t *testing.T) (*Life, *world.World, *keep.Plan) {
	t.Helper()
	w, in, plan := stampedKeep(t)
	return LifeNew(keepSite(plan), in.Pieces), w, plan
}

func lifeChunkOf(x, y, z int) [3]int {
	return [3]int{fdiv(x, world.ChunkSize), fdiv(y, world.ChunkSize), fdiv(z, world.ChunkSize)}
}

func lifeOne(l *Life, w *world.World, x, y, z int) *LifePatch {
	return l.Patch(w, lifeChunkOf(x, y, z), detail.High, lifeEven, nil)
}

// lifeCount counts the boxes' quads of a kind of motion.
func (b *LifeBuf) lifeCount(kind int) (n int) {
	for i := 0; i < len(b.UV); i += 12 {
		if int(b.UV[i]) == kind {
			n++
		}
	}
	return n
}

func TestLifeIsTheSameEveryTime(t *testing.T) {
	a, w, plan := lifeKeep(t)
	b, _, _ := lifeKeep(t)
	some := 0
	for c := range a.things {
		p, q := a.Patch(w, c, detail.High, lifeEven, nil), b.Patch(w, c, detail.High, lifeEven, nil)
		if !reflect.DeepEqual(p, q) {
			t.Fatalf("the patch of chunk %v differs the second time", c)
		}
		some += p.Quads()
	}
	if some == 0 {
		t.Fatal("the yard has no life in it")
	}
	if !reflect.DeepEqual(LifeSmokeBuf(), LifeSmokeBuf()) {
		t.Error("the smoke differs the second time")
	}
	for _, hour := range []float64{0, 6.1, 11, 17.2, 20} {
		c := LifeClockAt(hour, 1200)
		if !reflect.DeepEqual(a.Hens(c), b.Hens(c)) || !reflect.DeepEqual(a.Cats(c), b.Cats(c)) || !reflect.DeepEqual(a.Smokes(w, hour), b.Smokes(w, hour)) {
			t.Errorf("at %g the animals or the smokes differ the second time", hour)
		}
	}
	_ = plan
}

// The six views every builder counts from (kitViews), at each quality:
// the patches in reach, the smokes and every animal, against life's share.
func TestLifeFitsItsShare(t *testing.T) {
	l, w, plan := lifeKeep(t)
	animals := 0
	for _, name := range LifePieces() {
		b := &LifeBuf{}
		b.LifePiece(l.lib.Piece(name), [3]float32{}, 0, [3]uint8{}, 0)
		animals += b.Quads()
	}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High, detail.Ultra} {
		reach, _, _, chimneys := LifeReach(q)
		made := map[[3]int]int{}
		most := 0
		for _, v := range kitViews {
			eye := [3]int{keepMid + v.x, plan.Base() + v.y, keepMid + v.z}
			lo, hi := lifeChunkOf(eye[0]-reach, max(eye[1]-reach, 0), eye[2]-reach), lifeChunkOf(eye[0]+reach, eye[1]+reach, eye[2]+reach)
			held := chimneys*LifeSmokeBuf().Quads() + 2*animals
			for y := lo[1]; y <= hi[1]; y++ {
				for z := lo[2]; z <= hi[2]; z++ {
					for x := lo[0]; x <= hi[0]; x++ {
						c := [3]int{x, y, z}
						n, ok := made[c]
						if !ok {
							n = l.Patch(w, c, q, lifeEven, nil).Quads()
							made[c] = n
						}
						held += n
						most = max(most, n)
					}
				}
			}
			limit := detail.PolicyFor(q).MaxQuads * LifeShare / 100
			t.Logf("%-6v %-24s %6d quads of %6d", q, v.name, held, limit)
			if held > limit {
				t.Errorf("at %v from %s life holds %d quads: over its %d%% (%d)", q, v.name, held, LifeShare, limit)
			}
		}
		t.Logf("%-6v the fullest patch %d quads", q, most)
		if most > 9000 {
			t.Errorf("at %v a patch has %d quads, want 9,000 at most", q, most)
		}
	}
	if n := l.Patch(w, lifeChunkOf(keepMid, plan.Base(), keepMid+170), detail.Off, lifeEven, nil).Quads(); n != 0 {
		t.Errorf("with detail off a patch has %d quads", n)
	}
}

// A finer setting never shows less life than the one under it: Ultra once
// had no numbers of its own and so drew none.
func TestLifeReachesFartherWithEachQuality(t *testing.T) {
	var was [4]int
	for q := detail.Off + 1; q <= detail.Ultra; q++ {
		var now [4]int
		now[0], now[1], now[2], now[3] = LifeReach(q)
		for i := range now {
			if now[i] <= 0 || now[i] < was[i] {
				t.Errorf("%v has the reaches %v, less than %v at %v", q, now, was, q-1)
				break
			}
		}
		was = now
	}
}

func TestEveryLifePieceIsThereAndUsed(t *testing.T) {
	_, in, _ := stampedKeep(t)
	used := map[string]bool{"life_coop": true, "life_coop_ramp": true, "life_trough": true, "life_straw": true, "life_print_giant_foot": true, "life_print_giant_toes": true, "life_plane": true}
	for _, n := range LifePieces() {
		used[n] = true
	}
	for _, l := range lifeLines {
		for _, n := range strings.Fields(l.hung) {
			used["life_wash_"+n] = true
		}
	}
	for n := range used {
		if in.Pieces.Piece(n) == nil {
			t.Errorf("there is no piece %s", n)
		}
	}
	files, err := filepath.Glob("../../../data/pieces/life_*.json")
	if err != nil || len(files) == 0 {
		t.Fatal("no files", err)
	}
	for _, f := range files {
		if n := strings.TrimSuffix(filepath.Base(f), ".json"); !used[n] {
			t.Errorf("%s is used by nothing", n)
		}
	}
}

// Every thing of the tables finds its place free in the shipped Keep: it
// draws something.
func TestEveryLifeThingFindsItsPlace(t *testing.T) {
	l, w, _ := lifeKeep(t)
	names := map[string]int{}
	for c, list := range l.things {
		for _, th := range list {
			m := &lifeMaker{out: &LifePatch{}, w: w, lib: l.lib, light: lifeEven, quality: detail.High}
			th.draw(m)
			if m.out.Quads() == 0 && (th.name != "window") {
				t.Errorf("%s at %v (chunk %v) draws nothing: its place is not free", th.name, th.at, c)
			}
			if m.out.Quads() > 0 {
				names[th.name]++
			}
		}
	}
	t.Logf("%v", names)
	if names["window"] < 130 {
		t.Errorf("only %d upper windows have a blind", names["window"])
	}
}

// Nothing that stands is in or before an open doorway: 6 blocks out from
// it, as high as a keeper. Prints are flat and may be.
func TestLifeKeepsTheDoorwaysOpen(t *testing.T) {
	l, w, plan := lifeKeep(t)
	type box struct{ x0, z0, x1, z1 float32 }
	var ways []box
	for _, h := range plan.Yard.Houses {
		if h.Base != 0 {
			continue
		}
		for x := h.Min[0]; x < h.Max[0]; x++ {
			for z := h.Min[1]; z < h.Max[1]; z++ {
				if !h.DoorAt(x, z) {
					continue
				}
				b := box{float32(keepMid + x), float32(keepMid + z), float32(keepMid + x + 1), float32(keepMid + z + 1)}
				switch h.Door {
				case "north":
					b.z0 -= 6
				case "south":
					b.z1 += 6
				case "west":
					b.x0 -= 6
				default:
					b.x1 += 6
				}
				ways = append(ways, b)
			}
		}
	}
	if len(ways) != 36 {
		t.Fatalf("%d doorway columns, want two for each of 18 houses", len(ways))
	}
	base := float32(plan.Base())
	in := func(x, y, z float32) bool {
		for _, b := range ways {
			if x > b.x0 && x < b.x1 && z > b.z0 && z < b.z1 && y > base+0.1 && y < base+4 {
				return true
			}
		}
		return false
	}
	for _, list := range l.things {
		for _, th := range list {
			m := &lifeMaker{out: &LifePatch{}, w: w, lib: l.lib, light: lifeEven, quality: detail.High}
			th.draw(m)
			for i := 0; i < len(m.out.Pos); i += 3 {
				if in(m.out.Pos[i]+m.out.Nor[i], m.out.Pos[i+1]+m.out.Nor[i+1], m.out.Pos[i+2]+m.out.Nor[i+2]) {
					t.Errorf("%s at %v stands in the way of a door", th.name, th.at)
					break
				}
			}
		}
	}
	// A doorway of the Keep's halls is open too: no flame is laid where
	// there is no torch, and torches are the plan's own.
	for hour := 0.0; hour < 24; hour += 0.05 {
		for _, a := range append(l.Cats(LifeClockAt(hour, 1200)), l.Hens(LifeClockAt(hour, 1200))...) {
			if a.Pose != LifeWalk && a.Pose != LifeGone && in(float32(a.Pos[0]), float32(a.Pos[1])+0.5, float32(a.Pos[2])) {
				t.Fatalf("at %g the %s %s rests in the way of a door, at %v", hour, a.Coat, a.Kind, a.Pos)
			}
		}
	}
}

// The animals' ways are free: ground under them and air where they are.
func TestLifeAnimalsWalkOnFreeGround(t *testing.T) {
	l, w, plan := lifeKeep(t)
	bad := map[string]bool{}
	for s := 0.0; s < 1200; s += 0.1 {
		c := LifeClock{T: s, Day: 1200}
		for _, a := range append(l.Cats(c), l.Hens(c)...) {
			if a.Pose == LifeGone {
				continue
			}
			x, y, z := int(math.Floor(a.Pos[0])), int(math.Floor(a.Pos[1]+0.2)), int(math.Floor(a.Pos[2]))
			if w.At(x, y, z) != world.Air {
				bad[a.Coat+" "+a.Kind] = true
				t.Errorf("at %.1f s the %s %s is inside block %d at plan %v", s, a.Coat, a.Kind, w.At(x, y, z), [3]int{x - keepMid, y - plan.Base(), z - keepMid})
			}
			if a.Pose != LifeWalk && !w.Covers(x, y-1, z) {
				bad[a.Coat+" "+a.Kind] = true
				t.Errorf("at %.1f s the %s %s rests on nothing at plan %v", s, a.Coat, a.Kind, [3]int{x - keepMid, y - plan.Base(), z - keepMid})
			}
		}
		if len(bad) > 2 {
			t.FailNow()
		}
	}
}

// No animal is ever faster than 2 blocks a second, for the shortest day
// and the longest, across midnight and sunrise too.
func TestLifeAnimalsNeverJump(t *testing.T) {
	l, _, _ := lifeKeep(t)
	for _, day := range []float64{120, 1200, 14400} {
		step := 0.1
		at := func(s float64) []LifeAnimal {
			c := LifeClock{T: math.Mod(s, day), Day: day}
			return append(l.Cats(c), l.Hens(c)...)
		}
		was := at(0)
		walked := make([]bool, len(was))
		for s := step; s < day+20; s += step {
			now := at(s)
			for i := range now {
				walked[i] = walked[i] || now[i].Pose == LifeWalk
				if was[i].Pose == LifeGone && now[i].Pose == LifeGone {
					continue
				}
				if d := lifeApart(was[i].Pos, now[i].Pos); d > 2*step+1e-6 {
					t.Fatalf("a day of %g s: the %s %s (%d) goes %.2f blocks in %g s at %.1f s", day, now[i].Coat, now[i].Kind, i, d, step, s)
				}
			}
			was = now
		}
		for i, ok := range walked {
			if !ok {
				t.Errorf("a day of %g s: animal %d never walks", day, i)
			}
		}
	}
}

func TestLifeAnimalsKeepTheirHours(t *testing.T) {
	l, _, _ := lifeKeep(t)
	noon, night := l.Hens(LifeClockAt(12, 1200)), l.Hens(LifeClockAt(23, 1200))
	out, gone, roost := 0, 0, 0
	for i := range noon {
		if noon[i].Pose != LifeGone {
			out++
		}
		if night[i].Pose == LifeGone {
			gone++
		}
		if night[i].Pose == LifeLoaf {
			roost++
		}
		a := noon[i]
		if a.Kind == "hen" && (a.Pos[0] < a.Lo[0] || a.Pos[0] > a.Hi[0] || a.Pos[2] < a.Lo[1] || a.Pos[2] > a.Hi[1]) {
			t.Errorf("hen %d is out of its pen at noon: %v", i, a.Pos)
		}
	}
	if out != 12 || gone != 9 || roost != 3 {
		t.Errorf("%d out at noon, %d in the coop and %d roosting at 23: want 12, 9 and 3", out, gone, roost)
	}
	for _, k := range []struct {
		hour float64
		pose LifePose
		z    float64
	}{{8, LifeLoaf, 170.6}, {14, LifeSit, 154.5}, {22, LifeLoaf, 172.5}} {
		if a := l.Cats(LifeClockAt(k.hour, 1200))[0]; a.Pose != k.pose || math.Abs(a.Pos[2]-keepMid-k.z) > 0.01 {
			t.Errorf("at %g Biscuit is %v at %v", k.hour, a.Pose, a.Pos)
		}
	}
}

// A torch has a flame, a covered one a small one, and a changed block has
// none: what it had goes with it.
func TestAChangedBlockLosesItsLife(t *testing.T) {
	w := new(world.World)
	const x, y, z = 900, 70, 900
	for a := -4; a <= 4; a++ {
		for b := -4; b <= 4; b++ {
			w.Set(x+a, y-1, z+b, world.Planks)
		}
	}
	l := LifeNew(nil, nil)
	fire := func() (int, float32) {
		p := lifeOne(l, w, x, y, z)
		if len(p.UV2) == 0 {
			return 0, 0
		}
		return p.lifeCount(LifeFire) / 6, p.UV2[0]
	}
	if n, _ := fire(); n != 0 {
		t.Fatalf("%d flames with no torch", n)
	}
	w.Set(x, y, z, world.Torch)
	if n, size := fire(); n != 9 || size != 0.8 {
		t.Errorf("a torch has %d boxes of flame of size %g, want 9 of 0.8", n, size)
	}
	w.Set(x, y+1, z, world.Planks)
	if n, size := fire(); n != 5 || size != 0.4 {
		t.Errorf("a torch under a block has %d boxes of flame of size %g, want 5 of 0.4", n, size)
	}
	w.Set(x, y, z, world.Air)
	if n, _ := fire(); n != 0 {
		t.Errorf("a torch taken away leaves %d boxes of flame", n)
	}
}

// A window, a post's ground or a chimney that is changed or chipped falls
// back to the plain block.
func TestAnEditedBlockOfTheKeepLosesItsLife(t *testing.T) {
	_, in, plan := stampedKeep(t)
	w := new(world.World) // its own copy: it is edited
	plan.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
	l := LifeNew(keepSite(plan), in.Pieces)
	var win lifeThing
	for _, list := range l.things {
		for _, th := range list {
			if th.name == "window" && (win.draw == nil || th.at[0] < win.at[0] || th.at[0] == win.at[0] && th.at[2] < win.at[2]) {
				win = th
			}
		}
	}
	draws := func(th lifeThing) int {
		m := &lifeMaker{out: &LifePatch{}, w: w, lib: l.lib, light: lifeEven, quality: detail.High}
		th.draw(m)
		return m.out.Quads()
	}
	if draws(win) == 0 {
		t.Fatalf("the window at %v has no blind", win.at)
	}
	if w.Carve(win.at[0], win.at[1], win.at[2], func(sx, sy, sz int) bool { return sx == 0 && sy == 0 }) == 0 {
		t.Fatal("nothing was carved")
	}
	if n := draws(win); n != 0 {
		t.Errorf("a chipped window keeps %d quads", n)
	}
	for _, list := range l.things {
		for _, th := range list {
			switch th.name {
			case "line.healer":
				if draws(th) == 0 {
					t.Fatal("the healer's line is not drawn")
				}
				w.Set(keepMid-97, plan.Base()+2, keepMid+103, world.Planks) // a wall through the washing
				if n := draws(th); n != 0 {
					t.Errorf("a line with a block in its way keeps %d quads", n)
				}
			case "coop":
				w.Set(th.at[0], th.at[1]-1, th.at[2], world.Air)
				if n := draws(th); n != 0 {
					t.Errorf("a coop with no ground under it keeps %d quads", n)
				}
			}
		}
	}
	all := len(l.Smokes(w, 8.5))
	for _, s := range l.stacks {
		if s.house == "the baker's house" {
			for y := s.lo; y <= s.hi; y++ {
				w.Set(s.x, y, s.z, world.Air)
			}
		}
	}
	if n := len(l.Smokes(w, 8.5)); n != all-1 {
		t.Errorf("%d chimneys smoke with the baker's gone, and %d before", n, all)
	}
}

// A chimney somebody built smokes; one with a hole, a lid, or too short,
// does not.
func TestAFlueSmokes(t *testing.T) {
	const x, y, z = 900, 70, 900
	build := func(tall int, change func(w *world.World)) *world.World {
		w := new(world.World)
		w.Set(x, y-1, z, world.Brick)
		w.Set(x, y, z, world.Torch)
		for h := range tall {
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if h == 0 && d == [2]int{0, 1} {
					continue // the hearth's mouth
				}
				w.Set(x+d[0], y+h, z+d[1], world.Brick)
			}
		}
		if change != nil {
			change(w)
		}
		return w
	}
	for _, k := range []struct {
		name string
		w    *world.World
		want bool
	}{
		{"five tall", build(5, nil), true},
		{"a hole in its side", build(5, func(w *world.World) { w.Set(x+1, y+3, z, world.Air) }), false},
		{"a lid", build(5, func(w *world.World) { w.Set(x, y+5, z, world.Brick) }), false},
		{"a roof far over it", build(5, func(w *world.World) { w.Set(x, y+15, z, world.Brick) }), false},
		{"two blocks of flue", build(3, nil), false},
		{"a torch in the open", build(0, nil), false},
	} {
		if top, ok := LifeFlue(k.w, x, y, z); ok != k.want {
			t.Errorf("%s: %v (top %d), want %v", k.name, ok, top, k.want)
		}
		if n := len(lifeOne(LifeNew(nil, nil), k.w, x, y, z).Smokes); (n == 1) != k.want {
			t.Errorf("%s: %d smokes", k.name, n)
		}
	}
}

func TestTheChimneysKeepTheirHours(t *testing.T) {
	l, w, _ := lifeKeep(t)
	if len(l.stacks) != 12 {
		t.Errorf("%d chimneys, want 12", len(l.stacks))
	}
	for _, k := range []struct {
		house    string
		hour     float64
		from, to float64
	}{
		{"the baker's house", 3, 0, 0}, {"the baker's house", 5, 1, 1}, {"the smith's house", 5, 0, 0},
		{"the lamplighter's house", 9, 0, 0}, {"the lamplighter's house", 13, 1, 1},
		{"the chandler's house", 3, 0.4, 0.5}, {"the barracks", 12, 0.4, 0.5}, {"the barracks", 23, 0, 0},
	} {
		if p := LifePuffAt(k.house, k.hour); p < k.from || p > k.to {
			t.Errorf("%s at %g: %g, want %g to %g", k.house, k.hour, p, k.from, k.to)
		}
	}
	for _, h := range append(l.stacks, lifeStack{house: "the mason's house"}) {
		for hour := 0.0; hour < 24; hour += 0.02 {
			if d := math.Abs(LifePuffAt(h.house, hour+0.02) - LifePuffAt(h.house, hour)); d > 0.18 {
				t.Fatalf("%s jumps by %g at %g", h.house, d, hour)
			}
		}
	}
	if n := len(l.Smokes(w, 4.5)); n != 2 {
		t.Errorf("%d chimneys smoke before dawn, want the baker's and the chandler's", n)
	}
}

func TestTheBlindsKeepTheirHours(t *testing.T) {
	for _, k := range []struct{ hour, down, up, want float64 }{
		{12, 20, 5, 0}, {20.075, 20, 5, 0.5}, {23, 20, 5, 1}, {2, 20, 5, 1}, {5.075, 20, 5, 0.5}, {6, 20, 5, 0},
		{0.5, 1.5, 7, 0}, {3, 1.5, 7, 1}, {9, 6, 12, 1}, {13, 6, 12, 0},
	} {
		if d := LifeBlindDown(k.hour, k.down, k.up); math.Abs(d-k.want) > 0.01 {
			t.Errorf("at %g a blind down at %g and up at %g is %g down, want %g", k.hour, k.down, k.up, d, k.want)
		}
	}
	plan := keep.MustShipped()
	for _, h := range plan.Yard.Houses {
		if _, ok := lifeBeds[h.Name]; !ok && !h.Stone && h.Name != "the chandler's house" {
			t.Errorf("%s has no hour for its blinds", h.Name)
		}
	}
	for name := range lifePassers {
		if !lifeHouseNamed(plan, name) {
			t.Errorf("no house is named %s", name)
		}
	}
	for name := range lifeBeds {
		if !lifeHouseNamed(plan, name) {
			t.Errorf("no house is named %s", name)
		}
	}
}

func lifeHouseNamed(p *keep.Plan, name string) bool {
	for _, h := range p.Yard.Houses {
		if h.Name == name {
			return true
		}
	}
	return false
}

// Everybody who is to pass a window has one to pass.
func TestEveryPasserHasAWindow(t *testing.T) {
	plan := keep.MustShipped()
	for _, h := range plan.Yard.Houses {
		for _, p := range lifePassers[h.Name] {
			found := false
			for _, win := range lifeUpper(h, keepSite(plan)) {
				found = found || win.side == p.side && win.nth == p.nth
			}
			if !found {
				t.Errorf("%s: no upper window %d on side %d for the %s", h.Name, p.nth, p.side, p.who)
			}
			if lifeShapes[p.who] == nil {
				t.Errorf("%s: no shape %s", h.Name, p.who)
			}
		}
	}
}

// Fireflies are over grass with free air round them, and none stay where
// somebody builds or where the land is still in the mist.
func TestFirefliesKeepToTheGrass(t *testing.T) {
	w := new(world.World)
	for x := 896; x < 928; x++ {
		for z := 896; z < 928; z++ {
			w.Set(x, 69, z, world.Grass)
		}
	}
	l := LifeNew(nil, nil)
	n := lifeOne(l, w, 900, 69, 900).lifeCount(LifeFirefly) / 6
	if n < 4 || n > lifeFlyMost {
		t.Errorf("%d fireflies over a meadow, want 4 to %d", n, lifeFlyMost)
	}
	if m := l.Patch(w, lifeChunkOf(900, 69, 900), detail.High, lifeEven, func(x, z int) bool { return false }).lifeCount(LifeFirefly); m != 0 {
		t.Errorf("%d quads of fireflies in the mist", m)
	}
	for x := 896; x < 928; x++ {
		for z := 896; z < 928; z++ {
			w.Set(x, 70, z, world.Planks)
		}
	}
	if m := lifeOne(l, w, 900, 69, 900).lifeCount(LifeFirefly); m != 0 {
		t.Errorf("%d quads of fireflies on a floor", m)
	}
}

// The client's shader has the same numbers as the tables here.
func TestTheLifeShaderHasTheTablesNumbers(t *testing.T) {
	b, err := os.ReadFile("../../../cmd/emberkeep/life.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/ 0.15", "1.75 * (1.0 - d)", "kind == 11", "kind == 10"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the shader has no %q", want)
		}
	}
	if LifeFall != 0.15 || 2*lifeGlassHigh != 1.75 || LifeBlindHem != 11 || LifeMoth != 10 {
		t.Error("a number changed here and not in the shader")
	}
	_ = daytime.Built()
}
