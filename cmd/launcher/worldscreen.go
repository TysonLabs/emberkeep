package main

import (
	"fmt"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// Worlds and the world's name, in the new look (issue #92 phase 4; see
// "Worlds" in docs/ui.md).

// The sizes of Worlds, in design units.
const (
	worldGap    = 16
	worldColumn = 3
	worldTall   = 300 // the highest a card gets
	worldFoot   = 96  // under a card's picture: its name and PLAY
	drawerW     = 348
	worldNameW  = 480
	worldNameH  = 300
)

// worldRects places a card for each world in a box: three in a row, and a
// second row from the fourth. The list holds six at most, so every world
// is always in view.
func worldRects(box kit.Rect, n int) []kit.Rect {
	return gridRects(box, n, worldColumn, worldTall)
}

// gridRects places n cards in a box, in rows of so many, each at most so
// tall.
func gridRects(box kit.Rect, n, cols int, tall float32) []kit.Rect {
	rows := (n + cols - 1) / cols
	if rows == 0 {
		return nil
	}
	w := (box.W - float32(cols-1)*worldGap) / float32(cols)
	h := min(tall, (box.H-float32(rows-1)*worldGap)/float32(rows))
	out := make([]kit.Rect, n)
	for i := range out {
		out[i] = kit.Rect{X: box.X + float32(i%cols)*(w+worldGap), Y: box.Y + float32(i/cols)*(h+worldGap), W: w, H: h}
	}
	return out
}

// worldAt gives the place of the chosen world in the list.
func (u *ui) worldAt() int {
	for i, w := range u.worlds {
		if w.ID == u.world {
			return i
		}
	}
	return 0
}

// moveWorld chooses the world this many cards further on. It stops at the
// ends.
func (u *ui) moveWorld(by int) {
	if to := u.worldAt() + by; to >= 0 && to < len(u.worlds) {
		u.chooseWorld(u.worlds[to].ID)
	}
}

// playWorld chooses a world and plays it. If it cannot be chosen, because
// another one is open, nothing is played: the open one is another world.
func (u *ui) playWorld(id string) {
	if id != u.world {
		u.chooseWorld(id)
	}
	if id == u.world {
		u.alone()
	}
}

// newWorld opens the name screen for a new world. The first one a player
// makes is the first of the list, which is there already: it only gets its
// name.
func (u *ui) newWorld() {
	u.starting = u.noWorld()
	u.firstFromHome = u.starting && u.at == atHome
	u.renaming, u.wname.text = u.starting, ""
	u.say("", false)
	u.openWorldName()
}

// renameWorld opens the name screen for the chosen world.
func (u *ui) renameWorld() {
	u.starting, u.firstFromHome = false, false
	u.renaming, u.wname.text = true, u.named(u.world)
	u.say("", false)
	u.openWorldName()
}

// openWorldName opens the name screen with the keyboard in its field.
func (u *ui) openWorldName() {
	u.worldCard = kit.Field{Label: "The world's name", Text: u.wname.text, Max: nameMax}
	u.worldCard.Focus()
	u.show(atWorldName)
	u.nameOpened = true
}

// drawWorlds draws Worlds: a card with PLAY for each world, New world at
// the top right, and the drawer for grown-ups.
func (u *ui) drawWorlds(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	open := u.worldOpen()
	line := "Pick a world and press PLAY."
	switch {
	case open:
		line = "Close the game first to play another world."
	case len(u.worlds) >= worldsMax:
		line = "All 6 places are used. A grown-up can remove a world."
	}
	label, can := u.playLabel(s)
	if label == updateLabel {
		line = u.outNow(s.newer)
	} else {
		label = "PLAY" // the longer words do not fit
	}
	const newW, grownW = 176, 130
	u.pageHead(x, w-newW-grownW-32, "Your worlds", line)
	free := !u.drawer // the cards rest while the drawer is open
	if k.Button(kit.Rect{X: x + w - newW, Y: pageTop, W: newW, H: 52}, "+ New world", kit.Quiet, free && !open && len(u.worlds) < worldsMax) {
		u.newWorld()
		return
	}
	if k.Button(kit.Rect{X: x + w - newW - 12 - grownW, Y: pageTop, W: grownW, H: 52}, "Grown-ups", kit.Quiet, free) {
		u.say("", false)
		u.drawer = true
	}
	if free {
		for key, by := range map[int32]int{rl.KeyLeft: -1, rl.KeyRight: 1, rl.KeyUp: -worldColumn, rl.KeyDown: worldColumn} {
			if rl.IsKeyPressed(key) {
				k.DropFocus()
				u.moveWorld(by)
			}
		}
	}
	now := time.Now()
	for i, r := range worldRects(kit.Rect{X: x, Y: bodyTop, W: w, H: k.H() - bodyTop - pageFoot}, len(u.worlds)) {
		if u.worldCardAt(r, u.worlds[i], now, label, free && !open, free && can) {
			return
		}
	}
	if free && enter && can && !k.Keys() {
		u.playWorld(u.world)
	}
	if u.drawer {
		u.drawDrawer(open, enter)
	}
}

// worldCardAt draws a world's card, and reports whether its PLAY, which
// label names, was used.
// A press on the rest of the card chooses the world.
func (u *ui) worldCardAt(r kit.Rect, w world, now time.Time, label string, choose, can bool) bool {
	k := u.kit
	chosen := w.ID == u.world
	play := kit.Rect{X: r.X + r.W - 14 - 92, Y: r.Y + r.H - 14 - 46, W: 92, H: 46}
	can = can && (chosen || choose)
	used, over := k.Pressed(r, choose)
	edge, width := slate.Edge, float32(kit.BorderWidth)
	switch {
	case chosen:
		edge, width = slate.Gold, kit.SelectWidth
	case over:
		edge = slate.Gold
	}
	k.Box(r, slate.Panel, edge, width)
	k.Picture(kit.Rect{X: r.X + 8, Y: r.Y + 8, W: r.W - 16, H: r.H - worldFoot - 8}, u.worldTexture(w.ID))
	y := r.Y + r.H - worldFoot + 10
	k.Label(r.X+14, y, u.clip(w.Name, r.W-28, kit.Heading, kit.Strong), kit.Heading, kit.Strong, slate.Text)
	k.Lines(r.X+14, y+32, play.X-r.X-22, playedWords(u.playedNow(w.ID), now), kit.PillText, kit.Plain, slate.Dim)
	kind := kit.Quiet
	if chosen {
		kind = kit.Primary
	}
	if k.Button(play, label, kind, can) {
		u.playWorld(w.ID)
		return true
	}
	if used {
		u.chooseWorld(w.ID)
	}
	return false
}

// drawDrawer draws the drawer for grown-ups, at the right: what can be
// done with the chosen world besides playing it.
func (u *ui) drawDrawer(open, enter bool) {
	k := u.kit
	sc := k.Scale()
	side := sideWidth(k.W())
	shade := slate.Ground
	shade.A = 0x99
	rl.DrawRectangleRec(rl.NewRectangle(side*sc, 0, (k.W()-side)*sc, k.H()*sc), shade)
	r := kit.Rect{X: k.W() - drawerW - 16, Y: 16, W: drawerW, H: k.H() - 32}
	k.Box(r, slate.Ground, slate.Edge, kit.BorderWidth)
	x, w := r.X+24, r.W-48
	u.caps(x, r.Y+28, "GROWN-UPS")
	if k.TextButton(kit.Rect{X: r.X + r.W - 24 - 72, Y: r.Y + 16, W: 72, H: 40}, "Close", kit.Body, true) {
		u.closeDrawer()
		return
	}
	// The world, and a step to the ones beside it.
	at := u.worldAt()
	y := r.Y + 76
	for _, b := range []struct {
		x    float32
		sign string
		by   int
	}{{x, "‹", -1}, {x + w - 44, "›", 1}} {
		to := at + b.by
		if k.Button(kit.Rect{X: b.x, Y: y, W: 44, H: 44}, b.sign, kit.Quiet, !open && !u.removing && to >= 0 && to < len(u.worlds)) {
			u.moveWorld(b.by)
		}
	}
	name := u.clip(u.named(u.world), w-108, kit.Heading, kit.Strong)
	k.LabelIn(kit.Rect{X: x + 50, Y: y, W: w - 100, H: 44}, name, kit.Heading, kit.Strong, slate.Text)
	y += 58
	copies := len(backups(worldHome(u.dir, u.world)))
	facts := fmt.Sprintf("%d backups", copies)
	if copies == 1 {
		facts = "1 backup"
	}
	k.Label(x, y, playedWords(u.playedNow(u.world), time.Now())+" · "+facts, kit.Small, kit.Plain, slate.Dim)
	y += 30
	if u.removing {
		y += u.lines(x, y, w, "Remove "+u.named(u.world)+" from the list?", kit.Heading, kit.Strong, slate.Text) + 6
		y += k.Lines(x, y, w, "Its files are kept in the folder worlds/removed, so it can come back.", kit.Body, kit.Plain, slate.Dim) + 14
		if k.Button(kit.Rect{X: x, Y: y, W: w, H: 52}, "NO, KEEP IT", kit.Quiet, true) || (enter && !k.Keys()) {
			u.removing = false // the default: Enter keeps it
			u.dropFocus()
			return
		}
		if k.Button(kit.Rect{X: x, Y: y + 64, W: w, H: 52}, "YES, REMOVE IT", kit.Destructive, true) {
			u.dropWorld()
		}
		return
	}
	if k.Button(kit.Rect{X: x, Y: y, W: w, H: 52}, "RENAME", kit.Quiet, true) {
		u.renameWorld()
		return
	}
	if k.Button(kit.Rect{X: x, Y: y + 64, W: w, H: 52}, "BACKUPS", kit.Quiet, true) {
		u.showBackups(u.world)
		return
	}
	y += 146
	k.Rule(x, y, w)
	y += 18
	if k.Button(kit.Rect{X: x, Y: y, W: w, H: 52}, "REMOVE…", kit.Destructive, !open && u.world != firstWorld) {
		u.say("", false)
		u.removing = true
		u.dropFocus()
	}
	note, ink := "The files are kept, so it can come back.", slate.Dim
	switch {
	case u.msg != "":
		note, ink = u.msg, slate.Text
		if u.msgBad {
			ink = kit.Danger
		}
	case u.world == firstWorld:
		note = "The first world always stays. It can get a new name."
	case open:
		note = "Close the game and stop the server first."
	}
	u.lines(x, y+66, w, note, kit.Body, kit.Plain, ink)
}

// closeDrawer puts the drawer away.
func (u *ui) closeDrawer() {
	u.drawer, u.removing = false, false
	u.say("", false)
}

// drawWorldName draws the name screen of a world: a new one, or a new
// name for the chosen one.
func (u *ui) drawWorldName(enter bool) {
	k := u.kit
	x, w := u.content()
	opened := u.nameOpened
	u.nameOpened = false
	card := kit.Rect{X: x + (w-worldNameW)/2, Y: max(140, (k.H()-worldNameH)/2), W: worldNameW, H: worldNameH}
	k.Box(card, slate.Panel, slate.Edge, kit.BorderWidth)
	title, ask, button := "A new world", "What is it called? You can change it later.", "MAKE IT"
	switch {
	case u.starting:
		title, ask = "Your first world", "What is it called? You can change it later."
	case u.renaming:
		title, ask, button = "Rename "+u.named(u.world), "The world and its backups keep their place.", "RENAME"
	}
	k.Label(card.X+32, card.Y+28, u.clip(title, card.W-64, kit.Title, kit.Strong), kit.Title, kit.Strong, slate.Text)
	k.Lines(card.X+32, card.Y+72, card.W-64, ask, kit.Body, kit.Plain, slate.Dim)
	field := kit.Rect{X: card.X + 32, Y: card.Y + 124, W: card.W - 64, H: kit.FieldHeight}
	entered := k.Field(field, &u.worldCard)
	u.wname.text = u.worldCard.Text
	_, ok := worldName(u.worldCard.Text)
	help, ink := "Up to 24 letters", slate.Dim
	if u.msg != "" && u.msgBad {
		help, ink = u.msg, kit.Danger
	}
	k.Label(field.X, field.Y+field.H+8, help, kit.Small, kit.Plain, ink)
	bw := (card.W - 64 - 12) / 2
	bottom := card.Y + card.H - 32 - kit.ButtonHeight
	cancel := k.Button(kit.Rect{X: card.X + 32 + bw + 12, Y: bottom, W: bw, H: kit.ButtonHeight}, "CANCEL", kit.Quiet, true)
	save := k.Button(kit.Rect{X: card.X + 32, Y: bottom, W: bw, H: kit.ButtonHeight}, button, kit.Primary, ok) || (ok && (entered || (enter && !k.Keys())))
	if opened {
		u.worldCard.Focus() // the press that opened the card does nothing on it
		return
	}
	switch {
	case cancel:
		u.leaveWorldName()
	case save:
		u.nameWorld()
	}
}

// leaveWorldName goes back to where the name screen was opened from.
func (u *ui) leaveWorldName() {
	u.say("", false)
	if u.firstFromHome {
		u.show(atHome)
		return
	}
	u.show(atWorlds)
}

// listStart gives the first card shown when a row holds fits of them, so
// that the one the keys are on is in view.
func listStart(selected, fits, cards int) int {
	return max(0, min(selected-fits/2, cards-fits))
}
