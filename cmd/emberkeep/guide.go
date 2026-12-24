package main

import (
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Game Guide: Tab opens one menu with what there is to do in the game,
// each with how to go there and what to do. It is the way to the other
// worlds (the training grounds, the workshop, and home), and the home of
// what comes later away from the land, such as dungeons. Its ways work
// from anywhere. It is the Content Guide & Statistics (#337): it also
// holds Statistics, the Codex, Achievements and Challenges. Weapons, gear
// and perks are in the Character, Inventory and Talents & Abilities menus
// (rpg.go).

// guideEntry is a row of the Guide.
type guideEntry int

const (
	guideIdeas guideEntry = iota
	guideLand
	guideGrounds
	guideSparring
	guideWorkshop
	guideBlueprints
	guideMyBlocks
	guideCreatures
	guideDungeons
	guideStats // #337: the former Progress pane's facts and stats
	guideCodex
	guideAchievements
	guideChallenges
	guideQuests // #464, shown under the ideas (guideShown)
	guideEntries
)

// guideRows are the Guide's rows: icon and name. My Blocks and the
// Creature Workshop have their own rows before they are made (#296), so
// players see what is coming.
var guideRows = [guideEntries]struct{ icon, name string }{
	guideIdeas:        {"flag", "What should I do?"},
	guideLand:         {"home", "Your land"},
	guideGrounds:      {"target", "Training grounds"},
	guideSparring:     {"sword", "Sparring"},
	guideWorkshop:     {"block", "Your workshop"},
	guideBlueprints:   {"book", "Blueprints"},
	guideMyBlocks:     {"hexagon", "My Blocks"},
	guideCreatures:    {"friends", "Creature Workshop"},
	guideDungeons:     {"door", "Dungeons"},
	guideStats:        {"chart", "Statistics"},
	guideCodex:        {"book", "Codex"},
	guideAchievements: {"trophy", "Achievements"},
	guideChallenges:   {"flag", "Challenges"},
	guideQuests:       {"map", "Quests"},
}

// guideShown are the entries in the order they show: the quests, which came
// late, stand near the top.
var guideShown = func() []guideEntry {
	out := []guideEntry{guideIdeas, guideQuests}
	for e := guideIdeas + 1; e < guideQuests; e++ {
		out = append(out, e)
	}
	return out
}()

// guideText is what each entry says, under its name.
var guideText = [guideEntries]string{
	guideLand: "Your own hexagon of land. Build anything on it: no one else can change it. " +
		"Your hearth burns at its middle. The Guide can take you to other places from anywhere.",
	guideGrounds: "An arena with a target dummy to practise fighting on. " +
		"You arrive in fighting mode: try your skills on the dummy.",
	guideSparring: "In the training grounds, stand in the gold ring to spar: " +
		"a timed run against the dummy, with a score at the end.",
	guideWorkshop: "Your own place to build, flying. Build anything, with brushes down to 1/8 of a block, " +
		"and save it as a blueprint, small things and all. Put it on your build bar from the Build Library (X), and place copies on your land.",
	guideBlueprints: "Your saved builds, up to 100. Choose one to rename it, copy it or delete it. " +
		"To place a copy, put it on your build bar from the Build Library (X), choose its slot and right-click.",
	guideMyBlocks:     "Paint your own blocks, then use Put on bar here or the Build Library (X).",
	guideCreatures:    "Make your own creatures: shape them, paint them and name them. Coming soon.",
	guideIdeas:        "",
	guideDungeons:     "",
	guideStats:        "",
	guideCodex:        "Everything you have found: places, creatures, weapons and more.",
	guideAchievements: "Things you have done, and things still to do.",
	guideChallenges:   "Special goals for each dungeon tier.",
	guideQuests:       "Everyone who needs your help, the story so far, and the Great Hall.",
}

// guidePanes are the panes the Guide's Codex, Achievements and Challenges
// pages open, with their buttons' words.
var guidePanes = map[guideEntry]struct {
	pane  int
	label string
}{
	guideCodex:        {paneCodex, "Open the Codex"},
	guideAchievements: {paneAchievements, "See Achievements"},
	guideChallenges:   {paneChallenges, "See Challenges"},
}

// guideRowGap is the room between two of the Guide's rows.
const guideRowGap = 3

// guideRowH gives the height of the Guide's rows in a panel tall design
// units high: codexRowH when there is room, less so that every row shows
// above the footer at the smallest window.
func guideRowH(tall float32) float32 {
	room := tall - codexHead - 16 - codexEdge - float32(ui.Small) - 8
	return min(codexRowH, room/float32(guideEntries)-guideRowGap)
}

// guideIntro gives the words below an entry's title. In the workshop the
// blueprint panel needs the whole height of the Guide, including at the
// smallest supported window; the entry's general words are for its page
// before travelling there. The same goes for the Blueprints page there.
func guideIntro(e guideEntry, realm int) string {
	if (e == guideWorkshop || e == guideBlueprints) && realm == proto.Workshop {
		return ""
	}
	return guideText[e]
}

// guide is the Guide's state: which entry is shown.
type guide struct {
	entry guideEntry
	// painting is the block painter, open on the My Blocks page
	// (painter.go); nil when closed.
	painting *painter
	// hearth is the Hearth station, open from the "Your land" page
	// (hearth.go, #323).
	hearth hearthView
	// party is the dungeon whose "Your Party" page is open (#326), or "".
	party string
	// board is the Keep's quest board, open in the Guide's frame (#451).
	board bool
	// quests is the quest book, open in the Guide's frame (#464).
	quests bool
}

// pressTab is the Tab key: at a secret or a chest of the Keep it uses it
// and the Guide stays shut (#444, #451); anywhere else it opens or closes the
// Guide. Only the key does this: the Guide button always opens the Guide.
func (g *game) pressTab() {
	if !g.inMenu() && (g.useSecret() || g.pressKeep() || g.useQuest()) {
		return // a secret, a chest of the Keep (#451), or a quest's (#464)
	}
	g.toggleGuide()
}

// toggleGuide opens the Guide, at the entry for where the player is, or
// closes it. It does not open during a Sparring run.
func (g *game) toggleGuide() {
	if g.at.menu {
		g.closeMenu()
		return
	}
	g.closeLibrary()
	if g.busy() || g.at.realm == proto.Grounds && g.spar != nil {
		return
	}
	g.at.menu = true
	g.rpg.open = rpgNone // one menu at a time (#337)
	// The game menu gives play back before its fade has finished. If the
	// Guide opens during that interval, the old menu must not be drawn over
	// the new one.
	g.menu.closing = false
	g.fight.PutAway()
	g.guide.party, g.guide.quests = "", false
	switch {
	case g.at.realm == proto.Dungeon:
		g.guide.entry = guideDungeons
	case g.inRing():
		g.guide.entry = guideSparring
	case g.at.realm == proto.Grounds:
		g.guide.entry = guideGrounds
	case g.at.realm == proto.Workshop:
		g.guide.entry = guideWorkshop
		g.pickBlueprint(g.chosenPlan)
	default:
		g.guide.entry = guideLand
		g.pickBlueprint(g.chosenPlan)
	}
	if a, ok := g.inArch(); ok {
		g.openArch(a)
	}
	g.guide.board = g.atBoard() // at the Keep's quest board, its bounties (#451)
	if g.atHearth() {
		g.meet(codex.EnterPlace, "hearth")
		// Used beside the hearth, Tab opens the Hearth station: Back goes
		// to the Guide's Your land page (#337).
		g.openHearth()
	}
}

// sparFromGuide closes the Guide and opens "Ready to spar?", in the ring.
func (g *game) sparFromGuide() {
	if !g.inRing() {
		return
	}
	g.closeMenu()
	g.sparOpen()
}

// guideNote is the note at the right of an entry's row.
func (g *game) guideNote(e guideEntry) string {
	switch {
	case e == guideCreatures:
		return "Soon"
	case e == guideDungeons && g.at.realm == proto.Dungeon,
		e == guideLand && g.at.realm == proto.Land,
		e == guideGrounds && g.at.realm == proto.Grounds,
		e == guideWorkshop && g.at.realm == proto.Workshop,
		e == guideSparring && g.inRing():
		return "Here"
	}
	return ""
}

// goTo gives the Go button of an entry: its words, the world it goes to,
// and why it cannot be used now ("" when it can). No button: to is -1.
// The page of the world the player is in has Go home.
func (g *game) goTo(e guideEntry) (label string, to int, why string) {
	switch e {
	case guideLand:
		if g.at.realm == proto.Land {
			return "", -1, ""
		}
		if g.at.realm == proto.Dungeon {
			return "Go home", proto.Land, "Not inside a dungeon!"
		}
		return "Go home", proto.Land, ""
	case guideGrounds, guideSparring:
		label, to = "Go to the training grounds", proto.Grounds
	case guideWorkshop:
		label, to = "Go to your workshop", proto.Workshop
	default:
		return "", -1, ""
	}
	if g.at.realm == proto.Dungeon {
		// A dungeon is left from the game menu, with a question (#324).
		return label, to, "Not inside a dungeon!"
	}
	if g.at.realm == to {
		// The page of where the player is has the way back.
		return "Go home", proto.Land, ""
	}
	// From anywhere: the land, or the other of the two (protocol 9).
	return label, to, ""
}

// drawGuide draws the Guide: the entries at the left, the chosen one at
// the right, with what can be done from here.
func (s *scene) drawGuide(g *game) {
	k := s.hud
	w := min(codexWide, k.W()-128)
	h := min(codexTall, k.H()-48)
	p := ui.Rect{X: (k.W() - w) / 2, Y: (k.H() - h) / 2, W: w, H: h}
	k.Fill(ui.Scrim)
	k.SolidFrame(p)
	if g.guide.painting != nil {
		s.drawPainter(g, p)
		return
	}
	if g.guide.hearth.open {
		s.drawHearth(g, p)
		return
	}
	if g.guide.board {
		s.drawBoard(g, p)
		return
	}
	if g.guide.quests {
		s.drawQuestBook(g, p)
		return
	}
	k.Label(p.X+codexEdge, p.Y+22, "GAME GUIDE", ui.Title, ui.Display, ui.Gold)
	if k.Choice(ui.Rect{X: p.X + p.W - codexEdge - 96, Y: p.Y + 22, W: 96, H: 36}, "Close", ui.Quiet, false) {
		g.closeMenu()
		return
	}
	k.Rule(p.X+codexEdge, p.Y+codexHead+8, p.W-2*codexEdge)
	top := p.Y + codexHead + 16

	y := top
	rowH := guideRowH(p.H)
	for _, e := range guideShown {
		r := ui.Rect{X: p.X + codexEdge, Y: y, W: codexListW, H: rowH}
		if s.codexRow(r, ui.IconNamed(guideRows[e].icon), guideRows[e].name, g.guideNote(e), e == g.guide.entry, false) {
			g.myPage.asking = false
			if e == guideQuests {
				g.openQuests() // a whole frame of its own
				return
			}
			g.guide.entry = e
			if e == guideWorkshop || e == guideBlueprints {
				g.pickBlueprint(g.chosenPlan)
			}
		}
		y += rowH + guideRowGap
	}

	// The entry.
	e := g.guide.entry
	x := p.X + codexEdge + codexListW + 48
	wide := p.X + p.W - codexEdge - x
	y = top
	k.Label(x, y, guideRows[e].name, ui.Dialog, ui.Display, ui.Gold)
	y += 44
	if intro := guideIntro(e, g.at.realm); intro != "" {
		for _, line := range ui.Wrap(intro, wide, func(t string) float32 { return k.Measure(t, ui.Body, ui.Plain) }) {
			k.Label(x, y, line, ui.Body, ui.Plain, ui.Text)
			y += float32(ui.Body) + 8
		}
		y += 16
	}

	// In the workshop its page leads with the blueprints: Save is the
	// primary button, and Go home is a quiet one below them (#296). The
	// Blueprints page there has them too.
	inShop := (e == guideWorkshop || e == guideBlueprints) && g.at.realm == proto.Workshop
	if inShop {
		y = s.drawShop(g, x, y, min(wide, shopWide), true) + 8
	}
	if label, to, why := g.goTo(e); to >= 0 {
		kind := ui.Primary
		if inShop {
			kind = ui.Quiet
		}
		if k.Button(ui.Rect{X: x, Y: y, W: min(wide, 360), H: ui.ButtonHeight}, label, kind, why == "") {
			g.travel(to)
		}
		y += ui.ButtonHeight + barGap
		if why != "" {
			k.Label(x, y, why, ui.Small, ui.Plain, ui.TextDim)
			y += 28
		}
		y += 8
	}
	// The Blueprints page is the library: rename, copy and delete from
	// anywhere (#296); Save and Load in the workshop.
	if e == guideBlueprints && !inShop {
		y = s.drawShop(g, x, y, min(wide, shopWide), false)
	}
	switch {
	case e == guideIdeas:
		s.drawIdeas(x, y, wide)
	case e == guideSparring && g.inRing():
		if k.Button(ui.Rect{X: x, Y: y, W: min(wide, 360), H: ui.ButtonHeight}, "Ready to spar?", ui.Primary, true) {
			g.sparFromGuide()
		}
		s.drawWeaponHint(x, y+ui.ButtonHeight+3*barGap)
	case e == guideSparring && g.at.realm == proto.Grounds:
		k.Label(x, y, "Stand in the gold ring to start.", ui.Small, ui.Plain, ui.TextDim)
		s.drawWeaponHint(x, y+48)
	case e == guideGrounds || e == guideSparring:
		s.drawWeaponHint(x, y) // from anywhere, as the docs say
	case e == guideStats:
		s.drawStatistics(g, s.playing, x, y, wide)
	case guidePanes[e].label != "":
		if k.Button(ui.Rect{X: x, Y: y, W: min(wide, 360), H: ui.ButtonHeight}, guidePanes[e].label, ui.Primary, true) {
			g.openFromGuide(guidePanes[e].pane)
		}
	case e == guideMyBlocks:
		s.drawMyBlocks(g, x, y, wide)
	case e == guideLand:
		// The Hearth: craft, forge, gild and break gear down (#323).
		inside := g.at.realm == proto.Dungeon
		if k.Button(ui.Rect{X: x, Y: y, W: min(wide, 360), H: ui.ButtonHeight}, "Hearth", ui.Primary, !inside) && !inside {
			g.openHearth()
		}
		why := "Make and change your gear."
		if inside {
			why = "Not inside a dungeon!"
		}
		k.Label(x, y+ui.ButtonHeight+8, why, ui.Small, ui.Plain, ui.TextDim)
		if g.at.realm == proto.Land { // away, Go home has its room
			s.drawFineHelp(x, y+ui.ButtonHeight+8+float32(ui.Small)+20)
		}
	case e == guideDungeons:
		s.drawDungeonsPage(g, x, y, wide, p.Y+p.H-codexEdge-float32(ui.Small)-16)
	case e == guideCreatures:
		k.Label(x, y, "Coming later.", ui.Small, ui.Strong, ui.TextDim)
	}
	k.Label(p.X+codexEdge, p.Y+p.H-codexEdge-float32(ui.Small), "Tab or Esc closes the Guide", ui.Small, ui.Plain, ui.TextDim)
}

// weaponChoice is a weapon on the Pick a weapon page (#321): its family
// and the words under its name (HearthKeeper's copy).
var weaponChoices = []struct {
	family progress.Type
	tag    string
}{
	{progress.SwordShield, "Melee"},
	{progress.Bow, "Ranged"},
	{progress.FireStaff, "Magic"},
	{progress.EmberCenser, "Support"},
}

// weaponWhy says why the weapon cannot be changed now, or "".
func (g *game) weaponWhy() string {
	switch {
	case g.clearing():
		return "Change it when you are home!" // Dungeon Clear (#338)
	case g.at.realm == proto.Dungeon:
		return "Not inside a dungeon!"
	case g.spar != nil:
		return "Not while fighting!"
	}
	return ""
}

// pickWeapon asks the server to change weapons. The server takes it
// anywhere outside a fight (Server.mayPick: not during a blow, while down,
// or in a Sparring or dungeon run); its Progress is the only thing that
// changes the weapon in hand.
func (g *game) pickWeapon(f progress.Type) {
	g.tell(proto.SetWeapon{Family: f})
}

// drawWeaponHint says where weapons are changed now (#337): the
// Weapons menu, from anywhere outside a fight and outside a dungeon.
func (s *scene) drawWeaponHint(x, y float32) {
	k := s.hud
	w := k.KeyCap(x, y, "U")
	k.Label(x+w+8, y+(24-float32(ui.Body))/2, "Weapons: change your weapon", ui.Body, ui.Strong, ui.Text)
}

// weaponRowTall is the height of a row of the weapon choices: the button
// and its family's word.
const weaponRowTall = ui.ButtonHeight + 32
