package main

import (
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Keepers are seen in the gear of the tiers that they wear (#604): the player
// from their own kit, a friend from their Outfit.

// gearLook gives the look of the gear seen on a keeper with a weapon type in
// hand. A tier has a sword for the Sword & Shield alone: a weapon of another
// type keeps its own look, but for a signature piece. A piece with no model of
// its own shows as its tier's.
func gearLook(seen [loot.Slots]gear.Shown, hand progress.Type) (l figure.Look) {
	for s, p := range seen {
		slot := loot.Slot(s)
		if i := modelOfUnique(p.Unique); i != "" && l.Put(slot, i) == nil {
			continue
		}
		if slot == loot.MainHand && hand != progress.SwordShield {
			continue
		}
		_ = l.Put(slot, p.Tier.ID()) // an amulet and a ring do not show
	}
	return l
}

// modelOfUnique names a signature piece's model, or gives "".
func modelOfUnique(id string) string {
	for _, u := range loot.Built().Uniques {
		if u.ID == id {
			return u.Model
		}
	}
	return ""
}

// dressedKey is a character in a look.
type dressedKey struct {
	of   *figure.Model
	look figure.Look
}

// dressedModels are the characters in gear made so far. Each is made as it is
// first seen, on the drawing thread, and kept (weaponsMade).
var dressedModels = map[dressedKey]*figure.Model{}

// dressed gives a character with a look on, or the character itself with
// nothing to show or when the look cannot be made.
func dressed(m *figure.Model, l figure.Look) *figure.Model {
	if l == (figure.Look{}) {
		return m
	}
	k := dressedKey{m, l}
	d, ok := dressedModels[k]
	if !ok {
		d = m
		if made, err := figure.Dress(m, l, withGPU); err == nil {
			d = &made
		}
		dressedModels[k] = d
	}
	return d
}

// ownModel gives the player's own character in the gear they wear.
func (g *game) ownModel() *figure.Model {
	hand := g.inHand()
	return dressed(&models[g.model], gearLook(g.kit().Shown(hand), hand))
}

// inHands puts the worn pieces in the place of what a weapon type gives the
// hands (figure.Model.Hands). Empty hands stay empty: in Build Mode, and while
// the weapon stands in the ground.
func inHands(m *figure.Model, main, off *figure.Item) (_, _ *figure.Item) {
	if main == nil && off == nil {
		return nil, nil
	}
	return m.Hands(main, off)
}
