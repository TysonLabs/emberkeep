package main

import (
	"fmt"
	"strings"
	"time"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/logfile"
)

// Settings and a world's backups, in the new look (issue #92 phase 5; see
// "Settings" in docs/ui.md).

// tab is a part of Settings.
type tab int

const (
	tabPlayer tab = iota // the player's name
	tabFiles             // where the game is kept, the check and the logs
)

// The sizes of Settings, in design units, from the design.
const (
	tabTop    = 128
	tabH      = 44
	panelTop  = 188
	settingRw = 80 // one row of the panel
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

// drawSettings draws Settings: its tabs and the open one.
func (u *ui) drawSettings(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	u.pageHead(x, w, "Settings", "Changes are kept as you make them.")
	tx := x
	for _, t := range []struct {
		at   tab
		name string
	}{{tabPlayer, "Player"}, {tabFiles, "Files and logs"}} {
		tw := k.Measure(t.name, kit.Heading, kit.Strong) + 32
		r := kit.Rect{X: tx, Y: tabTop, W: tw, H: tabH}
		if k.Choice(r, t.name, kit.Quiet, false) && u.tab != t.at {
			u.openSettings(t.at)
		}
		if u.tab == t.at {
			k.Box(r, kit.PanelActive, kit.Gold, kit.SelectWidth)
			k.LabelIn(r, t.name, kit.Heading, kit.Strong, kit.Text)
		}
		tx += tw + 8
	}
	panel := kit.Rect{X: x, Y: panelTop, W: w, H: max(4*settingRw+32, k.H()-panelTop-56)}
	k.Box(panel, kit.Panel, kit.Border, kit.BorderWidth)
	if u.tab == tabPlayer {
		u.playerTab(panel)
		return
	}
	u.filesTab(panel, s, enter)
}

// playerTab draws the player's settings: the name, which the name card
// changes.
func (u *ui) playerTab(p kit.Rect) {
	k := u.kit
	x, y := p.X+24, p.Y+24
	k.Label(x, y, "Your name", kit.Heading, kit.Strong, kit.Text)
	k.Label(x, y+28, "What other players see. 1 to 24 letters, digits, spaces, - or _.", kit.Small, kit.Plain, kit.TextDim)
	bx := p.X + p.W - 24
	if k.Button(kit.Rect{X: bx - 132, Y: y - 4, W: 132, H: kit.ButtonHeight}, "CHANGE", kit.Quiet, true) {
		u.openName()
		return
	}
	nw := k.Measure(u.name.text, kit.Title, kit.Display)
	k.Label(bx-132-24-nw, y+4, u.name.text, kit.Title, kit.Display, kit.Gold)
	k.Rule(x, y+settingRw-24, p.W-48)
	k.Label(x, y+settingRw, "More settings", kit.Heading, kit.Strong, kit.Text)
	k.Lines(x, y+settingRw+28, p.W-48, "Controls, sound and the size of the menus are set in the game's own settings for now.", kit.Small, kit.Plain, kit.TextDim)
}

// filesTab draws where the game's files are kept, the check of the files
// and the logs.
func (u *ui) filesTab(p kit.Rect, s status, enter bool) {
	k := u.kit
	x, y, bx := p.X+24, p.Y+24, p.X+p.W-24
	idle := u.game == nil && u.srv == nil && (s.stage == ready || s.stage == failed)
	k.Label(x, y, "THE GAME'S FILES", kit.Small, kit.Strong, kit.Gold)
	kept := u.f.store.Dir
	for k.Measure(kept, kit.Body, kit.Plain) > p.W-48-420 && len(kept) > 4 {
		kept = "…" + kept[4:] // the end of a long path is what is shown
	}
	k.Label(x, y+22, kept, kit.Body, kit.Plain, kit.Text)
	k.Lines(x, y+50, p.W-48-420, u.about(time.Now()), kit.Small, kit.Plain, kit.TextDim)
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
	k.Label(x, row-14, note, kit.Small, kit.Plain, kit.TextDim)
	if u.msg != "" {
		ink := kit.TextDim
		if u.msgBad {
			ink = kit.Danger
		}
		k.Lines(x, row+6, p.W-48, u.msg, kit.Small, kit.Strong, ink)
		row += 24
	}
	k.Rule(x, row+14, p.W-48)
	row += 34
	k.Label(x, row, "UPDATES AND REPAIR", kit.Small, kit.Strong, kit.Gold)
	k.Label(x, row+24, "Looks for a newer version, or repairs damaged files.", kit.Small, kit.Plain, kit.TextDim)
	if k.Button(kit.Rect{X: bx - 172, Y: row - 4, W: 172, H: kit.ButtonHeight}, "CHECK FILES", kit.Quiet, idle) {
		llog.Printf("a check of the files was asked for")
		u.f.again()
		u.goTo(spotHome) // Home shows how the check goes
		return
	}
	if k.Button(kit.Rect{X: bx - 172 - 12 - 220, Y: row - 4, W: 220, H: kit.ButtonHeight}, "CHECK FOR UPDATES", kit.Quiet, s.stage == ready || s.stage == failed) {
		u.checkNow()
	}
	k.Rule(x, row+70, p.W-48)
	row += 92
	k.Label(x, row, "LOGS", kit.Small, kit.Strong, kit.Gold)
	k.Label(x, row+24, "What the game, the server and the launcher did. Send these if you are asked for them.", kit.Small, kit.Plain, kit.TextDim)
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
func (u *ui) drawBackups() {
	k := u.kit
	x, w := u.content()
	u.pageHead(x, w, "Backups of "+u.named(u.backOf), "A copy is made by itself before a new version opens the world.")
	panel := kit.Rect{X: x, Y: tabTop, W: w, H: max(300, k.H()-tabTop-56-kit.ButtonHeight-24)}
	k.Box(panel, kit.Panel, kit.Border, kit.BorderWidth)
	bottom := panel.Y + panel.H + 16
	if u.restoring != "" {
		k.Label(x+24, panel.Y+24, "PUT A COPY BACK", kit.Small, kit.Strong, kit.Gold)
		k.Lines(x+24, panel.Y+48, w-48, "Put back the world of "+describe(u.restoring, time.Local)+"? The world as it is now is copied first, so you can undo this.", kit.Body, kit.Plain, kit.Text)
		if k.Button(kit.Rect{X: x + 24, Y: panel.Y + 120, W: 220, H: kit.ButtonHeight}, "YES, PUT IT BACK", kit.Primary, true) {
			u.restore()
		}
		if k.Button(kit.Rect{X: x + 24 + 220 + 12, Y: panel.Y + 120, W: 120, H: kit.ButtonHeight}, "NO", kit.Quiet, true) {
			u.restoring = ""
		}
		return
	}
	list := backups(u.backHome())
	busy := u.worldBusy()
	fits := max(1, int((panel.H-24)/56))
	if len(list) == 0 {
		k.Lines(x+24, panel.Y+24, w-48, "There are no copies yet. BACK UP NOW makes one.", kit.Body, kit.Plain, kit.TextDim)
	}
	for i, name := range list {
		if i == fits {
			break
		}
		ry := panel.Y + 12 + float32(i)*56
		if i > 0 {
			k.Rule(x+24, ry-4, w-48)
		}
		k.Label(x+24, ry+14, describe(name, time.Local), kit.Body, kit.Plain, kit.Text)
		if k.Button(kit.Rect{X: x + w - 24 - 140, Y: ry + 4, W: 140, H: kit.ButtonHeight - 8}, "PUT BACK", kit.Quiet, busy == "") {
			u.say("", false)
			u.restoring = name
		}
	}
	hint, bad := u.msg, u.msgBad
	if hint == "" {
		switch {
		case busy != "" && len(list) > 0:
			hint = busy + " Then a copy can be put back."
		case len(list) > fits:
			hint = fmt.Sprintf("%d older copies are in the folder.", len(list)-fits)
		}
	}
	ink := kit.TextDim
	if bad {
		ink = kit.Danger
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
	k.Lines(x+2*bw+36, bottom+12, w-2*bw-36-132, hint, kit.Small, kit.Strong, ink)
}
