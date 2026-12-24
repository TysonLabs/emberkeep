package impact

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// ground gives a flat ground of one block.
func ground(b world.BlockID) func(x, z float64) world.BlockID {
	return func(float64, float64) world.BlockID { return b }
}

// slamAt is a shield slam in the middle of a 6 × 3 strip in front of a
// player at the origin, facing +X, on a ground.
func slamAt(seed uint32, b world.BlockID) Hit {
	s := &Shape{Side: Step}
	for x := 0.0; x < 6; x += Step {
		for z := -1.5; z < 1.5; z += Step {
			s.Squares = append(s.Squares, [3]float32{float32(x), 8, float32(z)})
		}
	}
	return Hit{Move: MoveSlam, Seed: seed, At: [3]float64{3, 8, 0}, From: [3]float64{0, 8, 0}, Shape: s, Ground: ground(b)}
}

// of gives the pieces of one kind.
func of(ps []Piece, kind string) []Piece {
	var out []Piece
	for _, p := range ps {
		if p.Kind == kind {
			out = append(out, p)
		}
	}
	return out
}

// TestTwoGamesThrowTheSamePiecesForTheSameHit is the co-op rule: two
// games that are given the same hit throw the same pieces the same way,
// whatever each threw before it, and keep them the same as they fly.
func TestTwoGamesThrowTheSamePiecesForTheSameHit(t *testing.T) {
	t.Cleanup(func() { SetQuality(High) })
	for _, b := range []world.BlockID{world.Sand, world.Stone, world.Grass, world.Planks, world.Dirt} {
		var a, c Effects
		// The second game has seen other hits first, and time has passed.
		c.Emit(Hit{Move: MoveSwing, Seed: 99, At: [3]float64{-5, 8, -5}, Ground: ground(world.Stone)})
		c.Pass(0.2)
		hit := slamAt(HitSeed(1, 2, int64(MoveSlam), 4321), b)
		a.Slam(hit)
		c.Slam(hit)
		mine := func(e *Effects) []Piece {
			var out []Piece
			for _, p := range e.Pieces() {
				if p.Age <= 0 && p.Pos[0] > -1 { // this hit's: new, and not near the swing
					out = append(out, p)
				}
			}
			return out
		}
		pa, pc := mine(&a), mine(&c)
		if len(pa) == 0 || !slices.Equal(pa, pc) {
			t.Fatalf("%v: the two games threw different pieces for the same hit (%d and %d)", b, len(pa), len(pc))
		}
		for range 30 {
			a.Pass(1.0 / 60)
			c.Pass(1.0 / 60)
		}
		if !slices.Equal(a.Pieces(), c.Pieces()[len(c.Pieces())-len(a.Pieces()):]) {
			t.Errorf("%v: the same pieces flew differently", b)
		}
	}
	var a, c Effects
	a.Emit(slamAt(7, world.Sand))
	c.Emit(slamAt(8, world.Sand))
	if slices.Equal(a.Pieces(), c.Pieces()) {
		t.Error("two seeds threw the same pieces")
	}
}

func TestHitSeedIsTheSameForTheSameNumbers(t *testing.T) {
	if HitSeed(1, 2, 3) != HitSeed(1, 2, 3) {
		t.Error("the same numbers gave different seeds")
	}
	seen := map[uint32]bool{}
	for i := range int64(1000) {
		seen[HitSeed(1, 3, 2, i)] = true
	}
	if len(seen) < 999 || HitSeed(1, 2) == HitSeed(2, 1) {
		t.Errorf("seeds repeat: %d of 1000 differ", len(seen))
	}
}

// The tables of spec sections 5 and 6: how many each move throws, and
// what each material adds.
func TestEachMoveAndMaterialThrowsWhatTheTablesSay(t *testing.T) {
	plainGrounds(t)
	SetQuality(High)
	count := func(h Hit) map[string]int {
		var e Effects
		e.Emit(h)
		n := map[string]int{}
		for _, p := range e.Pieces() {
			n[p.Kind]++
		}
		return n
	}
	swing := func(b world.BlockID) Hit {
		return Hit{Move: MoveSwing, Seed: 3, At: [3]float64{0, 8, 0}, Ground: ground(b)}
	}
	for _, c := range []struct {
		name string
		hit  Hit
		want map[string]int
	}{
		{"swing on sand", swing(world.Sand), map[string]int{"debris": 8, "dust": 2}},
		{"swing on dirt", swing(world.Dirt), map[string]int{"debris": 8, "dust": 2}},
		{"swing on grass", swing(world.Grass), map[string]int{"debris": 8, "blade": 5, "dust": 1}},
		{"swing on stone", swing(world.Stone), map[string]int{"debris": 8, "spark": 6}},
		{"swing on brick", swing(world.Brick), map[string]int{"debris": 8, "spark": 6}},
		{"swing on planks", swing(world.Planks), map[string]int{"debris": 8, "splinter": 4}},
		{"swing on leaves", swing(world.Leaves), map[string]int{"debris": 8}},
		{"slam on sand", slamAt(1, world.Sand), map[string]int{"debris": 30, "dust": 10}},
		{"slam on dirt", slamAt(1, world.Dirt), map[string]int{"debris": 30, "dust": 8}},
		{"slam on grass", slamAt(1, world.Grass), map[string]int{"debris": 30, "blade": 14, "dust": 6}},
		{"slam on stone", slamAt(1, world.Stone), map[string]int{"debris": 30, "spark": 14}},
		{"slam on a log", slamAt(1, world.Log), map[string]int{"debris": 30, "splinter": 10}},
		{"sproutling landing", Hit{Move: MoveSproutlingLand, Ground: ground(world.Sand)}, map[string]int{"debris": 10, "dust": 8}}, // spec 9.4: 8 puffs on the circle edge
		{"cinderhound skid", Hit{Move: MoveCinderhoundSkid, Ground: ground(world.Sand)}, map[string]int{"debris": 12}},
		{"dodge start", Hit{Move: MoveDodgeStart, Ground: ground(world.Sand)}, map[string]int{"dust": 3}},
		{"dodge end", Hit{Move: MoveDodgeEnd, Ground: ground(world.Sand)}, map[string]int{"dust": 2}},
		{"swing on a target", Hit{Move: MoveSwingTarget}, map[string]int{"dust": 2}},
	} {
		got := count(c.hit)
		if len(got) != len(c.want) {
			t.Errorf("%s: threw %v, want %v", c.name, got, c.want)
			continue
		}
		for k, n := range c.want {
			if got[k] != n {
				t.Errorf("%s: threw %v, want %v", c.name, got, c.want)
				break
			}
		}
	}
}

func TestPiecesAreTheGroundsColourAndCubesOfOnePart(t *testing.T) {
	plainGrounds(t)
	var e Effects
	e.Emit(slamAt(5, world.Sand))
	for _, p := range of(e.Pieces(), kindDebris) {
		if p.Size != [3]float64{0.125, 0.125, 0.125} {
			t.Fatalf("a piece is %v, want a cube of 0.125 block", p.Size)
		}
		// Sand's average is warm: red above blue, within 8% each way.
		if p.Colour.R <= p.Colour.B || p.Colour.A != 255 {
			t.Fatalf("a piece of sand is %v", p.Colour)
		}
	}
}

// Slam pieces fly mostly the way the slam faces, swing pieces away from
// the one who struck within 35°, skid pieces back within 25°.
func TestPiecesFlyTheWayTheTableSays(t *testing.T) {
	angle := func(v [3]float64, aim float64) float64 {
		d := math.Atan2(v[2], v[0]) - aim
		return math.Abs(math.Remainder(d, 2*math.Pi)) * 180 / math.Pi
	}
	within := 0
	total := 0
	for seed := range uint32(40) {
		var e Effects
		e.Emit(slamAt(seed, world.Sand))
		for _, p := range of(e.Pieces(), kindDebris) {
			total++
			if angle(p.Vel, 0) <= 70+1e-9 {
				within++
			}
		}
	}
	if share := float64(within) / float64(total); math.Abs(share-0.7) > 0.05 {
		t.Errorf("%.2f of slam pieces fly within 70° of its facing, want 0.70", share)
	}
	var e Effects
	e.Emit(Hit{Move: MoveSwing, Seed: 9, At: [3]float64{0, 8, 0}, From: [3]float64{0, 8, 0}, Ground: ground(world.Dirt)})
	tip := [3]float64{1.6, 0, 0.4} // forward 1.6, right 0.4, facing +X
	away := math.Atan2(tip[2], tip[0])
	for _, p := range of(e.Pieces(), kindDebris) {
		if a := angle(p.Vel, away); a > 35+12 { // the spread, and the chip's own width
			t.Errorf("a swing piece flies %v° from away", a)
		}
	}
	e = Effects{}
	e.Emit(Hit{Move: MoveCinderhoundSkid, Seed: 9, Facing: math.Pi / 2, Ground: ground(world.Sand)})
	for _, p := range of(e.Pieces(), kindDebris) {
		if a := angle(p.Vel, -math.Pi/2); a > 25+1e-9 {
			t.Errorf("a skid piece flies %v° from back", a)
		}
	}
}

// A slam's pieces bounce twice, keeping 35% then 20%, lie still, never go
// through the ground, and are gone after 1500 ms; they shrink over the
// last 500, scale 1 to 0 with ease-in quad.
func TestSlamPiecesBounceTwiceAndShrinkAway(t *testing.T) {
	plainGrounds(t)
	var e Effects
	e.Emit(slamAt(2, world.Dirt))
	floor := 8 + 0.125/2
	for i := 0; i < 89; i++ { // 1.483 s
		e.Pass(1.0 / 60)
		for _, p := range e.parts[poolDebris] {
			if p.pos[1] < floor-1e-9 {
				t.Fatalf("a piece fell through the ground")
			}
			if p.bounced > 2 {
				t.Fatalf("a piece bounced %d times", p.bounced)
			}
		}
	}
	for _, p := range e.parts[poolDebris] {
		if p.vel != [3]float64{} || p.bounced != 2 {
			t.Errorf("a piece still moves after its two bounces: %v, %d bounces", p.vel, p.bounced)
		}
	}
	p := particle{life: 1.5, shrinkAt: 1}
	for _, c := range []struct{ age, want float64 }{{0.5, 1}, {1, 1}, {1.25, 0.75}, {1.5, 0}} {
		p.age = c.age
		if got := p.scale(); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("scale at %v s = %v, want %v", c.age, got, c.want)
		}
	}
	if len(e.parts[poolDebris]) != 30 {
		t.Errorf("%d pieces before 1500 ms, want 30", len(e.parts[poolDebris]))
	}
	e.Pass(0.02)
	if len(e.parts[poolDebris]) != 0 {
		t.Errorf("%d pieces after 1500 ms", len(e.parts[poolDebris]))
	}
}

// The dust wave starts 18 to 158 ms after the slam (380 to 520 ms of the
// move), further out the later, at 6 blocks a second.
func TestTheSlamsDustIsAWaveMovingOut(t *testing.T) {
	var e Effects
	h := slamAt(4, world.Sand)
	e.Emit(h)
	for _, p := range e.parts[poolPuffs] {
		delay := -p.age
		if delay < 0.018-1e-9 || delay > 0.158+1e-9 {
			t.Fatalf("a puff starts %v s after the hit", delay)
		}
		d := math.Hypot(p.pos[0]-h.At[0], p.pos[2]-h.At[2])
		if want := 0.3 + 6*delay; math.Abs(d-want) > 1e-9 {
			t.Errorf("a puff %v s late is %v from the middle, want %v", delay, d, want)
		}
	}
}

func TestTheQualityCapsWhatIsThrown(t *testing.T) {
	plainGrounds(t)
	t.Cleanup(func() { SetQuality(High) })
	for _, c := range []struct {
		q                   Quality
		debris, puffs, bits int
		tenDebris, tenPuffs int
	}{
		{High, 30, 10, 0, 300, 64},
		{Low, 10, 10, 0, 96, 24}, // a third of the cubes (#479)
		{EffectsOff, 0, 8, 0, 0, 8},
	} {
		SetQuality(c.q)
		var e Effects
		e.Slam(slamAt(1, world.Sand))
		if d, p, b := e.Live(); d != c.debris || p != c.puffs || b != c.bits {
			t.Errorf("%v: one slam threw %d pieces, %d puffs, %d bits; want %d, %d, %d", c.q, d, p, b, c.debris, c.puffs, c.bits)
		}
		for i := range 20 {
			e.Slam(slamAt(uint32(i), world.Sand))
		}
		if d, p, _ := e.Live(); d != c.tenDebris || p != c.tenPuffs {
			t.Errorf("%v: many slams leave %d pieces and %d puffs, want the caps %d and %d", c.q, d, p, c.tenDebris, c.tenPuffs)
		}
	}
	SetQuality(High)
	var e Effects
	for i := range 20 {
		e.Emit(slamAt(uint32(i), world.Stone))
	}
	if _, _, b := e.Live(); b != 120 {
		t.Errorf("many slams on stone leave %d sparks, want the cap 120", b)
	}
}

// Past the cap the oldest shrink away over 300 ms instead of popping.
func TestPastTheCapTheOldestShrinkAway(t *testing.T) {
	plainGrounds(t)
	var e Effects
	for i := range 10 {
		e.Emit(slamAt(uint32(i), world.Dirt))
	}
	if d, _, _ := e.Live(); d != 300 {
		t.Fatalf("%d pieces live, want 300", d)
	}
	e.Emit(slamAt(77, world.Dirt))
	all, _, _ := e.Count()
	live, _, _ := e.Live()
	if all != 330 || live != 300 {
		t.Fatalf("after one more slam: %d pieces, %d live; want 330 and 300", all, live)
	}
	oldest := e.parts[poolDebris][0]
	if !oldest.forced || oldest.life-oldest.age > 0.3+1e-9 || oldest.scale() != 1 {
		t.Errorf("the oldest piece does not start a 300 ms shrink: %+v", oldest)
	}
	e.Pass(0.15)
	if s := e.parts[poolDebris][0].scale(); s >= 1 || s <= 0 {
		t.Errorf("half way through its shrink the oldest is at scale %v", s)
	}
	e.Pass(0.16)
	if all, _, _ := e.Count(); all != 300 {
		t.Errorf("after the shrink %d pieces, want 300", all)
	}
}

func TestForcingAnAlreadyShrinkingParticleDoesNotMakeItGrow(t *testing.T) {
	t.Cleanup(func() { SetQuality(High) })
	SetQuality(High)
	var e Effects
	// Four players each slamming four times a second fill the bits pool
	// with twelve planks slams in 3/4 second. The oldest splinters have
	// begun their natural shrink when the next slam needs their places.
	for i := range 12 {
		e.Emit(slamAt(uint32(i), world.Planks))
		e.Pass(1.0 / 16)
	}
	oldest := &e.parts[poolBits][0]
	if oldest.kind != kindSplinter || oldest.age <= oldest.shrinkAt {
		t.Fatalf("the oldest bit is not a naturally shrinking splinter: %+v", oldest)
	}
	before := oldest.scale()
	e.Emit(slamAt(13, world.Planks))
	after := e.parts[poolBits][0].scale()
	if after > before {
		t.Fatalf("forcing the oldest particle to shrink changed its scale from %v to %v", before, after)
	}
}

// At Off, a sand slam's ten delayed puffs are more than the pool's cap
// of eight. Puffs removed before their delay ends must stay hidden until
// Pass discards them: DrawThrown treats every puff of age zero as visible
// and puffLook cannot choose a frame for a zero lifetime.
func TestDelayedPuffsForcedOutByTheCapStayHidden(t *testing.T) {
	t.Cleanup(func() { SetQuality(High) })
	SetQuality(EffectsOff)
	var e Effects
	e.Emit(slamAt(1, world.Sand))
	forced := 0
	for _, p := range e.parts[poolPuffs] {
		if !p.forced {
			continue
		}
		forced++
		if p.age >= 0 {
			t.Fatalf("a delayed puff forced out by the cap is visible with age %v and life %v", p.age, p.life)
		}
	}
	if forced != 2 {
		t.Fatalf("%d delayed puffs forced out, want 2", forced)
	}
}

// Changing the live setting from High to Low while debris is in the air
// must apply Low's caps on the next frame, even if no other hit arrives.
func TestLoweringQualityReconcilesParticlesAlreadyInTheAir(t *testing.T) {
	t.Cleanup(func() { SetQuality(High) })
	SetQuality(High)
	var e Effects
	for i := range 10 {
		e.Emit(slamAt(uint32(i), world.Dirt))
	}
	SetQuality(Low)
	e.Pass(1.0 / 60)
	d, p, b := e.Live()
	c := CapsOf(Low)
	if d > c.Debris || p > c.Puffs || b > c.Bits {
		t.Fatalf("after changing to Low, %d debris, %d puffs and %d bits remain live; caps are %+v", d, p, b, c)
	}
	ad, ap, ab := e.Count()
	if ad > 2*c.Debris || ap > 2*c.Puffs || ab > 2*c.Bits {
		t.Fatalf("after changing to Low, totals %d, %d, %d exceed twice the caps %+v", ad, ap, ab, c)
	}
}

// TestFourPlayersSpammingSlamsKeepTheCaps runs four players slamming at
// four times the fastest a slam can go, for ten seconds, and checks the
// caps hold every frame.
func TestFourPlayersSpammingSlamsKeepTheCaps(t *testing.T) {
	var e Effects
	most := spam(&e, 10, func(d, p, b int) {
		if d > 300 || p > 64 || b > 120 {
			t.Fatalf("live past the caps: %d pieces, %d puffs, %d bits", d, p, b)
		}
	})
	if most[0] > 600 || most[1] > 128 || most[2] > 240 {
		t.Errorf("with those shrinking, past twice the caps: %v", most)
	}
}

// slamEvery is how often each of the four players slams in spam: four
// times as fast as the slam's own wait of a second allows.
const slamEvery = 0.25

// spam lets four players slam for some seconds, at 60 frames a second, on
// stone, sand and grass by turns, and calls each with what is live after
// each frame. It gives the most of each pool at once, shrinking ones too.
func spam(e *Effects, seconds float64, each func(d, p, b int)) (most [3]int) {
	grounds := []world.BlockID{world.Stone, world.Sand, world.Grass, world.Planks}
	next := [4]float64{0, 0.06, 0.12, 0.18}
	n := uint32(0)
	for f := 0; f < int(seconds*60); f++ {
		now := float64(f) / 60
		for who := range next {
			if now >= next[who] {
				next[who] += slamEvery
				n++
				h := slamAt(n, grounds[who])
				h.At[0] += float64(who) * 4
				e.Slam(h)
			}
		}
		e.Pass(1.0 / 60)
		d, p, b := e.Live()
		if each != nil {
			each(d, p, b)
		}
		ad, ap, ab := e.Count()
		most = [3]int{max(most[0], ad), max(most[1], ap), max(most[2], ab)}
	}
	return most
}

func BenchmarkFourPlayersSpammingSlams(b *testing.B) {
	for b.Loop() {
		var e Effects
		spam(&e, 2, nil)
	}
}

// Inside an enemy's telegraph: 60% of the pieces, puffs at most 30%
// opaque, no sparks and no ground flash there.
func TestInsideATelegraphLessIsThrown(t *testing.T) {
	plainGrounds(t)
	everywhere := func(x, z float64) bool { return true }
	kept, all := 0, 0
	for seed := range uint32(50) {
		var e Effects
		h := slamAt(seed, world.Stone)
		h.Danger = everywhere
		e.Slam(h)
		ps := e.Pieces()
		kept += len(of(ps, kindDebris))
		all += 30
		if n := len(of(ps, kindSpark)); n != 0 {
			t.Fatalf("%d sparks inside a telegraph", n)
		}
		if _, _, flashes := e.Counts(); flashes != 0 {
			t.Fatal("the ground flash shows inside a telegraph")
		}
	}
	if share := float64(kept) / float64(all); math.Abs(share-0.6) > 0.05 {
		t.Errorf("%.2f of the pieces kept inside a telegraph, want 0.60", share)
	}
	var e Effects
	h := slamAt(3, world.Sand)
	h.Danger = func(x, z float64) bool { return z > 0 } // half the ground
	e.Slam(h)
	for _, p := range of(e.Pieces(), kindDust) {
		if inside := p.Pos[2] > 0; inside && p.Colour.A > 77 {
			t.Errorf("a puff inside is %d opaque, want at most 30%%", p.Colour.A)
		} else if !inside && p.Colour.A < 170 {
			t.Errorf("a puff outside is %d opaque, want 70%%", p.Colour.A)
		}
	}
	if _, _, flashes := e.Counts(); flashes != 1 || len(e.flashes[0].shape.Squares) == len(h.Shape.Squares) {
		t.Error("the flash did not leave out the ground inside the telegraph")
	}
	for _, q := range e.flashes[0].shape.Squares {
		if q[2]+Step/2 > 0 {
			t.Fatal("the flash covers ground inside the telegraph")
		}
	}
	// The same pieces outside a telegraph are kept: whether one is kept
	// does not change the others.
	var a, b Effects
	a.Emit(slamAt(11, world.Sand))
	h = slamAt(11, world.Sand)
	h.Danger = func(x, z float64) bool { return false }
	b.Emit(h)
	if !slices.Equal(a.Pieces(), b.Pieces()) {
		t.Error("a telegraph nowhere changed what was thrown")
	}
}

// A clone goes on exactly as the one it was cloned from, and changing one
// leaves the other as it was.
func TestACloneGoesOnAsTheOriginalAndSharesNothing(t *testing.T) {
	var e Effects
	e.Slam(slamAt(6, world.Grass))
	e.Pass(0.1)
	c := e.Clone()
	for range 10 {
		e.Pass(1.0 / 60)
		c.Pass(1.0 / 60)
	}
	if !slices.Equal(c.Pieces(), e.Pieces()) {
		t.Fatal("a clone went on differently from the original")
	}
	c.parts[poolDebris][0].pos[0] = 99
	c.Emit(Hit{Move: MoveDodgeEnd})
	if e.parts[poolDebris][0].pos[0] == 99 || len(e.Pieces()) == len(c.Pieces()) {
		t.Error("changing a clone changed the original")
	}
	if pe, _, _ := e.Counts(); pe == 0 {
		t.Error("the original lost its pieces")
	}
}

// A dodge roll's puffs read as dust kicked up (#204): each grows from 0.8
// to 1.3 blocks at 85%, rises 0.2 blocks over its 450 ms, in the ground's
// own colour.
func TestTheDodgePuffsAreLargerDust(t *testing.T) {
	f := TunedEmitters()
	for _, m := range []string{"dodge_start", "dodge_end"} {
		mv, ok := f.Moves[m]
		if !ok || len(mv.Emitters) != 1 {
			t.Fatalf("%s: %d emitters", m, len(mv.Emitters))
		}
		e := mv.Emitters[0]
		if e.Kind != "dust" || e.GrowBlocks != [2]float64{0.8, 1.3} || e.Opacity != 0.85 ||
			e.RiseBlocks != 0.2 || e.LifeMS != [2]float64{450, 450} || e.Colour != "ground" {
			t.Errorf("%s: %+v", m, e)
		}
	}
}
