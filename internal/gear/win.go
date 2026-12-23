package gear

import (
	"fmt"
	"math"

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
}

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
	if w.Slot != "" && w.Slot != slotIDs[Weapon] {
		return fmt.Errorf("%s.slot: %q is not \"\" or %q", at, w.Slot, slotIDs[Weapon])
	}
	return nil
}

// Reward rolls a win for one keeper with a weapon of hand in their hands,
// and gives it to them, as Loot does: each keeper's own, a piece of the
// hand's line, essence more by the worn charm's Essence, and a piece that
// finds the pack full broken down at once. A win CheckWin refuses gives
// nothing.
func (k Kit) Reward(t *Tuning, w Win, hand progress.Type, r Rand) (Kit, Found) {
	if t.CheckWin("win", w) != nil {
		return k, Found{}
	}
	bare := !hand.Built()
	hand = dropsFor(hand)
	n := k.clone()
	var f Found
	more := 1 + t.Stats(k, hand).Essence/100
	f.Essence = int(math.Round(float64(between(r, w.Essence)) * more))
	if w.Material != "" && r.Float64() < w.Chance {
		f.Materials = map[string]int{w.Material: between(r, w.Count)}
	}
	if r.Float64() < w.PieceChance {
		q := Common
		if r.Float64() < w.UncommonShare {
			q = Uncommon
		}
		s := Weapon
		if w.Slot == "" || bare {
			s = dropSlot(bare, r)
		}
		p := t.roll(s, q, LineOf(hand), hand, r)
		if n.packFull(t) {
			b := t.BreakDownGives(n, p)
			f.Essence += b.Essence
			f.Fragments += b.Fragments
		} else {
			f.Pieces = append(f.Pieces, n.add(p))
		}
	}
	n.Essence = min(maxCount, n.Essence+f.Essence)
	n.Fragments = min(maxCount, n.Fragments+f.Fragments)
	for id, c := range f.Materials {
		n.Materials[id] = min(maxCount, n.Materials[id]+c)
	}
	return n, f
}
