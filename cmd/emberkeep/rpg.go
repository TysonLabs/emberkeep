package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The keeper's three menus (#337): Character (P), Inventory (I) and
// Talents & Abilities (K). Each key opens its menu, closes it again, and
// changes straight to another of the three. A small bar of buttons beside
// the action bar opens them by click, with the Game Guide (Tab), and a
// strip by the health shows the Keeper Level and the weapon in hand. See
// "Character, Inventory and Talents & Abilities" in docs/ui.md.

// rpgPane is one of the three menus, or none.
type rpgPane int

const (
	rpgNone rpgPane = iota
	rpgCharacter
	rpgInventory
	rpgTalents
	rpgPanes
)

// rpgMenus are the menus' names and keys, as their tabs and buttons show
// them.
var rpgMenus = [rpgPanes]struct{ name, key string }{
	rpgCharacter: {"Character", "P"},
	rpgInventory: {"Inventory", "I"},
	rpgTalents:   {"Talents & Abilities", "K"},
}

// rpgKeys are the keys that open the menus. No other key of the game is
// one of them (rpg_test.go): C stays the chip key of build mode.
var rpgKeys = [...]struct {
	key  int32
	pane rpgPane
}{
	{rl.KeyP, rpgCharacter},
	{rl.KeyI, rpgInventory},
	{rl.KeyK, rpgTalents},
}

// chipHeld says whether the chip key, C, is held in build mode (#280):
// down reads a key. The menus' keys never chip (#337).
func chipHeld(down func(int32) bool) bool { return down(rl.KeyC) }

// rpgView is the state of the three menus.
type rpgView struct {
	open   rpgPane
	gear   gearView   // the piece chosen, and the Backpack's group and page
	skills skillsView // the weapon Talents & Abilities shows
}

// typing says a name is being typed in the Guide, or the block painter
// has the keys: the game's letter keys do nothing then.
func (g *game) typing() bool {
	return g.at.menu && (g.shop.name.Typing() || g.guide.painting != nil)
}

// rpgKeysWork says whether the menus' keys work now: not while a name is
// typed, with the game menu (Esc) open, on a Sparring screen (its end
// screens too), on a dungeon's screens (Dungeon Clear too), or between
// two worlds.
func (g *game) rpgKeysWork() bool {
	return !g.menu.open && !g.typing() && !g.sparUI.open() && !g.dungeonModal() && !g.busy()
}

// pressRPG is a menu's key pressed: it opens that menu, or closes it when
// it is open, when the keys work.
func (g *game) pressRPG(p rpgPane) {
	if !g.rpgKeysWork() {
		return
	}
	if g.rpg.open == p {
		g.closeRPG()
		return
	}
	g.openRPG(p)
}

// openRPG opens a menu, in place of the Guide, the Build Library or
// another of the three. Opening Inventory clears its gold dot.
func (g *game) openRPG(p rpgPane) {
	if p <= rpgNone || p >= rpgPanes {
		return
	}
	if g.at.menu {
		g.closeMenu()
	}
	g.closeLibrary()
	g.rpg = rpgView{open: p, gear: gearView{group: g.rpg.gear.group}}
	if p == rpgInventory {
		g.gearNew = false
	}
	g.gear.said = ""
	g.menu.closing = false // the game menu's fade must not draw over it
	g.fight.PutAway()
}

// closeRPG closes the menu open. The click that closed it is not also a
// blow.
func (g *game) closeRPG() {
	if g.rpg.open == rpgNone {
		return
	}
	g.rpg.open = rpgNone
	g.settle()
}

// --- The micro menu bar ---

// microButton is a button of the bar beside the action bar.
type microButton int

const (
	microCharacter microButton = iota
	microInventory
	microTalents
	microGuide
	microButtons
)

// microSide and microGap are a button's side and the room between two;
// microApart is the room between the action bar and the buttons, and
// sparSide the room the Sparring group takes right of the fighting bar.
const (
	microSide  = 44
	microGap   = 6
	microApart = 16
	sparSide   = tallyWide + 32
)

// microBoxes gives the boxes of the bar's buttons on a screen of w by h
// design units: right of the fighting bar of fightN slots (and of the
// Sparring group during a run), or right of the build bar, clear of the
// Build Library's button. They go in a row where there is room, else two
// by two.
func microBoxes(m mode, fightN int, spar bool, w, h float32) []ui.Rect {
	var x, top float32 // left of the buttons, and the top of the slots
	if m == fighting {
		row := ui.FightRow(max(1, fightN), w, h)
		last := row[len(row)-1]
		x, top = last.X+last.W+ui.FightSide, last.Y
		if spar {
			x += sparSide
		}
	} else {
		p := planBar(barCells, w, h)
		x, top = p.panel.X+p.panel.W+microApart, p.slots[0].Y
	}
	boxes := make([]ui.Rect, microButtons)
	rowWide := float32(microButtons*microSide + (microButtons-1)*microGap)
	if w-hudMargin-x >= rowWide {
		for i := range boxes {
			boxes[i] = ui.Rect{X: x + float32(i)*(microSide+microGap), Y: top + (ui.SlotSize-microSide)/2, W: microSide, H: microSide}
		}
		return boxes
	}
	y := top + ui.SlotSize - (2*microSide + microGap)
	for i := range boxes {
		boxes[i] = ui.Rect{X: x + float32(i%2)*(microSide+microGap), Y: y + float32(i/2)*(microSide+microGap), W: microSide, H: microSide}
	}
	return boxes
}

// microAt gives the button under a point, in design units, or -1.
func microAt(boxes []ui.Rect, x, y float32) microButton {
	for i, r := range boxes {
		if r.Has(x, y) {
			return microButton(i)
		}
	}
	return -1
}

// microBoxesNow gives the bar's boxes as the game is now.
func (g *game) microBoxesNow(w, h float32) []ui.Rect {
	return microBoxes(g.mode, g.fightSlots(), g.spar != nil, w, h)
}

// useMicro opens what a button of the bar opens.
func (g *game) useMicro(b microButton) {
	switch b {
	case microCharacter:
		g.openRPG(rpgCharacter)
	case microInventory:
		g.openRPG(rpgInventory)
	case microTalents:
		g.openRPG(rpgTalents)
	case microGuide:
		if g.rpgKeysWork() && !g.at.menu {
			g.toggleGuide()
		}
	}
}

// hudClick takes a left click with the pointer free: on a button of the
// bar beside the action bar, or on the HUD strip's Keeper Level (which
// opens Character) or weapon (Talents & Abilities). It gives whether the
// click was used: then it places, breaks, swings and aims nothing.
func (g *game) hudClick(x, y, w, h float32) bool {
	if !g.rpgKeysWork() || g.inMenu() {
		return false
	}
	if b := microAt(g.microBoxesNow(w, h), x, y); b >= 0 {
		g.useMicro(b)
		return true
	}
	keeper, weapon := stripParts(stripAt(g.mode, g.fightSlots(), w, h))
	switch {
	case keeper.Has(x, y):
		g.openRPG(rpgCharacter)
		return true
	case weapon.Has(x, y):
		g.openRPG(rpgTalents)
		return true
	}
	return false
}

// drawMicroBar draws the bar's buttons: each its picture, its key in a key
// cap in its corner, its name when the pointer rests on it, and a gold
// edge while its menu is open. A soft gold dot marks Talents & Abilities
// while a perk or mastery waits, and Inventory after gear was found.
func (s *scene) drawMicroBar(g *game) {
	k := s.hud
	boxes := g.microBoxesNow(k.W(), k.H())
	due := [microButtons]bool{
		microInventory: g.gearNew,
		microTalents:   talentsDue(g.progress.Character, progress.Built()),
	}
	open := [microButtons]bool{
		microCharacter: g.rpg.open == rpgCharacter,
		microInventory: g.rpg.open == rpgInventory,
		microTalents:   g.rpg.open == rpgTalents,
		microGuide:     g.at.menu,
	}
	names := [microButtons]string{"Character", "Inventory", "Talents & Abilities", "Guide"}
	keys := [microButtons]string{"P", "I", "K", "Tab"}
	mx, my, _ := k.Pointer()
	for i, r := range boxes {
		over := r.Has(mx, my) && !g.inMenu()
		body, edge, width := fadedBy(ui.Panel, 0.9), ui.Border, float32(ui.BorderWidth)
		if over {
			body, edge = ui.PanelActive, ui.Gold
		}
		if open[i] {
			edge, width = ui.Gold, ui.SelectWidth
		}
		k.Box(r, body, edge, width)
		drawMicroIcon(k, microButton(i), r.Inset(11), ui.Gold)
		// The key in a small cap at the foot of the button.
		kw := k.Measure(keys[i], ui.Small, ui.Strong) + 8
		cap := ui.Rect{X: r.X + r.W - kw - 2, Y: r.Y + r.H - float32(ui.Small) - 6, W: kw, H: float32(ui.Small) + 4}
		k.Box(cap, ui.Panel, ui.Border, 1)
		k.LabelIn(cap, keys[i], ui.Small, ui.Strong, ui.Cream)
		if due[i] {
			drawDueDot(k, r.X+r.W-6, r.Y+6, g.settings.ReducedMotion)
		}
		if !g.inMenu() {
			k.Tooltip(r, names[i]+" ("+keys[i]+")", "")
		}
	}
}

// drawDueDot draws the gold dot that says something waits: a soft pulse
// of its glow, never a flash; still with reduced motion.
func drawDueDot(k *ui.Kit, cx, cy float32, still bool) {
	glow := float32(0.35)
	if !still {
		glow = 0.25 + 0.2*float32(0.5+0.5*math.Sin(rl.GetTime()*2*math.Pi/1.6))
	}
	k.Dot(cx, cy, 16, fadedBy(ui.Gold, glow), fadedBy(ui.Gold, 0), 0)
	k.Dot(cx, cy, 9, ui.Gold, ui.TextOnLight, 1)
}

// drawMicroIcon draws a button's picture in a box, in design units: a
// keeper (Character), a bag (Inventory), a star (Talents & Abilities) or
// a book (the Guide).
func drawMicroIcon(k *ui.Kit, b microButton, r ui.Rect, c color.RGBA) {
	sc := k.Scale()
	switch b {
	case microCharacter:
		rl.DrawCircleV(rl.NewVector2((r.X+r.W/2)*sc, (r.Y+r.H*0.24)*sc), r.W*0.22*sc, c)
		body := rl.NewRectangle((r.X+r.W*0.2)*sc, (r.Y+r.H*0.52)*sc, r.W*0.6*sc, r.H*0.48*sc)
		rl.DrawRectangleRounded(body, 0.6, 6, c)
	case microInventory:
		// A pouch: a round body, its neck tied with a band.
		rl.DrawCircleV(rl.NewVector2((r.X+r.W/2)*sc, (r.Y+r.H*0.64)*sc), r.W*0.38*sc, c)
		neck := rl.NewRectangle((r.X+r.W*0.32)*sc, (r.Y+r.H*0.1)*sc, r.W*0.36*sc, r.H*0.32*sc)
		rl.DrawRectangleRounded(neck, 0.5, 6, c)
		rl.DrawRectangleRec(rl.NewRectangle((r.X+r.W*0.28)*sc, (r.Y+r.H*0.3)*sc, r.W*0.44*sc, r.H*0.08*sc), ui.Panel)
	case microTalents:
		drawStar(sc, r.X+r.W/2, r.Y+r.H/2+1, r.W/2, c)
	default:
		k.Icon(r.X, r.Y, r.W, ui.IconBook, c)
	}
}

// --- The HUD strip ---

// The HUD strip's sizes, in design units.
const (
	stripWide = 248
	stripTall = 70
	stripPad  = 8
	stripRow  = 22 // the Keeper Level's row
	stripBarH = 6
)

// stripAt gives the HUD strip's box: above the player's health in
// fighting mode, above the build bar's left end in build mode.
func stripAt(m mode, fightN int, w, h float32) ui.Rect {
	if m == fighting {
		first := ui.FightRow(max(1, fightN), w, h)[0]
		heart := planHealth(first).heart
		return ui.Rect{X: max(hudMargin, heart.X), Y: heart.Y - 8 - stripTall, W: stripWide, H: stripTall}
	}
	p := ui.BarPanel(barCells, w, h)
	return ui.Rect{X: p.X, Y: p.Y - 8 - stripTall, W: stripWide, H: stripTall}
}

// stripParts gives the strip's two parts: the Keeper Level, and the
// weapon in hand.
func stripParts(r ui.Rect) (keeper, weapon ui.Rect) {
	keeper = ui.Rect{X: r.X, Y: r.Y, W: r.W, H: stripPad + stripRow + 4}
	weapon = ui.Rect{X: r.X, Y: keeper.Y + keeper.H, W: r.W, H: r.H - keeper.H}
	return keeper, weapon
}

// drawStrip draws the HUD strip: a "Lv 4" badge with a thin gold bar to
// the next Keeper Level, and the weapon in hand by name with its Weapon
// Level and a thin gold bar. Cream words and gold bars only.
func (s *scene) drawStrip(g *game) {
	k := s.hud
	t := progress.Built()
	c := g.progress.Character
	r := stripAt(g.mode, g.fightSlots(), k.W(), k.H())
	keeper, weapon := stripParts(r)
	mx, my, _ := k.Pointer()
	k.Box(r, fadedBy(ui.Panel, 0.82), fadedBy(ui.Border, 0.8), 1)
	for _, part := range []ui.Rect{keeper, weapon} {
		if part.Has(mx, my) && !g.inMenu() {
			k.Box(part.Inset(2), ui.PanelActive, ui.Gold, 1)
		}
	}
	// The Keeper Level.
	x, y := r.X+stripPad, r.Y+stripPad
	badge := fmt.Sprintf("Lv %d", c.Level)
	bw := k.Measure(badge, ui.Small, ui.Strong) + 14
	k.Box(ui.Rect{X: x, Y: y, W: bw, H: stripRow}, ui.Gold, ui.Gold, 0)
	k.LabelIn(ui.Rect{X: x, Y: y, W: bw, H: stripRow}, badge, ui.Small, ui.Strong, ui.TextOnLight)
	share, _ := levelShare(c.Level, c.XP, t.KeeperXP)
	k.Bar(ui.Rect{X: x + bw + 10, Y: y + (stripRow-stripBarH)/2, W: r.X + r.W - stripPad - (x + bw + 10), H: stripBarH}, share, ui.Gold)
	// The weapon in hand.
	f := g.inHand()
	w := c.Weapons[f]
	y = weapon.Y + 2
	k.Icon(x, y, 18, weaponIcon(f), ui.Gold)
	words := fitIn(k, fmt.Sprintf("%s · Lv %d", combat.Of(f).Name, w.Level), ui.Small, ui.Strong, r.W-2*stripPad-26)
	k.Label(x+26, y+(18-float32(ui.Small))/2, words, ui.Small, ui.Strong, ui.Cream)
	share, _ = levelShare(w.Level, w.XP, t.WeaponXP)
	k.Bar(ui.Rect{X: x, Y: y + 24, W: r.W - 2*stripPad, H: stripBarH - 2}, share, ui.Gold)
	if !g.inMenu() {
		k.Tooltip(keeper, fmt.Sprintf("Keeper Level %d", c.Level), "Click for your Character (P).")
		k.Tooltip(weapon, fmt.Sprintf("%s Level %d", combat.Of(f).Name, w.Level), "Click for Talents & Abilities (K).")
	}
}

// --- The menus ---

// drawRPG draws the menu open: a panel with a tab for each of the three
// menus, Close, and the menu.
func (s *scene) drawRPG(g *game) {
	k := s.hud
	k.Fill(ui.Scrim)
	p := paneRect(k.W(), k.H())
	k.SolidFrame(p)
	x := p.X + codexEdge
	for pane := rpgCharacter; pane < rpgPanes; pane++ {
		m := rpgMenus[pane]
		w := k.Measure(m.name, ui.Body, ui.Strong) + k.KeyCapWidth(m.key) + 40
		r := ui.Rect{X: x, Y: p.Y + 20, W: w, H: 40}
		dot := pane == rpgTalents && talentsDue(g.progress.Character, progress.Built()) || pane == rpgInventory && g.gearNew
		if s.rpgTab(r, m.name, m.key, pane == g.rpg.open, dot) {
			g.openRPG(pane)
			return
		}
		x += w + 8
	}
	if k.Choice(ui.Rect{X: p.X + p.W - codexEdge - 96, Y: p.Y + 22, W: 96, H: 36}, "Close", ui.Quiet, false) {
		g.closeRPG()
		return
	}
	k.Rule(p.X+codexEdge, p.Y+codexHead+8, p.W-2*codexEdge)
	switch g.rpg.open {
	case rpgCharacter:
		s.drawCharacter(g, p)
	case rpgInventory:
		s.drawInventory(g, p)
	case rpgTalents:
		s.drawTalents(g, p)
	}
	s.drawHintRow([]menuHint{{key: "ESC", words: "Close"}, {key: "P", words: "Character"}, {key: "I", words: "Inventory"}, {key: "K", words: "Talents"}})
}

// rpgTab draws a menu's tab, its name and its key, gold when open, with a
// gold dot when something waits there. It reports whether it was used.
func (s *scene) rpgTab(r ui.Rect, name, key string, on, dot bool) bool {
	k := s.hud
	used, over := k.Pressed(r, !on)
	body, edge, ink := ui.PanelRaised, ui.Border, ui.Text
	switch {
	case on:
		body, edge, ink = ui.Gold, ui.Gold, ui.TextOnLight
	case over:
		edge = ui.Gold
	}
	k.Box(r, body, edge, ui.BorderWidth)
	k.Label(r.X+14, r.Y+(r.H-float32(ui.Body))/2-1, name, ui.Body, ui.Strong, ink)
	kx := r.X + 14 + k.Measure(name, ui.Body, ui.Strong) + 10
	k.KeyCap(kx, r.Y+(r.H-24)/2, key)
	if dot {
		drawDueDot(k, r.X+r.W-4, r.Y+4, true)
	}
	return used
}

// keeperStats gives the keeper's stats from the gear worn, with the
// weapon in hand, as the Character menu lists them.
func keeperStats(t *gear.Tuning, kit gear.Kit, hand progress.Family) [][2]string {
	st := t.Stats(kit, hand)
	return [][2]string{
		{"Health", fmt.Sprintf("%.0f", playerMost+st.Health)},
		{"Armour", fmt.Sprintf("%.0f", st.Armour)},
		{"Damage", fmt.Sprintf("+%.0f%%", st.Damage)},
		{"Ember Essence found", fmt.Sprintf("+%.0f%%", st.Essence)},
	}
}

// The Character menu's columns, in design units.
const (
	charStatsW  = 280
	charColGap  = 24
	charRowTall = 30
)

// drawCharacter draws the Character menu: the paper doll at the left;
// the Keeper Level, the keeper's stats and the weapon in hand in the
// middle; the four weapons to choose from and the piece chosen on the
// doll at the right.
func (s *scene) drawCharacter(g *game, p ui.Rect) {
	k := s.hud
	t, kit := gear.Built(), g.kit()
	pt := progress.Built()
	c := g.progress.Character
	v := &g.rpg.gear
	if _, ok := kit.Piece(v.sel); !ok {
		v.sel = 0
	}
	top := p.Y + codexHead + 20
	left := p.X + codexEdge
	s.drawDoll(g, t, kit, left, top)

	// The keeper.
	x := left + dollW + charColGap
	y := top
	k.Label(x, y, "KEEPER", ui.Heading, ui.Display, ui.Gold)
	y += 32
	s.drawLevelBar(ui.Rect{X: x, Y: y, W: charStatsW, H: 40}, "Keeper Level", c.Level, c.XP, pt.KeeperXP)
	y += 52
	for _, st := range keeperStats(t, kit, g.inHand()) {
		r := ui.Rect{X: x, Y: y, W: charStatsW, H: charRowTall}
		k.Box(r, ui.PanelRaised, ui.PanelRaised, 0)
		k.Label(r.X+12, r.Y+(r.H-float32(ui.Small))/2, st[0], ui.Small, ui.Plain, ui.TextDim)
		k.Label(r.X+r.W-12-k.Measure(st[1], ui.Body, ui.Strong), r.Y+(r.H-float32(ui.Body))/2, st[1], ui.Body, ui.Strong, ui.Text)
		y += charRowTall + 4
	}
	y += 12
	f := g.inHand()
	k.Label(x, y, "IN YOUR HANDS", ui.Heading, ui.Display, ui.Gold)
	y += 32
	k.Icon(x, y, 22, weaponIcon(f), ui.Gold)
	k.Label(x+32, y+2, combat.Of(f).Name, ui.Body, ui.Strong, ui.Text)
	y += 30
	s.drawLevelBar(ui.Rect{X: x, Y: y, W: charStatsW, H: 40}, "Weapon Level", c.Weapons[f].Level, c.Weapons[f].XP, pt.WeaponXP)

	// The weapons, and the piece chosen.
	x += charStatsW + charColGap
	wide := p.X + p.W - codexEdge - x
	y = s.drawWeaponChoices(g, x, top, wide)
	if piece, ok := kit.Piece(v.sel); ok {
		s.drawWorn(t, piece, g.inHand(), x, y+16, wide)
	}
}

// drawWeaponChoices draws "Your weapons": a choice for each of the four
// starter weapons, the one in hand marked, with why they cannot be
// changed now if they cannot. Choosing another asks the server for it
// (SetWeapon); its Progress then puts it in hand. It gives the bottom.
func (s *scene) drawWeaponChoices(g *game, x, y, wide float32) float32 {
	k := s.hud
	why := g.weaponWhy()
	k.Label(x, y, "YOUR WEAPONS", ui.Heading, ui.Display, ui.Gold)
	y += 32
	for _, c := range weaponChoices {
		r := ui.Rect{X: x, Y: y, W: wide, H: 40}
		hand := g.inHand() == c.family
		if k.ChoiceIf(r, combat.Of(c.family).Name, ui.Quiet, why == "" || hand, hand) && why == "" && !hand {
			g.pickWeapon(c.family)
		}
		y += 46
	}
	if why != "" {
		k.Label(x, y, why, ui.Small, ui.Strong, ui.TextDim)
	} else {
		k.Label(x, y, "Change any time outside a fight.", ui.Small, ui.Plain, ui.TextDim)
	}
	return y + 20
}

// drawWorn draws a piece worn, chosen on the paper doll: its quality,
// name and slot, and what it gives.
func (s *scene) drawWorn(t *gear.Tuning, p gear.Piece, hand progress.Family, x, y, wide float32) {
	k := s.hud
	k.Label(x, y, t.Qualities[p.Quality].Name, ui.Body, ui.Strong, qualityInk(p.Quality))
	y += 22
	y += k.Lines(x, y, wide, t.Plain(p), ui.Body, ui.Strong, ui.Text) + 2
	k.Label(x, y, t.SlotList[p.Slot].Name, ui.Small, ui.Plain, ui.TextDim)
	s.drawGild(x+k.Measure(t.SlotList[p.Slot].Name, ui.Small, ui.Plain)+8, y, p.Gild)
	y += 22
	st := t.Of(p, hand)
	var lines []string
	switch {
	case p.Slot == gear.Weapon:
		lines = []string{fmt.Sprintf("Damage +%.0f%%", st.Damage)}
	case p.Slot.Armour():
		lines = []string{fmt.Sprintf("Armour %.0f", st.Armour), fmt.Sprintf("Health +%.0f", st.Health)}
	default:
		lines = []string{fmt.Sprintf("Ember Essence +%.0f%%", st.Essence)}
	}
	for _, l := range lines {
		k.Label(x, y, l, ui.Small, ui.Strong, ui.Text)
		y += 20
	}
}

// drawInventory draws the Inventory menu: the Backpack at the left, with
// Wear or Hold on each piece; the piece chosen, compared with the one
// worn; and the Hearth.
func (s *scene) drawInventory(g *game, p ui.Rect) {
	k := s.hud
	t, kit, v := gear.Built(), g.kit(), &g.rpg.gear
	if _, ok := kit.Piece(v.sel); !ok {
		v.sel = 0
	}
	top := p.Y + codexHead + 20
	left := p.X + codexEdge
	bottom := p.Y + p.H - codexEdge
	s.drawPack(g, t, kit, left, top, bottom)
	x := left + packW + charColGap
	wide := p.X + p.W - codexEdge - x
	// The Hearth, at the foot of the right column.
	hy := bottom - ui.ButtonHeight - 24
	inside := g.at.realm == proto.Dungeon
	s.drawChosen(g, t, kit, x, top, wide)
	if k.Button(ui.Rect{X: x, Y: hy, W: min(wide, 240), H: ui.ButtonHeight}, "Hearth", ui.Primary, !inside) && !inside {
		g.openHearthMenu()
		return
	}
	why := "Make and change your gear at the Hearth."
	if inside {
		why = "Not inside a dungeon!"
	}
	k.Label(x, hy+ui.ButtonHeight+6, why, ui.Small, ui.Plain, ui.TextDim)
}

// openHearthMenu opens the Hearth station: in the Guide at Your land, so
// Back goes to that page.
func (g *game) openHearthMenu() {
	if g.at.realm == proto.Dungeon {
		return
	}
	g.closeRPG()
	if !g.at.menu {
		g.toggleGuide()
	}
	if !g.at.menu {
		return // the Guide does not open now (a Sparring run)
	}
	g.guide.entry = guideLand
	if !g.guide.hearth.open {
		g.openHearth()
	}
}

// weaponsCueText is the first-play cue (#337).
const weaponsCueText = "You have 4 weapons! Press P to open Character and try them."

// weaponsCueTime is how long the cue shows, in seconds.
const weaponsCueTime = 8.0

// weaponsCue says the first-play cue once on this computer, in play, and
// keeps that it was said, as the Sparring card is kept (seenCard).
func (g *game) weaponsCue() {
	if g.settings.SeenWeaponsCue {
		return
	}
	g.settings.SeenWeaponsCue = true
	g.said, g.saidFor = weaponsCueText, weaponsCueTime
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}
