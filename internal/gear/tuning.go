// Package gear is what a keeper owns of gear (#323, #604): the pieces they
// wear in the ten slots of package loot, the pieces in their backpack, their
// materials, ember essence, fragments and embers, and the hearth's rules for
// making and changing them.
//
// There are two kinds of piece. A piece of a tier is package loot's: its
// numbers, its cost and what it gives back are the catalogue's. A Spring
// piece (loot.NoTier) is from before the tiers, and its numbers come from
// data/gear/gear.json (File): stat ranges, costs, drop chances and the pack
// size. Design tunes them without code; the playground's -validate checks the
// file. The format is in docs/architecture.md, "Season 1 gear".
//
// Every change is a pure function on a Kit that gives a new Kit, so the
// server can keep, send and save a keeper's Kit without copying it. Rolls
// take a Rand, so tests give their own.
//
// It does not use the graphics library.
package gear

import (
	"fmt"
	"math"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the tuning is, in the data folder.
const File = "gear/gear.json"

// version is the version of gear.json this code reads.
const version = 1

// Armour says whether a slot's Spring pieces are armour: they give defense
// and health.
func Armour(s loot.Slot) bool { return s >= loot.Helm && s <= loot.Gloves }

// Spring says whether there are Spring pieces of a slot to craft, forge and
// find. A cape and a ring came with the tiers. A Spring shield is only what an
// older Sword & Shield became (shieldOf), and has no numbers.
func Spring(s loot.Slot) bool { return Armour(s) || s == loot.Amulet || s == loot.MainHand }

// Qualities is how many rarities a Spring piece may have: Common, Uncommon
// and Epic, which was called Ember-Forged.
const Qualities = 3

var qualities = [Qualities]loot.Rarity{loot.Common, loot.Uncommon, loot.Epic}

// quality gives the place of a rarity in what gear.json lists by quality: the
// best of them that is not above it.
func quality(r loot.Rarity) int {
	switch {
	case r >= loot.Epic:
		return 2
	case r >= loot.Uncommon:
		return 1
	}
	return 0
}

// Line is the look of a Spring piece: the four weapon families' lines, in
// progress.Family order, then the starting cloth, which belongs to no family.
// A weapon's line is its type's family. A piece of a tier has none: its Line
// is 0 and means nothing. Its number is saved.
type Line int

const (
	Melee Line = iota
	Ranged
	Magic
	Support
	Cloth
	// Lines is how many there are.
	Lines
)

// LineOf gives the line of a weapon type: its family's, or Cloth for empty
// hands.
func LineOf(w progress.Type) Line {
	f, ok := w.Family()
	if !ok {
		return Cloth
	}
	return Line(f)
}

// Family gives the weapon family of a line, and false for cloth.
func (l Line) Family() (progress.Family, bool) {
	if l < Melee || l > Support {
		return 0, false
	}
	return progress.Family(l), true
}

var lineIDs = [Lines]string{"melee", "ranged", "magic", "support", "cloth"}

// Range is the least and the most of a roll, both kept.
type Range [2]int

// ByQuality is a stat's range for each quality, in Quality order.
type ByQuality [Qualities]Range

// SlotStats are the ranges of the numbers a slot's Spring pieces roll. A
// weapon rolls damage (loot.Numbers.Attack); armour rolls armour (Defense)
// and health; an amulet rolls health.
type SlotStats struct {
	Damage *ByQuality `json:"damage,omitempty"`
	Armour *ByQuality `json:"armour,omitempty"`
	Health *ByQuality `json:"health,omitempty"`
}

// Tuning is a gear.json as it is read. It is never changed once read.
type Tuning struct {
	Version   int                  `json:"$schema_version"`
	Note      string               `json:"note,omitempty"`
	SlotList  [loot.Slots]SlotName `json:"slots"`
	Qualities [Qualities]Named     `json:"qualities"`
	LineList  [Lines]LineName      `json:"lines"`
	Ranges    map[string]SlotStats `json:"stats"`
	// Cloth is each piece of the starting cloth set's armour and health.
	Cloth struct {
		Armour Range `json:"armour"`
		Health Range `json:"health"`
	} `json:"cloth"`
	Gild struct {
		// Step is what each gild level adds, as a share of the piece's
		// stats: 0.05 is 5% more a level.
		Step        float64      `json:"step"`
		UnitEssence int          `json:"unit_essence"`
		Costs       [MaxGild]int `json:"costs"`
	} `json:"gild"`
	Materials []Material `json:"materials"`
	Craft     struct {
		Common   Cost `json:"common"`
		Uncommon Cost `json:"uncommon"`
	} `json:"craft"`
	// ForgeFragments is how many fragments forge an Epic piece.
	ForgeFragments int `json:"forge_fragments"`
	BreakDown      struct {
		// Fragments is what a second Epic piece breaks into.
		Fragments int `json:"fragments"`
		// Essence is what another piece breaks into, by quality.
		Essence [Qualities]int `json:"essence"`
	} `json:"break_down"`
	// PackSize is the most pieces the backpack holds, besides those worn.
	PackSize int  `json:"pack_size"`
	Loot     Loot `json:"loot"`

	// stats are Ranges by slot, once read.
	stats [loot.Slots]SlotStats
}

// SlotName is a slot's id, its name on screen and the noun in its
// pieces' names ("Hood"). A weapon's name is its family's.
type SlotName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Noun string `json:"noun"`
}

// Named is an id and a name on screen.
type Named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// LineName is a line's id and the word in its pieces' names ("Bramble").
type LineName struct {
	ID   string `json:"id"`
	Word string `json:"word"`
}

// Material is a crafting material.
type Material struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Quality string `json:"quality"`
}

// Cost is what making a piece costs: materials by id, and ember essence.
type Cost struct {
	Materials map[string]int `json:"materials"`
	Essence   int            `json:"essence"`
}

// Loot is what each kind of win drops for a keeper.
type Loot struct {
	Enemy       MaterialDrop `json:"enemy"`
	StrongEnemy MaterialDrop `json:"strong_enemy"`
	Boss        MaterialDrop `json:"boss"`
	Chest       ChestDrop    `json:"chest"`
	EndBoss     EndBossDrop  `json:"end_boss"`
}

// MaterialDrop is an enemy's or a boss's drop: essence always, and a
// material with a chance.
type MaterialDrop struct {
	Essence  Range   `json:"essence"`
	Material string  `json:"material"`
	Chance   float64 `json:"chance"`
	Count    Range   `json:"count"`
}

// ChestDrop is a chest's drop: essence always, and now and then a common
// or uncommon piece.
type ChestDrop struct {
	Essence       Range   `json:"essence"`
	PieceChance   float64 `json:"piece_chance"`
	UncommonShare float64 `json:"uncommon_share"`
}

// EndBossDrop is the end boss's drop for each keeper: essence and the
// tier's ember always, and either a rare finished Epic piece or
// fragments. EmberForgedPity is the most end-boss defeats in a row a
// keeper goes without the piece (#367 part 4): the next one always gives
// it (Kit.EndBossDry counts them).
type EndBossDrop struct {
	Essence           Range   `json:"essence"`
	Fragments         int     `json:"fragments"`
	EmberForgedChance float64 `json:"ember_forged_chance"`
	EmberForgedPity   int     `json:"ember_forged_pity"`
	Embers            int     `json:"embers"`
}

// maxPity is the most EmberForgedPity may be.
const maxPity = 100

// MaxGild is the most gild levels a piece takes.
const MaxGild = 5

// maxStat is the most any rolled stat may be.
const maxStat = 1000

// maxCount is the most of anything a file may ask for or a record may
// hold: far more than play gives.
const maxCount = 1 << 30

// Read reads a gear.json. name is the file's name, for messages.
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

// check checks what a type cannot: ids, ranges and what each slot rolls.
func (t *Tuning) check() error {
	for i, s := range t.SlotList {
		if want := loot.Slot(i).ID(); s.ID != want || s.Name == "" {
			return fmt.Errorf("slots[%d]: id %q, want %q with a name: the slots are in package loot's order", i+1, s.ID, want)
		}
		if (loot.Slot(i) == loot.MainHand) != (s.Noun == "") {
			return fmt.Errorf("slots[%d]: a weapon has no noun (its family names it), and every other slot has one", i+1)
		}
	}
	for i, q := range t.Qualities {
		if r := qualities[i]; q.ID != r.ID() || q.Name != r.Name() {
			return fmt.Errorf("qualities[%d]: %q, %q, want %q, %q", i+1, q.ID, q.Name, r.ID(), r.Name())
		}
	}
	for i, l := range t.LineList {
		if l.ID != lineIDs[i] || l.Word == "" {
			return fmt.Errorf("lines[%d]: id %q, want %q with a word: the lines are in the order %v", i+1, l.ID, lineIDs[i], lineIDs)
		}
	}
	for s := range loot.Slots {
		id := s.ID()
		st, ok := t.Ranges[id]
		if ok != Spring(s) {
			return fmt.Errorf("stats: %q is there: %v, want %v", id, ok, Spring(s))
		}
		want := [3]bool{s == loot.MainHand, Armour(s), Armour(s) || s == loot.Amulet}
		for i, r := range []*ByQuality{st.Damage, st.Armour, st.Health} {
			name := [3]string{"damage", "armour", "health"}[i]
			at := fmt.Sprintf("stats.%s.%s", id, name)
			switch {
			case want[i] && r == nil:
				return fmt.Errorf("%s: missing", at)
			case !want[i] && r != nil:
				return fmt.Errorf("%s: a %s piece has no %s", at, id, name)
			case r == nil:
				continue
			}
			for q, rr := range r {
				if err := rr.check(fmt.Sprintf("%s[%d]", at, q+1), 0, maxStat); err != nil {
					return err
				}
				if q > 0 && rr[0] < r[q-1][0] {
					return fmt.Errorf("%s[%d]: %v is below the quality before, %v", at, q+1, rr, r[q-1])
				}
			}
		}
		t.stats[s] = st
	}
	for id := range t.Ranges {
		if _, ok := loot.SlotByID(id); !ok {
			return fmt.Errorf("stats: %q is not a slot", id)
		}
	}
	if err := t.Cloth.Armour.check("cloth.armour", 0, maxStat); err != nil {
		return err
	}
	if err := t.Cloth.Health.check("cloth.health", 0, maxStat); err != nil {
		return err
	}
	switch {
	case !(t.Gild.Step > 0 && t.Gild.Step <= 1):
		return fmt.Errorf("gild.step: %v is not above 0 and at most 1", t.Gild.Step)
	case t.Gild.UnitEssence < 1 || t.Gild.UnitEssence > 1e6:
		return fmt.Errorf("gild.unit_essence: %d is not from 1 to 1000000", t.Gild.UnitEssence)
	}
	for i, c := range t.Gild.Costs {
		if c < 1 || c > 1e6 || i > 0 && c <= t.Gild.Costs[i-1] {
			return fmt.Errorf("gild.costs[%d]: %d is not from 1 to 1000000 and above the step before", i+1, c)
		}
	}
	if len(t.Materials) == 0 || len(t.Materials) > 100 {
		return fmt.Errorf("materials: has %d, want 1 to 100", len(t.Materials))
	}
	seen := map[string]bool{}
	for i, m := range t.Materials {
		at := fmt.Sprintf("materials[%d]", i+1)
		switch {
		case !goodID(m.ID) || m.Name == "":
			return fmt.Errorf("%s: needs an id (a to z, 0 to 9 and _) and a name", at)
		case seen[m.ID]:
			return fmt.Errorf("%s: %q twice", at, m.ID)
		case zoneMaterial(m.ID) != "":
			return fmt.Errorf("%s: %q is a tier's material", at, m.ID)
		case m.Quality != loot.Common.ID() && m.Quality != loot.Uncommon.ID():
			return fmt.Errorf("%s: quality %q is not common or uncommon", at, m.Quality)
		}
		seen[m.ID] = true
	}
	for _, c := range []struct {
		at   string
		cost Cost
	}{{"craft.common", t.Craft.Common}, {"craft.uncommon", t.Craft.Uncommon}} {
		if err := t.checkCost(c.at, c.cost); err != nil {
			return err
		}
	}
	switch {
	case t.ForgeFragments < 1 || t.ForgeFragments > 1000:
		return fmt.Errorf("forge_fragments: %d is not from 1 to 1000", t.ForgeFragments)
	case t.BreakDown.Fragments < 1 || t.BreakDown.Fragments >= t.ForgeFragments:
		return fmt.Errorf("break_down.fragments: %d is not from 1 to below forge_fragments", t.BreakDown.Fragments)
	case t.PackSize < 1 || t.PackSize > 200:
		return fmt.Errorf("pack_size: %d is not from 1 to 200", t.PackSize)
	}
	for q, e := range t.BreakDown.Essence {
		if e < 1 || e > 1e6 {
			return fmt.Errorf("break_down.essence[%d]: %d is not from 1 to 1000000", q+1, e)
		}
	}
	l := t.Loot
	for _, d := range []struct {
		at   string
		drop MaterialDrop
	}{{"loot.enemy", l.Enemy}, {"loot.strong_enemy", l.StrongEnemy}, {"loot.boss", l.Boss}} {
		if err := d.drop.Essence.check(d.at+".essence", 1, 1e6); err != nil {
			return err
		}
		if err := d.drop.Count.check(d.at+".count", 1, 1000); err != nil {
			return err
		}
		if !seen[d.drop.Material] {
			return fmt.Errorf("%s.material: %q is not one of materials", d.at, d.drop.Material)
		}
		if err := chance(d.at+".chance", d.drop.Chance); err != nil {
			return err
		}
	}
	if err := l.Chest.Essence.check("loot.chest.essence", 1, 1e6); err != nil {
		return err
	}
	if err := chance("loot.chest.piece_chance", l.Chest.PieceChance); err != nil {
		return err
	}
	if err := chance("loot.chest.uncommon_share", l.Chest.UncommonShare); err != nil {
		return err
	}
	if err := l.EndBoss.Essence.check("loot.end_boss.essence", 1, 1e6); err != nil {
		return err
	}
	if err := chance("loot.end_boss.ember_forged_chance", l.EndBoss.EmberForgedChance); err != nil {
		return err
	}
	switch {
	case l.EndBoss.Fragments < 1 || l.EndBoss.Fragments > t.ForgeFragments:
		return fmt.Errorf("loot.end_boss.fragments: %d is not from 1 to forge_fragments", l.EndBoss.Fragments)
	case l.EndBoss.EmberForgedPity < 1 || l.EndBoss.EmberForgedPity > maxPity:
		return fmt.Errorf("loot.end_boss.ember_forged_pity: %d is not from 1 to %d", l.EndBoss.EmberForgedPity, maxPity)
	case l.EndBoss.Embers < 0 || l.EndBoss.Embers > 10:
		return fmt.Errorf("loot.end_boss.embers: %d is not from 0 to 10", l.EndBoss.Embers)
	}
	return nil
}

// check holds a range within least and most, least first.
func (r Range) check(at string, least, most int) error {
	if r[0] < least || r[1] > most || r[0] > r[1] {
		return fmt.Errorf("%s: %v is not from %d to %d, least first", at, r, least, most)
	}
	return nil
}

func chance(at string, c float64) error {
	if math.IsNaN(c) || c < 0 || c > 1 {
		return fmt.Errorf("%s: %v is not from 0 to 1", at, c)
	}
	return nil
}

func (t *Tuning) checkCost(at string, c Cost) error {
	if c.Essence < 0 || c.Essence > 1e6 {
		return fmt.Errorf("%s.essence: %d is not from 0 to 1000000", at, c.Essence)
	}
	if len(c.Materials) == 0 {
		return fmt.Errorf("%s.materials: none", at)
	}
	for id, n := range c.Materials {
		if t.Material(id) < 0 {
			return fmt.Errorf("%s.materials: %q is not one of materials", at, id)
		}
		if n < 1 || n > 1e6 {
			return fmt.Errorf("%s.materials.%s: %d is not from 1 to 1000000", at, id, n)
		}
	}
	return nil
}

// goodID says whether an id is a to z, 0 to 9 and _, 1 to 32 long.
func goodID(id string) bool {
	if id == "" || len(id) > 32 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

// Material gives a material's place in Materials, or -1.
func (t *Tuning) Material(id string) int {
	for i, m := range t.Materials {
		if m.ID == id {
			return i
		}
	}
	return -1
}

// MaterialName gives a material's name on screen, a tier's too, or its id.
func (t *Tuning) MaterialName(id string) string {
	if i := t.Material(id); i >= 0 {
		return t.Materials[i].Name
	}
	if name := zoneMaterial(id); name != "" {
		return name
	}
	return id
}

// zoneMaterial gives the name of a tier's material (loot.TierInfo), and ""
// for an id that is none's.
func zoneMaterial(id string) string {
	for _, tier := range loot.Built().TierList {
		if tier.Material.ID == id {
			return tier.Material.Name
		}
	}
	return ""
}

// GildCost gives the essence the next gild level of a piece at level
// gilded costs, and 0 when it is fully gilded.
func (t *Tuning) GildCost(gilded int) int {
	if gilded < 0 || gilded >= MaxGild {
		return 0
	}
	return t.Gild.Costs[gilded] * t.Gild.UnitEssence
}

var (
	builtOnce sync.Once
	built     *Tuning
)

// Built gives the tuning built into the program. A built-in file that does
// not read is a mistake in the program: a test reads it.
func Built() *Tuning {
	builtOnce.Do(func() {
		b, err := data.Gear.ReadFile(File)
		if err == nil {
			built, err = Read(File, b)
		}
		if err != nil {
			panic(err)
		}
	})
	return built
}
