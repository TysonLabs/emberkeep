package combat

import (
	"errors"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The fighting bar's skills (#371, docs/skills.md "The loadout and the
// bar"). A weapon has up to MaxSkills skills, and the bar holds
// progress.BarSlots of them, on keys 1 to 4. The keeper chooses which
// outside a fight; progress.Character.Loadout keeps the choice as skill
// levels, and Bar turns it into places of the weapon.

// Unlocked says whether skill n (its place from 1) is unlocked at a
// weapon level: the level has reached the skill's.
func (w *Weapon) Unlocked(n, level int) bool {
	return w != nil && n >= 1 && n <= len(w.Skills) && level >= w.Skills[n-1].Level
}

// placeOf gives the place of the skill a loadout names by its level, or 0
// for none.
func (w *Weapon) placeOf(level uint8) int {
	for i, s := range w.Skills {
		if level != 0 && s.Level == int(level) {
			return i + 1
		}
	}
	return 0
}

// Bar gives the skills on the fighting bar, slot by slot, as places of
// the weapon (0 for an empty slot), at a weapon level and for a kept
// loadout. A kept skill stays in its slot while it is unlocked; one the
// weapon does not have, or not yet, leaves its slot empty. Then each
// unlocked skill not on the bar, in level order, goes into the first
// empty slot. So all zeroes give the default (the first four skills
// unlocked), and a new skill goes on the bar by itself while there is
// room; with no room (the fifth, at level 8) it waits for the keeper.
func (w *Weapon) Bar(level int, kept [progress.BarSlots]uint8) [progress.BarSlots]int {
	var bar [progress.BarSlots]int
	if w == nil {
		return bar
	}
	on := map[int]bool{}
	for i, l := range kept {
		if n := w.placeOf(l); n != 0 && w.Unlocked(n, level) && !on[n] {
			bar[i], on[n] = n, true
		}
	}
	for n := 1; n <= len(w.Skills); n++ {
		if on[n] || !w.Unlocked(n, level) {
			continue
		}
		for i := range bar {
			if bar[i] == 0 {
				bar[i], on[n] = n, true
				break
			}
		}
	}
	return bar
}

// OnBar says whether skill n (its place from 1) is on the fighting bar, as
// Bar gives it: the server refuses a strike of any other skill.
func (w *Weapon) OnBar(n, level int, kept [progress.BarSlots]uint8) bool {
	for _, b := range w.Bar(level, kept) {
		if n >= 1 && b == n {
			return true
		}
	}
	return false
}

// Errors of a loadout asked for (CheckLoadout).
var (
	ErrNoSkill    = errors.New("combat: the weapon has no skill at that level")
	ErrLocked     = errors.New("combat: that skill is not unlocked yet")
	ErrSkillTwice = errors.New("combat: a skill is on the bar twice")
)

// CheckLoadout says whether a loadout may be kept at a weapon level: each
// slot is empty (0) or names, by its level, a skill the weapon has and has
// unlocked, and no skill is in two slots.
func (w *Weapon) CheckLoadout(level int, slots [progress.BarSlots]uint8) error {
	for i, l := range slots {
		if l == 0 {
			continue
		}
		n := w.placeOf(l)
		switch {
		case n == 0:
			return ErrNoSkill
		case !w.Unlocked(n, level):
			return ErrLocked
		}
		for _, o := range slots[i+1:] {
			if o == l {
				return ErrSkillTwice
			}
		}
	}
	return nil
}

// Loadout gives a bar as a loadout to keep: each slot's skill level.
func (w *Weapon) Loadout(bar [progress.BarSlots]int) [progress.BarSlots]uint8 {
	var out [progress.BarSlots]uint8
	for i, n := range bar {
		if n >= 1 && n <= len(w.Skills) {
			out[i] = uint8(w.Skills[n-1].Level)
		}
	}
	return out
}
