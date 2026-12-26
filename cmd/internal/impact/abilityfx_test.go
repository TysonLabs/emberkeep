package impact

import (
	"math"
	"reflect"
	"testing"
)

// useTestAbilities puts a file of a test's own in use, and the built-in
// files back after the test.
func useTestAbilities(t *testing.T, abilities map[string]AbilityFile) {
	t.Helper()
	f := AbilitiesFile{
		Version: abilitiesVersion,
		Quality: AbilityQualityFile{
			High: AbilityCapsFile{MotesOnScreen: 1000, RateShare: 1, Glow: true, Decals: true},
			Low:  AbilityCapsFile{MotesOnScreen: 30, RateShare: 0.5, Decals: true},
			Off:  AbilityCapsFile{MotesOnScreen: 0, RateShare: 0},
		},
		ReducedMotion: ReducedMotionFile{RateShare: 0.5, FlickerShare: 0.2, SwayShare: 0.25},
		Abilities:     abilities,
	}
	if err := f.check(); err != nil {
		t.Fatal(err)
	}
	UseAbilities(f)
	t.Cleanup(func() {
		SetQuality(High)
		SetReducedMotion(false)
		if err := UseBuiltIn(); err != nil {
			t.Fatal(err)
		}
	})
}

// em gives a plain emitter of a test: still motes that live a second.
func em(kind, attach, when string) AbilityEmitterFile {
	e := AbilityEmitterFile{Kind: kind, Attach: attach, When: when, Aim: "up", SpeedBlocksS: [2]float64{0, 0},
		LifeMS: [2]float64{1000, 1000}, SizeBlocks: []float64{0.2, 0.1}, Alpha: []float64{1, 0}, Colour: []string{"#FFF4DC", "#E6B84C"}}
	if when == whenLoop {
		e.RateS = 100
	} else {
		e.Count = 10
	}
	if attach == "area" {
		e.Area, e.AreaShare = "circle", []float64{0, 1}
	}
	if attach == "socket" {
		e.Socket = "weapon_tip"
	}
	return e
}

// fly moves a projectile run along +X at speed blocks a second for a
// time, a frame at a time, as the game does.
func fly(e *Effects, k AbilityKey, from [3]float64, speed, seconds float64) [3]float64 {
	const dt = 1.0 / 60
	at := from
	for t := 0.0; t < seconds-1e-9; t += dt {
		e.Track(k, Anchor{At: at, Dir: [3]float64{1, 0, 0}})
		e.Sweep()
		e.Pass(dt)
		at[0] += speed * dt
	}
	return at
}

func TestALoopFollowsItsProjectileAndStopsAtTheHit(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{em("ember", "projectile", whenLoop)}}})
	var e Effects
	k := AbilityKey{"fire_bolt", 7}
	end := fly(&e, k, [3]float64{0, 2, 0}, 30, 0.5)
	ms := e.Motes()
	if n := len(ms); n < 45 || n > 52 {
		t.Fatalf("%d motes in half a second at 100 a second", n)
	}
	// A fast bolt leaves an even trail: no gap wider than a frame's travel
	// shared out among its motes.
	xs := map[int]bool{}
	for _, m := range ms {
		if m.Pos[1] != 2 || m.Pos[2] != 0 || m.Pos[0] < -1e-9 || m.Pos[0] > end[0] {
			t.Fatalf("a mote off the bolt's way: %v (the bolt is at %v)", m.Pos, end)
		}
		xs[int(m.Pos[0])] = true
	}
	for x := 1; x < int(end[0])-1; x++ {
		if !xs[x] {
			t.Errorf("no mote in block %d of the way: the trail clumps", x)
		}
	}
	e.Strike(k, end)
	before := len(e.Motes())
	fly(&e, k, end, 0, 0.2)
	if got := len(e.Motes()); got > before {
		t.Errorf("the loop went on after the hit: %d motes, then %d", before, got)
	}
}

func TestAnAbilityLoopKeepsTheSameDistanceAtANonIntegralRate(t *testing.T) {
	trail := em("ember", "projectile", whenLoop)
	trail.RateS = 90 // one and a half motes each 60 Hz frame
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{trail}}})
	var e Effects
	k := AbilityKey{"fire_bolt", 7}
	e.Track(k, Anchor{At: [3]float64{0, 2, 0}, Dir: [3]float64{1, 0, 0}})
	e.Sweep()
	e.Pass(1.0 / 60)
	e.Track(k, Anchor{At: [3]float64{0.5, 2, 0}, Dir: [3]float64{1, 0, 0}})
	e.Sweep()
	e.Pass(1.0 / 60)
	ms := e.Motes()
	if len(ms) != 3 {
		t.Fatalf("%d motes, want 3", len(ms))
	}
	if want := 0.5 / 3; math.Abs(ms[1].Pos[0]-want) > 1e-9 {
		t.Errorf("the second mote is at %v, want %v for even spacing", ms[1].Pos[0], want)
	}
}

func TestOnceEmittersFireAtTheirMoment(t *testing.T) {
	start, hit, end := em("mote", "projectile", whenCastStart), em("spark", "projectile", whenHit), em("sparkle", "projectile", whenCastEnd)
	start.Count, hit.Count, end.Count = 3, 5, 7
	hit.Stretch = 4
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{start, hit, end}}})
	var e Effects
	k := AbilityKey{"fire_bolt", 1}
	count := func(kind string) int {
		n := 0
		for _, m := range e.Motes() {
			if m.Kind == kind {
				n++
			}
		}
		return n
	}
	e.Track(k, Anchor{At: [3]float64{1, 2, 3}, Dir: [3]float64{1, 0, 0}})
	e.Sweep()
	if count("mote") != 3 || count("spark") != 0 || count("sparkle") != 0 {
		t.Fatalf("at its start: %d, %d, %d", count("mote"), count("spark"), count("sparkle"))
	}
	e.Strike(k, [3]float64{9, 2, 3})
	e.Strike(k, [3]float64{9, 2, 3}) // told twice: it hits once
	if count("spark") != 5 {
		t.Fatalf("%d sparks at the hit", count("spark"))
	}
	for _, m := range e.Motes() {
		if m.Kind == "spark" && m.Pos != [3]float64{9, 2, 3} {
			t.Errorf("a hit's spark at %v, not where it hit", m.Pos)
		}
	}
	e.Track(k, Anchor{At: [3]float64{4, 2, 3}, Dir: [3]float64{1, 0, 0}})
	e.Sweep()
	if count("sparkle") != 0 {
		t.Fatal("it ended while still told of")
	}
	e.Sweep() // not told of: it is over
	if count("sparkle") != 7 || e.Runs() != 0 {
		t.Errorf("at its end: %d sparkles and %d runs", count("sparkle"), e.Runs())
	}
	for _, m := range e.Motes() {
		if m.Kind == "sparkle" && m.Pos != [3]float64{4, 2, 3} {
			t.Errorf("an end's sparkle at %v, not where it was last", m.Pos)
		}
	}
}

func TestAreaEmittersFillTheirPartOfTheCircle(t *testing.T) {
	ring, cone := em("flame", "area", whenCastStart), em("mote", "area", whenCastStart)
	ring.Area, ring.AreaShare, ring.Stretch, ring.Count = "ring", []float64{0.9, 1}, 2, 200
	cone.Area, cone.AreaShare, cone.ConeDegrees, cone.Count = "cone", []float64{0, 1}, 60, 200
	useTestAbilities(t, map[string]AbilityFile{"burning_ground": {Emitters: []AbilityEmitterFile{ring, cone}}})
	var e Effects
	mid := [3]float64{10, 4, -5}
	e.Track(AbilityKey{"burning_ground", 2}, Anchor{At: mid, Dir: [3]float64{0, 0, 1}, Radius: 3})
	for _, m := range e.Motes() {
		dx, dz := m.Pos[0]-mid[0], m.Pos[2]-mid[2]
		d := math.Hypot(dx, dz)
		if m.Pos[1] != mid[1] {
			t.Fatalf("a %s off the ground: %v", m.Kind, m.Pos)
		}
		switch m.Kind {
		case "flame":
			if d < 2.7-1e-9 || d > 3+1e-9 {
				t.Errorf("a ring's flame %v blocks out; want 2.7 to 3", d)
			}
		case "mote":
			if d > 3+1e-9 {
				t.Errorf("a cone's mote %v blocks out", d)
			}
			// Within 30° of +Z.
			if d > 1e-6 && math.Abs(math.Atan2(dx, dz)) > math.Pi/6+1e-9 {
				t.Errorf("a cone's mote %v° off its way", math.Atan2(dx, dz)*180/math.Pi)
			}
		}
	}
	if len(e.Motes()) != 400 {
		t.Errorf("%d motes, want 400", len(e.Motes()))
	}
}

func TestASocketEmitterSitsAtTheWeaponTip(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"arrow": {Emitters: []AbilityEmitterFile{em("sparkle", "socket", whenLoop)}}})
	var e Effects
	k := AbilityKey{"arrow", 3}
	tip := [3]float64{1, 5, 1}
	for range 10 {
		e.Track(k, Anchor{At: [3]float64{0, 0, 0}, Tip: tip, Hand: [3]float64{0, 4, 0}, Sockets: true})
		e.Sweep()
		e.Pass(1.0 / 60)
	}
	if len(e.Motes()) == 0 {
		t.Fatal("no motes at the tip")
	}
	for _, m := range e.Motes() {
		if m.Pos != tip {
			t.Errorf("a mote at %v, not the tip %v", m.Pos, tip)
		}
	}
}

func TestASocketEmitterWithoutSocketDataUsesTheAnchor(t *testing.T) {
	start := em("sparkle", "socket", whenCastStart)
	start.Count = 1
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{start}}})
	var e Effects
	at := [3]float64{7, 5, 3}
	e.Track(AbilityKey{"fire_bolt", 3}, Anchor{At: at})
	ms := e.Motes()
	if len(ms) != 1 || ms[0].Pos != at {
		t.Fatalf("socket fallback motes are %v, want one at the anchor %v", ms, at)
	}
}

func TestMotesChangeOverTheirLife(t *testing.T) {
	ember := em("ember", "projectile", whenCastStart)
	ember.Count = 1
	ember.SizeBlocks = []float64{0.4, 0.2, 0}
	ember.Alpha = []float64{1, 0.5}
	ember.Colour = []string{"#FFF4DC", "#F6D98A", "#E6B84C", "#D9A441"}
	ember.RiseBlocksS2 = 2
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{ember}}})
	var e Effects
	e.Track(AbilityKey{"fire_bolt", 1}, Anchor{At: [3]float64{0, 1, 0}})
	first := e.Motes()[0]
	if first.Size != 0.4 || first.Colour.A != 255 || first.Colour.R != 0xFF || first.Colour.G != 0xF4 {
		t.Fatalf("at its start: %+v", first)
	}
	e.Pass(0.5)
	half := e.Motes()[0]
	if math.Abs(half.Size-0.2) > 1e-9 || half.Colour.A != 191 {
		t.Errorf("at half its life: size %v, alpha %d; want 0.2 and 191", half.Size, half.Colour.A)
	}
	// Half way from the second stop (#F6D98A) to the third (#E6B84C).
	if half.Colour.R != 0xEE || half.Colour.G != 0xC9 {
		t.Errorf("at half its life the colour is %v", half.Colour)
	}
	if !(half.Pos[1] > first.Pos[1]+0.2) {
		t.Errorf("the rise did not push it up: %v to %v", first.Pos[1], half.Pos[1])
	}
	e.Pass(0.51)
	if len(e.Motes()) != 0 {
		t.Error("it outlived its life")
	}
}

func TestDragSlowsAMote(t *testing.T) {
	s := em("mote", "projectile", whenCastStart)
	s.Count, s.Aim, s.SpeedBlocksS, s.DragS = 1, "facing", [2]float64{4, 4}, 2
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{s}}})
	var e Effects
	e.Track(AbilityKey{"fire_bolt", 1}, Anchor{Dir: [3]float64{1, 0, 0}})
	for range 30 {
		e.Pass(1.0 / 60)
	}
	v := e.Motes()[0].Vel[0]
	if want := 4 * math.Exp(-2*0.5); math.Abs(v-want) > 1e-6 {
		t.Errorf("after half a second its speed is %v, want %v", v, want)
	}
}

func TestTheSameRunMakesTheSameMotes(t *testing.T) {
	spray := em("spark", "projectile", whenHit)
	spray.Aim, spray.SpreadDegrees, spray.SpeedBlocksS, spray.Stretch, spray.JitterBlocks = "around", 180, [2]float64{1, 4}, 3, 0.3
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{spray}}})
	shoot := func(id int) []MoteLook {
		var e Effects
		e.Track(AbilityKey{"fire_bolt", id}, Anchor{Dir: [3]float64{1, 0, 0}})
		e.Strike(AbilityKey{"fire_bolt", id}, [3]float64{5, 1, 5})
		return e.Motes()
	}
	a, b, c := shoot(11), shoot(11), shoot(12)
	same := func(x, y []MoteLook) bool {
		if len(x) != len(y) {
			return false
		}
		for i := range x {
			if x[i].Pos != y[i].Pos || x[i].Vel != y[i].Vel {
				return false
			}
		}
		return true
	}
	if !same(a, b) {
		t.Error("the same shot scattered differently")
	}
	if same(a, c) {
		t.Error("two shots scattered the same")
	}
}

func TestQualityCutsAndCapsTheMotes(t *testing.T) {
	burst := em("mote", "projectile", whenCastStart)
	burst.Count = 40
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{burst}}})
	for _, c := range []struct {
		q    Quality
		want int
	}{{High, 40}, {Low, 20}, {EffectsOff, 0}} {
		SetQuality(c.q)
		var e Effects
		e.Track(AbilityKey{"fire_bolt", 1}, Anchor{})
		if got := len(e.Motes()); got != c.want {
			t.Errorf("%v: %d motes, want %d", c.q, got, c.want)
		}
	}
	// Low holds 30 at once, however many runs start.
	SetQuality(Low)
	var e Effects
	for id := range 5 {
		e.Track(AbilityKey{"fire_bolt", id}, Anchor{})
	}
	if got := len(e.Motes()); got != 30 {
		t.Errorf("Low: %d motes at once, want its cap 30", got)
	}
	// Lowering the quality lets the oldest go.
	SetQuality(High)
	var f Effects
	for id := range 5 {
		f.Track(AbilityKey{"fire_bolt", id}, Anchor{})
	}
	SetQuality(Low)
	f.Pass(0.01)
	if got := len(f.Motes()); got != 30 {
		t.Errorf("High then Low: %d motes, want 30", got)
	}
}

func TestReducedMotionCalmsTheMotes(t *testing.T) {
	flame := em("flame", "area", whenLoop)
	flame.Stretch, flame.FlickerShare, flame.SwayBlocks = 2, 0.8, 0.4
	useTestAbilities(t, map[string]AbilityFile{"burning_ground": {Emitters: []AbilityEmitterFile{flame}}})
	run := func(reduced bool) (flames int, sway, dim float64) {
		SetReducedMotion(reduced)
		var e Effects
		for range 60 {
			e.Track(AbilityKey{"burning_ground", 1}, Anchor{Radius: 2})
			e.Sweep()
			e.Pass(1.0 / 60)
		}
		for _, m := range e.Motes() {
			flames++
			sway = math.Max(sway, math.Abs(m.Sway))
			if full := 255 * (1 - m.Share); full > 50 { // the alpha with no flicker
				dim = math.Max(dim, (full-float64(m.Colour.A))/full)
			}
		}
		return flames, sway, dim
	}
	n, sway, dim := run(false)
	rn, rsway, rdim := run(true)
	if rn > n*6/10 || rn < n*4/10 {
		t.Errorf("reduced motion made %d flames of %d; want about half", rn, n)
	}
	if !(rsway <= sway*0.25+1e-4 && rsway <= 0.1+1e-4) {
		t.Errorf("reduced motion swayed %v; without, %v", rsway, sway)
	}
	if !(rdim <= 0.8*0.2+0.01) || !(dim > 0.3) {
		t.Errorf("the flicker dims by %v, and %v with reduced motion", dim, rdim)
	}
}

func TestACloneSharesNoRuns(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{em("ember", "projectile", whenLoop)}}})
	var e Effects
	k := AbilityKey{"fire_bolt", 1}
	fly(&e, k, [3]float64{}, 10, 0.1)
	c := e.Clone()
	fly(&e, k, [3]float64{1, 0, 0}, 10, 0.1)
	if c.Runs() != 1 || len(c.Motes()) >= len(e.Motes()) {
		t.Errorf("the copy changed with the original: %d runs, %d motes against %d", c.Runs(), len(c.Motes()), len(e.Motes()))
	}
	e.Strike(k, [3]float64{})
	if c.runs[k].hit {
		t.Error("the copy's run hit with the original's")
	}
}

func TestANewFileTakesEffectOnARunningEffect(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"burning_ground": {Emitters: []AbilityEmitterFile{em("mote", "area", whenLoop)}}})
	var e Effects
	k := AbilityKey{"burning_ground", 1}
	step := func() {
		e.Track(k, Anchor{Radius: 2})
		e.Sweep()
		e.Pass(0.1)
	}
	step()
	flame := em("flame", "area", whenLoop)
	flame.Stretch = 2
	f := tunedAbilities
	f.Abilities = map[string]AbilityFile{"burning_ground": {Emitters: []AbilityEmitterFile{em("mote", "area", whenLoop), flame}}}
	UseAbilities(f)
	step()
	flames := 0
	for _, m := range e.Motes() {
		if m.Kind == "flame" {
			flames++
		}
	}
	if flames == 0 {
		t.Error("the running circle did not take up the new emitter")
	}
}

func TestTheBuiltInFireBoltHasATrailAndAHit(t *testing.T) {
	if err := UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	if !HasAbility("fire_bolt") {
		t.Fatal("no fire_bolt in abilities.json")
	}
	var e Effects
	k := AbilityKey{"fire_bolt", 1}
	end := fly(&e, k, [3]float64{0, 2, 0}, 30, 0.3)
	if len(e.Motes()) < 20 {
		t.Errorf("%d motes in its trail", len(e.Motes()))
	}
	e.Strike(k, end)
	sparks := 0
	for _, m := range e.Motes() {
		if m.Kind == "spark" {
			sparks++
		}
	}
	if sparks == 0 {
		t.Error("no sparks where it hit")
	}
}

func TestACrescentSpreadsAcrossItsWidthAndBowsBack(t *testing.T) {
	e1 := em("mote", "projectile", whenCastStart)
	e1.Count, e1.AcrossShare, e1.BowBlocks = 200, []float64{-1, 1}, 1
	useTestAbilities(t, map[string]AbilityFile{"hearth_mend": {Emitters: []AbilityEmitterFile{e1}}})
	var e Effects
	e.Track(AbilityKey{"hearth_mend", 1}, Anchor{At: [3]float64{10, 1, 0}, Dir: [3]float64{1, 0, 0}, Width: 4})
	var left, right, mid bool
	for _, m := range e.Motes() {
		z, x := m.Pos[2], m.Pos[0]
		if math.Abs(z) > 2+1e-9 {
			t.Fatalf("a mote at z %v, outside the width of 4", z)
		}
		// Bowed: back by bow × share², so the edges trail the middle.
		if want := 10 - (z/2)*(z/2); math.Abs(x-want) > 1e-6 {
			t.Fatalf("a mote at x %v, z %v: want x %v on the crescent", x, z, want)
		}
		left, right, mid = left || z < -1.5, right || z > 1.5, mid || math.Abs(z) < 0.5
	}
	if !left || !right || !mid {
		t.Errorf("the crescent does not fill its width: left %v, middle %v, right %v", left, mid, right)
	}
}

func TestLiftAndDownMakeThingsFallFromTheSky(t *testing.T) {
	fall := em("spark", "area", whenCastStart)
	fall.Count, fall.Aim, fall.LiftBlocks, fall.Stretch = 20, "down", []float64{6, 7}, 8
	fall.SpeedBlocksS = [2]float64{20, 20}
	useTestAbilities(t, map[string]AbilityFile{"rain_of_arrows": {Emitters: []AbilityEmitterFile{fall}}})
	var e Effects
	e.Track(AbilityKey{"rain_of_arrows", 1}, Anchor{At: [3]float64{0, 3, 0}, Radius: 2, Life: 2})
	e.Pass(0.1)
	for _, m := range e.Motes() {
		// Started 6 to 7 blocks up, and fell 2 blocks in a tenth of a second.
		if m.Pos[1] < 3+6-2-0.01 || m.Pos[1] > 3+7-2+0.01 {
			t.Fatalf("a falling streak at height %v", m.Pos[1])
		}
	}
}

func TestAnAfterFiresWhereEachMoteEnds(t *testing.T) {
	fall := em("spark", "area", whenCastStart)
	fall.Count, fall.Aim, fall.Stretch, fall.SpeedBlocksS, fall.LifeMS = 4, "down", 8, [2]float64{10, 10}, [2]float64{200, 200}
	puff := em("mote", "projectile", whenAfter)
	puff.Count, puff.After, puff.LifeMS = 3, 1, [2]float64{500, 500}
	useTestAbilities(t, map[string]AbilityFile{"rain_of_arrows": {Emitters: []AbilityEmitterFile{fall, puff}}})
	run := func() []MoteLook {
		var e Effects
		e.Track(AbilityKey{"rain_of_arrows", 9}, Anchor{At: [3]float64{0, 5, 0}, Radius: 2, Life: 2})
		e.Pass(0.15)
		if n := len(e.Motes()); n != 4 {
			t.Fatalf("%d before they land, want the 4 falling", n)
		}
		e.Pass(0.1)
		return e.Motes()
	}
	ms := run()
	if len(ms) != 12 {
		t.Fatalf("%d after they land, want 3 puffs for each of 4", len(ms))
	}
	for _, m := range ms {
		// Each fell 10 blocks a second for 0.2 s: it ends 2 blocks down.
		if math.Abs(m.Pos[1]-3) > 0.05 {
			t.Errorf("a puff at height %v, want where its streak ended, 3", m.Pos[1])
		}
	}
	if again := run(); !reflect.DeepEqual(ms, again) {
		t.Error("the same run's puffs landed differently")
	}
}

func TestAnAfterAdvancesFromTheMomentItsParentEnds(t *testing.T) {
	fall := em("spark", "area", whenCastStart)
	fall.Count, fall.Aim, fall.Stretch = 1, "down", 8
	fall.SpeedBlocksS, fall.LifeMS = [2]float64{10, 10}, [2]float64{200, 200}
	puff := em("mote", "projectile", whenAfter)
	puff.Count, puff.After, puff.Aim = 1, 1, "up"
	puff.SpeedBlocksS, puff.LifeMS = [2]float64{2, 2}, [2]float64{500, 500}
	useTestAbilities(t, map[string]AbilityFile{"rain_of_arrows": {Emitters: []AbilityEmitterFile{fall, puff}}})

	var e Effects
	e.Track(AbilityKey{"rain_of_arrows", 1}, Anchor{At: [3]float64{0, 5, 0}, Radius: 1})
	e.Pass(0.25) // the falling mote ends at 0.20; its puff has lived 0.05 s
	ms := e.Motes()
	if len(ms) != 1 {
		t.Fatalf("%d motes after the landing, want its one puff", len(ms))
	}
	if math.Abs(ms[0].Share-0.1) > 1e-9 || math.Abs(ms[0].Pos[1]-3.1) > 1e-9 {
		t.Errorf("puff after its parent ended: share %v, height %v; want 0.1 and 3.1", ms[0].Share, ms[0].Pos[1])
	}
}
