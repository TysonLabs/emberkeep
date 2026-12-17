package carve

import (
	"math"
	"math/bits"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wire"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const floor = 8 // the top of the test floor: blocks at y = 7 are carved

// flat makes a floor of one block over stone, from 64 to 128 on X and Z.
func flat(top world.BlockID) *world.World {
	w := new(world.World)
	for x := 64; x < 128; x++ {
		for z := 64; z < 128; z++ {
			for y := 0; y < floor-1; y++ {
				w.Set(x, y, z, world.Stone)
			}
			w.Set(x, floor-1, z, top)
		}
	}
	return w
}

func rules(t *testing.T) *Rules {
	t.Helper()
	r, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// depth gives how deep a column of a block's top is carved.
func depth(w *world.World, x, z, sx, sz int) int {
	top, second := w.TopLayers(x, floor-1, z)
	bit := uint64(1) << (sz*world.Parts + sx)
	switch {
	case second&bit != 0:
		return 2
	case top&bit != 0:
		return 1
	}
	return 0
}

// columns counts the carved columns of a world's floor by depth, and gives
// the middle of those carved, across X and Z.
func columns(w *world.World) (one, two int, mid [2]float64) {
	n := 0
	for x := 64; x < 128; x++ {
		for z := 64; z < 128; z++ {
			if w.PartAt(x, floor-1, z) == nil {
				continue
			}
			for sz := 0; sz < world.Parts; sz++ {
				for sx := 0; sx < world.Parts; sx++ {
					switch depth(w, x, z, sx, sz) {
					case 2:
						two++
					case 1:
						one++
					default:
						continue
					}
					mid[0] += float64(x) + (float64(sx)+0.5)/world.Parts
					mid[1] += float64(z) + (float64(sz)+0.5)/world.Parts
					n++
				}
			}
		}
	}
	if n > 0 {
		mid[0] /= float64(n)
		mid[1] /= float64(n)
	}
	return one, two, mid
}

// whole says whether every small cube of a block below the top two layers
// is there: carving never goes deeper.
func whole(w *world.World, x, y, z int) bool {
	p := w.PartAt(x, y, z)
	if p == nil {
		return true
	}
	for sy := 0; sy < world.Parts-2; sy++ {
		for sz := 0; sz < world.Parts; sz++ {
			for sx := 0; sx < world.Parts; sx++ {
				if !p.Has(sx, sy, sz) {
					return false
				}
			}
		}
	}
	return true
}

func slam(at [3]float64, yaw float64) Hit {
	return Hit{Move: Slam, Origin: at, Facing: yaw, BlowLength: 6, BlowWidth: 3}
}

func TestTheBuiltInRulesAreRead(t *testing.T) {
	r := rules(t)
	if r.MostLayers != 2 || r.Grounds.MostBlocks != 256 || r.Dungeon.MostBlocks != 1024 || r.MostPerChunk != 64 ||
		r.Regrow.AfterMs != 20000 || r.Regrow.GrowMs != 800 || r.Regrow.Shimmer() != [3]uint8{0x58, 0xC4, 0xFF} || r.Regrow.ShimmerShare != 0.4 || r.HealedBatchMs != 250 || r.Budget.CarvedPerS != 20 || r.Budget.BytesPerS != 4096 {
		t.Errorf("the rules are %+v", r)
	}
	if m := r.Materials["stone"]; m.Light != 0 || m.Heavy == 0 {
		t.Errorf("stone carves %+v: only on a heavy hit", m)
	}
}

func TestAMistakeInTheRulesIsRefused(t *testing.T) {
	good, err := data.Effects.ReadFile("effects/carve.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ from, to, says string }{
		{`"most_layers": 2`, `"most_layers": 3`, "most_layers"},
		{`"sand": {`, `"snow": {`, `"snow" is not a block`},
		{`"weight": "light"`, `"weight": "medium"`, "weight"},
		{`"shape": "path"`, `"shape": "line"`, "shape"},
		{`"slam": {`, `"slap": {`, `"slap" is not a move`},
		{`"carved_per_s": 20`, `"carved_per_s": 0`, "budget"},
		{`"after_ms": 20000`, `"after_ms": 0`, "regrow"},
		{`"grow_ms": 800`, `"grow_ms": 0`, "grow_ms"},
		{`"shimmer_fade_ms": 120`, `"shimmer_fade_ms": 500`, "shimmer_fade_ms"},
		{`"shimmer_share": 0.4`, `"shimmer_share": 1.4`, "shimmer_share"},
		{`"#58C4FF"`, `"sky"`, "shimmer_colour"},
		{`"layers": 2`, `"layers": 0`, "layers"},
		{`"along_blocks": 0.25`, `"along_blocks": 0.25, "width_blocks": 1`, "ellipse"},
		{`"exposed_percent": -12`, `"exposed_percent": -100`, "exposed_percent"},
		{`"exposed_percent": 8`, `"exposed_percent": 101`, "exposed_percent"},
		{`"heavy_layers": 0
    },
    "planks"`, `"heavy_layers": 0, "exposed_percent": 5
    },
    "planks"`, "brick shows the brick tile"},
		{`"grow_steps": 4`, `"grow_steps": 9`, "grow_steps"},
		{`"grow_steps": 4`, `"grow_steps": 1`, "grow_steps"},
		{`"grow_steps": 4,
      "grow_ms": 300`, `"grow_steps": 1,
      "grow_ms": 0`, "grow_steps"},
		{`"grow_ms": 300`, `"grow_ms": 0`, "grow_ms"},
		{`"grow_ms": 300`, `"grow_ms": 1001`, "grow_ms"},
		{`"clip_to_blow": true,`, `"clip_to_blow": true, "grow_steps": 2, "grow_ms": 100,`, "only a path grows"},
	} {
		b := strings.Replace(string(good), c.from, c.to, 1)
		if b == string(good) {
			t.Fatalf("%q is not in carve.json", c.from)
		}
		if _, err := Read("carve.json", []byte(b)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s → %s: %v, want an error saying %q", c.from, c.to, err, c.says)
		}
	}
}

func TestAShieldSlamOnSand(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	at := [3]float64{90.5, floor, 90.5}
	cells := r.plan(w, slam(at, 0), nil)
	Apply(w, cells)
	one, two, mid := columns(w)
	// The middle: an ellipse 1.0 × 0.75 = π·0.75 blocks, 64 columns each;
	// the ring out to 1.75 × 1.25 takes one layer.
	wantTwo := math.Pi * 1 * 0.75 * 64
	wantOne := math.Pi*1.75*1.25*64 - wantTwo
	if math.Abs(float64(two)-wantTwo) > 0.05*wantTwo || math.Abs(float64(one)-wantOne) > 0.05*wantOne {
		t.Errorf("%d columns two deep and %d one deep, want about %.0f and %.0f", two, one, wantTwo, wantOne)
	}
	// 3 blocks ahead, along +X for yaw 0.
	if math.Abs(mid[0]-(at[0]+3)) > 0.05 || math.Abs(mid[1]-at[2]) > 0.05 {
		t.Errorf("the carve's middle is %v, want 3 ahead of %v", mid, at)
	}
	t.Logf("a slam carves %d blocks", len(cells))
	if len(cells) > 24 {
		t.Errorf("a slam carved %d blocks", len(cells))
	}
}

func TestASwingChipsUnderTheTip(t *testing.T) {
	r := rules(t)
	for _, yaw := range []float64{0, math.Pi / 2, 2.2, -1} {
		w := flat(world.Sand)
		at := [3]float64{95.3, floor, 97.7}
		Apply(w, r.plan(w, Hit{Move: Swing, Origin: at, Facing: yaw}, nil))
		one, two, mid := columns(w)
		dx, dz := combat.Turn(yaw, 1.6, -0.4) // ahead, and to the left
		if two != 0 || math.Abs(float64(one)-math.Pi*0.25*0.25*64) > 3 {
			t.Errorf("yaw %v: %d one deep and %d two deep", yaw, one, two)
		}
		if math.Hypot(mid[0]-(at[0]+dx), mid[1]-(at[2]+dz)) > 0.06 {
			t.Errorf("yaw %v: the chip is at %v, want %v", yaw, mid, [2]float64{at[0] + dx, at[2] + dz})
		}
	}
}

func TestEachMaterial(t *testing.T) {
	r := rules(t)
	at := [3]float64{90.5, floor, 90.5}
	for _, c := range []struct {
		top         world.BlockID
		swing, slam bool
	}{
		{world.Sand, true, true},
		{world.Dirt, true, true},
		{world.Grass, true, true},
		{world.Stone, false, true}, // stone only on a heavy hit
		{world.Brick, false, false},
		{world.Planks, false, false},
		{world.Log, false, false},
		{world.Leaves, false, false},
	} {
		w := flat(c.top)
		if got := len(r.plan(w, Hit{Move: Swing, Origin: at}, nil)) > 0; got != c.swing {
			t.Errorf("a swing on %v carves: %v", c.top, got)
		}
		if got := len(r.plan(w, slam(at, 0), nil)) > 0; got != c.slam {
			t.Errorf("a slam on %v carves: %v", c.top, got)
		}
	}
	// A material's layers bound what a zone asks.
	soft := new(Rules)
	*soft = *r
	soft.Materials = map[string]Material{"sand": {Light: 1, Heavy: 1}}
	w := flat(world.Sand)
	Apply(w, soft.plan(w, slam(at, 0), nil))
	if one, two, _ := columns(w); two != 0 || one == 0 {
		t.Errorf("sand that takes 1 layer on a heavy hit: %d one deep, %d two deep", one, two)
	}
	// Water never: it is not a block that has parts.
	w = flat(world.Water)
	if got := r.plan(w, slam(at, 0), nil); len(got) != 0 {
		t.Errorf("a slam on water carved %v", got)
	}
	// A floor with something on it is not open to the air.
	w = flat(world.Sand)
	for x := 90; x < 97; x++ {
		for z := 87; z < 94; z++ {
			w.Set(x, floor, z, world.Planks)
		}
	}
	if got := r.plan(w, slam(at, 0), nil); len(got) != 0 {
		t.Errorf("a covered floor was carved: %v", got)
	}
}

// TestNeverDeeperThanTwo hits the same ground again and again: no column
// goes deeper than two layers, and nothing below them is touched.
func TestNeverDeeperThanTwo(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 200; i++ {
		at := [3]float64{88 + rng.Float64()*4, floor, 88 + rng.Float64()*4}
		h := slam(at, rng.Float64()*2*math.Pi)
		if i%2 == 1 {
			h = Hit{Move: Swing, Origin: at, Facing: rng.Float64() * 2 * math.Pi}
		}
		for _, c := range r.plan(w, h, nil) {
			if c.Second&^c.Top != 0 {
				t.Fatalf("a column is gone in the second layer and not the top: %+v", c)
			}
			Apply(w, []Cell{c})
		}
	}
	two := 0
	for x := 64; x < 128; x++ {
		for z := 64; z < 128; z++ {
			if w.At(x, floor-1, z) != world.Sand || !whole(w, x, floor-1, z) || w.PartAt(x, floor-2, z) != nil {
				t.Fatalf("block %d, %d was carved below its top two layers", x, z)
			}
			_, second := w.TopLayers(x, floor-1, z)
			two += bits.OnesCount64(second)
		}
	}
	if two == 0 {
		t.Error("nothing was carved two deep")
	}
}

func TestACarveSkipsWhatIsProtected(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	at := [3]float64{90.5, floor, 90.5}
	cells := r.plan(w, slam(at, 0), func(x, y, z int) bool { return x == 93 })
	for _, c := range cells {
		if c.Block[0] == 93 {
			t.Fatalf("a protected block was carved: %+v", c)
		}
	}
	if len(cells) == 0 {
		t.Fatal("nothing was carved")
	}
}

func TestPathsOfTheCreatures(t *testing.T) {
	r := rules(t)
	from := [3]float64{90.5, floor, 90.5}
	// A Cinderhound that skids 4.5 blocks along +Z furrows the last 1.5.
	w := flat(world.Sand)
	Apply(w, r.plan(w, Hit{Move: CinderhoundSkid, Origin: from, Facing: math.Pi / 2, Travel: 4.5}, nil))
	one, two, mid := columns(w)
	if two != 0 || math.Abs(float64(one)-1.5*0.5*64) > 4 || math.Abs(mid[0]-from[0]) > 0.05 || math.Abs(mid[1]-(from[2]+3.75)) > 0.05 {
		t.Errorf("the furrow: %d columns, middle %v", one, mid)
	}
	// A Brambleback rolls 8 blocks and leaves a track 1 wide; a heavy hit,
	// so the stone ring carves too.
	w = flat(world.Stone)
	Apply(w, r.plan(w, Hit{Move: BramblebackRoll, Origin: from, Facing: 0, Travel: 8}, nil))
	if one, two, _ := columns(w); two != 0 || math.Abs(float64(one)-8*64) > 10 {
		t.Errorf("the roll's track: %d one deep, %d two deep", one, two)
	}
	// A Sproutling lands on a disc of 0.5.
	w = flat(world.Sand)
	Apply(w, r.plan(w, Hit{Move: SproutlingLand, Origin: from}, nil))
	if one, _, mid := columns(w); math.Abs(float64(one)-math.Pi*0.25*64) > 3 || math.Hypot(mid[0]-from[0], mid[1]-from[2]) > 0.05 {
		t.Errorf("the landing: %d columns at %v", one, mid)
	}
}

func TestChunksToDrawAgain(t *testing.T) {
	got := Chunks([][3]int{{40, 7, 40}, {31, 7, 40}, {32, 7, 50}})
	want := map[[3]int]bool{{1, 0, 1}: true, {0, 0, 1}: true}
	if len(got) != len(want) {
		t.Errorf("chunks %v, want %v", got, want)
	}
	for _, c := range got {
		if !want[c] {
			t.Errorf("chunk %v was not asked for", c)
		}
	}
}

// ground starts the carving of a test place: arrival at (80.5, 80.5), the
// target at (100.5, 100.5).
func ground(t *testing.T, r *Rules, w *world.World) *Ground {
	return NewGround(r, r.Grounds, proto.Grounds, w, Spots{Arrival: [2]float64{80.5, 80.5}, Target: [2]float64{100.5, 100.5}}, nil)
}

// replica is a game's copy of a world: it takes the events as a game does.
func replay(w *world.World, evs []proto.Event) {
	for _, e := range evs {
		switch e := e.(type) {
		case proto.Carved:
			Apply(w, e.Cells)
		case proto.Healed:
			Heal(w, e.Blocks)
		}
	}
}

func TestTheProtectedSpotsNeverChange(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	g := ground(t, r, w)
	rng := rand.New(rand.NewPCG(3, 4))
	now := 0.0
	for i := 0; i < 2000; i++ {
		now += 0.1
		at := [3]float64{70 + rng.Float64()*40, floor, 70 + rng.Float64()*40}
		g.Carve(now, slam(at, rng.Float64()*2*math.Pi), 0)
		g.Tick(now)
	}
	for x := 64; x < 128; x++ {
		for z := 64; z < 128; z++ {
			if w.PartAt(x, floor-1, z) != nil && g.Protected(x, floor-1, z) {
				t.Errorf("protected block %d, %d was carved", x, z)
			}
		}
	}
	for _, b := range [][3]int{{80, 7, 80}, {78, 7, 80}, {82, 7, 80}, {100, 7, 100}, {99, 7, 100}, {101, 7, 100}} {
		if !g.Protected(b[0], b[1], b[2]) {
			t.Errorf("block %v is not protected", b)
		}
	}
	if g.Protected(84, 7, 80) || g.Protected(102, 7, 100) {
		t.Error("a block outside the spots is protected")
	}
}

func TestTheCaps(t *testing.T) {
	built := rules(t)
	r := new(Rules)
	*r = *built
	r.Grounds.MostBlocks = 100 // under 64 for each of the floor's 4 chunks
	w := flat(world.Sand)
	g := ground(t, r, w)
	rng := rand.New(rand.NewPCG(5, 6))
	var heard []proto.Event
	now := 0.0
	for i := 0; i < 3000; i++ {
		now += 0.06 // no faster than the budget lets through
		at := [3]float64{66 + rng.Float64()*60, floor, 66 + rng.Float64()*60}
		heard = append(heard, g.Carve(now, Hit{Move: Swing, Origin: at, Facing: rng.Float64() * 7}, 0)...)
		heard = append(heard, g.Tick(now)...)
		if g.Carved() > r.Grounds.MostBlocks {
			t.Fatalf("%d blocks are carved", g.Carved())
		}
		for c, n := range g.perChunk {
			if n > r.MostPerChunk {
				t.Fatalf("chunk %v holds %d carved blocks", c, n)
			}
		}
	}
	if g.Carved() < r.Grounds.MostBlocks*9/10 {
		t.Errorf("only %d carved: the cap was not reached", g.Carved())
	}
	// A game told everything has the same floor.
	copyOf := flat(world.Sand)
	replay(copyOf, append(heard, g.Tick(now+1)...))
	if !copyOf.Same(w) {
		t.Error("a game told every event has another floor")
	}
	// The per-chunk cap: one chunk filled with carves.
	w = flat(world.Sand)
	g = ground(t, r, w)
	now = 0
	for x := 64; x < 96; x++ {
		for z := 64; z < 72; z++ {
			now += 0.06
			g.Carve(now, Hit{Move: Swing, Origin: [3]float64{float64(x) + 0.5 - 1.6, floor, float64(z) + 0.5 + 0.4}}, 0)
		}
	}
	if n := g.perChunk[[3]int{2, 0, 2}]; n != r.MostPerChunk {
		t.Errorf("the chunk holds %d carved blocks, want %d", n, r.MostPerChunk)
	}
}

// TestTheBudget carves as fast as can be: no more than 20 Carved events,
// and 4 KB of Carved and Healed, in any second.
func TestTheBudget(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	g := ground(t, r, w)
	type sent struct {
		at     float64
		bytes  int
		carved bool
	}
	var log []sent
	rng := rand.New(rand.NewPCG(7, 8))
	for k := 0; k < 4000; k++ {
		now := float64(k) / 200 // 200 hits a second, slams and swings
		at := [3]float64{68 + rng.Float64()*56, floor, 68 + rng.Float64()*56}
		h := slam(at, rng.Float64()*7)
		if k%3 > 0 {
			h = Hit{Move: Swing, Origin: at, Facing: rng.Float64() * 7}
		}
		evs := append(g.Carve(now, h, uint32(k)), g.Tick(now)...)
		for _, e := range evs {
			b, _ := wire.Append(nil, e)
			_, carved := e.(proto.Carved)
			log = append(log, sent{now, len(b), carved})
		}
	}
	most, mostBytes := 0, 0
	for i := range log {
		n, b := 0, 0
		for j := i; j < len(log) && log[j].at < log[i].at+1; j++ {
			b += log[j].bytes
			if log[j].carved {
				n++
			}
		}
		most, mostBytes = max(most, n), max(mostBytes, b)
	}
	if most > r.Budget.CarvedPerS || mostBytes > r.Budget.BytesPerS {
		t.Errorf("in one second: %d Carved and %d bytes", most, mostBytes)
	}
	if most < r.Budget.CarvedPerS/2 {
		t.Errorf("at most %d Carved in a second: the budget lets too little through", most)
	}
	t.Logf("busiest second: %d Carved, %d bytes", most, mostBytes)
}

func TestHealedWaitsForRoomInTheByteBudget(t *testing.T) {
	built := rules(t)
	r := new(Rules)
	*r = *built
	r.Regrow.AfterMs = 1
	w := flat(world.Sand)
	h := slam([3]float64{90.5, floor, 90.5}, 0)
	cells := r.plan(w, h, nil)
	// This is a valid tuned budget with exactly enough room for the carve,
	// but not for a Healed in the same sliding second.
	r.Budget.BytesPerS = size(proto.Carved{World: proto.Grounds, Seed: 1, Cells: cells})
	if r.Budget.BytesPerS < 64 {
		t.Fatalf("the test carve is only %d bytes", r.Budget.BytesPerS)
	}
	g := ground(t, r, w)
	carved := g.Carve(0, h, 1)
	if len(carved) != 1 {
		t.Fatalf("the carve gave %v", carved)
	}
	if healed := g.Tick(0.002); healed != nil {
		t.Fatalf("Healed exceeded the byte budget: %v", healed)
	}
	if g.Carved() != 0 {
		t.Fatalf("the due ground did not regrow while its message waited")
	}
	if healed := g.Tick(1); len(healed) != 1 {
		t.Fatalf("the waiting Healed was not sent when budget room returned: %v", healed)
	}
}

func TestRegrow(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	g := ground(t, r, w)
	a := [3]float64{90.5, floor, 90.5}
	b := [3]float64{110.5, floor, 90.5}
	first := g.Carve(0, slam(a, 0), 1)
	second := g.Carve(5, slam(b, 0), 2)
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("the carves gave %v and %v", first, second)
	}
	// A telegraph covers the first until 21 s.
	g.Telegraph(7, combat.Area{Form: combat.Circle, At: [3]float64{93.5, floor, 90.5}, Radius: 1.5}, 21)
	var heard []proto.Event
	for now := 0.0; now <= 30; now += 0.05 {
		for _, e := range g.Tick(now) {
			h := e.(proto.Healed)
			heard = append(heard, h)
			switch {
			case now < 20:
				t.Fatalf("ground grew back at %.2f s, before 20 s", now)
			case now < 21:
				// Only blocks outside the telegraph.
				for _, blk := range h.Blocks {
					if g.covered(blk, 20.9) {
						t.Errorf("block %v under a telegraph grew back at %.2f", blk, now)
					}
				}
			}
		}
	}
	if g.Carved() != 0 {
		t.Errorf("%d blocks are still carved", g.Carved())
	}
	if len(heard) < 2 {
		t.Errorf("heard %d Healed: the telegraph held nothing back", len(heard))
	}
	if !w.Same(flat(world.Sand)) {
		t.Error("the floor is not whole again")
	}
}

func TestHealedIsBatched(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	g := ground(t, r, w)
	for i := 0; i < 10; i++ {
		g.Carve(float64(i)*0.06, Hit{Move: Swing, Origin: [3]float64{70 + 4*float64(i), floor, 100}}, 0)
	}
	var times []float64
	for now := 0.0; now < 25; now += 0.016 {
		if len(g.Tick(now)) > 0 {
			times = append(times, now)
		}
	}
	for i := 1; i < len(times); i++ {
		if times[i]-times[i-1] < r.HealedBatchMs/1000-1e-9 {
			t.Errorf("two Healed %.3f s apart", times[i]-times[i-1])
		}
	}
	if len(times) < 2 || len(times) > 4 {
		t.Errorf("%d Healed for 10 blocks carved 60 ms apart", len(times))
	}
}

func TestHealAll(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	g := ground(t, r, w)
	copyOf := flat(world.Sand)
	replay(copyOf, g.Carve(0, slam([3]float64{90.5, floor, 90.5}, 0), 0))
	replay(copyOf, g.Carve(1, slam([3]float64{90.5, floor, 110.5}, 0), 0))
	all := g.HealAll(2)
	replay(copyOf, all)
	if len(all) != 1 || g.Carved() != 0 || !w.Same(flat(world.Sand)) || !copyOf.Same(w) {
		t.Errorf("after HealAll: %v, %d carved", all, g.Carved())
	}
	if again := g.HealAll(3); again != nil {
		t.Errorf("a second HealAll gave %v", again)
	}
}

// TestACarveOfABlockThatGrewBackIsToldWhole checks a block that grew back
// and is carved again before the Healed is sent: the Carved gives its whole
// top, and the Healed does not name it, so a game ends with what the server
// has.
func TestACarveOfABlockThatGrewBackIsToldWhole(t *testing.T) {
	r := rules(t)
	w := flat(world.Sand)
	g := ground(t, r, w)
	copyOf := flat(world.Sand)
	at := [3]float64{90.5, floor, 90.5}
	replay(copyOf, g.Carve(0, slam(at, 0), 0))
	replay(copyOf, g.Tick(0.1)) // the batch clock starts
	g.healedYet, g.lastHealed = true, 19.9
	replay(copyOf, g.Tick(20.0)) // grown back, not yet told
	replay(copyOf, g.Carve(20.01, slam(at, 0), 0))
	replay(copyOf, g.Tick(20.3))
	if !copyOf.Same(w) || g.Carved() == 0 {
		t.Errorf("the game's floor differs from the server's (%d carved)", g.Carved())
	}
}

// TestTheFurrowGrows: the Cinderhound's furrow is carved in 4 steps, from
// its hit to 300 ms later, each a further quarter of the last 1.5 blocks
// of the slide from its start. Together they are the whole furrow, as one
// hit makes it; a move that does not grow carves once, when its travel
// ends.
func TestTheFurrowGrows(t *testing.T) {
	r := rules(t)
	times := r.Times(CinderhoundSkid, 0.8, 1.0)
	want := []float64{0.8, 0.9, 1.0, 1.1}
	if len(times) != len(want) {
		t.Fatalf("the furrow carves at %v, want %v", times, want)
	}
	for i := range want {
		if math.Abs(times[i]-want[i]) > 1e-9 {
			t.Fatalf("the furrow carves at %v, want %v", times, want)
		}
	}
	if got := r.Times(BramblebackRoll, 0.6, 1.0); len(got) != 1 || got[0] != 1.0 {
		t.Errorf("the roll carves at %v, want once at its rest", got)
	}
	if got := r.Times(SproutlingLand, 1.0, 1.0); len(got) != 1 || got[0] != 1.0 {
		t.Errorf("the landing carves at %v, want once at its hit", got)
	}
	from := [3]float64{90.5, floor, 90.5}
	skid := Hit{Move: CinderhoundSkid, Origin: from, Facing: math.Pi / 2, Travel: 4.5}
	grown := flat(world.Sand)
	reach := 0.0
	for step := 1; step <= len(times); step++ {
		h := skid
		h.Step, h.Steps = step, len(times)
		Apply(grown, r.plan(grown, h, nil))
		one, _, _ := columns(grown)
		// The far end of the carve so far, along +Z from the start of the
		// furrow: a quarter of 1.5 blocks more each step.
		far := 0.0
		for z := 64; z < 128; z++ {
			for sz := 0; sz < world.Parts; sz++ {
				if depth(grown, 90, z, 4, sz) > 0 || depth(grown, 90, z, 3, sz) > 0 {
					far = max(far, float64(z)+(float64(sz)+0.5)/world.Parts-(from[2]+3))
				}
			}
		}
		if wantFar := 1.5 * float64(step) / 4; math.Abs(far-wantFar) > 1.0/world.Parts {
			t.Errorf("step %d reaches %.3f along the furrow, want %.3f (%d columns)", step, far, wantFar, one)
		}
		if far <= reach {
			t.Errorf("step %d reaches no further than the last", step)
		}
		reach = far
	}
	whole := flat(world.Sand)
	Apply(whole, r.plan(whole, skid, nil))
	if !whole.Same(grown) {
		t.Error("the steps together are not the whole furrow")
	}
	// A step outside its steps carves nothing.
	bad := skid
	bad.Step, bad.Steps = 5, 4
	if cells := r.plan(flat(world.Sand), bad, nil); len(cells) != 0 {
		t.Errorf("step 5 of 4 carved %d blocks", len(cells))
	}
}

// TestTheExposedTints: the built-in tints of carved faces, as shares of
// the exposed tiles the atlas paints.
func TestTheExposedTints(t *testing.T) {
	got := rules(t).ExposedShares()
	want := map[world.Tile]float64{world.TileSandExposed: -0.12, world.TileDirtExposed: -0.10, world.TileStoneExposed: 0.08}
	if len(got) != len(want) {
		t.Fatalf("tints %v, want %v", got, want)
	}
	for k, v := range want {
		if math.Abs(got[k]-v) > 1e-12 {
			t.Errorf("tints %v, want %v", got, want)
		}
	}
}
