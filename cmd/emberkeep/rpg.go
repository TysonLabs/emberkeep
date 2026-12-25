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
// again, and changes straight to another of them. A small bar of buttons at the
// bottom right opens them by click, with the Game Guide (Tab), and beside
// the health stand the Keeper Level and the weapon in hand. See
// "Character, Weapons, Inventory and Talents & Abilities" in docs/ui.md.

// rpgPane is one of the three menus, or none.
type rpgPane int

const (
	rpgNone rpgPane = iota
	rpgCharacter
	rpgWeapons
	rpgInventory
	rpgTalents
	rpgMap      // the map of the whole land (worldmap.go)
	rpgPlaytest // the playtest panel, in a playtest world only (playpanel.go)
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
	rpgPlaytest:  {"Playtest", "F4"},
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
	world    mapPane     // what the Map looks at (worldmap.go)
	weapons  weaponsView // the type Weapons shows
	skills   skillsView  // the weapon Talents & Abilities shows
	// stripKeeper and stripWeapon are the level's pill and the weapon's as
	// last drawn: what a click finds.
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

// lookPressed says whether L changes the look: not while a scene's name is typed.
func (g *game) lookPressed(pressed bool) bool {
	return pressed && !(g.rpg.open == rpgPlaytest && g.panel.name.Typing())
}

// typing says a name is being typed in the Guide, or the block painter
// has the keys: the game's letter keys do nothing then.
func (g *game) typing() bool {
	return g.at.menu && (g.shop.name.Typing() || g.guide.painting != nil) || g.rpg.open == rpgPlaytest && g.panel.name.Typing()
}

// rpgKeysWork says whether the menus' keys work now: not while a name is
// typed, with the game menu (Esc) open, on a Sparring screen (its end
// screens too), on a dungeon's screens (Dungeon Clear too), at an armour
// stand's, or between two worlds.
func (g *game) rpgKeysWork() bool {
	if g.menu.open || g.typing() || g.busy() || g.stands.pane.open {
		return false
	}
	// A menu opened from Dungeon Clear (#338) closes with its key too.
	return g.rpg.open != rpgNone || !g.sparUI.open() && !g.dungeonModal()
}

// pressRPGKey is pressRPG from the keyboard. A mouse press that began
// before the key must not press a button of the pane that the key opened
// when the player lets go.
func (g *game) pressRPGKey(p rpgPane, mouseActive bool) {
	before := g.rpg.open
	g.pressRPG(p)
	if mouseActive && before != g.rpg.open && g.lootPane.view != nil {
		g.hudPress = true
	}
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
		g.say("There is no map of this place")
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
	g.lootPane = lootPane{}
	switch p { // the keeper's ten slots (#604)
	case rpgCharacter:
		g.lootPane = newLootPane(g.kitLoot, lootWear)
	case rpgInventory:
		g.lootPane = newLootPane(g.kitLoot, lootPack)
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
	if g.rpg.open == rpgMap {
		g.mapGoes()
	}
	g.rpg.open, g.lootPane = rpgNone, lootPane{}
	g.settle()
}

// followPane follows the pane of the ten slots to its other pages: the menu open
// is the one the page belongs to.
func (g *game) followPane() {
	if g.rpg.open = g.lootPane.tab.menu(); g.rpg.open == rpgInventory {
		g.gearNew = false
	}
}

// --- The micro menu bar ---

// microButton is a button of the bar at the bottom right.
type microButton int

const (
	microCharacter microButton = iota
	microWeapons
	microInventory
	microTalents
	microGuide
	microButtons
)

// microSide is a button's side, microGap the room between two, and microPad
// the bar's panel round them.
const (
	microSide = ui.MinTarget
	microGap  = 2
	microPad  = 4
)

// microPanel gives the bar's panel for a mode on a screen of w by h design
// units: at the bottom right, clear of the action bar. The buttons are in a
// row, or where the build bar leaves less room, three over two.
func microPanel(m mode, w, h float32) (r ui.Rect, across int) {
	size := func(n int) float32 { return float32(n*(microSide+microGap)-microGap) + 2*microPad }
	across = int(microButtons)
	if m != fighting {
		if p := ui.BarPanel(barCells, w, h); w-hudMargin-size(across) < p.X+p.W+2*ui.Grid {
			across = 3
		}
	}
	rows := (int(microButtons) + across - 1) / across
	r = ui.Rect{W: size(across), H: size(rows)}
	r.X, r.Y = w-hudMargin-r.W, h-hudMargin-r.H
	return r, across
}

// microBoxes gives the boxes of the bar's buttons.
func microBoxes(m mode, w, h float32) []ui.Rect {
	p, across := microPanel(m, w, h)
	boxes := make([]ui.Rect, microButtons)
	for i := range boxes {
		boxes[i] = ui.Rect{X: p.X + microPad + float32(i%across)*(microSide+microGap), Y: p.Y + microPad + float32(i/across)*(microSide+microGap), W: microSide, H: microSide}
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
// bar at the bottom right, or on the Keeper Level by the health (which
// opens Character) or the weapon (Talents & Abilities). It gives whether the
// click was used: then it places, breaks, swings and aims nothing.
func (g *game) hudClick(x, y, w, h float32) bool {
	if !g.rpgKeysWork() || g.inMenu() {
		return false
	}
	if b := microAt(microBoxes(g.mode, w, h), x, y); b >= 0 {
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

// drawMicroBar draws the bar's buttons on one dark panel: each its picture
// over its key, with its name in a tooltip; a gold edge while its menu is
// open. A soft gold dot marks Talents & Abilities while a Twist or mastery
// waits, and Inventory after gear was found.
func (s *scene) drawMicroBar(g *game) {
	k := s.hud
	panel, _ := microPanel(g.mode, k.W(), k.H())
	boxes := microBoxes(g.mode, k.W(), k.H())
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
	k.Box(panel, ui.Panel, ui.Border, ui.BorderWidth)
	mx, my, _ := k.Pointer()
	for i, r := range boxes {
		ink := ui.TextDim
		if r.Has(mx, my) && !g.inMenu() {
			k.Box(r, ui.SlotHover, ui.SlotHover, 0)
			ink = ui.Text
		}
		if open[i] {
			k.Box(r, ui.PanelActive, ui.Gold, ui.SelectWidth)
			ink = ui.Text
		}
		const icon = 20
		drawMicroIcon(k, microButton(i), ui.Rect{X: r.X + (r.W-icon)/2, Y: r.Y + 5, W: icon, H: icon}, ui.Cream)
		k.Label(r.X+(r.W-k.Measure(keys[i], ui.Small, ui.Strong))/2, r.Y+27, keys[i], ui.Small, ui.Strong, ink)
		if due[i] {
			drawDueDot(k, r.X+r.W-9, r.Y+9, g.settings.ReducedMotion)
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

// --- The level and the weapon in hand ---

// stripWeapon is the weapon pill's words: "Bow · Lv 6".
func stripWeapon(c progress.Character, f progress.Type) string {
	return handWords(c, f)
}

// drawStrip draws what stands with the health at the bottom left: the
// "Lv 4" pill, the thin gold line of the Keeper XP, and quiet over them the
// weapon in hand, "Bow · Lv 6", and the charm.
func (s *scene) drawStrip(g *game) {
	k := s.hud
	t := progress.Built()
	c := g.progress.Character
	f := g.inHand()
	p := g.vitalsAt(k.W(), k.H())
	s.charmPill(g, p) // #466
	words := fitIn(k, stripWeapon(c, f), ui.Small, ui.Strong, p.room-16)
	p.weapon.W = k.Measure(words, ui.Small, ui.Strong) + 16
	// For hudClick. The level's target is larger than its pill.
	level := ui.Rect{X: p.level.X - 4, Y: p.level.Y - (ui.MinTarget-p.level.H)/2, W: p.level.W + 8, H: ui.MinTarget}
	g.rpg.stripKeeper, g.rpg.stripWeapon = level, p.weapon

	mx, my, _ := k.Pointer()
	edge := func(r ui.Rect) color.RGBA {
		if r.Has(mx, my) && !g.inMenu() {
			return ui.Gold
		}
		return ui.Border
	}
	k.Box(p.level, ui.Panel, edge(level), ui.BorderWidth)
	k.LabelIn(p.level, fmt.Sprintf("Lv %d", c.Level), ui.Small, ui.Strong, ui.Text)
	k.Box(p.weapon, fadedBy(ui.Panel, 0.7), edge(p.weapon), ui.BorderWidth)
	k.LabelIn(p.weapon, words, ui.Small, ui.Strong, ui.TextDim)

	share, xp := levelShare(c.Level, c.XP, t.KeeperXP)
	// The line fills toward the XP, so a gain is seen, and shines when it
	// fills a level (#367 part 4, stripFill).
	if f := g.levels.fill; f.set {
		share = f.share
	}
	k.Box(p.xp.Inset(-1), fadedBy(ui.Ground, 0.5), ui.Ground, 0)
	k.Box(p.xp, ui.Border, ui.Border, 0)
	k.Box(ui.Rect{X: p.xp.X, Y: p.xp.Y, W: p.xp.W * max(0, min(share, 1)), H: p.xp.H}, ui.Gold, ui.Gold, 0)
	if f := g.levels.fill.flash; f > 0 {
		shine := fadedBy(ui.Cream, float32(f/stripFlashTime))
		k.Box(p.xp.Inset(-2), shine, shine, 0)
	}
	if !g.inMenu() {
		k.Tooltip(level, fmt.Sprintf("Keeper Level %d", c.Level), xp+". Click for your Character (P).")
		k.Tooltip(p.weapon, handWords(c, f), "Click for Talents & Abilities (K).")
	}
}

// --- The menus ---

// drawRPG draws the menu open.
func (s *scene) drawRPG(g *game) {
	switch g.rpg.open {
	case rpgCharacter, rpgInventory:
		s.drawLootPane(g)
	case rpgWeapons:
		s.drawWeapons(g)
	case rpgTalents:
		s.drawTalents(g)
	case rpgMap:
		s.drawWorldMap(g)
	case rpgPlaytest:
		s.drawPlaytest(g)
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
		{"Defense", fmt.Sprintf("%.0f", m.Armour)},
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
