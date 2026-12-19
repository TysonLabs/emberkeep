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
// one, and Save and Load. Save keeps the workshop's build in the slot,
// under the name; Load puts the slot's blueprint back in the workshop, to
// change it and save it again.

// shop is the workshop menu's state.
type shop struct {
	pick      int      // the slot chosen in the menu
	name      ui.Field // the name to save it under
	replacing bool     // Load was clicked once over a build: the next click replaces it
}

const (
	// shopGap is the space between two of the menu's blueprint slots.
	shopGap = 12
	// shopWide is how wide the slots are, all together.
	shopWide = build.Slots*ui.SlotSize + (build.Slots-1)*shopGap
	// shopTall is how tall the blueprints part of the menu is: its label,
	// the slots with their names, the name field with its label, and the
	// row of Save and Load.
	shopTall = 28 + ui.SlotSize + 24 + barGap + 28 + ui.FieldHeight + barGap + ui.ButtonHeight + barGap
)

// blueprintName gives the name of a slot's blueprint, or Empty.
func (g *game) blueprintName(slot int) string {
	if g.blueprints[slot] == nil {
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
	g.shop.pick, g.shop.replacing = slot, false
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
	save, canSave := fmt.Sprintf("Save to %d", slot+1), named
	switch {
	case empty && filled:
		// An empty workshop empties the slot: there is nothing to save.
		save = fmt.Sprintf("Empty slot %d", slot+1)
	case empty:
		canSave = false // nothing built, and nothing to empty
	}
	half := (wide - barGap) / 2
	if k.Button(ui.Rect{X: x, Y: y, W: half, H: ui.ButtonHeight}, save, ui.Primary, canSave) || entered && canSave {
		g.saveBlueprint(slot, g.shop.name.Text)
	}
	load, kind := fmt.Sprintf("Load %d to change it", slot+1), ui.Quiet
	if g.shop.replacing {
		load, kind = "Replace your build?", ui.Destructive
	}
	if k.Button(ui.Rect{X: x + half + barGap, Y: y, W: half, H: ui.ButtonHeight}, load, kind, filled) {
		g.loadBlueprint(slot, empty)
	}
	return y + ui.ButtonHeight + barGap
}

// saveBlueprint asks the server to keep the workshop's build in a slot,
// under a name, and says what that does: an empty workshop empties the
// slot.
func (g *game) saveBlueprint(slot int, name string) {
	name, _ = server.CleanName(name)
	// Input runs before server events are heard each frame. Do not leave the
	// old shape usable while the server replaces it: a stamp in that gap
	// could put the old shape in the game's world while the server stamps the
	// new one (or none). The Blueprint answer fills the slot again.
	g.blueprints[slot], g.blueprintNames[slot] = nil, ""
	g.tell(proto.SaveBlueprint{Slot: slot, Name: name})
	if build.TakeBlueprint(g.valley, workshop.Chunk) == nil {
		g.say(fmt.Sprintf("The workshop is empty: blueprint %d is emptied", slot+1))
	} else {
		g.say(fmt.Sprintf("Saved %s as blueprint %d. Place it on your land with the Blueprint brush (R)", name, slot+1))
		g.chosenPlan = slot
	}
	g.closeMenu()
}

// loadBlueprint asks the server to put a blueprint back in the workshop.
// Over a build, the first click only asks to be sure: the build is
// replaced. The blueprint is not loaded where it would be in the body.
func (g *game) loadBlueprint(slot int, empty bool) {
	shape := g.blueprints[slot]
	if shape == nil {
		return
	}
	if !empty && !g.shop.replacing {
		g.shop.replacing = true
		return
	}
	g.shop.replacing = false
	if shape.InTheWay(workshop.Chunk, g.body()) {
		g.say("Move out of the way first: the blueprint would be where you are")
		return
	}
	g.tell(proto.LoadBlueprint{Slot: slot})
	g.chosenPlan = slot
	g.say(fmt.Sprintf("Loaded %s. Change it, then save it again", g.blueprintNames[slot]))
	g.closeMenu()
}
