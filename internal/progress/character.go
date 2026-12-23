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
	// Hand is the weapon type in hand: it gets the weapon XP. It is
	// NoWeapon for a keeper who has none yet (Newcomer).
	Hand    Type
	Weapons [Types]Weapon
	// SparDay is the day (days since 1 January 1970, in the server's
	// time) of the last Sparring XP, and SparXP the Sparring XP gained
	// that day, against Awards.SparDailyCap.
	SparDay int64
	SparXP  int
	// Loadout is each type's skills on the fighting bar (#371): for
	// each of the BarSlots slots (keys 1 to 4), the level of the skill
	// there (1 for the signature skill, else the weapon level that
	// unlocks it), 0 for empty. A weapon has one skill at each of those
	// levels, so a level names a skill, and stays the same skill when
	// skills are added to the data. What the bar shows is worked out
	// from it (combat.Weapon.Bar): a skill not unlocked is left out, and
	// an empty slot takes the next unlocked skill, so all zeroes is the
	// default bar.
	Loadout [Types][BarSlots]uint8
}

// BarSlots is how many skills the fighting bar holds: keys 1 to 4 (#371).
const BarSlots = 4

// Weapon is the keeper's progress with one weapon type. Levels belong to
// the keeper, not to an item.
type Weapon struct {
	Level, XP int
	// Unlocked says that the keeper may hold this type: a quest gave it
	// (#460), or their world is from before quests. A type that is not
	// unlocked is at level 1 with no XP.
	Unlocked bool
	// Twists are the picks that change what the skills do (#477).
	Twists Twists
	// Perks and Mastery below are the picks of before Twists. They work as
	// they did until the Twists are built (#480 to #482). They are kept
	// after that too: a perk picked is a Twist the keeper may pick at once,
	// whatever the level (TwistOpen).
	// Perks are the picks at each perk level: 0 for none yet, 1 or 2 for
	// the first or second perk of that level's pair.
	Perks [Perks]uint8
	//
	// Mastery is the mastery picked: 0 for none yet, or 1 more than its
	// place in the type's Masteries.
	Mastery uint8
}

// Twists are a weapon type's Twists (#477): at each of the four pick
// levels one of two changes to a skill, and at MasteryLevel one mastery.
// A pick may be changed for free.
type Twists struct {
	// Picks are the picks at each pick level (Tuning.PerkLevels): 0 for
	// none yet, 1 or 2 for the first or second of the pair.
	Picks [Perks]uint8
	// Mastery is the mastery picked: 0 for none yet, or 1 more than its
	// place in the type's list.
	Mastery uint8
}

// TwistMastery is the place of the mastery among a type's picks, after the
// four Twists: PickTwist's at.
const TwistMastery = Perks

// New gives the progress of a new keeper who starts with the four basic
// types: level 1 everywhere, and the Sword & Shield in hand.
func New() Character {
	c := Newcomer()
	c.UnlockBasics()
	c.Hand = SwordShield
	return c
}

// Newcomer gives the progress of a new keeper who starts with no weapon at
// all, and gets their first from Pip (#466): level 1 everywhere, nothing
// unlocked and empty hands.
func Newcomer() Character {
	c := Character{Level: 1, Hand: NoWeapon}
	for f := range c.Weapons {
		c.Weapons[f].Level = 1
	}
	return c
}

// UnlockBasics unlocks the four basic types at the levels they have.
func (c *Character) UnlockBasics() {
	for f := range Type(Basics) {
		c.Weapons[f].Unlocked = true
	}
}

// Has says whether the keeper may hold a weapon type.
func (c *Character) Has(f Type) bool { return f.Built() && c.Weapons[f].Unlocked }

// Unlock unlocks a weapon type, as a quest's reward, and says whether it
// was locked. The keeper's first weapon of a type starts at half their
// keeper level, and at least 1, so a new weapon is not a step back.
func (c *Character) Unlock(f Type) bool {
	if !f.Built() || c.Weapons[f].Unlocked {
		return false
	}
	w := &c.Weapons[f]
	w.Unlocked = true
	if half := c.Level / 2; half > w.Level {
		w.Level, w.XP = half, 0
	}
	return true
}

// Gains says what a gain of XP did.
type Gains struct {
	XP int // the XP given: less than asked at the level cap or the Sparring cap
	// KeeperFrom and WeaponFrom are the levels before; the Character has
	// the levels after.
	KeeperFrom, WeaponFrom int
}

// Gain gives xp to the keeper and to the weapon type in hand. Levels
// stop at MaxLevel, and XP with them.
func (c *Character) Gain(t *Tuning, xp int) Gains {
	g := Gains{KeeperFrom: c.Level, WeaponFrom: c.handLevel()}
	if xp <= 0 || c.Level == MaxLevel && g.WeaponFrom == MaxLevel {
		return g
	}
	g.XP = xp
	c.Level, c.XP = up(t.KeeperXP, c.Level, c.XP+xp)
	if c.Has(c.Hand) {
		w := &c.Weapons[c.Hand]
		w.Level, w.XP = up(t.WeaponXP, w.Level, w.XP+xp)
	}
	return g
}

// handLevel gives the level of the weapon type in hand: MaxLevel for empty
// hands and for a weapon lent for a lesson, which gain nothing.
func (c *Character) handLevel() int {
	if !c.Has(c.Hand) {
		return MaxLevel
	}
	return c.Weapons[c.Hand].Level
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
		return Gains{KeeperFrom: c.Level, WeaponFrom: c.handLevel()}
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
	ErrType  = errors.New("progress: no such weapon type")
	ErrPerk  = errors.New("progress: no such perk")
	ErrLevel = errors.New("progress: that level is not reached yet")
)

// PickPerk picks perk choice (1 or 2) of perk level at (0 to Perks-1) for a
// type, in place of the one picked before. The weapon level must have
// reached that perk level. Whether the keeper may change picks now (outside
// a fight and a dungeon) is the server's to say.
func (c *Character) PickPerk(t *Tuning, f Type, at, choice int) error {
	switch {
	case f < 0 || f >= Types:
		return ErrType
	case at < 0 || at >= Perks || choice < 1 || choice > 2:
		return ErrPerk
	case c.Weapons[f].Level < t.PerkLevels[at]:
		return ErrLevel
	}
	c.Weapons[f].Perks[at] = uint8(choice)
	return nil
}

// PickMastery picks mastery choice (1 to the type's Masteries) for a
// type, in place of the one picked before. The weapon level must have
// reached MasteryLevel.
func (c *Character) PickMastery(t *Tuning, f Type, choice int) error {
	switch {
	case f < 0 || f >= Types:
		return ErrType
	case choice < 1 || choice > len(t.Weapons[f].Masteries):
		return ErrPerk
	case c.Weapons[f].Level < t.MasteryLevel:
		return ErrLevel
	}
	c.Weapons[f].Mastery = uint8(choice)
	return nil
}

// TwistOpen says whether a type's pick at a place (0 to Perks-1, or
// TwistMastery) may be made: the type is unlocked, and its level has
// reached the pick's, or the keeper picked an old perk or mastery there,
// which gives the new pick for free.
func (c *Character) TwistOpen(t *Tuning, f Type, at int) bool {
	if !c.Has(f) || at < 0 || at > TwistMastery {
		return false
	}
	w := c.Weapons[f]
	if at == TwistMastery {
		return w.Level >= t.MasteryLevel || w.Mastery != 0
	}
	return w.Level >= t.PerkLevels[at] || w.Perks[at] != 0
}

// PickTwist picks choice of a type's Twists at a place (0 to Perks-1), 1 or
// 2, or its mastery (TwistMastery), 1 to MaxMasteries, in place of the one
// picked before. Whether a type offers that many masteries, and whether the
// keeper may change picks now, is the server's to say.
func (c *Character) PickTwist(t *Tuning, f Type, at, choice int) error {
	most := 2
	if at == TwistMastery {
		most = MaxMasteries
	}
	switch {
	case !f.Built():
		return ErrType
	case at < 0 || at > TwistMastery || choice < 1 || choice > most:
		return ErrPerk
	case !c.TwistOpen(t, f, at):
		return ErrLevel
	}
	if at == TwistMastery {
		c.Weapons[f].Twists.Mastery = uint8(choice)
	} else {
		c.Weapons[f].Twists.Picks[at] = uint8(choice)
	}
	return nil
}

// TwistsDue gives how many of a type's picks, the mastery among them, may
// be made and are not yet.
func (c *Character) TwistsDue(t *Tuning, f Type) int {
	n := 0
	for at := range TwistMastery + 1 {
		if !c.TwistOpen(t, f, at) {
			continue
		}
		if tw := c.Weapons[f].Twists; at == TwistMastery && tw.Mastery == 0 || at < TwistMastery && tw.Picks[at] == 0 {
			n++
		}
	}
	return n
}

// Bonus gives the sum of the picked perks of a type that change stat, as
// a fraction (0.15 is 15% more). A pick at a perk level the weapon level
// is below, as after the tuning moved a perk level up, does not count.
func (c *Character) Bonus(t *Tuning, f Type, stat string) float64 {
	if f < 0 || f >= Types {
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

// Mastered gives the mastery picked for a type, and false when none is
// picked. A record is read without the tuning, so a pick the tuning no
// longer offers (after design took a mastery away) counts as none rather
// than stopping a world from loading.
func (c *Character) Mastered(t *Tuning, f Type) (Mastery, bool) {
	if f < 0 || f >= Types {
		return Mastery{}, false
	}
	m := int(c.Weapons[f].Mastery)
	if m < 1 || m > len(t.Weapons[f].Masteries) || c.Weapons[f].Level < t.MasteryLevel {
		return Mastery{}, false
	}
	return t.Weapons[f].Masteries[m-1], true
}

// PerksDue gives how many perk levels a type's weapon level has reached
// with no perk picked yet: the game says "Pick a perk!" while it is more
// than 0.
func (c *Character) PerksDue(t *Tuning, f Type) int {
	n := 0
	for at, pick := range c.Weapons[f].Perks {
		if pick == 0 && c.Weapons[f].Level >= t.PerkLevels[at] {
			n++
		}
	}
	return n
}

// Record form. A Character is saved and sent as these bytes, after the
// form. Form 2 (#371) adds each type's loadout; a form 1 record is read as
// having the default bar (all zeroes). Form 3 (#461) adds which types are
// unlocked and their Twists, and may hold no weapon in hand. A record of an
// earlier form is read with no type unlocked: the saved world's upgrade
// unlocks the four its keepers have (internal/server/save.go).
const recordForm = 3

// maxXP is the most XP a record may hold at one level: far more than any
// level needs.
const maxXP = 1 << 30

// Append adds the character's record to dst:
//
//	the form, the keeper level, XP and 1 more than the type in hand (0
//	for no weapon), how many types there are, then each: its level, XP, a
//	byte for each perk level's pick, one for the mastery, one for each bar
//	slot's skill level, and (form 3) one that is 1 if it is unlocked, one
//	for each Twist and one for the Twists' mastery; then the Sparring day
//	and XP
//
// Forms 1 and 2 have the type in hand itself, and always 4 types. A record
// of fewer types than the game has is read with the others new, so a new
// type needs no new form. Numbers are unsigned varints.
func (c Character) Append(dst []byte) []byte {
	u := binary.AppendUvarint
	dst = u(dst, recordForm)
	dst = u(u(u(dst, uint64(c.Level)), uint64(c.XP)), uint64(c.Hand+1))
	dst = u(dst, uint64(Types))
	for f, w := range c.Weapons {
		dst = u(u(dst, uint64(w.Level)), uint64(w.XP))
		dst = append(dst, w.Perks[:]...)
		dst = append(dst, w.Mastery)
		dst = append(dst, c.Loadout[f][:]...)
		open := byte(0)
		if w.Unlocked {
			open = 1
		}
		dst = append(append(dst, open), w.Twists.Picks[:]...)
		dst = append(dst, w.Twists.Mastery)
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
	if failed == nil && (form < 1 || form > recordForm) {
		return c, fmt.Errorf("%w: it is form %d, and this reads forms 1 to %d", ErrRecord, form, recordForm)
	}
	c.Level, c.XP = int(num(MaxLevel)), int(num(maxXP))
	held := uint64(Types)
	if form >= 3 {
		c.Hand = Type(num(uint64(Types))) - 1
		held = num(1 << 10)
	} else {
		c.Hand = Type(num(Basics - 1))
		if held = num(1 << 10); failed == nil && held != Basics {
			failed = fmt.Errorf("it has %d weapon types, want %d", held, Basics)
		}
	}
	if failed == nil && held > uint64(Types) {
		failed = fmt.Errorf("it has %d weapon types, and this game has %d", held, Types)
	}
	for f := range c.Weapons {
		w := &c.Weapons[f]
		if uint64(f) >= held {
			w.Level = 1 // a type newer than the record
			continue
		}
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
				failed = fmt.Errorf("weapon type %s has a skill on its bar twice", Type(f).ID())
			}
		}
		if form >= 3 {
			w.Unlocked = small(1) == 1
			for at := range w.Twists.Picks {
				w.Twists.Picks[at] = small(2)
			}
			w.Twists.Mastery = small(MaxMasteries)
		}
		if failed == nil && (w.Level < 1 || w.Level == MaxLevel && w.XP != 0) {
			failed = fmt.Errorf("weapon type %s has level %d with %d XP", Type(f).ID(), w.Level, w.XP)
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
