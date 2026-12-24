// Package echo reads the Echoes (#486): data/echoes/echoes.json, the funny
// copies of the creatures' moves a keeper learns by dodging. docs/echoes.md
// tells of them.
//
// An Echo is flavour, never power, so the file has no number that could
// harm, heal, push or carry anybody, and the reader refuses a field it does
// not know.
package echo

import (
	"fmt"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/record"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the Echoes are, in the data folder, and version the version
// of it this code reads.
const (
	File    = "echoes/echoes.json"
	version = 1
)

// Seedling is the creature that never attacks: its Echo is learned on the
// Nature Elemental's moves beside one.
const Seedling = "seedling"

// The shortest and the longest an Echo lasts, in seconds.
const (
	minLength = 2
	maxLength = 4
)

// Echo is one funny copy of a creature's move.
type Echo struct {
	ID   string `json:"id"` // also its entry's in the Codex
	Name string `json:"name"`
	// Creature is the kind whose move teaches it, by its id.
	Creature string `json:"creature"`
	Clip     string `json:"clip"` // its movement, in data/animation
	Does     string `json:"does"` // what it is, for one who has learned it
	Hint     string `json:"hint"` // and how to, for one who has not
	Word     string `json:"word"` // the small word said at Pop
	// PopMs is when its small thing happens, BeatMs how long a beat is that
	// friends join in on, and WaveMs how much later each friend starts than
	// the one before: 0 for all in step.
	PopMs  float64 `json:"pop_ms"`
	BeatMs float64 `json:"beat_ms"`
	WaveMs float64 `json:"wave_ms"`

	Seconds float64 `json:"-"` // how long it lasts: its clip's length
}

// Pop, Beat and Wave are PopMs, BeatMs and WaveMs in seconds.
func (e *Echo) Pop() float64  { return e.PopMs / 1000 }
func (e *Echo) Beat() float64 { return e.BeatMs / 1000 }
func (e *Echo) Wave() float64 { return e.WaveMs / 1000 }

// Book is every Echo and the rules they share.
type Book struct {
	Reach    float64 // how near a friend must be to join in, in blocks
	Join     float64 // for how long they may, in seconds
	Again    float64 // how soon a keeper may start one after another
	Fade     float64 // how long what one leaves on the ground is seen
	Seedling float64 // how near a seedling must stand, in blocks
	Echoes   []Echo  // in the wheel's order
}

// Of gives the Echo of an id, or nil.
func (b *Book) Of(id string) *Echo {
	return b.find(func(e *Echo) bool { return e.ID == id })
}

// From gives the Echo a creature's kind teaches, or nil.
func (b *Book) From(creature string) *Echo {
	return b.find(func(e *Echo) bool { return e.Creature == creature })
}

func (b *Book) find(is func(*Echo) bool) *Echo {
	for i := range b.Echoes {
		if is(&b.Echoes[i]) {
			return &b.Echoes[i]
		}
	}
	return nil
}

// Read reads an echoes.json. name is the file's name, for messages, and
// clips are the movements there are.
func Read(name string, b []byte, clips map[string]*pose.Action) (*Book, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var f struct {
		Version  int     `json:"$schema_version"`
		Note     string  `json:"note,omitempty"`
		Reach    float64 `json:"reach_blocks"`
		Join     float64 `json:"join_seconds"`
		Again    float64 `json:"again_seconds"`
		Fade     float64 `json:"fade_seconds"`
		Seedling float64 `json:"seedling_blocks"`
		Echoes   []Echo  `json:"echoes"`
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	for _, n := range []struct {
		name    string
		v, most float64
	}{{"reach_blocks", f.Reach, 32}, {"join_seconds", f.Join, 10}, {"again_seconds", f.Again, 10}, {"fade_seconds", f.Fade, 10}, {"seedling_blocks", f.Seedling, 32}} {
		if !(n.v > 0) || n.v > n.most {
			return nil, fmt.Errorf("%s: %s: %v is not above 0 and at most %v", name, n.name, n.v, n.most)
		}
	}
	if len(f.Echoes) == 0 {
		return nil, fmt.Errorf("%s: echoes: there are none", name)
	}
	book := &Book{Reach: f.Reach, Join: f.Join, Again: f.Again, Fade: f.Fade, Seedling: f.Seedling}
	for i, e := range f.Echoes {
		if err := e.check(clips); err != nil {
			return nil, fmt.Errorf("%s: echoes[%d]%w", name, i, err)
		}
		if book.Of(e.ID) != nil {
			return nil, fmt.Errorf("%s: echoes[%d].id: %q is there twice", name, i, e.ID)
		}
		if book.From(e.Creature) != nil {
			return nil, fmt.Errorf("%s: echoes[%d].creature: %q teaches two", name, i, e.Creature)
		}
		book.Echoes = append(book.Echoes, e)
	}
	return book, nil
}

// check checks an Echo, and finds how long it lasts. Its errors begin with
// the field's name.
func (e *Echo) check(clips map[string]*pose.Action) error {
	for _, t := range []struct {
		name, text string
		most       int
	}{{"name", e.Name, 16}, {"does", e.Does, 60}, {"hint", e.Hint, 72}, {"word", e.Word, 8}} {
		if n := len([]rune(t.text)); n < 1 || n > t.most {
			return fmt.Errorf(".%s: 1 to %d letters are needed", t.name, t.most)
		}
	}
	if !record.IDOK(e.ID) {
		return fmt.Errorf(".id: %q is not an id", e.ID)
	}
	if e.Creature != Seedling && !slices.Contains(dungeon.Kinds, e.Creature) {
		return fmt.Errorf(".creature: %q is not a creature's kind", e.Creature)
	}
	c := clips[e.Clip]
	if c == nil {
		return fmt.Errorf(".clip: there is no movement %q", e.Clip)
	}
	e.Seconds = c.Length()
	switch {
	case !c.Full || !c.NoHit || c.Loop:
		return fmt.Errorf(".clip: %q must move the whole body, once, and hit nothing", e.Clip)
	case e.Seconds < minLength || e.Seconds > maxLength:
		return fmt.Errorf(".clip: %q lasts %v s, not %d to %d", e.Clip, e.Seconds, minLength, maxLength)
	case !(e.PopMs >= 0) || e.Pop() >= e.Seconds:
		return fmt.Errorf(".pop_ms: %v is not in the movement", e.PopMs)
	case !(e.BeatMs >= 100) || e.BeatMs > 2000:
		return fmt.Errorf(".beat_ms: %v is not from 100 to 2000", e.BeatMs)
	case !(e.WaveMs >= 0) || e.WaveMs > 1000:
		return fmt.Errorf(".wave_ms: %v is not from 0 to 1000", e.WaveMs)
	}
	return nil
}

// Built gives the Echoes built into the program.
var Built = sync.OnceValue(func() *Book {
	clips, err := pose.BuiltInClips()
	if err == nil {
		var b []byte
		if b, err = data.Echoes.ReadFile(File); err == nil {
			var book *Book
			if book, err = Read(File, b, clips); err == nil {
				return book
			}
		}
	}
	panic("echo: the built-in Echoes are wrong: " + err.Error()) // a mistake in the data
})
