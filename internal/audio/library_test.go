package audio

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// fakeMaker makes a level sound of each recipe, as loud as its seed says,
// and counts what it made.
type fakeMaker struct {
	bank synth.Bank
	mu   sync.Mutex
	made []string
	gate chan struct{} // when it is there, each sound waits for it
	off  float32       // another synth
	bad  string        // a recipe that fails, by what is in its name
}

func (f *fakeMaker) Make(recipe string, variation int) (*synth.Sound, error) {
	r := f.bank[recipe]
	if r == nil {
		return nil, errors.New("no such recipe")
	}
	if f.gate != nil {
		<-f.gate
	}
	f.mu.Lock()
	f.made = append(f.made, fmt.Sprint(recipe, " ", variation))
	f.mu.Unlock()
	if recipe == f.bad {
		panic("a fault")
	}
	n := int(r.LengthMS)
	s := &synth.Sound{L: make([]float32, n), Loop: r.Loop != nil}
	for i := range s.L {
		s.L[i] = (float32(r.Seed)/100 + float32(variation)/1000 + f.off) * float32(math.Sin(float64(i)))
	}
	if r.Room != nil {
		s.R = make([]float32, n)
		copy(s.R, s.L[1:])
	}
	return s, nil
}

func (f *fakeMaker) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.made)
}

func fakeTables() (*Tables, *fakeMaker) {
	bank := synth.Bank{}
	for i, n := range []string{"hits.a", "hits.b", "places.wind", "music.calm"} {
		bank[n] = &synth.Recipe{Seed: int64(10 + 10*i), LengthMS: 1000, Peak: 0.5, Layers: []synth.Layer{{Noise: &synth.Noise{Colour: "pink"}, Gain: 1}}}
	}
	bank["hits.b"].Room = &synth.Room{Seconds: 1, Size: 1}
	bank["hits.b"].Layers = append(bank["hits.b"].Layers, synth.Layer{Recipe: &synth.Use{Name: "hits.a"}, Gain: 1})
	bank["places.wind"].Loop, bank["music.calm"].Loop = &synth.Loop{CrossMS: 10}, &synth.Loop{Ring: true}
	t := &Tables{Recipes: bank, Events: map[string]*Event{},
		Places: map[string]*Place{"land.meadow": {Beds: []Bed{{Recipe: "places.wind"}}}},
		Pieces: map[string]*Piece{"land.calm": {Stems: map[string]string{"calm": "music.calm"}}},
		Voices: map[string]*Voice{"voices.ghost": {Gain: 1, Room: &synth.Room{Seconds: 1, Size: 1, Wet: 1}}}}
	for n, prio := range map[string]int{"hits.a": 10, "hits.b": 90} {
		e := NewEvent(n, Effects, 1, nil, false)
		e.Recipe, e.Variations, e.Priority = n, 3, prio
		t.Events[n] = e
	}
	return t, &fakeMaker{bank: bank}
}

type lines struct {
	mu sync.Mutex
	s  []string
}

func (l *lines) log(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.s = append(l.s, fmt.Sprintf(format, args...))
}

func (l *lines) all() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.s, "\n")
}

// openLibrary starts a library and ends it, with its goroutines, before the
// test's folder goes.
func openLibrary(t *testing.T, tab *Tables, m synth.Maker, ln Lines, o Options) *Sounds {
	l := OpenLibrary(tab, m, ln, o)
	t.Cleanup(func() {
		l.Close()
		l.ended.Wait()
	})
	return l
}

func TestTheLibraryMakesWhatMattersFirstAndNeverWaits(t *testing.T) {
	tab, m := fakeTables()
	m.gate = make(chan struct{})
	l := openLibrary(t, tab, m, nil, Options{Workers: 1})
	a, b := l.Event("hits.a"), l.Event("hits.b")
	if a == nil || b == nil || l.Take(a) != nil || l.Recipe("music.calm") != nil {
		t.Fatal("a sound that is not made is not nil")
	}
	close(m.gate)
	l.Wait()
	// One was on its way or not when the others were asked for.
	got := m.made
	if got[0] == "hits.b 0" {
		got = got[1:]
	}
	want := "music.calm 0,hits.a 0,hits.a 1,hits.a 2,hits.b"
	if got[0] == "hits.a 0" { // on its way before the music was asked for
		want = "hits.a 0,music.calm 0,hits.a 1,hits.a 2,hits.b"
	}
	if !strings.HasPrefix(strings.Join(got, ","), want) {
		t.Errorf("made in the order %v, want %s", m.made, want)
	}
	if n := m.count(); n != 7 {
		t.Errorf("%d made: %v; the bed was not asked for", n, m.made)
	}
	if s := l.Recipe("music.calm"); s == nil || !s.Loop {
		t.Error("the music is not there")
	}
	var last *synth.Sound
	seen := map[*synth.Sound]int{}
	for i := range 300 {
		s := l.Take(a)
		if s == nil || s == last {
			t.Fatalf("take %d is nil or the one before", i)
		}
		last = s
		seen[s]++
	}
	if len(seen) != 3 {
		t.Errorf("%d variations of 3 are heard", len(seen))
	}
}

func TestWhatTheLibraryDoesNotHaveIsLoggedOnce(t *testing.T) {
	tab, m := fakeTables()
	m.bad = "hits.b"
	var log lines
	l := openLibrary(t, tab, m, func(who, id string) (*synth.Sound, error) { return nil, errors.New("no file") }, Options{Log: log.log})
	for range 3 {
		if l.Event("hits.none") != nil || l.Recipe("no.recipe") != nil || l.Take(nil) != nil || l.Line("pip", "x") != nil ||
			l.Take(NewEvent("own", Music, 1, nil, true)) != nil {
			t.Error("nothing is something")
		}
		l.Wait()
		if l.Take(l.Event("hits.b")) != nil {
			t.Error("a sound that failed is there")
		}
	}
	for _, want := range []string{"hits.none", "no.recipe", "pip/x", "hits.b is silent"} {
		if n := strings.Count(log.all(), want); n != 1 {
			t.Errorf("%q is logged %d times:\n%s", want, n, log.all())
		}
	}
	if l.Take(l.Event("hits.a")) == nil {
		t.Error("one bad sound silences the others")
	}
	nan := &synth.Sound{L: []float32{0, float32(math.NaN())}}
	if usable(nan) == nil || usable(&synth.Sound{L: []float32{0}, R: []float32{}}) == nil || usable(nil) == nil {
		t.Error("a spoiled sound is taken")
	}
}

// Many lines have no recording until their speaker has a voice: that is no
// fault, and the log does not name each of them.
func TestALineWithNoRecordingIsNotLogged(t *testing.T) {
	tab, m := fakeTables()
	var log lines
	l := openLibrary(t, tab, m, func(who, id string) (*synth.Sound, error) {
		return nil, &fs.PathError{Op: "open", Path: id, Err: fs.ErrNotExist}
	}, Options{Log: log.log})
	l.Line("pip", "nobody_said_this")
	l.Wait()
	if l.Line("pip", "nobody_said_this") != nil || strings.Contains(log.all(), "nobody_said_this") {
		t.Errorf("the log says\n%s", log.all())
	}
}

func TestSpokenLines(t *testing.T) {
	tab, m := fakeTables()
	say := func(who, id string) (*synth.Sound, error) { return note(300, 0.1, false), nil }
	l := openLibrary(t, tab, m, say, Options{})
	l.Line("pip", "hello")
	l.Line("ghost", "hello")
	l.Wait()
	pip, ghost := l.Line("pip", "hello"), l.Line("ghost", "hello")
	if pip == nil || ghost == nil {
		t.Fatal("a line is not there")
	}
	if len(pip.L) != 4800 || pip.R != nil || len(ghost.L) != 4800+synth.Rate*9/10 || ghost.R == nil {
		t.Errorf("pip has %d samples and the ghost, with its own echo, %d", len(pip.L), len(ghost.L))
	}
	if p := power(ghost.L[6000:16000], 0); p < 1e-3 {
		t.Errorf("the ghost's echo is %v", p)
	}
}

func TestTheCache(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "deep", "sound")
	var opened []*Sounds
	run := func(change func(*Tables, *fakeMaker)) (*Sounds, *fakeMaker, *lines) {
		tab, m := fakeTables()
		if change != nil {
			change(tab, m)
		}
		var log lines
		l := openLibrary(t, tab, m, nil, Options{Cache: dir, Log: log.log})
		opened = append(opened, l)
		l.Wait()
		return l, m, &log
	}
	files := func() []string {
		f, _ := filepath.Glob(filepath.Join(dir, "*"))
		return f
	}
	probes := 2 // hits.a and hits.b, one of each maker they have

	_, m, _ := run(nil)
	if m.count() != 8+probes || len(files()) != 8 {
		t.Fatalf("the first start made %v and keeps %d", m.made, len(files()))
	}
	b, m, log := run(nil)
	if m.count() != probes {
		t.Errorf("the second start made %v again", m.made)
	}
	if !strings.Contains(log.all(), "8 of them kept") {
		t.Errorf("log: %s", log.all())
	}
	b.Recipe("music.calm")
	b.Wait()
	for _, i := range []item{{recipe: "hits.a", variation: 2}, {recipe: "hits.b"}, {recipe: "music.calm"}} {
		x, _ := m.Make(i.recipe, i.variation)
		y := b.items[i].sound
		if y == nil || len(x.L) != len(y.L) || len(x.R) != len(y.R) || x.Loop != y.Loop {
			t.Fatalf("%v comes back as %v", i, y)
		}
		for j := range x.L {
			if math.Abs(float64(x.L[j]-y.L[j])) > 2e-5 || x.R != nil && math.Abs(float64(x.R[j]-y.R[j])) > 2e-5 {
				t.Fatalf("%v: sample %d is %v and was %v", i, j, y.L[j], x.L[j])
			}
		}
	}

	// Broken files of every kind are made again, and are good after that.
	for i, f := range files() {
		b, _ := os.ReadFile(f)
		switch i % 4 {
		case 0:
			b = b[:len(b)/2]
		case 1:
			b[len(b)/3] ^= 1
		case 2:
			b = nil
		case 3:
			b = []byte("hello")
		}
		if err := os.WriteFile(f, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l, _, log := run(nil)
	l.Recipe("music.calm")
	l.Recipe("places.wind")
	l.Wait()
	if n := strings.Count(log.all(), "it is made again"); n != 8 {
		t.Errorf("%d of 8 broken ones are seen:\n%s", n, log.all())
	}
	for _, i := range []item{{recipe: "hits.a"}, {recipe: "music.calm"}, {recipe: "places.wind"}} {
		if l.items[i].sound == nil {
			t.Errorf("%v is not there", i)
		}
	}
	if _, m, _ = run(nil); m.count() != probes {
		t.Errorf("after that %v is made again", m.made)
	}

	// Another recipe, one inside another, and another synth.
	if _, m, _ = run(func(tab *Tables, _ *fakeMaker) { tab.Recipes["music.calm"].Seed++ }); m.count() != 1+probes {
		t.Errorf("one changed recipe makes %v", m.made)
	}
	if _, m, _ = run(func(_ *Tables, m *fakeMaker) { m.off = 0.01 }); m.count() != 8+probes {
		t.Errorf("another synth makes %v", m.made)
	}
	c := &cache{}
	bank, _ := fakeTables()
	k := c.key(bank.Recipes, "hits.b", 0)
	bank.Recipes["hits.a"].Layers[0].Gain = 0.5
	if c.key(bank.Recipes, "hits.b", 0) == k || c.key(bank.Recipes, "hits.b", 1) == c.key(bank.Recipes, "hits.b", 0) {
		t.Error("a changed recipe inside another, or another variation, has the same key")
	}

	// What nobody has used for long goes; what is not the cache's stays.
	// The earlier starts must have tidied first: they would take these files.
	for _, l := range opened {
		l.Close()
		l.ended.Wait()
	}
	old := time.Now().Add(-(cacheDays + 1) * 24 * time.Hour)
	stay := filepath.Join(dir, "a letter.txt")
	os.WriteFile(stay, nil, 0o644)
	gone := filepath.Join(dir, "0123"+cacheExt)
	os.WriteFile(gone, nil, 0o644)
	for _, f := range files() {
		os.Chtimes(f, old, old)
	}
	n := len(files())
	l, _, _ = run(nil)
	l.cache.clean()
	if _, err := os.Stat(gone); err == nil || len(files()) != 8+1 {
		t.Errorf("of %d old files %d stay, want the 8 in use and the letter: %v", n, len(files()), files())
	}
	if _, err := os.Stat(stay); err != nil {
		t.Error("a file that is not the cache's is gone")
	}
}

func TestACacheThatCannotBeWrittenCostsNothingElse(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	os.WriteFile(file, nil, 0o644)
	tab, m := fakeTables()
	var log lines
	l := openLibrary(t, tab, m, nil, Options{Cache: filepath.Join(file, "sound"), Log: log.log})
	l.Wait()
	if l.Take(l.Event("hits.a")) == nil || !strings.Contains(log.all(), "nothing is kept") {
		t.Errorf("no sound, or no word of it: %s", log.all())
	}
}

func TestTheLibraryLetsGoOfWhatIsNotUsed(t *testing.T) {
	tab, m := fakeTables()
	one := int64(4 * 1000)
	// The first sounds of both events always stay: three of the four.
	l := openLibrary(t, tab, m, nil, Options{Memory: 4 * one, Workers: 1, Cache: t.TempDir()})
	l.Wait()
	if l.bytes > 4*one {
		t.Errorf("%d bytes are held of %d", l.bytes, 4*one)
	}
	l.Recipe("music.calm")
	l.Wait()
	if l.Recipe("music.calm") == nil || l.bytes > 4*one {
		t.Errorf("what was asked for is not there, or %d bytes are held", l.bytes)
	}
	// It comes back when it is asked for.
	a := l.Event("hits.a")
	l.Take(a)
	l.Wait()
	if l.Take(a) == nil {
		t.Error("it did not come back")
	}
	sum := int64(0)
	for _, h := range l.items {
		if h.sound != nil {
			sum += size(h.sound)
		}
	}
	if sum != l.bytes {
		t.Errorf("%d bytes are held and %d are counted", sum, l.bytes)
	}
}

// Music and beds that fill the memory never push out an event's first
// sound, whatever was asked for lately: a level up has to be heard the
// first time.
func TestNoEventIsSilentHoweverMuchMusicLoads(t *testing.T) {
	for _, first := range []string{"events", "music"} {
		tab, m := fakeTables()
		for i := range 4 {
			n := fmt.Sprint("music.more", i)
			tab.Recipes[n] = tab.Recipes["music.calm"]
			tab.Pieces["land.calm"].Stems[n] = n
		}
		one := int64(4 * 1000)
		if first == "music" {
			m.gate = make(chan struct{}) // nothing is made before it was asked for
		}
		l := openLibrary(t, tab, m, nil, Options{Memory: 4 * one, Workers: 1, Cache: t.TempDir()})
		if first == "events" {
			l.Wait()
		}
		ask := func() {
			l.Recipe("places.wind")
			l.Recipe("music.calm")
			for i := range 4 {
				l.Recipe(fmt.Sprint("music.more", i))
			}
		}
		ask()
		if m.gate != nil {
			close(m.gate)
		}
		l.Wait()
		// A minute later other music comes.
		l.mu.Lock()
		for _, h := range l.items {
			if !h.used.IsZero() {
				h.used = h.used.Add(-time.Minute)
			}
		}
		l.mu.Unlock()
		ask()
		l.Wait()
		for _, n := range []string{"hits.a", "hits.b"} {
			if l.Take(l.Event(n)) == nil {
				t.Errorf("%s first: %s is silent the first time it is needed", first, n)
			}
		}
	}
}

func TestClosingTheLibraryDoesNotWait(t *testing.T) {
	tab, m := fakeTables()
	m.gate = make(chan struct{})
	l := OpenLibrary(tab, m, nil, Options{Cache: t.TempDir()})
	l.Take(l.Event("hits.a"))
	l.Close()
	l.Wait()
	close(m.gate)
	l.ended.Wait()
	if n, _ := os.ReadDir(l.o.Cache); len(n) != 0 {
		t.Errorf("%d sounds were kept after the end", len(n))
	}
}

// The game asks while the workers make, for the race detector.
func TestTheLibraryFromTwoSides(t *testing.T) {
	tab, m := fakeTables()
	l := openLibrary(t, tab, m, nil, Options{Memory: 10000, Workers: 4, Cache: t.TempDir()})
	for i := range 3000 {
		l.Take(l.Event([]string{"hits.a", "hits.b"}[i%2]))
		l.Recipe([]string{"music.calm", "places.wind"}[i%2])
	}
	l.Wait()
}
