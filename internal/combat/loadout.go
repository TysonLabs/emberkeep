package combat

import (
	"errors"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The fighting bar's skills (#371, docs/skills.md "The loadout and the
// bar"). A weapon has up to MaxSkills skills, and the bar holds
// progress.BarSlots of them, on keys 1 to 4. The keeper chooses which
// outside a fight; progress.Character.Loadout keeps the choice as skill
// levels (the signature skill as SignatureNumber), and Bar turns it into
// places of the weapon.

// Unlocked says whether skill n (its place from 1) is unlocked at a
// weapon level: the level has reached the skill's.
func (w *Weapon) Unlocked(n, level int) bool {
	return w != nil && n >= 1 && n <= len(w.Skills) && level >= w.Skills[n-1].Level
}

// SignatureNumber is what a kept loadout names a weapon's signature skill
// by. The other skills go by their level, and the first of them has level 1
// already. No skill is of this level: CheckLevels.
const SignatureNumber = progress.MaxLevel

// number gives what a kept loadout names the skill in a place by.
func (w *Weapon) number(n int) uint8 {
	if n == w.Signature {
		return SignatureNumber
	}
	return uint8(w.Skills[n-1].Level)
}

// placeOf gives the place of the skill a loadout names, or 0 for none.
func (w *Weapon) placeOf(number uint8) int {
	for n := 1; n <= len(w.Skills); n++ {
		if number != 0 && w.number(n) == number {
			return n
		}
	}
	return 0
}

// Bar gives the skills on the fighting bar, slot by slot, as places of
// the weapon (0 for an empty slot), at a weapon level and for a kept
// loadout. A kept skill stays in its slot while it is unlocked; one the
// weapon does not have, or not yet, leaves its slot empty. Then each
// unlocked skill not on the bar goes into the first empty slot, in fillOrder.
// So all zeroes give the default, and a new skill goes on the bar by itself
// while there is room; with no room it waits for the keeper.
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
	for _, n := range w.fillOrder(kept) {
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

// fillOrder gives the places of the skills in the order they fill the empty
// slots of a bar: a weapon's signature skill (#606) and then the others by
// level. For a keeper who chose their bar without the signature it comes last:
// they chose, or chose before there was one, so nothing of theirs gives way.
func (w *Weapon) fillOrder(kept [progress.BarSlots]uint8) []int {
	var out []int
	for n := range w.Skills {
		out = append(out, n+1)
	}
	if n := w.Signature; n != 0 && (kept == [progress.BarSlots]uint8{} || slices.Contains(kept[:], SignatureNumber)) {
		out = slices.Insert(out[:n-1], 0, n)
	}
	return out
}

// ToKeyOne gives a bar with skill n on key 1, and what was there in n's old
// slot: a quest's step that asks for a skill has it there (#606).
func ToKeyOne(bar [progress.BarSlots]int, n int) [progress.BarSlots]int {
	if i := slices.Index(bar[:], n); i > 0 {
		bar[i] = bar[0]
	}
	bar[0] = n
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
// slot is empty (0) or names a skill the weapon has and has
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

// Loadout gives a bar as a loadout to keep: each slot's number.
func (w *Weapon) Loadout(bar [progress.BarSlots]int) [progress.BarSlots]uint8 {
	var out [progress.BarSlots]uint8
	for i, n := range bar {
		if n >= 1 && n <= len(w.Skills) {
			out[i] = w.number(n)
		}
	}
	return out
}
