package main

import (
	"fmt"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// Worlds and the world's name, in the new look (issue #92 phase 4; see
// "Worlds" in docs/ui.md).

// The sizes of Worlds, in design units, from the design.
const (
	worldCardW   = 232
	worldCardH   = 236
	worldCardGap = 16
	worldPicH    = 122
	detailH      = 168
	worldsTop    = 132
)

// worldColumns gives how many cards a row holds in a content this wide:
// at least two; the cards keep their size and the spare width is margin.
func worldColumns(w float32) int {
	return max(2, int((w+worldCardGap)/(worldCardW+worldCardGap)))
}

// worldCards gives how many cards Worlds has: the worlds, and New world.
func (u *ui) worldCards() int { return len(u.worlds) + 1 }

// worldFocus gives the card the keys are on: the chosen world's, unless
// they were moved to New world.
func (u *ui) worldFocus() int {
	if u.onNewWorld {
		return len(u.worlds)
	}
	for i, w := range u.worlds {
		if w.ID == u.world {
			return i
		}
	}
	return 0
}

// moveWorld moves the keys a card left or right: onto a world chooses it,
// as a press does; onto New world only points at it.
func (u *ui) moveWorld(by int) {
	to := min(max(u.worldFocus()+by, 0), u.worldCards()-1)
	if to == len(u.worlds) {
		u.onNewWorld = true
		return
	}
	u.onNewWorld = false
	u.chooseWorld(u.worlds[to].ID)
}

// newWorld opens the name screen for a new world. The first one a player
// makes is the first of the list, which is there already: it only gets its
// name.
func (u *ui) newWorld() {
	u.starting = u.noWorld()
	u.renaming, u.wname.text = u.starting, ""
	u.say("", false)
	u.openWorldName()
}

// renameWorld opens the name screen for the chosen world.
func (u *ui) renameWorld() {
	u.starting = false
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

// drawWorlds draws Worlds: a card for each world and New world, and the
// details of the chosen world with what can be done with it.
func (u *ui) drawWorlds(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	open := u.worldOpen()
	line := "Choose the world that Play and Host a game open."
	if open {
		line = "Close the game and stop the server to choose another world."
	}
	u.pageHead(x, w, "Your worlds", line)
	if !u.removing {
		switch {
		case rl.IsKeyPressed(rl.KeyLeft):
			k.DropFocus()
			u.moveWorld(-1)
		case rl.IsKeyPressed(rl.KeyRight):
			k.DropFocus()
			u.moveWorld(1)
		}
	}

	// The cards: one row at 720 tall, so a row shows the cards around the
	// one the keys are on.
	cols := worldColumns(w)
	rows := max(1, int((k.H()-worldsTop-detailH-16-56+worldCardGap)/(worldCardH+worldCardGap)))
	per := cols * rows
	first := listStart(u.worldFocus(), per, u.worldCards())
	if u.worldCards() > per {
		more := fmt.Sprintf("%d–%d of %d · Left and Right show more", first+1, min(first+per, u.worldCards()), u.worldCards())
		k.Label(x+w-k.Measure(more, kit.Small, kit.Plain), 92, more, kit.Small, kit.Plain, slate.Dim)
	}
	now := time.Now()
	for i := first; i < u.worldCards() && i < first+per; i++ {
		n := i - first
		r := kit.Rect{X: x + float32(n%cols)*(worldCardW+worldCardGap), Y: worldsTop + float32(n/cols)*(worldCardH+worldCardGap), W: worldCardW, H: worldCardH}
		if i == len(u.worlds) {
			u.newWorldCard(r, !open && len(u.worlds) < worldsMax)
			continue
		}
		u.worldCardAt(r, i, now, !open)
	}

	// The chosen world.
	dy := worldsTop + float32(rows)*(worldCardH+worldCardGap)
	bar := kit.Rect{X: x, Y: dy, W: w, H: detailH}
	k.Box(bar, slate.Panel, slate.Edge, kit.BorderWidth)
	k.Label(x+24, dy+24, "CHOSEN WORLD", kit.Small, kit.Strong, slate.Gold)
	k.Label(x+24, dy+44, u.named(u.world), kit.Title, kit.Strong, slate.Text)
	copies := len(backups(worldHome(u.dir, u.world)))
	facts := playedWords(lastPlayed(u.dir, u.world), now) + fmt.Sprintf(" · %d backups", copies)
	if copies == 1 {
		facts = playedWords(lastPlayed(u.dir, u.world), now) + " · 1 backup"
	}
	k.Label(x+24, dy+90, facts, kit.Body, kit.Plain, slate.Dim)
	bx := x + w - 24
	if u.removing {
		ask := "Remove " + u.named(u.world) + " from the list? Its files are kept, under worlds/removed, so it can come back."
		k.Lines(x+24, dy+124, w/2, ask, kit.Small, kit.Strong, slate.Text)
		if k.Button(kit.Rect{X: bx - 200, Y: dy + 24, W: 200, H: 56}, "YES, REMOVE IT", kit.Destructive, true) {
			u.dropWorld()
		}
		if k.Button(kit.Rect{X: bx - 200 - 12 - 120, Y: dy + 24, W: 120, H: 56}, "NO", kit.Quiet, true) {
			u.removing = false
		}
		return
	}
	note := "Removing a world takes it off this list. Its files are kept, so it can come back."
	if u.world == firstWorld {
		note = "Your first world stays on the list. Rename it if you like."
	}
	k.Lines(x+24, dy+124, w/2, note, kit.Small, kit.Plain, slate.Dim)
	if k.Button(kit.Rect{X: bx - 92, Y: dy + 24, W: 92, H: 56}, "BACKUPS", kit.Quiet, true) {
		u.showBackups(u.world)
	}
	if k.Button(kit.Rect{X: bx - 92 - 12 - 116, Y: dy + 24, W: 116, H: 56}, "RENAME", kit.Quiet, true) {
		u.renameWorld()
		return
	}
	label, can := u.playLabel(s)
	if label != "PLAY" {
		label = "PLAY"
	}
	play := kit.Rect{X: bx - 92 - 12 - 116 - 12 - 128, Y: dy + 24, W: 128, H: 56}
	newFocused := u.onNewWorld && !open && len(u.worlds) < worldsMax
	if k.BigButton(play, label, kit.IconPlay, can) || (enter && can && !k.Keys() && !u.onNewWorld) {
		u.alone()
	}
	if enter && newFocused && !k.Keys() {
		u.newWorld()
		return
	}
	if k.Button(kit.Rect{X: bx - 220, Y: dy + 92, W: 220, H: kit.ButtonHeight}, "REMOVE…", kit.Destructive, !open && u.world != firstWorld) {
		u.say("", false)
		u.removing = true
	}
}

// worldCardAt draws a world's card, and chooses it when pressed.
func (u *ui) worldCardAt(r kit.Rect, i int, now time.Time, can bool) {
	k := u.kit
	w := u.worlds[i]
	chosen := w.ID == u.world
	used, over := k.Pressed(r, can)
	edge, width := slate.Edge, float32(kit.BorderWidth)
	switch {
	case chosen:
		edge, width = slate.Gold, kit.SelectWidth
	case over:
		edge = slate.Gold
	}
	k.Box(r, slate.Panel, edge, width)
	k.Picture(kit.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: worldPicH}, u.worldTexture(w.ID))
	k.Label(r.X+16, r.Y+worldPicH+16, w.Name, kit.Heading, kit.Strong, slate.Text)
	k.Label(r.X+16, r.Y+worldPicH+44, playedWords(lastPlayed(u.dir, w.ID), now), kit.Small, kit.Plain, slate.Dim)
	if chosen {
		k.Tag(r.X+16, r.Y+worldPicH+70, "CHOSEN", slate.Active, slate.Gold)
	} else if can {
		k.Label(r.X+16, r.Y+worldPicH+74, "Press to choose", kit.Small, kit.Plain, slate.Dim)
	}
	if used {
		u.onNewWorld = false
		u.chooseWorld(w.ID)
	}
}

// newWorldCard draws New world: a dashed card that opens the name screen.
func (u *ui) newWorldCard(r kit.Rect, can bool) {
	k := u.kit
	used, over := k.Pressed(r, can)
	edge := slate.Edge
	if over || (u.onNewWorld && can) {
		edge = slate.Gold
	}
	if !can {
		edge = slate.Dim
	}
	u.dashed(r, edge)
	ink := slate.Gold
	if !can {
		ink = slate.Dim
	}
	k.Box(kit.Rect{X: r.X + r.W/2 - 16, Y: r.Y + 92, W: 32, H: 6}, ink, ink, 0) // the plus
	k.Box(kit.Rect{X: r.X + r.W/2 - 3, Y: r.Y + 79, W: 6, H: 32}, ink, ink, 0)
	word := "New world"
	k.Label(r.X+(r.W-k.Measure(word, kit.Heading, kit.Strong))/2, r.Y+132, word, kit.Heading, kit.Strong, slate.Text)
	used2 := fmt.Sprintf("%d of %d worlds used", len(u.worlds), worldsMax)
	k.Label(r.X+(r.W-k.Measure(used2, kit.Small, kit.Plain))/2, r.Y+160, used2, kit.Small, kit.Plain, slate.Dim)
	if used {
		u.newWorld()
	}
}

// dashed draws the dashed edge of a box.
func (u *ui) dashed(r kit.Rect, c rl.Color) {
	sc := u.kit.Scale()
	const dash, gap = 8, 6
	for x := r.X; x < r.X+r.W; x += dash + gap {
		l := min(dash, r.X+r.W-x)
		rl.DrawRectangleRec(rl.NewRectangle(x*sc, r.Y*sc, l*sc, sc), c)
		rl.DrawRectangleRec(rl.NewRectangle(x*sc, (r.Y+r.H-1)*sc, l*sc, sc), c)
	}
	for y := r.Y; y < r.Y+r.H; y += dash + gap {
		l := min(dash, r.Y+r.H-y)
		rl.DrawRectangleRec(rl.NewRectangle(r.X*sc, y*sc, sc, l*sc), c)
		rl.DrawRectangleRec(rl.NewRectangle((r.X+r.W-1)*sc, y*sc, sc, l*sc), c)
	}
}

// drawWorldName draws the name screen of a world: a new one, or a new
// name for the chosen one.
func (u *ui) drawWorldName(enter bool) {
	k := u.kit
	x, w := u.content()
	opened := u.nameOpened
	u.nameOpened = false
	card := kit.Rect{X: x + (w-nameCardW)/2, Y: max(140, (k.H()-nameCardH)/2), W: nameCardW, H: nameCardH}
	k.Box(card, slate.Panel, slate.Edge, kit.BorderWidth)
	title, ask, button := "A new world", "It is made the first time it is played, and chosen.", "MAKE IT"
	switch {
	case u.starting:
		title, ask = "Your first world", "What is it called? You can change it later."
	case u.renaming:
		title, ask, button = "Rename "+u.named(u.world), "The world and its backups keep their place.", "RENAME"
	}
	k.Label(card.X+32, card.Y+28, title, kit.Title, kit.Strong, slate.Gold)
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
	if u.starting {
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
