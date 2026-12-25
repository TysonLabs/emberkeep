package main

import (
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/loot"
)

// Where the parts of the keeper's loot go (lootpane.go), in design units.

const (
	lootNameTall = 17 // a slot's name, under its tile
	lootPackRow  = 60 // a piece in the pack
	lootRowGap   = 4
	lootWearWide = 64  // its Wear button
	lootFootTall = 20  // the words under a list
	lootDollLow  = 318 // the narrowest the keeper and the slots are
	lootTotal    = 30  // one of the three totals
)

// lootSides are the slots left and right of the keeper, from the top. The
// hands are at the foot, each on its own side.
var lootSides = [2][5]loot.Slot{
	{loot.Helm, loot.Chest, loot.Legs, loot.Boots, loot.MainHand},
	{loot.Amulet, loot.Cape, loot.Gloves, loot.Ring, loot.OffHand},
}

// lootWearLayout is the page of what is worn.
type lootWearLayout struct {
	doll   ui.Rect
	figure ui.Rect
	totals ui.Rect
	tiles  [loot.Slots]ui.Rect // the picture alone; its name is under it
	pack   ui.Rect
	card   ui.Rect    // as high as it may be
	acts   [2]ui.Rect // Wear and the armour stand, under it
}

func layLootWear(room ui.Rect) (l lootWearLayout) {
	dw := lootDollLow + max(0, room.W-848)*0.4
	l.doll = ui.Rect{X: room.X, Y: room.Y, W: dw, H: room.H}
	const pad = 12
	pitch := (room.H - 2*pad) / 5
	side := min(72, pitch-lootNameTall-8)
	for c, slots := range lootSides {
		x := l.doll.X + pad + 4
		if c == 1 {
			x = l.doll.X + l.doll.W - pad - 4 - side
		}
		for i, s := range slots {
			l.tiles[s] = ui.Rect{X: x, Y: l.doll.Y + pad + float32(i)*pitch, W: side, H: side}
		}
	}
	mid := ui.Rect{X: l.doll.X + pad + side + 16, Y: l.doll.Y + pad, W: l.doll.W - 2*(pad+side+16), H: l.doll.H - 2*pad}
	l.totals = ui.Rect{X: mid.X, Y: mid.Y + mid.H - 3*lootTotal, W: mid.W, H: 3 * lootTotal}
	l.figure = ui.Rect{X: mid.X, Y: mid.Y, W: mid.W, H: mid.H - 3*lootTotal - 8}
	l.card, l.pack = lootCardColumn(room, l.doll.X+l.doll.W+rpgGap)
	l.card.H -= ui.MinTarget + 8
	w := (l.card.W - 8) / 2
	for i := range l.acts {
		l.acts[i] = ui.Rect{X: l.card.X + float32(i)*(w+8), Y: room.Y + room.H - ui.MinTarget, W: w, H: ui.MinTarget}
	}
	return l
}

// lootStanding gives the place of a picture w wide and h high in a room: all
// of it, as large as it fits, with its feet on the room's floor.
func lootStanding(in ui.Rect, w, h float32) ui.Rect {
	by := min(in.W/w, in.H/h)
	w, h = w*by, h*by
	return ui.Rect{X: in.X + (in.W-w)/2, Y: in.Y + in.H - h, W: w, H: h}
}

// lootCardColumn gives the card's column at the right of a room, and what is
// left of it from x on.
func lootCardColumn(room ui.Rect, x float32) (card, rest ui.Rect) {
	card = ui.Rect{X: room.X + room.W - lootCardWide, Y: room.Y, W: lootCardWide, H: room.H}
	return card, ui.Rect{X: x, Y: room.Y, W: card.X - rpgGap - x, H: room.H}
}

// lootRows says how many rows of a list fit in a room, and on how many pages
// n of them are. Below them is room for words, and for the pager if there is
// more than one page.
func lootRows(in ui.Rect, cols, n int) (rows, pages int) {
	room := in.H - lootFootTall
	rows = max(1, int((room+lootRowGap)/(lootPackRow+lootRowGap)))
	if n <= rows*cols {
		return rows, 1
	}
	rows = max(1, int((room-ui.MinTarget)/(lootPackRow+lootRowGap)))
	return rows, (n + rows*cols - 1) / (rows * cols)
}

// lootRow gives row i of a list of cols columns.
func lootRowAt(in ui.Rect, cols, i int) ui.Rect {
	w := (in.W - float32(cols-1)*8) / float32(cols)
	return ui.Rect{X: in.X + float32(i%cols)*(w+8), Y: in.Y + float32(i/cols)*(lootPackRow+lootRowGap), W: w, H: lootPackRow}
}

// lootPagerAt gives the pager's place, above a list's words.
func lootPagerAt(in ui.Rect) ui.Rect {
	return ui.Rect{X: in.X, Y: in.Y + in.H - lootFootTall - ui.MinTarget, W: in.W, H: ui.MinTarget}
}

// lootMakeLayout is the page of making.
type lootMakeLayout struct {
	tiers, slots ui.Rect // the two sections
	tier         [loot.Tiers - 1]ui.Rect
	slot         [loot.Slots]ui.Rect
	weapon       ui.Rect
	card, cost   ui.Rect
	button       ui.Rect
}

func layLootMake(room ui.Rect) (l lootMakeLayout) {
	card, rest := lootCardColumn(room, room.X)
	l.card = card
	tw := (rest.W - rpgGap) * 0.52
	l.tiers = ui.Rect{X: rest.X, Y: rest.Y, W: tw, H: rest.H}
	l.slots = ui.Rect{X: rest.X + tw + rpgGap, Y: rest.Y, W: rest.W - tw - rpgGap, H: rest.H}
	in := func(r ui.Rect) ui.Rect {
		return ui.Rect{X: r.X + rpgSecPad, Y: r.Y + rpgSecHead, W: r.W - 2*rpgSecPad, H: r.H - rpgSecHead - rpgSecPad}
	}
	a := in(l.tiers)
	h := (a.H - 5*lootRowGap) / 6
	for i := range l.tier {
		l.tier[i] = ui.Rect{X: a.X, Y: a.Y + float32(i)*(h+lootRowGap), W: a.W, H: h}
	}
	b := in(l.slots)
	l.weapon = ui.Rect{X: b.X, Y: b.Y + b.H - ui.MinTarget, W: b.W, H: ui.MinTarget}
	sh := (b.H - ui.MinTarget - 28 - 5*lootRowGap) / 5
	sw := (b.W - lootRowGap) / 2
	for i := range l.slot {
		l.slot[i] = ui.Rect{X: b.X + float32(i/5)*(sw+lootRowGap), Y: b.Y + float32(i%5)*(sh+lootRowGap), W: sw, H: sh}
	}
	l.button = ui.Rect{X: card.X, Y: card.Y + card.H - 48, W: card.W, H: 48}
	l.cost = ui.Rect{X: card.X, Y: l.button.Y - 8 - 96, W: card.W, H: 96}
	return l
}

// lootBreakLayout is the page of salvage.
type lootBreakLayout struct {
	list ui.Rect // the section
	cols int
	card ui.Rect
	foot ui.Rect // what it gives, the question and the buttons
}

func layLootBreak(room ui.Rect) (l lootBreakLayout) {
	l.card, l.list = lootCardColumn(room, room.X)
	l.cols = 2
	l.foot = ui.Rect{X: l.card.X, Y: room.Y + room.H - 92, W: l.card.W, H: 92}
	return l
}
