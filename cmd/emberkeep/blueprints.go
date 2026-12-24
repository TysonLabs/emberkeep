package main

import (
	"fmt"
	"unicode"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The workshop menu's blueprints: a slot for each, the name of the chosen
// one, and Save, Load and Delete (#296). Save keeps the workshop's build in
// the slot, under the name; Load puts the slot's blueprint back in the
// workshop, to change it and save it again; Delete empties the slot. Each
// asks first where it would lose something: Save over a filled slot, Load
// over a build, and Delete always. Save keeps the Guide open, so the slot
// is seen to fill.

// shopAsk is the question a workshop menu button is asking: its next click
// does what it asks.
type shopAsk int

const (
	askNone    shopAsk = iota
	askReplace         // Save over a filled slot: "Replace Blueprint N?"
	askLoad            // Load over a build: "Replace your build?"
	askDelete          // Delete: "Delete Blueprint N?"
)

// shop is the blueprint panel's state.
type shop struct {
	pick int      // the slot chosen in the panel
	page int      // the page of slots shown, barSlots to a page
	name ui.Field // the name to save it under, or rename it to
	ask  shopAsk  // what the next click of its button does without asking
	// saving is the slot saved to, plus one, until the server's answer:
	// the slot shows "Saving" meanwhile. 0 for none.
	saving int
}

const (
	// shopGap is the space between two of the panel's blueprint slots.
	shopGap = 12
	// shopWide is how wide the slots are, all together.
	shopWide = barSlotsConst*ui.SlotSize + (barSlotsConst-1)*shopGap
	// shopHead is how tall the panel's first line is: its label, and the
	// page buttons.
	shopHead = 28
	// renameWide is how wide the Rename button is, beside the name.
	renameWide = 132
	// shopTall is how tall the panel is in the workshop: its first line,
	// the slots with their names, the name field with its label, Save, and
	// the row of Load, Duplicate and Delete. Away from the workshop it has
	// no Save (libraryTall).
	shopTall    = shopHead + ui.SlotSize + 24 + barGap + 28 + ui.FieldHeight + barGap + 2*(ui.ButtonHeight+barGap)
	libraryTall = shopTall - (ui.ButtonHeight + barGap)
	// barSlotsConst is proto.BarSlots, as a constant for the sizes.
	barSlotsConst = 8
)

// blueprintName gives the name of a slot's blueprint, or Empty, or Saving
// while the server has not answered a save to it.
func (g *game) blueprintName(slot int) string {
	switch {
	case g.shop.saving == slot+1:
		return "Saving"
	case g.blueprints[slot] == nil:
		return "Empty"
	}
	return g.blueprintNames[slot]
}

// pickBlueprint chooses a slot in the panel, with its page, and its name
// to change, or a name to start from for an empty slot.
func (g *game) pickBlueprint(slot int) {
	if slot < 0 || slot >= build.Slots {
		slot = 0
	}
	g.shop.pick, g.shop.page, g.shop.ask = slot, slot/barSlots, askNone
	g.shop.name = ui.Field{Max: 24, Allow: nameLetter, Text: fmt.Sprintf("Blueprint %d", slot+1)}
	if g.blueprints[slot] != nil {
		g.shop.name.Text = g.blueprintNames[slot]
	}
}

// turnShopPage shows another page of the panel's slots, round from the last
// to the first, and chooses the slot at the same place on it.
func (g *game) turnShopPage(by int) {
	g.pickBlueprint(pagePlan(g.shop.pick, by))
}

// nameLetter says whether a letter may be typed in a blueprint's name: as
// in a player's name, letters, digits, spaces, - and _.
func nameLetter(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_'
}

// drawShop draws the blueprint panel at x, y, wide across, and does what is
// clicked. In the workshop (inShop) it has Save and Load; away from it, it
// is the library: Rename, Duplicate and Delete. It gives the y below it.
func (s *scene) drawShop(g *game, x, y, wide float32, inShop bool) float32 {
	k := s.hud
	k.Label(x, y+(shopHead-float32(ui.Small))/2, "Blueprints", ui.Small, ui.Strong, ui.Text)
	// The page buttons, at the right of the first line.
	pageText := fmt.Sprintf("Page %d of %d", g.shop.page+1, planPages)
	pw := k.Measure(pageText, ui.Small, ui.Plain)
	right := x + wide
	if k.Choice(ui.Rect{X: right - 44, Y: y, W: 44, H: shopHead}, ">", ui.Quiet, false) {
		g.turnShopPage(1)
	}
	k.Label(right-44-12-pw, y+(shopHead-float32(ui.Small))/2, pageText, ui.Small, ui.Plain, ui.TextDim)
	if k.Choice(ui.Rect{X: right - 44 - 24 - pw - 44, Y: y, W: 44, H: shopHead}, "<", ui.Quiet, false) {
		g.turnShopPage(-1)
	}
	y += shopHead

	gap := (wide - barSlotsConst*ui.SlotSize) / (barSlotsConst - 1)
	first := g.shop.page * barSlots
	for i := 0; i < barSlots; i++ {
		n := first + i
		if n >= build.Slots {
			break
		}
		r := ui.Rect{X: x + float32(i)*(ui.SlotSize+gap), Y: y, W: ui.SlotSize, H: ui.SlotSize}
		if used, _ := k.Slot(r, ui.Slot{Key: fmt.Sprint(n + 1), Selected: n == g.shop.pick, Draw: s.thumbDraw(g.blueprints[n])}); used {
			g.pickBlueprint(n)
		}
		colour := ui.TextDim
		if n == g.shop.pick {
			colour = ui.Gold
		}
		name := fitText(k, g.blueprintName(n), ui.SlotSize+gap-2)
		w := k.Measure(name, ui.Small, ui.Plain)
		k.Label(r.X+(ui.SlotSize-w)/2, y+ui.SlotSize+4, name, ui.Small, ui.Plain, colour)
	}
	y += ui.SlotSize + 24 + barGap + 28

	slot := g.shop.pick
	filled := g.blueprints[slot] != nil
	waiting := g.shop.saving != 0
	g.shop.name.Label = fmt.Sprintf("NAME OF BLUEPRINT %d", slot+1)
	entered := k.Field(ui.Rect{X: x, Y: y, W: wide - renameWide - barGap, H: ui.FieldHeight}, &g.shop.name)
	clean, named := server.CleanName(g.shop.name.Text)
	canRename := filled && named && clean != g.blueprintNames[slot] && !waiting
	if k.Button(ui.Rect{X: x + wide - renameWide, Y: y, W: renameWide, H: ui.FieldHeight}, "Rename", ui.Quiet, canRename) || entered && canRename && !inShop {
		g.renameBlueprint(slot, clean)
	}
	y += ui.FieldHeight + barGap

	if inShop {
		empty := build.TakeBlueprint(g.valley, workshop.Chunk) == nil
		save, kind := fmt.Sprintf("Save to %d", slot+1), ui.Primary
		switch {
		case empty:
			// An empty room never empties a slot: Delete does that.
			save = "Build something to save it"
		case g.shop.ask == askReplace:
			save, kind = fmt.Sprintf("Replace Blueprint %d?", slot+1), ui.Destructive
		}
		canSave := !empty && named && !waiting
		if k.Button(ui.Rect{X: x, Y: y, W: wide, H: ui.ButtonHeight}, save, kind, canSave) || entered && canSave {
			g.saveBlueprint(slot, g.shop.name.Text)
		}
		y += ui.ButtonHeight + barGap
	}

	// The row: Load (in the workshop), Duplicate, Delete and Put on bar
	// (#311).
	n := float32(3)
	if inShop {
		n = 4
	}
	cell := (wide - (n-1)*barGap) / n
	bx := x
	if inShop {
		load, kind := "Load", ui.Quiet
		if g.shop.ask == askLoad {
			load, kind = "Replace build?", ui.Destructive
		}
		if k.Button(ui.Rect{X: bx, Y: y, W: cell, H: ui.ButtonHeight}, load, kind, filled && !waiting) {
			g.loadBlueprint(slot, build.TakeBlueprint(g.valley, workshop.Chunk) == nil)
		}
		bx += cell + barGap
	}
	canCopy := filled && !waiting && server.FirstEmpty(g.blueprints[:]) >= 0
	if k.Button(ui.Rect{X: bx, Y: y, W: cell, H: ui.ButtonHeight}, "Duplicate", ui.Quiet, canCopy) {
		g.duplicateBlueprint(slot)
	}
	bx += cell + barGap
	del, kind := "Delete", ui.Quiet
	if g.shop.ask == askDelete {
		del, kind = "Delete it?", ui.Destructive
	}
	if k.Button(ui.Rect{X: bx, Y: y, W: cell, H: ui.ButtonHeight}, del, kind, filled && !waiting) {
		g.deleteBlueprint(slot)
	}
	bx += cell + barGap
	item := proto.BarSlot{Kind: proto.BarBlueprint, Index: slot}
	put := "Put on bar"
	if g.onBar(item) >= 0 {
		put = "On your bar"
	}
	if k.Button(ui.Rect{X: bx, Y: y, W: cell, H: ui.ButtonHeight}, put, ui.Quiet, filled && !waiting && g.onBar(item) < 0) {
		i := g.offerToBar(item)
		g.say(fmt.Sprintf("Put %s on your bar: slot %d", g.blueprintNames[slot], i+1))
	}
	return y + ui.ButtonHeight + barGap
}

// renameBlueprint asks the server to give a slot's blueprint a new name,
// and keeps that accepted name locally while the answer is in flight.
func (g *game) renameBlueprint(slot int, name string) {
	if g.blueprints[slot] == nil {
		return
	}
	name, ok := server.CleanName(name)
	if !ok {
		return
	}
	g.shop.ask = askNone
	g.tell(proto.RenameBlueprint{Slot: slot, Name: name})
	// Keep later actions in this panel consistent while the answer is in
	// flight. In particular, Duplicate must offer the name the server will
	// copy after processing this request.
	g.blueprintNames[slot] = name
	if g.shop.pick == slot {
		g.shop.name.Text = name
	}
	g.say(fmt.Sprintf("Renamed blueprint %d to %s", slot+1, name))
}

// duplicateBlueprint asks the server to copy a slot's blueprint into the
// first empty slot, and chooses that slot.
func (g *game) duplicateBlueprint(slot int) {
	to := server.FirstEmpty(g.blueprints[:])
	if g.blueprints[slot] == nil || to < 0 {
		return
	}
	name := g.blueprintNames[slot]
	g.shop.ask = askNone
	g.tell(proto.DuplicateBlueprint{Slot: slot})
	g.say(fmt.Sprintf("Copied %s to blueprint %d", name, to+1))
	// The copy is the server's answer: the game fills the slot then.
	g.pickBlueprint(to)
	// The selected empty slot otherwise offers its generated default name
	// while the server's answer is in flight, rather than the copied name.
	g.shop.name.Text = name
}

// saveBlueprint asks the server to keep the workshop's build in a slot,
// under a name. Over a filled slot, the first click only asks to be sure.
// An empty workshop saves nothing. The Guide stays open: the slot shows
// Saving until the server answers, then the blueprint.
func (g *game) saveBlueprint(slot int, name string) {
	if build.TakeBlueprint(g.valley, workshop.Chunk) == nil {
		return
	}
	if g.blueprints[slot] != nil && g.shop.ask != askReplace {
		g.shop.ask = askReplace
		return
	}
	g.shop.ask = askNone
	name, _ = server.CleanName(name)
	// Input runs before server events are heard each frame. Do not leave the
	// old shape usable while the server replaces it: a stamp in that gap
	// could put the old shape in the game's world while the server stamps the
	// new one. The Blueprint answer fills the slot again.
	g.blueprints[slot], g.blueprintNames[slot] = nil, ""
	g.shop.saving = slot + 1
	g.tell(proto.SaveBlueprint{Slot: slot, Name: name})
	g.say(fmt.Sprintf("Saved %s as blueprint %d. Press X to put it on your build bar", name, slot+1))
	g.chosenPlan = slot
	g.offer = barOffer{} // any earlier save's offer is no longer current
	if !g.at.menu {
		g.offerAfterSave(slot, name) // from the toolbar: Put on bar
	}
}

// deleteBlueprint empties a slot. The first click only asks to be sure.
func (g *game) deleteBlueprint(slot int) {
	if g.blueprints[slot] == nil {
		return
	}
	if g.shop.ask != askDelete {
		g.shop.ask = askDelete
		return
	}
	g.shop.ask = askNone
	name := g.blueprintNames[slot]
	// As for Save: the old shape is not stamped while the server empties it.
	g.blueprints[slot], g.blueprintNames[slot] = nil, ""
	g.tell(proto.DeleteBlueprint{Slot: slot})
	g.endOffer(proto.BarSlot{Kind: proto.BarBlueprint, Index: slot})
	g.say(fmt.Sprintf("Deleted %s from blueprint %d", name, slot+1))
	g.pickBlueprint(slot)
}

// loadBlueprint asks the server to put a blueprint back in the workshop.
// Over a build, the first click only asks to be sure: the build is
// replaced. The blueprint is not loaded where it would be in the body.
func (g *game) loadBlueprint(slot int, empty bool) {
	shape := g.blueprints[slot]
	if shape == nil {
		return
	}
	if !empty && g.shop.ask != askLoad {
		g.shop.ask = askLoad
		return
	}
	g.shop.ask = askNone
	now, _ := build.ReadBlueprint(build.TakeBlueprint(g.valley, workshop.Chunk)) // nil for an empty room
	if shape.InTheWay(now, workshop.Chunk, g.body()) {
		g.say("Move out of the way first: the blueprint would be where you are")
		return
	}
	g.tell(proto.LoadBlueprint{Slot: slot})
	g.chosenPlan = slot
	g.say(fmt.Sprintf("Loaded %s. Change it, then save it again", g.blueprintNames[slot]))
	g.closeMenu()
}

// demoBlueprints builds a small tower in the workshop and saves it as
// blueprint 1, then adds a wall and saves both as blueprint 2, for
// -workshop -demo: the Guide and the bar then show their pictures.
func (g *game) demoBlueprints() {
	at := [3]int{workshop.Min + 12, workshop.Floor, workshop.Min + 12}
	g.tell(proto.EditStep{})
	g.tell(proto.Place{Cell: at, Size: 2, Block: world.Brick})
	g.tell(proto.Place{Cell: [3]int{at[0], at[1] + 2, at[2]}, Size: 2, Block: world.Brick})
	g.tell(proto.Place{Cell: [3]int{at[0], at[1] + 4, at[2]}, Size: 2, Block: world.Planks})
	g.tell(proto.SaveBlueprint{Slot: 0, Name: "Tower"})
	for x := 2; x < 10; x += 2 {
		g.tell(proto.Place{Cell: [3]int{at[0] + x, at[1], at[2]}, Size: 2, Block: world.Stone})
	}
	g.tell(proto.SaveBlueprint{Slot: 1, Name: "Tower and wall"})
}
