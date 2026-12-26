package impact

import (
	"image"
	"math"
	"strings"
	"testing"
)

// Every sprite has its frames on the sheet, none over another, and each
// frame shows something: the sheet is made, not loaded, so a mistake in
// its code would show as an empty or a cut picture.
func TestEverySpriteIsDrawnOnTheSheet(t *testing.T) {
	sheet := SpriteSheet()
	if sheet.Bounds() != image.Rect(0, 0, spriteSize, spriteSize) {
		t.Fatalf("the sheet is %v", sheet.Bounds())
	}
	used := map[[2]int]string{}
	for _, name := range SpriteNames {
		cells := spriteCells[name]
		if len(cells) == 0 {
			t.Errorf("%s has no frames", name)
		}
		for f, c := range cells {
			if c.x < 0 || c.y < 0 || c.x+c.w > spriteSize || c.y+c.h > spriteSize {
				t.Errorf("%s frame %d is off the sheet: %+v", name, f, c)
				continue
			}
			lit := 0
			for y := c.y; y < c.y+c.h; y++ {
				for x := c.x; x < c.x+c.w; x++ {
					if other := used[[2]int{x, y}]; other != "" {
						t.Fatalf("%s frame %d lies over %s at %d,%d", name, f, other, x, y)
					}
					used[[2]int{x, y}] = name
					if px := sheet.NRGBAAt(x, y); px.A > 0 {
						lit++
						if px.R != 255 || px.G != 255 || px.B != 255 {
							t.Fatalf("%s is not white at %d,%d: the data's colours tint it", name, x, y)
						}
					}
				}
			}
			if lit < c.w*c.h/20 {
				t.Errorf("%s frame %d shows %d pixels of %d", name, f, lit, c.w*c.h)
			}
		}
	}
	// Each kind's own sprite is one of them.
	for kind, name := range defaultSprite {
		if spriteCells[name] == nil {
			t.Errorf("the %s's sprite %q is not on the sheet", kind, name)
		}
	}
	// The frames of a flipbook differ.
	for _, name := range SpriteNames {
		cells := spriteCells[name]
		for f := 1; f < len(cells); f++ {
			if same(sheet, cells[0], cells[f]) {
				t.Errorf("%s frames 1 and %d are the same", name, f+1)
			}
		}
	}
}

func same(img *image.NRGBA, a, b spriteCell) bool {
	for y := range a.h {
		for x := range a.w {
			if img.NRGBAAt(a.x+x, a.y+y) != img.NRGBAAt(b.x+x, b.y+y) {
				return false
			}
		}
	}
	return true
}

// The glow is soft: opaque in its middle, nothing at its edge, falling
// smoothly between.
func TestTheGlowIsSoft(t *testing.T) {
	g := GlowPicture()
	mid, edge := g.NRGBAAt(32, 32).A, g.NRGBAAt(0, 32).A
	if mid < 250 || edge != 0 {
		t.Errorf("middle %d, edge %d", mid, edge)
	}
	last := 256
	for x := 32; x >= 0; x-- {
		a := int(g.NRGBAAt(x, 32).A)
		if a > last {
			t.Fatalf("it brightens going out at %d", x)
		}
		last = a
	}
}

func TestASpritesFramePlaysAndWraps(t *testing.T) {
	u0, v0, u1, v1 := spriteUV(SpriteFlame, 5) // 4 frames: the 2nd
	c := spriteCells[SpriteFlame][1]
	if u0 != float32(c.x)/spriteSize || v0 != float32(c.y)/spriteSize || u1 != float32(c.x+c.w)/spriteSize || v1 != float32(c.y+c.h)/spriteSize {
		t.Errorf("frame 5 of 4 is %v %v %v %v", u0, v0, u1, v1)
	}
}

func TestMagicFieldsAreChecked(t *testing.T) {
	base := func() AbilityEmitterFile {
		return AbilityEmitterFile{Kind: "ember", Attach: "projectile", When: "loop", RateS: 5, Aim: "up", SpeedBlocksS: [2]float64{0, 1},
			LifeMS: [2]float64{100, 200}, SizeBlocks: []float64{0.1, 0.1}, Alpha: []float64{1, 0}, Colour: []string{"#FFF4DC", "#E6B84C"}}
	}
	for _, c := range []struct {
		name   string
		change func(*AbilityEmitterFile)
		says   string
	}{
		{"an unknown sprite", func(e *AbilityEmitterFile) { e.Sprite = "skull" }, `sprite is "skull"`},
		{"a spark with a sprite", func(e *AbilityEmitterFile) { e.Kind, e.Stretch, e.Sprite = "spark", 3, "star" }, "drawn with no sprite"},
		{"a glow with no share", func(e *AbilityEmitterFile) { e.GlowSize = 2 }, "or neither"},
		{"a halo smaller than its mote", func(e *AbilityEmitterFile) { e.GlowSize, e.GlowShare = 0.5, 0.5 }, "at least as large"},
		{"a ribbon on an area", func(e *AbilityEmitterFile) {
			e.Kind, e.Attach, e.Area, e.AreaShare = "ribbon", "area", "circle", []float64{0, 1}
		}, "a ribbon follows a projectile or a socket"},
		{"a ribbon that fires once", func(e *AbilityEmitterFile) { e.Kind, e.When, e.RateS, e.Count = "ribbon", "hit", 0, 3 }, "when loop"},
		{"a decal on a projectile", func(e *AbilityEmitterFile) { e.Kind = "decal" }, "a decal lies under an area"},
		{"an ember always", func(e *AbilityEmitterFile) {
			e.When, e.RateS, e.Attach, e.Area, e.AreaShare = "always", 0, "area", "circle", []float64{0, 1}
		}, "only a decal is"},
		{"an ember that pulses", func(e *AbilityEmitterFile) { e.PulseMS, e.PulseShare = 1000, 0.2 }, "only a decal pulses"},
		{"a pulse with no share", func(e *AbilityEmitterFile) {
			e.Kind, e.When, e.RateS, e.Attach, e.Area, e.AreaShare, e.PulseMS = "decal", "always", 0, "area", "circle", []float64{0, 1}, 1000
		}, "a pulse has a pulse_ms and a pulse_share"},
	} {
		e := base()
		if p := e.check("e", PlayerSide); len(p) > 0 {
			t.Fatalf("the base emitter is refused: %v", p)
		}
		c.change(&e)
		p := strings.Join(e.check("e", PlayerSide), "; ")
		if !strings.Contains(p, c.says) {
			t.Errorf("%s: got %q, want it to say %q", c.name, p, c.says)
		}
	}
}

func ribbonEmitter() AbilityEmitterFile {
	r := em("ribbon", "projectile", whenLoop)
	r.RateS = 60
	r.LifeMS = [2]float64{200, 200}
	r.SizeBlocks = []float64{0.2, 0.05}
	r.Alpha = []float64{1, 0}
	r.GlowSize, r.GlowShare = 2, 0.5
	return r
}

func TestARibbonFollowsItsProjectileAndFades(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{ribbonEmitter()}}})
	var e Effects
	k := AbilityKey{"fire_bolt", 1}
	end := fly(&e, k, [3]float64{0, 2, 0}, 30, 0.5)
	rs := e.Ribbons()
	if len(rs) != 1 {
		t.Fatalf("%d ribbons", len(rs))
	}
	ps := rs[0].Points
	// It is as long as its points last: 0.2 s of a bolt at 30 blocks a
	// second, 6 blocks, at 60 points a second.
	if n := len(ps); n < 11 || n > 13 {
		t.Errorf("%d points", n)
	}
	head, tail := ps[len(ps)-1], ps[0]
	if math.Abs(head.Pos[0]-end[0]) > 1 || math.Abs((head.Pos[0]-tail.Pos[0])-6) > 1 {
		t.Errorf("its head at %v and tail at %v; the bolt is at %v", head.Pos, tail.Pos, end)
	}
	for i := 1; i < len(ps); i++ {
		if ps[i].Pos[0] <= ps[i-1].Pos[0] {
			t.Fatal("its points are not in order from tail to head")
		}
		if ps[i].Width < ps[i-1].Width || ps[i].Colour[3] < ps[i-1].Colour[3] {
			t.Fatal("it is not widest and brightest at its head")
		}
	}
	if !(head.Width > 0.17 && tail.Width < 0.1 && tail.Colour[3] < 100) {
		t.Errorf("head %v wide, tail %v wide and %d opaque", head.Width, tail.Width, tail.Colour[3])
	}
	// It outlives its bolt until its last point fades.
	e.Strike(k, end)
	e.Sweep()
	e.Sweep()
	e.Pass(0.1)
	if len(e.Ribbons()) != 1 || e.Runs() != 0 {
		t.Fatalf("just after the bolt: %d ribbons, %d runs", len(e.Ribbons()), e.Runs())
	}
	e.Pass(0.15)
	if len(e.Ribbons()) != 0 {
		t.Error("the ribbon outlived its last point")
	}
}

func TestRibbonPointsCountUnderTheCap(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{ribbonEmitter()}}})
	SetQuality(Low) // 30 at once
	var e Effects
	for id := range 6 {
		fly(&e, AbilityKey{"fire_bolt", id}, [3]float64{0, float64(id), 0}, 30, 0.1)
	}
	n := 0
	for _, r := range e.Ribbons() {
		n += len(r.Points)
	}
	if n > 30 {
		t.Errorf("%d ribbon points at Low, past its cap of 30", n)
	}
}

func TestLoweringQualityReconcilesRibbonPointsAlreadyOnScreen(t *testing.T) {
	r := ribbonEmitter()
	r.LifeMS = [2]float64{1000, 1000}
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{r}}})
	SetQuality(High)
	var e Effects
	fly(&e, AbilityKey{"fire_bolt", 1}, [3]float64{}, 30, 0.75)
	if n, _ := e.AbilityMotes(); n <= 30 {
		t.Fatalf("High made only %d ribbon points; the test needs more than Low's cap", n)
	}
	SetQuality(Low)
	e.Pass(1.0 / 60)
	if n, most := e.AbilityMotes(); n != most || most != 30 {
		t.Errorf("after changing to Low, %d ribbon points remain; cap is %d", n, most)
	}
	SetQuality(EffectsOff)
	e.Pass(1.0 / 60)
	if n, most := e.AbilityMotes(); n != 0 || most != 0 {
		t.Errorf("after turning effects Off, %d ribbon points remain; cap is %d", n, most)
	}
}

func TestRibbonPointsChooseLivesFromTheConfiguredRange(t *testing.T) {
	r := ribbonEmitter()
	r.RateS = 1000
	r.LifeMS = [2]float64{100, 900}
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{r}}})
	var e Effects
	k := AbilityKey{"fire_bolt", 1}
	e.Track(k, Anchor{})
	e.Sweep()
	e.Pass(0.01) // ten points, with lives spread from 0.1 to 0.9 seconds
	e.Sweep()
	e.Pass(0.5)
	n := 0
	for _, r := range e.Ribbons() {
		n += len(r.Points)
	}
	if n == 0 || n == 10 {
		t.Errorf("%d of 10 ribbon points remain after 0.5 s; their configured lives should differ", n)
	}
}

func TestBuiltInFireBoltHitCountMatchesTheDesign(t *testing.T) {
	if err := UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	var e Effects
	k := AbilityKey{"fire_bolt", 1}
	e.Track(k, Anchor{})
	e.Strike(k, [3]float64{})
	counts := map[string]int{}
	for _, m := range e.Motes() {
		counts[m.Kind]++
	}
	if counts[kindSpark] != 14 || counts[kindSparkle] != 1 || counts[kindFlame] != 3 {
		t.Errorf("Lantern Bolt hit made %d sparks, %d stars and %d tongues; want 14, 1 (a hit has one star, #479) and 3", counts[kindSpark], counts[kindSparkle], counts[kindFlame])
	}
}

func TestGlowShowsOnlyWhereTheQualityAllows(t *testing.T) {
	m := em("mote", "projectile", whenCastStart)
	m.Count, m.GlowSize, m.GlowShare = 1, 3, 0.4
	useTestAbilities(t, map[string]AbilityFile{"fire_bolt": {Emitters: []AbilityEmitterFile{m}}})
	for _, c := range []struct {
		q    Quality
		glow float64
	}{{High, 3}, {Low, 0}} {
		SetQuality(c.q)
		var e Effects
		e.Track(AbilityKey{"fire_bolt", 1}, Anchor{})
		if ms := e.Motes(); len(ms) != 1 || ms[0].Glow != c.glow {
			t.Errorf("%v: %+v", c.q, ms)
		}
	}
}

func decalEmitter() AbilityEmitterFile {
	d := em("decal", "area", whenAlways)
	d.Count, d.RateS = 0, 0
	d.SizeBlocks = []float64{0.5, 1, 1}
	d.Alpha = []float64{0, 1, 1, 0}
	d.SpinTurnsS = 0.25
	d.PulseMS, d.PulseShare = 1000, 0.4
	return d
}

func TestADecalLiesUnderItsAreaForItsLife(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"burning_ground": {Emitters: []AbilityEmitterFile{decalEmitter()}}})
	var e Effects
	k := AbilityKey{"burning_ground", 1}
	at := [3]float64{4, 3, 4}
	look := func(age float64) DecalLook {
		e.Track(k, Anchor{At: at, Radius: 2.5, Age: age, Life: 4})
		ds := e.Decals()
		if len(ds) != 1 {
			t.Fatalf("%d decals", len(ds))
		}
		return ds[0]
	}
	if d := look(0); d.Colour.A != 0 || d.Radius != 1.25 || d.At != at {
		t.Errorf("at its start: %+v", d)
	}
	// Half through: whole size, whole opacity, at a full pulse (2 s is
	// two whole pulses), turned half a turn.
	if d := look(2); d.Radius != 2.5 || d.Colour.A != 255 || math.Abs(d.Turn-math.Pi) > 1e-9 {
		t.Errorf("half through: %+v", d)
	}
	// Half a pulse later it breathes down by pulse_share.
	if d := look(2.5); d.Colour.A != 153 {
		t.Errorf("half a pulse on its opacity is %d, want 153", d.Colour.A)
	}
	if d := look(4); d.Colour.A != 0 {
		t.Errorf("at its end its opacity is %d", d.Colour.A)
	}
	// Reduced motion calms the pulse and the turn.
	SetReducedMotion(true)
	if d := look(2.5); d.Colour.A < 230 || math.Abs(d.Turn-0.25*2*math.Pi*2.5*0.25) > 1e-9 {
		t.Errorf("with reduced motion: %+v", d)
	}
	SetReducedMotion(false)
	SetQuality(EffectsOff)
	if ds := e.Decals(); len(ds) != 0 {
		t.Error("a decal shows with the effects off")
	}
}

// fourKeepers plays four keepers fighting for a time, a frame at a time,
// with the shipped abilities.json: each shoots a Lantern Bolt every 0.4 s
// (14 blocks at 30 blocks a second) and keeps a Burning Ground and a
// Ring of Embers on the ground. It gives the most motes and ribbon
// points at once.
func fourKeepers(e *Effects, seconds float64) (most int) {
	const dt, every, speed, reach = 1.0 / 60, 0.4, 30.0, 14.0
	shot := 0
	for f := 0; float64(f)*dt < seconds; f++ {
		t := float64(f) * dt
		for k := range 4 {
			e.Track(AbilityKey{"burning_ground", k}, Anchor{At: [3]float64{8, 0, float64(k) * 3}, Radius: 2.5, Age: math.Mod(t, 4), Life: 4})
			e.Track(AbilityKey{"ring_of_embers", k}, Anchor{At: [3]float64{-8, 0, float64(k) * 3}, Radius: 3, Age: math.Mod(t, 5), Life: 5})
		}
		for t >= float64(shot/4)*every {
			shot += 4
		}
		// Every bolt shot in the last second that is still seen.
		for id := max(0, shot-16); id < shot; id++ {
			gone := (t - float64(id/4)*every) * speed
			if gone < 0 || gone > reach+0.15*speed {
				continue // not yet shot, or its pop is over
			}
			k := AbilityKey{"fire_bolt", id}
			at := [3]float64{math.Min(gone, reach), 1.5, float64(id%4) * 3}
			e.Track(k, Anchor{At: at, Dir: [3]float64{1, 0, 0}})
			if gone >= reach {
				e.Strike(k, at)
			}
		}
		e.Sweep()
		e.Pass(dt)
		n, _ := e.AbilityMotes()
		most = max(most, n)
	}
	return most
}

func TestFourKeepersStayUnderTheCaps(t *testing.T) {
	t.Cleanup(func() { SetQuality(High) })
	for _, q := range []Quality{High, Low} {
		SetQuality(q)
		var e Effects
		most := fourKeepers(&e, 6)
		if c := AbilityCapsOf(q, false).Motes; most > c {
			t.Errorf("%v: %d at once, past the cap %d", q, most, c)
		}
		t.Logf("%v: at most %d motes and ribbon points at once", q, most)
	}
}

// BenchmarkFourKeepersCasting is the work of a second of four keepers
// fighting, without drawing: see the numbers in #354's pull request.
func BenchmarkFourKeepersCasting(b *testing.B) {
	for b.Loop() {
		var e Effects
		fourKeepers(&e, 1)
	}
}
