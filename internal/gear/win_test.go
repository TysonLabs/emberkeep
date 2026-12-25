package gear

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// A win gives its essence, its material at its chance and its piece at
// its chance, of the hand's line; uncommon at its share; a weapon when it
// names the weapon slot.
func TestAWin(t *testing.T) {
	tu := Built()
	k := Start(tu, progress.Bow)
	w := Win{Essence: Range{5, 5}, Material: "bright_sap", Chance: 1, Count: Range{2, 2}, PieceChance: 1, UncommonShare: 1, Slot: "weapon"}
	n, f := k.Reward(tu, w, progress.Bow, fixed(0.5))
	if f.Essence != 5 || f.Materials["bright_sap"] != 2 || len(f.Pieces) != 1 {
		t.Fatalf("found %+v", f)
	}
	p := f.Pieces[0]
	if p.Slot != loot.MainHand || p.Rarity != loot.Uncommon || p.Line != Ranged {
		t.Errorf("the piece is %+v, want an uncommon Bramble weapon", p)
	}
	if n.Essence != k.Essence+5 || n.Materials["bright_sap"] != 2 || len(n.Pieces) != len(k.Pieces)+1 {
		t.Errorf("the kit did not get the win: %+v", n)
	}
	if len(k.Pieces) == len(n.Pieces) || k.Materials["bright_sap"] != 0 {
		t.Error("the old kit changed")
	}
	// Under the chances: essence only, and a common piece of any slot.
	_, f = k.Reward(tu, Win{Essence: Range{1, 1}, Material: "root_fibre", Chance: 0.4, Count: Range{1, 1}, PieceChance: 0.6, UncommonShare: 0.4}, progress.Bow, fixed(0.5))
	if f.Essence != 1 || len(f.Materials) != 0 || len(f.Pieces) != 1 || f.Pieces[0].Rarity != loot.Common {
		t.Errorf("found %+v", f)
	}
	// A win the tuning refuses gives nothing.
	if _, f = k.Reward(tu, Win{Essence: Range{1, 1}, Material: "gold", Chance: 1, Count: Range{1, 1}}, progress.Bow, fixed(0.5)); !f.Empty() {
		t.Errorf("a bad win found %+v", f)
	}
}

// A piece that finds the pack full is broken down at once, as loot's.
func TestAWinWithAFullPack(t *testing.T) {
	tu := Built()
	k := Start(tu, progress.SwordShield)
	for len(k.Pack()) < tu.PackSize {
		k, _ = k.Reward(tu, Win{PieceChance: 1}, progress.SwordShield, seeded(uint64(len(k.Pieces))))
	}
	n, f := k.Reward(tu, Win{PieceChance: 1, UncommonShare: 1}, progress.SwordShield, fixed(0.5))
	if len(f.Pieces) != 0 || f.Essence != tu.BreakDown.Essence[quality(loot.Uncommon)] || len(n.Pieces) != len(k.Pieces) {
		t.Errorf("a full pack: found %+v", f)
	}
}

func TestAWinsCheck(t *testing.T) {
	tu := Built()
	for _, w := range []Win{
		{Essence: Range{3, 1}},
		{Essence: Range{-1, 1}},
		{Material: "root_fibre", Chance: 1},
		{Material: "root_fibre", Chance: 2, Count: Range{1, 1}},
		{Chance: 1, Count: Range{1, 1}},
		{PieceChance: -0.1},
		{UncommonShare: 1.1},
		{Slot: "head"},
	} {
		if tu.CheckWin("w", w) == nil {
			t.Errorf("%+v was not refused", w)
		}
	}
}
