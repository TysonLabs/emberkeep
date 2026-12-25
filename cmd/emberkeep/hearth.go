package main

import (
	"fmt"
	"image/color"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Hearth station (#323): Craft, Forge, Gild, Break Down and Upgrade
// Hearth, in the Game Guide's frame. It opens from the Hearth button on
// the Guide's "Your land" page, so it works from anywhere, as the Guide's
// ways do; the server refuses it during a fight. Upgrade Hearth waits for
// the Spring Ember (#325). See "Hearth" in docs/ui.md.

// hearthTab is a tab of the Hearth.
type hearthTab int

const (
	tabCraft hearthTab = iota
	tabForge
	tabGild
	tabBreak
	tabUpgrade
	hearthTabs
)

// hearthTabNames are the tabs, in the copy's words.
var hearthTabNames = [hearthTabs]string{"Craft", "Forge", "Gild", "Break Down", "Upgrade Hearth"}

// lineWords are the words of each family's line on the Hearth: the weapon
// family's tag, as "Pick a weapon" has them.
var lineWords = [gear.Cloth]string{"Melee", "Ranged", "Magic", "Support"}

// hearthView is the Hearth's state.
type hearthView struct {
	open bool
	tab  hearthTab
	slot loot.Slot // the slot to craft or forge
	line gear.Line // the line to craft or forge
	sel  uint32    // the piece chosen in a list, 0 for none
	page int
	// confirm is the piece Break Down asks about: "Break it down?"; 0 for
	// none.
	confirm uint32
	// ask: Upgrade Hearth asks "Place the Spring Ember in your hearth?";
	// season: the Season 1 complete screen shows (#325).
	ask, season bool
}

// openHearth opens the Hearth at Craft, for the line of the weapon in
// hand.
func (g *game) openHearth() {
	// An Upgrade Hearth answer can arrive after the keeper backed out of
	// the Hearth. Keep its one-shot completion screen for the next open.
	season := g.guide.hearth.season
	g.guide.hearth = hearthView{open: true, slot: loot.Helm, line: min(gear.LineOf(max(0, g.inHand())), gear.Support), season: season}
	g.gear.said = ""
}

// closeHearth goes back to the Guide's page.
func (g *game) closeHearth() { g.guide.hearth = hearthView{} }

// materialIDs gives the ids of the materials, in the order they are shown: the
// Spring dungeons', then each tier's (#604).
func materialIDs(t *gear.Tuning) []string {
	var out []string
	for _, m := range t.Materials {
		out = append(out, m.ID)
	}
	for _, tier := range loot.Built().TierList {
		out = append(out, tier.Material.ID)
	}
	return out
}

// costWords gives a cost in words: "4 Root Fibre · 5 Ember Essence".
func costWords(t *gear.Tuning, c gear.Cost) string {
	var parts []string
	for _, id := range materialIDs(t) {
		if n := c.Materials[id]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, t.MaterialName(id)))
		}
	}
	if c.Essence > 0 {
		parts = append(parts, fmt.Sprintf("%d Ember Essence", c.Essence))
	}
	return strings.Join(parts, " · ")
}

// haveWords gives what the keeper has of a cost's things: "You have 7
// Root Fibre · 46 Ember Essence".
func haveWords(t *gear.Tuning, k gear.Kit, c gear.Cost) string {
	var parts []string
	for _, id := range materialIDs(t) {
		if c.Materials[id] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", k.Materials[id], t.MaterialName(id)))
		}
	}
	if c.Essence > 0 {
		parts = append(parts, fmt.Sprintf("%d Ember Essence", k.Essence))
	}
	return "You have " + strings.Join(parts, " · ")
}

// upgradable gives the pieces that can be made uncommon: common Spring
// pieces of a family's line, and keepsakes a new tier has better numbers for (#466),
// worn or not.
func upgradable(t *gear.Tuning, k gear.Kit) []gear.Piece {
	var out []gear.Piece
	for _, p := range k.Pieces {
		if p.Rarity == loot.Common && p.Tier == loot.NoTier && gear.Spring(p.Slot) && p.Line != gear.Cloth && p.Keepsake == "" || t.Renewable(p) {
			out = append(out, p)
		}
	}
	return out
}

// gildable gives the pieces that can be gilded, worn or not.
func gildable(k gear.Kit) []gear.Piece {
	var out []gear.Piece
	for _, p := range k.Pieces {
		if gear.Gildable(p) {
			out = append(out, p)
		}
	}
	return out
}

// drawHearth draws the Hearth in the Guide's frame p.
func (s *scene) drawHearth(g *game, p ui.Rect) {
	k := s.hud
	v := &g.guide.hearth
	if k.Choice(ui.Rect{X: p.X + codexEdge, Y: p.Y + 22, W: 96, H: 36}, "‹ Back", ui.Quiet, false) {
		g.closeHearth()
		return
	}
	k.Label(p.X+132, p.Y+22, "HEARTH", ui.Title, ui.Display, ui.Gold)
	k.Rule(p.X+codexEdge, p.Y+codexHead+8, p.W-2*codexEdge)
	t, kit := gear.Built(), g.kit()
	x, y := p.X+codexEdge, p.Y+codexHead+20
	wide := p.W - 2*codexEdge
	if v.season {
		s.drawSeasonDone(g, x, y, wide, p.Y+p.H-codexEdge)
		return
	}
	tabW := (wide - 4*8) / float32(hearthTabs)
	for i := hearthTab(0); i < hearthTabs; i++ {
		r := ui.Rect{X: x + float32(i)*(tabW+8), Y: y, W: tabW, H: 44}
		if s.hearthTab(r, i, v.tab == i) {
			v.tab, v.sel, v.page, v.confirm = i, 0, 0, 0
			g.gear.said = ""
		}
	}
	y += 60
	bottom := p.Y + p.H - codexEdge - 28
	switch v.tab {
	case tabCraft:
		s.drawCraft(g, t, kit, x, y, wide, bottom)
	case tabForge:
		s.drawForge(g, t, kit, x, y, wide)
	case tabGild:
		s.drawGildTab(g, t, kit, x, y, wide, bottom)
	case tabBreak:
		s.drawBreak(g, t, kit, x, y, wide, bottom)
	case tabUpgrade:
		s.drawUpgradeHearth(g, x, y, wide)
	}
	said := g.gearWhy()
	if said == "" {
		said = g.gear.said
	}
	if said != "" {
		k.Label(x, p.Y+p.H-codexEdge-float32(ui.Body), said, ui.Body, ui.Strong, ui.Cream)
	} else {
		k.Label(x, p.Y+p.H-codexEdge-float32(ui.Small), "Esc goes back to the Guide", ui.Small, ui.Plain, ui.TextDim)
	}
}

// hearthTab draws a tab, its picture before its name, and reports whether
// it was used. The open one is gold.
func (s *scene) hearthTab(r ui.Rect, tab hearthTab, on bool) bool {
	k := s.hud
	used, over := k.Pressed(r, !on)
	body, edge, ink := ui.PanelRaised, ui.Border, ui.Text
	switch {
	case on:
		body, edge, ink = ui.PanelActive, ui.Gold, ui.Gold
	case over:
		edge = ui.Gold
	}
	width := float32(ui.BorderWidth)
	if on {
		width = ui.SelectWidth
	}
	k.Box(r, body, edge, width)
	name := hearthTabNames[tab]
	w := 22 + 8 + k.Measure(name, ui.Body, ui.Strong)
	ix := r.X + (r.W-w)/2
	s.drawTabIcon(tab, ix, r.Y+(r.H-22)/2, 22, ink)
	k.Label(ix+30, r.Y+(r.H-float32(ui.Body))/2-1, name, ui.Body, ui.Strong, ink)
	return used
}

// drawTabIcon draws a tab's picture: an anvil, fragments, a gold star,
// arrows round, an ember.
func (s *scene) drawTabIcon(tab hearthTab, x, y, d float32, c color.RGBA) {
	sc := s.hud.Scale()
	switch tab {
	case tabCraft: // an anvil
		rl.DrawRectangleRec(rl.NewRectangle((x+0.1*d)*sc, (y+0.25*d)*sc, 0.8*d*sc, 0.22*d*sc), c)
		rl.DrawTriangle(rl.NewVector2(x*sc, (y+0.25*d)*sc), rl.NewVector2((x+0.1*d)*sc, (y+0.47*d)*sc), rl.NewVector2((x+0.1*d)*sc, (y+0.25*d)*sc), c)
		rl.DrawRectangleRec(rl.NewRectangle((x+0.38*d)*sc, (y+0.47*d)*sc, 0.24*d*sc, 0.3*d*sc), c)
		rl.DrawRectangleRec(rl.NewRectangle((x+0.2*d)*sc, (y+0.77*d)*sc, 0.6*d*sc, 0.15*d*sc), c)
	case tabForge:
		drawFragment(sc, x, y+0.1*d, 0.5*d, c)
		drawFragment(sc, x+0.45*d, y+0.3*d, 0.5*d, c)
	case tabGild:
		drawStar(sc, x+d/2, y+d/2, d/2, ui.Gold)
	case tabBreak: // two arrows chasing round
		drawArrow(sc, x+0.05*d, y+0.35*d, 0.45*d, true, c)
		drawArrow(sc, x+0.5*d, y+0.65*d, 0.45*d, false, c)
		rl.DrawRing(rl.NewVector2((x+d/2)*sc, (y+d/2)*sc), 0.3*d*sc, 0.42*d*sc, 20, 160, 12, c)
		rl.DrawRing(rl.NewVector2((x+d/2)*sc, (y+d/2)*sc), 0.3*d*sc, 0.42*d*sc, 200, 340, 12, c)
	case tabUpgrade:
		drawSpringEmber(sc, x, y, d, float64(c.A)/255)
	}
}

// pickChips draws the slot and line choices of Craft and Forge: a row of
// slots and a row of lines, each chosen one gold. It gives the bottom.
func (s *scene) pickChips(g *game, t *gear.Tuning, x, y, wide float32) float32 {
	k := s.hud
	v := &g.guide.hearth
	k.Label(x, y, "Slot", ui.Small, ui.Strong, ui.TextDim)
	y += 20
	perRow := 4
	cw := (wide - float32(perRow-1)*6) / float32(perRow)
	n := 0
	for sl := range loot.Slots {
		if !gear.Spring(sl) {
			continue // no Spring piece goes there
		}
		r := ui.Rect{X: x + float32(n%perRow)*(cw+6), Y: y + float32(n/perRow)*34, W: cw, H: 28}
		if s.packTab(r, t.SlotList[sl].Name, v.slot == sl) {
			v.slot = sl
		}
		n++
	}
	y += 2*34 + 6
	k.Label(x, y, "Family", ui.Small, ui.Strong, ui.TextDim)
	y += 20
	for l := gear.Melee; l < gear.Cloth; l++ {
		r := ui.Rect{X: x + float32(l)*(cw+6), Y: y, W: cw, H: 28}
		if s.packTab(r, lineWords[l], v.line == l) {
			v.line = l
		}
	}
	return y + 40
}

// drawCraft draws Craft: make a common piece at the left, and upgrade a
// common piece to uncommon at the right.
func (s *scene) drawCraft(g *game, t *gear.Tuning, kit gear.Kit, x, y, wide, bottom float32) {
	k := s.hud
	v := &g.guide.hearth
	half := (wide - 32) / 2
	why := g.gearWhy()
	// Make a piece.
	k.Label(x, y, "Make a piece", ui.Heading, ui.Strong, ui.Gold)
	cy := s.pickChips(g, t, x, y+32, half)
	s.drawNamed(x, cy, "", t, gear.Piece{Slot: v.slot, Rarity: loot.Common, Line: v.line}, ui.Body, ui.Strong)
	cy += 26
	k.Label(x, cy, costWords(t, t.Craft.Common), ui.Small, ui.Strong, ui.Text)
	k.Label(x, cy+18, haveWords(t, kit, t.Craft.Common), ui.Small, ui.Plain, ui.TextDim)
	cy += 44
	can := why == "" && kit.Payable(t.Craft.Common) && len(kit.Pack()) < t.PackSize
	if lockedMake(g.progress.Character, v.slot, v.line) {
		can = false
		k.Label(x+212, cy+(ui.ButtonHeight-float32(ui.Small))/2, lockedMakeWords, ui.Small, ui.Strong, ui.Text)
	}
	if k.Button(ui.Rect{X: x, Y: cy, W: 200, H: ui.ButtonHeight}, "Make it!", ui.Primary, can) {
		g.tell(proto.Craft{Slot: v.slot, Line: v.line, Weapon: max(0, madeType(g.progress.Character, v.line))})
	}

	// Upgrade to uncommon.
	ux := x + half + 32
	k.Label(ux, y, "Upgrade to Uncommon", ui.Heading, ui.Strong, ui.Gold)
	k.Label(ux, y+32, "Pick a common piece to upgrade.", ui.Small, ui.Plain, ui.TextDim)
	uy := y + 56
	pieces := upgradable(t, kit)
	listBottom := bottom - ui.ButtonHeight - 52
	sel := s.pieceList(pieces, t, &v.sel, &v.page, ux, uy, half, listBottom)
	k.Label(ux, listBottom+6, costWords(t, t.Craft.Uncommon), ui.Small, ui.Strong, ui.Text)
	k.Label(ux, listBottom+24, haveWords(t, kit, t.Craft.Uncommon), ui.Small, ui.Plain, ui.TextDim)
	if k.Button(ui.Rect{X: ux, Y: bottom - ui.ButtonHeight, W: 260, H: ui.ButtonHeight}, "Upgrade to Uncommon", ui.Quiet, why == "" && sel && kit.Payable(t.Craft.Uncommon)) {
		g.tell(proto.UpgradePiece{Piece: v.sel})
	}
}

// pieceList draws pieces as rows from y down to bottom, a page at a time,
// with the chosen one marked; it gives whether one of them is chosen.
func (s *scene) pieceList(pieces []gear.Piece, t *gear.Tuning, sel *uint32, page *int, x, y, wide, bottom float32) bool {
	per := max(1, int((bottom-y-32)/(packRowH+packRowGap)))
	pages := max(1, (len(pieces)+per-1)/per)
	*page = min(*page, pages-1)
	if len(pieces) == 0 {
		s.hud.Label(x, y+8, "Nothing here yet.", ui.Small, ui.Plain, ui.TextDim)
	}
	chosen := false
	for i, p := range pieces {
		if p.ID == *sel {
			chosen = true
		}
		if i < *page*per || i >= (*page+1)*per {
			continue
		}
		if s.pieceRow(ui.Rect{X: x, Y: y, W: wide, H: packRowH}, t, p, p.ID == *sel) {
			*sel, chosen = p.ID, true
		}
		y += packRowH + packRowGap
	}
	if pages > 1 {
		s.drawPager(page, pages, x, bottom-28, wide)
	}
	return chosen
}

// drawForge draws Forge: the fragments, the slot and line to forge, and
// Forge it!
func (s *scene) drawForge(g *game, t *gear.Tuning, kit gear.Kit, x, y, wide float32) {
	k := s.hud
	v := &g.guide.hearth
	drawFragment(k.Scale(), x, y, 18, ui.Gold)
	drawFragment(k.Scale(), x+12, y+4, 18, ui.Gold)
	k.Label(x+40, y, "Collect fragments to forge Epic gear!", ui.Body, ui.Plain, ui.Text)
	y += 36
	s.drawFragmentRow(x, y, kit.Fragments, t.ForgeFragments)
	ready := kit.Fragments >= t.ForgeFragments
	if ready {
		rx := x + fragmentsWide*24 + 24
		glow := ui.Gold
		glow.A = 50
		w := k.Measure("Ready to forge!", ui.Heading, ui.Strong)
		k.Box(ui.Rect{X: rx - 8, Y: y - 6, W: w + 16, H: 34}, glow, glow, 0)
		k.Label(rx, y, "Ready to forge!", ui.Heading, ui.Strong, ui.Gold)
	}
	y += 64
	half := (wide - 32) / 2
	cy := s.pickChips(g, t, x, y, half)
	s.drawNamed(x, cy, "", t, gear.Piece{Slot: v.slot, Rarity: loot.Epic, Line: v.line}, ui.Body, ui.Strong)
	bx := x + half + 32
	why := g.gearWhy()
	if k.Button(ui.Rect{X: bx, Y: y + 20, W: 220, H: ui.ButtonHeight}, "Forge it!", ui.Primary, why == "" && ready && !lockedMake(g.progress.Character, v.slot, v.line) && len(kit.Pack()) < t.PackSize) {
		g.tell(proto.Forge{Slot: v.slot, Line: v.line, Weapon: max(0, madeType(g.progress.Character, v.line))})
	}
	if lockedMake(g.progress.Character, v.slot, v.line) {
		k.Label(bx, y+20+ui.ButtonHeight+8, lockedMakeWords, ui.Body, ui.Strong, ui.Text)
	} else if need := needFragments(t, kit.Fragments); need != "" {
		k.Label(bx, y+20+ui.ButtonHeight+8, need, ui.Body, ui.Strong, ui.Text)
	}
}

// drawGildTab draws Gild: the Epic pieces at the left, and the one
// chosen with its gild steps and Gild it! at the right.
func (s *scene) drawGildTab(g *game, t *gear.Tuning, kit gear.Kit, x, y, wide, bottom float32) {
	k := s.hud
	v := &g.guide.hearth
	drawStar(k.Scale(), x+10, y+9, 10, ui.Gold)
	k.Label(x+28, y, "Add gold to your Epic gear to make it stronger and shinier!", ui.Body, ui.Plain, ui.Text)
	y += 36
	pieces := gildable(kit)
	if len(pieces) == 0 {
		k.Label(x, y+8, "Only Epic gear from Spring can be gilded.", ui.Body, ui.Strong, ui.TextDim)
		return
	}
	half := (wide - 32) / 2
	if !s.pieceList(pieces, t, &v.sel, &v.page, x, y, half, bottom) {
		return
	}
	p, _ := kit.Piece(v.sel)
	rx := x + half + 32
	s.drawNamed(rx, y, "", t, p, ui.Body, ui.Strong)
	y += 32
	for i := range gear.MaxGild {
		ink := ui.Gold
		for range i + 1 {
			ink = shinier(ink)
		}
		cx := rx + 20 + float32(i)*48
		if i < p.Gild {
			drawStar(k.Scale(), cx, y+16, 16, ink)
		} else {
			drawStar(k.Scale(), cx, y+16, 16, ui.PanelActive)
		}
		step := fmt.Sprintf("+%d", i+1)
		k.Label(cx-k.Measure(step, ui.Small, ui.Strong)/2, y+36, step, ui.Small, ui.Strong, ui.TextDim)
	}
	y += 64
	if p.Gild >= gear.MaxGild {
		k.Label(rx, y, fmt.Sprintf("Fully gilded! +%d", gear.MaxGild), ui.Heading, ui.Strong, ui.Gold)
		return
	}
	cost := t.GildCost(p.Gild)
	k.Label(rx, y, fmt.Sprintf("%d Ember Essence", cost), ui.Small, ui.Strong, ui.Text)
	k.Label(rx, y+18, fmt.Sprintf("You have %d Ember Essence", kit.Essence), ui.Small, ui.Plain, ui.TextDim)
	if k.Button(ui.Rect{X: rx, Y: y + 44, W: 200, H: ui.ButtonHeight}, "Gild it!", ui.Primary, g.gearWhy() == "" && kit.Essence >= cost) {
		g.tell(proto.Gild{Piece: p.ID})
	}
}

// drawBreak draws Break Down: the pieces of the Backpack at the left, and
// the one chosen with what it gives at the right, asked first.
func (s *scene) drawBreak(g *game, t *gear.Tuning, kit gear.Kit, x, y, wide, bottom float32) {
	k := s.hud
	v := &g.guide.hearth
	half := (wide - 32) / 2
	before := v.sel
	if !s.pieceList(breakable(kit), t, &v.sel, &v.page, x, y, half, bottom) {
		return
	}
	if v.sel != before {
		v.confirm = 0
	}
	p, _ := kit.Piece(v.sel)
	rx := x + half + 32
	s.drawNamed(rx, y, "", t, p, ui.Body, ui.Strong)
	got := t.BreakDownGives(kit, p)
	gives := fmt.Sprintf("+%d Ember Essence", got.Essence)
	switch {
	case got.Stuff.Count > 0:
		gives = fmt.Sprintf("+%d %s", got.Stuff.Count, t.MaterialName(got.Stuff.Material))
	case got.Fragments > 0:
		gives = fragments(got.Fragments)
	}
	k.Label(rx, y+30, "Gives "+gives, ui.Body, ui.Plain, ui.Text)
	y += 64
	why := g.gearWhy()
	if v.confirm != p.ID {
		if k.Button(ui.Rect{X: rx, Y: y, W: 200, H: ui.ButtonHeight}, "Break Down", ui.Destructive, why == "") {
			v.confirm = p.ID
		}
		return
	}
	k.Label(rx, y, "Break it down?", ui.Heading, ui.Strong, ui.Text)
	y += 32
	if k.Button(ui.Rect{X: rx, Y: y, W: 120, H: ui.ButtonHeight}, "Yes", ui.Destructive, why == "") {
		g.tell(proto.BreakDown{Piece: p.ID})
		v.sel = 0
	}
	if k.Button(ui.Rect{X: rx + 136, Y: y, W: 120, H: ui.ButtonHeight}, "No", ui.Quiet, true) {
		v.confirm = 0
	}
}

// drawUpgradeHearth draws Upgrade Hearth (#325): it waits for the Spring
// Ember, which the Nature Elemental gives; with the ember in the pack it
// asks to place it, once; then the hearth burns brighter.
func (s *scene) drawUpgradeHearth(g *game, x, y, wide float32) {
	k := s.hud
	v := &g.guide.hearth
	centre := func(words string, y float32, size ui.Size, face ui.Face, ink color.RGBA) {
		k.Label(x+(wide-k.Measure(words, size, face))/2, y, words, size, face, ink)
	}
	drawSpringEmber(k.Scale(), x+wide/2-32, y+8, 64, 1)
	button := ui.Rect{X: x + (wide-240)/2, Y: y + 140, W: 240, H: ui.ButtonHeight}
	switch {
	case g.deeds.SeasonDone():
		centre("Your hearth burns brighter!", y+92, ui.Dialog, ui.Strong, ui.Gold)
		k.Button(button, "Hearth upgraded", ui.Quiet, false)
	case v.ask:
		centre("Place the Spring Ember in your hearth?", y+92, ui.Dialog, ui.Strong, ui.Gold)
		yes := ui.Rect{X: x + wide/2 - 12 - 180, Y: y + 140, W: 180, H: ui.ButtonHeight}
		no := ui.Rect{X: x + wide/2 + 12, Y: y + 140, W: 180, H: ui.ButtonHeight}
		if k.Button(yes, "Yes!", ui.Primary, g.gearWhy() == "") {
			g.tell(proto.UpgradeHearth{})
		}
		if k.Button(no, "Not yet", ui.Quiet, true) {
			v.ask = false
		}
	case g.kit().Embers > 0:
		centre("You brought the Spring Ember home!", y+92, ui.Dialog, ui.Strong, ui.Gold)
		if k.Button(button, "Upgrade Hearth", ui.Primary, g.gearWhy() == "") {
			v.ask = true
			g.gear.said = ""
		}
	default:
		centre("Bring the Spring Ember home!", y+92, ui.Dialog, ui.Strong, ui.Gold)
		k.Button(button, "Upgrade Hearth", ui.Primary, false)
	}
}

// drawSeasonDone draws the Season 1 complete screen in the Hearth's frame,
// from y to bottom (#325).
func (s *scene) drawSeasonDone(g *game, x, y, wide, bottom float32) {
	k := s.hud
	centre := func(words string, y float32, size ui.Size, face ui.Face, ink color.RGBA) {
		k.Label(x+(wide-k.Measure(words, size, face))/2, y, words, size, face, ink)
	}
	mid := y + (bottom-y)/2
	s.title(x+wide/2, mid-120, "Season 1 complete!")
	centre("You brought the Spring Ember home, keeper!", mid-78, ui.Dialog, ui.Strong, ui.Cream)
	drawSpringEmber(k.Scale(), x+wide/2-48, mid-36, 96, 1)
	home := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconHome, ink) }
	if k.ButtonArt(ui.Rect{X: x + (wide-260)/2, Y: mid + 80, W: 260, H: ui.ButtonHeight}, "Back to hearth", ui.Heading, ui.Primary, true, 22, home) {
		g.guide.hearth.season = false
	}
}
