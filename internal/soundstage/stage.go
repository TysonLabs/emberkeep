// Package soundstage is the part of the sound director that needs no
// window (docs/audio.md, "The director"): it takes cues, loops, the place
// and the mood, and tells the mixer what to play. cmd/emberkeep/audio_*.go
// feeds it from the game, and cmd/soundtool from a scene file, so a scene
// sounds as the game does.
//
// A Stage belongs to one goroutine, the game's. None of its methods waits.
package soundstage

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/audio"
)

const (
	// bedFade is how long the beds of one place take to give way to the
	// next one's, in seconds.
	bedFade = 2.0
	// loopFade is how long a loop takes to go when nobody asks for it.
	loopFade = 0.25
	// again is how long a loop, a bed or a stem that could not start waits
	// before it tries again: its sound is still being made, or the mixer is
	// full.
	again = 0.2
	// slowly is how often the beds follow the hour, in seconds.
	slowly = 0.1
	// stale is how long past its time a call of a place is still made, in
	// seconds. One that is later has waited in a place the ears had left.
	stale = 1.0
	// ahead is how long before it sounds a thing is given to the mixer when
	// it must start on a sample (Play.At).
	ahead = 0.06
	// sayWait is how long a spoken line may take to be read and still be
	// spoken.
	sayWait = 3.0
	// muffleFor is how many of the loops' walls are looked at in a frame.
	muffleFor = 4
	// keepReady is how often the fight's music is asked for, so that it is
	// in memory when a fight starts.
	keepReady = 10.0
)

// Scene is what a stage must know each frame.
type Scene struct {
	Ears  [3]float64 // the character's head
	Yaw   float64    // the way the view looks
	Under bool       // the head is under water
	// Zones are the zones the ears are in, the smallest first.
	Zones []string
	Hour  float64
	Mood  string
	// Muffle says how much stands between two points, from 0 to 1. nil is
	// nothing.
	Muffle func(from, to [3]float64) float64
}

// Stage plays a scene in a mixer.
type Stage struct {
	m   audio.Mixer
	l   audio.Library
	t   *audio.Tables
	rnd *rand.Rand

	at        Scene
	placeName string
	place     *audio.Place
	clock     float64 // the seconds of Frame, all together
	slow      float64 // until the beds and the music look again

	loops map[string]*loop
	round []string // the loops' keys still to have their walls looked at
	order []*loop  // used again each frame
	beds  map[string]*bed
	calls map[string]float64 // when each call comes, on clock
	says  []saying
	music music
}

type loop struct {
	key, event string
	e          *audio.Event
	pos        [3]float64
	gain       float64
	asked      bool // since the last Frame
	h          audio.Handle
	muffle     float64
	retry      float64 // on clock
	away       float64 // from the ears, worked out by Frame
}

type bed struct {
	e     *audio.Event
	h     audio.Handle
	gain  float64
	want  float64
	retry float64
}

type saying struct {
	who, id string
	pos     [3]float64
	until   float64
}

// New gives a stage on which nothing plays. seed is for the birds.
func New(m audio.Mixer, l audio.Library, t *audio.Tables, seed uint64) *Stage {
	s := &Stage{m: m, l: l, t: t, rnd: rand.New(rand.NewPCG(seed, 7)),
		loops: map[string]*loop{}, beds: map[string]*bed{}, calls: map[string]float64{}}
	s.music.stems = map[string]*stem{}
	return s
}

var _ audio.Cues = (*Stage)(nil)

// Has says whether the tables have an event, so that code may build a name
// and only then ask for it.
func (s *Stage) Has(event string) bool { return s.t.Events[event] != nil }

// Cue starts a sound. One whose moment is too long gone, or that is too far
// away to be heard, is dropped.
func (s *Stage) Cue(c audio.Cue) audio.Handle {
	if !(c.Delay >= -audio.Late) {
		return 0
	}
	e := s.l.Event(c.Event)
	if e == nil {
		return 0
	}
	if e.Distance != nil && dist(c.Pos, s.at.Ears) >= e.Distance.Far {
		return 0
	}
	sound := s.l.Take(e)
	if sound == nil {
		return 0
	}
	p := audio.Play{Sound: sound, Event: e, Pos: c.Pos, Gain: c.Gain, Speed: c.Speed}
	if c.Delay > 0 {
		p.At = s.m.Now() + c.Delay
	}
	if e.Distance != nil && s.at.Muffle != nil {
		p.Muffle = s.at.Muffle(s.at.Ears, c.Pos)
	}
	return s.m.Play(p)
}

func (s *Stage) Move(h audio.Handle, pos [3]float64)    { s.m.Move(h, pos) }
func (s *Stage) End(h audio.Handle, over float64)       { s.m.Stop(h, over) }
func (s *Stage) Playing(h audio.Handle) bool            { return s.m.Playing(h) }
func (s *Stage) Place() string                          { return s.placeName }
func (s *Stage) Looping(key string) bool                { l := s.loops[key]; return l != nil && l.h != 0 }
func (s *Stage) MusicState() (state string, at float64) { return s.music.name, s.music.base }

// Loop keeps a looping event sounding at a place. It is asked for in every
// frame, before Frame: a loop that was not is faded out. key tells two of
// one event apart. Only the nearest Most of an event are heard.
func (s *Stage) Loop(key, event string, pos [3]float64, gain float64) {
	l := s.loops[key]
	if l == nil || l.event != event {
		if l != nil {
			s.m.Stop(l.h, loopFade)
		}
		e := s.l.Event(event)
		if e == nil {
			return
		}
		l = &loop{key: key, event: event, e: e, muffle: -1}
		s.loops[key] = l
	}
	l.pos, l.gain, l.asked = pos, gain, true
}

// Say speaks a line. A line that is not read yet is spoken when it is, if
// that is soon; its handle is then not known, and Say gives 0.
func (s *Stage) Say(who, id string, pos [3]float64) audio.Handle {
	if h := s.say(who, id, pos); h != 0 {
		return h
	}
	s.says = append(s.says, saying{who, id, pos, s.clock + sayWait})
	return 0
}

func (s *Stage) say(who, id string, pos [3]float64) audio.Handle {
	line := s.l.Line(who, id)
	if line == nil {
		return 0
	}
	e := audio.NewEvent("line "+who, audio.Voices, 1, nil, false)
	if v := s.t.Voices["voices."+who]; v != nil {
		e.Gain, e.Distance, e.Duck = v.Gain, v.Distance, v.Duck
	}
	return s.m.Play(audio.Play{Sound: line, Event: e, Pos: pos})
}

// Speak speaks a line of a talk now, or not at all: a line that is not read
// yet, or has no recording, gives 0, and is not spoken later. It also gives
// how many seconds the line lasts.
func (s *Stage) Speak(who, id string, pos [3]float64) (h audio.Handle, seconds float64) {
	line := s.l.Line(who, id)
	if line == nil {
		return 0, 0
	}
	return s.say(who, id, pos), line.Seconds()
}

// Fetch has a line read, so that Speak finds it.
func (s *Stage) Fetch(who, id string) { s.l.Line(who, id) }

// Clear ends every sound: the game went to another world.
func (s *Stage) Clear(over float64) {
	s.m.StopAll(over)
	clear(s.loops)
	clear(s.beds)
	clear(s.calls)
	s.says, s.round = nil, nil
	s.music = music{stems: map[string]*stem{}}
	s.place, s.placeName, s.slow = nil, "", 0
}

// Frame lets dt seconds pass and moves everything to where it is now.
func (s *Stage) Frame(dt float64, sc Scene) {
	if !(dt >= 0) {
		dt = 0
	}
	s.clock += dt
	s.at = sc
	s.place, s.placeName = s.placeFor(sc.Zones)
	ears := audio.Listener{Pos: sc.Ears, Yaw: sc.Yaw, Under: sc.Under}
	if s.place != nil {
		ears.Room = s.place.Room
	}
	s.m.Listen(ears)
	s.follow()
	if s.slow -= dt; s.slow <= 0 {
		s.slow = slowly
		s.bedsNow()
	}
	s.callsNow()
	s.musicNow()
	keep := s.says[:0]
	for _, w := range s.says {
		if s.say(w.who, w.id, w.pos) == 0 && s.clock < w.until {
			keep = append(keep, w)
		}
	}
	s.says = keep
}

// placeFor is Tables.PlaceFor, asked again only when the zones change.
func (s *Stage) placeFor(zones []string) (*audio.Place, string) {
	if s.place != nil && len(zones) > 0 && slices.Contains(s.place.Zones, zones[0]) {
		return s.place, s.placeName
	}
	return s.t.PlaceFor(zones...)
}

// follow moves the loops, ends those nobody asked for, and lets the nearest
// of each event sound.
func (s *Stage) follow() {
	order := s.order[:0]
	for key, l := range s.loops {
		if !l.asked {
			s.m.Stop(l.h, loopFade)
			delete(s.loops, key)
			continue
		}
		l.asked = false
		l.away = dist(l.pos, s.at.Ears)
		if l.h != 0 {
			l.away *= 0.85 // two at the same distance do not take turns
		}
		order = append(order, l)
	}
	slices.SortFunc(order, func(a, b *loop) int {
		switch {
		case a.away < b.away:
			return -1
		case a.away > b.away:
			return 1
		case a.key < b.key:
			return -1
		}
		return 1
	})
	s.order = order
	s.walls(order)
	heard := map[*audio.Event]int{}
	for _, l := range order {
		most := l.e.Most
		if most <= 0 {
			most = 8
		}
		near := l.e.Distance == nil || l.away < l.e.Distance.Far
		if !near || heard[l.e] >= most {
			if l.h != 0 {
				s.m.Stop(l.h, loopFade)
				l.h = 0
			}
			continue
		}
		heard[l.e]++
		if l.h != 0 && s.m.Playing(l.h) {
			s.m.Move(l.h, l.pos)
			s.m.Muffle(l.h, max(l.muffle, 0))
			s.m.Gain(l.h, l.gain, 0.1)
			continue
		}
		l.h = 0
		if s.clock < l.retry {
			continue
		}
		l.retry = s.clock + again
		sound := s.l.Take(l.e)
		if sound == nil {
			continue
		}
		if l.muffle < 0 {
			l.muffle = s.muffle(l.pos)
		}
		p := audio.Play{Sound: sound, Event: l.e, Pos: l.pos, Gain: l.gain, Muffle: l.muffle, FadeIn: 0.05}
		if l.e.InGroup() == audio.Places && l.e.Distance != nil {
			// Two fires of one recording that start together sound like one
			// hollow fire: each starts somewhere else in it.
			p.FadeIn = 0.6
			p.At = max(s.m.Now()-s.rnd.Float64()*sound.Seconds(), 1e-6)
		}
		l.h = s.m.Play(p)
	}
}

func (s *Stage) muffle(pos [3]float64) float64 {
	if s.at.Muffle == nil {
		return 0
	}
	return s.at.Muffle(s.at.Ears, pos)
}

// walls looks at what stands before a few of the loops, by turns.
func (s *Stage) walls(near []*loop) {
	if s.at.Muffle == nil {
		return
	}
	for n := 0; n < muffleFor; {
		if len(s.round) == 0 {
			for _, l := range near {
				if l.h != 0 && l.e.Distance != nil {
					s.round = append(s.round, l.key)
				}
			}
			if len(s.round) == 0 {
				return
			}
			n = max(n, muffleFor-len(s.round)) // each at most once a frame
		}
		k := s.round[len(s.round)-1]
		s.round = s.round[:len(s.round)-1]
		if l := s.loops[k]; l != nil {
			l.muffle = s.muffle(l.pos)
		}
		n++
	}
}

// bedsNow lets the beds of the place and the hour be heard, and the others
// go.
func (s *Stage) bedsNow() {
	for _, b := range s.beds {
		b.want = 0
	}
	if s.place != nil {
		for _, p := range s.place.Beds {
			b := s.beds[p.Recipe]
			g := p.Gain * p.Hours.Share(s.at.Hour)
			if b == nil {
				if g < 0.001 {
					continue
				}
				b = &bed{e: audio.NewEvent("bed "+p.Recipe, audio.Places, 1, nil, true)}
				s.beds[p.Recipe] = b
			}
			b.want = max(b.want, g)
		}
	}
	for recipe, b := range s.beds {
		switch {
		case b.want < 0.001:
			s.m.Stop(b.h, bedFade)
			delete(s.beds, recipe)
		case b.h != 0 && s.m.Playing(b.h):
			if math.Abs(b.want-b.gain) > 0.002 {
				s.m.Gain(b.h, b.want, bedFade)
				b.gain = b.want
			}
		case s.clock >= b.retry:
			b.retry, b.h = s.clock+again, 0
			if sound := s.l.Recipe(recipe); sound != nil {
				b.gain = b.want
				b.h = s.m.Play(audio.Play{Sound: sound, Event: b.e, Gain: b.gain, FadeIn: bedFade})
			}
		}
	}
}

// callsNow plays what is heard now and then in the place.
func (s *Stage) callsNow() {
	if s.place == nil {
		return
	}
	for _, c := range s.place.Calls {
		due, ok := s.calls[c.Event]
		if !ok || due > s.clock+c.EveryS[1] || due < s.clock-stale {
			// The first comes sooner than it might, but not all at once, and
			// so it is when the ears come back to a place after a while.
			s.calls[c.Event] = s.clock + s.rnd.Float64()*c.EveryS[1]
			continue
		}
		if s.clock < due {
			continue
		}
		s.calls[c.Event] = s.clock + s.within(c.EveryS)
		if s.rnd.Float64() >= c.Hours.Share(s.at.Hour) {
			continue
		}
		way, off := s.rnd.Float64()*2*math.Pi, s.within(c.Away)
		at := s.at.Ears
		at[0], at[1], at[2] = at[0]+off*math.Cos(way), at[1]+off*0.15*s.rnd.Float64(), at[2]+off*math.Sin(way)
		e := s.l.Event(c.Event)
		if e == nil {
			continue
		}
		s.m.Play(audio.Play{Sound: s.l.Take(e), Event: e, Pos: at})
	}
}

func (s *Stage) within(r [2]float64) float64 { return r[0] + (r[1]-r[0])*s.rnd.Float64() }

func dist(a, b [3]float64) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}
