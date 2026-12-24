package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The weapon in hand has the keeper's Twists (#477), and bare hands hold
// none (#466), from one to the other and back.
func TestWieldBareHandsAndTwists(t *testing.T) {
	g := &game{}
	c := progress.New()
	c.Weapons[progress.Bow].Level = progress.MaxLevel
	c.Weapons[progress.Bow].Twists.Picks[0] = 2
	g.progress.Character = c
	want := combat.Of(progress.Bow).Twisted(c.TwistsOn(progress.Built(), progress.Bow))
	if want == combat.Of(progress.Bow) {
		t.Fatal("the pick changes nothing")
	}
	for range 2 {
		g.wield(progress.NoWeapon)
		if g.fight.Weapon() != nil || g.inHand() != progress.NoWeapon {
			t.Fatal("bare hands hold a weapon")
		}
		g.wield(progress.Bow)
		if g.fight.Weapon() != want {
			t.Fatal("the Bow has not its Twist")
		}
	}
}
