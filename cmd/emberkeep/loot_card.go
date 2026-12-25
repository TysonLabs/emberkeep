package main

import (
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
)

// The card of a piece on the ground (#604, "Loot on the ground" in
// docs/ui.md): what it is and what it changes, read in a second.

// The card's sizes, in design units.
const (
	lootCardWide = 264
	lootCardPad  = 16
	lootRowTall  = 28
	lootValueEnd = 148 // where the numbers end, from the card's left edge
	lootChangeAt = 168 // where the arrows begin
)

// lootRow is one number of the card.
type lootRow struct {
	name   string
	is, by int // the piece's own number, and what it changes
}

// lootCard is what a card says.
type lootCard struct {
	rarity     loot.Rarity
	name       string
	instead    string // what comes off for it
	rows       [3]lootRow
	perk, does string // "" for none
}

// cardOf puts a piece in words, against what the keeper wears.
func (l *lootSeen) cardOf(it loot.Item) lootCard {
	off := lootdrop.TakesOff(it, l.worn)
	by := loot.ChangeAll(it, off...)
	c := lootCard{rarity: it.Rarity, name: lootName(it), instead: "You wear nothing here yet"}
	if len(off) > 0 {
		names := make([]string, len(off))
		for i, o := range off {
			names[i] = lootName(*o)
		}
		c.instead = "Swaps out " + strings.Join(names, " and ")
	}
	c.rows = [3]lootRow{{"Attack", it.Attack, by.Attack}, {"Defense", it.Defense, by.Defense}, {"Health", it.Health, by.Health}}
	if p, ok := l.perks[it.Perk]; ok && it.Rarity.HasPerk() {
		c.perk, c.does = p.name, p.words
	}
	return c
}

// lootSlotWords and lootTierWords are a crafted piece's name in words. They
// are placeholders until package loot has the names.
var (
	lootSlotWords = [loot.Slots]string{"Helm", "Chest Piece", "Leggings", "Boots", "Gloves", "Cape", "Amulet", "Ring", "Weapon", "Shield"}
	lootTierWords = [loot.Tiers]string{"", "Copper", "Crystal", "Hide", "Amber", "Obsidian", "Dragonscale"}
)

// lootName gives a piece's name: "Dragonscale Helm". A signature piece's is
// its id in words until it has a name of its own.
func lootName(it loot.Item) string {
	if it.Unique != "" {
		words := strings.Split(it.Unique, "_")
		for i, w := range words {
			if w != "" {
				words[i] = strings.ToUpper(w[:1]) + w[1:]
			}
		}
		return strings.Join(words, " ")
	}
	if it.Slot < 0 || it.Slot >= loot.Slots {
		return ""
	}
	name := lootSlotWords[it.Slot]
	if it.Slot == loot.MainHand && it.Weapon.Built() {
		name = weaponName(it.Weapon)
	}
	if it.Tier > loot.NoTier && it.Tier < loot.Tiers {
		name = lootTierWords[it.Tier] + " " + name
	}
	return name
}

// showsLootCard says whether there is a card to read now. While a danger
// mark shows on the ground there is none: then the marks matter, and the
// card comes back after them.
func (g *game) showsLootCard(dangers int) bool {
	return dangers == 0 && !g.inMenu() && !g.busy()
}

// lootCardAt places a card of a height on a screen: on the left, half way
// up or higher, over the player's health. The middle and the right, with
// the fight, the marks on the ground and the toasts, stay free.
func lootCardAt(h, vitalsTop, tall float32) ui.Rect {
	y := min((h-tall)/2, vitalsTop-3*ui.Grid-tall)
	return ui.Rect{X: hudMargin, Y: max(hudMargin, y), W: lootCardWide, H: tall}
}

// linesTall is how tall Kit.Lines is with a text.
func linesTall(k *ui.Kit, text string, wide float32, size ui.Size) float32 {
	return float32(len(ui.Wrap(text, wide, func(s string) float32 { return k.Measure(s, size, ui.Plain) }))) * float32(size) * 1.35
}

// drawLootCard draws the card of the piece the keeper is near, if any.
func (s *scene) drawLootCard(g *game, cam *flycam.Camera) {
	if len(g.loot.drops) == 0 || !g.showsLootCard(len(s.telegraphs)) {
		return
	}
	it, ok := g.lootLooked(cam)
	if !ok {
		return
	}
	k, c := s.hud, g.loot.cardOf(it)
	const inner = lootCardWide - 2*lootCardPad
	insteadTall := linesTall(k, c.instead, inner, ui.Small)
	tall := float32(lootCardPad+24+28) + insteadTall + 2*ui.Grid + 3*lootRowTall + lootCardPad - ui.Grid
	perkTall := float32(0)
	if c.perk != "" {
		perkTall = 2*ui.Grid + float32(ui.Body) + 2*ui.Grid + linesTall(k, c.does, inner, ui.Body)
		tall += perkTall
	}
	r := lootCardAt(k.H(), g.vitalsAt(k.W(), k.H()).top, tall)
	ink := impact.LootColour(c.rarity)
	k.Box(r, ui.Panel, ink, ui.SelectWidth)
	x, y := r.X+lootCardPad, r.Y+lootCardPad
	k.Shape(x+8, y+float32(ui.Body)/2, 8, impact.LootBadge(c.rarity), ink)
	k.Label(x+24, y-1, c.rarity.Name(), ui.Body, ui.Strong, ink)
	y += 24
	k.Label(x, y, fitIn(k, c.name, ui.Heading, ui.Strong, inner), ui.Heading, ui.Strong, ui.Text)
	y += 28
	k.Lines(x, y, inner, c.instead, ui.Small, ui.Plain, ui.TextDim)
	y += insteadTall + 2*ui.Grid
	for _, row := range c.rows {
		own := ui.Text
		if row.is == 0 {
			own = ui.TextDim
		}
		k.Label(x, y+2, row.name, ui.Body, ui.Plain, ui.Text)
		n := strconv.Itoa(row.is)
		k.Label(r.X+lootValueEnd-k.Measure(n, ui.Heading, ui.Strong), y, n, ui.Heading, ui.Strong, own)
		k.Change(r.X+lootChangeAt, y, row.by)
		y += lootRowTall
	}
	if c.perk != "" {
		k.Rule(x, y, inner)
		y += 2 * ui.Grid
		k.Label(x, y, fitIn(k, c.perk, ui.Body, ui.Strong, inner), ui.Body, ui.Strong, ink)
		k.Lines(x, y+float32(ui.Body)+2*ui.Grid, inner, c.does, ui.Body, ui.Plain, ui.Text)
	}
}
