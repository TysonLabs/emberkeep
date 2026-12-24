// Package codex is the game's book of what the player has met: weapons,
// families, enemies, places, building materials and more. Its entries are
// JSON files, one per category, read when the game starts. An entry is
// locked until the player meets what it is about; a locked entry never
// shows its name or its words, and search never finds it.
//
// The design is issue #89. The file format is in docs/codex.md.
package codex

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// SchemaVersion is the version of the file format this package reads.
const SchemaVersion = 1

// How an entry is found. Start means found from the beginning.
const (
	Start      = "start"
	HoldWeapon = "hold_weapon"
	EnterPlace = "enter_place"
	HitEnemy   = "hit_enemy"
	PlaceBlock = "place_block"
	SeeSeason  = "see_season"
	// FindSecret is a secret of the Keep found (#444): a hidden room walked
	// into, or a key taken; the target is the room's or the key's id.
	FindSecret = "find_secret"
	// FindMix is a mix done and LearnEcho an Echo learned (#483, hints.go);
	// the target is the entry's own id. Only the server finds these.
	FindMix   = "find_mix"
	LearnEcho = "learn_echo"
	// QuestOpens is a lasting thing a quest gave (#473): the target is its id
	// in quest.Lasting.
	QuestOpens = "quest_opens"
)

var unlocks = map[string]bool{Start: true, HoldWeapon: true, EnterPlace: true, HitEnemy: true, PlaceBlock: true, SeeSeason: true, FindSecret: true, FindMix: true, LearnEcho: true, QuestOpens: true}

var idForm = regexp.MustCompile(`^[a-z0-9]+(_[a-z0-9]+)*$`)

// Fact is one row of an entry's picture card.
type Fact struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Skill is a skill shown on an entry.
type Skill struct {
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
	Icon string `json:"icon,omitempty"`
}

// Unlock says what finds an entry.
type Unlock struct {
	Type   string `json:"type"`
	Target string `json:"target,omitempty"`
}

// Entry is one page of the Codex.
type Entry struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Icon    string   `json:"icon,omitempty"`
	Art     string   `json:"art,omitempty"`
	Chips   []string `json:"chips,omitempty"`
	Summary string   `json:"summary,omitempty"`
	Body    string   `json:"body"`
	// Struck is an old line that somebody crossed out, shown over the body.
	Struck      string   `json:"struck,omitempty"`
	Facts       []Fact   `json:"facts,omitempty"`
	Skills      []Skill  `json:"skills,omitempty"`
	Unlock      Unlock   `json:"unlock"`
	LockedHint  string   `json:"locked_hint,omitempty"`
	LockedChips []string `json:"locked_chips,omitempty"`
	SeeAlso     []string `json:"see_also,omitempty"`
	Order       int      `json:"order,omitempty"`
	// Mix is what goes into a mix, and Echo whose move an Echo copies
	// (hints.go).
	Mix  *Mix  `json:"mix,omitempty"`
	Echo *Echo `json:"echo,omitempty"`

	Category *Category `json:"-"`
}

// Category is one list of the Codex.
type Category struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Icon    string   `json:"icon,omitempty"`
	Order   int      `json:"order,omitempty"`
	Entries []*Entry `json:"-"`
}

// file is a file of the Codex. dir/ID.json is a category with the entries
// it lists; each file of dir/ID/, if there are any, has more entries for
// that category, and no category of its own, so that what is built apart
// (a weapon, a mix) is a page of its own file (#469).
type file struct {
	Version  int       `json:"$schema_version"`
	Category *Category `json:"category"`
	Entries  []*Entry  `json:"entries"`
}

// Book is the whole Codex.
type Book struct {
	// Categories that have entries, in their order.
	Categories []*Category
	byID       map[string]*Entry
}

// Load reads every .json file in a folder of a file system, and in the
// folders in it: weapons/bow.json has entries of weapons.json's category. A file or an
// entry that is wrong is left out, and why is in the errors: the rest of
// the Codex still loads.
func Load(files fs.FS, dir string) (*Book, []error) {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	names, err := fs.Glob(files, path.Join(dir, "*.json"))
	if err != nil {
		return &Book{byID: map[string]*Entry{}}, []error{err}
	}
	more, err := fs.Glob(files, path.Join(dir, "*", "*.json"))
	if err != nil {
		return &Book{byID: map[string]*Entry{}}, []error{err}
	}
	sort.Strings(names)
	sort.Strings(more)
	b := &Book{byID: map[string]*Entry{}}
	cats := map[string]*Category{}
	read := func(name string) *file {
		data, err := fs.ReadFile(files, name)
		if err == nil {
			_, err = strictjson.Version(data, SchemaVersion)
		}
		var f file
		if err == nil {
			err = json.Unmarshal(data, &f)
		}
		if err != nil {
			bad("%s: %v", name, err)
			return nil
		}
		return &f
	}
	put := func(name string, c *Category, entries []*Entry) {
		for i, e := range entries {
			if e == nil {
				bad("%s: entry %d is empty", name, i+1)
				continue
			}
			if why := e.wrong(); why != "" {
				bad("%s: entry %q: %s", name, e.ID, why)
				continue
			}
			if b.byID[e.ID] != nil {
				bad("%s: entry %q: the id is used twice", name, e.ID)
				continue
			}
			e.Category = c
			b.byID[e.ID] = e
			c.Entries = append(c.Entries, e)
		}
	}
	for _, name := range names {
		f := read(name)
		if f == nil {
			continue
		}
		c := f.Category
		switch {
		case c == nil || !idForm.MatchString(c.ID) || strings.TrimSpace(c.Name) == "":
			bad("%s: the category needs an id in snake_case and a name", name)
			continue
		case cats[c.ID] != nil:
			bad("%s: category %q is in another file too", name, c.ID)
			continue
		}
		cats[c.ID] = c
		put(name, c, f.Entries)
		b.Categories = append(b.Categories, c)
	}
	for _, name := range more {
		f := read(name)
		if f == nil {
			continue
		}
		in := path.Base(path.Dir(name))
		switch c := cats[in]; {
		case c == nil:
			bad("%s: no file has a category %q for the folder", name, in)
		case f.Category != nil:
			bad("%s: its category is the folder's: leave it out", name)
		default:
			put(name, c, f.Entries)
		}
	}
	// An entry that points at one that is not there is left out. Leaving
	// one out can leave another pointing nowhere, so go round until none do.
	for gone := true; gone; {
		gone = false
		for _, c := range b.Categories {
			kept := c.Entries[:0]
			for _, e := range c.Entries {
				if to := b.missing(e); to != "" {
					bad("entry %q: see_also %q is not in the Codex", e.ID, to)
					delete(b.byID, e.ID)
					gone = true
					continue
				}
				kept = append(kept, e)
			}
			c.Entries = kept
		}
	}
	shown := b.Categories[:0]
	for _, c := range b.Categories {
		sort.SliceStable(c.Entries, func(i, j int) bool {
			if c.Entries[i].Order != c.Entries[j].Order {
				return c.Entries[i].Order < c.Entries[j].Order
			}
			return c.Entries[i].Name < c.Entries[j].Name
		})
		if len(c.Entries) > 0 { // a category with no entries is hidden
			shown = append(shown, c)
		}
	}
	sort.SliceStable(shown, func(i, j int) bool { return shown[i].Order < shown[j].Order })
	b.Categories = shown
	return b, errs
}

// wrong says what is wrong with an entry on its own, or "".
func (e *Entry) wrong() string {
	switch {
	case !idForm.MatchString(e.ID):
		return "the id must be snake_case"
	case strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.Body) == "":
		return "name and body are needed"
	case !unlocks[e.Unlock.Type]:
		return fmt.Sprintf("unlock type %q is not known", e.Unlock.Type)
	case e.Unlock.Type != Start && e.Unlock.Target == "":
		return "the unlock needs a target"
	}
	return e.wrongHint()
}

// missing gives an entry's first see_also that is not in the book, or "".
func (b *Book) missing(e *Entry) string {
	for _, id := range e.SeeAlso {
		if b.byID[id] == nil {
			return id
		}
	}
	return ""
}

// Index gives where an entry is in its category, from 0, or -1.
func (e *Entry) Index() int {
	if e.Category == nil {
		return -1
	}
	for i, o := range e.Category.Entries {
		if o == e {
			return i
		}
	}
	return -1
}

// Entry gives the entry with an id, or nil.
func (b *Book) Entry(id string) *Entry { return b.byID[id] }

// Found is the entries one player has found, by id.
type Found map[string]bool

// Begin finds the entries every player has from the start.
func (b *Book) Begin(f Found) []*Entry { return b.Meet(f, Start, "") }

// Meet finds every entry that meeting something of a kind finds, and gives
// the ones that were not found before.
func (b *Book) Meet(f Found, kind, target string) []*Entry {
	var met []*Entry
	for _, c := range b.Categories {
		for _, e := range c.Entries {
			if e.Unlock.Type == kind && (kind == Start || e.Unlock.Target == target) && !f[e.ID] {
				f[e.ID] = true
				met = append(met, e)
			}
		}
	}
	return met
}

// Count gives how many entries of a category are found, and how many
// there are.
func (c *Category) Count(f Found) (found, total int) {
	for _, e := range c.Entries {
		if f[e.ID] {
			found++
		}
	}
	return found, len(c.Entries)
}

// Search gives the found entries whose name, chips, summary or words hold
// the text, whatever its capitals, in the Codex's order. A locked entry is
// never given. Empty text finds nothing.
func (b *Book) Search(f Found, text string) []*Entry {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return nil
	}
	var out []*Entry
	for _, c := range b.Categories {
		for _, e := range c.Entries {
			if !f[e.ID] {
				continue
			}
			hay := strings.ToLower(strings.Join(append([]string{e.Name, e.Summary, e.Body}, e.Chips...), "\n"))
			if strings.Contains(hay, text) {
				out = append(out, e)
			}
		}
	}
	return out
}
