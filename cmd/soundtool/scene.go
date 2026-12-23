package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/sound"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/soundstage"
	"github.com/TysonLabs/emberkeep/internal/synth"
)

// A scene is a small play for the ears (docs/soundtool.md, "Scenes"): where
// the listener goes, what is near, and what happens when. It is played
// through the game's own stage, library and mixer, into a file, so it is as
// loud, as wide and as full of echo as the game.
type script struct {
	Title   string  `json:"title"`
	About   string  `json:"about"`
	Seconds float64 `json:"seconds"`
	Seed    uint64  `json:"seed"`
	// Path is where the ears go, in a straight line from one point to the
	// next; Yaw is the way they look, in degrees.
	Path []pathPoint `json:"path"`
	// Changes say what the place, the hour and the mood become. The first
	// is at 0.
	Changes []change     `json:"changes"`
	Loops   []sceneLoop  `json:"loops"`
	Cues    []sceneCue   `json:"cues"`
	Repeats []sceneBeats `json:"repeats"`
}

type pathPoint struct {
	At  float64    `json:"at"`
	Pos [3]float64 `json:"pos"`
	Yaw float64    `json:"yaw"`
}

type change struct {
	At     float64  `json:"at"`
	Zones  []string `json:"zones"`
	Hour   *float64 `json:"hour"`
	Mood   string   `json:"mood"`
	Muffle *float64 `json:"muffle"` // walls round the ears, 0 to 1
}

// where is a place in the world, or one that goes along with the ears.
type where struct {
	Pos *[3]float64 `json:"pos"`
	Off [3]float64  `json:"off"` // from the ears, when there is no pos
}

func (w where) from(ears [3]float64) [3]float64 {
	if w.Pos != nil {
		return *w.Pos
	}
	return [3]float64{ears[0] + w.Off[0], ears[1] + w.Off[1], ears[2] + w.Off[2]}
}

type sceneLoop struct {
	Event string  `json:"event"`
	From  float64 `json:"from"`
	To    float64 `json:"to"` // 0 is the end
	Gain  float64 `json:"gain"`
	where
}

type sceneCue struct {
	At    float64 `json:"at"`
	Event string  `json:"event"`
	Gain  float64 `json:"gain"`
	// Who says Line, in place of an event.
	Who  string `json:"who"`
	Line string `json:"line"`
	where
}

// sceneBeats is one event again and again: feet.
type sceneBeats struct {
	Event string  `json:"event"`
	From  float64 `json:"from"`
	To    float64 `json:"to"`
	Every float64 `json:"every"`
	Gain  float64 `json:"gain"`
	where
}

// sceneMaster is how loud a scene is: as the game before anyone moves a
// slider (Overall at 80 of 100, cmd/emberkeep/settings_sound.go).
const sceneMaster = 0.8 * 0.8

// sceneFrame is the length of a frame of a scene, in samples: 60 a second.
const sceneFrame = synth.Rate / 60

func readScene(file string) (*script, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var s script
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return &s, nil
}

// check says what is wrong in a scene, or nil.
func (s *script) check(t *audio.Tables) error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	event := func(what, name string, loop bool) {
		if e := t.Events[name]; e == nil {
			bad("%s: no event is called %q", what, name)
		} else if e.Loop != loop {
			bad("%s: %s is not of this kind: loops go in loops, the rest in cues and repeats", what, name)
		}
	}
	if !(s.Seconds > 0 && s.Seconds <= 600) {
		bad("seconds: %v is not from 0 to 600", s.Seconds)
	}
	if len(s.Path) == 0 || len(s.Changes) == 0 || s.Changes[0].At != 0 {
		bad("a scene needs a path, and changes that begin at 0")
	}
	for i := 1; i < len(s.Path); i++ {
		if s.Path[i].At < s.Path[i-1].At {
			bad("path %d is before the one it follows", i)
		}
	}
	for i, c := range s.Changes {
		if i > 0 && c.At < s.Changes[i-1].At {
			bad("change %d is before the one it follows", i)
		}
		for _, z := range c.Zones {
			if !contains(audio.Zones, z) {
				bad("change %d: no zone is called %q", i, z)
			}
		}
		if c.Mood != "" && !contains(audio.Moods, c.Mood) {
			bad("change %d: no mood is called %q", i, c.Mood)
		}
	}
	for i, l := range s.Loops {
		event(fmt.Sprintf("loop %d", i), l.Event, true)
	}
	for i, c := range s.Cues {
		if c.Line == "" {
			event(fmt.Sprintf("cue %d", i), c.Event, false)
		}
	}
	for i, r := range s.Repeats {
		event(fmt.Sprintf("repeat %d", i), r.Event, false)
		if !(r.Every >= 0.05) {
			bad("repeat %d: every %v s", i, r.Every)
		}
	}
	return errors.Join(errs...)
}

func contains(all []string, s string) bool {
	for _, a := range all {
		if a == s {
			return true
		}
	}
	return false
}

func (s *script) ears(at float64) ([3]float64, float64) {
	p := s.Path
	for i := 1; i < len(p); i++ {
		if at >= p[i].At {
			continue
		}
		a, b := p[i-1], p[i]
		k := max(0, at-a.At) / max(b.At-a.At, 1e-9)
		var pos [3]float64
		for j := range pos {
			pos[j] = a.Pos[j] + (b.Pos[j]-a.Pos[j])*k
		}
		return pos, (a.Yaw + (b.Yaw-a.Yaw)*k) * math.Pi / 180
	}
	last := p[len(p)-1]
	return last.Pos, last.Yaw * math.Pi / 180
}

// render plays the scene. The first times through only find out which
// sounds it needs: in the game a sound that is not ready is left out, and
// in a file it must not be.
func (s *script) render(b *book) (*synth.Sound, error) {
	if err := s.check(b.tables); err != nil {
		return nil, err
	}
	lib := audio.OpenLibrary(b.tables, b.maker, sound.Speech(data.Audio), audio.Options{Memory: 3 << 30})
	defer lib.Close()
	for range 2 {
		s.play(b.tables, lib)
		lib.Wait()
	}
	return s.play(b.tables, lib), nil
}

func (s *script) play(t *audio.Tables, lib audio.Library) *synth.Sound {
	m := audio.NewMixer()
	m.SetMaster(sceneMaster)
	st := soundstage.New(m, lib, t, s.Seed)
	const dt = float64(sceneFrame) / synth.Rate
	frames := int(s.Seconds / dt)
	out := &synth.Sound{L: make([]float32, 0, frames*sceneFrame), R: make([]float32, 0, frames*sceneFrame)}
	buf := make([]float32, 2*sceneFrame)
	var sc soundstage.Scene
	muffle := 0.0
	sc.Muffle = func(_, _ [3]float64) float64 { return muffle }
	next := 0
	for f := range frames {
		at := float64(f) * dt
		due := func(when float64) bool { return when >= at && when < at+dt }
		sc.Ears, sc.Yaw = s.ears(at)
		for ; next < len(s.Changes) && s.Changes[next].At <= at; next++ {
			c := s.Changes[next]
			if c.Zones != nil {
				sc.Zones = c.Zones
			}
			if c.Hour != nil {
				sc.Hour = *c.Hour
			}
			if c.Mood != "" {
				sc.Mood = c.Mood
			}
			if c.Muffle != nil {
				muffle = *c.Muffle
			}
		}
		for i, l := range s.Loops {
			if at >= l.From && (l.To == 0 || at < l.To) {
				st.Loop(fmt.Sprint("loop ", i), l.Event, l.from(sc.Ears), or1(l.Gain))
			}
		}
		st.Frame(dt, sc) // the ears first, then what they hear
		for _, c := range s.Cues {
			if !due(c.At) {
				continue
			}
			if c.Line != "" {
				st.Say(c.Who, c.Line, c.from(sc.Ears))
				continue
			}
			st.Cue(audio.Cue{Event: c.Event, Pos: c.from(sc.Ears), Gain: c.Gain})
		}
		for _, r := range s.Repeats {
			if at+dt <= r.From || r.To > 0 && at >= r.To {
				continue
			}
			if n := math.Ceil((at - r.From) / r.Every); due(r.From + max(n, 0)*r.Every) {
				st.Cue(audio.Cue{Event: r.Event, Pos: r.from(sc.Ears), Gain: r.Gain})
			}
		}
		m.Mix(buf)
		for i := 0; i < len(buf); i += 2 {
			out.L, out.R = append(out.L, buf[i]), append(out.R, buf[i+1])
		}
	}
	fadeOut(out, synth.Rate*3/2)
	return out
}

func or1(g float64) float64 {
	if g == 0 {
		return 1
	}
	return g
}

// fadeOut ends a scene softly: its place does not end with it.
func fadeOut(s *synth.Sound, n int) {
	n = min(n, len(s.L))
	for i := range n {
		g := float32(i) / float32(n)
		at := len(s.L) - 1 - i
		s.L[at] *= g
		s.R[at] *= g
	}
}

// sceneItem is a scene among the sounds of a page or a sheet.
func (b *book) sceneItem(file string) (item, error) {
	s, err := readScene(file)
	if err != nil {
		return item{}, err
	}
	if s.Title == "" {
		s.Title = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}
	return item{name: s.Title, about: s.About, load: func() (*synth.Sound, error) {
		out, err := s.render(b)
		if err != nil {
			err = fmt.Errorf("%s: %w", file, err)
		}
		return out, err
	}}, nil
}

// scenes writes each scene file as a .wav with the scene file's name.
func scenes(b *book, files []string, dir string, w io.Writer) error {
	if len(files) == 0 {
		return errors.New("scene needs the names of scene files")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		it, err := b.sceneItem(f)
		if err != nil {
			return err
		}
		s, err := it.load()
		if err != nil {
			return err
		}
		to := filepath.Join(dir, strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))+".wav")
		if err := os.WriteFile(to, wav(s), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(w, "%s: %.0f s\n", to, s.Seconds())
	}
	return nil
}
