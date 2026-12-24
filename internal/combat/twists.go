package combat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// Twists (#477). At weapon levels 3, 5, 7 and 9 a keeper picks one of two
// changes to what one skill does, and at 10 a mastery makes one skill
// grand (progress.Twists has the picks). Each is in data/weapons, as the
// fields of its skill it changes: a changed skill is read and checked by
// the same reader as the skill itself, so a Twist may use every part a
// skill may (parts.go), and a mistake stops the file from loading.
//
// Twisted gives the weapon with a keeper's picks. The server fights with
// it and the game aims, waits and moves by it, so the two agree.

// Pick is a choice at a pick place: At is 0 to progress.Perks-1 for a
// Twist, or progress.TwistMastery, and Choice is from 1. A Choice of 0 is
// none.
type Pick struct{ At, Choice int }

// Twist is one choice at a pick place: a Twist or a mastery.
type Twist struct {
	ID string
	// Skill is the skill it changes, by its place from 1.
	Skill int
	Name  string
	Line  string // one short sentence: what it does
	// Built says that it changes the skill already. One that does not is a
	// name and a line to look forward to, and nobody can pick it.
	Built bool
}

type twistFile struct {
	ID    string `json:"id"`
	Skill string `json:"skill"`
	Name  string `json:"name"`
	Line  string `json:"line"`
	// Change is what changes of the skill, as the skill's own fields: an
	// object is changed field by field, null takes a field away, and
	// anything else takes the old value's place. A Twist without one is not
	// built yet.
	Change json.RawMessage `json:"change,omitempty"`
	// With is a mastery's change in place of Change for a skill that has a
	// Twist too, by the Twist's id: for one that Change does not suit.
	With map[string]json.RawMessage `json:"with,omitempty"`
}

// The most letters of a Twist's words, for the choice screen: a name on one
// line, and one short sentence.
const (
	maxTwistName = 24
	maxTwistLine = 60
)

// fixedFields are the fields of a skill a Twist never changes: it stays
// the same skill, with the same place on the bar.
var fixedFields = []string{"id", "level", "name", "note"}

// twistKey names a changed skill: its place from 1, the choice of its
// Twist and the choice of its mastery, 0 for none.
type twistKey struct{ skill, twist, mastery int }

// twistedWeapons are a weapon's changed skills, made as it is read, and
// the weapons with them, each made once: a weapon is known by its pointer.
type twistedWeapons struct {
	skills map[twistKey]Skill
	mu     sync.Mutex
	made   map[progress.Twists]*Weapon
}

// readTwists reads the Twists and the masteries of a weapon whose skills
// are read, and makes every skill they can make.
func (w *Weapon) readTwists(wf weaponFile, at string) error {
	if len(wf.Twists) == 0 && len(wf.Masteries) == 0 {
		return nil
	}
	if len(wf.Twists) != progress.Perks {
		return fmt.Errorf("%s.twists: has %d pairs, want %d: one for each of twist_levels", at, len(wf.Twists), progress.Perks)
	}
	if n := len(wf.Masteries); n < 1 || n > progress.MaxMasteries {
		return fmt.Errorf("%s.masteries: has %d, want 1 to %d", at, n, progress.MaxMasteries)
	}
	ids := map[string]bool{}
	read := func(tf twistFile, at string) (Twist, error) {
		n := slices.IndexFunc(w.Skills, func(s Skill) bool { return s.ID == tf.Skill }) + 1
		switch {
		case !skillID.MatchString(tf.ID):
			return Twist{}, fmt.Errorf("%s: id %q is not 3 to 32 of a to z and _", at, tf.ID)
		case ids[tf.ID]:
			return Twist{}, fmt.Errorf("%s: id %q is used twice", at, tf.ID)
		case n == 0:
			return Twist{}, fmt.Errorf("%s: skill %q is not one of the weapon's", at, tf.Skill)
		case tf.Name == "" || utf8.RuneCountInString(tf.Name) > maxTwistName:
			return Twist{}, fmt.Errorf("%s: name %q is not 1 to %d letters", at, tf.Name, maxTwistName)
		case tf.Line == "" || utf8.RuneCountInString(tf.Line) > maxTwistLine:
			return Twist{}, fmt.Errorf("%s: line %q is not 1 to %d letters: one short sentence", at, tf.Line, maxTwistLine)
		}
		ids[tf.ID] = true
		return Twist{ID: tf.ID, Skill: n, Name: tf.Name, Line: tf.Line, Built: tf.Change != nil}, nil
	}
	made := map[twistKey]Skill{}
	of := map[int][]int{} // the pick places of each skill
	for i, pair := range wf.Twists {
		var out [2]Twist
		for j, tf := range pair {
			tat := fmt.Sprintf("%s.twists[%d][%d]", at, i+1, j+1)
			tw, err := read(tf, tat)
			if err != nil {
				return err
			}
			if tf.With != nil {
				return fmt.Errorf("%s.with: only a mastery has one", tat)
			}
			out[j] = tw
			if !tw.Built {
				continue
			}
			s, err := twistSkill(wf.Skills[tw.Skill-1].raw, tat, tf.Change)
			if err != nil {
				return err
			}
			s.Note, s.Twist = tw.Line, Pick{i, j + 1}
			made[twistKey{tw.Skill, j + 1, 0}] = s
		}
		n := out[0].Skill
		if out[1].Skill != n {
			return fmt.Errorf("%s.twists[%d]: the two change different skills, %s and %s", at, i+1, pair[0].Skill, pair[1].Skill)
		}
		if of[n] = append(of[n], i); len(of[n]) > 1 {
			return fmt.Errorf("%s.twists[%d]: skill %s has Twists already", at, i+1, pair[0].Skill)
		}
		w.Twists = append(w.Twists, out)
	}
	for j, tf := range wf.Masteries {
		mat := fmt.Sprintf("%s.masteries[%d]", at, j+1)
		m, err := read(tf, mat)
		if err != nil {
			return err
		}
		w.Masteries = append(w.Masteries, m)
		var pair [2]twistFile
		if places := of[m.Skill]; len(places) > 0 {
			pair = wf.Twists[places[0]]
		}
		for id := range tf.With {
			if id == "" || id != pair[0].ID && id != pair[1].ID {
				return fmt.Errorf("%s.with: %q is not a Twist of %s", mat, id, tf.Skill)
			}
		}
		if !m.Built {
			if tf.With != nil {
				return fmt.Errorf("%s.with: it needs a change too", mat)
			}
			continue
		}
		for choice := 0; choice <= 2; choice++ {
			changes, vat, note := []json.RawMessage{tf.Change}, mat, m.Line
			if choice > 0 {
				t := pair[choice-1]
				if t.Change == nil {
					continue
				}
				last := tf.Change
				if c, ok := tf.With[t.ID]; ok {
					last = c
				}
				changes, vat, note = []json.RawMessage{t.Change, last}, mat+" with "+t.ID, t.Line+" "+m.Line
			}
			s, err := twistSkill(wf.Skills[m.Skill-1].raw, vat, changes...)
			if err != nil {
				return err
			}
			s.Note, s.Twist = note, Pick{progress.TwistMastery, j + 1}
			made[twistKey{m.Skill, choice, j + 1}] = s
		}
	}
	w.twisted = &twistedWeapons{skills: made, made: map[progress.Twists]*Weapon{}}
	return nil
}

// twistSkill gives a skill of the file with changes over it, one after the
// other, checked as every skill is.
func twistSkill(raw json.RawMessage, at string, changes ...json.RawMessage) (Skill, error) {
	var skill map[string]any
	if err := numbers(raw, &skill); err != nil {
		return Skill{}, fmt.Errorf("%s: %w", at, err)
	}
	for _, c := range changes {
		var change map[string]any
		if err := numbers(c, &change); err != nil || len(change) == 0 {
			return Skill{}, fmt.Errorf("%s.change: it is an object with the fields of the skill that change", at)
		}
		for _, f := range fixedFields {
			if _, ok := change[f]; ok {
				return Skill{}, fmt.Errorf("%s.change: %s stays the skill's own", at, f)
			}
		}
		next := merged(skill, change)
		if reflect.DeepEqual(next, skill) {
			return Skill{}, fmt.Errorf("%s.change: it changes nothing", at)
		}
		skill = next
	}
	b, err := json.Marshal(skill)
	if err != nil {
		return Skill{}, fmt.Errorf("%s: %w", at, err)
	}
	var sf skillFile
	if err := strictjson.Decode(b, &sf); err != nil {
		return Skill{}, fmt.Errorf("%s.change: %w", at, err)
	}
	s, err := sf.skill(at + ".change")
	if err == nil && s.Draw != nil {
		err = fmt.Errorf("%s.change: only a basic attack is drawn", at)
	}
	return s, err
}

// numbers reads JSON with its numbers as they were written.
func numbers(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return d.Decode(v)
}

// merged gives an object with a change over it (twistFile.Change). Neither
// is changed. The change of a second press (againFile.Change) is itself a
// change, for later: a null in it is kept, to take the field away then.
func merged(old, change map[string]any) map[string]any { return mergedOver(old, change, false) }

func mergedOver(old, change map[string]any, later bool) map[string]any {
	out := maps.Clone(old)
	if out == nil {
		out = map[string]any{}
	}
	for k, v := range change {
		switch v := v.(type) {
		case nil:
			if later {
				out[k] = nil
			} else {
				delete(out, k)
			}
		case map[string]any:
			was, _ := out[k].(map[string]any)
			out[k] = mergedOver(was, v, later || k == "change")
		default:
			out[k] = v
		}
	}
	return out
}

// checkTwistLevels says whether every Twist is picked at a level above its
// skill's, so nobody picks one for a skill they do not have.
func (w *Weapon) checkTwistLevels(t *progress.Tuning) error {
	for i, pair := range w.Twists {
		if s := w.Skills[pair[0].Skill-1]; s.Level >= t.TwistLevels[i] {
			return fmt.Errorf("%s twists[%d]: %s comes at level %d, and its Twist is picked at %d", w.Kind.ID(), i+1, s.ID, s.Level, t.TwistLevels[i])
		}
	}
	return nil
}

// Choices gives what a keeper may choose from at a pick place: two Twists,
// or at progress.TwistMastery the masteries. It is empty for a weapon with
// none, and for another place.
func (w *Weapon) Choices(at int) []Twist {
	switch {
	case w == nil:
		return nil
	case at == progress.TwistMastery:
		return w.Masteries
	case at < 0 || at >= len(w.Twists):
		return nil
	}
	return w.Twists[at][:]
}

// Choice gives one choice, or nil for one there is not.
func (w *Weapon) Choice(p Pick) *Twist {
	if c := w.Choices(p.At); p.Choice >= 1 && p.Choice <= len(c) {
		return &c[p.Choice-1]
	}
	return nil
}

// Offers says whether a choice can be picked: it is there, and built.
func (w *Weapon) Offers(p Pick) bool {
	t := w.Choice(p)
	return t != nil && t.Built
}

// Due gives the pick places of a weapon where a keeper may pick and has
// not, in order: those the game asks for. A place whose choices are all
// still to be built is not one.
func (w *Weapon) Due(t *progress.Tuning, c progress.Character) (places []int) {
	for at := range progress.TwistMastery + 1 {
		if c.TwistOpen(t, w.Kind, at) && c.Weapons[w.Kind].Twists.At(at) == 0 &&
			slices.ContainsFunc(w.Choices(at), func(t Twist) bool { return t.Built }) {
			places = append(places, at)
		}
	}
	return places
}

// Twisted gives the weapon with a keeper's picks (progress.Character's
// TwistsOn), the same one each time for the same picks: w itself when they
// change nothing. The basic attack is never changed.
func (w *Weapon) Twisted(tw progress.Twists) *Weapon {
	if w == nil || w.twisted == nil {
		return w
	}
	for at := range progress.TwistMastery + 1 {
		if c := tw.At(at); c != 0 && !w.Offers(Pick{at, c}) {
			// A pick the file no longer offers counts as none.
			if at == progress.TwistMastery {
				tw.Mastery = 0
			} else {
				tw.Picks[at] = 0
			}
		}
	}
	if tw == (progress.Twists{}) {
		return w
	}
	w.twisted.mu.Lock()
	defer w.twisted.mu.Unlock()
	if o := w.twisted.made[tw]; o != nil {
		return o
	}
	o := *w
	o.Skills = slices.Clone(w.Skills)
	keys := map[int]twistKey{}
	for at := range tw.Picks {
		if c := int(tw.Picks[at]); c != 0 {
			n := w.Twists[at][c-1].Skill
			keys[n] = twistKey{skill: n, twist: c}
		}
	}
	if m := int(tw.Mastery); m != 0 {
		n := w.Masteries[m-1].Skill
		keys[n] = twistKey{skill: n, twist: keys[n].twist, mastery: m}
	}
	for n, k := range keys {
		o.Skills[n-1] = w.twisted.skills[k]
	}
	w.twisted.made[tw] = &o
	return &o
}

// Names gives the names of the picks on a weapon that change something, for
// a line of words: "Downpour, Fan of Five".
func (w *Weapon) Names(tw progress.Twists) string {
	var names []string
	for at := range progress.TwistMastery + 1 {
		if p := (Pick{at, tw.At(at)}); w.Offers(p) {
			names = append(names, w.Choice(p).Name)
		}
	}
	return strings.Join(names, ", ")
}
