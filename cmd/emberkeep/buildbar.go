package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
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

// buildBandTop gives the top of the build bar for what stands over it.
func buildBandTop(h float32) float32 { return ui.BarPanel(barCells, 0, h).Y }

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

// barKey is a key and what it does, in the build bar's first line. short
// is what it says where text does not fit; "" to leave the key out then.
type barKey struct{ key, text, short string }

// barKeys gives the keys that matter to what is in hand, the most useful
// first: those that do not fit are left out.
func (g *game) barKeys() []barKey {
	undo := barKey{"Ctrl+Z", "undo", ""}
	switch {
	case g.chip:
		return []barKey{{"C", "chipping: left mouse knocks pieces off", "chipping"}, undo}
	case g.paint:
		return []barKey{{"N", "painting: right mouse changes the block", "painting"}, undo}
	case g.planning():
		return []barKey{{"G", "turn", ""}, {"Arrows", "move", ""}, undo, {"J", "flip", ""}}
	case g.smallInHand() != nil:
		return []barKey{{"R", "turn", ""}, undo, {"J", "flip", ""}, {"Arrows", "nudge", ""}}
	}
	return []barKey{{"R", "brush " + build.BrushName(g.brush), ""}, undo, {"N", "paint", ""}}
}

// drawBuildBar draws the build bar: the mode, the keys that matter to the
// chosen slot (barKeys), and the 8 slots with the chosen one marked (#311).
// canFight is false where there is no fighting mode (the workshop): its key
// is not shown (#296).
func (s *scene) drawBuildBar(items []barItem, chosen int, keys []barKey, canFight, libraryOpen bool) {
	k := s.hud
	p := planBar(barCells, k.W(), k.H())

	k.PlainPanel(p.panel)
	// The first line: which mode this is, then what the brush is doing.
	x := p.panel.X + barPad
	x += k.Tag(x, p.head, "BUILD MODE", ui.Gold, ui.TextOnLight) + 3*ui.Grid
	limit := p.panel.X + p.panel.W - barPad
	if canFight {
		limit = s.drawModeKey(p, "Fighting mode", true)
	}
	for _, n := range keys {
		wide := func(text string) float32 {
			return k.KeyCapWidth(n.key) + 2*ui.Grid + k.Measure(text, ui.Body, ui.Strong) + 4*ui.Grid
		}
		text := n.text
		if x+wide(text) > limit {
			if text = n.short; text == "" || x+wide(text) > limit {
				continue
			}
		}
		at := x + k.KeyCap(x, p.head, n.key) + 2*ui.Grid
		k.Label(at, p.head+(barHead-float32(ui.Body))/2, text, ui.Body, ui.Strong, ui.Text)
		x += wide(text)
	}

	for i, it := range items {
		s.drawItem(p.slots[i], it, fmt.Sprint(i+1), i == chosen)
		name, colour := fitText(k, it.name, ui.SlotSize+barGap-2), ui.TextDim
		if i == chosen {
			colour = ui.Gold
		}
		w := k.Measure(name, ui.Small, ui.Plain)
		k.Label(p.slots[i].X+(ui.SlotSize-w)/2, p.names, name, ui.Small, ui.Plain, colour)
	}
	s.drawLibraryButton(p.slots[libraryCell], p.names, libraryOpen)
}

// drawItem draws a bar item in a slot's box, with a key in its corner (or
// none), marked when chosen: the block's side, an own block's painted
// side, or a blueprint's picture with its badge.
func (s *scene) drawItem(r ui.Rect, it barItem, key string, chosen bool) {
	src := tileSource(it.block)
	draw := func(box rl.Rectangle) {
		if !it.empty {
			rl.DrawTexturePro(s.atlas, src, box, rl.NewVector2(0, 0), 0, rl.White)
		}
	}
	if it.shape != nil {
		draw = s.thumbDraw(it.shape)
	}
	if it.small != nil {
		draw = s.thingDraw(it.small.ID)
	}
	s.hud.Slot(r, ui.Slot{Key: key, Selected: chosen, Draw: draw})
	if it.plan {
		s.drawPlanBadge(r)
	}
}

// drawLibraryButton draws the Build Library's button at the right end of
// the bar (#311): a book, with its key in the corner and its name under
// it, outlined gold while the Library is open.
func (s *scene) drawLibraryButton(r ui.Rect, names float32, open bool) {
	k := s.hud
	edge := ui.Slot{Key: libraryKey}
	if open {
		edge.Edge = ui.Gold
	}
	edge.Draw = func(rl.Rectangle) {}
	k.Slot(r, edge)
	side := r.W * 0.5
	k.Icon(r.X+(r.W-side)/2, r.Y+(r.H-side)/2+2, side, ui.IconBook, ui.Gold)
	w := k.Measure("Library", ui.Small, ui.Plain)
	k.Label(r.X+(ui.SlotSize-w)/2, names, "Library", ui.Small, ui.Plain, ui.Gold)
}

// planBadge is the side of the mark in a blueprint slot's corner.
const planBadge = 18

// drawPlanBadge marks a slot that holds a blueprint (#311): a small house
// in its lower right corner, so a player sees at a glance that it places a
// whole build and not one block.
func (s *scene) drawPlanBadge(slot ui.Rect) {
	k := s.hud
	box := ui.Rect{X: slot.X + slot.W - planBadge - 2, Y: slot.Y + slot.H - planBadge - 2, W: planBadge, H: planBadge}
	k.Box(box, ui.PanelRaised, ui.Gold, 1)
	k.Icon(box.X+3, box.Y+3, planBadge-6, ui.IconHome, ui.Gold)
}

// barItem is a slot of the build bar as it is drawn: a block, one of the
// player's own blocks, or a blueprint shown by its picture.
type barItem struct {
	block world.BlockID
	name  string
	empty bool          // nothing is drawn in it
	shape *build.Shape  // a blueprint, shown by its picture (thumbs.go)
	plan  bool          // a blueprint slot: it stamps a whole build, and has a badge
	small *fitting.Spec // a small thing, shown by its picture (scene.thingDraw)
}

// The build bar (#311): 8 slots, keys 1 to 8, each empty or holding a
// built-in block, one of the player's own blocks or one of their
// blueprints or small things, side by side. The server keeps it for the player
// (proto.SetBar, proto.Bar); a new player's is the 8 built-in blocks.
// Choosing a blueprint slot places that blueprint (planning); any other
// slot places blocks.

// barSlots is how many slots the build bar has. The Guide's blueprint
// panel shows its slots as many to a page.
var barSlots = proto.BarSlots

// The bar's cells: its slots, then the Build Library's button.
var (
	barCells    = barSlots + 1
	libraryCell = barSlots
)

// planPages is how many pages of blueprints the Guide's panel has.
var planPages = (build.Slots + barSlots - 1) / barSlots

// barItems gives the bar's slots as they are drawn.
func (g *game) barItems() []barItem {
	out := make([]barItem, barSlots)
	for i, b := range g.bar {
		out[i] = g.barItemFor(b)
	}
	return out
}

// barItemFor gives how a bar slot's content is drawn, on the bar and in
// the Build Library. A blueprint being saved, or an own block the game
// has not heard of, is drawn empty with its kind's word, until the server
// says what it holds.
func (g *game) barItemFor(b proto.BarSlot) barItem {
	switch b.Kind {
	case proto.BarBlock:
		if b.Index >= 0 && b.Index < len(build.Palette) {
			bl := build.Palette[b.Index]
			name := title(bl.String())
			if bl == world.IronBarsZ {
				name = "Iron bars, turned" // the same bars, a quarter turn round
			}
			return barItem{block: bl, name: name}
		}
	case proto.BarMyBlock:
		if id, mb := g.mine(b.Index); mb != nil {
			return barItem{block: id, name: mb.Name}
		}
		return barItem{name: "My Block", empty: true}
	case proto.BarBlueprint:
		if p := keep.Free(b.Index); p != nil {
			return barItem{block: p.Shape.Block, name: p.Name, shape: p.Shape, plan: true}
		}
		if b.Index < 0 || b.Index >= build.Slots {
			break
		}
		if sh := g.blueprints[b.Index]; sh != nil {
			return barItem{block: sh.Block, name: g.blueprintNames[b.Index], shape: sh, plan: true}
		}
		return barItem{name: "Blueprint", empty: true, plan: true}
	case proto.BarFitting:
		if b.Index > 0 && b.Index < int(world.FittingEnd) {
			if s := smallKinds().Spec(world.FittingID(b.Index)); s != nil {
				return barItem{name: s.Name, small: s}
			}
		}
		return barItem{name: "Small Thing", empty: true}
	}
	return barItem{empty: true}
}

// barPlan gives the blueprint slot the chosen bar slot holds, or the number
// of the Keep's free piece it holds (keep.Free, #637), and whether it holds
// one.
func (g *game) barPlan() (int, bool) {
	b := g.bar[g.slot]
	if b.Kind != proto.BarBlueprint || b.Index < 0 || b.Index >= build.Slots && keep.Free(b.Index) == nil {
		return 0, false
	}
	return b.Index, true
}

// planning reports whether a right click places a whole build: a box copy
// being pasted, or the blueprint of the chosen bar slot.
func (g *game) planning() bool {
	_, plan := g.barPlan()
	return g.pasting || plan
}

// block gives the block the chosen bar slot places: a built-in block, or
// the player's own block while it is painted. Any other slot, and an own
// block that is not painted, gives Air, which places nothing.
func (g *game) block() world.BlockID {
	switch b := g.bar[g.slot]; b.Kind {
	case proto.BarBlock:
		if b.Index >= 0 && b.Index < len(build.Palette) {
			return build.Palette[b.Index]
		}
	case proto.BarMyBlock:
		if id, mb := g.mine(b.Index); mb != nil {
			return id
		}
	}
	return world.Air
}

// pickBar chooses the bar's slot i. Choosing any slot ends pasting a box
// copy. A blueprint slot also becomes the blueprint the workshop's
// toolbar saves to and loads.
func (g *game) pickBar(i int) {
	if i < 0 || i >= barSlots {
		return
	}
	g.pasting, g.slot = false, i
	if plan, ok := g.barPlan(); ok && plan < build.Slots { // not one of the Keep's
		g.chosenPlan = plan
	}
}

// turnBar moves the bar's choice by steps, round from the last slot to
// the first.
func (g *game) turnBar(by int) {
	g.pickBar(((g.slot+by)%barSlots + barSlots) % barSlots)
}

// setBar keeps a new bar and asks the server to keep it. Each request has
// the next Seq, so a Bar answer to an older one is not applied (learnBar).
func (g *game) setBar(bar [proto.BarSlots]proto.BarSlot) {
	for _, item := range bar {
		g.endOffer(item)
	}
	if bar == g.bar {
		return
	}
	g.bar = bar
	g.barSeq++
	g.tell(proto.SetBar{Seq: g.barSeq, Slots: bar})
}

// learnBar keeps the bar the server says the player has: when they join,
// when it kept something other than was asked, and when a blueprint or own
// block on it was emptied. A Bar whose Seq is not that of the last SetBar
// sent has a newer one behind it, and is not applied.
func (g *game) learnBar(e proto.Bar) {
	if e.Seq != g.barSeq {
		return
	}
	g.bar = e.Slots
	if plan, ok := g.barPlan(); ok && plan < build.Slots && !g.pasting {
		g.chosenPlan = plan
	}
}

// pagePlan gives the blueprint at the same place of the page by pages on,
// round from the last page to the first, for the Guide's blueprint panel.
// On the short last page, it is that page's last blueprint.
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
	return planBar(barCells, w, h).slots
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

// pointerFree says whether the pointer is the player's to point with: the
// mouse is not turning the view (Left Alt is held) and no menu is open. It
// is the same in every view: first person, third person and flying (#318).
func (g *game) pointerFree(captured bool) bool {
	return !captured && !g.inMenu()
}

// fightBarClick takes the clicks of a frame on the fighting bar: a left click that began
// on a skill's slot aims that skill, as its number key does, and never
// swings; a right click there puts nothing away. A click on the basic
// attack's slot or the dodge's does nothing. See issue #81.
func (g *game) fightBarClick(hit, away bool) (bool, bool) {
	if g.onSlot == 0 || !(hit || away) {
		return hit, away
	}
	if row := g.row(); hit && g.onSlot <= len(row) {
		if sl := row[g.onSlot-1]; sl.kind == skillSlot {
			g.tryAim(sl.skill)
		}
	}
	return false, false
}
