package audio

import (
	"math"
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// The tests mix into memory. None opens an audio device.

func newMixer() *mixer { return NewMixer().(*mixer) }

// mixed gives the next so many seconds, in blocks of 10 ms as a device
// asks for them.
func mixed(m Mixer, seconds float64) []float32 {
	out := make([]float32, 0, int(seconds*synth.Rate)*2)
	for len(out) < cap(out) {
		b := out[len(out):min(len(out)+960, cap(out))]
		m.Mix(b)
		out = out[:len(out)+len(b)]
	}
	return out
}

// note is a steady note; level is a constant 1, which shows every gain as
// it is.
func note(hz, seconds float64, loop bool) *synth.Sound {
	s := &synth.Sound{L: make([]float32, int(seconds*synth.Rate)), Loop: loop}
	for i := range s.L {
		s.L[i] = float32(0.5 * math.Sin(2*math.Pi*hz*float64(i)/synth.Rate))
	}
	return s
}

func level(v float32, n int, loop bool) *synth.Sound {
	s := &synth.Sound{L: make([]float32, n), Loop: loop}
	for i := range s.L {
		s.L[i] = v
	}
	return s
}

func event(name string, g Group, change func(*Event)) *Event {
	e := NewEvent(name, g, 1, nil, false)
	e.Priority, e.Most = 50, 32
	if change != nil {
		change(e)
	}
	return e
}

func far(near, far float64) func(*Event) {
	return func(e *Event) { e.Distance = &Distance{Near: near, Far: far} }
}

// power is the loudness of one side: the root of the mean square.
func power(out []float32, side int) float64 {
	sum := 0.0
	for i := side; i < len(out); i += 2 {
		sum += float64(out[i]) * float64(out[i])
	}
	return math.Sqrt(sum / float64(len(out)/2))
}

func db(a, b float64) float64 { return 20 * math.Log10(a/b) }

// jump is the largest step from one sample to the next on either side.
func jump(out []float32) float64 {
	most := 0.0
	for i := 2; i < len(out); i++ {
		most = max(most, math.Abs(float64(out[i]-out[i-2])))
	}
	return most
}

// jumpOver is the largest step while something is changed, with the step
// from the last sample before the change.
func jumpOver(m Mixer, change func(), seconds float64) float64 {
	before := mixed(m, 0.01)
	change()
	return jump(append(before, mixed(m, seconds)...))
}

func TestASoundWithNoPlaceIsPlayedAsItIs(t *testing.T) {
	m := newMixer()
	s := &synth.Sound{L: note(440, 0.1, false).L, R: note(660, 0.1, false).L}
	h := m.Play(Play{Sound: s, Event: event("menus.x", Menus, nil)})
	if h == 0 || !m.Playing(h) {
		t.Fatal("it does not play")
	}
	out := mixed(m, 0.2)
	for i := range s.L {
		if out[2*i] != s.L[i] || out[2*i+1] != s.R[i] {
			t.Fatalf("sample %d: %v %v, want %v %v", i, out[2*i], out[2*i+1], s.L[i], s.R[i])
		}
	}
	for i, x := range out[2*len(s.L):] {
		if x != 0 {
			t.Fatalf("sound after the end, at %d: %v", i, x)
		}
	}
	if m.Playing(h) {
		t.Error("it has ended and still plays")
	}
	if got := m.Now(); math.Abs(got-0.2) > 1e-9 {
		t.Errorf("Now is %v after 0.2 s", got)
	}
}

func TestSoundsStartOnTheirSample(t *testing.T) {
	m := newMixer()
	e := event("menus.x", Menus, nil)
	mixed(m, 0.013)
	start := 1001.0
	m.Play(Play{Sound: level(0.25, 10, false), Event: e, At: start / synth.Rate})
	h := m.Play(Play{Sound: level(0.25, 10, false), Event: e, At: start / synth.Rate})
	first := int(start - math.Round(m.Now()*synth.Rate))
	if out := mixed(m, 0.005); power(out, 0) != 0 || !m.Playing(h) {
		t.Error("it did not wait for its time")
	}
	out := mixed(m, 0.05)
	first -= 240
	for i := range len(out) / 2 {
		want := float32(0)
		if i >= first && i < first+10 {
			want = 0.5
		}
		if out[2*i] != want {
			t.Fatalf("sample %d is %v, want %v", i, out[2*i], want)
		}
	}
}

// A stem of music that comes in late is still in step with the others.
func TestALateLoopJoinsInWhereItWouldBe(t *testing.T) {
	m := newMixer()
	e := event("music.x", Music, func(e *Event) { e.Loop = true })
	s := note(100, 0.31, true)
	upside := &synth.Sound{Loop: true, L: make([]float32, len(s.L))}
	for i, x := range s.L {
		upside.L[i] = -x
	}
	mixed(m, 0.01)
	at := m.Now() + 0.02
	m.Play(Play{Sound: s, Event: e, At: at})
	mixed(m, 1.7)
	m.Play(Play{Sound: upside, Event: e, At: at})
	mixed(m, 0.05)
	if p := power(mixed(m, 1), 0); p > 1e-5 {
		t.Errorf("the two do not cancel: %v is left", p)
	}
}

func TestDistance(t *testing.T) {
	last := 1.0
	for d := 0.0; d <= 70; d++ {
		g := Carries(d, 4, 60)
		if g > last || d <= 4 && g != 1 || d >= 60 && g != 0 || d > 4 && d < 60 && !(g > 0 && g < 1) {
			t.Errorf("%v blocks away: %v, and %v before", d, g, last)
		}
		last = g
	}
	loud := func(d float64) float64 {
		m := newMixer()
		m.Play(Play{Sound: note(300, 1, false), Event: event("hits.x", Effects, far(4, 60)), Pos: [3]float64{d, 0, 0}})
		return power(mixed(m, 1), 0)
	}
	near, mid, off := loud(0), loud(20), loud(61)
	if off != 0 || mid <= 0 || db(near, mid) < 6 {
		t.Errorf("0, 20 and 61 blocks away: %v, %v, %v", near, mid, off)
	}
}

func TestLeftAndRight(t *testing.T) {
	sides := func(pos [3]float64, yaw float64) (l, r float64) {
		m := newMixer()
		m.Listen(Listener{Pos: [3]float64{100, 10, 100}, Yaw: yaw})
		for i := range pos {
			pos[i] += [3]float64{100, 10, 100}[i]
		}
		m.Play(Play{Sound: note(300, 1, false), Event: event("hits.x", Effects, far(20, 60)), Pos: pos})
		out := mixed(m, 0.5)
		return power(out, 0), power(out, 1)
	}
	// Yaw 0 looks along +X, and then +Z is on the right (internal/physics).
	for _, c := range []struct {
		pos  [3]float64
		yaw  float64
		side float64
	}{
		{[3]float64{0, 0, 10}, 0, 1}, {[3]float64{0, 0, -10}, 0, -1}, {[3]float64{10, 0, 0}, 0, 0}, {[3]float64{0, 9, 0}, 0, 0}, {[3]float64{}, 0, 0},
		{[3]float64{10, 0, 0}, math.Pi / 2, -1}, {[3]float64{-10, 0, 0}, math.Pi / 2, 1},
	} {
		l, r := sides(c.pos, c.yaw)
		if d := db(r, l); c.side == 0 && math.Abs(d) > 0.1 || c.side*d < 0 || c.side != 0 && math.Abs(d) < 8 || l == 0 || r == 0 {
			t.Errorf("%v with yaw %.2f: left %.3f, right %.3f", c.pos, c.yaw, l, r)
		}
		if p := math.Hypot(l, r); math.Abs(db(p, 0.5)) > 0.2 { // a sine of 0.5 on both sides
			t.Errorf("%v: together %v, as loud wherever it is", c.pos, p)
		}
	}
}

func TestWallsAndWaterMuffle(t *testing.T) {
	play := func(g Group, hz, muffle float64, under bool) float64 {
		m := newMixer()
		m.Listen(Listener{Under: under})
		change := far(4, 60)
		if g == Menus || g == Music {
			change = nil
		}
		m.Play(Play{Sound: note(hz, 1, false), Event: event("hits.x", g, change), Muffle: muffle})
		return power(mixed(m, 1), 0)
	}
	low, high := play(Effects, 100, 0, false), play(Effects, 5000, 0, false)
	if d := db(high, low); math.Abs(d) > 0.5 {
		t.Errorf("with nothing between, high is %v dB of low", d)
	}
	for name, c := range map[string]struct {
		muffle float64
		under  bool
	}{"a wall": {1, false}, "water": {0, true}} {
		l, h := db(low, play(Effects, 100, c.muffle, c.under)), db(high, play(Effects, 5000, c.muffle, c.under))
		if l < 2 || l > 12 || h < l+20 {
			t.Errorf("%s: low is %.1f dB down and high %.1f", name, l, h)
		}
	}
	if half := play(Effects, 2000, 0.5, false); half >= play(Effects, 2000, 0, false) || half <= play(Effects, 2000, 1, false) {
		t.Error("half a wall is not between none and a whole one")
	}
	for _, g := range []Group{Menus, Music, Voices} {
		if a, b := play(g, 5000, 0, false), play(g, 5000, 0, true); math.Abs(db(a, b)) > 0.1 {
			t.Errorf("%s change under water: %v to %v", GroupNames[g], a, b)
		}
	}
}

func TestARoomRingsOnAndOpenAirDoesNot(t *testing.T) {
	hall := &synth.Room{Seconds: 1.5, Size: 1.2, Damp: 0.4, Wet: 0.6}
	play := func(r *synth.Room, g Group) (after, later float64) {
		m := newMixer()
		m.Listen(Listener{Room: r})
		m.Play(Play{Sound: note(500, 0.2, false), Event: event("hits.x", g, far(4, 60)), Pos: [3]float64{8, 0, 0}})
		mixed(m, 0.25)
		a := power(mixed(m, 0.3), 0)
		mixed(m, 2)
		return a, power(mixed(m, 0.3), 0)
	}
	if a, _ := play(nil, Effects); a != 0 {
		t.Errorf("open air rings on: %v", a)
	}
	a, b := play(hall, Effects)
	if a < 1e-3 || b > a/300 {
		t.Errorf("a hall rings %v, and %v after two seconds", a, b)
	}
	if a, _ := play(hall, Menus); a != 0 {
		t.Error("a menu echoes")
	}
	// It rings to -60 dB in about the seconds it says.
	e := newEcho(synth.Room{Seconds: 1, Size: 1, Damp: 0, Wet: 1})
	in, out := make([]float32, synth.Rate*3/2), make([]float32, synth.Rate*3)
	in[0] = 1
	e.add(in, out, 1, 1)
	early, end := power(out[synth.Rate/5:synth.Rate/5*2], 0), power(out[2*synth.Rate:2*synth.Rate+synth.Rate/5], 0)
	if d := db(early, end); d < 40 || d > 65 { // 0.85 s apart
		t.Errorf("a second's room falls %.0f dB in 0.85 s", d)
	}
}

func TestLeavingARoomIsSoft(t *testing.T) {
	m := newMixer()
	a, b := &synth.Room{Seconds: 2, Size: 1, Damp: 0.3, Wet: 1}, &synth.Room{Seconds: 1, Size: 0.5, Damp: 0.5, Wet: 0.5}
	loop := event("places.x", Places, func(e *Event) { e.Loop = true; far(4, 60)(e) })
	m.Listen(Listener{Room: a})
	m.Play(Play{Sound: note(200, 1, true), Event: loop})
	mixed(m, 1)
	steady := jump(mixed(m, 0.5))
	for i, r := range []*synth.Room{b, a, nil, b, nil, a} {
		if j := jumpOver(m, func() { m.Listen(Listener{Room: r}) }, 0.13); j > steady*1.6 {
			t.Errorf("change %d jumps by %v, and %v before", i, j, steady)
		}
	}
	mixed(m, 1)
	if m.out.left != nil || m.out.echo == nil || m.out.echo.room != *a {
		t.Error("the last room is not the one that is heard")
	}
	// The echo alone, when its room is left: it fades and is not cut.
	mixed(m, 1)
	m.StopAll(0)
	mixed(m, 0.05)
	steady = jump(mixed(m, 0.05))
	if j := jumpOver(m, func() { m.Listen(Listener{}) }, 0.5); steady == 0 || j > steady*1.6 {
		t.Errorf("the echo of a room that was left jumps by %v, and %v before", j, steady)
	}
	if p := power(mixed(m, 0.1), 0); p != 0 {
		t.Errorf("it is still heard after half a second: %v", p)
	}
}

func TestGroupsAndMaster(t *testing.T) {
	for g := range Groups {
		m := newMixer()
		m.SetGroup(g, 0.5)
		m.SetMaster(0.5)
		m.Play(Play{Sound: level(0.4, synth.Rate, false), Event: event("x.x", g, nil)})
		if out := mixed(m, 0.1); math.Abs(float64(out[0])-0.1) > 1e-6 {
			t.Errorf("%s at half of half: %v, want 0.1", GroupNames[g], out[0])
		}
		m.SetGroup(g, 0)
		mixed(m, 0.5)
		if p := power(mixed(m, 0.1), 0); p != 0 {
			t.Errorf("%s at nothing is still %v", GroupNames[g], p)
		}
		m.SetGroup(g, 1)
		m.SetMaster(math.NaN())
		mixed(m, 0.5)
		if p := power(mixed(m, 0.1), 0); p != 0 {
			t.Errorf("a master that is no number: %v", p)
		}
	}
}

func TestMusicAndPlacesStepBackForAVoice(t *testing.T) {
	m := newMixer()
	loop := func(e *Event) { e.Loop = true }
	m.Play(Play{Sound: level(0.1, 4800, true), Event: event("music.x", Music, loop)})
	m.Play(Play{Sound: level(0.1, 4800, true), Event: event("menus.x", Menus, loop)})
	before := mixed(m, 1)
	speech := event("voices.pip", Voices, func(e *Event) { e.Duck = 0.5 })
	m.Play(Play{Sound: level(0, synth.Rate, false), Event: speech})
	mixed(m, 0.5)
	during := mixed(m, 0.4)
	mixed(m, 3)
	after := mixed(m, 0.1)
	for _, c := range []struct {
		name string
		out  []float32
		want float64
	}{{"before", before[len(before)-200:], 0.2}, {"during", during, 0.15}, {"after", after, 0.2}} {
		if p := power(c.out, 0); math.Abs(p-c.want) > 0.002 {
			t.Errorf("%s: %v, want %v", c.name, p, c.want)
		}
	}
	// One that is too far off to be heard does not.
	far := event("creatures.x_windup", Effects, func(e *Event) { e.Duck = 1; far(4, 60)(e) })
	m.Play(Play{Sound: level(0, synth.Rate, false), Event: far, Pos: [3]float64{500, 0, 0}})
	mixed(m, 0.5)
	if p := power(mixed(m, 0.1), 0); math.Abs(p-0.2) > 0.002 {
		t.Errorf("a sound out of hearing pushes music back to %v", p)
	}
}

func TestLimitsOfAnEvent(t *testing.T) {
	m := newMixer()
	e := event("hits.x", Effects, func(e *Event) { e.Most = 2 })
	s := level(0.01, synth.Rate, false)
	a, b := m.Play(Play{Sound: s, Event: e}), m.Play(Play{Sound: s, Event: e})
	mixed(m, 0.05)
	c := m.Play(Play{Sound: s, Event: e})
	mixed(m, 0.05)
	if m.Playing(a) || !m.Playing(b) || !m.Playing(c) {
		t.Errorf("of 2 at most, the oldest gives way: %v %v %v", m.Playing(a), m.Playing(b), m.Playing(c))
	}
	g := event("hits.y", Effects, func(e *Event) { e.GapMS = 100 })
	if m.Play(Play{Sound: s, Event: g}) == 0 || m.Play(Play{Sound: s, Event: g}) != 0 {
		t.Error("the second start in one moment is heard")
	}
	mixed(m, 0.09)
	if m.Play(Play{Sound: s, Event: g}) != 0 {
		t.Error("a start after 90 ms of 100 is heard")
	}
	mixed(m, 0.02)
	if m.Play(Play{Sound: s, Event: g}) == 0 {
		t.Error("a start after 110 ms of 100 is not heard")
	}
	if m.Play(Play{Event: e}) != 0 || m.Play(Play{Sound: &synth.Sound{}, Event: e}) != 0 || m.Play(Play{Sound: s}) != 0 {
		t.Error("nothing is played as something")
	}
}

func TestAFullMixerKeepsWhatMatters(t *testing.T) {
	m := newMixer()
	s := level(0.001, synth.Rate, false)
	at := func(name string, prio int, loop bool) Handle {
		snd := s
		if loop {
			snd = level(0.001, synth.Rate, true)
		}
		return m.Play(Play{Sound: snd, Event: event(name, Effects, func(e *Event) { e.Priority, e.Loop = prio, loop })})
	}
	bed := at("land.bed", 50, true)
	bird := at("places.bird", 0, false)
	var rest []Handle
	for i := range MaxVoices - 2 {
		rest = append(rest, at([]string{"a.a", "b.b"}[i%2], 50, false))
	}
	mixed(m, 0.02)
	if at("places.low", -1, false) != 0 {
		t.Error("the least of all starts when the mixer is full")
	}
	up := at("creatures.windup", 100, false)
	next := at("c.c", 50, false)
	mixed(m, 0.02)
	if m.Playing(bird) || !m.Playing(up) || !m.Playing(next) || m.Playing(rest[0]) || !m.Playing(rest[1]) || !m.Playing(bed) {
		t.Errorf("bird %v, wind-up %v, next %v, oldest %v, second %v, bed %v", m.Playing(bird), m.Playing(up), m.Playing(next), m.Playing(rest[0]), m.Playing(rest[1]), m.Playing(bed))
	}
	// A flood in one moment never holds more than there is room for, and
	// all of it fades without a click.
	if j := jumpOver(m, func() {
		for range 500 {
			at("d.d", 60, false)
		}
	}, 0.5); j > 0.05 {
		t.Errorf("a flood jumps by %v", j)
	}
	live := 0
	for i := range m.slots {
		if m.alive(i) {
			live++
		}
	}
	if live > MaxVoices || !m.Playing(up) || !m.Playing(bed) {
		t.Errorf("%d play, the wind-up %v, the bed %v", live, m.Playing(up), m.Playing(bed))
	}
}

func TestStopFadesAndHandlesDoNotOutliveTheirSound(t *testing.T) {
	m := newMixer()
	e := event("places.x", Places, func(e *Event) { e.Loop = true })
	h := m.Play(Play{Sound: level(0.5, 480, true), Event: e})
	mixed(m, 0.1)
	if j := jumpOver(m, func() { m.Stop(h, 0) }, 0.05); j > 0.002 {
		t.Errorf("Stop at once clicks: it jumps by %v", j)
	}
	if m.Playing(h) {
		t.Error("it still plays")
	}
	again := m.Play(Play{Sound: level(0.5, 480, true), Event: e})
	m.Stop(h, 0) // the old handle: its place has another sound now
	mixed(m, 0.1)
	if !m.Playing(again) || again == h {
		t.Error("an old handle ended a new sound")
	}
	m.Stop(again, 1)
	mixed(m, 0.5)
	if p := power(mixed(m, 0.01), 0); math.Abs(p-0.245) > 0.02 {
		t.Errorf("half way through its fade it is %v of 0.5", p)
	}
	m.StopAll(0.02) // sooner than its own
	mixed(m, 0.05)
	if m.Playing(again) {
		t.Error("StopAll left a sound")
	}
	waits := m.Play(Play{Sound: level(0.5, 480, true), Event: e, At: m.Now() + 10})
	m.StopAll(0)
	mixed(m, 0.02)
	if m.Playing(waits) {
		t.Error("StopAll left a sound that waits")
	}
	for _, h := range []Handle{0, h, waits} {
		m.Move(h, [3]float64{})
		m.Gain(h, 1, 0)
		m.Muffle(h, 1)
		m.Stop(h, 0)
	}
}

func TestChangesAreSmooth(t *testing.T) {
	m := newMixer()
	e := event("places.x", Places, func(e *Event) { e.Loop = true; e.Distance = &Distance{Near: 4, Far: 60} })
	h := m.Play(Play{Sound: note(100, 1, true), Event: e, FadeIn: 0.2})
	limit := 0.5 * 1.45 * 2 * math.Pi * 100 / synth.Rate * 1.5 // a note's own steps, and half as much
	if j := jump(mixed(m, 0.3)); j > limit {
		t.Errorf("coming in jumps by %v", j)
	}
	for name, change := range map[string]func(){
		"move":   func() { m.Move(h, [3]float64{0, 0, 30}) },
		"back":   func() { m.Move(h, [3]float64{0, 0, -1}) },
		"muffle": func() { m.Muffle(h, 1) },
		"gain":   func() { m.Gain(h, 0.2, 0) },
		"turn":   func() { m.Listen(Listener{Yaw: 2, Under: true}) },
		"slider": func() { m.SetGroup(Places, 0.3) },
		"master": func() { m.SetMaster(0.4) },
	} {
		if j := jumpOver(m, change, 0.3); j > limit {
			t.Errorf("%s jumps by %v; %v is smooth", name, j, limit)
		}
	}
	m = newMixer()
	h = m.Play(Play{Sound: level(0.5, 480, true), Event: event("music.x", Music, func(e *Event) { e.Loop = true })})
	mixed(m, 0.1)
	m.Gain(h, 0, 1)
	mixed(m, 0.5)
	if p := power(mixed(m, 0.001), 0); math.Abs(p-0.25) > 0.01 {
		t.Errorf("half way to nothing it is %v of 0.5", p)
	}
	mixed(m, 0.6)
	if p := power(mixed(m, 0.1), 0); p != 0 {
		t.Errorf("at the end it is %v", p)
	}
}

func TestSpeed(t *testing.T) {
	m := newMixer()
	h := m.Play(Play{Sound: note(500, 1, false), Event: event("x.x", Menus, nil), Speed: 2})
	out := mixed(m, 0.49)
	turns := 0
	for i := 2; i < len(out); i += 2 {
		if out[i-2] < 0 && out[i] >= 0 {
			turns++
		}
	}
	if turns < 485 || turns > 491 {
		t.Errorf("%d turns in 0.49 s, want 1000 Hz", turns)
	}
	mixed(m, 0.05)
	if m.Playing(h) {
		t.Error("twice as fast is not over in half the time")
	}
	m.Play(Play{Sound: note(480, 0.1, true), Event: event("y.y", Menus, func(e *Event) { e.Loop = true }), Speed: 1.37})
	if j := jump(mixed(m, 1)); j > 0.5*2*math.Pi*480*1.37/synth.Rate*1.1 {
		t.Errorf("a loop's seam jumps by %v", j)
	}
}

func TestTheLimiterHoldsAFullMix(t *testing.T) {
	m := newMixer()
	for i := range 40 {
		m.Play(Play{Sound: note(100+37*float64(i), 1, false), Event: event("x.x", Effects, func(e *Event) { e.Gain = 2; e.Most = 32 })})
	}
	out := mixed(m, 1)
	peak := 0.0
	for _, x := range out {
		peak = max(peak, math.Abs(float64(x)))
	}
	if peak > 1 || peak < 0.8 {
		t.Errorf("40 loud sounds peak at %v", peak)
	}
	mixed(m, 2)
	if m.out.limit != 1 {
		t.Errorf("it never lets go: %v", m.out.limit)
	}
}

// However the device cuts its blocks, it is the same sound.
func TestTheSizeOfABlockDoesNotMatter(t *testing.T) {
	play := func(block func() int) []float32 {
		m := newMixer()
		m.Listen(Listener{Room: &synth.Room{Seconds: 1, Size: 1, Damp: 0.3, Wet: 0.5}})
		e := event("x.x", Effects, func(e *Event) { e.Gain = 0.3; far(4, 60)(e) }) // far below the limiter
		for i := range 6 {
			m.Play(Play{Sound: note(200+50*float64(i), 0.2, false), Event: e, At: 0.01 + 0.03*float64(i), Pos: [3]float64{float64(i), 0, 3}, FadeIn: 0.02})
		}
		out := make([]float32, synth.Rate)
		for i := 0; i < len(out); {
			n := min(2*block(), len(out)-i)
			m.Mix(out[i : i+n])
			i += n
		}
		return out
	}
	rnd := rand.New(rand.NewPCG(1, 2))
	a, b := play(func() int { return 480 }), play(func() int { return 1 + rnd.IntN(700) })
	for i := range a {
		if d := math.Abs(float64(a[i] - b[i])); d > 0.02 { // a fade may end up to a chunk later
			t.Fatalf("sample %d: %v and %v", i/2, a[i], b[i])
		}
	}
}

// busy starts so many sounds, everywhere, each one pitched and filtered.
func busy(m Mixer, voices int, change func(*Event)) []Handle {
	m.Listen(Listener{Room: &synth.Room{Seconds: 1.5, Size: 1.2, Damp: 0.5, Wet: 0.4}})
	s := note(300, 1.3, true)
	var hs []Handle
	for i := range voices {
		e := event(string(rune('a'+i%26))+".x", Effects, func(e *Event) { e.Loop = true; e.Gain = 0.1; far(4, 60)(e) })
		if change != nil {
			change(e)
		}
		hs = append(hs, m.Play(Play{Sound: s, Event: e, Pos: [3]float64{float64(i%9) - 4, 0, 5}, Speed: 0.9 + 0.003*float64(i), Muffle: 0.2}))
	}
	return hs
}

func TestMixNeverAllocates(t *testing.T) {
	m := newMixer()
	hs := busy(m, MaxVoices, nil)
	block := make([]float32, 960)
	m.Mix(block)
	i := 0
	if n := testing.AllocsPerRun(300, func() {
		h := hs[i%len(hs)]
		m.Move(h, [3]float64{float64(i % 40), 0, 3})
		m.Gain(h, float64(i%3), 0.1)
		if i%7 == 0 {
			m.Stop(h, 0.01)
		}
		m.SetGroup(Music, float64(i%2))
		m.Mix(block)
		i++
	}); n != 0 {
		t.Errorf("%v allocations in a block", n)
	}
}

// The game's thread and the audio thread at once, for the race detector.
func TestTheTwoThreadsDoNotMeet(t *testing.T) {
	m := newMixer()
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		out := make([]float32, 960)
		for {
			select {
			case <-stop:
				return
			default:
				m.Mix(out)
				for _, x := range out {
					if !(x >= -1 && x <= 1) {
						t.Errorf("a sample is %v", x)
						return
					}
				}
			}
		}
	})
	rnd := rand.New(rand.NewPCG(3, 4))
	sounds := []*synth.Sound{note(200, 0.05, false), note(300, 0.02, true), level(0.3, 3, true), level(0.5, 1, false)}
	rooms := []*synth.Room{nil, {Seconds: 0.5, Size: 0.5, Damp: 0.2, Wet: 1}, {Seconds: 2, Size: 2, Damp: 0.7, Wet: 0.4}}
	var hs []Handle
	for i := range 30000 {
		s := sounds[rnd.IntN(len(sounds))]
		e := event(string(rune('a'+rnd.IntN(20)))+".x", Group(rnd.IntN(int(Groups))), func(e *Event) {
			e.Loop, e.Priority, e.Duck = s.Loop, rnd.IntN(100), rnd.Float64()
			if rnd.IntN(2) == 0 {
				far(2, 50)(e)
			}
		})
		p := Play{Sound: s, Event: e, Pos: [3]float64{rnd.Float64() * 60, 0, 0}, Speed: rnd.Float64() * 5, FadeIn: rnd.Float64() * 0.01}
		if rnd.IntN(3) == 0 {
			p.At = m.Now() + rnd.Float64()*0.1
		}
		hs = append(hs, m.Play(p))
		h := hs[rnd.IntN(len(hs))]
		m.Move(h, [3]float64{rnd.Float64() * 60, 0, math.Inf(i % 2)})
		m.Muffle(h, rnd.Float64())
		m.Gain(h, rnd.Float64(), rnd.Float64()*0.01)
		m.Stop(hs[rnd.IntN(len(hs))], rnd.Float64()*0.01)
		m.Listen(Listener{Pos: [3]float64{rnd.Float64(), 0, 0}, Yaw: rnd.Float64(), Room: rooms[i/50%3], Under: i%100 < 10})
		m.SetGroup(Group(rnd.IntN(int(Groups))), rnd.Float64())
		if i%5000 == 0 {
			m.StopAll(0.01)
		}
	}
	close(stop)
	wg.Wait()
	m.StopAll(0)
	mixed(m, 0.05)
	for i := range m.slots {
		if m.alive(i) {
			t.Errorf("place %d still plays: %+v", i, m.slots[i].want)
		}
	}
}

func TestTheMailboxGivesTheNewest(t *testing.T) {
	var b mailbox[[4]int]
	b.init()
	if _, isNew := b.get(); isNew {
		t.Error("an empty one has something new")
	}
	const last = 200000
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 1; i <= last; i++ {
			b.put([4]int{i, i, i, i})
		}
	})
	for before := 0; before < last; {
		v, isNew := b.get()
		if isNew && v[0] <= before || v[0] != v[3] {
			t.Fatalf("%v after %d", *v, before)
		}
		before = v[0]
	}
	wg.Wait()
}

// BenchmarkMix says what share of the time it has a block of 10 ms takes:
// the callback must be done long before the block is heard.
func BenchmarkMix(b *testing.B) {
	for _, c := range []struct {
		name   string
		voices int
	}{{"1", 1}, {"32", 32}, {"64", MaxVoices}} {
		b.Run(c.name, func(b *testing.B) {
			m := newMixer()
			busy(m, c.voices, nil)
			block := make([]float32, 960)
			b.ReportAllocs()
			for b.Loop() {
				m.Mix(block)
			}
			b.ReportMetric(100*b.Elapsed().Seconds()/float64(b.N)/0.01, "%deadline")
		})
	}
}
