package gear

import (
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// A weapon has a type of its line's family, and one without counts as the
// line's basic type.
func TestAWeaponHasAType(t *testing.T) {
	tn := Built()
	for f := range progress.Type(progress.Basics) {
		if w, ok := (Piece{Slot: loot.MainHand, Line: LineOf(f)}).WeaponType(); !ok || w != f {
			t.Errorf("a %s with no type is a %v", f.ID(), w)
		}
		k, p, err := rich(Start(tn, 0)).CraftType(tn, loot.MainHand, LineOf(f), f, seeded(1))
		if err != nil || p.Type != f {
			t.Errorf("crafted %+v, %v", p, err)
		}
		if _, p, _ = k.ForgeType(tn, loot.MainHand, LineOf(f), progress.NoWeapon, seeded(1)); p.Type != f {
			t.Errorf("forged %+v, want the line's basic type", p)
		}
	}
	if _, ok := (Piece{Slot: loot.MainHand, Line: Cloth}).WeaponType(); ok {
		t.Error("a cloth weapon has a type")
	}
	// Every planned type has the line of its family.
	if LineOf(progress.HerbSatchel) != Support || LineOf(progress.GreatAxe) != Melee || LineOf(progress.NoWeapon) != Cloth {
		t.Error("a type's line is not its family's")
	}
	// Empty hands still find pieces that can be.
	for n := range uint64(40) {
		k, _ := Start(tn, 0).Loot(tn, FromChest, progress.NoWeapon, seeded(n))
		if _, err := ReadRecord(k.Append(nil), tn); err != nil {
			t.Fatalf("loot for empty hands: %v", err)
		}
	}
}

// A keepsake is kept: saved, one of each, never broken down, given away or
// taken for a second piece, and still itself when it is made stronger.
func TestAKeepsakeIsKept(t *testing.T) {
	tn := Built()
	k := rich(Start(tn, progress.Bow))
	boots := k.add(Piece{Slot: loot.Legs, Line: Support, Rarity: loot.Common, Numbers: loot.Numbers{Defense: 3}, Keepsake: "gardeners_boots"})
	ember := k.add(Piece{Slot: loot.Legs, Line: Support, Rarity: loot.Epic, Keepsake: "night_boots"})
	plain := k.add(Piece{Slot: loot.Legs, Line: Support, Rarity: loot.Epic})
	got, err := ReadRecord(k.Append(nil), tn)
	if err != nil || !got.Equal(k) {
		t.Fatalf("read %+v, %v", got, err)
	}
	if p, ok := got.Keepsake("gardeners_boots"); !ok || p != boots {
		t.Errorf("the boots are %+v", p)
	}
	if _, ok := got.Keepsake(""); ok {
		t.Error("an ordinary piece is a keepsake")
	}
	if _, _, err := k.BreakDown(tn, boots.ID); !errors.Is(err, ErrKeepsake) {
		t.Errorf("broken down: %v", err)
	}
	if Giftable(boots) || k.Duplicate(plain) || k.Duplicate(ember) {
		t.Error("a keepsake is given away or a second piece")
	}
	if _, up, err := k.Upgrade(tn, boots.ID, seeded(1)); err != nil || up.Keepsake != boots.Keepsake || up.Rarity != loot.Uncommon {
		t.Errorf("made stronger: %+v, %v", up, err)
	}
	for name, id := range map[string]string{"twice": "gardeners_boots", "not an id": "Boots!", "too long": string(make([]byte, 41))} {
		c := k.clone()
		c.add(Piece{Slot: loot.Legs, Line: Support, Keepsake: id})
		if _, err := ReadRecord(c.Append(nil), tn); !errors.Is(err, ErrRecord) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FuzzReadRecord: no bytes stop the reader, and what it reads is written
// and read again the same.
func FuzzReadRecord(f *testing.F) {
	tn := Built()
	k := rich(Start(tn, progress.Bow))
	f.Add(k.Append(nil))
	for form := range uint64(3) {
		f.Add(olderKit(tn, seeded(form)).record(form + 1))
	}
	k, _, _ = k.CraftTier(tn, loot.OffHand, loot.BogHide, 0)
	relic, _ := loot.Built().Unique(loot.Built().Uniques[0].ID)
	k.add(PieceOf(relic))
	light := k.add(Piece{Slot: loot.Amulet, Line: Support, Keepsake: "night_light"})
	k, _ = k.Show(place(1), light.ID)
	f.Add(k.Append(nil))
	f.Fuzz(func(t *testing.T, b []byte) {
		k, err := ReadRecord(b, tn)
		if err != nil {
			return
		}
		if again, err := ReadRecord(k.Append(nil), tn); err != nil || !again.Equal(k) {
			t.Fatalf("%+v was read again as %+v, %v", k, again, err)
		}
	})
}
