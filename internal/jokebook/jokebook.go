// Package jokebook reads Pip's jokes, data/jokes/pip.json, and picks the next
// one. docs/pip.md tells of them. When Pip tells one, and that nobody else
// hears it, is the game's (cmd/emberkeep/pip_jokes.go).
package jokebook

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/record"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the jokes are, in the data folder, and version the version of
// it this code reads.
const (
	File    = "jokes/pip.json"
	version = 1
)

// When a group's jokes are told. Riddle and Plain are for any calm moment.
const (
	Riddle   = "riddle" // a question, and after a short pause its answer
	Plain    = "plain"
	Day      = "day"      // the first steps of the day
	Walk     = "walk"     // a long way on foot
	Night    = "night"    // it is dark
	Hearth   = "hearth"   // by the keeper's own hearth
	Build    = "build"    // building
	Fall     = "fall"     // after a tall fall
	Won      = "won"      // after a fight that was won
	Up       = "up"       // the keeper got back up
	Weapon   = "weapon"   // a new weapon
	Level    = "level"    // a level up
	Treasure = "treasure" // a chest, a find or a hidden room
	Idle     = "idle"     // nobody moves
	Friend   = "friend"   // a friend comes
	Giant    = "giant"    // a giant is met again
	Animal   = "animal"   // an animal is near
	Ward     = "ward"     // in a ward of the Keep
)

// Whens are all of them. A group of the last three may be of one giant,
// animal or ward (Group.Of); one of an animal or a ward must be.
var Whens = []string{Riddle, Plain, Day, Walk, Night, Hearth, Build, Fall, Won, Up, Weapon, Level, Treasure, Idle, Friend, Giant, Animal, Ward}

const (
	// MaxLine is the longest line, in letters, and maxSentences how many
	// sentences it may have: a talk's limits (docs/quests.md).
	MaxLine      = quest.MaxText
	maxSentences = 2
	// Pause is how long Pip waits before an answer, in seconds.
	Pause = 1.2
	// spoken begins the id of each of a joke's lines, as a recording.
	spoken = "joke-"
)

// Joke is one joke or remark. Answer is a riddle's, or "".
type Joke struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Answer string `json:"answer,omitempty"`
}

// Lines gives a joke as Pip says it. Each line's Speech is its id for a
// recording: joke-ID-1, and joke-ID-2 for the answer.
func (j Joke) Lines() []quest.Line {
	out := []quest.Line{{Who: "pip", Text: j.Text, Speech: spoken + j.ID + "-1"}}
	if j.Answer != "" {
		out = append(out, quest.Line{Who: "pip", Text: j.Answer, Speech: spoken + j.ID + "-2", Wait: Pause})
	}
	return out
}

// IsLine says whether a line of talk is of a joke.
func IsLine(l quest.Line) bool { return strings.HasPrefix(l.Speech, spoken) }

// Group is the jokes for one time to tell them.
type Group struct {
	When string `json:"when"`
	// Of is which giant (its id in data/quests/cast.json), animal (its id
	// in data/wildlife) or ward (its name) they are about, or "" for any.
	Of    string `json:"of,omitempty"`
	Jokes []Joke `json:"jokes"`
}

// Book is every joke.
type Book struct{ Groups []Group }

// Group gives the jokes for a time, or nil when there are none.
func (b *Book) Group(when, of string) *Group {
	for i := range b.Groups {
		if g := &b.Groups[i]; g.When == when && g.Of == of {
			return g
		}
	}
	return nil
}

// Joke gives the joke of an id.
func (b *Book) Joke(id string) (Joke, bool) {
	for _, g := range b.Groups {
		for _, j := range g.Jokes {
			if j.ID == id {
				return j, true
			}
		}
	}
	return Joke{}, false
}

// Told is the ids of the jokes told in this round of their groups. A nil one
// is empty.
type Told map[string]bool

// Pick gives one of the groups' jokes that was not told, by random, which
// gives a number from 0 to under n. A group whose jokes were all told starts
// again, but never with last, the last one told; told is changed when it
// does. Groups that are nil are passed over. ok is false when there is no
// joke at all.
func Pick(told Told, last string, random func(n int) int, groups ...*Group) (j Joke, ok bool) {
	var left []Joke
	untold := func() {
		for _, g := range groups {
			if g == nil {
				continue
			}
			for _, j := range g.Jokes {
				if !told[j.ID] {
					left = append(left, j)
				}
			}
		}
	}
	if untold(); len(left) == 0 {
		for _, g := range groups {
			if g == nil {
				continue
			}
			for _, j := range g.Jokes {
				delete(told, j.ID)
			}
		}
		untold()
		if len(left) > 1 {
			left = slices.DeleteFunc(left, func(j Joke) bool { return j.ID == last })
		}
	}
	if len(left) == 0 {
		return Joke{}, false
	}
	return left[random(len(left))], true
}

// Read reads a jokes/pip.json. name is the file's name, for messages.
func Read(name string, b []byte) (*Book, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var f struct {
		Version int     `json:"$schema_version"`
		Note    string  `json:"note,omitempty"`
		Groups  []Group `json:"groups"`
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	book := &Book{Groups: f.Groups}
	ids, texts := map[string]bool{}, map[string]bool{}
	for i := range book.Groups {
		g := &book.Groups[i]
		at := fmt.Sprintf("%s: groups[%d]", name, i)
		switch {
		case !slices.Contains(Whens, g.When):
			return nil, fmt.Errorf("%s.when: %q is none of %s", at, g.When, strings.Join(Whens, ", "))
		case g.Of == "" && (g.When == Animal || g.When == Ward):
			return nil, fmt.Errorf("%s.of: %q needs to say which one", at, g.When)
		case g.Of != "" && g.When != Animal && g.When != Ward && g.When != Giant:
			return nil, fmt.Errorf("%s.of: %q is of nobody", at, g.When)
		case book.Group(g.When, g.Of) != g:
			return nil, fmt.Errorf("%s: %q of %q is there twice", at, g.When, g.Of)
		case len(g.Jokes) < 2:
			return nil, fmt.Errorf("%s.jokes: two or more are needed, or it is the same one each time", at)
		}
		for n, j := range g.Jokes {
			at := fmt.Sprintf("%s.jokes[%d]", at, n)
			if !record.Fits(j.ID, 64) {
				return nil, fmt.Errorf("%s.id: %q is not an id", at, j.ID)
			}
			if ids[j.ID] {
				return nil, fmt.Errorf("%s.id: %q is there twice", at, j.ID)
			}
			ids[j.ID] = true
			if (j.Answer != "") != (g.When == Riddle) {
				return nil, fmt.Errorf("%s.answer: a %s has one, and nothing else", at, Riddle)
			}
			lines := []struct{ field, text string }{{"text", j.Text}}
			if j.Answer != "" {
				lines = append(lines, struct{ field, text string }{"answer", j.Answer})
			}
			for _, l := range lines {
				if err := checkLine(l.text); err != nil {
					return nil, fmt.Errorf("%s.%s: %w", at, l.field, err)
				}
				if l.field == "text" && texts[l.text] {
					return nil, fmt.Errorf("%s.text: it is there twice", at)
				}
				texts[l.text] = true
			}
		}
	}
	for _, w := range []string{Riddle, Plain} {
		if book.Group(w, "") == nil {
			return nil, fmt.Errorf("%s: groups: there is no %q", name, w)
		}
	}
	return book, nil
}

// checkLine checks what is said aloud and read: short, whole sentences, with
// no digits, which a voice reads as it likes.
func checkLine(s string) error {
	n := len([]rune(s))
	switch {
	case n == 0 || n > MaxLine:
		return fmt.Errorf("%d letters: 1 to %d are needed", n, MaxLine)
	case strings.TrimSpace(s) != s || strings.Contains(s, "  ") || strings.ContainsFunc(s, unicode.IsControl):
		return fmt.Errorf("%q has a space too many, or a line's end", s)
	case strings.ContainsFunc(s, unicode.IsDigit):
		return fmt.Errorf("%q: write numbers as words", s)
	case !ends(s):
		return fmt.Errorf("%q does not end as a sentence does", s)
	}
	if n := sentences(s); n > maxSentences {
		return fmt.Errorf("%d sentences, and the most is %d", n, maxSentences)
	}
	return nil
}

// sentences counts the sentences of a line: each ends in . ! or ?, with what
// closes a quote, before a space or the end.
func sentences(s string) int {
	n := 0
	for _, w := range strings.Fields(s) {
		if ends(w) {
			n++
		}
	}
	return n
}

// ends says whether a sentence ends where s does.
func ends(s string) bool {
	s = strings.TrimRight(s, `"'`)
	return s != "" && strings.ContainsRune(".!?", rune(s[len(s)-1]))
}

// Built gives the jokes built into the program.
var Built = sync.OnceValue(func() *Book {
	b, err := data.Jokes.ReadFile(File)
	if err != nil {
		panic(err)
	}
	book, err := Read(File, b)
	if err != nil {
		panic(err)
	}
	return book
})
