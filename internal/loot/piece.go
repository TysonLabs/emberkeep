package loot

import "github.com/TysonLabs/emberkeep/internal/progress"

// known says whether a tier is one of the six.
func (t Tier) known() bool { return t > NoTier && t < Tiers }

// Tier gives what the catalogue says of a tier, and false for NoTier.
func (c *Catalogue) Tier(t Tier) (TierInfo, bool) {
	if !t.known() {
		return TierInfo{}, false
	}
	return c.TierList[t-1], true
}

// TierOf gives the tier of a zone or a raid, and false for a zone with
// none.
func (c *Catalogue) TierOf(zone string) (Tier, bool) {
	for i, t := range c.TierList {
		if t.Zone == zone {
			return Tier(i + 1), true
		}
	}
	return NoTier, false
}

// Piece gives the piece of a slot, a tier and a rarity, with no perk. The
// same three always give the same numbers. A main-hand piece is of a weapon
// type; weapon is not used for the others. ok is false for a piece there
// cannot be.
func (c *Catalogue) Piece(s Slot, t Tier, r Rarity, weapon progress.Type) (_ Item, ok bool) {
	if s < 0 || s >= Slots || !t.known() || !r.known() {
		return Item{}, false
	}
	item := Item{Slot: s, Rarity: r, Tier: t, Weapon: progress.NoWeapon}
	if s == MainHand {
		if !weapon.Built() {
			return Item{}, false
		}
		item.Weapon, item.TwoHanded = weapon, c.Weapons[weapon].TwoHanded
	}
	row := c.row(item)
	n := func(i int) int {
		return row.Start[i] + int(t-MeadowCopper)*row.PerTier[i] + int(r)*row.PerRarity[i]
	}
	item.Numbers = Numbers{Attack: n(0), Defense: n(1), Health: n(2)}
	return item, true
}

// row gives the row of a piece whose slot is known.
func (c *Catalogue) row(it Item) Row {
	if it.Slot == MainHand && it.TwoHanded {
		return c.Rows[twoHandedRow]
	}
	return c.Rows[it.Slot]
}

// Unique gives a signature piece by its id, and false for none.
func (c *Catalogue) Unique(id string) (Item, bool) {
	for _, u := range c.uniques {
		if u.Unique == id {
			return u, true
		}
	}
	return Item{}, false
}

// UniquesOf gives a tier's signature pieces that can drop: those with a model.
func (c *Catalogue) UniquesOf(t Tier) (out []Item) {
	for i, u := range c.uniques {
		if u.Tier == t && c.Uniques[i].Model != "" {
			out = append(out, u)
		}
	}
	return out
}

// Name gives a piece's name on screen, without its rarity: "Copper Cap",
// "Crystal Bow", "Bog-Walker Boots".
func (c *Catalogue) Name(it Item) string {
	for _, u := range c.Uniques {
		if u.ID == it.Unique {
			return u.Name
		}
	}
	t, ok := c.Tier(it.Tier)
	switch {
	case it.Slot < 0 || it.Slot >= Slots:
		return "?"
	case it.Slot == MainHand && it.Weapon >= 0 && it.Weapon < progress.Types:
		if noun := c.Weapons[it.Weapon].Noun; ok {
			return t.WeaponWord + " " + noun
		} else {
			return noun
		}
	case !ok || it.Slot == MainHand:
		return c.SlotList[it.Slot].Noun
	}
	return t.Pieces[it.Slot.ID()]
}

// Perk gives a perk by its id, and false for none.
func (c *Catalogue) Perk(id string) (Perk, bool) {
	for _, p := range c.Perks {
		if p.ID == id {
			return p, true
		}
	}
	return Perk{}, false
}

// Stuff is an amount of a material.
type Stuff struct {
	// Material is its id, "" for none.
	Material string
	Count    int
}

// Recipe gives the piece that crafting makes in a slot and a tier, and what
// it costs: only the tier's own material. Every piece but a unique can be
// crafted, by a keeper of any level.
func (c *Catalogue) Recipe(s Slot, t Tier, weapon progress.Type) (Item, Stuff, bool) {
	item, ok := c.Piece(s, t, c.crafted, weapon)
	if !ok {
		return Item{}, Stuff{}, false
	}
	return item, Stuff{c.TierList[t-1].Material.ID, c.row(item).Cost}, true
}

// Salvage gives what a piece gives back: some of its tier's material, more
// for a rarer piece, and always less than any piece costs. A piece from
// before the tiers gives none of it.
func (c *Catalogue) Salvage(it Item) (Stuff, bool) {
	t, ok := c.Tier(it.Tier)
	if !ok || !it.Rarity.known() {
		return Stuff{}, false
	}
	return Stuff{t.Material.ID, c.Salvaged[it.Rarity]}, true
}
