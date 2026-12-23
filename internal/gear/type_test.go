package gear

import (
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// A weapon has a type of its line's family, and one without counts as the
// line's basic type. A record of before types gives each weapon the basic
// type of its line, and changes nothing else.
func TestAWeaponHasAType(t *testing.T) {
	tn := Built()
	for f := range progress.Type(progress.Basics) {
		if w, ok := (Piece{Slot: Weapon, Line: LineOf(f)}).WeaponType(); !ok || w != f {
			t.Errorf("a %s with no type is a %v", f.ID(), w)
		}
		k, p, err := rich(Start(tn, 0)).CraftType(tn, Weapon, LineOf(f), f, seeded(1))
		if err != nil || p.Type != f {
			t.Errorf("crafted %+v, %v", p, err)
		}
		if _, p, _ = k.ForgeType(tn, Weapon, LineOf(f), progress.NoWeapon, seeded(1)); p.Type != f {
			t.Errorf("forged %+v, want the line's basic type", p)
		}
	}
	if _, ok := (Piece{Slot: Weapon, Line: Cloth}).WeaponType(); ok {
		t.Error("a cloth weapon has a type")
	}
	// Every planned type has the line of its family.
	if LineOf(progress.HerbSatchel) != Support || LineOf(progress.GreatAxe) != Melee || LineOf(progress.NoWeapon) != Cloth {
		t.Error("a type's line is not its family's")
	}
	k := rich(Start(tn, progress.Bow))
	k, _, _ = k.Forge(tn, Weapon, Magic, seeded(3))
	k.EndBossDry = 2
	got, err := ReadRecord(olderRecord(k, 2), tn)
	if err != nil || !got.Equal(k) {
		t.Fatalf("a form 2 record: %+v, %v; want %+v", got, err, k)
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
	boots := k.add(Piece{Slot: Legs, Line: Support, Quality: Common, Armour: 3, Keepsake: "gardeners_boots"})
	ember := k.add(Piece{Slot: Legs, Line: Support, Quality: EmberForged, Keepsake: "night_boots"})
	plain := k.add(Piece{Slot: Legs, Line: Support, Quality: EmberForged})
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
	if _, up, err := k.Upgrade(tn, boots.ID, seeded(1)); err != nil || up.Keepsake != boots.Keepsake || up.Quality != Uncommon {
		t.Errorf("made stronger: %+v, %v", up, err)
	}
	for name, id := range map[string]string{"twice": "gardeners_boots", "not an id": "Boots!", "too long": string(make([]byte, 41))} {
		c := k.clone()
		c.add(Piece{Slot: Legs, Line: Support, Keepsake: id})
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
	f.Add(olderRecord(k, 1))
	f.Add(olderRecord(k, 2))
	k.add(Piece{Slot: Charm, Line: Support, Keepsake: "night_light"})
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
