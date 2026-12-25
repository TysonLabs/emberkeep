package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The keeper's four menus (#337): Character (P), Weapons (U), Inventory
// (I) and Talents & Abilities (K). Each key opens its menu, closes it
// again, and changes straight to another of them. A small bar of buttons beside
// the action bar opens them by click, with the Game Guide (Tab), and a
// strip by the health shows the Keeper Level and the weapon in hand. See
// "Character, Weapons, Inventory and Talents & Abilities" in docs/ui.md.

// rpgPane is one of the three menus, or none.
type rpgPane int

const (
	rpgNone rpgPane = iota
	rpgCharacter
	rpgWeapons
	rpgInventory
	rpgTalents
	rpgMap // the map of the whole land (worldmap.go)
	rpgPanes
)

// rpgMenus are the menus' names and keys, as their tabs and buttons show
// them.
var rpgMenus = [rpgPanes]struct{ name, key string }{
	rpgCharacter: {"Character", "P"},
	rpgWeapons:   {"Weapons", "U"},
	rpgInventory: {"Inventory", "I"},
	rpgTalents:   {"Talents & Abilities", "K"},
	rpgMap:       {"Map", "M"},
}

// rpgKeys are the keys that open the menus. No other key of the game is
// one of them (rpg_test.go): C stays the chip key of build mode.
var rpgKeys = [...]struct {
	key  int32
	pane rpgPane
}{
	{rl.KeyP, rpgCharacter},
	{rl.KeyU, rpgWeapons},
	{rl.KeyI, rpgInventory},
	{rl.KeyK, rpgTalents},
	{rl.KeyM, rpgMap},
}

// chipHeld says whether the chip key, C, is held in build mode (#280):
// down reads a key. The menus' keys never chip (#337).
func chipHeld(down func(int32) bool) bool { return down(rl.KeyC) }

// rpgView is the state of the four menus.
type rpgView struct {
	open rpgPane
	// waitDraw leaves one frame between a Dungeon Clear button's release
	// and the menu it opens. Otherwise that same release can use a control
	// under the button in the newly drawn menu.
	waitDraw bool
	gear     gearView    // Inventory's slot filter and page
	mapZoom  int         // Map's place in mapZooms
	weapons  weaponsView // the type Weapons shows
	skills   skillsView  // the weapon Talents & Abilities shows
	// stripKeeper and stripWeapon are the HUD strip's parts as last drawn:
	// what a click on the strip finds.
	stripKeeper, stripWeapon ui.Rect
	stripCharm               ui.Rect // the charm's button beside it (charms.go), empty for none
}

// rpgDraws says whether the open RPG menu draws this frame. A menu opened
// while Dungeon Clear is being drawn waits until the release that opened it
// is over, so that release belongs to one screen only.
func (g *game) rpgDraws() bool {
	if g.rpg.open == rpgNone {
		return false
	}
	if g.rpg.waitDraw {
		g.rpg.waitDraw = false
		return false
	}
	return true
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
	if g.menu.open || g.typing() || g.busy() {
		return false
	}
	// A menu opened from Dungeon Clear (#338) closes with its key too.
	return g.rpg.open != rpgNone || !g.sparUI.open() && !g.dungeonModal()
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
	if p == rpgMap && g.at.realm != proto.Land {
		if !g.inMenu() {
			g.say("There is no map of this place")
		}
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
	g.rpg = rpgView{open: p, stripKeeper: g.rpg.stripKeeper, stripWeapon: g.rpg.stripWeapon}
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
	microWeapons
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
	microLabel = 18 // the name under a button
	microPad   = 6  // the bar's panel round the buttons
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
	x += microPad
	if w-hudMargin-x-microPad >= microRowWide {
		for i := range boxes {
			boxes[i] = ui.Rect{X: x + float32(i)*(microSide+microGap), Y: top + microPad, W: microSide, H: microSide}
		}
		return boxes
	}
	// Two rows, three and two, with no names under them (a narrow window).
	y := top + ui.SlotSize - (2*microSide + microGap)
	for i := range boxes {
		boxes[i] = ui.Rect{X: x + float32(i%3)*(microSide+microGap), Y: y + float32(i/3)*(microSide+microGap), W: microSide, H: microSide}
	}
	return boxes
}

// microRowWide is the width of the buttons in a row.
const microRowWide = float32(microButtons*microSide + (microButtons-1)*microGap)

// microNamed says the bar is one row, with each button's name under it.
func microNamed(boxes []ui.Rect) bool {
	return len(boxes) > 1 && boxes[0].Y == boxes[len(boxes)-1].Y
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
	case microWeapons:
		g.openRPG(rpgWeapons)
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
	keeper, weapon := g.rpg.stripKeeper, g.rpg.stripWeapon // as drawn last
	switch {
	case keeper.Has(x, y):
		g.openRPG(rpgCharacter)
		return true
	case g.rpg.stripCharm.W > 0 && g.rpg.stripCharm.Has(x, y):
		g.useCharm() // #466
		return true
	case weapon.Has(x, y):
		g.openRPG(rpgTalents)
		return true
	}
	return false
}

// drawMicroBar draws the bar's buttons on a dark panel: each its
// picture, its key in a cap at its foot, and its name under it (in a
// narrow window, in a tooltip only); a gold edge while its menu is open.
// A soft gold dot at the top left marks Talents & Abilities while a Twist
// or mastery waits, and Inventory after gear was found.
func (s *scene) drawMicroBar(g *game) {
	k := s.hud
	boxes := g.microBoxesNow(k.W(), k.H())
	named := microNamed(boxes)
	due := [microButtons]bool{
		microInventory: g.gearNew,
		microTalents:   talentsDue(g.progress.Character, progress.Built()),
	}
	open := [microButtons]bool{
		microCharacter: g.rpg.open == rpgCharacter,
		microWeapons:   g.rpg.open == rpgWeapons,
		microInventory: g.rpg.open == rpgInventory,
		microTalents:   g.rpg.open == rpgTalents,
		microGuide:     g.at.menu,
	}
	names := [microButtons]string{"Character", "Weapons", "Inventory", "Talents", "Guide"}
	keys := [microButtons]string{"P", "U", "I", "K", "Tab"}
	// The panel round them.
	first, last := boxes[0], boxes[len(boxes)-1]
	bottom := last.Y + last.H + 8
	if named {
		bottom += microLabel
	}
	right := last.X + last.W
	if !named {
		right = boxes[2].X + boxes[2].W
	}
	k.Box(ui.Rect{X: first.X - microPad, Y: first.Y - microPad, W: right - first.X + 2*microPad, H: bottom - first.Y + microPad}, fadedBy(ui.Panel, 0.9), fadedBy(ui.Border, 0.8), 1)
	mx, my, _ := k.Pointer()
	for i, r := range boxes {
		over := r.Has(mx, my) && !g.inMenu()
		body, edge, width := ui.PanelRaised, ui.Border, float32(ui.BorderWidth)
		if over {
			body, edge = ui.PanelActive, ui.Gold
		}
		if open[i] {
			body, edge, width = ui.PanelActive, ui.Gold, ui.SelectWidth
		}
		k.Box(r, body, edge, width)
		drawMicroIcon(k, microButton(i), ui.Rect{X: r.X + 10, Y: r.Y + 6, W: r.W - 20, H: r.H - 20}, ui.Cream)
		// The key in a small cap on the foot of the button.
		kw := k.Measure(keys[i], ui.Small, ui.Strong) + 8
		cap := ui.Rect{X: r.X + (r.W-kw)/2, Y: r.Y + r.H - float32(ui.Small) + 1, W: kw, H: float32(ui.Small) + 4}
		k.Box(cap, ui.Panel, ui.Border, 1)
		k.LabelIn(cap, keys[i], ui.Small, ui.Strong, ui.Cream)
		if named {
			ink := ui.TextDim
			if open[i] {
				ink = ui.Gold
			}
			k.Label(r.X+(r.W-k.Measure(names[i], ui.Small, ui.Strong))/2, r.Y+r.H+8, names[i], ui.Small, ui.Strong, ink)
		}
		if due[i] {
			drawDueDot(k, r.X+3, r.Y+3, g.settings.ReducedMotion)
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
	case microWeapons:
		k.Icon(r.X, r.Y, r.W, ui.IconSword, c)
	case microTalents:
		drawStar(sc, r.X+r.W/2, r.Y+r.H/2+1, r.W/2, c)
	default:
		k.Icon(r.X, r.Y, r.W, ui.IconBook, c)
	}
}

// --- The HUD strip ---

// The HUD strip's sizes, in design units.
const (
	stripTall = 40
	stripPad  = 8
	stripXPW  = 120 // the Keeper XP's words and bar
)

// stripParts gives the strip's two parts at r: the Keeper Level (its pill
// and XP), and the weapon in hand's pill. Their widths come from the
// words, so k measures.
func stripParts(k *ui.Kit, r ui.Rect, c progress.Character, f progress.Type) (keeper, weapon ui.Rect) {
	kw := k.Measure(fmt.Sprintf("Lv %d Keeper", c.Level), ui.Small, ui.Strong) + 20
	ww := k.Measure(stripWeapon(c, f), ui.Small, ui.Strong) + 20
	keeper = ui.Rect{X: r.X + stripPad, Y: r.Y + (stripTall-24)/2, W: kw + 12 + stripXPW, H: 24}
	weapon = ui.Rect{X: keeper.X + keeper.W + 14, Y: keeper.Y, W: ww, H: 24}
	return keeper, weapon
}

// promptStripWide is the widest the prompt is ("Tab Guide").
const promptStripWide = 160

// stripWeapon is the weapon pill's words: "Bow · Lv 6".
func stripWeapon(c progress.Character, f progress.Type) string {
	return handWords(c, f)
}

// stripAt gives the HUD strip's box: above the player's health in
// fighting mode, above the build bar's left end in build mode. Its width
// comes from its words.
func (g *game) stripAt(k *ui.Kit, w, h float32) ui.Rect {
	c := g.progress.Character
	var x, y float32
	if g.mode == fighting {
		first := ui.FightRow(max(1, g.fightSlots()), w, h)[0]
		heart := planHealth(first).heart
		x, y = max(hudMargin, heart.X-4), heart.Y-10-stripTall
	} else {
		p := ui.BarPanel(barCells, w, h)
		x, y = p.X, p.Y-8-stripTall
	}
	keeper, weapon := stripParts(k, ui.Rect{X: x, Y: y}, c, g.inHand())
	r := ui.Rect{X: x, Y: y, W: weapon.X + weapon.W + stripPad - keeper.X + stripPad, H: stripTall}
	// In build mode it sits clear of the prompt in the middle, above it
	// when they would meet (promptStripWide is room for the prompt's words).
	if g.mode != fighting {
		pr := ui.PromptAbove(fightBandTop(h), promptStripWide, w)
		if r.X+r.W > pr.X && r.Y < pr.Y+pr.H {
			r.Y = pr.Y - 8 - stripTall
		}
	}
	return r
}

// drawStrip draws the HUD strip: a gold "Lv 4 Keeper" pill, "120 / 400
// XP" over a thin gold bar, and the weapon in hand's pill, "Bow · Lv 6".
// Cream words and gold only.
func (s *scene) drawStrip(g *game) {
	k := s.hud
	t := progress.Built()
	c := g.progress.Character
	f := g.inHand()
	r := g.stripAt(k, k.W(), k.H())
	keeper, weapon := stripParts(k, r, c, f)
	s.charmPill(g, r)                                     // #466
	g.rpg.stripKeeper, g.rpg.stripWeapon = keeper, weapon // for hudClick
	k.Box(r, fadedBy(ui.Panel, 0.85), fadedBy(ui.Border, 0.8), 1)
	mx, my, _ := k.Pointer()
	for _, part := range []ui.Rect{keeper, weapon} {
		if part.Has(mx, my) && !g.inMenu() {
			k.Box(ui.Rect{X: part.X - 3, Y: part.Y - 3, W: part.W + 6, H: part.H + 6}, ui.PanelActive, ui.Gold, 1)
		}
	}
	kw := pill(k, keeper.X, keeper.Y, fmt.Sprintf("Lv %d Keeper", c.Level), true)
	share, words := levelShare(c.Level, c.XP, t.KeeperXP)
	xx := keeper.X + kw + 12
	k.Label(xx, keeper.Y-1, words, ui.Small, ui.Plain, ui.Cream)
	// The bar fills toward the XP, so a gain is seen, and shines when it
	// fills a level (#367 part 4, stripFill).
	if f := g.levels.fill; f.set {
		share = f.share
	}
	bar := ui.Rect{X: xx, Y: keeper.Y + 16, W: stripXPW, H: 6}
	k.Bar(bar, share, ui.Gold)
	if f := g.levels.fill.flash; f > 0 {
		shine := float32(f / stripFlashTime)
		k.Box(bar.Inset(-2), fadedBy(ui.Cream, 0.5*shine), fadedBy(ui.Cream, shine), 1)
	}
	pill(k, weapon.X, weapon.Y, stripWeapon(c, f), false)
	if !g.inMenu() {
		k.Tooltip(keeper, fmt.Sprintf("Keeper Level %d", c.Level), "Click for your Character (P).")
		k.Tooltip(weapon, handWords(c, f), "Click for Talents & Abilities (K).")
	}
}

// --- The menus ---

// drawRPG draws the menu open.
func (s *scene) drawRPG(g *game) {
	switch g.rpg.open {
	case rpgCharacter:
		s.drawCharacter(g)
	case rpgWeapons:
		s.drawWeapons(g)
	case rpgInventory:
		s.drawInventory(g)
	case rpgTalents:
		s.drawTalents(g)
	case rpgMap:
		s.drawWorldMap(g)
	}
}

// keeperStats gives the keeper's stats from their levels and the gear
// worn, with the weapon in hand, as Character shows them: the ones the
// game has.
func keeperStats(t *gear.Tuning, pt *progress.Tuning, kit gear.Kit, c progress.Character, hand progress.Type) [][2]string {
	// Levels (#367) add health and damage too: the server's own sum
	// (gear.Tuning.Might, which Server.fit uses).
	m := t.Might(kit, c, hand, pt)
	return [][2]string{
		{"Health", fmt.Sprint(m.Health)},
		{"Damage", fmt.Sprintf("+%d%%", percent(m.Harm-1))},
		{"Armour", fmt.Sprintf("%.0f", m.Armour)},
		{"Essence find", fmt.Sprintf("+%.0f%%", m.Essence)},
	}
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

// weaponsCueText is the first-play cue (#337). It waits for the first weapon.
const weaponsCueText = "Your weapon is ready! Press U to see all of your weapons."

// weaponsCueTime is how long the cue shows, in seconds.
const weaponsCueTime = 8.0

// weaponsCue says the first-play cue once on this computer, in play, and
// keeps that it was said, as the Sparring card is kept (seenCard).
func (g *game) weaponsCue() {
	if g.settings.SeenWeaponsCue || g.unarmed() {
		return
	}
	g.settings.SeenWeaponsCue = true
	g.said, g.saidFor = weaponsCueText, weaponsCueTime
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}
