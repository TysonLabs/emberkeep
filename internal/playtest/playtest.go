// Package playtest is the playtest scenes (#624): each says everything about a
// tester as they start, so that they are in the fight or on the step at once.
// The scenes of the game are data/playtest/*.json, see docs/playtest-scenes.md.
//
// A Scene is only a description. What puts a keeper into one is
// server.ApplyScene, on a server made with Config.Playtest and on no other.
//
// It does not use the graphics library.
package playtest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// Dir is where the scenes are, in the data folder.
const Dir = "playtest"

// Version is the version of a scene's file this code reads. Version 1 had the
// gear of before #604, and is refused (older).
const Version = 2

// older is what somebody with a file of version 1 is told.
const older = `a scene of version 1 has gear as it was before the ten slots: write "$schema_version": 2, and in each piece ` +
	`"rarity" for "quality", "epic" for "ember_forged", and the slot helm, gloves, amulet or main_hand for head, arms, charm or weapon`

// Scene is everything about a tester as they start. What is left out is as for
// a new keeper, unless its field says otherwise.
type Scene struct {
	Version int    `json:"$schema_version"`
	ID      string `json:"id"`   // its file's name, without .json
	Name    string `json:"name"` // for people, and for what is recorded of a playtest
	// Do is one line that tells the tester what to do.
	Do string `json:"do"`
	// Ask is what the tester is asked afterwards: two questions at most.
	Ask []string `json:"ask,omitempty"`

	Level int `json:"level"` // the keeper's
	// Weapons are the weapon types unlocked: the first is in hand. None is
	// bare hands, or with a quest what its quests gave.
	Weapons []Weapon `json:"weapons,omitempty"`
	// Gear is what they wear and carry besides the plain first weapon of each
	// type and the starting cloth.
	Gear      []Piece        `json:"gear,omitempty"`
	Essence   int            `json:"essence,omitempty"`
	Fragments int            `json:"fragments,omitempty"`
	Embers    int            `json:"embers,omitempty"`
	Materials map[string]int `json:"materials,omitempty"` // by their ids: a tier's, or gear.json's

	// Place is where they start. Left out, it is where the quest's step
	// starts, and with no quest beside their own hearth.
	Place *Place `json:"place,omitempty"`
	// Hour is the hour of the day, 0 to 24. Left out, it is a new world's.
	Hour *float64 `json:"hour,omitempty"`
	// Party is for how many keepers the creatures are healthy, 1 to 4: 0 is
	// for those who are there. It is of the encounter sites, not of dungeons.
	Party int `json:"party,omitempty"`
	// Creatures are out at the place's site in place of the site's own.
	Creatures []Creature `json:"creatures,omitempty"`
	// NoCreatures leaves the encounter sites empty.
	NoCreatures bool `json:"no_creatures,omitempty"`

	NoHarm     bool `json:"no_harm,omitempty"`     // nothing hurts the tester
	NoCooldown bool `json:"no_cooldown,omitempty"` // a skill is ready again at once

	// Quest is the quest they are in the middle of, with every quest before it
	// done. With AllQuests every other that can be done by then is done too;
	// with AllQuests and no Quest, all of them are. With neither, the lessons
	// are left out: nobody asks the tester to take one.
	Quest string `json:"quest,omitempty"`
	// Step is its step, by its id or its number from 1. Left out, the first.
	Step      string `json:"step,omitempty"`
	AllQuests bool   `json:"all_quests,omitempty"`
	// Done are more quests that are done, each with every quest before it.
	Done      []string `json:"done,omitempty"`
	HomeStage int      `json:"home_stage,omitempty"` // the Home Keep's stage, 0 to homekeep.Last
}

// Weapon is a weapon type the tester has.
type Weapon struct {
	ID    string `json:"id"`              // as in data/weapons
	Level int    `json:"level,omitempty"` // 0 is the keeper's level
	// Twists is the pick at each of the pick levels: 1 or 2, 0 for none.
	Twists  []int `json:"twists,omitempty"`
	Mastery int   `json:"mastery,omitempty"` // from 1, 0 for none
	// Bar is the skill in each slot of the bar by the weapon level that gives
	// it, 1 for the first: 0, or left out, is as the game fills it.
	Bar []int `json:"bar,omitempty"`
}

// Piece is a piece of gear, named by the ids of gear/catalogue.json. It is one
// of four: a Keepsake, a Unique, a piece of a Tier, or without a tier a Spring
// piece, as the dungeons and the Keep give. Two tries of a scene are the same:
// a Spring piece's numbers are in the middle of what may be rolled.
type Piece struct {
	// Keepsake or Unique is an id, and then of the rest only Pack is given.
	Keepsake string `json:"keepsake,omitempty"`
	Unique   string `json:"unique,omitempty"`

	Slot   string `json:"slot,omitempty"`
	Tier   string `json:"tier,omitempty"`
	Rarity string `json:"rarity,omitempty"`
	Weapon string `json:"weapon,omitempty"` // a main_hand piece's weapon type
	Perk   string `json:"perk,omitempty"`   // of a tier's Rare or Epic piece
	Line   string `json:"line,omitempty"`   // a Spring piece's, left out for a weapon
	Gild   int    `json:"gild,omitempty"`   // its level: 0 to gear.MaxGild, an Epic Spring piece only

	Pack bool `json:"pack,omitempty"` // in the pack, and not worn
}

// Place is where the tester starts: one of Zone with Site, Dungeon or Spot.
// Places are named, and the land is asked for them.
type Place struct {
	Zone string `json:"zone,omitempty"` // a zone's id, as in zones.json
	Site string `json:"site,omitempty"` // the role of one of its encounter sites
	// Nth is which of the sites with that role, from 1, those nearest a way in
	// first. 0 is 1.
	Nth int `json:"nth,omitempty"`
	// Banner starts them before the Heroic Challenge banner of the site.
	Banner bool `json:"banner,omitempty"`

	Dungeon  string `json:"dungeon,omitempty"`   // a dungeon's id
	LastRoom bool   `json:"last_room,omitempty"` // with its doors open up to its last

	Spot string `json:"spot,omitempty"` // OwnHearth, CentralHearth or TrainingGrounds
}

// The places a Spot names.
const (
	OwnHearth       = "own_hearth"
	CentralHearth   = "central_hearth"
	TrainingGrounds = "training_grounds" // before the dummy
)

// Creature is a kind of creature that is out.
type Creature struct {
	ID    string `json:"id"`              // of Creatures: a boss has the health it has in its own arena
	Level int    `json:"level,omitempty"` // 0 is the least it has in the land
	Count int    `json:"count,omitempty"` // 0 is 1
}

// Roles are the roles a site may have.
var Roles = []string{encounter.Pocket, encounter.Roam, encounter.Arena, encounter.Conservatory, encounter.Stream, encounter.Bridge, encounter.Vent, encounter.Wall, encounter.Court}

// Read reads one scene's file, or what JSON gave. name is the file's name, for
// messages. Every mistake is named.
func Read(name string, b []byte) (*Scene, error) {
	s := new(Scene)
	v, err := strictjson.Version(b, 1, Version)
	if err == nil && v == 1 {
		err = errors.New(older)
	}
	if err == nil {
		err = strictjson.Decode(b, s)
	}
	if err == nil {
		err = s.Check()
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return s, nil
}

// Load reads every scene of a data folder, in the order of their ids. A file's
// name is its scene's id.
func Load(files fs.FS) (all []*Scene, err error) {
	names, err := fs.Glob(files, Dir+"/*.json")
	if err != nil {
		return nil, err
	}
	var errs []error
	for _, n := range names {
		b, err := fs.ReadFile(files, n)
		var s *Scene
		if err == nil {
			s, err = Read(n, b)
		}
		if err == nil && s.ID+".json" != path.Base(n) {
			err = fmt.Errorf("%s: id %q: want the file's name", n, s.ID)
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		all = append(all, s)
	}
	return all, errors.Join(errs...)
}

var built = sync.OnceValues(func() ([]*Scene, error) { return Load(data.Playtest) })

// Built gives the game's scenes, or what is wrong with their files. They are
// shared: change a Clone.
func Built() ([]*Scene, error) { return built() }

// Find gives one of the game's scenes by its id.
func Find(id string) (*Scene, error) {
	all, err := Built()
	if err != nil {
		return nil, err
	}
	for _, s := range all {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, fmt.Errorf("there is no scene %q in data/%s", id, Dir)
}

// JSON gives the scene as its file has it.
func (s *Scene) JSON() ([]byte, error) {
	o := s.Clone()
	o.Version = Version
	b, err := json.MarshalIndent(o, "", "  ")
	return append(b, '\n'), err
}

// Clone gives a scene that shares nothing with s.
func (s *Scene) Clone() Scene {
	var o Scene
	b, err := json.Marshal(s)
	if err == nil {
		err = json.Unmarshal(b, &o)
	}
	if err != nil {
		panic(err) // a NaN hour is the only way, and Check refuses it
	}
	return o
}

// WeaponLevel gives the level of one of its weapons.
func (s *Scene) WeaponLevel(w Weapon) int {
	if w.Level == 0 {
		return s.Level
	}
	return w.Level
}

// AtLevel gives the scene with the keeper and every weapon at a level, without
// the picks and skills that are not open at it.
func (s *Scene) AtLevel(level int) Scene {
	o := s.Clone()
	o.Level = level
	at := progress.Built().TwistLevels
	for i := range o.Weapons {
		w := &o.Weapons[i]
		w.Level = 0
		for k := range w.Twists {
			if k < len(at) && at[k] > level {
				w.Twists[k] = 0
			}
		}
		if level < progress.Built().MasteryLevel {
			w.Mastery = 0
		}
		for k, l := range w.Bar {
			if l > level {
				w.Bar[k] = 0
			}
		}
	}
	return o
}

// WithWeapon gives the scene with a weapon type in hand, one that it has or a
// plain one of the keeper's level. What does not go with it is in the pack.
func (s *Scene) WithWeapon(id string) Scene {
	o := s.Clone()
	w := Weapon{ID: id}
	if i := slices.IndexFunc(o.Weapons, func(w Weapon) bool { return w.ID == id }); i >= 0 {
		w = o.Weapons[i]
		o.Weapons = slices.Delete(o.Weapons, i, i+1)
	}
	o.Weapons = append([]Weapon{w}, o.Weapons...)
	o.FitHands()
	return o
}

// FitHands puts in the pack what is worn and does not go with the weapon in
// hand, the first of the weapons: a weapon of another type, and an off-hand
// piece beside a weapon for both hands or with none.
func (s *Scene) FitHands() {
	for i := range s.Gear {
		p := &s.Gear[i]
		g, err := p.Made()
		if err != nil {
			continue // Check says it
		}
		w, _ := g.WeaponType()
		p.Pack = p.Pack || g.Slot == loot.MainHand && (len(s.Weapons) == 0 || s.Weapons[0].ID != w.ID()) ||
			g.Slot == loot.OffHand && !s.OffHandFree()
	}
}

// OffHandFree says whether the weapon in hand leaves the off hand free.
func (s *Scene) OffHandFree() bool {
	if len(s.Weapons) == 0 {
		return false
	}
	w, ok := progress.TypeByID(s.Weapons[0].ID)
	return ok && w.Built() && !loot.Built().Weapons[w].TwoHanded
}

// StepNumber gives the number of the scene's step in its quest, from 1.
func (s *Scene) StepNumber(book *quest.Book) (int, bool) {
	q := book.Quest(s.Quest)
	if q == nil {
		return 0, false
	}
	if s.Step == "" {
		return 1, true
	}
	for i := range q.Steps {
		if q.Steps[i].ID == s.Step {
			return i + 1, true
		}
	}
	n, err := strconv.Atoi(s.Step)
	return n, err == nil && n >= 1 && n <= len(q.Steps)
}

// Check says everything that is wrong with a scene, or nil. What only the land
// or the server knows, that a zone has the site and a creature its attacks, is
// said by server.ApplyScene.
func (s *Scene) Check() error {
	book := quest.Written()
	var errs []error
	bad := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	level := func(what string, n int) {
		if n < 1 || n > progress.MaxLevel {
			bad("%s: level %d: want 1 to %d", what, n, progress.MaxLevel)
		}
	}
	if s.ID == "" || s.Name == "" || s.Do == "" {
		bad("a scene has an id, a name and a line of what to do")
	}
	if len(s.Ask) > 2 {
		bad("ask: %d questions: want 2 at most", len(s.Ask))
	}
	level("the keeper", s.Level)
	s.checkWeapons(bad, level)
	s.checkGear(bad)
	s.checkPlace(bad)
	if s.Place != nil && s.Place.Dungeon != "" && len(s.Weapons) == 0 {
		bad("place: a dungeon needs a weapon")
	}
	if s.Hour != nil && !(*s.Hour >= 0 && *s.Hour < 24) {
		bad("hour %g: want 0 up to 24", *s.Hour)
	}
	if s.Party < 0 || s.Party > encounter.MaxParty {
		bad("party %d: want 1 to %d, or 0 for those who are there", s.Party, encounter.MaxParty)
	}
	if len(s.Creatures) > 0 && (s.Place == nil || s.Place.Zone == "") {
		bad("creatures: they are out at an encounter site, and the place is none")
	}
	if s.NoCreatures && len(s.Creatures) > 0 {
		bad("creatures, and no_creatures too")
	}
	total := 0
	for _, c := range s.Creatures {
		if !slices.ContainsFunc(Creatures(), func(k Kind) bool { return k.ID == c.ID }) || c.Count < 0 || c.Count > encounter.MaxCount {
			bad("creature %q, %d of them: want an id of encounters.json, and %d at most", c.ID, c.Count, encounter.MaxCount)
		}
		if c.Level != 0 {
			level("creature "+c.ID, c.Level)
		}
		total += max(1, c.Count)
	}
	if total > MostCreatures {
		bad("creatures: %d of them: want %d at most", total, MostCreatures)
	}
	if s.Quest == "" && s.Step != "" {
		bad("step %q: of no quest", s.Step)
	} else if s.Quest != "" {
		if book.Quest(s.Quest) == nil {
			bad("there is no quest %q", s.Quest)
		} else if _, ok := s.StepNumber(book); !ok {
			bad("quest %s has no step %q", s.Quest, s.Step)
		}
	}
	for _, id := range s.Done {
		if book.Quest(id) == nil {
			bad("done: there is no quest %q", id)
		}
	}
	if s.HomeStage < 0 || s.HomeStage > homekeep.Last {
		bad("home_stage %d: want 0 to %d", s.HomeStage, homekeep.Last)
	}
	return errors.Join(errs...)
}

// MostCreatures is how many creatures a scene may put out.
const MostCreatures = 40

func (s *Scene) checkWeapons(bad func(string, ...any), level func(string, int)) {
	t, had := progress.Built(), map[string]bool{}
	for _, w := range s.Weapons {
		f, ok := progress.TypeByID(w.ID)
		if !ok || !f.Built() || had[w.ID] {
			bad("weapon %q: want the id of a weapon type that is built, once", w.ID)
			continue
		}
		had[w.ID] = true
		at := s.WeaponLevel(w)
		level(w.ID, at)
		of := combat.Of(f)
		if len(w.Twists) > progress.Perks {
			bad("%s: %d twists: want %d at most", w.ID, len(w.Twists), progress.Perks)
			continue
		}
		for k, choice := range w.Twists {
			switch {
			case choice == 0:
			case !of.Offers(combat.Pick{At: k, Choice: choice}):
				bad("%s: twist %d: there is no choice %d", w.ID, k+1, choice)
			case t.TwistLevels[k] > at:
				bad("%s: twist %d is open at level %d, and it is at %d", w.ID, k+1, t.TwistLevels[k], at)
			}
		}
		if w.Mastery != 0 && !of.Offers(combat.Pick{At: progress.TwistMastery, Choice: w.Mastery}) {
			bad("%s: there is no mastery %d", w.ID, w.Mastery)
		} else if w.Mastery != 0 && t.MasteryLevel > at {
			bad("%s: a mastery is open at level %d, and it is at %d", w.ID, t.MasteryLevel, at)
		}
		if bar, ok := w.Slots(); !ok {
			bad("%s: bar: want %d levels at most", w.ID, progress.BarSlots)
		} else if err := of.CheckLoadout(at, bar); err != nil {
			bad("%s: bar: %w", w.ID, err)
		}
	}
}

// Slots gives the skills of the bar as progress has them.
func (w Weapon) Slots() (bar [progress.BarSlots]uint8, ok bool) {
	if len(w.Bar) > len(bar) {
		return bar, false
	}
	for i, l := range w.Bar {
		if l < 0 || l > progress.MaxLevel {
			return bar, false
		}
		bar[i] = uint8(l)
	}
	return bar, true
}

func (s *Scene) checkGear(bad func(string, ...any)) {
	worn := map[loot.Slot]bool{}
	kept := map[string]bool{}
	for _, p := range s.Gear {
		g, err := p.Made()
		if err != nil {
			bad("gear: %w", err)
			continue
		}
		if p.Keepsake != "" {
			if kept[p.Keepsake] {
				bad("gear: keepsake %q appears twice: a keeper can have only one", p.Keepsake)
			}
			kept[p.Keepsake] = true
		}
		if !p.Pack && worn[g.Slot] {
			bad("gear: two pieces are worn as %s", g.Slot.ID())
		}
		worn[g.Slot] = worn[g.Slot] || !p.Pack
		if g.Slot == loot.OffHand && !p.Pack && !s.OffHandFree() {
			bad("gear: an off_hand piece is worn, and the first of the weapons is for both hands, or there is none: want it in the pack")
		}
		w, ok := g.WeaponType()
		if !ok {
			continue
		}
		if !slices.ContainsFunc(s.Weapons, func(o Weapon) bool { return o.ID == w.ID() }) {
			bad("gear: a %s, and the weapons have none", w.ID())
		} else if !p.Pack && s.Weapons[0].ID != w.ID() {
			bad("gear: a %s is worn, and the first of the weapons is %s", w.ID(), s.Weapons[0].ID)
		}
	}
	if s.Essence < 0 || s.Fragments < 0 || s.Embers < 0 || max(s.Essence, s.Fragments, s.Embers) > MostOf {
		bad("essence %d, fragments %d, embers %d: want 0 to %d", s.Essence, s.Fragments, s.Embers, MostOf)
	}
	for id, n := range s.Materials {
		if !slices.Contains(Materials(), id) || n < 0 || n > MostOf {
			bad("material %q, %d of it: want one of %v, and 0 to %d", id, n, Materials(), MostOf)
		}
	}
}

// MostOf is the most a scene gives of essence, of embers or of a material.
const MostOf = 100000

// Materials gives the ids of the materials there are: gear.json's, and then
// each tier's.
func Materials() (ids []string) {
	for _, m := range gear.Built().Materials {
		ids = append(ids, m.ID)
	}
	for _, t := range loot.Built().TierList {
		ids = append(ids, t.Material.ID)
	}
	return ids
}

// Made gives the piece as a keeper owns it, or what is wrong with it. A
// keepsake has only its slot and its id: Kit.GiveKeepsake makes it.
func (p Piece) Made() (gear.Piece, error) {
	none, cat := gear.Piece{}, loot.Built()
	if p.Keepsake != "" {
		k, ok := gear.KeepsakeOf(p.Keepsake)
		if !ok || p != (Piece{Keepsake: p.Keepsake, Pack: p.Pack}) {
			return none, fmt.Errorf("keepsake %q: want a keepsake's id, and nothing else but pack", p.Keepsake)
		}
		return gear.Piece{Slot: k.Slot, Keepsake: k.ID}, nil
	}
	if p.Unique != "" {
		it, ok := cat.Unique(p.Unique)
		if !ok || p != (Piece{Unique: p.Unique, Pack: p.Pack}) {
			return none, fmt.Errorf("unique %q: want one of %v, and nothing else but pack", p.Unique, ids(cat.Uniques[:], func(u loot.Unique) string { return u.ID }))
		}
		return gear.PieceOf(it), nil
	}
	slot, ok := loot.SlotByID(p.Slot)
	if !ok {
		return none, fmt.Errorf("there is no slot %q: want one of %v", p.Slot, ids(slots(), loot.Slot.ID))
	}
	rarity, ok := loot.RarityByID(p.Rarity)
	if !ok || rarity == loot.Legendary {
		return none, fmt.Errorf("%s: rarity %q: want common, uncommon, rare or epic; a legendary piece is a unique, by its id", p.Slot, p.Rarity)
	}
	w := progress.NoWeapon
	if slot == loot.MainHand {
		if w, ok = progress.TypeByID(p.Weapon); !ok || !w.Built() {
			return none, fmt.Errorf("main_hand: want a weapon type, not %q", p.Weapon)
		}
	} else if p.Weapon != "" {
		return none, fmt.Errorf("%s: a weapon type %q: only main_hand has one", p.Slot, p.Weapon)
	}
	if p.Tier == "" {
		return p.spring(slot, rarity, w)
	}
	tier, ok := loot.TierByID(p.Tier)
	if !ok || tier == loot.NoTier {
		return none, fmt.Errorf("%s: there is no tier %q: want one of %v", p.Slot, p.Tier, ids(cat.TierList[:], func(t loot.TierInfo) string { return t.ID }))
	}
	if p.Line != "" || p.Gild != 0 {
		return none, fmt.Errorf("%s: a piece of a tier has no line and no gild: those are a Spring piece's, which has no tier", p.Slot)
	}
	it, ok := cat.Piece(slot, tier, rarity, w)
	if !ok {
		return none, fmt.Errorf("%s: there is no such piece of %s", p.Slot, p.Tier)
	}
	if p.Perk != "" {
		if k, ok := cat.Perk(p.Perk); !ok || !slices.Contains(k.Slots, p.Slot) || !rarity.HasPerk() {
			return none, fmt.Errorf("%s: perk %q: want one of %v, on a rare or epic piece", p.Slot, p.Perk, PerksOf(slot))
		}
		it.Perk = p.Perk
	}
	return gear.PieceOf(it), nil
}

// spring gives a piece of no tier.
func (p Piece) spring(slot loot.Slot, r loot.Rarity, w progress.Type) (gear.Piece, error) {
	none := gear.Piece{}
	line, ok := gear.LineByID(p.Line)
	switch {
	case !gear.Spring(slot):
		return none, fmt.Errorf("%s: want a tier: there is no Spring %s", p.Slot, p.Slot)
	case !gear.SpringRarity(r):
		return none, fmt.Errorf("%s: want a tier: a Spring piece is common, uncommon or epic, not %s", p.Slot, p.Rarity)
	case p.Perk != "":
		return none, fmt.Errorf("%s: want a tier: a Spring piece has no perk", p.Slot)
	case slot == loot.MainHand && p.Line != "":
		return none, fmt.Errorf("main_hand: a line %q: a weapon's is its type's", p.Line)
	case slot == loot.MainHand:
		line = gear.LineOf(w)
	case !ok:
		return none, fmt.Errorf("%s: want a tier, or a Spring piece's line, not %q", p.Slot, p.Line)
	case line == gear.Cloth && (!gear.Armour(slot) || r != loot.Common):
		return none, fmt.Errorf("%s: cloth is only for common armour", p.Slot)
	}
	g := gear.Built().Middle(slot, r, line, w)
	if g.Gild = p.Gild; p.Gild < 0 || p.Gild > gear.MaxGild || p.Gild > 0 && !gear.Gildable(g) {
		return none, fmt.Errorf("%s: gild %d: want 0 to %d, and 0 for one that is not epic", p.Slot, p.Gild, gear.MaxGild)
	}
	return g, nil
}

// PerksOf gives the ids of the perks a slot's Rare and Epic pieces may have.
func PerksOf(s loot.Slot) (of []string) {
	for _, k := range loot.Built().Perks {
		if slices.Contains(k.Slots, s.ID()) {
			of = append(of, k.ID)
		}
	}
	return of
}

func slots() (all []loot.Slot) {
	for s := range loot.Slots {
		all = append(all, s)
	}
	return all
}

func ids[T any](of []T, id func(T) string) (all []string) {
	for _, x := range of {
		all = append(all, id(x))
	}
	return all
}

// Of gives a piece of a kit as a scene has it.
func Of(p gear.Piece) Piece {
	switch {
	case p.Keepsake != "":
		return Piece{Keepsake: p.Keepsake}
	case p.Unique != "":
		return Piece{Unique: p.Unique}
	}
	o := Piece{Slot: p.Slot.ID(), Rarity: p.Rarity.ID(), Perk: p.Perk, Gild: p.Gild}
	if w, ok := p.WeaponType(); ok {
		o.Weapon = w.ID()
	}
	if p.Tier != loot.NoTier {
		o.Tier = p.Tier.ID()
	} else if p.Slot != loot.MainHand {
		o.Line = p.Line.ID()
	}
	return o
}

func (s *Scene) checkPlace(bad func(string, ...any)) {
	p := s.Place
	if p == nil {
		return
	}
	n := 0
	for _, v := range []string{p.Zone, p.Dungeon, p.Spot} {
		if v != "" {
			n++
		}
	}
	if n != 1 {
		bad("place: want one of a zone, a dungeon and a spot")
	}
	if p.Zone != "" {
		if !slices.ContainsFunc(builtZones(), func(z zonefile.Zone) bool { return z.ID == p.Zone }) {
			bad("place: there is no zone %q", p.Zone)
		}
		if !slices.Contains(Roles, p.Site) || p.Nth < 0 {
			bad("place: site %q, number %d: want one of %v, from 1", p.Site, p.Nth, Roles)
		}
	} else if p.Site != "" || p.Nth != 0 || p.Banner {
		bad("place: a site, and no zone")
	}
	if p.Dungeon != "" && dungeon.Built().Any(p.Dungeon) == nil {
		bad("place: there is no dungeon %q", p.Dungeon)
	}
	if p.LastRoom && p.Dungeon == "" {
		bad("place: last_room, and no dungeon")
	}
	if spots := []string{OwnHearth, CentralHearth, TrainingGrounds}; p.Spot != "" && !slices.Contains(spots, p.Spot) {
		bad("place: spot %q: want one of %v", p.Spot, spots)
	}
}
