package main

import (
	"image/color"
	"strconv"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The pane of the ten slots (lootpane.go) over the keeper's own kit (#604): the
// kit as the server last told it, and what the keeper asks for as requests to
// the server. Nothing changes here before the server's answer.

// kitLoot is the keeper's kit as the pane shows it.
func (g *game) kitLoot() keeperLoot {
	t, kit := gear.Built(), g.kit()
	v := keeperLoot{Materials: kit.Materials, Weapons: []progress.Type{}, Why: g.gearWhy(), Said: g.gear.said}
	for slot := range loot.Slots {
		if p, ok := kit.WornIn(slot); ok {
			own := lootPieceOf(t, kit, p)
			v.Worn[slot] = &own
		}
	}
	for _, p := range kit.Pack() {
		v.Pack = append(v.Pack, lootPieceOf(t, kit, p))
	}
	for f := range progress.Types {
		if g.progress.Character.Has(f) {
			v.Weapons = append(v.Weapons, f)
		}
	}
	v.Equip = func(id string) { g.askPiece(id, func(n uint32) proto.Request { return proto.Equip{Piece: n} }) }
	v.TakeOff = func(id string) { g.askPiece(id, func(n uint32) proto.Request { return proto.TakeOff{Piece: n} }) }
	v.Salvage = func(id string) { g.askPiece(id, func(n uint32) proto.Request { return proto.BreakDown{Piece: n} }) }
	v.Stand = func(id string) {
		if n, err := strconv.ParseUint(id, 10, 32); err == nil {
			g.toStand(uint32(n))
		}
	}
	v.Craft = func(slot loot.Slot, tier loot.Tier, weapon progress.Type) {
		it, _, ok := loot.Built().Recipe(slot, tier, weapon)
		if !ok {
			return
		}
		g.gear.said = ""
		g.tell(proto.Craft{Slot: slot, Tier: tier, Rarity: it.Rarity, Weapon: weapon})
	}
	return v
}

// askPiece asks the server for something with a piece of the pane's.
func (g *game) askPiece(id string, req func(uint32) proto.Request) {
	n, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return
	}
	g.gear.said = "" // the words of the request before are done
	g.tell(req(uint32(n)))
}

// lootPieceOf is a piece of a kit as the pane shows it. The catalogue names
// the pieces of the tiers; the rest have their name from package gear.
func lootPieceOf(t *gear.Tuning, kit gear.Kit, p gear.Piece) lootPiece {
	out := lootPiece{ID: strconv.FormatUint(uint64(p.ID), 10), Item: t.Item(p), Gild: p.Gild}
	if p.Tier == loot.NoTier || p.Keepsake != "" {
		out.Name = t.Plain(p)
	}
	if k, ok := gear.KeepsakeOf(p.Keepsake); ok {
		out.Keepsake, out.Does, out.Art = true, k.Words, k.ID
		return out
	}
	gives := t.BreakDownGives(kit, p)
	out.Essence, out.Fragments = gives.Essence, gives.Fragments
	return out
}

// springIcon draws the picture of a piece from before the tiers: its slot's, or
// its weapon's, in its rarity's colour.
func (s *scene) springIcon(it *loot.Item, r ui.Rect, alpha uint8) {
	ink := color.RGBA(qualityInk(it.Rarity))
	ink.A = alpha
	if it.Slot == loot.MainHand {
		drawWeaponIcon(s.hud, r.X+r.W*0.15, r.Y+r.H*0.15, r.W*0.7, it.Weapon, ink)
		return
	}
	s.drawSlotIcon(it.Slot, r, gear.Piece{}, ink)
}

// demoKeeperPage goes on to the page a -menu picture shows: the keeper's stats,
// or salvage with a spare Spring chest chosen.
func demoKeeperPage(g *game, what string) {
	p := &g.lootPane
	switch what {
	case "keeper-stats":
		p.turn(lootStats)
	case "salvage":
		p.turn(lootBreak)
		v := p.view()
		for _, it := range v.breakable() {
			if it.Item.Slot == loot.Chest {
				p.broken = it.ID
			}
		}
	}
}
