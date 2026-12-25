package main

import (
	"fmt"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/prefs"
	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/logfile"
)

// Settings and a world's backups, in the new look (issue #92 phase 5; see
// "Settings" in docs/ui.md).

// tab is a part of Settings.
type tab int

const (
	tabPlayer tab = iota // what a child changes
	tabGame              // how the game looks when it starts
	tabFiles             // for grown-ups: where the game is kept, the check and the logs
)

// The sizes of Settings, in design units, from the design.
const (
	tabTop = bodyTop
)

// openSettings opens Settings at a tab.
func (u *ui) openSettings(t tab) {
	u.say("", false)
	u.closeMove()
	u.tab = t
	u.show(atFiles)
}

// closeMove puts away the new-folder row and the system's window for a
// folder, if it is open: its answer would otherwise fill the path later.
func (u *ui) closeMove() {
	u.moving, u.path.text = false, ""
	if u.picker != nil {
		u.picker.close()
		u.picker = nil
	}
}

// startMove opens the row where a new folder for the game is typed.
func (u *ui) startMove() {
	u.say("", false)
	u.moving = true
	u.folder = kit.Field{Label: "The new folder", Text: u.path.text, Max: u.path.max}
	u.folder.Focus()
}

// keepPrefs says where the game keeps its settings, and reads them.
func (u *ui) keepPrefs(path string) {
	u.prefsPath = path
	u.prefs = prefs.Load(path)
}

// followPrefs reads the game's settings again when a game has ended: they
// may have been changed in it.
func (u *ui) followPrefs() {
	switch {
	case u.game != nil:
		u.prefsOld = true
	case u.prefsOld:
		u.prefsOld = false
		u.prefs = prefs.Load(u.prefsPath)
	}
}

// changePref keeps one choice of the game's settings, or says that it
// could not be kept and shows what is there.
func (u *ui) changePref(err error) {
	u.say("", false)
	if err != nil {
		llog.Printf("a setting of the game could not be kept: %v", err)
		u.say("That could not be saved. Try again.", true)
	}
	u.prefs = prefs.Load(u.prefsPath)
}

// drawSettings draws Settings: what a child changes, and on the
// grown-ups' tab the files and the logs.
func (u *ui) drawSettings(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	names := []string{"For you", "Game", "Grown-ups"}
	tw := u.tabsWidth(names)
	line := "Changes are kept as you make them."
	if u.game != nil {
		switch u.tab {
		case tabPlayer:
			line = "Close the game to change the volume or the text size."
		case tabGame:
			line = "Close the game to change these."
		}
	}
	msg, bad := u.msg, u.msgBad
	if u.tab == tabFiles {
		// The files' messages can be long: they have their own place.
		line, u.msg = "The game's files, and what to send when you ask for help.", ""
	}
	u.pageHead(x, w-tw-20, "Settings", line)
	u.msg, u.msgBad = msg, bad
	if at := tab(u.tabs(x+w-tw, pageTop+2, names, int(u.tab))); at != u.tab {
		u.openSettings(at)
	}
	panel := kit.Rect{X: x, Y: bodyTop, W: w, H: min(k.H()-bodyTop-pageFoot, 500)}
	k.Card(panel)
	switch u.tab {
	case tabPlayer:
		u.playerTab(panel)
	case tabGame:
		u.gameTab(panel)
	default:
		u.filesTab(panel, s, enter)
	}
}

// settingPad is the room at each side of a row of Settings.
const settingPad = 24

// settingRow draws the name of a row and its line at the left, with a rule
// over every row but the first, and gives the row's middle.
func (u *ui) settingRow(p kit.Rect, y, h float32, title, line string) (mid float32) {
	k, x := u.kit, p.X+settingPad
	if y > p.Y+8 {
		k.Rule(x, y, p.W-2*settingPad)
	}
	mid = y + h/2
	k.Label(x, mid-22, title, kit.Heading, kit.Strong, slate.Text)
	k.Label(x, mid+4, line, kit.Body, kit.Plain, slate.Dim)
	return mid
}

// choiceRow draws the buttons of a row, which end at right, with the chosen
// one in gold. It gives the one pressed, or the chosen one.
func (u *ui) choiceRow(right, mid float32, names []string, chosen int, idle bool) int {
	k := u.kit
	const gap = 8
	picked, x := chosen, right+gap
	for _, n := range names {
		x -= k.Measure(n, kit.Heading, kit.Strong) + 28 + gap
	}
	for i, n := range names { // left to right, as Tab goes
		r := kit.Rect{X: x, Y: mid - 22, W: k.Measure(n, kit.Heading, kit.Strong) + 28, H: 44}
		used, over, ringed := k.Part(r, idle)
		body, edge, ink := slate.Raised, slate.Edge, slate.Text
		switch {
		case i == chosen:
			body, edge = slate.Active, slate.Gold
		case over:
			body = slate.Hover
		}
		if !idle {
			ink = slate.Dim
		}
		k.Box(r, body, edge, kit.BorderWidth)
		k.LabelIn(r, n, kit.Heading, kit.Strong, ink)
		if ringed {
			k.Ring(r)
		}
		if used {
			picked = i
		}
		x += r.W + gap
	}
	return picked
}

// gameChoice is a row of the Game tab: a choice of the game's settings.
type gameChoice struct {
	title, line string
	names       []string
	get         func(prefs.Prefs) int
	set         func(path string, i int) error
}

// second gives 1, the second button, for a choice that is on.
func second(on bool) int {
	if on {
		return 1
	}
	return 0
}

// gameChoices are the rows of the Game tab. The game's own Settings has
// the finer ones.
var gameChoices = []gameChoice{
	{"Display", "F11 switches it in the game.", []string{"Full screen", "Window"},
		func(p prefs.Prefs) int { return second(p.Windowed) },
		func(path string, i int) error { return prefs.SetWindowed(path, i == 1) }},
	{"Detail", "Pick a lower one if the game is slow.", prefs.DetailNames,
		func(p prefs.Prefs) int { return p.Detail }, prefs.SetDetail},
	{"Effects", "Dust and sparks when hits land.", prefs.EffectsNames,
		func(p prefs.Prefs) int { return p.Effects }, prefs.SetEffects},
	{"Camera view", "V switches it in the game.", []string{"First person", "Third person"},
		func(p prefs.Prefs) int { return second(p.ThirdPerson) },
		func(path string, i int) error { return prefs.SetThirdPerson(path, i == 1) }},
	{"Reduced motion", "Less shaking and swaying.", []string{"Off", "On"},
		func(p prefs.Prefs) int { return second(p.ReducedMotion) },
		func(path string, i int) error { return prefs.SetReducedMotion(path, i == 1) }},
}

// gameTab draws how the game looks when it starts. It rests while the game
// runs, which writes the same file.
func (u *ui) gameTab(p kit.Rect) {
	h := (p.H - 16) / float32(len(gameChoices))
	for i, c := range gameChoices {
		mid := u.settingRow(p, p.Y+8+float32(i)*h, h, c.title, c.line)
		was := c.get(u.prefs)
		if to := u.choiceRow(p.X+p.W-settingPad, mid, c.names, was, u.game == nil); to != was {
			u.changePref(c.set(u.prefsPath, to))
		}
	}
}

// playerTab draws what a child changes: the picture, the name, the volume,
// and the size of the words.
func (u *ui) playerTab(p kit.Rect) {
	k := u.kit
	const avatar = 68
	right := p.X + p.W - settingPad
	top := float32(avatar + 24)
	row := (p.H - 16 - top) / 3
	idle := u.game == nil
	name := func(i int, title, line string) (mid float32) {
		if i == 0 {
			return u.settingRow(p, p.Y+8, top, title, line)
		}
		return u.settingRow(p, p.Y+8+top+float32(i-1)*row, row, title, line)
	}

	mid := name(0, "Your keeper", "Pick a picture.")
	if at := u.avatarRow(right-avatarRowW(avatar), mid-avatar/2, avatar, u.avatar, u.name.text); at != u.avatar {
		was := u.avatar
		u.avatar = at
		if !u.remember() {
			u.avatar = was
			u.say("That could not be saved. Try again.", true)
		}
	}

	mid = name(1, "Your name", "Friends see it over your head.")
	if k.Button(kit.Rect{X: right - 116, Y: mid - 22, W: 116, H: 44}, "CHANGE", kit.Quiet, true) {
		u.openName()
		return
	}
	shown := u.clip(u.name.text, p.W*0.36, kit.Dialog, kit.Strong)
	k.Label(right-116-20-k.Measure(shown, kit.Dialog, kit.Strong), mid-12, shown, kit.Dialog, kit.Strong, slate.Gold)

	mid = name(2, "Volume", "How loud the game is.")
	const step = 0.05
	bar := kit.Rect{X: right - 320, Y: mid - 22, W: 250, H: 44}
	share := float32(u.prefs.Volume) / 100
	_, _, ringed := k.Part(bar, idle)
	now := k.Slider(bar, share, step, idle, ringed)
	if ringed {
		switch {
		case rl.IsKeyPressed(rl.KeyRight):
			now = kit.Slide(share, step, 1)
		case rl.IsKeyPressed(rl.KeyLeft):
			now = kit.Slide(share, step, -1)
		}
	}
	if now != share {
		u.prefs.Volume, u.loud = int(now*100+0.5), true
	}
	if u.loud && !rl.IsMouseButtonDown(rl.MouseButtonLeft) { // kept once, when it is let go
		u.keepVolume()
	}
	pct := fmt.Sprintf("%d%%", u.prefs.Volume)
	k.Label(right-k.Measure(pct, kit.Heading, kit.Strong), mid-10, pct, kit.Heading, kit.Strong, slate.Text)

	line := "How big the words are."
	sw, sh := rl.GetScreenWidth(), rl.GetScreenHeight()
	if u.prefs.Size > prefs.Auto && kit.AutoScale(sw, sh, prefs.SizeOffsets[u.prefs.Size]) == kit.AutoScale(sw, sh, 0) {
		line = "Bigger words need a bigger window."
	}
	mid = name(3, "Text size", line)
	if i := u.choiceRow(right, mid, prefs.SizeNames[:], u.prefs.Size, idle); i != u.prefs.Size {
		u.changePref(prefs.SetSize(u.prefsPath, i))
	}
}

// keepVolume keeps the volume the slider was moved to.
func (u *ui) keepVolume() {
	u.loud = false
	u.changePref(prefs.SetVolume(u.prefsPath, u.prefs.Volume))
}

// filesTab draws where the game's files are kept, the check of the files
// and the logs.
func (u *ui) filesTab(p kit.Rect, s status, enter bool) {
	k := u.kit
	x, y, bx := p.X+24, p.Y+24, p.X+p.W-24
	idle := u.game == nil && u.srv == nil && (s.stage == ready || s.stage == failed)
	u.caps(x, y, "THE GAME'S FILES")
	kept := u.f.store.Dir
	for k.Measure(kept, kit.Body, kit.Plain) > p.W-48-364 && len(kept) > 4 {
		kept = "…" + kept[4:] // the end of a long path is what is shown
	}
	k.Label(x, y+22, kept, kit.Body, kit.Plain, slate.Text)
	k.Lines(x, y+50, p.W-48-364, u.about(time.Now()), kit.Small, kit.Plain, slate.Dim)
	if k.Button(kit.Rect{X: bx - 172, Y: y - 4, W: 172, H: kit.ButtonHeight}, "CHANGE FOLDER…", kit.Quiet, !u.moving) {
		u.startMove()
	}
	if k.Button(kit.Rect{X: bx - 172 - 12 - 168, Y: y - 4, W: 168, H: kit.ButtonHeight}, "OPEN FOLDER", kit.Quiet, true) {
		u.open(u.f.store.Dir, "The folder could not be opened.", "the game's folder")
	}
	row := y + 96
	if u.moving {
		row = u.moveRow(x, row, p.W-48, idle, enter)
	}
	note := "Your settings, logs and hosted worlds stay in the launcher's folder."
	k.Label(x, row-14, note, kit.Small, kit.Plain, slate.Dim)
	if u.msg != "" {
		ink := slate.Dim
		if u.msgBad {
			ink = kit.Danger
		}
		k.Lines(x, row+6, p.W-48, u.msg, kit.Small, kit.Strong, ink)
		row += 24
	}
	k.Rule(x, row+14, p.W-48)
	row += 34
	u.caps(x, row, "UPDATES AND REPAIR")
	k.Label(x, row+24, "Looks for a newer version, or repairs damaged files.", kit.Small, kit.Plain, slate.Dim)
	if k.Button(kit.Rect{X: bx - 172, Y: row - 4, W: 172, H: kit.ButtonHeight}, "CHECK FILES", kit.Quiet, idle) {
		llog.Printf("a check of the files was asked for")
		u.say("", false) // a look under way is not answered any more
		u.f.again()
		u.goTo(spotHome) // Home shows how the check goes
		return
	}
	if k.Button(kit.Rect{X: bx - 172 - 12 - 220, Y: row - 4, W: 220, H: kit.ButtonHeight}, "CHECK FOR UPDATES", kit.Quiet, s.stage == ready || s.stage == failed) {
		u.checkNow()
	}
	k.Rule(x, row+70, p.W-48)
	row += 92
	u.caps(x, row, "LOGS")
	k.Label(x, row+24, "What the game, the server and the launcher did. Send these if you are asked for them.", kit.Small, kit.Plain, slate.Dim)
	if k.Button(kit.Rect{X: bx - 172, Y: row - 4, W: 172, H: kit.ButtonHeight}, "OPEN LOGS", kit.Quiet, true) {
		u.open(logfile.Dir(u.dir), "The logs are in "+logfile.Dir(u.dir), "the logs folder")
	}
}

// moveRow draws the row where the new folder of the game is typed or
// chosen, and gives where the rows under it start.
func (u *ui) moveRow(x, y, w float32, idle, enter bool) float32 {
	k := u.kit
	bw := float32(120)
	field := kit.Rect{X: x, Y: y, W: w - 3*(bw+12), H: kit.FieldHeight}
	u.syncFolder()
	entered := k.Field(field, &u.folder)
	u.path.text = u.folder.Text
	if k.Button(kit.Rect{X: x + w - bw, Y: y, W: bw, H: kit.ButtonHeight}, "CANCEL", kit.Quiet, true) {
		u.closeMove()
		u.say("", false)
		return y + kit.FieldHeight + 40
	}
	can := idle && u.picker == nil && strings.TrimSpace(u.folder.Text) != ""
	if k.Button(kit.Rect{X: x + w - 2*bw - 12, Y: y, W: bw, H: kit.ButtonHeight}, "MOVE", kit.Primary, can) || (can && (entered || (enter && !k.Keys()))) {
		u.moveTo()
		if u.path.text == "" { // moved
			u.moving = false
		}
	}
	if k.Button(kit.Rect{X: x + w - 3*bw - 24, Y: y, W: bw, H: kit.ButtonHeight}, "CHOOSE…", kit.Quiet, u.picker == nil) {
		u.choose()
	}
	return y + kit.FieldHeight + 40
}

// syncFolder shows in the field a folder the window for choosing one
// put in the path: the field and the path are otherwise the same.
func (u *ui) syncFolder() {
	if u.path.text != u.folder.Text {
		u.folder.Text = u.path.text
	}
}

// open shows a folder, or says what went wrong.
func (u *ui) open(dir, failed, what string) {
	if err := openFolder(dir); err != nil {
		llog.Printf("%s could not be shown: %v", what, err)
		u.say(failed, !strings.HasPrefix(failed, "The logs are in"))
	}
}

// drawBackups draws the copies of a world, each of which can be put back.
func (u *ui) drawBackups(enter bool) {
	k := u.kit
	x, w := u.content()
	u.pageHead(x, w, "Backups of "+u.named(u.backOf), "A copy is made by itself before a new version opens the world.")
	panel := kit.Rect{X: x, Y: tabTop, W: w, H: max(300, k.H()-tabTop-56-kit.ButtonHeight-24)}
	k.Box(panel, slate.Panel, slate.Edge, kit.BorderWidth)
	bottom := panel.Y + panel.H + 16
	if u.restoring != "" {
		u.caps(x+24, panel.Y+24, "PUT A COPY BACK")
		k.Lines(x+24, panel.Y+48, w-48, "Put back the world of "+describe(u.restoring, time.Local)+"? The world as it is now is copied first, so you can undo this.", kit.Body, kit.Plain, slate.Text)
		// NO is the default: it comes first, and Enter is NO.
		if k.Button(kit.Rect{X: x + 24, Y: panel.Y + 120, W: 140, H: kit.ButtonHeight}, "NO", kit.Primary, true) || (enter && !k.Keys()) {
			u.restoring = ""
			u.dropFocus()
			return
		}
		if k.Button(kit.Rect{X: x + 24 + 140 + 12, Y: panel.Y + 120, W: 220, H: kit.ButtonHeight}, "YES, PUT IT BACK", kit.Quiet, true) {
			u.restore()
		}
		return
	}
	list := backups(u.backHome())
	busy := u.worldBusy()
	fits := max(1, int((panel.H-24)/56))
	if len(list) == 0 {
		k.Lines(x+24, panel.Y+24, w-48, "There are no copies yet. BACK UP NOW makes one.", kit.Body, kit.Plain, slate.Dim)
	}
	for i, name := range list {
		if i == fits {
			break
		}
		ry := panel.Y + 12 + float32(i)*56
		if i > 0 {
			k.Rule(x+24, ry-4, w-48)
		}
		k.Label(x+24, ry+14, describe(name, time.Local), kit.Body, kit.Plain, slate.Text)
		if k.Button(kit.Rect{X: x + w - 24 - 140, Y: ry + 4, W: 140, H: kit.ButtonHeight - 8}, "PUT BACK", kit.Quiet, busy == "") {
			u.say("", false)
			u.restoring = name
			u.dropFocus()
		}
	}
	hint := "" // what last happened is under the title
	switch {
	case busy != "" && len(list) > 0:
		hint = busy + " Then a copy can be put back."
	case len(list) > fits:
		hint = fmt.Sprintf("%d older copies are in the folder.", len(list)-fits)
	}
	bw := float32(172)
	if k.Button(kit.Rect{X: x, Y: bottom, W: bw, H: kit.ButtonHeight}, "BACK UP NOW", kit.Quiet, true) {
		u.backUpNow()
	}
	if k.Button(kit.Rect{X: x + bw + 12, Y: bottom, W: bw, H: kit.ButtonHeight}, "OPEN FOLDER", kit.Quiet, true) {
		u.open(backupsDir(u.backHome()), "The folder could not be opened.", "the backups folder")
	}
	if k.Button(kit.Rect{X: x + w - 120, Y: bottom, W: 120, H: kit.ButtonHeight}, "BACK", kit.Quiet, true) {
		u.say("", false)
		u.show(u.backTo)
		return
	}
	k.Lines(x+2*bw+36, bottom+12, w-2*bw-36-132, hint, kit.Small, kit.Strong, slate.Dim)
}
