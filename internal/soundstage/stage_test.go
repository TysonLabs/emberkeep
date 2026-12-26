package soundstage

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/synth"
)

// heard is a real mixer that also writes down what it was asked to play.
type heard struct {
	audio.Mixer
	plays []audio.Play
	hs    []audio.Handle
}

func (m *heard) Play(p audio.Play) audio.Handle {
	h := m.Mixer.Play(p)
	if h != 0 {
		m.plays, m.hs = append(m.plays, p), append(m.hs, h)
	}
	return h
}

// playing gives the events that play now and have not been told to stop.
func (m *heard) playing(name string) (n int) {
	for i, p := range m.plays {
		if strings.HasPrefix(p.Event.Name(), name) && m.Playing(m.hs[i]) {
			n++
		}
	}
	return n
}

type shelf struct {
	t       *audio.Tables
	missing map[string]bool
	asked   map[string]int
	long    *synth.Sound
	short   *synth.Sound
}

func (l *shelf) Event(n string) *audio.Event { return l.t.Events[n] }
func (l *shelf) Take(e *audio.Event) *synth.Sound {
	if l.missing[e.Name()] {
		return nil
	}
	if e.Loop {
		return l.long
	}
	return l.short
}
func (l *shelf) Recipe(n string) *synth.Sound {
	l.asked[n]++
	if l.missing[n] {
		return nil
	}
	return l.long
}
func (l *shelf) Line(who, id string) *synth.Sound { return l.short }

func stage(t *testing.T) (*Stage, *heard, *shelf) {
	t.Helper()
	tb := audio.Built()
	m := &heard{Mixer: audio.NewMixer()}
	quiet := func(s float64, loop bool) *synth.Sound {
		x := &synth.Sound{L: make([]float32, int(s*synth.Rate)), Loop: loop}
		for i := range x.L {
			x.L[i] = 0.1
		}
		return x
	}
	l := &shelf{t: tb, missing: map[string]bool{}, asked: map[string]int{}, long: quiet(3, true), short: quiet(0.3, false)}
	return New(m, l, tb, 1), m, l
}

// run lets time pass in the stage and in the mixer, 20 ms a frame.
func run(s *Stage, m *heard, seconds float64, sc Scene, each func()) {
	buf := make([]float32, 2*synth.Rate/50)
	for range int(math.Round(seconds * 50)) {
		if each != nil {
			each()
		}
		s.Frame(0.02, sc)
		m.Mix(buf)
	}
}

func meadow(mood string, hour float64) Scene {
	return Scene{Zones: []string{"land"}, Hour: hour, Mood: mood}
}

func TestAnOldCueIsDroppedAndAComingOneWaits(t *testing.T) {
	s, m, _ := stage(t)
	run(s, m, 0.1, meadow("calm", 10), nil)
	m.plays, m.hs = nil, nil
	if s.Cue(audio.Cue{Event: "hits.soft", Delay: -audio.Late - 0.01}) != 0 {
		t.Error("a moment too long gone was heard")
	}
	if s.Cue(audio.Cue{Event: "hits.soft", Delay: math.NaN()}) != 0 {
		t.Error("a moment that is no number was heard")
	}
	if s.Cue(audio.Cue{Event: "hits.soft", Delay: -0.1}) == 0 {
		t.Error("a moment just gone was not heard")
	}
	s.Cue(audio.Cue{Event: "hits.stone", Delay: 0.5})
	if got := m.plays[len(m.plays)-1].At - m.Now(); math.Abs(got-0.5) > 1e-6 {
		t.Errorf("a moment 0.5 s ahead starts %v s ahead", got)
	}
	if s.Cue(audio.Cue{Event: "hits.soft", Pos: [3]float64{500, 0, 0}}) != 0 {
		t.Error("a sound out of hearing took a place in the mixer")
	}
	if s.Cue(audio.Cue{Event: "no.such"}) != 0 {
		t.Error("a name nobody has was played")
	}
}

func TestALoopEndsWhenNobodyAsksForIt(t *testing.T) {
	s, m, l := stage(t)
	sc := meadow("calm", 10)
	l.missing["places.fire"] = true
	ask := func() { s.Loop("a", "places.fire", [3]float64{3, 0, 0}, 1) }
	run(s, m, 0.5, sc, ask)
	if m.playing("places.fire") != 0 {
		t.Fatal("a sound that is not made plays")
	}
	l.missing["places.fire"] = false
	run(s, m, 0.5, sc, ask)
	if n := m.playing("places.fire"); n != 1 {
		t.Fatalf("%d fires play, want 1 once it is made", n)
	}
	run(s, m, 0.5, sc, nil)
	if n := m.playing("places.fire"); n != 0 {
		t.Errorf("%d fires play on after nobody asked", n)
	}
}

func TestOnlyTheNearestLoopsSoundAndTheyDoNotTakeTurns(t *testing.T) {
	s, m, _ := stage(t)
	most := audio.Built().Events["places.torch"].Most
	if most == 0 {
		most = 8
	}
	run(s, m, 2, meadow("calm", 10), func() {
		for i := range most + 5 {
			s.Loop(string(rune('a'+i)), "places.torch", [3]float64{1 + 0.3*float64(i), 0, 0}, 1)
		}
	})
	started := 0
	for _, p := range m.plays {
		if p.Event.Name() == "places.torch" {
			started++
			if p.Pos[0] > 1+0.3*float64(most) {
				t.Errorf("a torch at %v is heard and a nearer one is not", p.Pos)
			}
		}
	}
	if started != most {
		t.Errorf("%d torches were started in 2 s, want the nearest %d once each", started, most)
	}
}

func TestTheBedsFollowThePlaceAndTheHour(t *testing.T) {
	s, m, _ := stage(t)
	run(s, m, 1, meadow("calm", 12), nil)
	if m.playing("bed places.meadow_wind") != 1 || m.playing("bed places.night_wind") != 0 {
		t.Fatal("noon on the land is not the day's wind alone")
	}
	run(s, m, 3, meadow("calm", 1), nil)
	if m.playing("bed places.meadow_wind") != 0 || m.playing("bed places.night_wind") != 1 {
		t.Error("the night's wind did not take the day's place")
	}
	run(s, m, 3, Scene{Zones: []string{"great_cavern", "keep"}, Hour: 1, Mood: "calm"}, nil)
	if m.playing("bed places.night_wind") != 0 || s.Place() != "keep.great_cavern" {
		t.Errorf("under the Keep it still sounds of the land, in %q", s.Place())
	}
}

func TestBirdsSingByDayWithinReach(t *testing.T) {
	s, m, _ := stage(t)
	sc := meadow("calm", 12)
	run(s, m, 60, sc, nil)
	birds := 0
	for _, p := range m.plays {
		if strings.HasPrefix(p.Event.Name(), "places.bird") {
			birds++
			if d := math.Hypot(p.Pos[0], p.Pos[2]); d > 61 {
				t.Errorf("a bird sings %v blocks away", d)
			}
		}
		if p.Event.Name() == "wildlife.owl_call" {
			t.Error("an owl calls at noon")
		}
	}
	if birds < 4 || birds > 40 {
		t.Errorf("%d birds in a minute", birds)
	}
}

func TestAFightComesInOverTheCalmAndLeavesSoftly(t *testing.T) {
	s, m, _ := stage(t)
	run(s, m, 1, meadow("calm", 7), nil)
	name, base := s.MusicState()
	if name != "land.calm" || m.playing("stem music.land_calm") != 1 {
		t.Fatalf("the morning's music is %q", name)
	}
	run(s, m, 0.1, meadow("fight", 7), nil)
	name, at := s.MusicState()
	if name != "land.fight" || at != base {
		t.Fatalf("a fight plays %q from %v, want land.fight in step with the calm from %v", name, at, base)
	}
	if m.playing("stem music.land_calm") != 1 || m.playing("stem music.land_fight") != 1 {
		t.Error("the fight did not come in over the calm")
	}
	if p := m.plays[len(m.plays)-1]; p.At != base {
		t.Errorf("the fight's stem starts at %v, not in step from %v", p.At, base)
	}
	run(s, m, 2, meadow("calm", 7), nil)
	if name, _ := s.MusicState(); name != "land.fight" {
		t.Errorf("the fight's music went after 2 s, before its hold is over: %q", name)
	}
	run(s, m, 0.2, meadow("boss", 7), nil)
	if name, _ := s.MusicState(); name != "land.boss" {
		t.Errorf("a boss waits for the fight's hold: %q", name)
	}
	run(s, m, 14, meadow("calm", 7), nil)
	if name, _ := s.MusicState(); name != "land.calm" || m.playing("stem music.boss") != 0 || m.playing("stem music.land_calm") != 1 {
		t.Errorf("after the boss it is %q", name)
	}
	run(s, m, 6, meadow("calm", 10.5), nil)
	if name, _ := s.MusicState(); name != "" || m.playing("stem") != 0 {
		t.Errorf("between its hours there is music: %q", name)
	}
}

func TestCalmMusicStartsOnABar(t *testing.T) {
	s, m, _ := stage(t)
	run(s, m, 1.3, Scene{Zones: []string{"land"}, Hour: 20, Mood: "calm"}, nil)
	_, base := s.MusicState()
	run(s, m, 5, Scene{Zones: []string{"hearth"}, Hour: 20, Mood: "calm"}, nil)
	name, at := s.MusicState()
	bars := (at - base) / (4 * 60.0 / 96)
	if name != "land.home_evening" || math.Abs(bars-math.Round(bars)) > 1e-6 || bars < 0.5 {
		t.Errorf("the hearth's tune %q starts %v bars after the land's", name, bars)
	}
}

func TestTheOldMusicGoesOnUntilTheNewOneIsMade(t *testing.T) {
	s, m, l := stage(t)
	l.missing["music.boss"] = true
	run(s, m, 1, meadow("calm", 7), nil)
	run(s, m, 1, meadow("boss", 7), nil)
	if m.playing("stem music.land_calm") != 1 {
		t.Error("the calm stopped with nothing to follow it")
	}
	l.missing["music.boss"] = false
	run(s, m, 0.5, meadow("boss", 7), nil)
	if m.playing("stem music.boss") != 1 {
		t.Error("the boss's music did not start when it was made")
	}
	if l.asked["music.land_fight"] == 0 {
		t.Error("the fight's music was not asked for ahead")
	}
}

// What a place calls now and then has its own times. They run out while the
// ears are elsewhere, and must not all be heard as they come back, as one who
// walks to and fro over a zone's edge does.
func TestAPlaceComeBackToDoesNotCallAllAtOnce(t *testing.T) {
	s, m, _ := stage(t)
	sc := meadow("calm", 7)
	run(s, m, 40, sc, nil)
	for range 5 {
		run(s, m, 60, Scene{Zones: []string{"workshop"}, Hour: 7, Mood: "calm"}, nil)
		m.plays, m.hs = nil, nil
		run(s, m, 0.5, sc, nil)
		calls := 0
		for _, p := range m.plays {
			if strings.HasPrefix(p.Event.Name(), "places.") {
				calls++
			}
		}
		if calls > 1 {
			t.Errorf("%d calls are heard in the first half second", calls)
		}
	}
}

// Three places meet at a corner. However the ears go round it, their beds
// together stay within 2 dB of one alone, with no gap; and one is
// left when they stand still.
func TestTheBedsDoNotPileUpAtACorner(t *testing.T) {
	s, m, l := stage(t)
	tables := *l.t
	tables.States = nil
	beds := map[string]string{"a": "places.shore", "b": "places.dusk_wind", "c": "places.night_wind"}
	tables.Places = map[string]*audio.Place{}
	for zone, bed := range beds {
		tables.Places[zone] = &audio.Place{Zones: []string{zone}, Beds: []audio.Bed{{Recipe: bed, Gain: 0.3}}}
	}
	s.t = &tables
	at := func(zone string) Scene { return Scene{Zones: []string{zone}, Hour: 12, Mood: "calm"} }
	level := func(seconds float64, sc Scene) (low, high float64) {
		low = math.Inf(1)
		buf := make([]float32, 2*synth.Rate/50)
		for range int(seconds * 50) {
			s.Frame(0.02, sc)
			m.Mix(buf)
			v := math.Abs(float64(buf[len(buf)-1]))
			low, high = min(low, v), max(high, v)
		}
		return low, high
	}
	level(3, at("a"))
	_, one := level(1, at("a"))
	if one <= 0 {
		t.Fatal("a bed is not heard")
	}
	for _, stay := range []float64{0.6, 1, 3} { // the director holds a zone for 0.6 s
		for range 4 {
			for _, zone := range []string{"b", "c", "a"} {
				if low, high := level(stay, at(zone)); high > one*1.25 || low < one*0.8 {
					t.Errorf("%v s in each: the beds are from %.2f to %.2f of one", stay, low/one, high/one)
				}
			}
		}
	}
	level(2.2, at("a"))
	if n := m.playing("bed "); n != 1 || m.playing("bed "+beds["a"]) != 1 {
		t.Errorf("%d beds play on", n)
	}
}

func TestAnotherWorldIsQuietAtOnce(t *testing.T) {
	s, m, _ := stage(t)
	run(s, m, 1, meadow("calm", 7), func() { s.Loop("a", "places.fire", [3]float64{3, 0, 0}, 1) })
	s.Clear(0.3)
	m.Mix(make([]float32, synth.Rate))
	for i, p := range m.plays {
		if m.Playing(m.hs[i]) {
			t.Errorf("%s plays on", p.Event.Name())
		}
	}
	if s.Looping("a") {
		t.Error("the fire is still known")
	}
}

func TestWallsAreAskedForLoopsByTurns(t *testing.T) {
	s, m, _ := stage(t)
	sc := meadow("calm", 7)
	n := 0
	sc.Muffle = func(from, to [3]float64) float64 { n++; return 1 }
	run(s, m, 1, sc, func() { s.Loop("a", "places.fire", [3]float64{3, 0, 0}, 1) })
	if n < 40 || n > 60 {
		t.Errorf("one loop's walls were looked at %d times in 50 frames", n)
	}
	for _, p := range m.plays {
		if p.Event.Name() == "places.fire" && p.Muffle != 1 {
			t.Error("the fire behind a wall started clear")
		}
	}
}

// BenchmarkFrame is what a frame of a busy scene costs the game's thread.
func BenchmarkFrame(b *testing.B) {
	tb := audio.Built()
	l := &shelf{t: tb, asked: map[string]int{}, long: &synth.Sound{L: make([]float32, synth.Rate), Loop: true}, short: &synth.Sound{L: make([]float32, 9600)}}
	m := audio.NewMixer()
	s := New(m, l, tb, 1)
	keys := make([]string, 24)
	for i := range keys {
		keys[i] = string(rune('a' + i))
	}
	buf := make([]float32, 2*400)
	b.ReportAllocs()
	for i := range b.N {
		for j, k := range keys {
			s.Loop(k, "places.torch", [3]float64{float64(j), 0, 0}, 1)
		}
		if i%6 == 0 {
			s.Cue(audio.Cue{Event: "hits.soft"})
		}
		s.Frame(1.0/120, meadow("fight", 7))
		b.StopTimer()
		m.Mix(buf)
		b.StartTimer()
	}
}

// Speak speaks now or not at all: a line that is read too late is not heard
// under the next one.
func TestALineThatIsNotReadIsNotSpokenLater(t *testing.T) {
	s, m, l := stage(t)
	have := l.short
	l.short = nil
	s.Fetch("pip", "hello")
	if h, sec := s.Speak("pip", "hello", [3]float64{}); h != 0 || sec != 0 {
		t.Errorf("a line that is not there gives %v and %v s", h, sec)
	}
	l.short = have
	n := len(m.plays)
	run(s, m, 0.2, Scene{}, nil)
	if len(m.plays) != n {
		t.Error("it was spoken by itself afterwards")
	}
	h, sec := s.Speak("pip", "hello", [3]float64{})
	if h == 0 || sec != have.Seconds() {
		t.Errorf("a line that is there gives %v and %v s", h, sec)
	}
}
