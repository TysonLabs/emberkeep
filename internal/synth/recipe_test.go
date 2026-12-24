package synth

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
)

const good = `{"$schema_version": 1, "recipes": {"t.a": {"about": "a test", "seed": 1, "peak": 0.8, "layers": [{"tone": {"hz": 440, "harmonics": [1]}, "length_ms": 100, "gain": 1}]}}}`

func TestTheBuiltInRecipesRead(t *testing.T) {
	bank, errs := LoadBank(data.Audio, "audio/recipes")
	if len(errs) > 0 || len(bank) == 0 {
		t.Fatalf("%d recipes, %v", len(bank), errs)
	}
}

func TestARecipeIsRead(t *testing.T) {
	b, err := ReadRecipes("x/t.json", []byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if hz := b["t.a"].Layers[0].Tone.Hz.At(0.05, 0.1); hz != 440 {
		t.Errorf("a number reads as %v", hz)
	}
}

func TestAWrongRecipeIsRefused(t *testing.T) {
	layer := `"tone": {"hz": 440, "harmonics": [1]}, "length_ms": 100`
	for _, c := range []struct{ from, to, says string }{
		{`"t.a"`, `"u.a"`, "not in the family t"},
		{`"t.a"`, `"t"`, "family.thing"},
		{`"seed": 1`, `"sed": 1`, `unknown field "sed"`},
		{`"seed": 1, `, ``, `no "seed"`},
		{`"peak": 0.8`, `"peak": 1`, "peak is 1"},
		{`"a test"`, `" "`, "about is empty"},
		{`440`, `"high"`, "a value is a number"},
		{`440`, `5`, "hz: point 1"},
		{`440`, `{"points": [[0, 440]], "wave": []}`, `unknown field "wave"`},
		{`440`, `{"points": [[0, 440], [0, 300]]}`, "not after"},
		{`440`, `{"points": [[0, 440]], "waves": [{"hz": 1, "depth": 0.7}, {"hz": 2, "depth": 0.7}]}`, "at most 1"},
		{layer, `"length_ms": 100`, "exactly one of"},
		{layer, layer + `, "noise": {"colour": "pink"}`, "exactly one of"},
		{layer, `"tone": {"hz": 440, "harmonics": [1]}`, "needs length_ms"},
		{layer, `"noise": {"colour": "brown"}, "length_ms": 9`, "white or pink"},
		{layer, `"struck": {"material": "cheese"}`, "bell, chime, metal"},
		{layer, `"struck": {"modes": [[1, 1, 1]]}`, "no hz"},
		{layer, `"voice": {"say": "Hi!", "hz": 300, "semitones": 1, "rate": 1, "tract": 1, "breath": 0, "rough": 0, "wobble": 0}`, "small letters"},
		{layer, `"grains": {"of": "noise", "per_second": 9, "low_hz": 900, "high_hz": 100, "grain_ms": 5}, "length_ms": 9`, "low_hz is above"},
		{layer, layer + `, "envelope": {}`, "one of hit, swell and points"},
		{layer, layer + `, "filters": [{"pass": "up", "hz": 100, "q": 1}]`, "low, band or high"},
		{layer, layer + `, "notes": [[60, 0, 1]]`, "bpm"},
		{`"peak"`, `"bpm": 100, "peak"`, "with notes"},
		{`"peak"`, `"loop": {"ring": true}, "peak"`, "needs length_ms"},
		{`"peak"`, `"length_ms": 90, "loop": {"ring": true, "cross_ms": 5}, "peak"`, "one of cross_ms and ring"},
		{`"peak"`, `"vary": {"at_ms": 5}, "peak"`, "a layer's only"},
		{`{"about"`, `null, "t.b": {"about"`, "null"},
	} {
		file := strings.Replace(good, c.from, c.to, 1)
		if file == good {
			t.Fatalf("%q is not in the file", c.from)
		}
		if _, err := ReadRecipes("t.json", []byte(file)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want %q", c.to, err, c.says)
		}
	}
}

func TestRecipesInsideRecipes(t *testing.T) {
	use := func(name string) string {
		return strings.Replace(good, `"tone": {"hz": 440, "harmonics": [1]}, "length_ms": 100`, `"recipe": {"name": "`+name+`"}`, 1)
	}
	for _, c := range []struct{ name, says string }{{"t.none", "no recipe"}, {"t.a", "use itself"}} {
		_, errs := LoadBank(fstest.MapFS{"r/t.json": {Data: []byte(use(c.name))}}, "r")
		if len(errs) != 1 || !strings.HasPrefix(errs[0].Error(), "r/t.json: t.a: ") || !strings.Contains(errs[0].Error(), c.says) {
			t.Errorf("%s: %v", c.name, errs)
		}
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestCurvesAndEnvelopes(t *testing.T) {
	ratio := Curve{Points: [][2]float64{{0, 100}, {100, 400}}, Ratio: true}
	share := Curve{Points: [][2]float64{{0, 0}, {1, 10}}, Share: true}
	drop := Curve{Points: [][2]float64{{0, 100}}, Drop: &Drop{By: 1.5, MS: 10}}
	wave := Curve{Points: [][2]float64{{0, 100}}, Waves: []Wave{{Hz: 1, Depth: 0.5, InMS: 500}}}
	hit := Envelope{Hit: &Hit{AttackMS: 10, DecayMS: 20}}
	swell := Envelope{Swell: &Swell{Top: 0.25, Sharp: 1}}
	for i, c := range []struct{ got, want float64 }{
		{ratio.At(0.05, 1), 200}, {ratio.At(9, 1), 400}, {share.At(1, 4), 2.5}, {drop.At(0, 1), 250}, {drop.At(5, 9), 100},
		{wave.At(0.25, 1), 125}, {wave.At(1.25, 2), 150},
		{hit.At(0.005, 1), 0.5}, {hit.At(0.03, 1), math.Exp(-1)}, {swell.At(0.5, 2), 1}, {swell.At(2, 2), 0},
	} {
		if !near(c.got, c.want) {
			t.Errorf("%d: %v, want %v", i, c.got, c.want)
		}
	}
}

func TestEveryLayerHasItsOwnSeed(t *testing.T) {
	seen := map[int64]bool{}
	for r := range int64(20) {
		for v := range 16 {
			for l := range MaxLayers {
				seen[LayerSeed(r, v, l)] = true
			}
		}
	}
	if len(seen) != 20*16*MaxLayers {
		t.Errorf("%d different seeds", len(seen))
	}
}
