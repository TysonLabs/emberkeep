package synth

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/soundname"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The limits of a recipe.
const (
	FileVersion = 1
	MaxSeconds  = 120  // a sound's length
	MaxLayers   = 64   // in one recipe
	MaxNotes    = 1000 // in one layer
	MaxDepth    = 4    // recipes inside recipes
	maxMS       = MaxSeconds * 1000
)

// Recipe is how one sound is made: layers laid over each other, then the
// steps on the whole in this order: Drive, Room, cut to LengthMS, Loop,
// Peak and FadeOutMS.
type Recipe struct {
	About  string  `json:"about"` // what it is, for the people who listen
	Seed   int64   `json:"seed"`
	Layers []Layer `json:"layers"`
	// BPM is the beat that the layers' notes are counted in.
	BPM float64 `json:"bpm,omitempty"`
	// Drive warms the sound: it bends loud peaks (tanh). 0 is none.
	Drive float64 `json:"drive,omitempty"`
	Room  *Room   `json:"room,omitempty"`
	// LengthMS cuts the sound. Left out, it lasts until its last layer and
	// its room have rung out. A loop needs it.
	LengthMS float64 `json:"length_ms,omitempty"`
	Loop     *Loop   `json:"loop,omitempty"`
	// Peak is the loudest sample of the finished sound. How loud it plays
	// in the game is its event's gain.
	Peak float64 `json:"peak"`
	// FadeOutMS fades the end, so a cut sound does not click. 0 means 30.
	// A loop has none.
	FadeOutMS float64 `json:"fade_out_ms,omitempty"`
	// Vary is how much the variations after the first differ as a whole.
	// Their random numbers differ in any case.
	Vary *Vary `json:"vary,omitempty"`
}

// Room puts a sound in a space.
type Room struct {
	Seconds float64 `json:"seconds"` // how long it rings (to -60 dB)
	Size    float64 `json:"size"`    // 0.5 a cupboard, 1 a room, 1.8 a cavern
	Damp    float64 `json:"damp"`    // 0 bright stone, 0.9 soft cloth
	Wet     float64 `json:"wet"`     // how much of it is heard
}

// Loop says how the end joins the start: one of the two.
type Loop struct {
	// CrossMS folds the last part over the first: wind, fire. The loop is
	// this much shorter than LengthMS.
	CrossMS float64 `json:"cross_ms,omitempty"`
	// Ring lays what rings on past LengthMS over the start: music. The
	// loop lasts exactly LengthMS.
	Ring bool `json:"ring,omitempty"`
}

// Vary is how far a variation may go, each way, from what is written.
// Variation 0 is always as written.
type Vary struct {
	Semitones float64 `json:"semitones,omitempty"`
	Gain      float64 `json:"gain,omitempty"`  // a share
	AtMS      float64 `json:"at_ms,omitempty"` // a layer's only
}

// Layer is one part of a sound: exactly one of the seven makers (Noise to
// Recipe), then Peak, Drive, Filters, Envelope, Gain and Pan, in that
// order. For Grains the envelope is each grain's loudness by when it
// starts, not the sound's.
type Layer struct {
	Noise  *Noise  `json:"noise,omitempty"`
	Tone   *Tone   `json:"tone,omitempty"`
	Struck *Struck `json:"struck,omitempty"`
	String *String `json:"string,omitempty"`
	Grains *Grains `json:"grains,omitempty"`
	Voice  *Voice  `json:"voice,omitempty"`
	Recipe *Use    `json:"recipe,omitempty"`

	AtMS     float64   `json:"at_ms,omitempty"`     // when it starts
	LengthMS float64   `json:"length_ms,omitempty"` // of the layer, or of each note that has no beats
	Peak     float64   `json:"peak,omitempty"`      // made this loud first; 0 leaves it
	Drive    float64   `json:"drive,omitempty"`
	Filters  []Filter  `json:"filters,omitempty"` // one after the other
	Envelope *Envelope `json:"envelope,omitempty"`
	Gain     float64   `json:"gain"`
	Pan      float64   `json:"pan,omitempty"` // -1 left, 1 right
	Vary     *Vary     `json:"vary,omitempty"`

	// Notes play the layer once for each note, [note, beat, beats]: the
	// MIDI note, the beat it starts at from 0, and how many beats it
	// lasts. They set the pitch of a tone, struck material, string or
	// voice; a recipe is played faster or slower, 60 as written. Beats of
	// 0 leave the length to length_ms.
	Notes [][3]float64 `json:"notes,omitempty"`
}

// Noise is a rush of air, water or fire.
type Noise struct {
	Colour string `json:"colour"` // white or pink
}

// Tone is a pitch with its overtones.
type Tone struct {
	// Hz is the pitch. With notes it multiplies the note's pitch, and 1
	// leaves it.
	Hz Curve `json:"hz"`
	// Harmonics is the loudness of the pitch, of twice it, three times...
	Harmonics []float64 `json:"harmonics"`
}

// Struck is a thing that is hit and rings: stone, wood, a bell.
type Struck struct {
	Material string `json:"material,omitempty"` // one of Materials, or Modes
	// Modes are the thing's own partials: [ratio to Hz, loudness, seconds
	// it rings].
	Modes [][3]float64 `json:"modes,omitempty"`
	// Hz is the pitch of ratio 1. Left out it is the material's own, or
	// the note's.
	Hz   float64 `json:"hz,omitempty"`
	Ring float64 `json:"ring,omitempty"` // times as long; 0 means 1
	// Twin adds the thing again at this ratio of its pitch, a little off
	// 1, so that it beats as real bells do. 0 is none.
	Twin float64 `json:"twin,omitempty"`
}

// String is a plucked string: a harp, a bow's string.
type String struct {
	Hz     float64 `json:"hz,omitempty"` // or the notes'
	Bright float64 `json:"bright"`       // 0 dull to 1 sharp
	RingMS float64 `json:"ring_ms"`      // to -60 dB
}

// Grains is a scatter of tiny sounds: gravel, leaves, sparks, drips.
type Grains struct {
	Of        string  `json:"of"` // noise, or bubbles
	PerSecond float64 `json:"per_second"`
	LowHz     float64 `json:"low_hz"` // each grain's pitch is between these
	HighHz    float64 `json:"high_hz"`
	GrainMS   float64 `json:"grain_ms"` // how fast one dies away
}

// Voice is a creature's voice: made-up sounds, never words. People speak
// by docs/speech.md.
type Voice struct {
	Say       string  `json:"say"` // small letters and spaces: "yip yoi"
	Hz        float64 `json:"hz,omitempty"`
	Semitones float64 `json:"semitones"` // how far it goes up and down
	Rate      float64 `json:"rate"`      // 1 is a calm talker
	Tract     float64 `json:"tract"`     // 0.6 a giant's throat, 1.6 a tiny one
	Breath    float64 `json:"breath"`    // 0 to 1
	Rough     float64 `json:"rough"`
	Wobble    float64 `json:"wobble"`
}

// Use is another recipe as a layer, in that recipe's variation of the same
// number. A loop cannot be used so.
type Use struct {
	Name  string  `json:"name"`
	Speed float64 `json:"speed,omitempty"` // times as fast and high; 0 means 1
}

// Filter lets part of a sound through.
type Filter struct {
	Pass string  `json:"pass"` // low, band or high
	Hz   Curve   `json:"hz"`
	Q    float64 `json:"q"` // how narrow: 0.7 is plain
}

// Material is the partials of a kind of thing, as Struck's Modes are.
type Material struct {
	Hz    float64 // its own pitch
	Modes [][3]float64
}

// Materials are the struck things by name. bell and chime are for notes.
var Materials = map[string]Material{
	"stone": {620, [][3]float64{{1, 1, .03}, {1.903, .7, .022}, {3.113, .5, .016}, {4.629, .4, .011}, {6.613, .25, .008}}},
	"wood":  {210, [][3]float64{{1, 1, .06}, {1.881, .8, .045}, {3.619, .45, .028}, {6.286, .22, .018}, {10.714, .1, .01}}},
	"metal": {523, [][3]float64{{1, .8, .9}, {2.155, 1, .75}, {3.577, .7, .55}, {5.247, .55, .4}, {7.478, .35, .28}, {10, .2, .18}}},
	"bell":  {440, [][3]float64{{.5, .7, 3.2}, {1, 1, 2.6}, {1.19, .55, 1.9}, {1.5, .35, 1.4}, {2, .8, 1.5}, {2.52, .3, .8}, {3.01, .3, .7}, {4.1, .2, .4}, {5.4, .12, .25}}},
	"chime": {880, [][3]float64{{1, 1, .5}, {1.003, .6, .5}, {2.005, .4, .3}, {2.98, .22, .2}, {5.1, .1, .08}}},
}

// NoteHz is a MIDI note's pitch: 69 is 440 Hz.
func NoteHz(note float64) float64 { return 440 * math.Pow(2, (note-69)/12) }

// Bank is every recipe by its name.
type Bank map[string]*Recipe

type recipeFile struct {
	Version int                `json:"$schema_version"`
	Recipes map[string]*Recipe `json:"recipes"`
}

// ReadRecipes reads one family's file. name is the file's name: its last
// part is the family, and every recipe in it is called family.thing. That
// a recipe used as a layer exists is checked by Bank.Check.
func ReadRecipes(name string, b []byte) (Bank, error) {
	var f recipeFile
	if _, err := strictjson.Version(b, FileVersion); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	family := strings.TrimSuffix(path.Base(name), ".json")
	for _, n := range sortedNames(f.Recipes) {
		err := soundname.In(family, n)
		if err == nil {
			err = f.Recipes[n].check()
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", name, n, err)
		}
	}
	return f.Recipes, nil
}

// LoadBank reads every recipe file of a folder and checks them together.
// A file with a mistake is left out; each mistake is in errs and starts
// with its file's path.
func LoadBank(fsys fs.FS, dir string) (Bank, []error) {
	files, err := fs.Glob(fsys, path.Join(dir, "*.json"))
	if err != nil {
		return nil, []error{err}
	}
	bank, from := Bank{}, map[string]string{}
	var errs []error
	for _, file := range files {
		b, err := fs.ReadFile(fsys, file)
		var rs Bank
		if err == nil {
			rs, err = ReadRecipes(file, b)
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for n, r := range rs {
			bank[n], from[n] = r, file
		}
	}
	for _, n := range sortedNames(bank) {
		if err := bank.Check(n); err != nil {
			errs = append(errs, fmt.Errorf("%s: %s: %w", from[n], n, err))
		}
	}
	return bank, errs
}

// Check says why a recipe of the bank cannot be made, or nil: a recipe it
// uses is not there, is a loop, or is used too deep (or by itself).
func (b Bank) Check(name string) error { return b.walk(name, 0) }

func (b Bank) walk(name string, depth int) error {
	r := b[name]
	if r == nil {
		return fmt.Errorf("there is no recipe %q", name)
	}
	if depth > 0 && r.Loop != nil {
		return fmt.Errorf("%s is a loop: it cannot be a layer", name)
	}
	if depth > MaxDepth {
		return fmt.Errorf("recipes inside recipes, more than %d deep: does one use itself?", MaxDepth)
	}
	for i := range r.Layers {
		if u := r.Layers[i].Recipe; u != nil {
			if err := b.walk(u.Name, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

func sortedNames[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// within says a named value is out of its range.
func within(name string, v, lo, hi float64) error {
	if !(v >= lo && v <= hi) {
		return fmt.Errorf("%s is %v: it is from %v to %v", name, v, lo, hi)
	}
	return nil
}

func (r *Recipe) check() error {
	if r == nil {
		return errors.New("it is null")
	}
	if strings.TrimSpace(r.About) == "" {
		return errors.New("about is empty: say what the sound is")
	}
	if n := len(r.Layers); n < 1 || n > MaxLayers {
		return fmt.Errorf("%d layers: it has 1 to %d", n, MaxLayers)
	}
	if err := errors.Join(
		within("drive", r.Drive, 0, 10),
		within("length_ms", r.LengthMS, 0, maxMS),
		within("peak", r.Peak, 0.01, 0.89), // -1 dB at most
		within("fade_out_ms", r.FadeOutMS, 0, maxMS),
		r.Room.Check(), r.Vary.check(false)); err != nil {
		return err
	}
	if l := r.Loop; l != nil {
		switch {
		case r.LengthMS == 0:
			return errors.New("a loop needs length_ms")
		case (l.CrossMS != 0) == l.Ring:
			return errors.New("loop: one of cross_ms and ring")
		case l.CrossMS < 0 || l.CrossMS > r.LengthMS/2:
			return errors.New("loop: cross_ms is at most half of length_ms")
		case r.FadeOutMS != 0:
			return errors.New("a loop has no fade_out_ms")
		}
	}
	notes := false
	for i := range r.Layers {
		if err := r.Layers[i].check(r.BPM); err != nil {
			return fmt.Errorf("layer %d: %w", i+1, err)
		}
		notes = notes || r.Layers[i].Notes != nil
	}
	if notes {
		return within("bpm", r.BPM, 20, 300)
	}
	if r.BPM != 0 {
		return errors.New("bpm is for a recipe with notes")
	}
	return nil
}

// Check says what is wrong with a room, or nil; no room is fine.
func (r *Room) Check() error {
	if r == nil {
		return nil
	}
	if err := errors.Join(within("seconds", r.Seconds, 0.05, 10), within("size", r.Size, 0.2, 3),
		within("damp", r.Damp, 0, 0.99), within("wet", r.Wet, 0, 1)); err != nil {
		return fmt.Errorf("room: %w", err)
	}
	return nil
}

func (v *Vary) check(layer bool) error {
	if v == nil {
		return nil
	}
	if !layer && v.AtMS != 0 {
		return errors.New("vary: at_ms is a layer's only")
	}
	if err := errors.Join(within("semitones", v.Semitones, 0, 12), within("gain", v.Gain, 0, 1), within("at_ms", v.AtMS, 0, 1000)); err != nil {
		return fmt.Errorf("vary: %w", err)
	}
	return nil
}

func (l *Layer) check(bpm float64) error {
	if err := errors.Join(within("at_ms", l.AtMS, 0, maxMS), within("length_ms", l.LengthMS, 0, maxMS),
		within("peak", l.Peak, 0, 1), within("drive", l.Drive, 0, 10), within("gain", l.Gain, 0, 4),
		within("pan", l.Pan, -1, 1), l.Vary.check(true)); err != nil {
		return err
	}
	if err := l.checkNotes(bpm); err != nil {
		return err
	}
	if len(l.Filters) > 4 {
		return fmt.Errorf("%d filters; the most is 4", len(l.Filters))
	}
	for i := range l.Filters {
		f := &l.Filters[i]
		if f.Pass != "low" && f.Pass != "band" && f.Pass != "high" {
			return fmt.Errorf("filter %d: pass %q: low, band or high", i+1, f.Pass)
		}
		if err := errors.Join(within("q", f.Q, 0.3, 30), f.Hz.check(10, 21000)); err != nil {
			return fmt.Errorf("filter %d: %w", i+1, err)
		}
	}
	if l.Envelope != nil {
		if err := l.Envelope.check(); err != nil {
			return fmt.Errorf("envelope: %w", err)
		}
	}
	return l.checkMaker()
}

func (l *Layer) checkNotes(bpm float64) error {
	if l.Notes == nil {
		return nil
	}
	if len(l.Notes) == 0 || len(l.Notes) > MaxNotes {
		return fmt.Errorf("%d notes: a layer with notes has 1 to %d", len(l.Notes), MaxNotes)
	}
	if l.Noise != nil || l.Grains != nil {
		return errors.New("noise and grains have no pitch, so no notes")
	}
	if !(bpm > 0) {
		return errors.New("notes need the recipe's bpm")
	}
	for i, n := range l.Notes {
		if !(n[0] >= 12 && n[0] <= 120 && n[1] >= 0 && n[2] >= 0) || (n[1]+n[2])*60000/bpm > maxMS {
			return fmt.Errorf("note %d: [note from 12 to 120, beat, beats]", i+1)
		}
		if n[2] == 0 && l.LengthMS == 0 && !l.ownLength() {
			return fmt.Errorf("note %d: its beats are 0, so the layer needs length_ms", i+1)
		}
	}
	return nil
}

// ownLength says the layer's maker knows how long it lasts: struck things
// and strings until they have rung out, a voice its letters, a recipe its
// own length. The others need length_ms or a note's beats.
func (l *Layer) ownLength() bool {
	return l.Struck != nil || l.String != nil || l.Voice != nil || l.Recipe != nil
}

func (l *Layer) checkMaker() error {
	var kinds []string
	var err error
	add := func(kind string, es ...error) {
		kinds = append(kinds, kind)
		if e := errors.Join(es...); e != nil {
			err = fmt.Errorf("%s: %w", kind, e)
		}
	}
	// A pitch is written in the maker or comes from the notes, not both.
	pitch := func(hz float64, needed bool) error {
		switch {
		case hz != 0 && l.Notes != nil:
			return errors.New("the notes give the pitch: leave out hz")
		case hz == 0 && l.Notes == nil && needed:
			return errors.New("no hz, and no notes")
		case hz != 0:
			return within("hz", hz, 10, 20000)
		}
		return nil
	}
	if n := l.Noise; n != nil {
		var e error
		if n.Colour != "white" && n.Colour != "pink" {
			e = fmt.Errorf("colour %q: white or pink", n.Colour)
		}
		add("noise", e)
	}
	if t := l.Tone; t != nil {
		lo, hi := 10.0, 20000.0
		if l.Notes != nil {
			lo, hi = 0.1, 10
		}
		var e error
		if len(t.Harmonics) == 0 || len(t.Harmonics) > 32 || slices.ContainsFunc(t.Harmonics, func(v float64) bool { return !(v >= 0 && v <= 1) }) {
			e = errors.New("harmonics are 1 to 32 numbers from 0 to 1")
		}
		if h := t.Hz.check(lo, hi); h != nil {
			e = errors.Join(e, fmt.Errorf("hz: %w", h))
		}
		add("tone", e)
	}
	if s := l.Struck; s != nil {
		_, known := Materials[s.Material]
		var e error
		switch {
		case (s.Material != "") == (s.Modes != nil):
			e = errors.New("one of material and modes")
		case s.Material != "" && !known:
			e = fmt.Errorf("material %q: one of %s", s.Material, strings.Join(sortedNames(Materials), ", "))
		case s.Modes != nil && (len(s.Modes) == 0 || len(s.Modes) > 24):
			e = errors.New("modes are 1 to 24")
		}
		for i, m := range s.Modes {
			if !(m[0] > 0 && m[0] <= 40 && m[1] >= 0 && m[1] <= 1 && m[2] > 0 && m[2] <= 20) {
				e = fmt.Errorf("mode %d: [ratio above 0 to 40, loudness 0 to 1, seconds above 0 to 20]", i+1)
			}
		}
		if s.Twin != 0 {
			e = errors.Join(e, within("twin", s.Twin, 0.9, 1.1))
		}
		add("struck", e, within("ring", s.Ring, 0, 20), pitch(s.Hz, s.Modes != nil))
	}
	if s := l.String; s != nil {
		add("string", pitch(s.Hz, true), within("bright", s.Bright, 0.01, 1), within("ring_ms", s.RingMS, 10, 20000))
	}
	if g := l.Grains; g != nil {
		var e error
		if g.Of != "noise" && g.Of != "bubbles" {
			e = fmt.Errorf("of %q: noise or bubbles", g.Of)
		}
		if g.LowHz > g.HighHz {
			e = errors.Join(e, errors.New("low_hz is above high_hz"))
		}
		add("grains", e, within("per_second", g.PerSecond, 0.05, 1000), within("low_hz", g.LowHz, 20, 20000),
			within("high_hz", g.HighHz, 20, 20000), within("grain_ms", g.GrainMS, 0.5, 500))
	}
	if v := l.Voice; v != nil {
		var e error
		if v.Say == "" || len(v.Say) > 60 || strings.Trim(v.Say, "abcdefghijklmnopqrstuvwxyz ") != "" || strings.TrimSpace(v.Say) == "" {
			e = errors.New("say is up to 60 small letters and spaces")
		}
		add("voice", e, pitch(v.Hz, true), within("semitones", v.Semitones, 0, 24), within("rate", v.Rate, 0.1, 4), within("tract", v.Tract, 0.4, 2),
			within("breath", v.Breath, 0, 1), within("rough", v.Rough, 0, 10), within("wobble", v.Wobble, 0, 10))
	}
	if u := l.Recipe; u != nil {
		var e error
		if u.Speed != 0 {
			e = within("speed", u.Speed, 0.1, 4)
		}
		add("recipe", soundname.Check(u.Name), e)
	}
	switch {
	case len(kinds) != 1:
		return fmt.Errorf("a layer has exactly one of noise, tone, struck, string, grains, voice and recipe, not %d", len(kinds))
	case err != nil:
		return err
	case l.LengthMS == 0 && !l.ownLength() && l.Notes == nil:
		return fmt.Errorf("%s needs length_ms", kinds[0])
	}
	return nil
}
