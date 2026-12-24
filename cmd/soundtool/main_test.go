package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// tool runs a command and gives what it says.
func tool(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var b bytes.Buffer
	err := run(args, &b)
	return b.String(), err
}

// The gate of every sound in the game.
func TestTheBuiltInSoundsPassTheCheck(t *testing.T) {
	if said, err := tool(t, "check"); err != nil {
		t.Errorf("%v\n%s", err, said)
	}
}

// sine is a steady tone with soft ends.
func sine(hz, loud, seconds float64) *synth.Sound {
	s := &synth.Sound{L: make([]float32, int(seconds*synth.Rate))}
	for i := range s.L {
		edge := math.Min(1, math.Min(float64(i), float64(len(s.L)-1-i))/480)
		s.L[i] = float32(loud * edge * math.Sin(2*math.Pi*hz*float64(i)/synth.Rate))
	}
	return s
}

func TestCheckFindsEachFault(t *testing.T) {
	loop := &synth.Recipe{LengthMS: 1000, Loop: &synth.Loop{Ring: true}}
	played := use{event: "hits.x", variations: 1, gain: 1, as: "event"}
	for _, c := range []struct {
		says   string
		recipe *synth.Recipe
		use    use
		spoil  func(s *synth.Sound)
	}{
		{"", nil, use{}, func(s *synth.Sound) {}},
		{"", loop, use{}, func(s *synth.Sound) { s.Loop = true }},
		{"silent", nil, use{}, func(s *synth.Sound) { clear(s.L) }},
		{"clipping", nil, use{}, func(s *synth.Sound) { s.L[24000] = 1 }},
		{"DC", nil, use{}, func(s *synth.Sound) {
			for i := range s.L[1000:47000] {
				s.L[1000+i] += 0.05
			}
		}},
		{"only 10 ms", nil, use{}, func(s *synth.Sound) { s.L = sine(440, 0.5, 0.01).L }},
		{"not 1000", loop, use{}, func(s *synth.Sound) { s.L, s.Loop = s.L[:40000], true }},
		{"seam", loop, use{}, func(s *synth.Sound) {
			for i := range s.L {
				s.L[i] = float32(0.5 * math.Cos(math.Pi*float64(i)/48000))
			}
			s.Loop = true
		}},
		{"click at the start", nil, use{}, func(s *synth.Sound) { s.L = s.L[12025:] }},
		{"click at the end", nil, use{}, func(s *synth.Sound) { s.L = s.L[:24025] }},
		{"silent for its first", nil, use{}, func(s *synth.Sound) { clear(s.L[:12000]) }},
		{"silent for its last", nil, use{}, func(s *synth.Sound) { s.L = append(s.L, make([]float32, 60000)...) }},
		{"loudness", nil, played, func(s *synth.Sound) {}},
	} {
		s := sine(440, 0.5, 1)
		c.spoil(s)
		got := strings.Join(faults(item{name: "hits.x", recipe: c.recipe, use: c.use}, measure(s)), "; ")
		if c.says == "" && got != "" || !strings.Contains(got, c.says) {
			t.Errorf("want %q, got %q", c.says, got)
		}
	}
}

func TestTheNumbersAreRight(t *testing.T) {
	// BS.1770's own reference: a 997 Hz sine at full scale in one of two
	// ears is -3.01 LUFS, so in both, and halved, it is -6.02.
	if l := loudness(sine(997, 0.5, 2)); math.Abs(l+6.02) > 0.05 {
		t.Errorf("loudness %v", l)
	}
	// A quarter of the rate, an eighth of a turn off, has its tops between
	// the samples.
	s := &synth.Sound{L: make([]float32, 4800)}
	for i := range s.L {
		s.L[i] = float32(0.9 * math.Sin(math.Pi/2*float64(i)+math.Pi/4))
	}
	if n := measure(s); math.Abs(n.peak-db(0.9*math.Sqrt2/2)) > 0.01 || math.Abs(n.truePeak-db(0.9)) > 0.3 {
		t.Errorf("peak %v, true peak %v", n.peak, n.truePeak)
	}
	if m := middle(sine(3000, 0.5, 1)); math.Abs(m-3000) > 30 {
		t.Errorf("the middle of 3000 Hz is %v", m)
	}
}

const twin = `{"$schema_version": 1, "recipes": {"hits.x": {"about": "a <b>beep</b> </script>", "seed": 1, "layers": [
 {"tone": {"hz": 440, "harmonics": [1]}, "length_ms": 200, "envelope": {"swell": {"top": 0.3, "sharp": 1}}, "gain": 1}], "peak": 0.5VARY}}}`

// folder writes a small data folder: one recipe, and its event with four
// variations.
func folder(t *testing.T, vary string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"recipes/hits.json": strings.Replace(twin, "VARY", vary, 1),
		"events/hits.json":  `{"$schema_version": 1, "events": {"hits.x": {"recipe": "hits.x", "group": "effects", "variations": 4, "gain": 0.3, "priority": 50}}}`,
	} {
		file := filepath.Join(dir, "audio", name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheckFindsVariationsThatAreTheSame(t *testing.T) {
	said, err := tool(t, "check", "-data", folder(t, ""))
	if !errors.Is(err, errFound) || strings.Count(said, "nearly the same") != 3 {
		t.Errorf("%v\n%s", err, said)
	}
	if said, err := tool(t, "check", "-data", folder(t, `, "vary": {"semitones": 4, "gain": 0.3}`)); err != nil {
		t.Errorf("%v\n%s", err, said)
	}
}

func TestRenderedFilesAreReadBack(t *testing.T) {
	dir := t.TempDir()
	if said, err := tool(t, "render", "-out", dir, "hits.stone", "places.meadow_wind@1"); err != nil || !strings.HasPrefix(said, "5 sounds") {
		t.Fatalf("%v: %s", err, said)
	}
	b, err := open("")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		v    int
	}{{"hits.stone", 3}, {"places.meadow_wind", 1}} {
		it := b.item(c.name, c.v)
		want, _ := it.load()
		got, err := readWAV(filepath.Join(dir, it.label()+".wav"))
		if err != nil {
			t.Fatal(err)
		}
		off := func(a, b float32) bool { return math.Abs(float64(a-b)) > 1.0/32000 }
		if slices.CompareFunc(got.L, want.L, func(a, b float32) int {
			if off(a, b) {
				return 1
			}
			return 0
		}) != 0 || len(got.R) != len(want.R) {
			t.Errorf("%s is not what was written", it.label())
		}
	}
	file := filepath.Join(dir, "hits.stone@0.wav")
	if said, err := tool(t, "compare", file, "hits.stone@0"); err != nil || !strings.Contains(said, ": 0.0 dB apart") {
		t.Errorf("%v: %s", err, said)
	}
	for _, bad := range []string{"", "RIFFxxxxWAVE", "RIFFxxxxWAVEdata\xff\xff\xff\xff", "RIFFxxxxWAVEfmt \x10\x00\x00\x00abc"} {
		if _, err := parseWAV([]byte(bad)); err == nil {
			t.Errorf("%q is read as a sound", bad)
		}
	}
}

func TestCompareWithAnOlderFolder(t *testing.T) {
	old, now := folder(t, ""), folder(t, `, "vary": {"semitones": 4}`)
	pic := filepath.Join(t.TempDir(), "c.png")
	said, err := tool(t, "compare", "-data", now, "-against", old, "-out", pic)
	if err != nil || !strings.Contains(said, "3 of 4 sounds differ") || strings.Contains(said, "hits.x@0 to") {
		t.Errorf("%v\n%s", err, said)
	}
	if said, err := tool(t, "compare", "-against", old, "-data", folder(t, "")); err != nil || !strings.Contains(said, "0 of 4") {
		t.Errorf("%v\n%s", err, said)
	}
	if _, err := tool(t, "compare", "hits.stone@0"); err == nil {
		t.Error("one sound is compared with nothing")
	}
}

func TestASheetHasAPanelForEach(t *testing.T) {
	file := filepath.Join(t.TempDir(), "s.png")
	if _, err := tool(t, "sheet", "-out", file, "-variations", "23", "hits.soft"); err != nil {
		t.Fatal(err)
	}
	for name, high := range map[string]int{file: 5 * panelH, strings.Replace(file, "s.png", "s-2.png", 1): panelH} {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		pic, err := png.Decode(f)
		f.Close()
		if err != nil || pic.Bounds().Dy() != high {
			t.Errorf("%s: %v, %v", name, pic.Bounds(), err)
		}
	}
}

func TestEveryLetterOfAnAboutCanBeDrawn(t *testing.T) {
	b, err := open("")
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range b.tables.Recipes {
		for _, c := range strings.ToUpper(name + r.About) {
			if _, ok := glyphs[c]; !ok && c != ' ' {
				t.Errorf("%s: no letter for %q", name, c)
			}
		}
	}
}

func TestThePageHoldsTheSounds(t *testing.T) {
	file := filepath.Join(t.TempDir(), "l.html")
	if _, err := tool(t, "listen", "-out", file, "-title", "A & B", "-data", folder(t, "")); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(file)
	html := string(b)
	if !strings.Contains(html, "<title>A &amp; B</title>") || strings.Contains(html, "{{") {
		t.Error("the title is not in it")
	}
	if regexp.MustCompile(`(src|href)="|https?://`).MatchString(html) {
		t.Error("the page needs something outside it")
	}
	_, rest, _ := strings.Cut(html, `id="sounds">`)
	text, _, _ := strings.Cut(rest, "</script>")
	var all []heard
	if err := json.Unmarshal([]byte(text), &all); err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || len(all[0].Wavs) != 4 || all[0].About != "a <b>beep</b> </script>" || all[0].Gain != 0.3 || all[0].Key == "" {
		t.Errorf("%d sounds: %+v", len(all), all[0].Name)
	}
}

// A play gets its ticket before the first await. Otherwise two quick clicks
// whose AudioContext resumes complete out of order let the older click win.
func TestASecondPlaySupersedesTheFirstBeforeAudioResumes(t *testing.T) {
	html := string(page)
	from := strings.Index(html, "async function play(")
	if from < 0 {
		t.Fatal("the page has no play function")
	}
	to := strings.Index(html[from:], "\n}\n$(\"volume\")")
	if to < 0 {
		t.Fatal("the page's play function has no end")
	}
	play := html[from : from+to]
	ticket := strings.Index(play, "const mine = turn;")
	resume := strings.Index(play, "await ctx.resume();")
	guard := strings.Index(play, "if (mine !== turn) return;")
	active := strings.Index(play, `button.classList.add("on")`)
	if !(ticket >= 0 && ticket < resume && resume < guard && guard < active) {
		t.Errorf("the play request is not fenced across AudioContext.resume:\n%s", play)
	}
}

func TestWrongCommandsAreRefused(t *testing.T) {
	for _, c := range []struct {
		says string
		args []string
	}{
		{"usage", nil}, {"no command", []string{"play"}}, {"needs -out", []string{"render"}},
		{"no recipe", []string{"check", "hits.none"}}, {"after @", []string{"check", "hits.stone@x"}},
		{"not a data folder", []string{"check", "-data", t.TempDir()}},
	} {
		if _, err := tool(t, c.args...); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%v: %v", c.args, err)
		}
	}
}
