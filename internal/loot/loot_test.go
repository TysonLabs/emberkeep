package loot

import "testing"

func TestEveryKindHasAnID(t *testing.T) {
	if Slots != 10 || Rarities != 5 || Tiers-1 != 6 {
		t.Fatalf("%d slots, %d rarities, %d tiers; the locked design has 10, 5 and 6", Slots, Rarities, Tiers-1)
	}
	seen := map[string]bool{}
	add := func(id string) {
		if id == "" || seen[id] {
			t.Errorf("id %q is empty or twice", id)
		}
		seen[id] = true
	}
	for s := Slot(0); s < Slots; s++ {
		add(s.ID())
	}
	for r := Rarity(0); r < Rarities; r++ {
		add(r.ID())
		add(r.Colour())
	}
	for i := MeadowCopper; i < Tiers; i++ {
		add(i.ID())
	}
	if Slots.ID() != "" || Rarity(-1).ID() != "" || Tiers.ID() != "" {
		t.Error("a number out of range has an id")
	}
}

func TestATwoHandedWeaponIsComparedWithBothHands(t *testing.T) {
	sword := &Item{Slot: MainHand, Numbers: Numbers{Attack: 10}}
	shield := &Item{Slot: OffHand, Numbers: Numbers{Defense: 8, Health: 2}}
	maul := Item{Slot: MainHand, TwoHanded: true, Numbers: Numbers{Attack: 15}}
	if got, want := ChangeAll(maul, sword, shield), (Numbers{5, -8, -2}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got, want := Change(maul, nil), maul.Numbers; got != want {
		t.Errorf("an empty slot: got %+v, want %+v", got, want)
	}
}
