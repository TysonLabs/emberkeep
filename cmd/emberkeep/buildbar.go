package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The build bar is the action bar of build mode: the blocks that can be
// placed, along the bottom of the screen. See "Action bar" in docs/ui.md.
// It is drawn with the UI kit, in design units.

// barPlan is where the parts of an action bar go.
type barPlan struct {
	panel ui.Rect
	slots []ui.Rect
	names float32 // the top of the line of names under the slots
	head  float32 // the top of the first line in the panel: the mode and its keys
}

const (
	barPad  = ui.BarPad
	barGap  = ui.BarGap
	barHead = ui.BarHead
)

// planBar lays out an action bar of n slots at the bottom centre of a
// screen of w by h design units.
func planBar(n int, w, h float32) barPlan {
	p := barPlan{panel: ui.BarPanel(n, w, h)}
	p.head = p.panel.Y + barPad
	top := p.head + barHead + barGap
	for i := 0; i < n; i++ {
		p.slots = append(p.slots, ui.Rect{
			X: p.panel.X + barPad + float32(i*(ui.SlotSize+barGap)),
			Y: top, W: ui.SlotSize, H: ui.SlotSize,
		})
	}
	p.names = top + ui.SlotSize + ui.Grid
	return p
}

// modeKey is the key that changes the mode. docs/ui.md asks that it is
// shown beside the bar.
const modeKey = "B"

// drawModeKey draws the key that changes the mode and the mode it leads
// to, at the right end of a bar's first line. can is false where the
// change is refused: the key is then drawn as one that does nothing. It
// gives where it starts, so that what is left of it can keep clear.
func (s *scene) drawModeKey(p barPlan, leadsTo string, can bool) float32 {
	k := s.hud
	wide := k.KeyCapWidth(modeKey) + 2*ui.Grid + k.Measure(leadsTo, ui.Body, ui.Strong)
	x := p.panel.X + p.panel.W - barPad - wide
	start := x
	word := ui.Text
	if can {
		x += k.KeyCap(x, p.head, modeKey) + 2*ui.Grid
	} else {
		x += k.KeyCapOff(x, p.head, modeKey) + 2*ui.Grid
		word = ui.TextDim
	}
	k.Label(x, p.head+(barHead-float32(ui.Body))/2, leadsTo, ui.Body, ui.Strong, word)
	return start
}

// title gives a name with its first letter large, as a label shows it.
func title(name string) string {
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// drawBuildBar draws the build bar: the mode, the keys that matter to it,
// and a slot for each block with the chosen one marked. brush is the size
// of the brush, or 0 while C is held for chipping. canFight is false where
// there is no fighting mode (the workshop): its key is not shown (#296).
// pages is the note for [ ]: the page of blueprints, or of blocks (the
// first page) and My Blocks (#297).
func (s *scene) drawBuildBar(items []barItem, chosen int, pages string, brush int, planning, canFight, undoCopy bool) {
	k := s.hud
	p := planBar(len(items), k.W(), k.H())

	k.PlainPanel(p.panel)
	// The first line: which mode this is, then what the brush is doing.
	x := p.panel.X + barPad
	x += k.Tag(x, p.head, "BUILD MODE", ui.Gold, ui.TextOnLight) + 3*ui.Grid
	note := func(key, text string) {
		x += k.KeyCap(x, p.head, key) + 2*ui.Grid
		k.Label(x, p.head+(barHead-float32(ui.Body))/2, text, ui.Body, ui.Strong, ui.Text)
		x += k.Measure(text, ui.Body, ui.Strong) + 4*ui.Grid
	}
	limit := p.panel.X + p.panel.W - barPad
	if canFight {
		limit = s.drawModeKey(p, "Fighting mode", true)
	}
	if brush == 0 {
		// The long line is for a bar wide enough to hold it beside the
		// mode key.
		line := "chipping: left mouse knocks pieces off"
		if x+k.KeyCapWidth("C")+2*ui.Grid+k.Measure(line, ui.Body, ui.Strong)+4*ui.Grid > limit {
			line = "chipping"
		}
		note("C", line)
	} else if planning {
		note("X", "blocks")
		note("G", "turn")
		note("Arrows", "move")
		note("[ ]", pages)
	} else {
		note("R", "brush "+build.BrushName(brush))
		note("X", "blueprints")
		note("[ ]", pages)
	}
	if !canFight {
		note("Ctrl+Z", "undo") // the workshop (#296)
	} else if undoCopy {
		note("Ctrl+Z", "undo copy") // the last copy placed on the land
	}

	for i, it := range items {
		src := tileSource(it.block)
		draw := func(box rl.Rectangle) {
			if !it.empty {
				rl.DrawTexturePro(s.atlas, src, box, rl.NewVector2(0, 0), 0, rl.White)
			}
		}
		if it.shape != nil {
			draw = s.thumbDraw(it.shape)
		}
		k.Slot(p.slots[i], ui.Slot{
			Key:      fmt.Sprint(i + 1),
			Selected: i == chosen,
			Draw:     draw,
		})
		name, colour := fitText(k, it.name, ui.SlotSize+barGap-2), ui.TextDim
		if i == chosen {
			colour = ui.Gold
		}
		w := k.Measure(name, ui.Small, ui.Plain)
		k.Label(p.slots[i].X+(ui.SlotSize-w)/2, p.names, name, ui.Small, ui.Plain, colour)
	}
}

// barItem is a slot of the build bar: a block, or a blueprint shown by
// the block it has most of.
type barItem struct {
	block world.BlockID
	name  string
	empty bool         // an empty blueprint slot: nothing is drawn in it
	shape *build.Shape // a blueprint, shown by its picture (thumbs.go)
}

// blockItems gives the bar's slots for the blocks a player can place.
func blockItems() []barItem {
	out := make([]barItem, len(build.Palette))
	for i, b := range build.Palette {
		out[i] = barItem{block: b, name: title(b.String())}
	}
	return out
}

// blueprintItems gives the bar's slots for a player's blueprints, by
// their names.
func blueprintItems(shapes []*build.Shape, names []string, chosen int) []barItem {
	out := make([]barItem, barSlots)
	first := chosen / barSlots * barSlots
	for i := range out {
		n := first + i
		switch {
		case n >= len(shapes):
			out[i] = barItem{empty: true} // past the last slot: a blank box
		case shapes[n] == nil:
			out[i] = barItem{name: "Empty", empty: true}
		default:
			out[i] = barItem{block: shapes[n].Block, name: names[n], shape: shapes[n]}
		}
	}
	return out
}

// barSlots is how many slots the build bar has: the blocks, or a page of
// the blueprints.
var barSlots = len(build.Palette)

// planPages is how many pages of blueprints the bar has.
var planPages = (build.Slots + barSlots - 1) / barSlots

// myPages is how many pages of the player's own blocks the bar has after
// the page of blocks (#297).
var myPages = (world.CustomSlots + barSlots - 1) / barSlots

// block gives the block the bar has chosen: one of build.Palette on the
// first page, or the player's own block on a My Blocks page. An own slot
// that is not painted gives Air, which places nothing.
func (g *game) block() world.BlockID {
	if g.blockPage == 0 {
		return build.Palette[g.slot]
	}
	id, b := g.mine((g.blockPage-1)*barSlots + g.slot)
	if b == nil {
		return world.Air
	}
	return id
}

// turnBlockPage shows another page of blocks: the built-in blocks, then
// the pages of My Blocks, round from the last to the first. On the short
// last page the choice moves to its last slot.
func (g *game) turnBlockPage(by int) {
	n := myPages + 1
	g.blockPage = ((g.blockPage+by)%n + n) % n
	if g.blockPage > 0 {
		g.slot = min(g.slot, world.CustomSlots-1-(g.blockPage-1)*barSlots)
	}
}

// blockPages is the note for [ ] in block mode.
func (g *game) blockPages() string {
	if g.blockPage == 0 {
		return "My Blocks"
	}
	return fmt.Sprintf("My Blocks %d/%d", g.blockPage, myPages)
}

// myItems gives the bar's slots for the page of My Blocks shown: each
// painted block by its name, an empty slot as "Empty", and a blank box
// past the last slot.
func (g *game) myItems() []barItem {
	out := make([]barItem, barSlots)
	for i := range out {
		slot := (g.blockPage-1)*barSlots + i
		id, b := g.mine(slot)
		switch {
		case slot >= world.CustomSlots:
			out[i] = barItem{empty: true}
		case b == nil:
			out[i] = barItem{name: "Empty", empty: true}
		default:
			out[i] = barItem{block: id, name: b.Name}
		}
	}
	return out
}

// pickBar chooses the bar's slot i: a block, or a blueprint of the page
// shown. A slot past the last blueprint, or the last own block, is not
// chosen.
func (g *game) pickBar(i int) {
	g.pasting = false // a blueprint chosen, or a block
	if !g.planning {
		if g.blockPage == 0 || (g.blockPage-1)*barSlots+i < world.CustomSlots {
			g.slot = i
		}
		return
	}
	if n := g.chosenPlan/barSlots*barSlots + i; n < build.Slots {
		g.chosenPlan = n
	}
}

// turnBar moves the bar's choice by steps: through the blocks, or through
// every blueprint, page to page.
func (g *game) turnBar(by int) {
	g.pasting = false
	if !g.planning {
		g.slot = build.Turn(g.slot, by)
		if g.blockPage > 0 {
			g.slot %= min(barSlots, world.CustomSlots-(g.blockPage-1)*barSlots)
		}
		return
	}
	g.chosenPlan = ((g.chosenPlan+by)%build.Slots + build.Slots) % build.Slots
}

// turnPlanPage chooses the blueprint in the same place on another page.
// Choosing any blueprint ends pasting a box copy, as pickBar and turnBar do.
func (g *game) turnPlanPage(by int) {
	g.pasting = false
	g.chosenPlan = pagePlan(g.chosenPlan, by)
}

// pagePlan gives the blueprint at the same place of the page by pages on,
// round from the last page to the first. On the short last page, it is
// that page's last blueprint.
func pagePlan(chosen, by int) int {
	page := ((chosen/barSlots+by)%planPages + planPages) % planPages
	return min(page*barSlots+chosen%barSlots, build.Slots-1)
}

// tileSource gives where a block's side is in the atlas, in pixels.
func tileSource(b world.BlockID) rl.Rectangle {
	u0, v0, u1, v1 := atlas.UV(b.Tile(world.FaceSide))
	return rl.NewRectangle(u0*atlas.Size, v0*atlas.Size, (u1-u0)*atlas.Size, (v1-v0)*atlas.Size)
}

// fitText cuts a small label to fit a width, ending it with "…" when cut.
func fitText(k *ui.Kit, text string, wide float32) string {
	if k.Measure(text, ui.Small, ui.Plain) <= wide {
		return text
	}
	r := []rune(text)
	for len(r) > 0 && k.Measure(string(r)+"…", ui.Small, ui.Plain) > wide {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// slotUnder gives the slot of the bar of a mode under a point of the
// screen, in pixels, or -1 for none. fightN is how many slots the
// fighting bar has.
func (s *scene) slotUnder(at rl.Vector2, m mode, fightN int) int {
	if s.hud == nil {
		return -1
	}
	k := s.hud
	return slotAt(barBoxes(m, fightN, k.W(), k.H()), at.X/k.Scale(), at.Y/k.Scale())
}

// barBoxes gives the slots of the bar of a mode on a screen of w by h
// design units.
func barBoxes(m mode, fightN int, w, h float32) []ui.Rect {
	if m == fighting {
		return ui.FightRow(fightN, w, h)
	}
	return planBar(len(build.Palette), w, h).slots
}

// slotAt gives the slot under a point, in design units, or -1.
func slotAt(slots []ui.Rect, x, y float32) int {
	for i, r := range slots {
		if r.Has(x, y) {
			return i
		}
	}
	return -1
}

// pointerFree says whether the pointer is the player's to point with: in
// third person or flying (#296: blocks are picked with the mouse in the
// workshop), with the mouse not turning the view and no menu open.
func (g *game) pointerFree(captured bool) bool {
	return (g.third || g.flying) && !captured && !g.inMenu()
}

// fightBarClick takes the clicks of a frame on the fighting bar: a left click that began
// on a skill's slot aims that skill, as its number key does, and never
// swings; a right click there puts nothing away. A click on the basic
// attack's slot or the dodge's does nothing. See issue #81.
func (g *game) fightBarClick(hit, away bool) (bool, bool) {
	if g.onSlot == 0 || !(hit || away) {
		return hit, away
	}
	if row := fightRow(g.fight.Weapon()); hit && g.onSlot <= len(row) {
		if sl := row[g.onSlot-1]; sl.kind == skillSlot {
			g.tryAim(sl.skill)
		}
	}
	return false, false
}
