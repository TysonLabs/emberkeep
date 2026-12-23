package synth

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

var update = flag.Bool("update", false, "write testdata/golden.json again: only when every sound of the game may change")

func testBank(t testing.TB) Bank {
	t.Helper()
	b, errs := LoadBank(os.DirFS("testdata"), ".")
	if len(b) == 0 {
		t.Fatal(errs)
	}
	return b
}

func render(t testing.TB, b Bank, name string, variation int) *Sound {
	t.Helper()
	s, err := New(b).Make(name, variation)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// one makes a bank of one recipe, t.x, from its layers and what follows
// them.
func one(t testing.TB, layers, rest string) Bank {
	t.Helper()
	b, err := ReadRecipes("t.json", []byte(`{"$schema_version": 1, "recipes": {"t.x": {"about": "x", "seed": 7, "layers": [`+layers+`], `+rest+`}}}`))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// print is a sound in a few numbers: its length and 48 of its samples.
type print struct {
	N    int
	L, R []float64
}

func printOf(s *Sound) print {
	p := print{N: len(s.L)}
	for i := range 48 {
		at := (len(s.L) - 1) * (i + 1) / 49
		p.L = append(p.L, math.Round(float64(s.L[at])*1e6)/1e6)
		if s.R != nil {
			p.R = append(p.R, math.Round(float64(s.R[at])*1e6)/1e6)
		}
	}
	return p
}

// The golden numbers were written on an ARM Mac. Windows and Linux on
// Intel must come to the same ones, but for a hair: that is the contract's
// promise.
func TestEveryComputerMakesTheSameSounds(t *testing.T) {
	const file = "testdata/golden/golden.json"
	bank := testBank(t)
	got := map[string]print{}
	for name := range bank {
		for v := range 3 {
			got[fmt.Sprintf("%s %d", name, v)] = printOf(render(t, bank, name, v))
		}
	}
	if *update {
		b, _ := json.Marshal(got)
		if err := os.WriteFile(file, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]print{}
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != len(got) {
		t.Errorf("%d golden sounds, %d made", len(want), len(got))
	}
	for name, w := range want {
		g := got[name]
		if g.N != w.N || len(g.R) != len(w.R) {
			t.Errorf("%s: %d samples, want %d", name, g.N, w.N)
			continue
		}
		for i, v := range append(g.L, g.R...) {
			if d := math.Abs(v - append(w.L, w.R...)[i]); d > 1e-5 {
				t.Errorf("%s: number %d is off by %v", name, i, d)
				break
			}
		}
	}
}

func TestTheSameSoundEachTimeAndFromManyGoroutines(t *testing.T) {
	bank := testBank(t)
	m := New(bank)
	var wg sync.WaitGroup
	for name := range bank {
		want := render(t, bank, name, 2)
		for range 4 {
			wg.Go(func() {
				s, err := m.Make(name, 2)
				if err != nil || !slices.Equal(s.L, want.L) || !slices.Equal(s.R, want.R) {
					t.Errorf("%s: another sound (%v)", name, err)
				}
			})
		}
	}
	wg.Wait()
}

func TestEveryBuiltInSoundIsSound(t *testing.T) {
	bank, _ := LoadBank(data.Audio, "audio/recipes")
	for name, r := range testBank(t) {
		bank[name] = r
	}
	for name, r := range bank {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for v := range 2 {
				s := render(t, bank, name, v)
				top := 0.0
				for _, x := range append(slices.Clone(s.L), s.R...) {
					if x != x {
						t.Fatal("not a number")
					}
					top = math.Max(top, math.Abs(float64(x)))
				}
				if top > 0.8901 || v == 0 && top > r.Peak+0.001 {
					t.Errorf("variation %d: its peak is %v, above %v", v, top, r.Peak)
				}
				if s.Loop != (r.Loop != nil) || s.Seconds() > MaxSeconds+0.001 {
					t.Errorf("loop %v, %v s", s.Loop, s.Seconds())
				}
			}
		})
	}
}

func TestMakeSaysWhatIsWrong(t *testing.T) {
	bank := testBank(t)
	bank["t.deep"] = &Recipe{Layers: []Layer{{Recipe: &Use{Name: "t.wind"}}}}
	for _, c := range []struct {
		name string
		v    int
		says string
	}{{"t.none", 0, "no recipe"}, {"t.air", -1, "the first is 0"}, {"t.deep", 0, "is a loop"}} {
		if s, err := New(bank).Make(c.name, c.v); err == nil || s != nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s %d: %v", c.name, c.v, err)
		}
	}
}

// power gives how much of a sound's power is at a pitch.
func power(s []float32, hz float64) float64 {
	var a, b, all float64
	for i, v := range s {
		w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(len(s)))
		sin, cos := math.Sincos(2 * math.Pi * hz * float64(i) / Rate)
		a, b, all = a+w*float64(v)*sin, b+w*float64(v)*cos, all+w*float64(v)*float64(v)
	}
	return 4 * (a*a + b*b) / float64(len(s)) / all
}

// pitchNear finds the strongest pitch within a semitone of hz.
func pitchNear(s []float32, hz float64) float64 {
	best, at := 0.0, 0.0
	for c := -100.0; c <= 100; c++ {
		f := hz * math.Pow(2, c/1200)
		if p := power(s, f); p > best {
			best, at = p, f
		}
	}
	return at
}

func cents(a, b float64) float64 { return 1200 * math.Log2(a/b) }

func TestNotesAreInTune(t *testing.T) {
	for kind, maker := range map[string]string{
		"tone":   `"tone": {"hz": 1, "harmonics": [1, 0.3]}, "length_ms": 1000`,
		"string": `"string": {"bright": 0.5, "ring_ms": 3000}, "length_ms": 1000`,
		"struck": `"struck": {"modes": [[1, 1, 2]]}, "length_ms": 1000`,
	} {
		for _, note := range []float64{40, 69, 81, 93} {
			b := one(t, fmt.Sprintf(`{%s, "notes": [[%v, 0, 0]], "gain": 1}`, maker, note), `"bpm": 60, "peak": 0.8`)
			got := pitchNear(render(t, b, "t.x", 0).L, NoteHz(note))
			if c := cents(got, NoteHz(note)); math.Abs(c) > 4 {
				t.Errorf("%s: note %v is %v cents off", kind, note, c)
			}
		}
	}
}

func TestARecipeAsALayerIsPlayedAtANote(t *testing.T) {
	b := one(t, `{"tone": {"hz": 440, "harmonics": [1]}, "length_ms": 500, "gain": 1}`, `"peak": 0.8`)
	use := one(t, `{"recipe": {"name": "t.x"}, "notes": [[67, 0, 0]], "gain": 1}`, `"bpm": 60, "peak": 0.8`)
	b["t.y"] = use["t.x"]
	plain, up := render(t, b, "t.x", 0), render(t, b, "t.y", 0)
	want := 440 * math.Pow(2, 7.0/12)
	if c := cents(pitchNear(up.L, want), want); math.Abs(c) > 4 {
		t.Errorf("a fifth up is %v cents off", c)
	}
	if r := plain.Seconds() / up.Seconds(); math.Abs(r-want/440) > 0.02 {
		t.Errorf("it is %v times as short", r)
	}
}

func TestOvertonesThatAreTooHighAreLeftOut(t *testing.T) {
	b := one(t, `{"tone": {"hz": 3100, "harmonics": [1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1]}, "length_ms": 500, "gain": 1}`, `"peak": 0.8`)
	s := render(t, b, "t.x", 0).L
	if p := power(s, 3100*2); p < 0.05 {
		t.Errorf("the second is not there: %v", p)
	}
	for h := 8.0; h <= 12; h++ { // they would fold back to here
		if p := power(s, math.Abs(Rate-3100*h)); p > 1e-6 {
			t.Errorf("overtone %v came back at %v Hz: %v", h, Rate-3100*h, p)
		}
	}
}

func TestALayerMoreLeavesTheOthersAsTheyWere(t *testing.T) {
	bank := testBank(t)
	before := render(t, bank, "t.thing", 3)
	r := bank["t.thing"]
	r.Layers = append(r.Layers, Layer{Noise: &Noise{Colour: "white"}, LengthMS: 50, Gain: 0})
	if after := render(t, bank, "t.thing", 3); !slices.Equal(before.L, after.L) {
		t.Error("a silent layer at the end changed the sound")
	}
}

func TestVariations(t *testing.T) {
	b := one(t, `{"tone": {"hz": 440, "harmonics": [1]}, "length_ms": 500, "gain": 1}`, `"peak": 0.4, "vary": {"semitones": 1, "gain": 0.5}`)
	if c := cents(pitchNear(render(t, b, "t.x", 0).L, 440), 440); c != 0 {
		t.Errorf("variation 0 is %v cents off", c)
	}
	seen := map[float64]bool{}
	for v := 1; v < 8; v++ {
		s := render(t, b, "t.x", v)
		c := cents(pitchNear(s.L, 440), 440)
		top := 0.0
		for _, x := range s.L {
			top = math.Max(top, math.Abs(float64(x)))
		}
		if math.Abs(c) > 100 || top < 0.19 || top > 0.61 {
			t.Errorf("variation %d: %v cents, peak %v", v, c, top)
		}
		seen[math.Round(c)] = true
	}
	if len(seen) < 5 {
		t.Errorf("7 variations have only %d pitches", len(seen))
	}
}

func TestLoopsJoin(t *testing.T) {
	bank := testBank(t)
	for name, long := range map[string]int{"t.tune": 48000, "t.wind": 38400} {
		s := render(t, bank, name, 1)
		if len(s.L) != long || len(s.R) != long {
			t.Fatalf("%s: %d samples, want %d", name, len(s.L), long)
		}
	}
	// The low wind moves little from sample to sample, over the seam too.
	s, most := render(t, bank, "t.wind", 0).L, 0.0
	for i := 1; i < len(s); i++ {
		most = math.Max(most, math.Abs(float64(s[i]-s[i-1])))
	}
	if d := math.Abs(float64(s[0] - s[len(s)-1])); d > most {
		t.Errorf("a step of %v at the seam; the most inside is %v", d, most)
	}
	// What rings on is heard over the start.
	ring := one(t, `{"struck": {"modes": [[1, 1, 1]], "hz": 440}, "at_ms": 300, "gain": 1}`, `"length_ms": 500, "loop": {"ring": true}, "peak": 0.5`)
	if x := render(t, ring, "t.x", 0).L[4000:4400]; slices.Max(x) < 0.1 {
		t.Errorf("only %v before the hit", slices.Max(x))
	}
}

func TestLengthPanAndSilence(t *testing.T) {
	tone := `"tone": {"hz": 440, "harmonics": [1]}, "length_ms": 500, "gain": 1`
	if s := render(t, one(t, `{`+tone+`}`, `"length_ms": 200, "peak": 0.8`), "t.x", 0); len(s.L) != 9600 || s.R != nil || math.Abs(float64(s.L[9599])) > 1e-4 {
		t.Errorf("cut to 200 ms: %d samples, end %v, two ears %v", len(s.L), s.L[len(s.L)-1], s.R != nil)
	}
	s := render(t, one(t, `{`+tone+`, "pan": 1}`, `"peak": 0.8`), "t.x", 0)
	if s.R == nil || slices.Max(s.L) > 1e-6 || slices.Max(s.R) < 0.79 {
		t.Error("pan 1 is not on the right only")
	}
	if s := render(t, one(t, `{`+tone+`}`, `"room": {"seconds": 1, "size": 1, "damp": 0.3, "wet": 0.5}, "peak": 0.8`), "t.x", 0); s.R == nil || s.Seconds() < 1 || s.Seconds() > 1.5 {
		t.Errorf("a room of 1 s lasts %v s after half a second", s.Seconds())
	}
	if s := render(t, one(t, strings.Replace(`{`+tone+`}`, `"gain": 1`, `"gain": 0`, 1), `"peak": 0.8`), "t.x", 0); slices.Max(s.L) != 0 {
		t.Error("no gain is not silent")
	}
}

func TestGrainsFollowTheirEnvelope(t *testing.T) {
	b := one(t, `{"grains": {"of": "noise", "per_second": 300, "low_hz": 2000, "high_hz": 4000, "grain_ms": 4}, "length_ms": 1000, "envelope": {"points": {"points": [[0, 0], [500, 0], [501, 1]]}}, "gain": 1}`, `"peak": 0.8`)
	s := render(t, b, "t.x", 0).L
	if slices.Max(s[:23000]) > 0 || slices.Max(s[25000:]) < 0.5 {
		t.Error("the grains do not follow it")
	}
}

func BenchmarkMake(b *testing.B) {
	bank := testBank(b)
	built, _ := LoadBank(data.Audio, "audio/recipes")
	for n, r := range built {
		bank[n] = r
	}
	m := New(bank)
	for _, name := range sortedNames(bank) {
		b.Run(name, func(b *testing.B) {
			long := 0.0
			b.ReportAllocs()
			for b.Loop() {
				s, err := m.Make(name, 1)
				if err != nil {
					b.Fatal(err)
				}
				long = s.Seconds()
			}
			b.ReportMetric(long*float64(b.N)/b.Elapsed().Seconds(), "x-real-time")
		})
	}
}
