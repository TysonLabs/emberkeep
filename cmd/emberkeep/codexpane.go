package main

import (
	"fmt"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
)

// The Codex pane of the game menu: the categories at the left, the
// entries of one as tiles at the right, a page for one entry, and search.
// The design is issue #89; see "Codex" in docs/ui.md.

// Which pane of the game menu shows.
const (
	paneHub = iota
	paneCodex
	paneAchievements
	paneChallenges
	paneSettings
)

// Where the keys are in the Codex.
const (
	onList    = iota // the categories
	onTiles          // the entries of a category
	onSearch         // the search box: what is typed goes there
	onResults        // what search found
	onPage           // an entry's page: Left and Right turn pages
	onLinks          // an entry's "See also" links
)

// codexView is the state of the Codex pane.
type codexView struct {
	book  *codex.Book  // the Codex of the land they are in (codexOf); nil is the whole of it
	cat   int          // the category shown, in the book's order
	on    int          // where the keys are
	tile  int          // the tile the keys are on
	hit   int          // the search result the keys are on
	link  int          // the link the keys are on, among those that can be used
	text  string       // what is in the search box
	entry *codex.Entry // the page open, or nil
	cols  int          // tiles in a row, as last drawn
}

// shown gives the Codex the pane shows.
func (v *codexView) shown() *codex.Book {
	if v.book == nil {
		return codexBook
	}
	return v.book
}

// openCodex shows the Codex, on the first category.
func (g *game) openCodex() {
	g.menu.pane = paneCodex
	g.menu.codex = codexView{book: codexOf(g.land), on: onList, cols: 4}
}

// codexBack goes back one level: an entry to where it was opened from,
// search text is cleared, and the Codex goes back to the hub.
func (g *game) codexBack() {
	v := &g.menu.codex
	switch {
	case v.entry != nil:
		v.tile, v.entry, v.on = v.entry.Index(), nil, onTiles
		if v.text != "" {
			v.on = onResults
		}
	case v.text != "":
		v.text, v.hit, v.on = "", 0, onList
	default:
		g.paneBack()
	}
}

// openFromGuide opens a pane of the game menu from the Game Guide (#337):
// the Codex, Achievements or Challenges. The Guide closes; going back from
// the pane opens it again at the page it was on (paneBack).
func (g *game) openFromGuide(pane int) {
	entry := g.guide.entry
	g.closeMenu()
	g.guide.entry = entry
	g.menu = gameMenu{open: true, pane: pane, guest: true, age: menuFade, unsaved: g.menu.unsaved}
	if pane == paneCodex {
		g.openCodex()
	}
	g.fight.PutAway()
}

// paneBack goes back from a pane: to the Guide when the Guide opened it,
// else to the hub.
func (g *game) paneBack() {
	if !g.menu.guest {
		g.menu.pane = paneHub
		return
	}
	// Clear the pane as well as closing it. drawCodex uses that change to
	// stop drawing immediately when its Back button returns to the Guide.
	g.menu.open, g.menu.closing, g.menu.guest, g.menu.pane = false, false, false, paneHub
	g.at.menu = true // the Guide, at the page it was on
	g.fight.PutAway()
}

// backWords are the words of a pane's Esc hint: where Esc goes.
func (g *game) backWords() string {
	if g.menu.guest {
		return "Back to Guide"
	}
	return "Back to Menu"
}

// links gives an entry's links that can be followed: those to entries the
// player has found.
func links(e *codex.Entry, f codex.Found) []*codex.Entry {
	var out []*codex.Entry
	for _, id := range e.SeeAlso {
		if to := codexBook.Entry(id); to != nil && f[id] {
			out = append(out, to)
		}
	}
	return out
}

// open opens an entry's page.
func (v *codexView) open(e *codex.Entry) {
	for i, c := range v.shown().Categories {
		if c == e.Category {
			v.cat = i
		}
	}
	v.entry, v.tile, v.link, v.on = e, e.Index(), 0, onPage
}

// press moves the Codex by the keys.
func (v *codexView) press(k menuKeys, f codex.Found) {
	cats := v.shown().Categories
	if len(cats) == 0 {
		return
	}
	v.cat = min(max(v.cat, 0), len(cats)-1)
	entries := cats[v.cat].Entries
	if v.cols < 1 {
		v.cols = 1
	}
	if e := v.entry; e != nil {
		near := links(e, f)
		i := e.Index()
		switch {
		case k.left && i > 0:
			v.open(e.Category.Entries[i-1])
		case k.right && i+1 < len(e.Category.Entries):
			v.open(e.Category.Entries[i+1])
		case (k.next || k.back) && len(near) > 0:
			switch {
			case v.on != onLinks:
				v.on, v.link = onLinks, 0
			case k.next:
				v.link = (v.link + 1) % len(near)
			default:
				v.link = (v.link + len(near) - 1) % len(near)
			}
		case k.choose && v.on == onLinks && v.link < len(near):
			v.open(near[v.link])
		}
		return
	}
	switch v.on {
	case onList:
		switch {
		case k.up && v.cat > 0:
			v.cat, v.tile = v.cat-1, 0
		case k.down && v.cat+1 < len(cats):
			v.cat, v.tile = v.cat+1, 0
		case k.right || k.choose:
			// Choosing a category leaves search: otherwise the results stay
			// drawn while the keys move through invisible category tiles.
			v.text, v.on, v.tile = "", onTiles, 0
		case k.next:
			v.on = onSearch
		}
	case onTiles:
		v.tile = min(max(v.tile, 0), len(entries)-1)
		switch {
		case k.left && v.tile%v.cols == 0, k.back:
			v.on = onList
		case k.left:
			v.tile--
		case k.right && v.tile+1 < len(entries):
			v.tile++
		case k.up && v.tile-v.cols >= 0:
			v.tile -= v.cols
		case k.down && v.tile+v.cols < len(entries):
			v.tile += v.cols
		case k.choose:
			v.open(entries[v.tile])
		case k.next:
			v.on = onSearch
		}
	case onSearch:
		switch {
		case (k.down || k.choose) && len(v.shown().Search(f, v.text)) > 0:
			v.on, v.hit = onResults, 0
		case k.next, k.back:
			v.on = onList
		}
	case onResults:
		found := v.shown().Search(f, v.text)
		v.hit = min(max(v.hit, 0), len(found)-1)
		switch {
		case len(found) == 0, k.up && v.hit == 0, k.next, k.back:
			v.on = onSearch
		case k.up:
			v.hit--
		case k.down && v.hit+1 < len(found):
			v.hit++
		case k.choose:
			v.open(found[v.hit])
		}
	}
}

// howToFind says in plain words what finds an entry.
func howToFind(e *codex.Entry) string {
	switch e.Unlock.Type {
	case codex.HoldWeapon:
		return "Hold or use this weapon to add it to your Codex."
	case codex.EnterPlace:
		return "Go there to add it to your Codex."
	case codex.HitEnemy:
		return "Land a blow on it to add it to your Codex."
	case codex.PlaceBlock:
		return "Place a block of it to add it to your Codex."
	case codex.QuestOpens:
		return "A quest adds it to your Codex."
	case codex.SeeSeason:
		return "Live through this season to add it to your Codex."
	}
	return "Keep playing to add it to your Codex."
}

// pageOf says which page of its category an entry is: "1 of 16".
func pageOf(e *codex.Entry) string {
	return fmt.Sprintf("%d of %d", e.Index()+1, len(e.Category.Entries))
}

// showMenu opens what the -menu flag names, for a picture.
func showMenu(g *game, what string) {
	// -workshop -demo opens the Guide automatically. An explicit -menu
	// still replaces that default picture, including with a fresh Guide.
	if g.at.menu {
		g.closeMenu()
	}
	if what == "guide" {
		g.toggleGuide() // the Game Guide, at the entry for where the player is
		return
	}
	if tab, ok := hearthPictures[what]; ok {
		showHearth(g, tab, what)
		return
	}
	if what == "loot" {
		// The toasts of a chest's piece, a boss's essence and sap, a
		// fragment, and the banner of an Epic piece.
		f := gear.Found{Essence: 5, Fragments: 1, Materials: map[string]int{"root_fibre": 2},
			Pieces: []gear.Piece{
				{ID: 20, Slot: loot.Helm, Rarity: loot.Uncommon, Line: gear.Ranged, Numbers: loot.Numbers{Defense: 5, Health: 3}},
				{ID: 21, Slot: loot.MainHand, Rarity: loot.Epic, Line: gear.Ranged, Numbers: loot.Numbers{Attack: 27}},
			}}
		g.gear.toasts, g.gear.big = toastsFor(gear.Built(), f)
		g.gear.bigAge = 1 // faded in
		return
	}
	if what == "myblockspage" || what == "painter" {
		// The Guide at My Blocks, with demoMyBlocks's blocks; the painter
		// open on the third, its bricks, with the line tool held.
		g.toggleGuide()
		g.guide.entry, g.myPage.chosen = guideMyBlocks, 2
		if what == "painter" {
			g.openPainter(2)
			g.guide.painting.tool = brushLine
		}
		return
	}
	if demoPings(g, what) {
		return // #609
	}
	if what == "party" || what == "party-family" || what == "party-invited" || what == "party-lesson" {
		// "Your Party" for the Glasshouse (#326): three keepers and a
		// friend invited; with two melee weapons, the start refused; or a
		// friend's invitation to join.
		demoParty(g, what)
		g.toggleGuide()
		g.guide.entry, g.guide.party = guideDungeons, "glasshouse"
		g.guide.board, g.guide.hearth.open = false, false // from beside the hearth too
		return
	}
	if what == "dungeons" || what == "dungeons-open" {
		// The Guide's Dungeons page (#324): nothing cleared, or each
		// dungeon cleared once and the Elemental's Garden open.
		if what == "dungeons-open" {
			for _, d := range dungeonTier().Dungeons {
				g.deeds, _ = g.deeds.Clear(d.ID)
			}
		}
		g.toggleGuide()
		g.guide.entry = guideDungeons
		return
	}
	if what == "ideas" || what == "blueprints" {
		g.toggleGuide()
		g.guide.entry = guideIdeas
		if what == "blueprints" {
			g.guide.entry = guideBlueprints
		}
		return
	}
	if showQuests(g, what) {
		return
	}
	if showLootPane(g, what) {
		return // #604
	}
	if showKeepLoot(g, what) {
		return // #451
	}
	if what == "hearthlit" {
		// No menu: the keeper's hearth with the Spring Ember in it (#325),
		// seen from beside it.
		g.deeds.Hearth = 1
		lookAtHearth(g)
		return
	}
	if what == "toolbar" {
		return // no menu: with -workshop -demo, the workshop's toolbar and bar
	}
	if showFine(g, what) {
		return // #459 part 5
	}
	if showMark(g, what) {
		return // #622
	}
	if what == "library" || what == "librarymine" {
		// The Build Library over a mixed bar, at Blueprints with one
		// clicked and waiting for a slot, or at My Blocks.
		showMenu(g, "myblocks")
		g.toggleLibrary()
		g.library.tab = libPlans
		if what == "librarymine" {
			g.library.tab = libMine
		} else {
			g.library.held, g.library.holding = proto.BarSlot{Kind: proto.BarBlueprint, Index: 1}, true
		}
		return
	}
	if what == "offer" {
		// Put on bar offered over the bar after a save from the toolbar.
		g.offerAfterSave(1, "Tower and wall")
		return
	}
	if what == "myblocks" {
		// A bar of two blocks, the four own blocks of demoMyBlocks and the
		// two blueprints of demoBlueprints, side by side (#311).
		bar := proto.DefaultBar()
		for i := range 4 {
			bar[2+i] = proto.BarSlot{Kind: proto.BarMyBlock, Index: i}
		}
		bar[6], bar[7] = proto.BarSlot{Kind: proto.BarBlueprint, Index: 0}, proto.BarSlot{Kind: proto.BarBlueprint, Index: 1}
		g.setBar(bar)
		g.pickBar(3)
		return
	}
	if what == "ghost" {
		// Placing the demo's tower and wall where the aim is: its ghost,
		// from a blueprint slot of the bar.
		bar := proto.DefaultBar()
		bar[2] = proto.BarSlot{Kind: proto.BarBlueprint, Index: 1}
		g.setBar(bar)
		g.pickBar(2)
		g.target = g.look(0, 0) // a picture's pointer is free: aim at the middle
		return
	}
	if what == "box" {
		// The demo's wall and the foot of its tower chosen, and the top of
		// the tower hidden (blueprints.go's demoBlueprints).
		m, f := workshop.Min, workshop.Floor
		g.sel = selection{corners: [2][3]int{{m + 12, f, m + 12}, {m + 21, f + 1, m + 13}}, set: 2}
		g.slice = 4
		return
	}
	if what == "keeprise" { // with -home-stage: the stage as it comes (#549)
		g.keepRose = true
		g.tellKeepRose()
		for i := range g.wardBanners {
			g.wardBanners[i].at -= 0.6 // it has faded in
		}
		return
	}
	if demoBubble(g, what) {
		return // #609
	}
	if what == "levelup" {
		showLevelUp(g)
		return
	}
	if showPanel(g, what) {
		return // #624
	}
	if showTwist(g, what) || showHints(g, what) {
		return // #477, #483
	}
	if id, ok := strings.CutPrefix(what, "charm-"); ok {
		demoCharm(g, id) // no menu: a keepsake at work (#466)
		return
	}
	if what == "waypoint" {
		demoWaypoint(g) // no menu: the trail to it (#633)
		return
	}
	if what == "rack" {
		demoRack(g) // a new keeper's first weapon (#609)
		return
	}
	if what == "waystone" {
		demoWaystone(g) // no menu: fast travel's swirl (#633)
		return
	}
	if what == "heroic" {
		demoHeroic(g) // no menu: the banners on (#635)
		return
	}
	if what == "perk-warm_spark" {
		demoSpark(g) // no menu: the perk at work (#604)
		return
	}
	if demoEcho(g, what) {
		return // #486
	}
	if pane, ok := rpgPictures[what]; ok {
		// Character, Weapons, Inventory or Talents & Abilities (#337) with
		// the sample keeper and kit.
		g.progress.Character = sampleKeeper()
		g.wield(g.progress.Character.Hand)
		g.gear.last = proto.Gear{Kit: sampleKit()}
		g.openRPG(pane)
		demoWeapons(g, what)
		demoKeeperPage(g, what)
		if pane == rpgMap {
			demoMap(g, what)
		}
		if what == "inventory-keepsakes" {
			demoKeepsakes(g)
		}
		return
	}
	if what == "stats" {
		g.stats = stats{walked: 140, placed: 37, hits: 50, visits: 1, backs: 1, played: 754}
		g.toggleGuide()
		g.closeHearth()
		g.guide.entry = guideStats
		return
	}
	if e, ok := guidePaneEntry(what); ok {
		// The Codex, Achievements or Challenges, opened from the Guide.
		if what == "achievements" {
			g.stats = stats{walked: 140, placed: 37, hits: 50, visits: 1, backs: 1} // a picture with both kinds of card
		}
		if what == "challenges-done" {
			g.deeds, _ = g.deeds.Finish(dungeon.Glass)
		}
		g.toggleGuide()
		g.guide.entry = e
		g.openFromGuide(guidePanes[e].pane)
		v := &g.menu.codex
		switch what {
		case "codex":
			v.on = onTiles
		case "entry":
			if e := codexBook.Entry("sword_and_shield"); e != nil {
				v.open(e)
			}
		case "entry-fire_staff", "entry-ember_censer":
			if e := codexBook.Entry(strings.TrimPrefix(what, "entry-")); e != nil {
				g.meet(e.Unlock.Type, e.Unlock.Target)
				v.open(e)
			}
		case "locked":
			if e := codexBook.Entry("place_training_grounds"); e != nil {
				// This picture promises the locked treatment even when another
				// demo flag (notably -grounds) has already found this entry.
				delete(g.found, e.ID)
				v.open(e)
			}
		case "search":
			v.text, v.on = "sword", onSearch
		}
		return
	}
	g.escape()
	g.menu.age = menuFade // the picture shows the menu whole, not fading in
	switch what {
	case "settings":
		g.choose(rowSettings)
	case "sound":
		g.choose(rowSettings)
		g.menu.set.turnTo(pageSound)
	case "reading":
		g.choose(rowSettings)
		g.menu.set.turnTo(pageReading)
	case "pip":
		g.choose(rowSettings)
		g.menu.set.turnTo(pagePip)
	case "playtest":
		g.choose(rowSettings)
		g.menu.set.turnTo(pagePlaytest)
	case "ask":
		g.choose(rowExit)
	case "leave-dungeon":
		g.choose(rowLeaveDungeon) // with -dungeon: "Leave the dungeon?"
	}
}

// rpgPictures are the -menu names of the three menus (#337).
var rpgPictures = map[string]rpgPane{
	"character":      rpgCharacter,
	"weapons":        rpgWeapons,
	"weapons-bare":   rpgWeapons,
	"weapons-locked": rpgWeapons,
	"inventory":      rpgInventory,
	"keeper-stats":   rpgCharacter,
	"salvage":        rpgCharacter,

	"inventory-keepsakes": rpgInventory,
	"talents":             rpgTalents,
	"map":                 rpgMap,
	"map-world":           rpgMap,
	"map-local":           rpgMap,
	"map-tip":             rpgMap,
	"map-card":            rpgMap,
	"map-waypoint":        rpgMap,
	"map-spot":            rpgMap,
	"map-waystone":        rpgMap,
	"map-friends":         rpgMap,
	"map-friend":          rpgMap,
	"map-zones":           rpgMap,
	"map-no-quests":       rpgMap,
	"map-no-family":       rpgMap,
	"map-no-secrets":      rpgMap,
	"map-no-danger":       rpgMap,
}

// guidePaneEntry gives the Guide's page whose pane a -menu name shows.
func guidePaneEntry(what string) (guideEntry, bool) {
	switch what {
	case "codex", "entry", "entry-fire_staff", "entry-ember_censer", "locked", "search":
		return guideCodex, true
	case "achievements":
		return guideAchievements, true
	case "challenges", "challenges-done":
		return guideChallenges, true
	}
	return 0, false
}

// hearthPictures are the -menu names of the Hearth's tabs.
var hearthPictures = map[string]hearthTab{
	"hearth":        tabCraft,
	"forge":         tabForge,
	"gild":          tabGild,
	"upgradehearth": tabUpgrade,
	// #325: the Spring Ember in the pack, the question, the Season 1
	// complete screen, and the upgraded tab.
	"emberhearth": tabUpgrade,
	"hearthask":   tabUpgrade,
	"season":      tabUpgrade,
	"hearthdone":  tabUpgrade,
}

// showHearth opens the Hearth at a tab, with sampleKit's gear, for a
// picture: Craft with a common piece chosen to upgrade, Gild on the
// gilded Epic gloves.
func showHearth(g *game, tab hearthTab, what string) {
	g.progress.Character = sampleKeeper()
	g.wield(g.progress.Character.Hand)
	g.gear.last = proto.Gear{Kit: sampleKit()}
	g.toggleGuide()
	g.guide.entry = guideLand
	g.openHearth()
	v := &g.guide.hearth
	v.tab = tab
	for _, p := range g.kit().Pieces {
		switch {
		case tab == tabCraft && p.Slot == loot.Legs && p.Rarity == loot.Common && p.Line != gear.Cloth,
			tab == tabGild && gear.Gildable(p):
			v.sel = p.ID
		}
	}
	if tab == tabCraft {
		v.page = 1 // the common leggings are on the second page
	}
	if what == "gild" {
		g.gear.said = "Gilded! +2"
	}
	switch what {
	case "emberhearth", "hearthask":
		k := g.kit()
		k.Embers = 1
		g.gear.last.Kit = k
		v.ask = what == "hearthask"
	case "season", "hearthdone":
		g.deeds.Hearth = 1
		v.season = what == "season"
		g.gear.said = "Your hearth burns brighter!"
	}
}
