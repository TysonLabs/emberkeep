// Package loot has the rules of the Loot & Gear system (#604): the ten
// equipment slots, the five rarities, the six material tiers, a piece's
// three numbers and its perk, and how two pieces compare. The Catalogue has
// every piece, what it costs, what it gives back and what drops it, and
// Worn is what a keeper wears. The design is in docs/loot_and_gear.md.
//
// Nothing here is saved or sent yet: package gear still has the seven slots
// of #323. It takes these over in a change of its own, with an upgrade of
// saved worlds.
//
// It does not use the graphics library.
package loot

import "github.com/TysonLabs/emberkeep/internal/progress"

// Slot is where a piece is worn. Its number will be saved: add new slots at
// the end.
type Slot int

const (
	Helm Slot = iota
	Chest
	Legs
	Boots
	Gloves
	Cape
	Amulet
	Ring
	MainHand
	OffHand
	// Slots is how many there are.
	Slots
)

var slotIDs = [Slots]string{"helm", "chest", "legs", "boots", "gloves", "cape", "amulet", "ring", "main_hand", "off_hand"}

// ID gives a slot's id, as the data files name it, and "" for no slot.
func (s Slot) ID() string {
	if s < 0 || s >= Slots {
		return ""
	}
	return slotIDs[s]
}

// Rarity is how rare a piece is. Its number will be saved: add new ones at
// the end.
type Rarity int

const (
	Common Rarity = iota
	Uncommon
	Rare
	Epic
	Legendary
	// Rarities is how many there are.
	Rarities
)

var rarities = [Rarities]struct{ id, name, colour string }{
	{"common", "Common", "#E6EAF2"},
	{"uncommon", "Uncommon", "#3CD070"},
	{"rare", "Rare", "#4BA3FF"},
	{"epic", "Epic", "#A56BFF"},
	{"legendary", "Legendary", "#F5C451"},
}

func (r Rarity) known() bool { return r >= 0 && r < Rarities }

// ID gives a rarity's id, as the data files and the pictures name it.
func (r Rarity) ID() string {
	if !r.known() {
		return ""
	}
	return rarities[r].id
}

// Name gives a rarity's name on screen.
func (r Rarity) Name() string {
	if !r.known() {
		return ""
	}
	return rarities[r].name
}

// Colour gives a rarity's locked colour, "#RRGGBB". None is near the
// danger orange #FF8A24 or red #FF5A1F.
func (r Rarity) Colour() string {
	if !r.known() {
		return ""
	}
	return rarities[r].colour
}

// HasPerk says whether pieces of a rarity may have a perk: Rare and above.
func (r Rarity) HasPerk() bool { return r >= Rare && r < Rarities }

// Tier is what a crafted piece is made of, one for each zone. Its number
// will be saved: add new ones at the end.
type Tier int

const (
	// NoTier is a piece from before the tiers: the Spring gear of #323.
	NoTier Tier = iota
	MeadowCopper
	CragCrystal
	BogHide
	AmberGilt
	AshenObsidian
	HeartfireDragonscale
	// Tiers is one more than the last tier.
	Tiers
)

// The ids are the folders of Design's models (models/gear/tiers).
var tierIDs = [Tiers]string{"", "meadow_copper", "crag_crystal", "bog_hide", "amber_gilt", "ashen_obsidian", "heartfire_dragonscale"}

// ID gives a tier's id, and "" for NoTier.
func (t Tier) ID() string {
	if t < 0 || t >= Tiers {
		return ""
	}
	return tierIDs[t]
}

// Numbers are the only three numbers a piece has.
type Numbers struct {
	Attack, Defense, Health int
}

// Item is one piece as the game shows and compares it.
type Item struct {
	Slot   Slot
	Rarity Rarity
	Tier   Tier
	Numbers
	// Perk is the id of its one perk, "" for none.
	Perk string
	// Unique is the id of the signature piece it is, "" for a crafted or
	// an ordinary one.
	Unique string
	// Weapon is a main-hand piece's type; NoWeapon for every other piece.
	Weapon progress.Type
	// TwoHanded says that a main-hand piece leaves the off-hand empty.
	TwoHanded bool
}

// Change gives what wearing item in place of worn changes in each number:
// above 0 is better. worn is nil for an empty slot.
//
// It compares one slot only. A two-handed weapon also takes off the
// off-hand piece: ChangeAll counts that.
func Change(item Item, worn *Item) Numbers {
	return ChangeAll(item, worn)
}

// ChangeAll is Change against every piece that comes off for item: the one
// in its slot, and for a two-handed weapon the off-hand piece, or for an
// off-hand piece the two-handed weapon. A nil piece counts as nothing.
func ChangeAll(item Item, off ...*Item) Numbers {
	d := item.Numbers
	for _, o := range off {
		if o == nil {
			continue
		}
		d.Attack -= o.Attack
		d.Defense -= o.Defense
		d.Health -= o.Health
	}
	return d
}
