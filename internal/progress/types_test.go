package progress

import (
	"encoding/binary"
	"errors"
	"testing"
)

// Every type, built or planned, has an id of its own and a family, and the
// basic types are one of each family. The numbers are saved: this pins them.
func TestTheWeaponTypes(t *testing.T) {
	want := []string{"sword_shield", "bow", "fire_staff", "ember_censer", "herb_satchel", "frost_staff", "great_axe", "war_drum",
		"sling", "warding_bell", "twin_daggers", "throwing_axes", "crossbow", "stone_wand", "storm_rod", "spear"}
	if int(AllTypes) != len(want) {
		t.Fatalf("%d types, want %d", AllTypes, len(want))
	}
	each := [Families]int{}
	for n, id := range want {
		if got, ok := TypeByID(id); !ok || got != Type(n) || Type(n).ID() != id {
			t.Errorf("type %d is %q, and %q is type %d", n, Type(n).ID(), id, got)
		}
		f, ok := Type(n).Family()
		if !ok {
			t.Errorf("%s has no family", id)
		}
		each[f]++
	}
	if each != [Families]int{4, 4, 4, 4} {
		t.Errorf("the families have %v types", each)
	}
	for f := range Families {
		if got, _ := f.Basic().Family(); got != f || int(f.Basic()) >= Basics {
			t.Errorf("the basic type of %s is %s", f.ID(), f.Basic().ID())
		}
	}
	if _, ok := NoWeapon.Family(); ok || NoWeapon.Built() {
		t.Error("empty hands have a family")
	}
	if _, ok := TypeByID("spoon"); ok {
		t.Error("a spoon is a weapon")
	}
}

// A new type starts at half the keeper's level, at least 1, once.
func TestTheFirstWeaponOfATypeStartsAtHalfTheKeepersLevel(t *testing.T) {
	for level, want := range map[int]int{1: 1, 2: 1, 3: 1, 5: 2, 8: 4, 10: 5} {
		c := New()
		c.Level = level
		c.Weapons[Bow] = Weapon{Level: 1}
		if c.Has(Bow) {
			t.Fatal("a locked type is had")
		}
		if !c.Unlock(Bow) || c.Weapons[Bow].Level != want || !c.Has(Bow) {
			t.Errorf("keeper level %d: %+v, want level %d", level, c.Weapons[Bow], want)
		}
		c.Level = MaxLevel
		if c.Unlock(Bow) || c.Weapons[Bow].Level != want {
			t.Errorf("unlocked twice: %+v", c.Weapons[Bow])
		}
	}
	c := New()
	if c.Unlock(HerbSatchel) != HerbSatchel.Built() || c.Unlock(NoWeapon) || c.Unlock(AllTypes) {
		t.Error("a type that is not built was unlocked")
	}
}

// A Twist is picked at the weapon level of its place, or at once where the
// keeper had picked an old perk or mastery, and may be changed.
func TestATwistIsPickedByLevelOrForAnOldPerk(t *testing.T) {
	tu := Built()
	c := New()
	if n := c.TwistsDue(tu, Bow); n != 0 {
		t.Fatalf("a new keeper is due %d", n)
	}
	if err := c.PickTwist(tu, Bow, 0, 1); !errors.Is(err, ErrLevel) {
		t.Errorf("before its level: %v", err)
	}
	c.Weapons[Bow].Level = 5
	c.Weapons[SwordShield].Perks = [Perks]uint8{1, 2, 2, 1} // from an old world, at level 1
	c.Weapons[SwordShield].Mastery = 1
	if a, b := c.TwistsDue(tu, Bow), c.TwistsDue(tu, SwordShield); a != 2 || b != 5 {
		t.Errorf("due %d and %d, want 2 and 5", a, b)
	}
	for _, choice := range []int{1, 2} {
		if err := c.PickTwist(tu, Bow, 1, choice); err != nil || c.Weapons[Bow].Twists.Picks[1] != uint8(choice) {
			t.Errorf("pick %d: %v, %+v", choice, err, c.Weapons[Bow].Twists)
		}
	}
	if err := c.PickTwist(tu, SwordShield, TwistMastery, 1); err != nil || c.Weapons[SwordShield].Twists.Mastery != 1 {
		t.Errorf("the mastery: %v", err)
	}
	if a, b := c.TwistsDue(tu, Bow), c.TwistsDue(tu, SwordShield); a != 1 || b != 4 {
		t.Errorf("due %d and %d after, want 1 and 4", a, b)
	}
	if c.Weapons[SwordShield].Perks != [Perks]uint8{1, 2, 2, 1} {
		t.Error("the old perks changed")
	}
	for _, bad := range []struct {
		f          Type
		at, choice int
		want       error
	}{{NoWeapon, 0, 1, ErrType}, {Types, 0, 1, ErrType}, {Bow, 5, 1, ErrPerk}, {Bow, -1, 1, ErrPerk}, {Bow, 0, 3, ErrPerk}, {Bow, 0, 0, ErrPerk}, {Bow, 4, 1, ErrLevel}} {
		if err := c.PickTwist(tu, bad.f, bad.at, bad.choice); !errors.Is(err, bad.want) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	// A pick counts while its place is open: by the level, or by the old
	// perk.
	c.Weapons[Bow].Twists = Twists{Picks: [Perks]uint8{1, 2, 1, 1}, Mastery: 1}
	if got := c.TwistsOn(tu, Bow); got != (Twists{Picks: [Perks]uint8{1, 2}}) {
		t.Errorf("at level 5 the Twists on are %+v", got)
	}
	if got := c.TwistsOn(tu, SwordShield); got != c.Weapons[SwordShield].Twists {
		t.Errorf("with old perks the Twists on are %+v", got)
	}
	c.Weapons[Bow].Unlocked = false
	if err := c.PickTwist(tu, Bow, 0, 1); !errors.Is(err, ErrLevel) {
		t.Errorf("a locked type: %v", err)
	}
	if got := c.TwistsOn(tu, Bow); got != (Twists{}) {
		t.Errorf("a locked type has %+v on", got)
	}
}

// Empty hands are saved and gain the keeper's XP alone.
func TestEmptyHands(t *testing.T) {
	tu := Built()
	c := New()
	c.Hand = NoWeapon
	was := c.Weapons
	if g := c.Gain(tu, tu.KeeperXP[0]); !g.Changed() || c.Level != 2 || c.Weapons != was {
		t.Errorf("gained %+v: %+v", g, c)
	}
	if got, err := ReadRecord(c.Append(nil)); err != nil || got != c {
		t.Errorf("read %+v, %v", got, err)
	}
	if tu.Harm(c, NoWeapon) <= 0 || c.TwistsOn(tu, NoWeapon) != (Twists{}) {
		t.Error("empty hands have no harm")
	}
}

// The record keeps the unlocks and the Twists. One written by a game with
// fewer types is read with the others new, and one with more is refused.
func TestTheRecordKeepsUnlocksAndTwists(t *testing.T) {
	c := New()
	c.Weapons[Bow].Unlocked = false
	c.Weapons[FireStaff].Twists = Twists{Picks: [Perks]uint8{2, 0, 1, 2}, Mastery: 3}
	b := c.Append(nil)
	if got, err := ReadRecord(b); err != nil || got != c {
		t.Fatalf("read %+v, %v", got, err)
	}
	// Each type's part is as long, so the last can be cut off.
	const part = 2 + Perks + 1 + BarSlots + 1 + Perks + 1
	const head = 4 // the form, level, XP and hand
	if len(b) != head+1+part*int(Types)+2 {
		t.Fatalf("the record is %d bytes", len(b))
	}
	fewer := append([]byte(nil), b[:len(b)-2-part]...)
	fewer[head] = byte(Types - 1)
	fewer = append(fewer, b[len(b)-2:]...)
	got, err := ReadRecord(fewer)
	want := c
	want.Weapons[Types-1] = Weapon{Level: 1}
	if err != nil || got != want {
		t.Errorf("a record of fewer types: %+v, %v", got, err)
	}
	more := append([]byte(nil), b...)
	more[head] = byte(Types + 1)
	if _, err := ReadRecord(more); !errors.Is(err, ErrRecord) {
		t.Errorf("a record of more types: %v", err)
	}
	for name, at := range map[string]int{"unlocked": 11, "twist": 12, "mastery": 16} {
		bad := append([]byte(nil), b...)
		bad[head+1+at] = 99
		if _, err := ReadRecord(bad); !errors.Is(err, ErrRecord) {
			t.Errorf("%s 99: %v", name, err)
		}
	}
}

// FuzzReadRecord: no bytes stop the reader, and what it reads is written
// and read again the same.
func FuzzReadRecord(f *testing.F) {
	f.Add(New().Append(nil))
	c := New()
	c.Hand, c.Weapons[Bow].Twists = NoWeapon, Twists{Picks: [Perks]uint8{1, 2, 1, 2}, Mastery: 6}
	f.Add(c.Append(nil))
	f.Add(binary.AppendUvarint(nil, 2))
	f.Add([]byte{2, 1, 0, 0, 4, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		c, err := ReadRecord(b)
		if err != nil {
			return
		}
		if again, err := ReadRecord(c.Append(nil)); err != nil || again != c {
			t.Fatalf("%+v was read again as %+v, %v", c, again, err)
		}
		tu := Built()
		c.Gain(tu, 10)
		for f := NoWeapon; f <= AllTypes; f++ {
			c.TwistsDue(tu, f)
			c.Unlock(f)
		}
	})
}
