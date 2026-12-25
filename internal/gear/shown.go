package gear

import (
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Shown is what others see of a worn piece: its tier, and a signature piece's
// id. A Spring piece shows as nothing: it has no look of its own yet.
type Shown struct {
	Tier   loot.Tier
	Unique string
}

// Shown gives what a keeper with a weapon type in hand is seen in, by slot.
// The weapon worn shows only while it is the one in hand, and the off-hand
// piece only beside a weapon for one hand: a type lent for a run may be neither.
func (k Kit) Shown(hand progress.Type) (out [loot.Slots]Shown) {
	for s := range loot.Slots {
		if p, ok := k.WornIn(s); ok && p.active(hand) {
			out[s] = Shown{Tier: p.Tier, Unique: p.Unique}
		}
	}
	return out
}

// active says whether a worn piece applies with the weapon actually in hand.
func (p Piece) active(hand progress.Type) bool {
	switch p.Slot {
	case loot.MainHand:
		f, ok := p.WeaponType()
		return ok && f == hand
	case loot.OffHand:
		return !hand.Built() || !loot.Built().Weapons[hand].TwoHanded
	}
	return true
}
