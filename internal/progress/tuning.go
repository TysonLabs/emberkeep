// Package progress is a keeper's saved progress in Season 1 (#322): their
// keeper level and XP, each weapon family's level and XP, the perks and
// the mastery they picked. The rules come from data/progress/progress.json
// (File): how much XP each level needs, what each kind of win gives, at
// which levels perks and the mastery are picked, and what each perk is.
// Design tunes them without code; the playground's -validate checks the
// file. The format is in docs/tooling.md.
//
// The server keeps a Character for each player and saves it with the
// world (internal/server/save.go, form 6). The game is told it in a
// proto.Progress. Levels and picks are worked out here only, so the
// server and the game agree.
//
// It does not use the graphics library.
package progress

import (
	"fmt"
	"math"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the tuning is, in the data folder.
const File = "progress/progress.json"

// version is the version of progress.json this code reads.
const version = 1

// MaxLevel is the highest keeper level and weapon level in Season 1.
const MaxLevel = 10

// BaseHealth is a keeper's most health at keeper level 1 with no gear: the
// server's and the game's one number for it. Levels and gear add to it
// (gear.Tuning.Might).
const BaseHealth = 100

// Perks is how many perk levels a weapon family has: 3, 5, 7 and 9 to
// start with. At each the keeper picks one of two.
const Perks = 4

// Family is a starter weapon family (#321). Its number is saved: add new
// families at the end.
type Family int

const (
	SwordShield Family = iota
	Bow
	FireStaff
	EmberCenser
	// Families is how many there are.
	Families
)

// familyIDs are the families' ids in the data file, in Family order.
var familyIDs = [Families]string{"sword_shield", "bow", "fire_staff", "ember_censer"}

// ID gives a family's id, as the data file names it.
func (f Family) ID() string {
	if f < 0 || f >= Families {
		return fmt.Sprintf("family(%d)", int(f))
	}
	return familyIDs[f]
}

// Tuning is a progress.json as it is read. It is never changed once read.
type Tuning struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	// KeeperXP and WeaponXP are the XP from each level to the next: from
	// 1 to 2 first, from 9 to 10 last.
	KeeperXP [MaxLevel - 1]int `json:"keeper_xp_to_next"`
	WeaponXP [MaxLevel - 1]int `json:"weapon_xp_to_next"`
	Awards   Awards            `json:"awards"`
	// SkillLevels are the weapon levels that bring a new skill. Season 1
	// shows them as coming soon (#322 item 4).
	SkillLevels [4]int `json:"skill_levels"`
	// PerkLevels are the weapon levels at which a perk is picked.
	PerkLevels [Perks]int `json:"perk_levels"`
	// MasteryLevel is the weapon level at which the mastery is picked.
	MasteryLevel int `json:"mastery_level"`
	// Power is what each level gives (#367 part 1).
	Power   Power          `json:"level_power"`
	Weapons [Families]Kind `json:"weapons"`
}

// Power is what levels give a keeper (#367 part 1), for each level above
// 1. Weapon levels stay the larger part of a keeper's power
// (docs/design.md): WeaponHarm is the harm the weapon family in hand adds
// per weapon level, as a fraction (0.06 is 6% more). The keeper level
// gives health and a small bonus whatever the weapon: KeeperHealth is the
// most health it adds per keeper level, and KeeperHarm the harm, as a
// fraction. Healing is not made more: a ring's few points a tick would
// round the bonus away.
//
// An enemy has a level too (#367 part 2). A keeper whose keeper level is
// below it does less harm to it: Below less for each level between them,
// never less than Least of the harm. It is a soft gate, not a lock.
type Power struct {
	WeaponHarm   float64 `json:"weapon_harm"`
	KeeperHarm   float64 `json:"keeper_harm"`
	KeeperHealth int     `json:"keeper_health"`
	Below        float64 `json:"below_enemy"`
	Least        float64 `json:"least_harm"`
}

// Most bounds of Power, so a slip in the file cannot make a keeper
// unbeatable.
const (
	maxWeaponHarm   = 0.25
	maxKeeperHarm   = 0.1
	maxKeeperHealth = 50
	maxBelow        = 0.5
	minLeast        = 0.05
)

// above gives how many levels a level is above 1, held to 0 to
// MaxLevel-1.
func above(level int) float64 { return float64(min(max(level, 1), MaxLevel) - 1) }

// Harm gives how many times its harm a keeper's blow with a weapon family
// does for their levels: 1 at level 1 of both. The weapon level and the
// keeper level add, so a level 10 keeper with a level 10 weapon does
// 1 + 9×weapon_harm + 9×keeper_harm times the harm.
func (t *Tuning) Harm(c Character, f Family) float64 {
	w := 1
	if f >= 0 && f < Families {
		w = c.Weapons[f].Level
	}
	return 1 + t.Power.WeaponHarm*above(w) + t.Power.KeeperHarm*above(c.Level)
}

// Heal gives how many times its heals and wards a keeper's skill with a
// weapon family gives for their levels (#371, S3; the decision on #367):
// the weapon level adds weapon_harm a level, as for harm, and the keeper
// level adds nothing, so a level 10 weapon heals 1 + 9×weapon_harm times.
func (t *Tuning) Heal(c Character, f Family) float64 {
	w := 1
	if f >= 0 && f < Families {
		w = c.Weapons[f].Level
	}
	return 1 + t.Power.WeaponHarm*above(w)
}

// Against gives the share of their harm a keeper of a keeper level does
// to an enemy of a level (#367 part 2): 1 at or above its level, Below
// less for each level under it, and never less than Least. An enemy of
// level 0 has no level (the dummy).
func (t *Tuning) Against(keeper, enemy int) float64 {
	under := enemy - min(max(keeper, 1), MaxLevel)
	if enemy <= 0 || under <= 0 {
		return 1
	}
	return max(t.Power.Least, 1-t.Power.Below*float64(under))
}

// Health gives the most health a keeper level adds.
func (t *Tuning) Health(level int) int {
	return t.Power.KeeperHealth * int(above(level))
}

// Awards is the XP each kind of win gives, to the keeper and to the
// weapon family in hand.
type Awards struct {
	Enemy        int `json:"enemy"`         // a dungeon enemy defeated
	Chest        int `json:"chest"`         // a chest opened
	DungeonClear int `json:"dungeon_clear"` // a dungeon cleared
	Boss         int `json:"boss"`          // the Nature Elemental beaten
	// SparEnemy is what a Sparring creature defeated gives, and
	// SparDailyCap the most Sparring gives a keeper in a day, so it is
	// practice rather than the grind (#322 open question 2).
	SparEnemy    int `json:"spar_enemy"`
	SparDailyCap int `json:"spar_daily_cap"`
	// DailyFirstClear is the extra XP a keeper's first clear of each
	// dungeon on a day gives (#367 part 4), on top of DungeonClear. The
	// day is the server's own (Server.today), as for SparDailyCap.
	DailyFirstClear int `json:"daily_first_clear"`
}

// Kind is one weapon family's perks and masteries.
type Kind struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Perks are the two perks offered at each perk level, in the order of
	// PerkLevels.
	Perks [Perks][2]Perk `json:"perks"`
	// Masteries are the skills that may be mastered at MasteryLevel.
	Masteries []Mastery `json:"masteries"`
}

// Perk is a small lasting bonus (#322 item 5). Stat names what it changes
// and Amount by how much, as a fraction: 0.15 is 15% more, -0.15 is 15%
// less (a shorter wait).
type Perk struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Line   string  `json:"line"`
	Stat   string  `json:"stat"`
	Amount float64 `json:"amount"`
}

// Mastery is a stronger form of one skill, picked at MasteryLevel.
type Mastery struct {
	Skill string `json:"skill"`
	Name  string `json:"name"`
	Line  string `json:"line"`
}

// Read reads a progress.json. name is the file's name, for messages.
func Read(name string, b []byte) (*Tuning, error) {
	t, err := read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t, nil
}

func read(b []byte) (*Tuning, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	t := new(Tuning)
	if err := strictjson.Decode(b, t); err != nil {
		return nil, err
	}
	return t, t.check()
}

// check checks what a type cannot: ranges, order and names.
func (t *Tuning) check() error {
	for i, xp := range t.KeeperXP {
		if xp < 1 || xp > 1e6 {
			return fmt.Errorf("keeper_xp_to_next[%d]: %d is not from 1 to 1000000", i+1, xp)
		}
	}
	for i, xp := range t.WeaponXP {
		if xp < 1 || xp > 1e6 {
			return fmt.Errorf("weapon_xp_to_next[%d]: %d is not from 1 to 1000000", i+1, xp)
		}
	}
	a := t.Awards
	for _, v := range []struct {
		name string
		xp   int
	}{{"enemy", a.Enemy}, {"chest", a.Chest}, {"dungeon_clear", a.DungeonClear}, {"boss", a.Boss}, {"spar_enemy", a.SparEnemy}, {"spar_daily_cap", a.SparDailyCap}, {"daily_first_clear", a.DailyFirstClear}} {
		if v.xp < 0 || v.xp > 1e5 {
			return fmt.Errorf("awards: %s: %d is not from 0 to 100000", v.name, v.xp)
		}
	}
	levels := map[int]string{}
	taken := func(field string, at int, level int) error {
		if level < 2 || level > MaxLevel {
			return fmt.Errorf("%s[%d]: %d is not from 2 to %d", field, at, level, MaxLevel)
		}
		if other, ok := levels[level]; ok {
			return fmt.Errorf("%s[%d]: level %d already has %s", field, at, level, other)
		}
		levels[level] = field
		return nil
	}
	for i, l := range t.SkillLevels {
		if err := taken("skill_levels", i+1, l); err != nil {
			return err
		}
	}
	for i, l := range t.PerkLevels {
		if err := taken("perk_levels", i+1, l); err != nil {
			return err
		}
		if i > 0 && l <= t.PerkLevels[i-1] {
			return fmt.Errorf("perk_levels[%d]: %d is not after %d", i+1, l, t.PerkLevels[i-1])
		}
	}
	if err := taken("mastery_level", 1, t.MasteryLevel); err != nil {
		return err
	}
	if err := t.Power.check(); err != nil {
		return fmt.Errorf("level_power: %w", err)
	}
	for f, k := range t.Weapons {
		at := fmt.Sprintf("weapons[%d]", f+1)
		if k.ID != familyIDs[f] {
			return fmt.Errorf("%s: id %q, want %q: the weapons are in the order %v", at, k.ID, familyIDs[f], familyIDs)
		}
		if k.Name == "" {
			return fmt.Errorf("%s: no name", at)
		}
		for i, pair := range k.Perks {
			for j, p := range pair {
				pat := fmt.Sprintf("%s.perks[%d][%d]", at, i+1, j+1)
				switch {
				case p.ID == "" || p.Name == "" || p.Line == "" || p.Stat == "":
					return fmt.Errorf("%s: needs an id, a name, a line and a stat", pat)
				case math.IsNaN(p.Amount) || p.Amount == 0 || math.Abs(p.Amount) > 1:
					return fmt.Errorf("%s: amount %v is not from -1 to 1, and not 0", pat, p.Amount)
				}
			}
			if pair[0].ID == pair[1].ID {
				return fmt.Errorf("%s.perks[%d]: both are %q", at, i+1, pair[0].ID)
			}
		}
		if len(k.Masteries) == 0 || len(k.Masteries) > MaxMasteries {
			return fmt.Errorf("%s.masteries: has %d, want 1 to %d", at, len(k.Masteries), MaxMasteries)
		}
		skills := map[string]bool{}
		for i, m := range k.Masteries {
			if m.Skill == "" || m.Name == "" || m.Line == "" {
				return fmt.Errorf("%s.masteries[%d]: needs a skill, a name and a line", at, i+1)
			}
			if skills[m.Skill] {
				return fmt.Errorf("%s.masteries[%d]: %q twice", at, i+1, m.Skill)
			}
			skills[m.Skill] = true
		}
	}
	return nil
}

// check checks that each of Power's numbers is in its range.
func (p Power) check() error {
	switch {
	case !(p.WeaponHarm >= 0 && p.WeaponHarm <= maxWeaponHarm):
		return fmt.Errorf("weapon_harm %v is not from 0 to %v", p.WeaponHarm, maxWeaponHarm)
	case !(p.KeeperHarm >= 0 && p.KeeperHarm <= maxKeeperHarm):
		return fmt.Errorf("keeper_harm %v is not from 0 to %v", p.KeeperHarm, maxKeeperHarm)
	case p.KeeperHealth < 0 || p.KeeperHealth > maxKeeperHealth:
		return fmt.Errorf("keeper_health %d is not from 0 to %d", p.KeeperHealth, maxKeeperHealth)
	case !(p.Below >= 0 && p.Below <= maxBelow):
		return fmt.Errorf("below_enemy %v is not from 0 to %v", p.Below, maxBelow)
	case !(p.Least >= minLeast && p.Least <= 1):
		return fmt.Errorf("least_harm %v is not from %v to 1", p.Least, minLeast)
	}
	return nil
}

// MaxMasteries is the most masteries a family may offer: one for each of
// its six skills.
const MaxMasteries = 6

var (
	builtOnce sync.Once
	built     *Tuning
)

// Built gives the tuning built into the program. A built-in file that does
// not read is a mistake in the program: a test reads it.
func Built() *Tuning {
	builtOnce.Do(func() {
		b, err := data.Progress.ReadFile(File)
		if err == nil {
			built, err = Read(File, b)
		}
		if err != nil {
			panic(err)
		}
	})
	return built
}

// PerkLevel says which perk level a weapon level is, from 0, or -1 when no
// perk is picked at that level.
func (t *Tuning) PerkLevel(level int) int {
	for i, l := range t.PerkLevels {
		if l == level {
			return i
		}
	}
	return -1
}
