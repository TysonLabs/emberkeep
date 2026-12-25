package gear

import (
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Source is a kind of win that drops loot. Its number is sent: add new
// sources at the end.
type Source int

const (
	FromEnemy       Source = iota // a dungeon enemy defeated
	FromStrongEnemy               // a stronger dungeon enemy
	FromBoss                      // a solo dungeon's boss
	FromChest                     // a chest opened
	FromEndBoss                   // the tier's end boss
	// Sources is how many there are.
	Sources
)

// Found is what one win gave a keeper, for the game's toasts.
type Found struct {
	// Pieces are the pieces got, as they are in the kit now.
	Pieces    []Piece
	Essence   int
	Materials map[string]int
	Fragments int
	Embers    int
}

// Empty says whether nothing was found.
func (f Found) Empty() bool {
	return len(f.Pieces) == 0 && f.Essence == 0 && len(f.Materials) == 0 && f.Fragments == 0 && f.Embers == 0
}

// dropsFor gives the type the pieces of a win are for: the one in hand, or
// the Sword & Shield for empty hands, as cloth is never dropped.
func dropsFor(hand progress.Type) progress.Type {
	if !hand.Built() {
		return progress.SwordShield
	}
	return hand
}

// drop gives a keeper a piece that drops for the weapon type hand, in n, a
// clone: a piece of a tier, or a Spring one for loot.NoTier. weapon asks for a
// main-hand piece; else it is of any slot, but never a weapon for a keeper with
// bare hands, who has not learned to hold one yet (#466). One that finds the
// pack full is broken down at once, and what it gives is found in its place.
func (n *Kit) drop(t *Tuning, tier loot.Tier, q loot.Rarity, hand progress.Type, bare, weapon bool, r Rand) (f Found) {
	s := loot.MainHand
	if !weapon || bare {
		var slots []loot.Slot
		for s := range loot.Slots {
			if (tier != loot.NoTier || Spring(s)) && !(bare && s == loot.MainHand) {
				slots = append(slots, s)
			}
		}
		s = slots[r.IntN(len(slots))]
	}
	var p Piece
	if it, ok := loot.Built().Piece(s, tier, q, hand); ok {
		p = PieceOf(it)
	} else {
		p = t.roll(s, q, LineOf(hand), hand, r)
	}
	if !n.packFull(t) {
		f.Pieces = []Piece{n.add(p)}
		return f
	}
	b := t.BreakDownGives(*n, p)
	f.Essence, f.Fragments = b.Essence, b.Fragments
	if b.Stuff.Count > 0 {
		f.Materials = map[string]int{b.Stuff.Material: b.Stuff.Count}
	}
	return f
}

// add adds what o found to f.
func (f *Found) add(o Found) {
	f.Pieces = append(f.Pieces, o.Pieces...)
	f.Essence, f.Fragments, f.Embers = f.Essence+o.Essence, f.Fragments+o.Fragments, f.Embers+o.Embers
	for id, n := range o.Materials {
		if f.Materials == nil {
			f.Materials = map[string]int{}
		}
		f.Materials[id] += n
	}
}

// keep adds the counts of what was found to k, a clone: its pieces are in k
// already.
func (k *Kit) keep(f Found) {
	k.gain(f.Essence, f.Fragments, f.Embers)
	for id, n := range f.Materials {
		k.gain(0, 0, 0, loot.Stuff{Material: id, Count: n})
	}
}

// Loot rolls what a win of a source gives one keeper with a weapon of
// hand in their hands, and gives it to them. Each keeper's loot is their
// own: the server calls it once for each. Loot is for the weapon in hand:
// a weapon that drops is of that type, and armour of its line. Its pieces are
// Spring ones, as a dungeon is in no zone with a tier; a zone's win is a Win
// with its Tier (Reward). Fragments forge any Spring piece. A piece that finds
// the pack full is broken down at once, and what it gives is found in its
// place. The end boss's Epic piece comes at its chance, and surely after
// EmberForgedPity defeats without one (Kit.EndBossDry); a piece broken down for
// a full pack still counts.
func (k Kit) Loot(t *Tuning, from Source, hand progress.Type, r Rand) (Kit, Found) {
	bare := !hand.Built()
	hand = dropsFor(hand)
	n := k.clone()
	var f Found
	material := func(d MaterialDrop) {
		f.Essence = between(r, d.Essence)
		if r.Float64() < d.Chance {
			f.Materials = map[string]int{d.Material: between(r, d.Count)}
		}
	}
	l := t.Loot
	switch from {
	case FromEnemy:
		material(l.Enemy)
	case FromStrongEnemy:
		material(l.StrongEnemy)
	case FromBoss:
		material(l.Boss)
	case FromChest:
		f.Essence = between(r, l.Chest.Essence)
		if r.Float64() < l.Chest.PieceChance {
			q := loot.Common
			if r.Float64() < l.Chest.UncommonShare {
				q = loot.Uncommon
			}
			f.add(n.drop(t, loot.NoTier, q, hand, bare, false, r))
		}
	case FromEndBoss:
		f.Essence, f.Embers = between(r, l.EndBoss.Essence), l.EndBoss.Embers
		// The chance is rolled every time, so the rolls stay as they
		// were; the pity makes a dry run's last defeat a sure one.
		if r.Float64() < l.EndBoss.EmberForgedChance || t.PityLeft(k) == 1 {
			f.add(n.drop(t, loot.NoTier, loot.Epic, hand, bare, false, r))
			n.EndBossDry = 0
		} else {
			f.Fragments = l.EndBoss.Fragments
			n.EndBossDry = min(maxCount, n.EndBossDry+1)
		}
	default:
		return k, Found{}
	}
	n.keep(f)
	return n, f
}
