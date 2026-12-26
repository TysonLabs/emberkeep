package impact

import (
	"math"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/creature"
)

// useForTest puts an abilities.json in use for one test.
func useForTest(t *testing.T, change func(f *AbilitiesFile)) {
	t.Helper()
	was, q, calm := tunedAbilities, quality, reducedMotion
	t.Cleanup(func() { quality, reducedMotion = q, calm; UseAbilities(was) })
	f, err := BuiltInAbilities()
	if err != nil {
		t.Fatal(err)
	}
	if change != nil {
		change(&f)
	}
	f, err = ReadAbilities("abilities.json", WriteAbilities(f))
	if err != nil {
		t.Fatal(err)
	}
	quality, reducedMotion = High, false
	UseAbilities(f)
}

// ownEffect is a creature's own effect, for the tests.
func ownEffect() AbilityFile {
	return AbilityFile{Emitters: []AbilityEmitterFile{{Kind: "ember", Attach: "socket", Socket: "bone", When: "cast_start", Count: 6,
		Aim: "facing", SpreadDegrees: 10, SpeedBlocksS: [2]float64{4, 5}, LifeMS: [2]float64{300, 300},
		SizeBlocks: []float64{0.2, 0.1}, Alpha: []float64{1, 0}, Colour: []string{"#FF8A24", "#7A8F3C"}}}}
}

func TestACueShowsAtItsBoneAndNowhereElse(t *testing.T) {
	useForTest(t, nil)
	at := [3]float64{30, 12, -7}
	for _, name := range creature.CueNames {
		var e Effects
		e.Burst("cue", name, 7, at, [3]float64{1, 0, 0}, 0)
		if len(e.Motes()) == 0 {
			t.Errorf("%s shows nothing", name)
		}
		for range 60 {
			for _, m := range e.Motes() {
				d := math.Sqrt(math.Pow(m.Pos[0]-at[0], 2) + math.Pow(m.Pos[1]-at[1], 2) + math.Pow(m.Pos[2]-at[2], 2))
				if d+m.Size/2 > cueReach || onGround(m.Kind) {
					t.Fatalf("%s: a %s of %v blocks is %v from its bone", name, m.Kind, m.Size, d)
				}
			}
			e.Pass(1.0 / 60)
		}
		if len(e.Motes()) != 0 || e.Runs() != 0 {
			t.Errorf("%s still shows after a second", name)
		}
	}
}

func TestACueFollowsTheEffectsSettings(t *testing.T) {
	useForTest(t, nil)
	count := func(q Quality, calm bool) int {
		quality, reducedMotion = q, calm
		var e Effects
		e.Burst("cue", "flare", 7, [3]float64{}, [3]float64{1, 0, 0}, 0)
		return len(e.Motes())
	}
	high, low, calm, off := count(High, false), count(Low, false), count(High, true), count(EffectsOff, false)
	if !(high > low && low > 0 && high > calm && calm > 0) || off != 0 {
		t.Errorf("high %d, low %d, reduced motion %d, off %d", high, low, calm, off)
	}
}

func TestABurstPlaysAnEffectsHitInTheAir(t *testing.T) {
	useForTest(t, func(f *AbilitiesFile) { f.Creatures = map[string]AbilityFile{"barf_lob": ownEffect()} })
	names, err := ReadClipEffects(fstest.MapFS{"effects/abilities.json": {Data: WriteAbilities(TunedAbilities())}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(names.VFX, "barf_lob") || !slices.Contains(names.VFX, "arrow") || !slices.Equal(names.Cues, []string{"flare", "glint"}) {
		t.Errorf("the names are %+v", names)
	}
	at := [3]float64{3, 9, 4}
	for _, name := range names.VFX {
		var e Effects
		e.Burst("vfx", name, 3, at, [3]float64{0, 0, 1}, 0)
		if len(e.Motes()) == 0 {
			t.Errorf("%s may be named, and shows nothing", name)
		}
		for _, m := range e.Motes() {
			if onGround(m.Kind) {
				t.Errorf("%s draws a %s on the ground", name, m.Kind)
			}
		}
		if e.Runs() != 0 {
			t.Errorf("%s goes on after its burst", name)
		}
	}
	// It flies the way the bone points, the same for the same seed.
	var a, b Effects
	a.Burst("vfx", "barf_lob", 3, at, [3]float64{0, 0, 1}, 0)
	b.Burst("vfx", "barf_lob", 3, at, [3]float64{0, 0, 1}, 0)
	a.Pass(0.1)
	b.Pass(0.1)
	if !slices.Equal(a.Motes(), b.Motes()) || a.Motes()[0].Pos[2] < at[2]+0.3 {
		t.Errorf("the motes are %+v", a.Motes())
	}
	// A name the files do not have shows nothing.
	var none Effects
	none.Burst("vfx", "no_such", 1, at, at, 0)
	none.Burst("cue", "arrow", 1, at, at, 0)
	if len(none.Motes()) != 0 {
		t.Error("an effect that is not there shows")
	}
}

func TestABoneEffectThatCouldLookLikeAHitIsRefused(t *testing.T) {
	built, err := BuiltInAbilities()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		want   string
		change func(f *AbilitiesFile, a AbilityFile)
	}{
		{"creatures.arrow is a name", func(f *AbilitiesFile, a AbilityFile) { f.Creatures["arrow"] = a }},
		{"cues has \"boom\": the cues are glint, flare", func(f *AbilitiesFile, a AbilityFile) { f.Cues = map[string]AbilityFile{"boom": a} }},
		{"creatures.own.emitters[1].kind is \"glyph\"", func(f *AbilitiesFile, a AbilityFile) { a.Emitters[0].Kind = "glyph" }},
		{"creatures.own.emitters[1]: it fires once at the bone", func(f *AbilitiesFile, a AbilityFile) { a.Emitters[0].Socket = "hand" }},
		{"cues.glint.emitters[1] reaches", func(f *AbilitiesFile, a AbilityFile) {
			g := f.Cues["glint"].Emitters[0]
			g.SizeBlocks = []float64{1, 6}
			f.Cues = map[string]AbilityFile{"glint": {Emitters: []AbilityEmitterFile{g}}}
		}},
	} {
		f, own := built, ownEffect()
		f.Creatures = map[string]AbilityFile{"own": own}
		c.change(&f, own)
		if _, err := ReadAbilities("abilities.json", WriteAbilities(f)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("want %q, got %v", c.want, err)
		}
	}
}

// Drawn nearer the eye, an effect keeps its place and size in the picture.
func TestABurstIsDrawnClearOfTheBody(t *testing.T) {
	eye := rl.NewVector3(10, 2, 1)
	l := MoteLook{Pos: [3]float64{0, 2, 1}, Size: 0.5, Sway: 0.1}
	if got := towardsEye(l, eye, 1); math.Abs(got.Pos[0]-1) > 1e-9 || got.Pos[1] != 2 || got.Pos[2] != 1 || math.Abs(got.Size/9-l.Size/10) > 1e-9 {
		t.Errorf("a block nearer: %+v", got)
	}
	if got := towardsEye(l, eye, 40); got.Pos[0] != 5 {
		t.Errorf("it passes the eye: %+v", got)
	}
}

// The bog creatures' five effects (#567), the Mossy Meadowlands' nine (#570),
// the Goblin Crags' six (#575), the Whispering Amberwood's five (#576) and the
// mountain's six (#578) are in the shipped file under the names their clips
// use. They start at the bone, show in the air, follow the effects quality and
// Reduced motion, and have no danger colour: only the telegraph warns. The one
// exception is the lit fuse of the bomb in the air.
func TestTheCreaturesEffects(t *testing.T) {
	useForTest(t, nil)
	built := TunedAbilities()
	names := []string{
		"barf_lob", "blob_spit", "bog_bolt", "bog_hex", "bog_slam",
		"acorn_shot", "acorn_scatter", "ruin_stomp", "pollen_pop", "poise_break", "perfect_parry", "bramble_burst", "prism_dart", "prism_dust", "vine_snap", "petal_whirl",
		"big_bomb", "bomb_lob", "crag_slam", "crystal_bolt", "crystal_hex", "crystal_slam",
		"ember_spark", "lure_flash", "root_slam", "spore_flash", "wing_gust",
		"chill_pulse", "dread_slam", "ember_bolt", "lava_ring", "spark_breath", "stone_slam",
	}
	if len(built.Creatures) != len(names) {
		t.Errorf("%d creatures' effects, want %d", len(built.Creatures), len(names))
	}
	fuses := 0
	at := [3]float64{3, 40, 4}
	for _, name := range names {
		fx, ok := built.Creatures[name]
		if !ok {
			t.Errorf("there is no %s", name)
			continue
		}
		if _, taken := built.Abilities[name]; taken {
			t.Errorf("%s is an ability's name too", name)
		}
		for i, em := range fx.Emitters {
			if em.When != "after" && (em.Attach != "socket" || em.Socket != "bone" || em.When != "cast_start") {
				t.Errorf("%s.emitters[%d] starts at %s %s, %s", name, i+1, em.Attach, em.Socket, em.When)
			}
			where, near, bad := dangerInGradient(em.Colour)
			if bad && name == "bomb_lob" && em.Kind == "ember" {
				fuses++
			} else if bad {
				t.Errorf("%s.emitters[%d].%s is near the danger colour %s", name, i+1, where, near)
			}
			if em.Flash {
				t.Errorf("%s.emitters[%d] flashes", name, i+1)
			}
		}
		count := func(q Quality, calm bool) int {
			quality, reducedMotion = q, calm
			var e Effects
			e.Burst("vfx", name, 7, at, [3]float64{1, 0, 0}, 0)
			for _, m := range e.Motes() {
				if onGround(m.Kind) {
					t.Errorf("%s draws a %s on the ground", name, m.Kind)
				}
			}
			return len(e.Motes())
		}
		high, low, calm, off := count(High, false), count(Low, false), count(High, true), count(EffectsOff, false)
		if !(high > low && low > 0 && high > calm && calm > 0) || off != 0 {
			t.Errorf("%s: high %d, low %d, reduced motion %d, off %d", name, high, low, calm, off)
		}
		if high > 60 { // one special starts up to three
			t.Errorf("%s makes %d motes", name, high)
		}
		if life := BurstLife("vfx", name); life > 1.2 {
			t.Errorf("%s lasts %v s", name, life)
		}
	}
	if fuses != 2 {
		t.Errorf("%d emitters are the bomb's lit fuse, want its light and its sparks", fuses)
	}
	quality, reducedMotion = High, false
	// The lob falls, and the bolt keeps its height and is ahead of it.
	ahead := func(name string) (x, y float64) {
		var e Effects
		e.Burst("vfx", name, 7, at, [3]float64{1, 0, 0}, 0)
		e.Pass(0.1)
		e.Pass(0.1)
		n := 0.0
		for _, m := range e.Motes() {
			if m.Kind == "mote" || m.Kind == "spark" {
				x, y, n = x+m.Pos[0]-at[0], y+m.Pos[1]-at[1], n+1
			}
		}
		return x / n, y / n
	}
	lobX, lobY := ahead("barf_lob")
	boltX, boltY := ahead("bog_bolt")
	if lobX < 0.5 || lobY > -0.1 || boltX < 2*lobX || math.Abs(boltY) > 0.15 {
		t.Errorf("after 200 ms the lob is %.2f ahead and %.2f up, the bolt %.2f and %.2f", lobX, lobY, boltX, boltY)
	}
}

// Thrown forward, the acorn and the prism orb go the way the bone points.
// The three acorns of the scatter leave on more than one side, whatever the
// seed, and the rings go out on every side.
func TestTheMeadowEffectsGoTheirWay(t *testing.T) {
	useForTest(t, nil)
	at := [3]float64{3, 40, 4}
	later := func(name string, seed uint32) []MoteLook {
		var e Effects
		e.Burst("vfx", name, seed, at, [3]float64{1, 0, 0}, 0)
		for range 12 {
			e.Pass(1.0 / 60)
		}
		return e.Motes()
	}
	for _, name := range []string{"acorn_shot", "prism_dart"} {
		far := 0.0
		for _, m := range later(name, 7) {
			if m.Pos[0] < at[0] || math.Abs(m.Pos[2]-at[2]) > 0.5 {
				t.Errorf("%s: a %s is at %v, not ahead of %v", name, m.Kind, m.Pos, at)
			}
			far = max(far, m.Pos[0]-at[0])
		}
		if far < 1.5 {
			t.Errorf("%s is %.2f blocks ahead after 200 ms", name, far)
		}
	}
	for seed := range uint32(40) {
		var ways [][2]float64
		for _, m := range later("acorn_scatter", seed) {
			if m.Kind == "mote" {
				ways = append(ways, [2]float64{m.Pos[0] - at[0], m.Pos[2] - at[2]})
			}
		}
		apart := false
		for _, w := range ways {
			apart = apart || w[0]*ways[0][0]+w[1]*ways[0][1] < -0.5
		}
		if !apart {
			t.Errorf("seed %d: every acorn goes one way: %v", seed, ways)
		}
	}
	for _, name := range []string{"ruin_stomp", "pollen_pop", "poise_break", "perfect_parry", "bramble_burst", "prism_dust", "petal_whirl"} {
		var side [4]bool
		for _, m := range later(name, 7) {
			x, z := m.Pos[0]-at[0], m.Pos[2]-at[2]
			if math.Hypot(x, z) > 0.6 {
				side[int((math.Atan2(z, x)+math.Pi)/(math.Pi/2))%4] = true
			}
		}
		if side != [4]bool{true, true, true, true} {
			t.Errorf("%s goes out on the sides %v only", name, side)
		}
	}
}

// overLife plays an effect from a place, facing +X, to its end, and gives
// every mote of every frame, moved so that the place is the origin.
func overLife(name string, seed uint32, dir [3]float64, see func(t float64, m MoteLook)) {
	at := [3]float64{3, 40, 4}
	var e Effects
	e.Burst("vfx", name, seed, at, dir, 0)
	for f := 0; f < 90; f++ {
		for _, m := range e.Motes() {
			for i := range at {
				m.Pos[i] -= at[i]
			}
			see(float64(f)/60, m)
		}
		e.Pass(1.0 / 60)
	}
}

// The Goblin Crags' bursts (#575) fill the circle of their hit and do not
// leave it, whatever the seed: what shows is where the hit was.
func TestTheCragsBurstsFitTheirCircles(t *testing.T) {
	useForTest(t, nil)
	for name, radius := range map[string]float64{"crag_slam": 3.5, "crystal_slam": 4, "big_bomb": 3, "crystal_hex": 3} {
		for seed := range uint32(40) {
			far := 0.0
			var side [4]bool
			overLife(name, seed, [3]float64{1, 0, 0}, func(_ float64, m MoteLook) {
				if m.Colour.A < 13 {
					return // under a twentieth: it cannot be seen
				}
				d := math.Hypot(m.Pos[0], m.Pos[2])
				far = max(far, d+m.Size/2)
				if d > radius/2 {
					side[int((math.Atan2(m.Pos[2], m.Pos[0])+math.Pi)/(math.Pi/2))%4] = true
				}
			})
			if far > radius || far < 0.8*radius {
				t.Errorf("%s, seed %d: it reaches %.2f blocks of a circle of %v", name, seed, far, radius)
			}
			if side != [4]bool{true, true, true, true} {
				t.Errorf("%s, seed %d: it goes out on the sides %v only", name, seed, side)
			}
		}
	}
}

// The bomb and the crystal bolt fly down their strip of 6 x 1.5 blocks and
// do not pass its far end or its sides, from where the design's clips have the bomb at 780 ms and the
// staff's tip at 730. The bomb stays over the ground, with Reduced motion too.
func TestTheCragsShotsStayInTheirStrips(t *testing.T) {
	useForTest(t, nil)
	for _, c := range []struct {
		name     string
		from     [3]float64 // the bone, from the creature's feet
		dir      [3]float64
		farthest float64 // how far down the strip it must get
	}{
		{"bomb_lob", [3]float64{0.03, 1.19, 0}, [3]float64{0.95, 0.30, 0}, 4.5},
		{"crystal_bolt", [3]float64{0.38, 1.17, 0.45}, [3]float64{1, 0.06, -0.03}, 4.5},
	} {
		for _, calm := range []bool{false, true} {
			reducedMotion = calm
			for seed := range uint32(40) {
				far := 0.0
				overLife(c.name, seed, c.dir, func(at float64, m MoteLook) {
					if m.Colour.A < 13 {
						return
					}
					x, y, z := m.Pos[0]+c.from[0], m.Pos[1]+c.from[1], m.Pos[2]+c.from[2]
					far = max(far, x)
					if x+m.Size/2 > 6 || math.Abs(z)+m.Size/2 > 0.75 {
						t.Errorf("%s, seed %d: a %s of %.2f is at %.2f along and %.2f across after %.2f s", c.name, seed, m.Kind, m.Size, x, z, at)
					}
					if y < 0 {
						t.Errorf("%s, seed %d, calm %v: a %s is %.2f under the ground after %.2f s", c.name, seed, calm, m.Kind, -y, at)
					}
				})
				if !calm && far < c.farthest {
					t.Errorf("%s, seed %d: it gets %.2f blocks down its strip", c.name, seed, far)
				}
			}
		}
	}
}

// Cyan is the crystals' colour (#575): each of their effects is cyan, or as
// good as white, or the grey of the rock.
func TestTheCrystalEffectsAreCyan(t *testing.T) {
	useForTest(t, nil)
	for _, name := range []string{"crystal_bolt", "crystal_hex", "crystal_slam"} {
		cyan := 0
		for i, em := range TunedAbilities().Creatures[name].Emitters {
			for _, hex := range em.Colour {
				c, err := HexColour(hex)
				if err != nil {
					t.Fatal(err)
				}
				if c.R > c.G || c.G > c.B {
					t.Errorf("%s.emitters[%d] has %s", name, i+1, hex)
				}
				if int(c.B)-int(c.R) > 100 {
					cyan++
				}
			}
		}
		if cyan < 3 {
			t.Errorf("%s has %d cyan stops", name, cyan)
		}
	}
}

// The wisp's spark leaves 120 ms before the hit, flies straight along the
// strip that the telegraph shows, and bursts at the strip's end (6 blocks)
// as the hit lands. Nothing of it leaves the strip, not even the burst. It
// starts as in the wisp's clip: at its body, 0.27 behind its middle and 1.38
// above the ground, tipped a little up. It arrives at the height of a
// player's chest, not over the head (3.6 blocks).
func TestTheEmberSparkArrivesWithTheHit(t *testing.T) {
	useForTest(t, nil)
	const strip, wide, behind, up = 6, 1.5, 0.27, 1.38
	at := [3]float64{3, 40, 4}
	middle := at[0] + behind
	for seed := range uint32(20) {
		var e Effects
		e.Burst("vfx", "ember_spark", seed, at, [3]float64{0.966, 0.277, 0}, 0)
		lead, burst := -behind, false
		for ms := 10; ms <= 700; ms += 10 {
			e.Pass(0.01)
			ahead, landed := -behind, false
			for _, m := range e.Motes() {
				far, side := m.Pos[0]-middle, math.Abs(m.Pos[2]-at[2])
				if side > wide/2 || far > strip+0.05 {
					t.Errorf("seed %d, %d ms: a %s is %.2f ahead and %.2f to the side", seed, ms, m.Kind, far, side)
				}
				ahead = max(ahead, far)
				if m.Kind == "ember" { // the burst where it arrives
					if landed = true; !burst && math.Abs(far-strip) > 0.1 {
						t.Errorf("seed %d: it bursts %.2f ahead", seed, far)
					}
					if high := m.Pos[1] - at[1] + up; !burst && (high < 1.5 || high > 2.5) {
						t.Errorf("seed %d: it bursts %.2f above the ground", seed, high)
					}
				}
			}
			if landed && !burst && (ms < 120 || ms > 130) {
				t.Errorf("seed %d: it bursts at %d ms", seed, ms)
			}
			burst = burst || landed
			if ms <= 110 && ahead <= lead {
				t.Errorf("seed %d, %d ms: it is %.2f ahead, after %.2f", seed, ms, ahead, lead)
			}
			lead = ahead
		}
		if !burst {
			t.Errorf("seed %d: nothing bursts at the strip's end", seed)
		}
	}
}

// The four specials of the amberwood hit a circle. Their waves go out on
// every side, nearly to its edge and not past it, so what a player sees is
// never wider than the telegraph. Nothing starts under the ground, 0.4
// blocks under the middle of a ground effect.
func TestTheAmberwoodRingsFillTheirCircles(t *testing.T) {
	useForTest(t, nil)
	at := [3]float64{3, 40, 4}
	for name, radius := range map[string]float64{"lure_flash": 3, "root_slam": 4, "spore_flash": 2.5, "wing_gust": 3.5} {
		for seed := range uint32(20) {
			var e Effects
			e.Burst("vfx", name, seed, at, [3]float64{1, 0, 0}, 0)
			for _, m := range e.Motes() {
				if m.Pos[1] < at[1]-0.4 {
					t.Errorf("%s: a %s starts %.2f under the middle", name, m.Kind, at[1]-m.Pos[1])
				}
			}
			far, side := 0.0, [4]bool{}
			for range 60 {
				e.Pass(1.0 / 60)
				for _, m := range e.Motes() {
					x, z := m.Pos[0]-at[0], m.Pos[2]-at[2]
					out := math.Hypot(x, z)
					if out > radius {
						t.Errorf("%s, seed %d: a %s is %.2f out, past the circle of %v", name, seed, m.Kind, out, radius)
					}
					if m.Kind == "mote" {
						far = max(far, out)
						if out > radius/2 {
							side[int((math.Atan2(z, x)+math.Pi)/(math.Pi/2))%4] = true
						}
					}
				}
			}
			if far < 0.8*radius || side != [4]bool{true, true, true, true} {
				t.Errorf("%s, seed %d: the wave is %.2f out of %v, on the sides %v", name, seed, far, radius, side)
			}
		}
	}
}

// mountainOverLife plays an effect from the origin to its end, and gives
// every mote of every frame that can be seen: a twentieth or more.
func mountainOverLife(name string, seed uint32, dir [3]float64, see func(t float64, m MoteLook)) {
	var e Effects
	e.Burst("vfx", name, seed, [3]float64{}, dir, 0)
	for f := range 90 {
		for _, m := range e.Motes() {
			if m.Colour.A >= 13 {
				see(float64(f)/60, m)
			}
		}
		e.Pass(1.0 / 60)
	}
}

// The mountain's four circles (#578) are filled by their bursts, which do
// not leave them, whatever the seed: what shows is where the hit was.
func TestTheMountainBurstsFitTheirCircles(t *testing.T) {
	useForTest(t, nil)
	for name, radius := range map[string]float64{"lava_ring": 3, "chill_pulse": 3, "stone_slam": 3.5, "dread_slam": 3.5} {
		for _, calm := range []bool{false, true} {
			reducedMotion = calm
			for seed := range uint32(40) {
				far := 0.0
				var side [4]bool
				mountainOverLife(name, seed, [3]float64{1, 0, 0}, func(_ float64, m MoteLook) {
					d := math.Hypot(m.Pos[0], m.Pos[2])
					far = max(far, d+m.Size/2)
					if d > radius/2 {
						side[int((math.Atan2(m.Pos[2], m.Pos[0])+math.Pi)/(math.Pi/2))%4] = true
					}
				})
				if far > radius {
					t.Errorf("%s, seed %d, calm %v: it reaches %.2f blocks of a circle of %v", name, seed, calm, far, radius)
				}
				if !calm && (far < 0.8*radius || side != [4]bool{true, true, true, true}) {
					t.Errorf("%s, seed %d: it reaches %.2f blocks of a circle of %v, on the sides %v", name, seed, far, radius, side)
				}
			}
		}
	}
}

// The ember bolt and the spark breath fly down their strips, over the
// ground, and do not pass the far end or the sides, from where the design's
// clips have the staff's tip at 730 ms and the jaw at 988 ms.
func TestTheMountainShotsStayInTheirStrips(t *testing.T) {
	useForTest(t, nil)
	for _, c := range []struct {
		name          string
		from, dir     [3]float64 // the bone, from the creature's feet
		length, width float64
	}{
		{"ember_bolt", [3]float64{0.40, 1.24, 0.45}, [3]float64{1, 0.06, -0.03}, 6, 1.5},
		{"spark_breath", [3]float64{0.81, 0.71, 0}, [3]float64{0.92, -0.40, 0}, 4, 2.5},
	} {
		for _, mode := range []struct {
			q    Quality
			calm bool
		}{{High, false}, {High, true}, {Low, false}, {Low, true}} {
			quality, reducedMotion = mode.q, mode.calm
			for seed := range uint32(40) {
				far := 0.0
				mountainOverLife(c.name, seed, c.dir, func(at float64, m MoteLook) {
					x, y, z := m.Pos[0]+c.from[0], m.Pos[1]+c.from[1], m.Pos[2]+c.from[2]
					far = max(far, x+m.Size/2)
					back := x - m.Size/2
					if m.Kind == "spark" {
						// drawStreak extends back from the head along the velocity.
						dir := unit(m.Vel, [3]float64{0, 1, 0})
						back = x - dir[0]*m.Size*m.Stretch
					}
					if back < 0 || x+m.Size/2 > c.length || math.Abs(z)+m.Size/2 > c.width/2 || y-m.Size/2 < 0 {
						t.Errorf("%s, seed %d, quality %v, calm %v: a %s of %.2f is %.2f along, %.2f up and %.2f across after %.2f s", c.name, seed, quality, mode.calm, m.Kind, m.Size, x, y, z, at)
					}
				})
				if far == 0 || (quality == High && !mode.calm && far < 0.8*c.length) {
					t.Errorf("%s, seed %d: it gets %.2f blocks down its strip of %v", c.name, seed, far, c.length)
				}
			}
		}
	}
}
