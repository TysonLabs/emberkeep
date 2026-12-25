package gear

import (
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The record's forms 1 to 3 (#323), and what a kit of theirs becomes (#604).
// These are the numbers of old saved worlds: nothing here changes with the
// game's slots, rarities or tuning.
//
//	form 1: the counts and materials as now; the pieces; the 7 slots' worn ids
//	form 2 (#367 part 4): then EndBossDry
//	form 3 (#461): each weapon has its type, and each piece its keepsake
//
// A piece was its id, slot, quality, line, damage, armour, health, essence and
// gild, and in form 3 its weapon type if it was a weapon, and its keepsake.

// olderPieces is the most pieces an earlier form held.
const olderPieces = 1000

// The slots of forms 1 to 3, by their numbers there.
const (
	olderWeapon = iota
	olderHead
	olderChest
	olderArms
	olderHands
	olderLegs
	olderCharm
	olderSlots
)

// slotSince is where a piece of each older slot is worn now.
var slotSince = [olderSlots]loot.Slot{
	olderWeapon: loot.MainHand,
	olderHead:   loot.Helm,
	olderChest:  loot.Chest,
	olderArms:   loot.Boots,
	olderHands:  loot.Gloves,
	olderLegs:   loot.Legs,
	olderCharm:  loot.Amulet,
}

// raritySince is what each older quality is now: Common, Uncommon, and
// Ember-Forged, which is Epic.
var raritySince = [...]loot.Rarity{loot.Common, loot.Uncommon, loot.Epic}

// older reads what follows the form in a record of forms 1 to 3, and converts
// it. Nothing is lost: every piece keeps its id, its place, its gild and what
// it did, every count stays, and what was worn is worn. A number that a piece
// of its slot never used is left out.
//
//   - A weapon's damage is its attack, armour's armour its defense, and a
//     charm's essence is its health now, as an amulet.
//   - Each Sword & Shield also gives a shield (shieldOf), after all the pieces
//     and in their order, with the next ids. It is worn if the weapon is, else
//     it is in the pack, which may then hold more than its size.
func (r *reader) older(t *Tuning, form uint64) Kit {
	k := r.counts(t, false)
	n := int(r.num(olderPieces))
	seen, kept := map[uint32]bool{}, map[string]bool{}
	for i := 0; i < n && r.failed == nil; i++ {
		p := r.olderPiece(i+1, form)
		switch {
		case r.failed != nil:
		case p.Keepsake != "" && kept[p.Keepsake]:
			r.fail("keepsake %q is there twice", p.Keepsake)
		case p.ID == 0 || p.ID >= k.Next || seen[p.ID]:
			r.fail("piece %d has id %d: 0, twice or not below %d", i+1, p.ID, k.Next)
		}
		seen[p.ID], kept[p.Keepsake] = true, true
		k.Pieces = append(k.Pieces, p)
	}
	if n := r.num(1 << 10); r.failed == nil && n != olderSlots {
		r.fail("it has %d slots, want %d", n, olderSlots)
	}
	for _, s := range slotSince {
		id := uint32(r.num(maxNext))
		if id == 0 || r.failed != nil {
			continue
		}
		if p, ok := k.Piece(id); !ok || p.Slot != s {
			r.fail("slot %s wears piece %d, which it does not have or is of another slot", s.ID(), id)
		}
		k.Worn[s] = id
	}
	if form >= 2 {
		k.EndBossDry = int(r.num(maxCount))
	}
	if r.failed != nil {
		return Kit{}
	}
	for _, p := range k.Pieces { // those read: the shields are added to k.Pieces
		if f, ok := p.WeaponType(); !ok || f != progress.SwordShield {
			continue
		}
		if k.Next >= maxNext {
			r.fail("it has no id left for the shield of piece %d", p.ID)
			return Kit{}
		}
		shield := k.add(shieldOf(p))
		if k.IsWorn(p.ID) {
			k.Worn[loot.OffHand] = shield.ID
		}
	}
	return k
}

// shieldOf gives the shield of an older Sword & Shield, which is a weapon and
// an off-hand piece now: of the same rarity and look. It has no numbers, as the
// weapon keeps all of them, and so no gild.
func shieldOf(sword Piece) Piece {
	return Piece{Slot: loot.OffHand, Rarity: sword.Rarity, Line: sword.Line}
}

// olderPiece reads the ith piece of an earlier form, one that could be then: a
// weapon or a charm of a family's line, cloth only common armour, a gild only
// on an Ember-Forged piece and a type of the line's family.
func (r *reader) olderPiece(i int, form uint64) Piece {
	p := Piece{ID: uint32(r.num(maxNext))}
	slot := int(r.num(olderSlots - 1))
	p.Slot, p.Rarity, p.Line = slotSince[slot], raritySince[r.num(uint64(len(raritySince)-1))], Line(r.num(uint64(Cloth)))
	damage, armour, health, essence := int(r.num(maxStat)), int(r.num(maxStat)), int(r.num(maxStat)), int(r.num(maxStat))
	p.Gild = int(r.num(MaxGild))
	switch slot {
	case olderWeapon:
		p.Attack = damage
		// Before form 3 a weapon was the basic one of its line.
		f, ok := p.Line.Family()
		if ok {
			p.Type = f.Basic()
		}
		if form >= 3 {
			p.Type = progress.Type(r.num(uint64(progress.Types - 1)))
			if of, _ := p.Type.Family(); ok && of != f {
				r.fail("piece %d is a %s, not of the %s line", i, p.Type.ID(), f.ID())
			}
			p.Type, _ = p.WeaponType()
		}
	case olderCharm:
		p.Health = essence
	default:
		p.Defense, p.Health = armour, health
	}
	if form >= 3 {
		p.Keepsake = r.id("a keepsake")
	}
	switch {
	case p.Line == Cloth && (!Armour(p.Slot) || p.Rarity != loot.Common):
		r.fail("piece %d is cloth but not common armour", i)
	case p.Gild > 0 && p.Rarity != loot.Epic:
		r.fail("piece %d is gilded but not ember-forged", i)
	}
	return p
}
