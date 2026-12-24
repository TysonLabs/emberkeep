package main

import (
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

var coverLand = sync.OnceValues(func() (*world.World, *detail.Library) {
	lib, err := detail.ShippedPieces()
	if err != nil {
		panic(err)
	}
	return worldgen.New(1, 1).Generate(), lib
})

func coverGrows(x, z int) bool {
	return worldgen.New(1, 1).Mist(float64(x)+0.5, float64(z)+0.5) == 0
}

func coverMade(w *world.World, lib *detail.Library, q detail.Quality, at [2]int, fine bool) *coverSculpt {
	s := sculptCover(w, lib, coverGrows, q, at, fine)
	for !s.row() {
	}
	return s
}

// The patches the tests look at: the first hearth's pond, the hill west
// of it, and the Hearthyard's lawns with the houses round them.
var coverPlaces = [][2]int{{27, 46}, {28, 46}, {26, 47}, {27, 45}, {25, 46}, {26, 32}, {27, 32}, {29, 32}, {30, 33}, {25, 33}, {28, 33}, {31, 32}}

func TestCoverIsTheSameEveryTimeAndInOpenAir(t *testing.T) {
	w, lib := coverLand()
	total := 0
	for _, at := range coverPlaces {
		for _, fine := range []bool{true, false} {
			a, b := coverMade(w, lib, detail.High, at, fine), coverMade(w, lib, detail.High, at, fine)
			if !reflect.DeepEqual(a.pos, b.pos) || !reflect.DeepEqual(a.col, b.col) {
				t.Fatalf("two sculptings of patch %v differ", at)
			}
			total += a.quads()
			bad := 0
			for i := 0; i < len(a.pos); i += 18 {
				// The middle of the face.
				var mid [3]float32
				for k := 0; k < 3; k++ {
					mid[k] = (a.pos[i+k] + a.pos[i+6+k]) / 2
				}
				x, y, z := int(mid[0]), int(mid[1]), int(mid[2])
				// A doorway is a place with something built over it that a
				// keeper can stand in.
				// (A lily's pad may run under a bridge.)
				if b := w.At(x, y, z); b == world.Air && w.At(x, y-1, z).Opaque() && coverRoofed(w, x, y+1, z) {
					if bad++; bad < 4 {
						t.Errorf("cover at %v stands under a roof or in a doorway", mid)
					}
				}
			}
		}
	}
	if total < 20_000 {
		t.Errorf("%d quads in all the patches: hardly anything grows", total)
	}
}

func TestNothingGrowsBeforeADoorOrOnAPath(t *testing.T) {
	w := new(world.World)
	const y = 50
	for x := 100; x < 120; x++ {
		for z := 100; z < 120; z++ {
			w.Set(x, y, z, world.Grass)
		}
	}
	for x := 104; x <= 112; x++ { // a wall with a doorway at 108
		for up := 1; up <= 4; up++ {
			if x != 108 || up > 2 {
				w.Set(x, y+up, 110, world.Plaster)
			}
		}
	}
	for z := 111; z < 120; z++ {
		w.Set(116, y, z, world.Flagstone)
	}
	for _, c := range []struct{ x, z, want int }{{108, 109, 0}, {108, 111, 0}, {108, 108, 1}, {108, 105, 2}, {106, 109, 2}, {115, 115, 0}, {114, 115, 1}, {112, 115, 2}} {
		if got := coverTread(w, c.x, y, c.z); got != c.want {
			t.Errorf("the grass at %d, %d is trodden %d, want %d", c.x, c.z, got, c.want)
		}
	}
	for _, c := range [][2]int{{108, 109}, {108, 111}, {115, 115}} {
		if k := meadowAt(w, c[0], y, c[1]); k != meadowNone {
			t.Errorf("%v grows at %v, right before a door or on a path's edge", k, c)
		}
	}
	if _, _, ok := ground(w, 108, 110); ok {
		t.Error("the doorway itself counts as open ground")
	}
}

// What a view holds is every patch in reach, near or thin.
func TestCoverStaysWithinItsLimitAtEachQuality(t *testing.T) {
	w, lib := coverLand()
	type made struct {
		at   [2]int
		fine bool
		low  bool
	}
	quads := map[made]int{}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High, detail.Ultra} {
		p := coverPolicyFor(q)
		for _, v := range []struct {
			name string
			x, z float32
		}{{"the first hearth", 896, 1498}, {"the hill west of it", 832, 1507}, {"the far shore", 872, 1440}, {"the Heartwood", 896, 1300}, {"the Hearthyard's lawn", 860, 1030}} {
			sum, most := 0, 0
			n := int(p.far)/propSpan + 1
			for pz := int(v.z)/propSpan - n; pz <= int(v.z)/propSpan+n; pz++ {
				for px := int(v.x)/propSpan - n; px <= int(v.x)/propSpan+n; px++ {
					at := [2]int{px, pz}
					d := coverDistance(at, v.x, v.z)
					if d > p.far {
						continue
					}
					k := made{at, d <= p.fine, q == detail.Low}
					if _, ok := quads[k]; !ok {
						quads[k] = coverMade(w, lib, q, at, k.fine).quads()
					}
					sum += quads[k]
					most = max(most, quads[k])
				}
			}
			t.Logf("%-6v %-22s %6d quads, %5d in the fullest patch; the limit is %d", q, v.name, sum, most, p.most)
			if sum > p.most {
				t.Errorf("at %v from %s cover is %d quads, over its limit of %d", q, v.name, sum, p.most)
			}
		}
	}
	if p := coverPolicyFor(detail.Off); p != (coverPolicy{}) {
		t.Errorf("with Detail off cover is drawn: %+v", p)
	}
}

// A finer setting never shows less ground cover than the one under it:
// Ultra once had no numbers of its own and so drew none.
func TestCoverReachesFartherWithEachQuality(t *testing.T) {
	was := coverPolicyFor(detail.Off)
	for q := detail.Off + 1; q <= detail.Ultra; q++ {
		p := coverPolicyFor(q)
		if p.far <= 0 || p.far < was.far || p.fine < was.fine && q > detail.Low || p.most < was.most {
			t.Errorf("%v has cover %+v, less than %+v at %v", q, p, was, q-1)
		}
		was = p
	}
}

func TestTheShoreFollowsTheWater(t *testing.T) {
	w, lib := coverLand()
	seen := map[string]int{}
	for z := 1380; z < 1500; z++ {
		for x := 800; x < 960; x++ {
			for _, p := range shoreAt(w, x, z, false) {
				seen[p.name]++
				m := lib.Piece(p.name)
				if m == nil {
					t.Fatalf("%q is not in data/pieces", p.name)
				}
				if !m.Passable {
					t.Errorf("%q stops a body in the picture only", p.name)
				}
				if strings.HasPrefix(p.name, "shore_weed") {
					top := p.at[1] - m.Anchor[1] + m.Size[1]
					if y, _, _ := shoreTop(w, x, z); top > (y+1)*detail.Voxels {
						t.Errorf("%s at %d, %d breaks the surface", p.name, x, z)
					}
				}
			}
		}
	}
	t.Log(seen)
	for _, name := range []string{"shore_reed_a", "shore_reed_b", "shore_reed_c", "shore_lily_a", "shore_lily_b", "shore_lily_pink", "shore_lily_white", "shore_weed_a", "shore_weed_b", "shore_shoal_a", "shore_shoal_b", "shore_shoal_c", "shore_marram_a", "shore_marram_b", "shore_shells", "shore_stones_a", "shore_drift", "shore_dragonfly"} {
		if seen[name] == 0 {
			t.Errorf("no %s round the first pond", name)
		}
	}

	// A pond of its own: flowing, decked over and drained it has nothing.
	pond := new(world.World)
	fill := func(b world.BlockID) {
		for z := 200; z < 260; z++ {
			for x := 200; x < 260; x++ {
				pond.Set(x, 49, z, world.Sand)
				pond.Set(x, 50, z, b)
			}
		}
	}
	count := func(what string) (n int) {
		for z := 201; z < 259; z++ {
			for x := 201; x < 259; x++ {
				for _, p := range shoreAt(pond, x, z, false) {
					if what == "" || strings.Contains(p.name, what) {
						n++
					}
				}
			}
		}
		return n
	}
	fill(world.Water)
	if count("lily") == 0 || count("reed") == 0 {
		t.Error("a still pond has no lilies or no reeds")
	}
	fill(world.Flow3)
	if n := count(""); n != 0 {
		t.Errorf("%d pieces on flowing water", n)
	}
	fill(world.Air)
	if n := count("lily") + count("reed") + count("weed"); n != 0 {
		t.Errorf("%d water plants are left in a drained pond", n)
	}
	fill(world.Water)
	for z := 200; z < 260; z++ {
		for x := 200; x < 260; x++ {
			pond.Set(x, 52, z, world.Planks)
		}
	}
	if n := count(""); n != 0 {
		t.Errorf("%d pieces under a deck", n)
	}
}

func TestASetStandsOnABeachWithItsFloatOnTheWater(t *testing.T) {
	w, lib := coverLand()
	kinds := map[string]int{}
	for pz := 30; pz < 60; pz++ {
		for px := 12; px < 44; px++ {
			set := shoreSetOf(w, nil, [2]int{px, pz})
			if set == nil {
				continue
			}
			kinds[set.pieces[0].name]++

			for _, p := range set.pieces {
				if lib.Piece(p.name) == nil {
					t.Fatalf("%q is not in data/pieces", p.name)
				}
				if p.name != "road_rod" {
					continue
				}
				m := lib.Piece(p.name)
				pl := detail.Placement{Turn: uint8(p.turn)}
				for a := range pl.At {
					pl.At[a] = int32(p.at[a])
				}
				v := pl.Voxel(m.Anchor, 38, 3, 0) // its float
				if b := w.At(v[0]>>4, v[1]>>4, v[2]>>4); b != world.Air && b != world.Water {
					t.Errorf("the float of the rod at %d, %d is in %v", set.x, set.z, b)
				}
				if b := w.At(v[0]>>4, v[1]>>4-1, v[2]>>4); b != world.Water {
					t.Errorf("the float of the rod at %d, %d is over %v", set.x, set.z, b)
				}
			}
		}
	}
	t.Log(kinds)
	if len(kinds) < 3 {
		t.Errorf("the ponds have only %d kinds of set, want 3", len(kinds))
	}
}

// An edit has the patch over it, and those beside it, sculpted again;
// what they were stays drawn until then.
func TestAnEditHasTheCoverSculptedAgain(t *testing.T) {
	w, lib := coverLand()
	c := newCover(w, lib, func() detail.Quality { return detail.High }, nil)
	for x := 10; x < 16; x++ {
		c.patches[[2]int{x, 20}] = &coverPatch{}
	}
	c.making = sculptCover(w, lib, nil, detail.High, [2]int{12, 21}, true)
	c.waiting = false
	c.forget([][3]int{{12, 6, 20}})
	for x := 10; x < 16; x++ {
		m := c.patches[[2]int{x, 20}]
		if m == nil {
			t.Fatalf("patch %d is gone", x)
		}
		if m.stale != (x >= 11 && x <= 13) {
			t.Errorf("patch %d: stale %v", x, m.stale)
		}
	}
	if c.making != nil {
		t.Error("a patch of the old world is still in the making")
	}
	if c.settled() {
		t.Error("cover counts as settled right after an edit")
	}
}

// One row of a patch is the least a frame can spend.
func TestARowOfCoverIsShort(t *testing.T) {
	w, lib := coverLand()
	var most, all time.Duration
	for _, at := range coverPlaces {
		s := sculptCover(w, lib, coverGrows, detail.High, at, true)
		for done := false; !done; {
			began := time.Now()
			done = s.row()
			d := time.Since(began)
			most, all = max(most, d), all+d
		}
	}
	t.Logf("%v a patch, the longest row %v", all/time.Duration(len(coverPlaces)), most)
}
