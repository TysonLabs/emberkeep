package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/prefs"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/cmd/internal/winkeep"
)

// The Settings pane of the game menu, the settings the game keeps between
// games, and the fade the menu opens with. The design is issue #88; see
// "Settings" in docs/ui.md.

// settings are the player's choices, kept between games.
type settings struct {
	// ReducedMotion reduces the first-person arms' motion and turns off the
	// screen shake, the hit-stop, the menu fade and the dodge sweep.
	ReducedMotion bool `json:"reduced_motion"`
	// Windowed is the game in a window. It is kept as "windowed" so that a
	// file without it gives the default, full screen without a border. The
	// launcher sets it before the game starts, and F11 while it runs.
	Windowed bool `json:"windowed,omitempty"`
	// NoShake is the Screen shake setting turned off: hits do not shake
	// the view, and the hit-stop stays (#205). It is kept as "off" so that
	// a file from before the setting, without it, gives the default, On.
	NoShake bool `json:"screen_shake_off"`
	// ThirdPerson is the Camera view: false is first person. V changes it
	// too, so the next game starts in the view the player last used and
	// the Settings pane always shows the view they are in (#131).
	ThirdPerson bool `json:"third_person"`
	// SeenSparringCard says the player has seen the Sparring teaching
	// card: "Ready to spar?" then starts wave 1 at once and offers "How to
	// play". It is kept on this computer, for every world and server.
	SeenSparringCard bool `json:"seen_sparring_card"`
	// SeenWeaponsCue says the player has seen the first-play cue "You
	// have 4 weapons! Press P to open Character and try them." (#337).
	// It is kept on this computer, as SeenSparringCard is.
	SeenWeaponsCue bool `json:"seen_weapons_cue,omitempty"`
	// SeenPip says Pip has said hello to a keeper from before the lessons
	// (#467). It is kept on this computer, as SeenSparringCard is.
	SeenPip bool `json:"seen_pip,omitempty"`
	// NoTrail says the player turned the trail to the gold mark off (#502).
	// It is kept as "off", as NoShake is, and on this computer.
	NoTrail bool `json:"quest_trail_off,omitempty"`
	// PipJokes is how often Pip tells a joke (pip_jokes.go): "some" or "off".
	// It is left out of the file for the default, Lots.
	PipJokes string `json:"pip_jokes,omitempty"`
	// Effects is the effects quality: "high", "low" or "off" (#204). It is
	// left out of the file until it is chosen; a file without it gives
	// the default, High.
	Effects string `json:"effects,omitempty"`
	// UISize is the UI size (#168): "small", "large" or "extra_large"
	// move the scale the window gives (ui.AutoScale) by -0.5, +0.5 or +1.
	// It is left out of the file for Auto; a file without it, or with
	// another word, gives Auto.
	UISize string `json:"ui_size,omitempty"`
	// Detail is how finely the world is drawn (#459, docs/detail.md):
	// "ultra", "high", "medium", "low" or "off". It is left out of the
	// file until it is chosen; a file without it gives the default, High.
	Detail string `json:"detail,omitempty"`
	// Sound is the Sound page (settings_sound.go). What the player has
	// not changed is left out of the file, and has its default.
	Sound soundSettings `json:"sound,omitzero"`
	// Library is the Build Library's Favorites (#637, libtabs.go), nil for
	// none. What it points at never changes: a change points it at another.
	Library *librarySettings `json:"library,omitempty"`
	// Playtest turns on the playtest marks (#622, marks.go). It is off
	// until it is turned on.
	Playtest bool `json:"playtest,omitempty"`
}

// A UI size, in the order of its buttons: smallest first, so Left makes
// the UI smaller and Right larger.
type uiSize int

const (
	uiSmall uiSize = iota
	uiAuto
	uiLarge
	uiExtraLarge
	uiSizes
)

// uiSizeWords are the UI sizes as settings.json keeps them and -ui-size
// takes them; Auto is "auto" there and left out of the file.
var uiSizeWords = prefs.SizeWords

// uiSizeNames are the UI sizes as their buttons say them.
var uiSizeNames = prefs.SizeNames

// uiSizeOffsets are what each UI size adds to the scale the window gives.
// ui.AutoScale keeps the sum within what the window can show.
var uiSizeOffsets = prefs.SizeOffsets

// parseUISize reads a UI size from its word.
func parseUISize(word string) (uiSize, bool) {
	for i, w := range uiSizeWords {
		if w == word {
			return uiSize(i), true
		}
	}
	return uiAuto, false
}

// uiSize gives the UI size the settings pick: Auto for one that is
// missing or not known.
func (s settings) uiSize() uiSize {
	z, _ := parseUISize(s.UISize)
	return z
}

// uiOffset gives what the UI size adds to the scale the window gives.
func (s settings) uiOffset() float32 { return uiSizeOffsets[s.uiSize()] }

// quality gives the effects quality the settings pick: High for one that
// is missing or not known.
func (s settings) quality() impact.Quality {
	q, err := impact.ParseQuality(s.Effects)
	if err != nil {
		return impact.High
	}
	return q
}

const cameraViewDescription = "The view you play in. V switches it too, and the next game starts in the view you used last."

const screenShakeDescription = "Shakes the view a little when big hits land."

const effectsDescription = "How much dust, debris and sparks the hits throw up. Low or Off can help a slow computer."

const uiSizeDescription = "How large the menus and the HUD are. A small window has no room to make them larger."

const reducedMotionDescription = "Reduces first-person arm motion and turns off screen shake, hit pauses, menu fades and dodge sweeps."

// settingsFile is the file the settings are kept in, beside the window's.
const settingsFile = prefs.File

// settingsPath gives the file the settings are kept in, or "" if there is
// no folder for it.
func settingsPath() string {
	p := winkeep.GamePath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), settingsFile)
}

// loadSettings reads the kept settings. A missing or broken file gives the
// defaults.
func loadSettings(path string) settings {
	var s settings
	if path == "" {
		return s
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &s) != nil {
		return settings{}
	}
	return s
}

// saveSettings keeps the settings. The file is replaced in one step. An
// empty path keeps nothing: a picture or a measurement does not save.
func saveSettings(path string, s settings) error {
	if path == "" {
		return nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// The rows of the Settings pane, top to bottom.
const (
	setReducedMotion = iota
	setScreenShake
	setCameraView
	setEffects
	setDetail
	setUISize
	// The Sound page.
	setSound
	setOverall
	setAway
	setEffectsLoud
	setVoices
	setMusic
	setPlaces
	// The Reading page.
	setReader
	// The Pip page.
	setPipJokes
	// The Playtest page.
	setPlaytest
)

// onPages is where the keys are when they are on the buttons that pick
// the page, above the rows.
const onPages = -1

// The pages of the Settings pane.
const (
	pageGame = iota
	pageSound
	pageReading  // settings_sound.go
	pagePip      // pip_jokes.go
	pagePlaytest // marks.go
)

// settingPages are the pages: their names and their rows.
var settingPages = []struct {
	name string
	rows []settingRow
}{pageGame: {"Game", settingList}, pageSound: {"Sound", soundList}, pageReading: {"Reading", readingList}, pagePip: {"Pip", pipList}, pagePlaytest: {"Playtest", playtestList}}

// settingsView is the state of the Settings pane.
type settingsView struct {
	page int // the page that shows
	row  int // the setting the keys are on, or onPages
}

// turnTo shows a page. The keys go to its first setting, unless they are
// picking the page.
func (v *settingsView) turnTo(page int) {
	if page == v.page {
		return
	}
	v.page = page
	if v.row != onPages {
		v.row = settingPages[page].rows[0].at
	}
}

// openSettings shows the Settings pane, on its first row.
func (g *game) openSettings() {
	g.menu.pane = paneSettings
	g.menu.set = settingsView{}
}

// setWindowed keeps whether the game is in a window or full screen, so
// that the next game starts the same way.
func (g *game) setWindowed(on bool) {
	if g.settings.Windowed == on {
		return
	}
	g.settings.Windowed = on
	g.keepSettings()
}

// setReducedMotion turns reduced motion on or off, and keeps the choice.
// Turning it on stops a shake or hit-stop under way. Screen shake keeps
// its own choice, and has it again when reduced motion goes off.
func (g *game) setReducedMotion(on bool) {
	if g.settings.ReducedMotion == on {
		return
	}
	g.settings.ReducedMotion = on
	impact.SetReducedMotion(on)
	if on {
		g.impact = impact.Felt{}
	}
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// setScreenShake turns Screen shake on or off, and keeps the choice.
// Turning it off stops a shake under way at once, and keeps a hit-stop
// under way. With reduced motion on it cannot change: the pane shows it
// Off.
func (g *game) setScreenShake(on bool) {
	if g.settings.ReducedMotion || g.settings.NoShake == !on {
		return
	}
	g.settings.NoShake = !on
	if !on {
		g.impact.Calm()
	}
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// usable reports whether the setting on a row can be changed now: Screen
// shake cannot while reduced motion is on, nor the rest of the Sound page
// while the sound is off.
func (g *game) usable(row int) bool {
	switch {
	case row == setScreenShake:
		return !g.settings.ReducedMotion
	case row == setAway || row == setReader || slides(row):
		return !g.settings.Sound.Off
	}
	return true
}

// setCameraView picks the view games start in, and keeps the choice. The
// game being played switches to it too; an attack under way carries on.
func (g *game) setCameraView(third bool) {
	if g.third != third && !g.flying {
		g.toggleThird()
	}
	if g.settings.ThirdPerson == third {
		return
	}
	g.settings.ThirdPerson = third
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// pressV switches between first person and third person, and keeps the
// view as the Camera view setting.
func (g *game) pressV() { g.setCameraView(!g.third) }

// setEffects picks the effects quality, puts it in use at once and keeps
// the choice.
func (g *game) setEffects(q impact.Quality) {
	impact.SetQuality(q)
	if g.settings.quality() == q && g.settings.Effects != "" {
		return
	}
	g.settings.Effects = q.String()
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// setUISize picks the UI size and keeps the choice. The next frame is
// drawn at it.
func (g *game) setUISize(z uiSize) {
	if g.settings.uiSize() == z && (g.settings.UISize != "" || z == uiAuto) {
		return
	}
	g.settings.UISize = uiSizeWords[z]
	if z == uiAuto {
		g.settings.UISize = ""
	}
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// choices gives the buttons of a row, left to right.
func choices(row int) []string {
	switch row {
	case setCameraView:
		return []string{"First person", "Third person"}
	case setEffects:
		return []string{"High", "Low", "Off"}
	case setDetail:
		return detailNames
	case setUISize:
		return uiSizeNames[:]
	case setPipJokes:
		return jokeNames
	case setReader:
		return readerNames
	}
	return []string{"Off", "On"}
}

// pick sets the setting on a row with two buttons: second is On, or
// Third person.
func (g *game) pick(row int, second bool) {
	i := 0
	if second {
		i = 1
	}
	g.pickChoice(row, i)
}

// pickChoice sets the setting on the row to its button i, from the left.
func (g *game) pickChoice(row, i int) {
	switch row {
	case setCameraView:
		g.setCameraView(i == 1)
	case setScreenShake:
		g.setScreenShake(i == 1)
	case setEffects:
		g.setEffects(impact.Quality(i)) // High, Low, Off, as the buttons
	case setDetail:
		g.setDetail(detailOf(i)) // Ultra to Off, as the buttons
	case setUISize:
		g.setUISize(uiSize(i))
	case setPipJokes:
		g.setJokes(i)
	case setPlaytest:
		g.setPlaytestOn(i == 1)
	case setSound:
		g.setSoundOn(i == 1)
	case setAway:
		g.setQuietAway(i == 1)
	case setReader:
		g.setReader(i)
	default:
		g.setReducedMotion(i == 1)
	}
}

// picked gives the setting on a row with two buttons: true is On, or
// Third person. Screen shake shows Off while reduced motion is on.
func (g *game) picked(row int) bool { return g.chosen(row) == 1 }

// chosen gives the button of the row that is chosen, from the left.
func (g *game) chosen(row int) int {
	on := false
	switch row {
	case setCameraView:
		on = g.settings.ThirdPerson
	case setScreenShake:
		on = g.shakes()
	case setEffects:
		return int(g.settings.quality())
	case setDetail:
		return detailChoice(g.detailQuality())
	case setUISize:
		return int(g.settings.uiSize())
	case setPipJokes:
		return g.settings.jokes()
	case setPlaytest:
		on = g.settings.Playtest
	case setReader:
		return g.settings.Sound.reader()
	case setSound:
		on = !g.settings.Sound.Off
	case setAway:
		on = !g.settings.Sound.PlayAway
	default:
		on = g.settings.ReducedMotion
	}
	if on {
		return 1
	}
	return 0
}

// pressSettings moves the Settings pane by the keys: Up, Down and Tab move
// between settings, passing over one that cannot change now, and the
// buttons that pick the page, above the first. Left and Right pick the
// button to the left or the right (Off or On) or move a slider, and Enter
// or Space picks the next button, round to the first.
func (g *game) pressSettings(k menuKeys) {
	v := &g.menu.set
	rows := settingPages[v.page].rows
	step := func(by int) {
		at := slices.IndexFunc(rows, func(r settingRow) bool { return r.at == v.row }) // -1 on the pages
		for range len(rows) + 1 {
			if at = (at+1+by+len(rows)+1)%(len(rows)+1) - 1; at < 0 {
				v.row = onPages
				return
			} else if g.usable(rows[at].at) {
				v.row = rows[at].at
				return
			}
		}
	}
	switch {
	case k.up || k.back:
		step(-1)
	case k.down || k.next:
		step(1)
	case v.row == onPages && k.left:
		v.turnTo(max(0, v.page-1))
	case v.row == onPages && k.right:
		v.turnTo(min(len(settingPages)-1, v.page+1))
	case v.row == onPages && (k.choose || k.space):
		v.turnTo((v.page + 1) % len(settingPages))
	case v.row == onPages:
	case slides(v.row) && k.left:
		g.setLoud(v.row, ui.Slide(g.loudAt(v.row), soundStep, -1))
	case slides(v.row) && k.right:
		g.setLoud(v.row, ui.Slide(g.loudAt(v.row), soundStep, 1))
	case slides(v.row): // Enter has nothing to pick on a slider
	case k.left:
		g.pickChoice(v.row, max(0, g.chosen(v.row)-1))
	case k.right:
		g.pickChoice(v.row, min(len(choices(v.row))-1, g.chosen(v.row)+1))
	case k.choose || k.space:
		g.pickChoice(v.row, (g.chosen(v.row)+1)%len(choices(v.row)))
	}
}

// The sizes of the Settings pane, in design units.
const (
	settingWide   = 640
	settingTall   = 72
	settingButton = 96
	viewButton    = 150 // "First person" and "Third person"
	// settingColumnGap is the space between the two columns of settings.
	settingColumnGap = 32
	// settingTallUnder is the height of a row whose buttons go on a line
	// under its name, and settingUnderAt how far down that line starts.
	settingTallUnder = 112
	settingUnderAt   = 48
	// settingButtonLeast is the narrowest a button gets when the row is
	// short of room.
	settingButtonLeast = 72
)

// rowShape is how a row of the Settings pane is laid out in a column.
type rowShape struct {
	button float32 // the width of each button
	under  bool    // the buttons go on a line under the name
	tall   float32 // the height of the row's box
}

// measurer gives the width of words at a size in a face, in design units:
// the kit's Measure.
type measurer func(string, ui.Size, ui.Face) float32

// shapeRow lays out a row with a name and buttons in a column wide
// across. The buttons go beside the name, at the right, when they fit
// there: each least wide, or if that is too wide, as wide as the longest
// words need (at least settingButtonLeast). Otherwise they go on a line of their own under the name.
func shapeRow(measure measurer, name string, names []string, least, wide float32) rowShape {
	words := float32(settingButtonLeast) // the widest words with a margin at each side
	for _, n := range names {
		words = max(words, measure(n, ui.Heading, ui.Strong)+24)
	}
	n := float32(len(names))
	beside := func(b float32) bool { return 20+measure(name, ui.Item, ui.Strong)+24+n*b+(n-1)*8+16 <= wide }
	if b := max(least, words); beside(b) {
		return rowShape{button: b, tall: settingTall}
	}
	if beside(words) {
		return rowShape{button: words, tall: settingTall}
	}
	return rowShape{button: min(max(least, words), (wide-32-(n-1)*8)/n), under: true, tall: settingTallUnder}
}

// settingRow is one row of the Settings pane, as it is listed.
type settingRow struct {
	heading string // the heading of the group it starts, or ""
	at      int    // which setting
	name    string
	least   float32 // the least width of its buttons
	about   string  // the dim words under it
}

// settingList is the rows of the Settings pane, top to bottom.
var settingList = []settingRow{
	{"MOTION", setReducedMotion, "Reduced motion", settingButton, reducedMotionDescription},
	{"", setScreenShake, "Screen shake", settingButton, screenShakeDescription},
	{"CAMERA", setCameraView, "Camera view", viewButton, cameraViewDescription},
	{"GRAPHICS", setEffects, "Effects", settingButton, effectsDescription},
	{"", setDetail, "Detail", settingButton, detailDescription},
	{"", setUISize, "UI size", settingButton, uiSizeDescription},
}

// settingLook is the spacing of the Settings pane. The roomy look is the
// design's; the compact one is used when the roomy one does not fit, as
// in a window of 1024 by 600 or a large UI size in a small window: the dim
// words are smaller and the gaps tighter.
type settingLook struct {
	about     ui.Size // the size of the dim words under a row
	headGap   float32 // from a heading to its first row
	aboutGap  float32 // from a row to its words
	afterGap  float32 // from the words to what comes next
	comingGap float32 // the height of "More settings are coming."
	// underTall is the height of a row whose buttons go on a line under
	// its name, and underAt how far down that line starts.
	underTall, underAt float32
	slideTall          float32 // the height of a row with a slider
}

var (
	roomySettings = settingLook{about: ui.Body, headGap: 36, aboutGap: 10, afterGap: 24, comingGap: 24, underTall: settingTallUnder, underAt: settingUnderAt, slideTall: 64}
	// The compact look also has lower rows with the buttons under the
	// name: GRAPHICS has two of them in a small window (Detail, #459,
	// and UI size).
	compactSettings = settingLook{about: ui.Small, headGap: 32, aboutGap: 6, afterGap: 10, comingGap: 20, underTall: 96, underAt: 40, slideTall: 56}
)

// spot is a place on the pane, in design units.
type spot struct{ X, Y float32 }

// placedRow is a row of the Settings pane where it is drawn.
type placedRow struct {
	settingRow
	shape  rowShape
	headAt spot    // where its heading is, if it has one
	box    ui.Rect // its box
	aboutY float32 // the top of its dim words
}

// settingsLayout is where everything on the Settings pane goes.
type settingsLayout struct {
	look   settingLook
	wide   float32 // the width of a column
	rows   []placedRow
	coming spot // where "More settings are coming." is
	// comingFits says that line has room above the pane's foot: it is
	// drawn only then.
	comingFits bool
	fits       bool // every row and its words are inside the pane
}

// layOutSettings places the rows of a page of the Settings pane p in two columns, in
// a look. The groups go down the first column and, when the next would
// not fit above the pane's foot, on at the top of the second.
func layOutSettings(measure measurer, p ui.Rect, look settingLook, rows []settingRow) settingsLayout {
	l := settingsLayout{look: look, fits: true}
	left, top := p.X+codexEdge, p.Y+codexHead+20
	l.wide = min(float32(settingWide), (p.W-2*codexEdge-settingColumnGap)/2)
	right, foot := p.X+p.W-codexEdge, p.Y+p.H-codexEdge
	lines := func(about string) float32 {
		n := len(ui.Wrap(about, l.wide-8, func(t string) float32 { return measure(t, look.about, ui.Plain) }))
		return float32(n) * float32(look.about) * 1.35
	}
	// shape lays out a row in this look.
	shape := func(r settingRow) rowShape {
		if slides(r.at) {
			return rowShape{tall: look.slideTall}
		}
		s := shapeRow(measure, r.name, choices(r.at), r.least, l.wide)
		if s.under {
			s.tall = look.underTall
		}
		return s
	}
	// tall gives the height of a group from row i: its rows down to the
	// next heading.
	tall := func(i int) float32 {
		var h float32
		for j := i; j < len(rows) && (j == i || rows[j].heading == ""); j++ {
			r := rows[j]
			if r.heading != "" {
				h += look.headGap
			}
			h += shape(r).tall + look.aboutGap + lines(r.about) + look.afterGap
		}
		return h
	}
	y := top
	for i, r := range rows {
		if r.heading != "" && y > top && y+tall(i) > foot {
			left, y = left+l.wide+settingColumnGap, top
		}
		pr := placedRow{settingRow: r, shape: shape(r)}
		if r.heading != "" {
			pr.headAt = spot{X: left, Y: y}
			y += look.headGap
		}
		pr.box = ui.Rect{X: left, Y: y, W: l.wide, H: pr.shape.tall}
		pr.aboutY = pr.box.Y + pr.box.H + look.aboutGap
		y = pr.aboutY + lines(r.about) + look.afterGap
		l.fits = l.fits && pr.aboutY+lines(r.about) <= foot && left+l.wide <= right
		l.rows = append(l.rows, pr)
	}
	l.coming = spot{X: left + 4, Y: y}
	l.comingFits = y+look.comingGap <= foot
	return l
}

// drawSettings draws the Settings pane.
func (s *scene) drawSettings(g *game) {
	k := s.hud
	m := &g.menu
	p, back := s.paneFrame("SETTINGS", "")
	if back {
		m.pane, m.row = paneHub, rowSettings
		return
	}
	for i, r := range pageButtons(p) {
		if k.Choice(r, settingPages[i].name, chosenKind(i == m.set.page), m.keys && m.set.row == onPages && i == m.set.page) {
			m.keys = false
			m.set.row = settingPages[i].rows[0].at
			m.set.turnTo(i)
		}
	}
	rows := settingPages[m.set.page].rows
	if m.set.page == pageSound {
		rows = g.soundRows()
	}
	l := layOutSettings(k.Measure, p, roomySettings, rows)
	if !l.fits {
		l = layOutSettings(k.Measure, p, compactSettings, rows)
	}
	for _, pr := range l.rows {
		at, r, shape := pr.at, pr.box, pr.shape
		if pr.heading != "" {
			k.Label(pr.headAt.X, pr.headAt.Y, pr.heading, ui.Heading, ui.Strong, ui.Gold)
		}
		can := g.usable(at)
		edge, edgeWidth := ui.Border, float32(ui.BorderWidth)
		if m.set.row == at {
			edge, edgeWidth = ui.Gold, ui.SelectWidth
		}
		k.Box(r, ui.PanelRaised, edge, edgeWidth)
		words := ui.Text
		if !can {
			words = ui.TextDim
		}
		ring := m.keys && m.set.row == at && can
		if slides(at) {
			k.Label(r.X+20, r.Y+(r.H-float32(ui.Item))/2-2, pr.name, ui.Item, ui.Strong, words)
			s.drawSlider(g, at, r, ring)
			k.Lines(r.X+4, pr.aboutY, l.wide-8, pr.about, l.look.about, ui.Plain, ui.TextDim)
			continue
		}
		names := choices(at)
		on := g.chosen(at)
		n := float32(len(names))
		b := ui.Rect{X: r.X + r.W - 16 - n*shape.button - (n-1)*8, Y: r.Y + (r.H-ui.ButtonHeight)/2, W: shape.button, H: ui.ButtonHeight}
		nameY := r.Y + (r.H-float32(ui.Item))/2 - 2
		if shape.under {
			b.X, b.Y = r.X+20, r.Y+l.look.underAt
			nameY = r.Y + 14
		}
		k.Label(r.X+20, nameY, pr.name, ui.Item, ui.Strong, words)
		for i, name := range names {
			if k.ChoiceIf(b, name, chosenKind(on == i), can, ring && on == i) {
				m.keys = false
				m.set.row = at
				g.pickChoice(at, i)
			}
			b.X += shape.button + 8
		}
		k.Lines(r.X+4, pr.aboutY, l.wide-8, pr.about, l.look.about, ui.Plain, ui.TextDim)
	}
	if l.comingFits && m.set.page == pageGame {
		k.Label(l.coming.X, l.coming.Y, "More settings are coming.", l.look.about, ui.Plain, ui.TextDim)
	}
	hints := []menuHint{{key: "ESC", words: "Back to Menu"}, {arrows: []ui.Arrow{ui.ArrowUp, ui.ArrowDown}, words: "Move"}, {arrows: []ui.Arrow{ui.ArrowLeft, ui.ArrowRight}, words: "Change"}, {key: "Enter", words: "Change"}, {key: "Mouse", words: "Click"}}
	if m.set.page == pageSound {
		hints[4].words = "Click or drag"
	}
	s.drawHintRow(hints)
}

// pageButtons gives where the buttons that pick the page are: in the
// pane's head, at the right.
func pageButtons(p ui.Rect) []ui.Rect {
	const wide, gap = 112, 8
	out := make([]ui.Rect, len(settingPages))
	x := p.X + p.W - codexEdge - float32(len(out))*(wide+gap) + gap
	for i := range out {
		out[i] = ui.Rect{X: x + float32(i)*(wide+gap), Y: p.Y + 18, W: wide, H: ui.MinTarget}
	}
	return out
}

// chosenKind gives the look of an Off or On button: gold for the one
// chosen.
func chosenKind(chosen bool) ui.Kind {
	if chosen {
		return ui.Primary
	}
	return ui.Quiet
}

// menuFade is how long the game menu takes to fade in, and to fade out,
// in seconds.
const menuFade = 0.120

// pass lets dt seconds go by for the menu's fade, in or out. other says
// another menu is open, the hearth's or a Sparring screen: a fade out
// ends at once, so the two are never drawn together.
func (m *gameMenu) pass(dt float64, other bool) {
	switch {
	case m.closing && (other || m.open):
		m.closing = false
	case m.open && dt > 0 && m.age < menuFade:
		m.age = min(menuFade, m.age+dt)
	case m.closing && dt > 0:
		if m.age = max(0, m.age-dt); m.age == 0 {
			m.closing = false
		}
	}
}

// drawn says whether the menu is drawn: open, or fading out.
func (m *gameMenu) drawn() bool { return m.open || m.closing }

// shown gives how far the menu has faded in: 0 is not at all, 1 is whole.
func (m *gameMenu) shown() float32 {
	if m.age >= menuFade {
		return 1
	}
	return float32(max(0, m.age/menuFade))
}

// menuLayer is the picture the game menu is drawn into while it fades,
// and drawn from onto the screen at the fade's opacity.
type menuLayer struct {
	tex  rl.RenderTexture2D
	w, h int32
}

// faded draws what draw draws at an opacity from 0 to 1. Whole, it draws
// straight onto the screen. Otherwise it draws into the layer and lays the
// layer over the screen. The layer keeps its colours premultiplied, so
// soft edges and the dark cover blend as they do on the screen.
func (l *menuLayer) faded(share float32, draw func()) {
	if share >= 1 {
		draw()
		return
	}
	if share <= 0 {
		return
	}
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	if w <= 0 || h <= 0 {
		return
	}
	if l.w != w || l.h != h || !rl.IsRenderTextureValid(l.tex) {
		l.unload()
		l.tex, l.w, l.h = rl.LoadRenderTexture(w, h), w, h
	}
	rl.DrawRenderBatchActive()
	rl.BeginTextureMode(l.tex)
	rl.ClearBackground(rl.Blank)
	rl.SetBlendFactorsSeparate(rl.SrcAlpha, rl.OneMinusSrcAlpha, rl.One, rl.OneMinusSrcAlpha, rl.FuncAdd, rl.FuncAdd)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	draw()
	rl.EndBlendMode()
	rl.EndTextureMode()
	a := uint8(share*255 + 0.5)
	rl.BeginBlendMode(rl.BlendAlphaPremultiply)
	// A picture drawn into a texture is upside down.
	rl.DrawTexturePro(l.tex.Texture, rl.NewRectangle(0, 0, float32(w), -float32(h)), rl.NewRectangle(0, 0, float32(w), float32(h)), rl.Vector2{}, 0, rl.Color{R: a, G: a, B: a, A: a})
	rl.EndBlendMode()
}

// unload gives back the layer's picture.
func (l *menuLayer) unload() {
	if l.w > 0 {
		rl.UnloadRenderTexture(l.tex)
	}
	l.tex, l.w, l.h = rl.RenderTexture2D{}, 0, 0
}
