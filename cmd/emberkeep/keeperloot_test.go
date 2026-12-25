package main

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// owned adds a piece of the catalogue to a kit.
func owned(t *testing.T, kit *gear.Kit, slot loot.Slot, tier loot.Tier, r loot.Rarity, f progress.Type) uint32 {
	t.Helper()
	it, ok := loot.Built().Piece(slot, tier, r, f)
	if !ok {
		t.Fatalf("no %s", slot.ID())
	}
	p := gear.PieceOf(it)
	p.ID = kit.Next
	kit.Next++
	kit.Pieces = append(slices.Clone(kit.Pieces), p)
	return p.ID
}

// gearGame is a game at home whose keeper has a kit, and what it tells the
// server.
func gearGame(t *testing.T, kit gear.Kit) (*game, func() []proto.Request) {
	t.Helper()
	g, asked := comboGame(t)
	g.gear.last.Kit = kit
	return g, func() []proto.Request {
		out := *asked
		*asked = nil
		return out
	}
}

// The pane has every piece of the kit once: worn ones in their slots, the rest
// in the pack, with old names, keepsakes' words, gold, and what each gives.
func TestThePaneShowsTheKit(t *testing.T) {
	tu := gear.Built()
	kit, lullaby, _ := sampleKit().GiveKeepsake(tu, "lullaby")
	ring := owned(t, &kit, loot.Ring, loot.BogHide, loot.Rare, progress.NoWeapon)
	kit.Materials = map[string]int{"bog_hide_moss_iron": 7}
	g, _ := gearGame(t, kit)
	v := g.kitLoot()
	n := len(v.Pack)
	for slot, p := range v.Worn {
		own, ok := kit.WornIn(loot.Slot(slot))
		if ok != (p != nil) || ok && p.ID != fmt.Sprint(own.ID) {
			t.Errorf("%s: %+v, worn %+v", loot.Slot(slot).ID(), p, own)
		}
		if p != nil {
			n++
		}
	}
	if n != len(kit.Pieces) || v.Materials["bog_hide_moss_iron"] != 7 {
		t.Errorf("%d pieces of %d, materials %v", n, len(kit.Pieces), v.Materials)
	}
	for _, p := range kit.Pack() {
		it := v.packed(fmt.Sprint(p.ID))
		if it == nil {
			t.Fatalf("%s is not in the pack", t.Name())
		}
		if it.Item != tu.Item(p) || it.Gild != p.Gild || it.name() == "" {
			t.Errorf("%+v for %+v", it, p)
		}
		gives, can := v.gives(it)
		want := tu.BreakDownGives(kit, p)
		switch {
		case p.ID == lullaby.ID:
			if can || it.Does == "" || it.name() != tu.Plain(p) {
				t.Errorf("the Lullaby: %+v, salvage %v", it, can)
			}
		case !can || gives.words() == "" || gives.Stuff != want.Stuff || gives.Essence != want.Essence || gives.Fragments != want.Fragments:
			t.Errorf("%s gives %+v (%v), the kit says %+v", it.name(), gives, can, want)
		}
		if p.ID == ring && it.name() != loot.Built().Name(it.Item) {
			t.Errorf("the ring is %q", it.name())
		}
	}
}

// What the keeper asks for goes to the server, and nothing changes here before
// its answer; a refusal is said in plain words.
func TestThePaneAsksTheServer(t *testing.T) {
	kit := gear.Start(gear.Built(), progress.Bow)
	helm := owned(t, &kit, loot.Helm, loot.MeadowCopper, loot.Common, progress.NoWeapon)
	kit.Materials = map[string]int{"meadow_copper_ore": 99}
	g, sent := gearGame(t, kit)
	g.openRPG(rpgCharacter)
	v := g.kitLoot()
	bow := v.Worn[loot.MainHand]
	id := fmt.Sprint(helm)
	recipe, _, _ := loot.Built().Recipe(loot.Ring, loot.MeadowCopper, progress.NoWeapon)
	for _, c := range []struct {
		do   func()
		want proto.Request
	}{
		{func() { v.Equip(id) }, proto.Equip{Piece: helm}},
		{func() { v.TakeOff(bow.ID) }, proto.TakeOff{Piece: kit.Worn[loot.MainHand]}},
		{func() { v.Salvage(id) }, proto.BreakDown{Piece: helm}},
		{func() { v.Craft(loot.Ring, loot.MeadowCopper, progress.NoWeapon) }, proto.Craft{Slot: loot.Ring, Tier: loot.MeadowCopper, Rarity: recipe.Rarity, Weapon: progress.NoWeapon}},
	} {
		g.gear.said = "Made! A hood"
		c.do()
		if got := sent(); len(got) != 1 || !reflect.DeepEqual(got[0], c.want) {
			t.Errorf("sent %+v, want %+v", got, c.want)
		}
		if g.gear.said != "" {
			t.Errorf("the words of the request before are still there: %q", g.gear.said)
		}
		if !reflect.DeepEqual(g.kit(), kit) {
			t.Fatal("the kit changed before the server's answer")
		}
	}
	g.learnGear(proto.Gear{Kit: kit, Act: proto.ActTakeOff, Refused: proto.PackFull})
	if v := g.kitLoot(); v.Said != "Your backpack is full!" || v.Worn[loot.MainHand] == nil {
		t.Errorf("a refusal: said %q, weapon %+v", v.Said, v.Worn[loot.MainHand])
	}
	off, err := kit.TakeOff(gear.Built(), kit.Worn[loot.MainHand])
	if err != nil {
		t.Fatal(err)
	}
	g.learnGear(proto.Gear{Kit: off, Act: proto.ActTakeOff})
	if v := g.kitLoot(); v.Said == "" || v.Worn[loot.MainHand] != nil || v.packed(bow.ID) == nil {
		t.Errorf("taken off: said %q, weapon %+v", v.Said, v.Worn[loot.MainHand])
	}
}

// A weapon for both hands leaves the off hand empty and says why; the weapon
// types that can be made are the ones the keeper has.
func TestThePaneKnowsTheKeepersWeapons(t *testing.T) {
	kit := gear.Start(gear.Built(), progress.SwordShield)
	great := owned(t, &kit, loot.MainHand, loot.MeadowCopper, loot.Common, progress.Bow)
	kit, err := kit.Equip(great)
	if err != nil {
		t.Fatal(err)
	}
	g, _ := gearGame(t, kit)
	g.progress.Character = progress.Newcomer()
	if v := g.kitLoot(); v.handsFull() == nil || v.Worn[loot.OffHand] != nil || len(v.weapons()) != 0 {
		t.Errorf("hands %+v, weapons %v", v.handsFull(), v.weapons())
	}
	g.progress.Character.Unlock(progress.Bow)
	if v := g.kitLoot(); !slices.Equal(v.weapons(), []progress.Type{progress.Bow}) {
		t.Errorf("weapons %v", v.weapons())
	}
}

// P and I open the pane on their pages, the same key closes it from any page of
// its menu, and so does whatever closes a menu.
func TestTheKeysOpenAndCloseThePane(t *testing.T) {
	g, _ := gearGame(t, sampleKit())
	shut := func(how string) {
		t.Helper()
		if g.rpg.open != rpgNone || g.lootPane.view != nil {
			t.Fatalf("%s: menu %d, pane open %v", how, g.rpg.open, g.lootPane.view != nil)
		}
	}
	for tab := range lootTabs {
		g.pressRPG(rpgCharacter)
		if g.lootPane.view == nil || g.lootPane.tab != lootWear {
			t.Fatal("P did not open the paper doll")
		}
		g.lootPane.turn(tab)
		g.followPane()
		g.pressRPG(tab.menu())
		shut(lootTabNames[tab])
	}
	g.gearNew = true
	g.pressRPG(rpgCharacter)
	g.pressRPG(rpgInventory)
	if g.rpg.open != rpgInventory || g.lootPane.tab != lootPack || g.gearNew {
		t.Fatalf("I: menu %d, page %d, new %v", g.rpg.open, g.lootPane.tab, g.gearNew)
	}
	g.openHearthMenu()
	shut("Visit Hearth")
	g.closeMenu()
	g.pressRPG(rpgCharacter)
	g.pressRPG(rpgWeapons)
	if g.rpg.open != rpgWeapons || g.lootPane.view != nil {
		t.Fatal("U did not go on to Weapons")
	}
	g.closeRPG()
	shut("closeRPG")
}

// A piece chosen in the Pack shows on the page of its slot.
func TestAPieceInThePackGoesToItsSlot(t *testing.T) {
	g, _ := gearGame(t, sampleKit())
	g.openRPG(rpgInventory)
	v := g.kitLoot()
	p := &g.lootPane
	p.page = 1
	p.show(&v.Pack[0])
	g.followPane()
	if g.rpg.open != rpgCharacter || p.tab != lootWear || p.slot != v.Pack[0].Item.Slot || p.piece != v.Pack[0].ID || p.page != 0 {
		t.Errorf("menu %d, pane %+v", g.rpg.open, p)
	}
}

func TestPaneIgnoresReleaseOfClickStartedBeforeOpening(t *testing.T) {
	for _, menu := range []rpgPane{rpgCharacter, rpgInventory} {
		g, _ := gearGame(t, sampleKit())
		g.pressRPGKey(menu, true)
		if g.lootPane.view == nil || !g.hudPress {
			t.Errorf("menu %d can use the opening release", menu)
		}
		g, _ = gearGame(t, sampleKit())
		g.pressRPGKey(menu, false)
		if g.hudPress {
			t.Error("ordinary key press blocked the next click")
		}
	}
}

func TestPaneWearKeepsChoiceUntilAnswer(t *testing.T) {
	kit := sampleKit()
	g, _ := gearGame(t, kit)
	g.openRPG(rpgCharacter)
	p := &g.lootPane
	v := p.view()
	it := v.packIn(loot.Chest)[0]
	p.show(it)
	p.wear(&v, it)
	if p.piece != it.ID {
		t.Fatal("Wear switched the card to the old chest before the answer")
	}
	g.learnGear(proto.Gear{Kit: kit, Act: proto.ActEquip, Refused: proto.NotFighting})
	if p.piece != it.ID {
		t.Fatal("a refusal lost the choice")
	}
	p.wear(&v, it)
	id, _ := strconv.Atoi(it.ID)
	on, err := kit.Equip(uint32(id))
	if err != nil {
		t.Fatal(err)
	}
	g.learnGear(proto.Gear{Kit: on, Act: proto.ActEquip, Piece: uint32(id)})
	if p.piece != "" {
		t.Fatal("the newly worn piece is still selected in the pack")
	}
}
