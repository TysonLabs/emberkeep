package impact

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestMarksWriteBackTheSame(t *testing.T) {
	b, err := data.Effects.ReadFile("effects/marks.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ReadMarks("marks.json", b)
	if err != nil {
		t.Fatal(err)
	}
	if got := WriteMarks(f); !bytes.Equal(got, b) {
		t.Errorf("written back differently:\n%s", got)
	}
}

func TestWrongMarksAreRefused(t *testing.T) {
	good, err := data.Effects.ReadFile("effects/marks.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, from, to, says string }{
		{"a wrong version", `"$schema_version": 1`, `"$schema_version": 2`, "version"},
		{"an unknown field", `"segment_ms": 120`, `"segment": 120`, `unknown field "segment"`},
		{"a trail that ends before it starts", `"to_ms": 400`, `"to_ms": 100`, "trail.to_ms is 100"},
		{"a bad colour", `"inner_colour": "#FFF4DC"`, `"inner_colour": "cream"`, "trail.inner_colour"},
		{"a ring band past the ring", `"radius_blocks": 1.45`, `"radius_blocks": 3`, "crack_ring.rings[3].radius_blocks is 3"},
		{"a bounce above the lift", `"bounce_blocks": 0.03`, `"bounce_blocks": 0.5`, "ripple.bounce_blocks"},
		{"a scorch fade past a minute", `"fade_ms": 1000`, `"fade_ms": 90000`, "scorch.fade_ms is 90000"},
		{"a ripple that ends before a square's own lift", `"end_ms": 520`, `"end_ms": 100`, "ripple.end_ms is 100"},
		{"embers of another kind", `"kind": "ember"`, `"kind": "dust"`, `embers.emitter.kind is "dust"`},
		{"an ember in the defeat", `"kind": "sparkle"`, `"kind": "ember"`, "an ember rises only"},
		{"Low above High", `"embers_on_screen": 32`, `"embers_on_screen": 99`, "low keeps more than high"},
	} {
		f := strings.Replace(string(good), c.from, c.to, 1)
		if f == string(good) {
			t.Fatalf("%s: the change did not apply", c.name)
		}
		if _, err := ReadMarks("marks.json", []byte(f)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
}

// The crack ring grows from nothing to 1.75 blocks over 60 ms from the
// slam's hit, shows the second crack picture inside 1 block and the first
// outside, is laid the same for the same seed, and fades away at its end.
func TestASlamLaysAGrowingCrackRing(t *testing.T) {
	var e, again Effects
	e.Slam(slamAt(7, world.Stone))
	again.Slam(slamAt(7, world.Stone))
	if n, _ := e.RingCracks(); n != 0 {
		t.Errorf("%d ring cracks show at the hit, want none", n)
	}
	e.Pass(0.03)
	again.Pass(0.03)
	half, _ := e.RingCracks()
	if a, b := e.rings[0].cracks, again.rings[0].cracks; len(a) != len(b) || a[3] != b[3] {
		t.Error("the same slam lays a different ring")
	}
	e.Pass(0.04)
	all, stage2 := e.RingCracks()
	// The inner band and most of the middle one lie inside 1 block.
	if want := 4 + 7 + 11; all != want || stage2 < 4 || stage2 > 4+7 {
		t.Errorf("after 70 ms %d ring cracks show, %d of them stage 2; want %d, and 4 to 11 stage 2", all, stage2, want)
	}
	if !(half > 0 && half < all) {
		t.Errorf("halfway through its growth %d of %d cracks show; want some", half, all)
	}
	for _, c := range e.rings[0].cracks {
		if c.r > 1.75 || c.stage2 != (c.r < 1) {
			t.Errorf("a ring crack %v from the middle (stage 2 %v)", c.r, c.stage2)
		}
	}
	e.Pass(20)
	if r, _, _, _ := e.Marks(); r != 0 {
		t.Error("the ring is still there after its stay")
	}
}

// The ripple lifts each square 0.35 blocks (#479: slabs) as it passes, out from the
// middle at 12 blocks a second: up in 70 ms, down in 170, a 0.03 bounce,
// then still. At Off there is no ripple.
func TestASlamRipplesTheGroundOutward(t *testing.T) {
	defer SetQuality(High)
	if got := rippleLift(0.07); math.Abs(got-0.35) > 1e-9 {
		t.Errorf("70 ms after it reaches a square it is lifted %v, want 0.35", got)
	}
	if got := rippleLift(0.24); math.Abs(got) > 1e-9 {
		t.Errorf("240 ms after, it is lifted %v, want back down", got)
	}
	if got := rippleLift(0.285); !(got > 0 && got <= 0.03) {
		t.Errorf("in the bounce it is lifted %v, want up to 0.03", got)
	}
	var e Effects
	e.Slam(slamAt(1, world.Sand))
	// The squares by the middle are reached first. The far end, 3 blocks
	// out, would be reached 250 ms later at 12 blocks a second, too late
	// to end by end_ms, so the wave goes out faster: it reaches the far
	// end by 190 ms (520 less the square's own 330 ms).
	e.Pass(0.04)
	if mid, far := e.LiftAt(3.1, 0.1), e.LiftAt(0.1, 0.1); !(mid > 0.03) || far != 0 {
		t.Errorf("40 ms in, the middle is lifted %v and the far end %v; want the middle up, the far end not yet", mid, far)
	}
	e.Pass(0.32)
	if mid, far := e.LiftAt(3.1, 0.1), e.LiftAt(0.1, 0.1); mid != 0 || !(far > 0) {
		t.Errorf("360 ms in, the middle is lifted %v and the far end %v; want the middle still, the far end up", mid, far)
	}
	e.Pass(1)
	if _, w, _, _ := e.Marks(); w != 0 {
		t.Error("the ripple is still there after it has passed")
	}
	SetQuality(EffectsOff)
	var off Effects
	off.Slam(slamAt(1, world.Sand))
	if _, w, _, _ := off.Marks(); w != 0 {
		t.Error("a ripple at Off")
	}
}

// The scorch grows along the strip as the hound travels, its speckles
// cool from orange to the scorch's brown over 1 s after they are laid,
// it goes once its last part has stayed and faded, and a cut-short lunge
// stops it where it is.
func TestTheScorchGrowsCoolsAndStops(t *testing.T) {
	var e Effects
	e.Scorch(5, 3, [3]float64{}, 0, 4, 0.1, 0.25)
	e.Pass(0.1)
	if laid, _ := e.ScorchLaid(); laid != 0 {
		t.Errorf("the scorch is laid %v before the travel", laid)
	}
	e.Pass(0.125)
	if laid, _ := e.ScorchLaid(); math.Abs(laid-2) > 1e-9 {
		t.Errorf("halfway through the travel the scorch is laid %v, want 2", laid)
	}
	_, hot := e.ScorchLaid()
	e.Pass(2)
	laid, cool := e.ScorchLaid()
	if laid != 4 {
		t.Errorf("after the travel the scorch is laid %v, want 4", laid)
	}
	speck, _ := HexColour(tunedMarks.Scorch.SpeckleColour)
	brown, _ := HexColour(tunedMarks.Scorch.Colour)
	if hot.R < cool.R || cool.R != brown.R || hot == brown || speck.R < hot.R {
		t.Errorf("a speckle is %v hot and %v cooled; want orange cooling to %v", hot, cool, brown)
	}
	e.Pass(6)
	if _, _, s, _ := e.Marks(); s != 0 {
		t.Error("the scorch is still there after its last part stayed and faded")
	}

	var cut Effects
	cut.Scorch(5, 3, [3]float64{}, 0, 4, 0, 0.25)
	cut.Pass(0.1)
	cut.StopScorch(5)
	cut.Pass(0.5)
	if laid, _ := cut.ScorchLaid(); math.Abs(laid-1.6) > 1e-9 {
		t.Errorf("a scorch stopped at 100 ms is laid %v, want 1.6", laid)
	}
	var early Effects
	early.Scorch(5, 3, [3]float64{}, 0, 4, 0.2, 0.25)
	early.StopScorch(5)
	early.Pass(1)
	if _, _, s, _ := early.Marks(); s != 0 {
		t.Error("a scorch stopped before it started is still there")
	}
}

// Cancelling a new lunge stops only that lunge's scorch. Speckles that
// were not reached do not move into the shortened streak, and an older
// scorch from the same hound keeps its cooling time.
func TestStoppingAScorchLeavesOlderScorchesAndUnlaidSpecklesAlone(t *testing.T) {
	var e Effects
	e.Scorch(5, 1, [3]float64{}, 0, 4, 0, 0.25)
	e.Pass(0.3) // the first lunge has finished laying its scorch
	e.Scorch(5, 2, [3]float64{}, 0, 4, 0, 0.25)
	e.Pass(0.1)

	oldGrowFor := e.scorches[0].growFor
	before := append([][3]float64(nil), e.scorches[1].speckles...)
	wantLaid := e.scorches[1].laid()
	wantSpeckles := 0
	for _, sp := range before {
		if sp[0]*e.scorches[1].length <= wantLaid {
			wantSpeckles++
		}
	}
	e.StopScorch(5)

	if e.scorches[0].growFor != oldGrowFor {
		t.Errorf("stopping the new scorch changed the old one's grow time from %v to %v", oldGrowFor, e.scorches[0].growFor)
	}
	got := &e.scorches[1]
	if len(got.speckles) != wantSpeckles {
		t.Fatalf("the stopped scorch kept %d speckles, want the %d already laid", len(got.speckles), wantSpeckles)
	}
	for _, sp := range got.speckles {
		along := sp[0] * got.length
		found := false
		for _, was := range before {
			if math.Abs(along-was[0]*4) < 1e-9 {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("a stopped scorch moved a speckle to %v blocks", along)
		}
	}
}

// The embers rise 2 every 100 ms for 1.4 s from where the hound is, each
// lives 600 ms, the same for the same seed, kept to the quality's cap,
// and none once the hound is gone.
func TestTheEmbersRiseFromTheHound(t *testing.T) {
	defer SetQuality(High)
	at := [3]float64{2, 8, 1}
	here := func() ([3]float64, bool) { return at, true }
	var e, again Effects
	e.EmbersFrom(9, 4, 0, here)
	again.EmbersFrom(9, 4, 0, here)
	most := 0
	for t0 := 0.0; t0 < 1.6; t0 += 0.01 {
		e.Pass(0.01)
		again.Pass(0.01)
		n, _ := e.Embers()
		most = max(most, n)
	}
	// 600 ms of life at 2 every 100 ms: 12 in the air at once, and 2
	// more in the moment the next rise before the oldest shrink away.
	if most < 12 || most > 14 {
		t.Errorf("at most %d embers at once, want 12 to 14", most)
	}
	if a, b := e.parts[poolEmbers], again.parts[poolEmbers]; len(a) != len(b) || (len(a) > 0 && a[0].pos != b[0].pos) {
		t.Error("the same seed throws different embers")
	}
	for _, p := range e.parts[poolEmbers] {
		if p.vel[1] != 1 {
			t.Errorf("an ember rises at %v blocks a second, want 1", p.vel[1])
		}
	}
	e.Pass(1)
	if n, _ := e.Embers(); n != 0 {
		t.Errorf("%d embers 1 s after the last rose", n)
	}

	SetQuality(EffectsOff)
	var off Effects
	off.EmbersFrom(9, 4, 0, here)
	off.Pass(0.5)
	if n, _ := off.Embers(); n != 0 {
		t.Errorf("%d embers at Off", n)
	}

	SetQuality(High)
	gone := false
	var cut Effects
	cut.EmbersFrom(9, 4, 0, func() ([3]float64, bool) { return at, !gone })
	cut.Pass(0.15)
	gone = true
	cut.Pass(0.3)
	if n, _ := cut.Embers(); n != 4 {
		t.Errorf("%d embers from a hound gone after 150 ms, want the 4 that rose", n)
	}
	if _, _, _, s := cut.Marks(); s != 0 {
		t.Error("the embers of a gone hound still rise")
	}
}

// A defeat: 8 cream puffs and 6 pale blue sparkles where the creature
// was, and it shrinks away over 200 ms, ease-in. Nothing orange or red.
func TestADefeatShrinksAndPuffs(t *testing.T) {
	var e Effects
	e.Defeat(11, [3]float64{4, 8, 4})
	if _, p, b := e.Count(); p != 8 || b != 6 {
		t.Errorf("a defeat throws %d puffs and %d sparkles, want 8 and 6", p, b)
	}
	blue, _ := HexColour("#A9D8FF")
	for _, ps := range e.parts {
		for _, p := range ps {
			if int(p.colour.R) > int(p.colour.B)+40 {
				t.Errorf("a %s of the defeat is %v: orange or red is the creatures' attacks' alone", p.kind, p.colour)
			}
			if p.kind == kindSparkle && p.colour != blue {
				t.Errorf("a sparkle is %v, want %v", p.colour, blue)
			}
		}
	}
	for _, c := range []struct {
		t, size float64
		gone    bool
	}{{0, 1, false}, {0.1, 0.75, false}, {0.19, 1 - 0.95*0.95, false}, {0.2, 0, true}} {
		size, gone := DefeatShrink(c.t)
		if math.Abs(size-c.size) > 1e-9 || gone != c.gone {
			t.Errorf("%v s into the defeat: size %v gone %v, want %v %v", c.t, size, gone, c.size, c.gone)
		}
	}
}

// The trail lays a piece each time the blade moves while laying, each
// lasting 120 ms; its inner edge is 0.18 blocks along the blade from the
// tip, but never more than 60% of the blade. Low keeps half the pieces,
// Off none.
func TestTheTrailFollowsTheBlade(t *testing.T) {
	defer SetQuality(High)
	follow := func(tr *Trail, n int) {
		for i := 0; i < n; i++ {
			a := float64(i) * 0.1
			tr.Follow(1.0/120, true, [3]float64{0, 1, 0}, [3]float64{math.Cos(a), 1, math.Sin(a)})
		}
	}
	var tr Trail
	follow(&tr, 10)
	if tr.Pieces() != 10 {
		t.Errorf("%d pieces after 10 steps, want 10", tr.Pieces())
	}
	p := tr.points[0]
	if d := math.Hypot(p.outer[0]-p.inner[0], p.outer[2]-p.inner[2]); math.Abs(d-0.18) > 1e-9 {
		t.Errorf("the trail is %v wide at the tip, want 0.18", d)
	}
	// Both numbers are marks.json's, and on a short blade (0.2 blocks) the
	// trail covers no more than its last 60%: 0.12 blocks.
	if tw := tunedMarks.Trail; tw.TipWidthBlocks != 0.18 || tw.BladeShare != 0.6 {
		t.Errorf("marks.json gives the trail %v blocks and %v of the blade, want 0.18 and 0.6", tw.TipWidthBlocks, tw.BladeShare)
	}
	var short Trail
	short.Follow(1.0/120, true, [3]float64{0, 1, 0}, [3]float64{0.2, 1, 0})
	if q := short.points[0]; math.Abs(q.outer[0]-q.inner[0]-0.12) > 1e-9 {
		t.Errorf("on a 0.2 block blade the trail is %v wide, want 0.12", q.outer[0]-q.inner[0])
	}
	tr.Follow(0.115, false, [3]float64{}, [3]float64{})
	if tr.Pieces() == 0 || tr.Pieces() == 10 {
		t.Errorf("%d pieces 115 ms on; want the older ones gone and the newer kept", tr.Pieces())
	}
	tr.Follow(0.12, false, [3]float64{}, [3]float64{})
	if tr.Pieces() != 0 {
		t.Errorf("%d pieces after 120 ms more, want none", tr.Pieces())
	}
	SetQuality(Low)
	var low Trail
	follow(&low, 10)
	if low.Pieces() != 5 {
		t.Errorf("Low keeps %d pieces of 10, want 5", low.Pieces())
	}
	SetQuality(EffectsOff)
	var off Trail
	follow(&off, 10)
	if off.Pieces() != 0 {
		t.Errorf("Off keeps %d pieces, want none", off.Pieces())
	}
	SetQuality(High)
	if TrailLays(0.2) || !TrailLays(0.25) || !TrailLays(0.4) || TrailLays(0.41) {
		t.Error("the trail is not laid from 250 to 400 ms of the swing")
	}
}

// A swing's hit read from the blade's tip (Placed) throws from there, not
// from the data's place in front of the feet.
func TestAPlacedSwingThrowsFromTheTip(t *testing.T) {
	h := Hit{Move: MoveSwing, Seed: 2, At: [3]float64{5, 8, -3}, From: [3]float64{0, 8, 0}, Placed: true, Ground: ground(world.Stone)}
	var e Effects
	e.Emit(h)
	for _, p := range e.Pieces() {
		if math.Hypot(p.Pos[0]-5, p.Pos[2]+3) > 0.6 {
			t.Fatalf("a piece of a swing placed at the tip starts at %v", p.Pos)
		}
	}
	h.Placed = false
	var unplaced Effects
	unplaced.Emit(h)
	if a, b := e.Pieces()[0].Pos, unplaced.Pieces()[0].Pos; a == b {
		t.Error("a placed swing throws from the same place as an unplaced one")
	}
}

// Four slams' rings and ripples, and four hounds' scorches and embers,
// played for 3 s at 60 frames a second: the cost of the marks' logic.
func BenchmarkFourSlamsAndFourLunges(b *testing.B) {
	here := func() ([3]float64, bool) { return [3]float64{1, 8, 1}, true }
	for b.Loop() {
		var e Effects
		for i := range uint32(4) {
			e.Slam(slamAt(i, world.Sand))
			e.Scorch(int(i), i, [3]float64{}, float64(i), 4, 0, 0.25)
			e.EmbersFrom(int(i), i, 0.25, here)
		}
		for range 180 {
			e.Pass(1.0 / 60)
			e.LiftAt(3, 0)
		}
	}
}

// TestACrackRingStaysWithItsCrater: while the ground at a ring's middle
// is carved, the ring does not fade; once it has grown back, the ring
// fades as it would have (#203).
func TestACrackRingStaysWithItsCrater(t *testing.T) {
	cr := tunedMarks.CrackRing
	carved := true
	var e Effects
	e.Surface = func(x, y, z float64) (float64, bool) { return y - 0.25, carved }
	e.Ring(7, [3]float64{10, 5, 10})
	for i := 0; i < int(cr.StayMS/1000)*3; i++ {
		e.Pass(1)
	}
	if len(e.rings) != 1 || e.rings[0].age > (cr.StayMS-cr.FadeMS)/1000 {
		t.Fatalf("a ring over a crater is fading or gone: %d rings", len(e.rings))
	}
	carved = false
	e.Pass(cr.FadeMS / 2000)
	if len(e.rings) != 1 {
		t.Fatal("the ring went at once when the ground grew back")
	}
	e.Pass(cr.FadeMS / 1000)
	if len(e.rings) != 0 {
		t.Error("the ring stayed after the ground grew back and its fade")
	}
	// With nothing to say where the ground is, a ring keeps its own time.
	var plain Effects
	plain.Ring(7, [3]float64{10, 5, 10})
	plain.Pass(cr.StayMS / 1000)
	if len(plain.rings) != 0 {
		t.Error("a ring with no ground to follow outstayed its time")
	}
}

// Each part of the scorch stays 6 s at full strength from when it is laid
// (550 to 800 ms of the lunge), then fades over 1 s more: the first part
// starts to fade at 6550 ms and is gone at 7550 ms, and the last part,
// laid at 800 ms, is gone at 7800 ms, when the streak goes (#204).
func TestEachPartOfTheScorchStaysThenFades(t *testing.T) {
	if sc := tunedMarks.Scorch; sc.StayMS != 6000 || sc.FadeMS != 1000 {
		t.Fatalf("marks.json gives the scorch stay %v ms and fade %v ms, want 6000 and 1000", sc.StayMS, sc.FadeMS)
	}
	const travel, hit = 0.55, 0.8 // the lunge's travel and hit, from its start
	var e Effects
	e.Scorch(5, 3, [3]float64{}, 0, 4, travel, hit-travel)
	at := 0.0
	to := func(t float64) *scorch { e.Pass(t - at); at = t; return &e.scorches[0] }
	shares := func(s *scorch) (first, last float64, n int) {
		first, last = -1, -1
		s.pieces(func(from, to, share float64) {
			if from == 0 {
				first = share
			}
			if to >= s.length-1e-9 {
				last = share
			}
			n++
		})
		return first, last, n
	}
	for _, c := range []struct {
		at          float64
		first, last float64 // -1: that part is gone
	}{
		{1, 1, 1},
		{6.5, 1, 1},       // nothing fades in the 6 s
		{6.8, 0.75, 1},    // the first part fades from 6550 ms; the last is whole until 6800 ms
		{7.05, 0.5, 0.75}, // the first half faded
		{7.3, 0.25, 0.5},
		{7.6, -1, 0.2},   // the first part gone at 7550 ms
		{7.79, -1, 0.01}, // the last nearly gone at 7800 ms
	} {
		first, last, _ := shares(to(c.at))
		// a piece's middle was laid a little after its start: its share
		// is that much ahead
		if math.Abs(first-c.first) > 0.04 || math.Abs(last-c.last) > 0.04 {
			t.Errorf("at %v s the first part is %v and the last %v, want %v and %v", c.at, first, last, c.first, c.last)
		}
	}
	if _, _, s, _ := e.Marks(); s != 1 {
		t.Fatal("the scorch is gone before 7800 ms")
	}
	e.Pass(7.81 - at)
	if _, _, s, _ := e.Marks(); s != 0 {
		t.Error("the scorch is still there after 7800 ms")
	}
	// Each part's own clock: whole for the stay, then a straight fade.
	for _, c := range []struct{ since, want float64 }{{0, 1}, {6, 1}, {6.25, 0.75}, {7, 0}, {9, 0}} {
		if got := scorchShare(c.since+0.1, 0.1); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v s after it is laid a part is %v, want %v", c.since, got, c.want)
		}
	}
}

// The slam's ripple ends by about 880 ms after the slam starts: the last
// square finishes its 70 ms up, 170 ms down and bounce by end_ms after
// the 362 ms hit, wherever it lies in the 6 by 3 strip (#204).
func TestTheRippleEndsBy880ms(t *testing.T) {
	rp := tunedMarks.Ripple
	if rp.UpMS != 70 || rp.DownMS != 170 || rp.SpeedBlocksS != 12 {
		t.Fatalf("ripple %+v: the design's per-square times have changed", rp)
	}
	var e Effects
	e.Slam(slamAt(1, world.Sand))
	w := &e.ripples[0]
	if w.last > rp.EndMS/1000+1e-9 {
		t.Errorf("the ripple ends %v s after the hit, want by %v", w.last, rp.EndMS/1000)
	}
	far := 0.0
	for _, q := range w.squares {
		far = math.Max(far, q.d)
	}
	// The last square is still lifted just before it ends, and nothing
	// is lifted after. The renderer uses the same accelerated clock as
	// LiftAt; at the configured 12 blocks a second this far square would
	// not have been reached yet.
	own := (rp.UpMS + rp.DownMS + rp.BounceMS) / 1000
	e.Pass(far/w.speed + 0.04)
	if got := w.liftAt(far); got <= 0 {
		t.Errorf("the rendered far square is lifted %v as the accelerated wave reaches it, want above zero", got)
	}
	if slow := rippleLift(w.age - far/rp.SpeedBlocksS); slow != 0 {
		t.Fatalf("test setup: at 12 blocks a second the far square is already lifted %v", slow)
	}
	if lifted := liftedSquares(&e, w.side); lifted == 0 {
		t.Error("no square is lifted as the wave reaches the far end")
	}
	e.Pass(own)
	if lifted := liftedSquares(&e, w.side); lifted != 0 {
		t.Errorf("%d squares are still lifted after the ripple's end", lifted)
	}
	// A short shape keeps the design's 12 blocks a second.
	small := &Shape{Side: Step, Squares: [][3]float32{{0, 8, 0}, {0.5, 8, 0}}}
	var s Effects
	s.Ripple(small, [3]float64{0.25, 8, 0.25}, nil)
	if got := s.ripples[0].speed; got != 12 {
		t.Errorf("a short ripple goes out at %v blocks a second, want 12", got)
	}
}

// liftedSquares counts the squares of every ripple lifted now.
func liftedSquares(e *Effects, side float32) int {
	n := 0
	for _, w := range e.ripples {
		for _, q := range w.squares {
			if e.LiftAt(float64(q.x)+float64(side)/2, float64(q.z)+float64(side)/2) > 0 {
				n++
			}
		}
	}
	return n
}
