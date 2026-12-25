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
