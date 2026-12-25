package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// kitWith gives a kit with a piece of a tier worn in each slot given.
func kitWith(t *testing.T, hand progress.Type, slots ...loot.Slot) gear.Kit {
	t.Helper()
	k := gear.StartBare(gear.Built())
	for _, s := range slots {
		it, ok := loot.Built().Piece(s, loot.CragCrystal, loot.Rare, hand)
		if !ok {
			t.Fatalf("no %s", s.ID())
		}
		p := gear.PieceOf(it)
		p.ID = k.Next
		k.Next++
		k.Pieces = append(k.Pieces, p)
		var err error
		if k, err = k.Equip(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	return k
}

// A keeper is seen in the tiers' pieces they wear; Spring's have no look.
func TestKeepersAreSeenInTheirGear(t *testing.T) {
	const crag = "crag_crystal"
	sword, bow := progress.SwordShield, progress.Bow
	for name, c := range map[string]struct {
		kit  gear.Kit
		hand progress.Type
		want figure.Look
	}{
		"Spring":         {gear.Start(gear.Built(), bow), bow, figure.Look{}},
		"armour":         {kitWith(t, bow, loot.Helm, loot.Chest, loot.Amulet, loot.Ring), bow, figure.Look{Helm: crag, Chest: crag}},
		"a sword":        {kitWith(t, sword, loot.MainHand, loot.OffHand), sword, figure.Look{MainHand: crag, OffHand: crag}},
		"a bow":          {kitWith(t, bow, loot.MainHand), bow, figure.Look{}},
		"a lent bow":     {kitWith(t, sword, loot.MainHand, loot.OffHand, loot.Cape), bow, figure.Look{Cape: crag}},
		"one, two hands": {kitWith(t, sword, loot.MainHand, loot.OffHand), progress.EmberCenser, figure.Look{OffHand: crag}},
	} {
		if got := gearLook(c.kit.Shown(c.hand), c.hand); got != c.want {
			t.Errorf("%s: seen in %+v, want %+v", name, got, c.want)
		}
	}
	// Every signature piece shows, by its own model or its tier's.
	for _, u := range loot.Built().Uniques {
		it, _ := loot.Built().Unique(u.ID)
		var seen [loot.Slots]gear.Shown
		seen[it.Slot] = gear.Shown{Tier: it.Tier, Unique: u.ID}
		if l := gearLook(seen, progress.SwordShield); l == (figure.Look{}) {
			t.Errorf("%s does not show", u.ID)
		}
	}
	// What a later server names is not known here, and shows as nothing.
	if l := gearLook([loot.Slots]gear.Shown{{Tier: 99}, {Tier: -1, Unique: "no_such"}}, sword); l != (figure.Look{}) {
		t.Errorf("an unknown piece shows as %+v", l)
	}
}

// A worn shield is the one shield in the hands, bare hands stay bare, and the
// others are drawn in what they were told of.
func TestAFriendIsDrawnInTheirGear(t *testing.T) {
	old := models
	t.Cleanup(func() { models = old })
	models = figure.Shapes()
	g := fighter()
	g.others = map[int]*other{2: {weapon: progress.SwordShield, fighting: true, shown: g.player.Pos, pos: g.player.Pos}}
	plain := g.crowd(0.1)[0]
	o := proto.Outfit{Who: 2, Gear: kitWith(t, progress.SwordShield, loot.OffHand, loot.Cape).Shown(progress.SwordShield)}
	g.hear([]proto.Event{o})
	f := g.crowd(0.1)[0]
	if f.Model == plain.Model || f.Model.Cape == nil || f.Off == nil || f.Off == plain.Off || f.Main != plain.Main {
		t.Errorf("drawn with %+v and %+v, cape %v", f.Main, f.Off, f.Model.Cape != nil)
	}
	if again := g.crowd(0.1)[0]; again.Model != f.Model {
		t.Error("the look is made again each frame")
	}
	g.others[2].fighting = false
	if f := g.crowd(0.1)[0]; f.Main != nil || f.Off != nil {
		t.Error("the shield is in the hands with no weapon out")
	}
}
