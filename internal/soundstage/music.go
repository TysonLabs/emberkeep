package soundstage

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/audio"
)

// music is the piece that plays and the state it is in (docs/audio.md,
// "Music").
type music struct {
	name  string
	state *audio.State
	piece string
	// base is when the piece's stems started, in the mixer's time. A stem
	// that comes in later has the same start, so it is in step.
	base  float64
	since float64 // when the state began
	stems map[string]*stem
	ready float64 // when the fight's music was last asked for, on clock
	look  float64 // when a stem that is missing is tried again, on clock
}

type stem struct {
	h    audio.Handle
	gain float64
}

// moodRank is how much a mood matters: a state holds against one that
// matters less, and gives way at once to one that matters more.
func moodRank(mood string) int { return slices.Index(audio.Moods, mood) }

// musicNow moves the music to the state that fits, softly.
func (s *Stage) musicNow() {
	mu := &s.music
	now := s.m.Now()
	want, name := s.t.StateFor(s.at.Mood, s.placeName, s.at.Hour)
	s.prefetch()
	if want == mu.state {
		s.stemsNow()
		return
	}
	if old := mu.state; old != nil && now-mu.since < old.HoldMS/1000 && (want == nil || moodRank(want.Mood) <= moodRank(old.Mood)) {
		s.stemsNow()
		return
	}
	if want == nil {
		s.leave(mu.state.FadeOutMS / 1000)
		mu.name, mu.state, mu.piece = "", nil, ""
		return
	}
	same := want.Piece == mu.piece && len(mu.stems) > 0
	if !s.made(want, same) {
		s.stemsNow() // the old one goes on until the new one is there
		return
	}
	start := now + ahead
	if want.Start == "bar" && len(mu.stems) > 0 {
		p := s.t.Pieces[mu.piece]
		bar := float64(p.Beats) * 60 / p.BPM
		start = mu.base + math.Ceil((now-mu.base)/bar)*bar
		if start-now > ahead {
			s.stemsNow()
			return
		}
	}
	if !same {
		out := want.FadeInMS / 1000
		if mu.state != nil {
			out = mu.state.FadeOutMS / 1000
		}
		s.leave(out)
		mu.piece, mu.base = want.Piece, start
	}
	mu.name, mu.state, mu.since, mu.look = name, want, now, 0
	s.stemsNow()
}

// leave ends the piece that plays.
func (s *Stage) leave(over float64) {
	for n, st := range s.music.stems {
		s.m.Stop(st.h, over)
		delete(s.music.stems, n)
	}
}

// made asks for a state's stems and says whether all of them are there. A
// state of the piece that plays does not wait: its stems come in when they
// are made.
func (s *Stage) made(st *audio.State, same bool) bool {
	all := true
	for n, g := range st.Stems {
		if g > 0 && s.l.Recipe(s.t.Pieces[st.Piece].Stems[n]) == nil {
			all = false
		}
	}
	return all || same
}

// stemsNow gives each stem of the state its gain, and starts those that
// are missing.
func (s *Stage) stemsNow() {
	mu := &s.music
	if mu.state == nil {
		return
	}
	p := s.t.Pieces[mu.piece]
	in := mu.state.FadeInMS / 1000
	try := s.clock >= mu.look
	if try {
		mu.look = s.clock + again
	}
	for n, recipe := range p.Stems {
		gain, st := mu.state.Stems[n], mu.stems[n]
		switch {
		case gain <= 0:
			if st != nil {
				s.m.Stop(st.h, mu.state.FadeOutMS/1000)
				delete(mu.stems, n)
			}
		case st != nil && s.m.Playing(st.h):
			if st.gain != gain {
				s.m.Gain(st.h, gain, in)
				st.gain = gain
			}
		case st != nil && p.Once:
			// It has been played.
		case try:
			delete(mu.stems, n)
			sound := s.l.Recipe(recipe)
			if sound == nil {
				continue
			}
			h := s.m.Play(audio.Play{Sound: sound, Event: s.stemEvent(recipe, !p.Once), At: mu.base, Gain: gain, FadeIn: in})
			if h != 0 {
				mu.stems[n] = &stem{h, gain}
			}
		}
	}
}

func (s *Stage) stemEvent(recipe string, loop bool) *audio.Event {
	return audio.NewEvent("stem "+recipe, audio.Music, 1, nil, loop)
}

// prefetch asks for the music of a fight in this place now and then, so
// that it is there when one starts.
func (s *Stage) prefetch() {
	mu := &s.music
	if s.clock < mu.ready || s.placeName == "" {
		return
	}
	mu.ready = s.clock + keepReady
	if st, _ := s.t.StateFor("fight", s.placeName, s.at.Hour); st != nil && st != mu.state {
		s.made(st, false)
	}
}
