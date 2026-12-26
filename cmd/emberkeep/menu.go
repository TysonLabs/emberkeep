package main

import (
	"net"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The game menu: Esc opens it over the world instead of quitting. It holds
// the system options only (#337): Resume, Settings, Leave sparring or
// Leave the dungeon where they apply, and Save and Exit. Content lives in
// the Game Guide (Tab: Statistics, the Codex, Achievements, Challenges)
// and in the Character, Inventory and Talents & Abilities menus (P, I,
// K). A row not built yet would show dimmed, "Coming soon". It never
// pauses the server or other players: only the player's own body stops.
// The design is issue #88; see "Game menu" in docs/ui.md.

// The rows of the menu, top to bottom.
const (
	rowResume = iota
	rowSettings
	rowPlaytest     // only in a playtest world (playpanel.go)
	rowLeaveSpar    // only during a Sparring run or a round of a duel
	rowLeaveDungeon // only in a dungeon (#324)
	rowExit
	menuRows
)

var menuRow = [menuRows]struct {
	label string
	icon  ui.Icon
	works bool
}{
	rowResume:       {"Resume", ui.IconPlay, true},
	rowSettings:     {"Settings", ui.IconGear, true},
	rowPlaytest:     {"Playtest", ui.IconTarget, true},
	rowLeaveSpar:    {"Leave sparring", ui.IconHome, true},
	rowLeaveDungeon: {"Leave the dungeon", ui.IconHome, true},
	rowExit:         {"Save and Exit", ui.IconDoor, true},
}

// gameMenu is the state of the menu.
type gameMenu struct {
	open   bool
	row    int  // the row the keys are on
	keys   bool // the keys were used last, so the focus ring shows
	asking bool // the question "Save and Exit?" is open
	// askDungeon makes the question "Leave the dungeon?" (#324).
	askDungeon bool
	leave      bool // in the question, the keys are on leaving, not on Stay
	quit       bool // the player chose to leave: the game ends
	unsaved    bool // the world is not saved when the game ends
	pane       int  // which pane shows: the hub or the Codex
	// guest says a pane was opened from the Game Guide (#337: the Codex,
	// Achievements and Challenges): going back from it goes back to the
	// Guide, not to the hub.
	guest bool
	codex codexView
	goals goalsView
	set   settingsView
	age   float64 // how far the menu has faded in, in seconds: menuFade when whole
	// closing says the menu has closed and fades out: it is still drawn,
	// but the keys and the pointer are the game's (see closeGameMenu).
	closing bool
	sparRow bool // "Leave sparring" showed when the menu closed, so it shows while it fades out
	// dungeonRow is the same for "Leave the dungeon".
	dungeonRow bool
}

// where says where the player plays, which says what leaving does.
type where int

const (
	aloneSaved  where = iota // a server on this computer, started by the launcher
	friends                  // another computer's server
	aloneNoSave              // a world inside this program, which is not saved
)

// playingWhere works out where the player plays from the -join address.
func playingWhere(join string) where {
	if join == "" {
		return aloneNoSave
	}
	host := join
	if h, _, err := net.SplitHostPort(join); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return aloneSaved
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return aloneSaved
	}
	return friends
}

// inMenu says whether a menu is open: the Guide, the game's, Character,
// Inventory or Talents & Abilities, a Sparring screen or the Build
// Library, or the box for a note. The player's body stays while one is.
func (g *game) inMenu() bool { return g.otherMenu() || g.noteOpen() }

// otherMenu says whether a menu besides the box for a note (marks.go) is.
func (g *game) otherMenu() bool {
	return g.at.menu || g.menu.open || g.rpg.open != rpgNone || g.stands.pane.open || g.sparUI.open() || g.library.open || g.dungeonModal() || g.echoes.wheel || g.pings.wheel || g.questModal()
}

// aimedSkill says a skill is aimed in fighting mode.
func (g *game) aimedSkill() bool {
	_, n := g.fight.Aimed()
	return g.mode == fighting && n != 0
}

// escape is what Esc does: it closes the innermost thing open, or opens
// the menu.
func (g *game) escape() {
	switch {
	case g.noteOpen():
		g.closeNote(false) // the mark is kept all the same (#622)
	case g.menu.open && g.menu.pane == paneCodex:
		g.codexBack()
	case g.menu.open && (g.menu.pane == paneAchievements || g.menu.pane == paneChallenges):
		g.paneBack()
	case g.menu.open && g.menu.pane == paneSettings:
		g.menu.pane, g.menu.row = paneHub, rowSettings
	case g.menu.asking && g.menu.askDungeon:
		g.menu.asking, g.menu.askDungeon, g.menu.row = false, false, rowLeaveDungeon
	case g.menu.asking:
		g.menu.asking, g.menu.row = false, rowExit
	case g.menu.open:
		g.closeGameMenu()
	case g.lootEscape(): // No to the salvage question (#604)
	case g.rpg.open != rpgNone:
		if !g.twistBack() { // the choice screen goes back to Talents (#477)
			g.closeRPG() // Character, Inventory or Talents & Abilities (#337)
		}
	case g.stands.pane.open:
		g.closeStand()
	case g.questModal():
		g.questBack() // a talk, or the end of a quest (#464)
	case g.sparUI.open():
		g.sparBack()
	case g.library.open:
		g.closeLibrary()
	case g.echoes.wheel:
		g.echoes.wheel = false // #486
	case g.pings.wheel:
		g.pings.wheel = false // #609
	case g.at.menu && g.guide.hearth.open:
		g.closeHearth()
	case g.at.menu && g.guide.painting != nil:
		g.leavePainter() // asks first when there are changes
	case g.at.menu && g.guide.quests:
		g.guide.quests = false
	case g.at.menu:
		g.closeMenu()
	case g.draw.on:
		g.dropDraw() // a power shot, as a right click does (#606): the next Esc opens the menu
	case g.aimedSkill():
		// Esc cancels an aimed skill, as a right click does, with no
		// cooldown spent (#284, skill-shot rules "Aiming"). The next Esc
		// opens the menu.
		g.fight.PutAway()
		g.skillKey = skillKey{}
	default:
		// Opened again while it fades out, it fades in from where it is.
		age := 0.0
		if g.menu.closing {
			age = g.menu.age
		}
		g.menu = gameMenu{open: true, row: rowResume, unsaved: g.menu.unsaved, age: age}
		if g.settings.ReducedMotion {
			g.menu.age = menuFade // no fade: the menu opens at once
		}
		g.fight.PutAway()
	}
}

// closeGameMenu goes back to play. The click that closed it is not also a
// blow or a block. The game has the keys and the pointer back at once;
// the menu fades out over menuFade on top, and takes nothing while it
// does. With reduced motion it is gone at once.
func (g *game) closeGameMenu() {
	m := &g.menu
	m.closing = !g.settings.ReducedMotion && m.age > 0
	m.sparRow = g.spar != nil || g.dueling()
	m.dungeonRow = g.at.realm == proto.Dungeon
	m.open, m.asking, m.askDungeon = false, false, false
	g.settle()
}

// menuKeys is what the keys asked of the menu this frame.
type menuKeys struct {
	up, down, left, right, next, back, choose bool
	space                                     bool // chooses, except where it is typed
}

// enterChooses says whether either Enter key chooses a menu item. With Alt it
// belongs only to the full-screen shortcut.
func enterChooses(alt, enter, keypad bool) bool { return !alt && (enter || keypad) }

// press moves the menu by the keys.
func (g *game) press(k menuKeys) {
	m := &g.menu
	if !m.open {
		return
	}
	if k.up || k.down || k.left || k.right || k.next || k.back || k.choose || k.space {
		m.keys = true
	}
	switch m.pane {
	case paneAchievements, paneChallenges:
		g.pressGoals(k)
		return
	case paneSettings:
		g.pressSettings(k)
		return
	}
	if m.pane == paneCodex {
		if m.codex.on != onSearch || m.codex.entry != nil {
			k.choose = k.choose || k.space
		}
		m.codex.press(k, g.found)
		return
	}
	k.choose = k.choose || k.space
	if m.asking {
		if k.left || k.right || k.next || k.back {
			m.leave = !m.leave
		}
		if k.choose {
			g.answer(m.leave)
		}
		return
	}
	switch {
	case k.up || k.back:
		m.row = nextRow(m.row, -1, g.rowShown)
	case k.down || k.next:
		m.row = nextRow(m.row, 1, g.rowShown)
	case k.choose:
		g.choose(m.row)
	}
}

// rowShown says whether a row of the menu shows: "Leave sparring" only
// during a Sparring run.
// While the menu fades out, the rows stay as they were when it closed.
func (g *game) rowShown(row int) bool {
	switch row {
	case rowPlaytest:
		return playtesting()
	case rowLeaveSpar:
		if g.menu.closing {
			return g.menu.sparRow
		}
		return g.spar != nil || g.dueling()
	case rowLeaveDungeon:
		if g.menu.closing {
			return g.menu.dungeonRow
		}
		return g.at.realm == proto.Dungeon
	}
	return true
}

// shownRows counts the rows of the menu that show.
func (g *game) shownRows() int {
	n := 0
	for i := 0; i < menuRows; i++ {
		if g.rowShown(i) {
			n++
		}
	}
	return n
}

// nextRow gives the next row that works and shows, one way or the other,
// round the end. Rows not built yet, and rows hidden, are skipped.
func nextRow(row, by int, shown func(int) bool) int {
	for i := 0; i < menuRows; i++ {
		row = (row + by + menuRows) % menuRows
		if menuRow[row].works && shown(row) {
			return row
		}
	}
	return row
}

// choose does what a row is for. A menu that is closed, or fading out,
// chooses nothing.
func (g *game) choose(row int) {
	if !g.menu.open || row < 0 || row >= menuRows || !menuRow[row].works || !g.rowShown(row) {
		return
	}
	g.menu.row = row
	switch row {
	case rowResume:
		g.closeGameMenu()
	case rowSettings:
		g.openSettings()
	case rowPlaytest:
		g.closeGameMenu()
		g.openPanel()
	case rowLeaveSpar:
		g.closeGameMenu() // first, so it fades out as it looked
		g.sparLeave()     // no end screen
	case rowLeaveDungeon:
		g.menu.asking, g.menu.askDungeon, g.menu.leave = true, true, false // Stay has the keys
	case rowExit:
		g.menu.asking, g.menu.leave = true, false // Stay has the keys
	}
}

// answer answers "Save and Exit?": leave ends the game, as the window's
// close button does, so the server saves as it always has.
func (g *game) answer(leave bool) {
	if g.menu.askDungeon {
		g.menu.asking, g.menu.askDungeon, g.menu.row = false, false, rowLeaveDungeon
		if leave {
			g.closeGameMenu()
			g.leaveDungeon()
		}
		return
	}
	if leave {
		g.menu.quit = true
		return
	}
	g.menu.asking, g.menu.row = false, rowExit
}

// The words of the menu for where the player plays.
func (w where) exitLabel() string {
	if w == aloneNoSave {
		return "Exit"
	}
	return "Save and Exit"
}

// exitKind gives the look of the question's button that leaves: calm when
// the world is kept, and the red of a warning when leaving loses it (#542).
func (w where) exitKind() ui.Kind {
	if w == aloneNoSave {
		return ui.Destructive
	}
	return ui.Quiet
}

func (w where) question() (title, line string) {
	switch w {
	case friends:
		return "SAVE AND EXIT?", "Your progress is kept on the server."
	case aloneNoSave:
		return "EXIT?", "This world won't be saved."
	}
	return "SAVE AND EXIT?", "Your world is saved when you leave."
}

func (w where) about(realm int) string {
	if w == friends {
		return "On a friend's server"
	}
	place := "Your land"
	switch realm {
	case proto.Grounds:
		place = "Training grounds"
	case proto.Workshop:
		place = "Your workshop"
	case proto.Dungeon:
		place = "A dungeon"
	case proto.Scene:
		place = "On a quest"
	}
	if w == aloneNoSave {
		place += " · Not saved"
	}
	return "Playing alone · " + place
}

// The sizes of the menu, in design units, from the design.
const (
	menuWide     = 640
	menuTall     = 640
	menuMargin   = 48  // the least room above and below the menu, together
	menuRowsTop  = 150 // from the panel's top to the first row
	menuBottom   = 34  // below the last row
	menuExitGap  = 16  // more room above Save and Exit
	menuRowLeast = 44
	askWide      = 480
	askTall      = 248
	askButton    = 200
	hintsBottom  = 36 // from the bottom of the screen to the hints' top
)

// menuRowHeight gives the height of a row, so that a menu of rows rows
// fits a screen of a height: 56 when there is room, never below 44.
func menuRowHeight(screen float32, rows int) float32 {
	room := min(menuTall, screen-menuMargin) - menuRowsTop - menuBottom - menuExitGap - float32(rows-1)*ui.RowGap
	return max(menuRowLeast, min(ui.RowHeight, room/float32(rows)))
}

// drawGameMenu draws the menu, and the question over it when it is open.
func (s *scene) drawGameMenu(g *game, name string, w where) {
	k := s.hud
	m := &g.menu
	k.Fill(ui.Scrim)
	switch m.pane {
	case paneCodex:
		s.drawCodex(g)
		return
	case paneAchievements:
		s.drawAchievements(g)
		return
	case paneChallenges:
		s.drawChallenges(g)
		return
	case paneSettings:
		s.drawSettings(g)
		return
	}
	rows := g.shownRows()
	rowH := menuRowHeight(k.H(), rows)
	tall := float32(menuRowsTop+menuBottom+menuExitGap) + float32(rows)*rowH + float32(rows-1)*ui.RowGap
	r := ui.Rect{X: (k.W() - menuWide) / 2, Y: (k.H() - tall) / 2, W: menuWide, H: tall}
	k.SolidFrame(r)
	mid := r.X + r.W/2
	title := "MENU"
	k.LabelSpaced(mid-k.MeasureSpaced(title, ui.Title, ui.Display, ui.TitleSpacing)/2, r.Y+40, title, ui.Title, ui.Display, ui.TitleSpacing, ui.Gold)
	k.TitleRule(mid, r.Y+91, 240)
	if name == "" {
		name = "Player"
	}
	k.Strip(ui.Rect{X: r.X + 40, Y: r.Y + 106, W: menuWide - 80, H: 32}, name, w.about(g.at.realm))
	y := r.Y + menuRowsTop
	for i := 0; i < menuRows; i++ {
		if !g.rowShown(i) {
			continue
		}
		if i == rowExit {
			y += menuExitGap
		}
		row := ui.Row{
			Label:    menuRow[i].label,
			Icon:     menuRow[i].icon,
			Soon:     !menuRow[i].works,
			Selected: i == m.row && !m.asking,
			Focused:  i == m.row && m.keys && !m.asking,
		}
		if i == rowExit {
			row.Label = w.exitLabel()
		}
		if i == rowLeaveSpar && g.dueling() {
			row.Label = "Leave duel" // #635
		}
		if k.MenuRow(ui.Rect{X: r.X + 40, Y: y, W: menuWide - 80, H: rowH}, row) && m.open && !m.asking {
			m.keys = false
			g.choose(i)
		}
		y += rowH + ui.RowGap
	}
	if !m.asking {
		s.drawHintRow([]menuHint{{key: "ESC", words: "Resume"}, {arrows: []ui.Arrow{ui.ArrowUp, ui.ArrowDown}, words: "Move"}, {key: "Enter", words: "Choose"}, {key: "Mouse", words: "Click a row"}})
		return
	}
	k.Darken(0.35)
	a := ui.Rect{X: (k.W() - askWide) / 2, Y: (k.H() - askTall) / 2, W: askWide, H: askTall}
	k.SolidFrame(a)
	head, line := w.question()
	leave, kind := w.exitLabel(), w.exitKind()
	if m.askDungeon {
		// Nothing is lost by leaving a dungeon: no danger colour.
		head, line, leave, kind = "Leave the dungeon?", "You go home to where you left your land.", "Leave", ui.Quiet
	}
	k.Label(a.X+(askWide-k.Measure(head, ui.Dialog, ui.Strong))/2, a.Y+32, head, ui.Dialog, ui.Strong, ui.Gold)
	k.LabelIn(ui.Rect{X: a.X, Y: a.Y + 74, W: askWide, H: 24}, line, ui.Body, ui.Plain, ui.Text)
	if !m.askDungeon {
		k.LabelIn(ui.Rect{X: a.X, Y: a.Y + 100, W: askWide, H: 24}, "Are you sure?", ui.Body, ui.Plain, ui.Text)
	}
	by := a.Y + 156
	if k.Choice(ui.Rect{X: a.X + 32, Y: by, W: askButton, H: ui.ButtonHeight}, "Stay", ui.Primary, !m.leave) {
		g.answer(false)
	}
	if k.Choice(ui.Rect{X: a.X + askWide - 32 - askButton, Y: by, W: askButton, H: ui.ButtonHeight}, leave, kind, m.leave) {
		g.answer(true)
	}
	s.drawHintRow([]menuHint{{key: "ESC", words: "Stay"}, {arrows: []ui.Arrow{ui.ArrowLeft, ui.ArrowRight}, words: "Move"}, {key: "Enter", words: "Choose"}})
}

// menuHint is one key hint at the bottom of a menu: a key, or arrow keys,
// and what it does.
type menuHint struct {
	key    string
	arrows []ui.Arrow
	words  string
}

// drawHintRow draws key hints centred at the bottom of the screen.
func (s *scene) drawHintRow(hints []menuHint) {
	k := s.hud
	const gap, space, cap = 6 * ui.Grid, 2 * ui.Grid, 6 * ui.Grid
	keysWide := func(h menuHint) float32 {
		if h.key != "" {
			return k.KeyCapWidth(h.key)
		}
		return float32(len(h.arrows))*(cap+ui.Grid) - ui.Grid
	}
	total := float32(0)
	for i, h := range hints {
		total += keysWide(h) + space + k.Measure(h.words, ui.Small, ui.Plain)
		if i > 0 {
			total += gap
		}
	}
	x, y := (k.W()-total)/2, k.H()-hintsBottom
	for _, h := range hints {
		if h.key != "" {
			k.KeyCap(x, y, h.key)
		} else {
			for i, a := range h.arrows {
				k.ArrowCap(x+float32(i)*(cap+ui.Grid), y, a)
			}
		}
		x += keysWide(h) + space
		k.Label(x, y+(cap-float32(ui.Small))/2-1, h.words, ui.Small, ui.Plain, ui.TextDim)
		x += k.Measure(h.words, ui.Small, ui.Plain) + gap
	}
}
