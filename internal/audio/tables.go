package audio

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/soundname"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/synth"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Dir is the folder of the sound files in the data folder. Each of its
// folders holds one file per family, and every name in a file starts with
// the family: hits.stone is in hits.json. So two workers never share a
// file, and two files never hold the same name.
const (
	Dir         = "audio"
	RecipesDir  = "recipes"
	EventsDir   = "events"
	PlacesDir   = "places"
	MusicDir    = "music"
	VoicesDir   = "voices"
	FileVersion = 1
)

// Dirs are the folders in Dir.
var Dirs = []string{RecipesDir, EventsDir, PlacesDir, MusicDir, VoicesDir}

// Tables is everything the sound files say.
type Tables struct {
	Recipes synth.Bank
	Events  map[string]*Event
	Places  map[string]*Place
	Pieces  map[string]*Piece
	States  map[string]*State
	Voices  map[string]*Voice // by name, as voices.pip
}

// Event is a sound the game asks for by name.
type Event struct {
	Recipe string `json:"recipe"`
	Group  string `json:"group"` // effects, menus, voices or places
	// Variations is how many differ: 1 to 16. At least 4 for what is
	// heard again and again: steps, hits, swings.
	Variations int     `json:"variations"`
	Gain       float64 `json:"gain"`
	// Distance is how far it carries. Left out, it has no place and is
	// heard the same everywhere.
	Distance *Distance `json:"distance,omitempty"`
	// Loop says it plays until it is stopped, or its clip or effect ends.
	// Its recipe is then a loop.
	Loop bool `json:"loop,omitempty"`
	// Most is how many may play at once; the oldest gives way. 0 means 8.
	Most int `json:"most,omitempty"`
	// GapMS is the least time between two starts: many blocks broken in
	// one moment are one sound.
	GapMS float64 `json:"gap_ms,omitempty"`
	// Priority says who gives way when the mixer is full: 0 birds, 50
	// most things, 100 what a player must hear, such as a wind-up. The
	// lowest goes first.
	Priority int `json:"priority"`
	// Duck is how far music and places step back while it plays: 0 not
	// at all, 1 to silence.
	Duck float64 `json:"duck,omitempty"`

	name  string
	group Group
}

// Name is the event's name.
func (e *Event) Name() string { return e.name }

// InGroup is the event's group.
func (e *Event) InGroup() Group { return e.group }

// NewEvent makes an event that is in no file: the director's own, for a
// bed, a stem of music or a spoken line.
func NewEvent(name string, g Group, gain float64, d *Distance, loop bool) *Event {
	return &Event{Group: GroupNames[g], Variations: 1, Gain: gain, Distance: d, Loop: loop, Priority: 100, name: name, group: g}
}

// Distance is how far a sound carries, in blocks: all of it is heard up to
// Near, and nothing from Far on.
type Distance struct {
	Near float64 `json:"near"`
	Far  float64 `json:"far"`
}

func (d *Distance) check() error {
	if d != nil && !(d.Near >= 0.5 && d.Far > d.Near && d.Far <= 400) {
		return errors.New("distance: near is 0.5 blocks or more, and far beyond it, to 400")
	}
	return nil
}

// Hours is a part of the game's day (internal/daytime), from 0 to 24. From
// after To goes over midnight: 21 to 5.
type Hours struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
}

// HourFade is how long, in game hours, one part of the day takes to give
// way to the next: half before the hour and half after.
const HourFade = 0.5

// Share is how much of a thing with these hours is heard at an hour, 0 to
// 1. No hours is the whole day. Where one ends as another starts, the two
// shares add to 1.
func (h *Hours) Share(hour float64) float64 {
	if h == nil {
		return 1
	}
	// How far inside the edges, round the clock.
	long := wrap(h.To - h.From)
	in := wrap(hour - h.From + HourFade/2)
	up := min(1, in/HourFade)
	down := min(1, max(0, (long+HourFade-in)/HourFade))
	return min(up, down)
}

func wrap(h float64) float64 {
	for h < 0 {
		h += 24
	}
	for h >= 24 {
		h -= 24
	}
	return h
}

func (h *Hours) check() error {
	if h != nil {
		if d := wrap(h.To - h.From); !(h.From >= 0 && h.From < 24 && h.To >= 0 && h.To <= 24 && d >= HourFade && d <= 24-HourFade) {
			return fmt.Errorf("hours from %v to %v: each is from 0 to 24, and they are at least %v apart", h.From, h.To, HourFade)
		}
	}
	return nil
}

// Zones are the kinds of ground the director knows. It gives the zones the
// listener is in, the smallest first (hall, keep, land), and the first
// that a place has is where they are. New ones go at the end.
var Zones = []string{
	"land", "shore", "cavern", "hearth", "friend", // the land, and a friend's plot
	"grounds", "workshop",
	"keep", "garden_ward", "barracks_ward", "library_ward", "forge_ward", "middle_ward", "spire_court", "great_hall", "chapel", "great_cavern",
	"root_cellar", "glasshouse", "old_tree_hollow", "elementals_garden",
	"mossy_meadowlands", "goblin_crags", "bubbling_bog", "whispering_amberwood", "dragons_mountain_keep",
}

// Place is what somewhere sounds like.
type Place struct {
	Zones []string    `json:"zones"`          // where it is; no two places share one
	Room  *synth.Room `json:"room,omitempty"` // how it echoes; none is open air
	Beds  []Bed       `json:"beds"`           // what is always heard there
	Calls []Call      `json:"calls,omitempty"`
	// Sources are things in the world near which a sound is heard: a
	// fire, falling water. They sound in every zone.
	Sources []Source `json:"sources,omitempty"`
}

// Bed is a loop that lies under a place.
type Bed struct {
	Recipe string  `json:"recipe"`
	Gain   float64 `json:"gain"`
	Hours  *Hours  `json:"hours,omitempty"`
}

// Call is a sound now and then, somewhere near: a bird, a drip.
type Call struct {
	Event string `json:"event"`
	// EveryS is the least and the most seconds between two.
	EveryS [2]float64 `json:"every_s"`
	// Away is how far off, in blocks, at least and at most.
	Away  [2]float64 `json:"away"`
	Hours *Hours     `json:"hours,omitempty"`
}

// Source is a sound that a kind of block or fine piece makes.
type Source struct {
	Event  string   `json:"event"`            // a loop with a distance
	Blocks []string `json:"blocks,omitempty"` // by their names (BlocksNamed): embers
	Pieces []string `json:"pieces,omitempty"` // files of data/pieces
}

// BlocksNamed gives the built-in blocks a source means by a name, or nil:
// a block's own name, where water is still water only, and two more,
// "running water" and "falling water".
func BlocksNamed(name string) []world.BlockID {
	switch name {
	case "water":
		return []world.BlockID{world.Water}
	case "falling water":
		return []world.BlockID{world.Falling}
	case "running water":
		return []world.BlockID{world.Flow1, world.Flow2, world.Flow3, world.Flow4, world.Flow5, world.Flow6, world.Flow7}
	}
	var out []world.BlockID
	for id := world.Air + 1; id < world.CustomBase && id.Known(); id++ {
		if id.String() == name {
			out = append(out, id)
		}
	}
	return out
}

// Moods are what the director says is going on, the calmest first. New
// ones go at the end.
var Moods = []string{"menu", "calm", "fight", "boss", "won", "feast", "lullaby"}

// Piece is a piece of music: stems of one length that play together from
// the same sample, so that a layer can come in at any moment.
type Piece struct {
	Stems map[string]string `json:"stems"` // each stem's recipe
	BPM   float64           `json:"bpm"`
	Beats int               `json:"beats"` // in a bar
	// Once plays it one time and then lets the state before it go on.
	Once bool `json:"once,omitempty"`
}

// State says when a piece plays and how much of each stem. Of the states
// whose mood, places and hours all fit, the one of the highest priority
// plays. When none fits there is no music.
type State struct {
	Mood   string   `json:"mood"`
	Places []string `json:"places,omitempty"` // none is everywhere
	Hours  *Hours   `json:"hours,omitempty"`
	// Priority is from 0 to 100, and no two states of one mood have the same.
	Priority int                `json:"priority"`
	Piece    string             `json:"piece"`
	Stems    map[string]float64 `json:"stems"` // each one's gain; one left out is silent
	// Two states of one piece only move its stems. Another piece starts
	// now, or when the one before has reached the end of its bar.
	Start     string  `json:"start"` // now or bar
	FadeInMS  float64 `json:"fade_in_ms"`
	FadeOutMS float64 `json:"fade_out_ms"`
	// HoldMS is the least time it stays, so that music does not flicker.
	HoldMS float64 `json:"hold_ms,omitempty"`
}

// Fits says whether a state fits what is going on: the mood, the place's
// name and the hour.
func (s *State) Fits(mood, place string, hour float64) bool {
	return s.Mood == mood && (s.Places == nil || slices.Contains(s.Places, place)) && s.Hours.Share(hour) >= 0.5
}

// StateFor gives the state that fits best and its name, or nil and "".
func (t *Tables) StateFor(mood, place string, hour float64) (*State, string) {
	var best *State
	name := ""
	for n, s := range t.States {
		if s.Fits(mood, place, hour) && (best == nil || s.Priority > best.Priority) {
			best, name = s, n
		}
	}
	return best, name
}

// PlaceFor gives the place of the first zone that has one, and its name.
func (t *Tables) PlaceFor(zones ...string) (*Place, string) {
	for _, z := range zones {
		for n, p := range t.Places {
			if slices.Contains(p.Zones, z) {
				return p, n
			}
		}
	}
	return nil, ""
}

// Voice is how a speaker is heard. Its name is voices.<character>, with
// the character's name in tools/speech/cast.json.
type Voice struct {
	Gain     float64     `json:"gain"`
	Distance *Distance   `json:"distance,omitempty"` // none is heard everywhere, as a storyteller
	Room     *synth.Room `json:"room,omitempty"`     // its own echo, over the place's: a ghost
	Duck     float64     `json:"duck"`
}

type eventFile struct {
	Version int               `json:"$schema_version"`
	Events  map[string]*Event `json:"events"`
}
type placeFile struct {
	Version int               `json:"$schema_version"`
	Places  map[string]*Place `json:"places"`
}
type musicFile struct {
	Version int               `json:"$schema_version"`
	Pieces  map[string]*Piece `json:"pieces"`
	States  map[string]*State `json:"states"`
}
type voiceFile struct {
	Version int               `json:"$schema_version"`
	Voices  map[string]*Voice `json:"voices"`
}

// Load reads every sound file of a data folder, and checks each on its own
// and then all together. Each mistake is one error that starts with its
// file's path; what is wrong is left out of the tables. fsys holds Dir.
func Load(fsys fs.FS) (*Tables, []error) {
	t := &Tables{Events: map[string]*Event{}, Places: map[string]*Place{}, Pieces: map[string]*Piece{}, States: map[string]*State{}, Voices: map[string]*Voice{}}
	var errs []error
	t.Recipes, errs = synth.LoadBank(fsys, path.Join(Dir, RecipesDir))
	from := map[any]string{}
	read := func(dir string, v func() any, take func(any, string) []error) {
		files, _ := fs.Glob(fsys, path.Join(Dir, dir, "*.json"))
		for _, f := range files {
			b, err := fs.ReadFile(fsys, f)
			if err == nil {
				_, err = strictjson.Version(b, FileVersion)
			}
			doc := v()
			if err == nil {
				err = strictjson.Decode(b, doc)
			}
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", f, err))
				continue
			}
			for _, err := range take(doc, f) {
				errs = append(errs, fmt.Errorf("%s: %w", f, err))
			}
		}
	}
	read(EventsDir, func() any { return &eventFile{} }, func(d any, f string) []error {
		return merge(t.Events, d.(*eventFile).Events, f, from, (*Event).check)
	})
	read(PlacesDir, func() any { return &placeFile{} }, func(d any, f string) []error {
		return merge(t.Places, d.(*placeFile).Places, f, from, (*Place).check)
	})
	read(MusicDir, func() any { return &musicFile{} }, func(d any, f string) []error {
		return append(merge(t.Pieces, d.(*musicFile).Pieces, f, from, (*Piece).check),
			merge(t.States, d.(*musicFile).States, f, from, (*State).check)...)
	})
	read(VoicesDir, func() any { return &voiceFile{} }, func(d any, f string) []error {
		return merge(t.Voices, d.(*voiceFile).Voices, f, from, (*Voice).check)
	})
	return t, append(errs, t.together(from)...)
}

// merge checks one file's things and puts the good ones in the table.
func merge[T any](into, things map[string]*T, file string, from map[any]string, check func(*T) error) []error {
	var errs []error
	family := strings.TrimSuffix(path.Base(file), ".json")
	for _, n := range names(things) {
		v := things[n]
		err := soundname.In(family, n)
		if err == nil && v == nil {
			err = errors.New("it is null")
		}
		if err == nil {
			err = check(v)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", n, err))
			continue
		}
		if e, ok := any(v).(*Event); ok {
			e.name = n
		}
		into[n], from[v] = v, file
	}
	return errs
}

func names[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// together checks what one file says of another.
func (t *Tables) together(from map[any]string) []error {
	var errs []error
	bad := func(thing any, name, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s: %w", from[thing], name, fmt.Errorf(format, args...)))
	}
	for _, n := range names(t.Events) {
		e := t.Events[n]
		switch r := t.Recipes[e.Recipe]; {
		case r == nil:
			bad(e, n, "there is no recipe %q", e.Recipe)
		case (r.Loop != nil) != e.Loop:
			bad(e, n, "the event's loop is %v and its recipe %s says otherwise", e.Loop, e.Recipe)
		}
	}
	zone := map[string]string{}
	for _, n := range names(t.Places) {
		p := t.Places[n]
		for _, z := range p.Zones {
			if zone[z] != "" {
				bad(p, n, "the zone %s is %s's already", z, zone[z])
			}
			zone[z] = n
		}
		for _, b := range p.Beds {
			if r := t.Recipes[b.Recipe]; r == nil || r.Loop == nil {
				bad(p, n, "the bed %q is not a recipe that loops", b.Recipe)
			}
		}
		for _, c := range p.Calls {
			if e := t.Events[c.Event]; e == nil || e.Loop || e.Distance == nil {
				bad(p, n, "the call %q is not an event with a distance that plays once", c.Event)
			}
		}
		for _, s := range p.Sources {
			if e := t.Events[s.Event]; e == nil || !e.Loop || e.Distance == nil {
				bad(p, n, "the source %q is not an event with a distance that loops", s.Event)
			}
			for _, b := range s.Blocks {
				if BlocksNamed(b) == nil {
					bad(p, n, "there is no block called %q", b)
				}
			}
		}
	}
	for _, n := range names(t.Pieces) {
		p := t.Pieces[n]
		length := 0.0
		for _, s := range names(p.Stems) {
			r := t.Recipes[p.Stems[s]]
			switch {
			case r == nil:
				bad(p, n, "there is no recipe %q", p.Stems[s])
				continue
			case (r.Loop != nil) == p.Once:
				bad(p, n, "%s: a piece loops, or is played once and does not", p.Stems[s])
			case r.Loop != nil && !r.Loop.Ring:
				bad(p, n, "%s: music loops with ring, so that its length is exact", p.Stems[s])
			case r.LengthMS == 0 || length != 0 && r.LengthMS != length:
				bad(p, n, "%s: every stem has the same length_ms", p.Stems[s])
			}
			length = r.LengthMS
		}
	}
	prio := map[string]string{}
	for _, n := range names(t.States) {
		s := t.States[n]
		key := fmt.Sprint(s.Mood, " ", s.Priority)
		if o := prio[key]; o != "" {
			bad(s, n, "%s of the same mood has the priority %d too", o, s.Priority)
		}
		prio[key] = n
		p := t.Pieces[s.Piece]
		if p == nil {
			bad(s, n, "there is no piece %q", s.Piece)
			continue
		}
		for _, st := range names(s.Stems) {
			if p.Stems[st] == "" {
				bad(s, n, "%s has no stem %q", s.Piece, st)
			}
		}
		for _, pl := range s.Places {
			if t.Places[pl] == nil {
				bad(s, n, "there is no place %q", pl)
			}
		}
	}
	return errs
}

// CheckClips looks through the clip files of a data folder's animation
// folder, a person's and the creatures', for sounds that are not events of
// the tables. Each error starts with its file's path. Whether a clip is
// good otherwise is for its own reader to say.
func (t *Tables) CheckClips(fsys fs.FS) []error {
	var errs []error
	_ = fs.WalkDir(fsys, "animation", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(file) != ".json" {
			return nil
		}
		b, err := fs.ReadFile(fsys, file)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", file, err))
			return nil
		}
		var clip struct {
			Events []struct{ Sound, VFX, Cue string }
		}
		if json.Unmarshal(b, &clip) != nil {
			return nil
		}
		for i, e := range clip.Events {
			if e.Sound == "" && (e.VFX != "" || e.Cue != "") {
				continue // an effect or a cue at a creature's bone
			}
			if t.Events[e.Sound] == nil {
				errs = append(errs, fmt.Errorf("%s: event %d: there is no sound event %q", file, i+1, e.Sound))
			}
		}
		return nil
	})
	return errs
}

func within(name string, v, lo, hi float64) error {
	if !(v >= lo && v <= hi) {
		return fmt.Errorf("%s is %v: it is from %v to %v", name, v, lo, hi)
	}
	return nil
}

func (e *Event) check() error {
	g, ok := GroupNamed(e.Group)
	switch {
	case !ok || g == Music:
		return fmt.Errorf("group %q: effects, menus, voices or places", e.Group)
	case g == Menus && e.Distance != nil:
		return errors.New("a menu's sound has no distance")
	}
	e.group = g
	return errors.Join(within("variations", float64(e.Variations), 1, 16), within("gain", e.Gain, 0, 2), e.Distance.check(),
		within("most", float64(e.Most), 0, 32), within("gap_ms", e.GapMS, 0, 10000), within("priority", float64(e.Priority), 0, 100), within("duck", e.Duck, 0, 1))
}

func (p *Place) check() error {
	if len(p.Zones) == 0 && len(p.Sources) == 0 {
		return errors.New("a place has zones, or only sources")
	}
	if len(p.Zones) == 0 && (len(p.Beds) > 0 || len(p.Calls) > 0 || p.Room != nil) {
		return errors.New("beds, calls and a room need zones")
	}
	for _, z := range p.Zones {
		if !slices.Contains(Zones, z) {
			return fmt.Errorf("zone %q: one of %s", z, strings.Join(Zones, ", "))
		}
	}
	errs := []error{p.Room.Check()}
	for _, b := range p.Beds {
		errs = append(errs, within("gain", b.Gain, 0, 2), b.Hours.check())
	}
	for _, c := range p.Calls {
		if !(c.EveryS[0] >= 0.5 && c.EveryS[1] >= c.EveryS[0] && c.Away[0] >= 0 && c.Away[1] >= c.Away[0] && c.Away[1] <= 400) {
			errs = append(errs, fmt.Errorf("the call %s: every_s and away are the least and the most, and every_s is 0.5 or more", c.Event))
		}
		errs = append(errs, c.Hours.check())
	}
	for _, s := range p.Sources {
		if len(s.Blocks)+len(s.Pieces) == 0 {
			errs = append(errs, fmt.Errorf("the source %s names no blocks and no pieces", s.Event))
		}
	}
	return errors.Join(errs...)
}

func (p *Piece) check() error {
	if len(p.Stems) < 1 || len(p.Stems) > 6 {
		return fmt.Errorf("%d stems: it has 1 to 6", len(p.Stems))
	}
	return errors.Join(within("bpm", p.BPM, 20, 300), within("beats", float64(p.Beats), 1, 12))
}

func (s *State) check() error {
	if !slices.Contains(Moods, s.Mood) {
		return fmt.Errorf("mood %q: one of %s", s.Mood, strings.Join(Moods, ", "))
	}
	if s.Start != "now" && s.Start != "bar" {
		return fmt.Errorf("start %q: now or bar", s.Start)
	}
	if s.Places != nil && len(s.Places) == 0 {
		return errors.New("places is empty: leave it out for everywhere")
	}
	errs := []error{s.Hours.check(), within("priority", float64(s.Priority), 0, 100),
		within("fade_in_ms", s.FadeInMS, 0, 20000), within("fade_out_ms", s.FadeOutMS, 0, 20000), within("hold_ms", s.HoldMS, 0, 60000)}
	for _, n := range names(s.Stems) {
		errs = append(errs, within("stems."+n, s.Stems[n], 0, 2))
	}
	return errors.Join(errs...)
}

func (v *Voice) check() error {
	return errors.Join(within("gain", v.Gain, 0, 2), within("duck", v.Duck, 0, 1), v.Distance.check(), v.Room.Check())
}

// Built gives the tables built into the program.
var Built = sync.OnceValue(func() *Tables {
	t, errs := Load(data.Audio)
	if len(errs) > 0 {
		panic("emberkeep: the built-in sound files: " + errors.Join(errs...).Error())
	}
	return t
})
