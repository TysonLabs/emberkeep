package gear

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Win is a reward whose numbers are in another file than gear.json: the
// Keep's chests, its creatures' drops by level and its bounties (part
// K10, data/keep/loot.json and data/keep/bounties.json). Essence always;
// a material at its chance; a piece at its chance, uncommon at its share
// of those, of the weapon slot or any slot.
type Win struct {
	Essence       Range   `json:"essence"`
	Material      string  `json:"material,omitempty"`
	Chance        float64 `json:"chance,omitempty"`
	Count         Range   `json:"count,omitempty"`
	PieceChance   float64 `json:"piece_chance,omitempty"`
	UncommonShare float64 `json:"uncommon_share,omitempty"`
	// Slot is the piece's slot: "weapon", or "" for any slot.
	Slot string `json:"slot,omitempty"`
	// Tier is that of the zone it was won in, which its piece is of. The
	// server sets it; a file does not have it. The Keep's own wins are of no
	// zone, and give Spring pieces (loot.NoTier).
	Tier loot.Tier `json:"-"`
}

// winWeapon is the Slot that asks for a weapon.
const winWeapon = "weapon"

// CheckWin checks a win against the tuning: essence 0 to 1000000, least
// first; a material that is one of the materials, with a chance and a
// count of 1 to 1000; chances from 0 to 1; a slot that is "" or "weapon".
func (t *Tuning) CheckWin(at string, w Win) error {
	if err := w.Essence.check(at+".essence", 0, 1e6); err != nil {
		return err
	}
	if w.Material != "" || w.Chance != 0 || w.Count != (Range{}) {
		if t.Material(w.Material) < 0 {
			return fmt.Errorf("%s.material: %q is not one of materials", at, w.Material)
		}
		if err := w.Count.check(at+".count", 1, 1000); err != nil {
			return err
		}
		if err := chance(at+".chance", w.Chance); err != nil {
			return err
		}
	}
	if err := chance(at+".piece_chance", w.PieceChance); err != nil {
		return err
	}
	if err := chance(at+".uncommon_share", w.UncommonShare); err != nil {
		return err
	}
	if w.Slot != "" && w.Slot != winWeapon {
		return fmt.Errorf("%s.slot: %q is not \"\" or %q", at, w.Slot, winWeapon)
	}
	return nil
}

// Reward rolls a win for one keeper with a weapon of hand in their hands,
// and gives it to them, as Loot does: each keeper's own, a piece for the hand
// and of the win's tier, and a piece that finds the pack full broken down at
// once. A win CheckWin refuses gives nothing.
func (k Kit) Reward(t *Tuning, w Win, hand progress.Type, r Rand) (Kit, Found) {
	if t.CheckWin("win", w) != nil {
		return k, Found{}
	}
	bare := !hand.Built()
	hand = dropsFor(hand)
	n := k.clone()
	f := Found{Essence: between(r, w.Essence)}
	if w.Material != "" && r.Float64() < w.Chance {
		f.Materials = map[string]int{w.Material: between(r, w.Count)}
	}
	if r.Float64() < w.PieceChance {
		q := loot.Common
		if r.Float64() < w.UncommonShare {
			q = loot.Uncommon
		}
		f.add(n.drop(t, w.Tier, q, hand, bare, w.Slot == winWeapon, r))
	}
	n.keep(f)
	return n, f
}
