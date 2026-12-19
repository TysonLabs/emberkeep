package main

import (
	"fmt"
	"unicode"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/workshop"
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

// shop is the workshop menu's state.
type shop struct {
	pick int      // the slot chosen in the menu
	name ui.Field // the name to save it under
	ask  shopAsk  // what the next click of its button does without asking
	// saving is the slot saved to, plus one, until the server's answer:
	// the slot shows "Saving" meanwhile. 0 for none.
	saving int
}

const (
	// shopGap is the space between two of the menu's blueprint slots.
	shopGap = 12
	// shopWide is how wide the slots are, all together.
	shopWide = build.Slots*ui.SlotSize + (build.Slots-1)*shopGap
	// shopTall is how tall the blueprints part of the menu is: its label,
	// the slots with their names, the name field with its label, Save, and
	// the row of Load and Delete.
	shopTall = 28 + ui.SlotSize + 24 + barGap + 28 + ui.FieldHeight + barGap + 2*(ui.ButtonHeight+barGap)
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

// pickBlueprint chooses a slot in the workshop menu, with its name to
// change, or a name to start from for an empty slot.
func (g *game) pickBlueprint(slot int) {
	if slot < 0 || slot >= build.Slots {
		slot = 0
	}
	g.shop.pick, g.shop.ask = slot, askNone
	g.shop.name = ui.Field{Max: 24, Allow: nameLetter, Text: fmt.Sprintf("Blueprint %d", slot+1)}
	if g.blueprints[slot] != nil {
		g.shop.name.Text = g.blueprintNames[slot]
	}
}

// nameLetter says whether a letter may be typed in a blueprint's name: as
// in a player's name, letters, digits, spaces, - and _.
func nameLetter(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_'
}

// drawShop draws the workshop menu's blueprints at x, y, wide across, and
// does what is clicked. It gives the y below them.
func (s *scene) drawShop(g *game, x, y, wide float32) float32 {
	k := s.hud
	k.Label(x, y, "Blueprints", ui.Small, ui.Strong, ui.Text)
	y += 28
	gap := (wide - build.Slots*ui.SlotSize) / (build.Slots - 1)
	for i := 0; i < build.Slots; i++ {
		r := ui.Rect{X: x + float32(i)*(ui.SlotSize+gap), Y: y, W: ui.SlotSize, H: ui.SlotSize}
		var draw func(rl.Rectangle)
		if shape := g.blueprints[i]; shape != nil {
			src := tileSource(shape.Block)
			draw = func(box rl.Rectangle) {
				rl.DrawTexturePro(s.atlas, src, box, rl.NewVector2(0, 0), 0, rl.White)
			}
		}
		if used, _ := k.Slot(r, ui.Slot{Key: fmt.Sprint(i + 1), Selected: i == g.shop.pick, Draw: draw}); used {
			g.pickBlueprint(i)
		}
		colour := ui.TextDim
		if i == g.shop.pick {
			colour = ui.Gold
		}
		name := fitText(k, g.blueprintName(i), ui.SlotSize+gap-2)
		w := k.Measure(name, ui.Small, ui.Plain)
		k.Label(r.X+(ui.SlotSize-w)/2, y+ui.SlotSize+4, name, ui.Small, ui.Plain, colour)
	}
	y += ui.SlotSize + 24 + barGap + 28

	slot := g.shop.pick
	g.shop.name.Label = fmt.Sprintf("NAME OF BLUEPRINT %d", slot+1)
	entered := k.Field(ui.Rect{X: x, Y: y, W: wide, H: ui.FieldHeight}, &g.shop.name)
	y += ui.FieldHeight + barGap

	empty := build.TakeBlueprint(g.valley, workshop.Chunk) == nil
	filled := g.blueprints[slot] != nil
	_, named := server.CleanName(g.shop.name.Text)
	waiting := g.shop.saving != 0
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

	half := (wide - barGap) / 2
	load, kind := fmt.Sprintf("Load %d to change it", slot+1), ui.Quiet
	if g.shop.ask == askLoad {
		load, kind = "Replace your build?", ui.Destructive
	}
	if k.Button(ui.Rect{X: x, Y: y, W: half, H: ui.ButtonHeight}, load, kind, filled && !waiting) {
		g.loadBlueprint(slot, empty)
	}
	del, kind := fmt.Sprintf("Delete %d", slot+1), ui.Quiet
	if g.shop.ask == askDelete {
		del, kind = fmt.Sprintf("Delete Blueprint %d?", slot+1), ui.Destructive
	}
	if k.Button(ui.Rect{X: x + half + barGap, Y: y, W: half, H: ui.ButtonHeight}, del, kind, filled && !waiting) {
		g.deleteBlueprint(slot)
	}
	return y + ui.ButtonHeight + barGap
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
	g.say(fmt.Sprintf("Saved %s as blueprint %d. On your land, press X to show your blueprints", name, slot+1))
	g.chosenPlan = slot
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
	if shape.InTheWay(workshop.Chunk, g.body()) {
		g.say("Move out of the way first: the blueprint would be where you are")
		return
	}
	g.tell(proto.LoadBlueprint{Slot: slot})
	g.chosenPlan = slot
	g.say(fmt.Sprintf("Loaded %s. Change it, then save it again", g.blueprintNames[slot]))
	g.closeMenu()
}
