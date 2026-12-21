package progress

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Character is one keeper's progress. The zero Character is not one: a
// new keeper is New().
type Character struct {
	// Level is the keeper level, 1 to MaxLevel, and XP the XP gained
	// toward the next. At MaxLevel XP is 0 and stays 0.
	Level, XP int
	// Hand is the weapon family in hand: it gets the weapon XP.
	Hand    Family
	Weapons [Families]Weapon
	// SparDay is the day (days since 1 January 1970, in the server's
	// time) of the last Sparring XP, and SparXP the Sparring XP gained
	// that day, against Awards.SparDailyCap.
	SparDay int64
	SparXP  int
	// Loadout is each family's skills on the fighting bar (#371): for
	// each of the BarSlots slots (keys 1 to 4), the level of the skill
	// there (1 for the signature skill, else the weapon level that
	// unlocks it), 0 for empty. A weapon has one skill at each of those
	// levels, so a level names a skill, and stays the same skill when
	// skills are added to the data. What the bar shows is worked out
	// from it (combat.Weapon.Bar): a skill not unlocked is left out, and
	// an empty slot takes the next unlocked skill, so all zeroes is the
	// default bar.
	Loadout [Families][BarSlots]uint8
}

// BarSlots is how many skills the fighting bar holds: keys 1 to 4 (#371).
const BarSlots = 4

// Weapon is the keeper's progress with one weapon family. Levels belong to
// the keeper, not to an item.
type Weapon struct {
	Level, XP int
	// Perks are the picks at each perk level: 0 for none yet, 1 or 2 for
	// the first or second perk of that level's pair.
	Perks [Perks]uint8
	// Mastery is the mastery picked: 0 for none yet, or 1 more than its
	// place in the family's Masteries.
	Mastery uint8
}

// New gives a new keeper's progress: level 1 everywhere, with the starting
// Sword & Shield in hand.
func New() Character {
	c := Character{Level: 1, Hand: SwordShield}
	for f := range c.Weapons {
		c.Weapons[f].Level = 1
	}
	return c
}

// Gains says what a gain of XP did.
type Gains struct {
	XP int // the XP given: less than asked at the level cap or the Sparring cap
	// KeeperFrom and WeaponFrom are the levels before; the Character has
	// the levels after.
	KeeperFrom, WeaponFrom int
}

// Gain gives xp to the keeper and to the weapon family in hand. Levels
// stop at MaxLevel, and XP with them.
func (c *Character) Gain(t *Tuning, xp int) Gains {
	g := Gains{KeeperFrom: c.Level, WeaponFrom: c.Weapons[c.Hand].Level}
	if xp <= 0 || c.Level == MaxLevel && g.WeaponFrom == MaxLevel {
		return g
	}
	g.XP = xp
	c.Level, c.XP = up(t.KeeperXP, c.Level, c.XP+xp)
	w := &c.Weapons[c.Hand]
	w.Level, w.XP = up(t.WeaponXP, w.Level, w.XP+xp)
	return g
}

// SparGain gives the XP of one Sparring creature defeated on a day, within
// the day's cap.
func (c *Character) SparGain(t *Tuning, day int64) Gains {
	xpToday := c.SparXP
	if c.SparDay != day {
		xpToday = 0
	}
	xp := min(t.Awards.SparEnemy, t.Awards.SparDailyCap-xpToday)
	if xp <= 0 {
		return Gains{KeeperFrom: c.Level, WeaponFrom: c.Weapons[c.Hand].Level}
	}
	g := c.Gain(t, xp)
	if g.Changed() {
		c.SparDay, c.SparXP = day, xpToday+g.XP
	}
	return g
}

// up moves a level up while its XP is enough for the next.
func up(next [MaxLevel - 1]int, level, xp int) (int, int) {
	for level < MaxLevel && xp >= next[level-1] {
		xp -= next[level-1]
		level++
	}
	if level >= MaxLevel {
		return MaxLevel, 0
	}
	return level, xp
}

// Changed reports whether a gain changed anything to tell the keeper.
func (g Gains) Changed() bool { return g.XP > 0 }

// Errors that the picks give.
var (
	ErrFamily = errors.New("progress: no such weapon family")
	ErrPerk   = errors.New("progress: no such perk")
	ErrLevel  = errors.New("progress: that level is not reached yet")
)

// PickPerk picks perk choice (1 or 2) of perk level at (0 to Perks-1) for a
// family, in place of the one picked before. The weapon level must have
// reached that perk level. Whether the keeper may change picks now (outside
// a fight and a dungeon) is the server's to say.
func (c *Character) PickPerk(t *Tuning, f Family, at, choice int) error {
	switch {
	case f < 0 || f >= Families:
		return ErrFamily
	case at < 0 || at >= Perks || choice < 1 || choice > 2:
		return ErrPerk
	case c.Weapons[f].Level < t.PerkLevels[at]:
		return ErrLevel
	}
	c.Weapons[f].Perks[at] = uint8(choice)
	return nil
}

// PickMastery picks mastery choice (1 to the family's Masteries) for a
// family, in place of the one picked before. The weapon level must have
// reached MasteryLevel.
func (c *Character) PickMastery(t *Tuning, f Family, choice int) error {
	switch {
	case f < 0 || f >= Families:
		return ErrFamily
	case choice < 1 || choice > len(t.Weapons[f].Masteries):
		return ErrPerk
	case c.Weapons[f].Level < t.MasteryLevel:
		return ErrLevel
	}
	c.Weapons[f].Mastery = uint8(choice)
	return nil
}

// Bonus gives the sum of the picked perks of a family that change stat, as
// a fraction (0.15 is 15% more). A pick at a perk level the weapon level
// is below, as after the tuning moved a perk level up, does not count.
func (c *Character) Bonus(t *Tuning, f Family, stat string) float64 {
	if f < 0 || f >= Families {
		return 0
	}
	w := c.Weapons[f]
	sum := 0.0
	for at, pick := range w.Perks {
		if pick == 0 || w.Level < t.PerkLevels[at] {
			continue
		}
		if p := t.Weapons[f].Perks[at][pick-1]; p.Stat == stat {
			sum += p.Amount
		}
	}
	return sum
}

// Mastered gives the mastery picked for a family, and false when none is
// picked. A record is read without the tuning, so a pick the tuning no
// longer offers (after design took a mastery away) counts as none rather
// than stopping a world from loading.
func (c *Character) Mastered(t *Tuning, f Family) (Mastery, bool) {
	if f < 0 || f >= Families {
		return Mastery{}, false
	}
	m := int(c.Weapons[f].Mastery)
	if m < 1 || m > len(t.Weapons[f].Masteries) || c.Weapons[f].Level < t.MasteryLevel {
		return Mastery{}, false
	}
	return t.Weapons[f].Masteries[m-1], true
}

// PerksDue gives how many perk levels a family's weapon level has reached
// with no perk picked yet: the game says "Pick a perk!" while it is more
// than 0.
func (c *Character) PerksDue(t *Tuning, f Family) int {
	n := 0
	for at, pick := range c.Weapons[f].Perks {
		if pick == 0 && c.Weapons[f].Level >= t.PerkLevels[at] {
			n++
		}
	}
	return n
}

// Record form. A Character is saved and sent as these bytes, after the
// form. Form 2 (#371) adds each family's loadout; a form 1 record is
// read as having the default bar (all zeroes).
const recordForm = 2

// maxXP is the most XP a record may hold at one level: far more than any
// level needs.
const maxXP = 1 << 30

// Append adds the character's record to dst:
//
//	the form, the keeper level, XP and the family in hand, how many
//	families there are, then each: its level, XP, a byte for each perk
//	level's pick, one for the mastery and (form 2) one for each bar
//	slot's skill level; then the Sparring day and XP
//
// Numbers are unsigned varints.
func (c Character) Append(dst []byte) []byte {
	u := binary.AppendUvarint
	dst = u(dst, recordForm)
	dst = u(u(u(dst, uint64(c.Level)), uint64(c.XP)), uint64(c.Hand))
	dst = u(dst, uint64(Families))
	for f, w := range c.Weapons {
		dst = u(u(dst, uint64(w.Level)), uint64(w.XP))
		dst = append(dst, w.Perks[:]...)
		dst = append(dst, w.Mastery)
		dst = append(dst, c.Loadout[f][:]...)
	}
	return u(u(dst, uint64(c.SparDay)), uint64(c.SparXP))
}

// distinct says whether no skill is in two slots of a loadout.
func distinct(slots [BarSlots]uint8) bool {
	for i, a := range slots {
		for _, b := range slots[i+1:] {
			if a != 0 && a == b {
				return false
			}
		}
	}
	return true
}

// ErrRecord is wrapped by every error about a record's bytes.
var ErrRecord = errors.New("progress: not a character record")

// ReadRecord reads a record that Append wrote. It trusts nothing in it:
// levels, XP and picks out of range, a short record and bytes after it are
// refused.
func ReadRecord(b []byte) (Character, error) {
	var failed error
	num := func(most uint64) uint64 {
		v, n := binary.Uvarint(b)
		if n <= 0 || v > most {
			if failed == nil {
				failed = errors.New("a number is missing or too big")
			}
			return 0
		}
		b = b[n:]
		return v
	}
	small := func(most uint8) uint8 {
		if len(b) == 0 || b[0] > most {
			if failed == nil {
				failed = errors.New("a pick is missing or not one")
			}
			return 0
		}
		v := b[0]
		b = b[1:]
		return v
	}
	var c Character
	form := num(1 << 20)
	if failed == nil && form != 1 && form != recordForm {
		return c, fmt.Errorf("%w: it is form %d, and this reads forms 1 and %d", ErrRecord, form, recordForm)
	}
	c.Level, c.XP = int(num(MaxLevel)), int(num(maxXP))
	c.Hand = Family(num(uint64(Families - 1)))
	if n := num(1 << 10); failed == nil && n != uint64(Families) {
		failed = fmt.Errorf("it has %d weapon families, want %d", n, Families)
	}
	for f := range c.Weapons {
		w := &c.Weapons[f]
		w.Level, w.XP = int(num(MaxLevel)), int(num(maxXP))
		for at := range w.Perks {
			w.Perks[at] = small(2)
		}
		w.Mastery = small(MaxMasteries)
		if form >= 2 {
			for at := range c.Loadout[f] {
				c.Loadout[f][at] = small(MaxLevel)
			}
			if failed == nil && !distinct(c.Loadout[f]) {
				failed = fmt.Errorf("weapon family %s has a skill on its bar twice", Family(f).ID())
			}
		}
		if failed == nil && (w.Level < 1 || w.Level == MaxLevel && w.XP != 0) {
			failed = fmt.Errorf("weapon family %s has level %d with %d XP", Family(f).ID(), w.Level, w.XP)
		}
	}
	c.SparDay, c.SparXP = int64(num(1<<40)), int(num(maxXP))
	switch {
	case failed != nil:
	case c.Level < 1 || c.Level == MaxLevel && c.XP != 0:
		failed = fmt.Errorf("the keeper has level %d with %d XP", c.Level, c.XP)
	case len(b) != 0:
		failed = fmt.Errorf("it has %d bytes after its end", len(b))
	}
	if failed != nil {
		return Character{}, fmt.Errorf("%w: %v", ErrRecord, failed)
	}
	return c, nil
}
