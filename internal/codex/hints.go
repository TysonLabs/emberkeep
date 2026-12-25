package codex

import (
	"fmt"
	"strings"
)

// The mixes and the Echoes (#483): entries that show what they are about
// before they are found, as black shapes and a riddle. Nothing is totally
// secret. Which of them this game has is package hints'.

// Mix is what goes into a mix: put Second through First.
type Mix struct {
	First  Half `json:"first"`
	Second Half `json:"second"`
}

// Half is one side of a mix: a weapon type, and its skills any of which
// will do. The first is the one the entry shows. "basic" is the weapon's
// basic attack.
type Half struct {
	Weapon string   `json:"weapon"`
	Skills []string `json:"skills"`
}

// Basic names a weapon's basic attack in a Half.
const Basic = "basic"

// Echo is whose move an Echo copies: a creature, by its folder.
type Echo struct {
	Creature string `json:"creature"`
}

// Hinted says whether an entry shows shapes and a riddle while it is not
// found: a mix or an Echo.
func (e *Entry) Hinted() bool { return e.Mix != nil || e.Echo != nil }

// wrongHint says what is wrong with what a mix or an Echo needs, or "".
func (e *Entry) wrongHint() string {
	mix, echo := e.Unlock.Type == FindMix, e.Unlock.Type == LearnEcho
	switch {
	case mix != (e.Mix != nil):
		return fmt.Sprintf("a mix needs both \"mix\" and the unlock %q", FindMix)
	case echo != (e.Echo != nil):
		return fmt.Sprintf("an Echo needs both \"echo\" and the unlock %q", LearnEcho)
	case !mix && !echo:
		return ""
	case e.Unlock.Target != e.ID:
		return "the unlock's target must be the entry's own id"
	case strings.TrimSpace(e.LockedHint) == "":
		return "it needs a riddle in locked_hint"
	case echo:
		if !idForm.MatchString(e.Echo.Creature) {
			return "echo.creature must be snake_case"
		}
		return ""
	}
	for _, h := range []Half{e.Mix.First, e.Mix.Second} {
		if !idForm.MatchString(h.Weapon) || len(h.Skills) == 0 {
			return "each half of a mix needs a weapon and its skills"
		}
		for _, s := range h.Skills {
			if !idForm.MatchString(s) {
				return fmt.Sprintf("the skill %q of a mix must be snake_case", s)
			}
		}
	}
	return ""
}

// Without gives the book without the categories that out names. It shares the
// entries and the other categories with b, which it does not change.
func (b *Book) Without(out func(*Category) bool) *Book {
	n := &Book{byID: map[string]*Entry{}}
	for _, c := range b.Categories {
		if out(c) {
			continue
		}
		n.Categories = append(n.Categories, c)
		for _, e := range c.Entries {
			n.byID[e.ID] = e
		}
	}
	return n
}

// Drop leaves out the entries that out names, and the categories that
// then have none.
func (b *Book) Drop(out func(*Entry) bool) {
	var shown []*Category
	for _, c := range b.Categories {
		var kept []*Entry
		for _, e := range c.Entries {
			if out(e) {
				delete(b.byID, e.ID)
				continue
			}
			kept = append(kept, e)
		}
		if c.Entries = kept; len(kept) > 0 {
			shown = append(shown, c)
		}
	}
	b.Categories = shown
}
