package server

import (
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/madelook"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// sinceBuilt puts what a saved world says of a player in the words of this
// game, which may have more weapon types than the one that wrote it
// (#468): each later type is locked and as new. Gear from before #604 is in
// today's slots and rarities, with a shield for each Sword & Shield.
func (fp fixturePlayer) sinceBuilt(got fixturePlayer) fixturePlayer {
	if fp.Weapons != nil {
		fp.Weapons = append([]fixtureWeapon(nil), fp.Weapons...)
		for _, w := range got.Weapons[min(len(fp.Weapons), len(got.Weapons)):] {
			fp.Weapons = append(fp.Weapons, fixtureWeapon{ID: w.ID, Level: 1, Locked: true, Perks: make([]uint8, len(w.Perks)), Loadout: make([]uint8, len(w.Loadout))})
		}
	}
	if s, rest, err := madelook.ReadShelf(fp.Looks); fp.Looks != nil && err == nil && len(rest) == 0 {
		fp.Looks = s.Append(nil)
	}
	if fp.Kit != nil {
		fp = fp.sinceTiers()
	}
	return fp
}

// sinceTiers puts gear from before #604 as the owner's approved table has it.
func (fp fixturePlayer) sinceTiers() fixturePlayer {
	slots := [7]loot.Slot{loot.MainHand, loot.Helm, loot.Chest, loot.Boots, loot.Gloves, loot.Legs, loot.Amulet}
	worn, next := make([]uint32, loot.Slots), uint32(0)
	for i, id := range fp.Worn {
		worn[slots[i]] = id
	}
	shields := []gear.Piece{}
	for _, k := range fp.Kit {
		next = max(next, uint32(k[0])+1)
	}
	for _, k := range fp.Kit {
		p := gear.Piece{ID: uint32(k[0]), Slot: slots[k[1]], Rarity: [3]loot.Rarity{loot.Common, loot.Uncommon, loot.Epic}[k[2]], Line: gear.Line(k[3]),
			Numbers: loot.Numbers{Attack: k[4], Defense: k[5], Health: k[6] + k[7]}, Gild: k[8], Keepsake: fp.Keepsakes[uint32(k[0])]}
		if p.Slot == loot.MainHand {
			p.Type = progress.Family(k[3]).Basic()
			if f, ok := progress.TypeByID(fp.Types[p.ID]); ok {
				p.Type = f
			}
			if p.Type == progress.SwordShield {
				shields = append(shields, gear.Piece{ID: next, Slot: loot.OffHand, Rarity: p.Rarity})
				if worn[loot.MainHand] == p.ID {
					worn[loot.OffHand] = next
				}
				next++
			}
		}
		fp.Gear = append(fp.Gear, p)
	}
	fp.Gear, fp.Worn, fp.Kit = append(fp.Gear, shields...), worn, nil
	return fp
}
