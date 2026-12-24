// Package hints is the Codex as the game has it (#483): the data files'
// entries, but for a mix that is not built, or needs a weapon or a skill that is not,
// and which skills go into a mix. The game and the server read the same one.
package hints

import (
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Load reads the game's Codex, with what was wrong in it. A mix that needs
// what is not built yet, or has a page and no rules (data/weapons/mixes), is
// left out without a word: nobody is told to look for what cannot be found.
func Load() (*codex.Book, []error) {
	b, errs := codex.Load(data.Codex, "codex")
	b.Drop(func(e *codex.Entry) bool {
		return e.Mix != nil && (combat.BuiltMixes().Of(e.ID) == nil || Skill(e.Mix.First) == nil || Skill(e.Mix.Second) == nil)
	})
	return b, errs
}

// Book is Load's book, read once. Do not change it.
var Book = sync.OnceValue(func() *codex.Book { b, _ := Load(); return b })

// skill gives a weapon's skill by its id, or codex.Basic, or nil.
func skill(weapon, id string) *combat.Skill {
	f, ok := progress.TypeByID(weapon)
	if !ok || !f.Built() {
		return nil
	}
	w := combat.Of(f)
	if id == codex.Basic {
		return &w.Basic
	}
	for i := range w.Skills {
		if w.Skills[i].ID == id {
			return &w.Skills[i]
		}
	}
	return nil
}

// Skill gives the skill a half of a mix shows, or nil when it is not built.
func Skill(h codex.Half) *combat.Skill {
	if len(h.Skills) == 0 {
		return nil
	}
	return skill(h.Weapon, h.Skills[0])
}

// SkillID is how codex.Known.Half names a skill: fire_staff_fireball. n is
// its place in the weapon, 0 for the basic attack. "" is no skill.
func SkillID(f progress.Type, n int) string {
	if !f.Built() {
		return ""
	}
	k := combat.Of(f).Pick(n)
	switch {
	case k == nil:
		return ""
	case n == 0:
		return f.ID() + "_" + codex.Basic
	}
	return f.ID() + "_" + k.ID
}

// mixed holds the SkillID of every skill that goes into a mix, those of
// the mixes that are not in the game yet too: what a keeper has seen counts
// on the day such a mix comes.
var mixed = sync.OnceValue(func() map[string]bool {
	b, _ := codex.Load(data.Codex, "codex")
	m := map[string]bool{}
	for _, c := range b.Categories {
		for _, e := range c.Entries {
			if e.Mix == nil {
				continue
			}
			for _, h := range []codex.Half{e.Mix.First, e.Mix.Second} {
				for _, s := range h.Skills {
					m[h.Weapon+"_"+s] = true
				}
			}
		}
	}
	return m
})

// InMix gives a skill's SkillID, and whether it goes into any mix.
func InMix(f progress.Type, n int) (string, bool) {
	id := SkillID(f, n)
	return id, id != "" && mixed()[id]
}

// Seen says whether a keeper has seen a half of a mix: any of its skills.
func Seen(k codex.Known, h codex.Half) bool {
	for _, s := range h.Skills {
		for _, seen := range k.Half {
			if seen == h.Weapon+"_"+s {
				return true
			}
		}
	}
	return false
}
