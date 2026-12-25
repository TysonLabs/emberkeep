package main

import (
	"fmt"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// lootPaneDemo is a keeper's loot made up by this program alone, for the
// pictures of the pane (-menu paperdoll and lootcraft). It answers as the
// game will: by the rules of package loot.
type lootPaneDemo struct {
	worn  [loot.Slots]*lootPiece
	pack  []lootPiece
	stuff map[string]int
	why   string
	said  string
	made  int
}

// piece makes an ordinary piece.
func (d *lootPaneDemo) piece(slot loot.Slot, tier loot.Tier, r loot.Rarity, weapon progress.Type) lootPiece {
	it, _ := loot.Built().Piece(slot, tier, r, weapon)
	return d.own(it)
}

func (d *lootPaneDemo) own(it loot.Item) lootPiece {
	d.made++
	return lootPiece{ID: fmt.Sprintf("demo-%d", d.made), Item: it}
}

func newLootPaneDemo() *lootPaneDemo {
	d := &lootPaneDemo{stuff: map[string]int{}}
	for i, n := range []int{64, 21, 9, 34, 3, 0} {
		d.stuff[loot.Built().TierList[i].Material.ID] = n
	}
	wear := func(p lootPiece) { d.worn[p.Item.Slot] = &p }
	wear(d.piece(loot.Helm, loot.CragCrystal, loot.Uncommon, progress.NoWeapon))
	wear(d.piece(loot.Chest, loot.AmberGilt, loot.Epic, progress.NoWeapon))
	wear(d.piece(loot.Legs, loot.CragCrystal, loot.Common, progress.NoWeapon))
	wear(d.piece(loot.Boots, loot.BogHide, loot.Rare, progress.NoWeapon))
	wear(d.piece(loot.Gloves, loot.MeadowCopper, loot.Uncommon, progress.NoWeapon))
	wear(d.piece(loot.Cape, loot.AmberGilt, loot.Uncommon, progress.NoWeapon))
	sword, shield := demoWorn()
	sword.Perk = "big_shove"
	wear(d.own(*sword))
	wear(d.own(*shield))
	amulet := d.piece(loot.Amulet, loot.MeadowCopper, loot.Rare, progress.NoWeapon)
	amulet.Name, amulet.Keepsake, amulet.Does = "Firefly Lantern", true, "Fireflies fly round you and light the way."
	wear(amulet)

	for _, t := range []struct {
		slot loot.Slot
		tier loot.Tier
		r    loot.Rarity
	}{
		{loot.Helm, loot.MeadowCopper, loot.Common}, {loot.Helm, loot.MeadowCopper, loot.Rare},
		{loot.Helm, loot.AmberGilt, loot.Rare}, {loot.Helm, loot.AshenObsidian, loot.Uncommon},
		{loot.Helm, loot.BogHide, loot.Common}, {loot.Helm, loot.MeadowCopper, loot.Uncommon}, {loot.Helm, loot.HeartfireDragonscale, loot.Epic},
		{loot.Chest, loot.CragCrystal, loot.Uncommon}, {loot.Boots, loot.AmberGilt, loot.Epic},
		{loot.Cape, loot.MeadowCopper, loot.Common}, {loot.OffHand, loot.MeadowCopper, loot.Common},
	} {
		d.pack = append(d.pack, d.piece(t.slot, t.tier, t.r, progress.NoWeapon))
	}
	d.pack = append(d.pack, d.own(demoGreat()), d.piece(loot.MainHand, loot.BogHide, loot.Common, progress.Bow))
	keep := d.piece(loot.Amulet, loot.MeadowCopper, loot.Rare, progress.NoWeapon)
	keep.Name, keep.Keepsake, keep.Does = "Old Compass", true, "It always points home."
	d.pack = append(d.pack, keep)
	return d
}

func (d *lootPaneDemo) view() keeperLoot {
	return keeperLoot{
		Worn: d.worn, Pack: d.pack, Materials: d.stuff, Why: d.why, Said: d.said,
		Equip: d.equip, TakeOff: d.takeOff, Craft: d.craft, Salvage: d.salvage,
		Stand: func(string) { d.said = "It is on your stand now." },
	}
}

// take takes a piece out of the pack.
func (d *lootPaneDemo) take(id string) (lootPiece, bool) {
	for i, p := range d.pack {
		if p.ID == id {
			d.pack = append(d.pack[:i:i], d.pack[i+1:]...)
			return p, true
		}
	}
	return lootPiece{}, false
}

func (d *lootPaneDemo) equip(id string) {
	p, ok := d.take(id)
	if !ok {
		return
	}
	v := d.view()
	for _, off := range v.worn().ComesOff(p.Item) {
		d.pack = append(d.pack, *d.worn[off.Slot])
		d.worn[off.Slot] = nil
	}
	d.worn[p.Item.Slot] = &p
	d.said = "You put it on."
}

func (d *lootPaneDemo) takeOff(id string) {
	for slot, p := range d.worn {
		if p != nil && p.ID == id {
			d.pack, d.worn[slot] = append(d.pack, *p), nil
			d.said = "It is in your pack now."
		}
	}
}

func (d *lootPaneDemo) craft(slot loot.Slot, tier loot.Tier, weapon progress.Type) {
	it, cost, ok := loot.Built().Recipe(slot, tier, weapon)
	if !ok || d.stuff[cost.Material] < cost.Count {
		return
	}
	d.stuff[cost.Material] -= cost.Count
	d.pack = append(d.pack, d.own(it))
	d.said = "Done! It is in your pack."
}

func (d *lootPaneDemo) salvage(id string) {
	p, ok := d.take(id)
	if !ok {
		return
	}
	got, _ := loot.Built().Salvage(p.Item)
	d.stuff[got.Material] += got.Count
	t, _ := loot.Built().Tier(p.Item.Tier)
	d.said = fmt.Sprintf("You got %d %s.", got.Count, t.Material.Name)
}

// showLootPane opens the pane for a -menu picture, over the demo's loot:
// paperdoll, and paperdoll-pack (a piece of the pack chosen), -hands (a weapon
// for both hands), -empty (nothing worn) or -busy (in a fight); lootcraft, and
// lootcraft-weapon, -salvage or -sure (its question). It reports whether what
// is one of them.
func showLootPane(g *game, what string) bool {
	name, more, _ := strings.Cut(what, "-")
	if name != "paperdoll" && name != "lootcraft" {
		return false
	}
	d := newLootPaneDemo()
	tab := lootWear
	if name == "lootcraft" {
		tab = lootMake
	}
	g.openLoot(d.view, tab)
	p := &g.lootPane
	great := func() string {
		for _, it := range d.pack {
			if it.Item.Unique != "" {
				return it.ID
			}
		}
		return ""
	}()
	switch what {
	case "paperdoll", "lootcraft":
	case "paperdoll-pack":
		p.pick(loot.MainHand)
		p.piece = great
	case "paperdoll-hands":
		d.equip(great)
		p.pick(loot.OffHand)
	case "paperdoll-empty":
		d.worn, d.pack = [loot.Slots]*lootPiece{}, nil
		p.pick(loot.Ring)
	case "paperdoll-busy":
		d.why = "Wait until the fight is over."
	case "lootcraft-weapon":
		p.tier, p.makes, p.weapon = loot.AshenObsidian, loot.MainHand, progress.Bow
	case "lootcraft-salvage", "lootcraft-sure":
		p.turn(lootBreak)
		p.broken = great
		p.asking = more == "sure"
	default:
		g.closeRPG()
		return false
	}
	return true
}
