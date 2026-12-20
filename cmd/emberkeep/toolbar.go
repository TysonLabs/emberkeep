package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/workshop"
)

// The workshop's toolbar (#296): a row of buttons at the top of the
// screen, used without the Game Guide, with the mouse free (hold Left
// Alt). Save and Load work on the blueprint chosen in the build bar.
// Buttons that would lose something ask first, as the Guide's do.

// tool is a button of the toolbar.
type tool int

const (
	toolUndo tool = iota
	toolRedo
	toolSave
	toolSaveNew
	toolLoad
	toolMirrorX
	toolMirrorZ
	toolClear
	// The second row: a box of the room, and the layers shown (boxtools.go).
	toolSelect
	toolFill
	toolReplace
	toolCopy
	toolPaste
	toolHideLayer
	toolShowLayer
	tools
)

// toolNames are the toolbar's words.
var toolNames = [tools]string{
	toolUndo:      "Undo",
	toolRedo:      "Redo",
	toolSave:      "Save",
	toolSaveNew:   "Save as new",
	toolLoad:      "Load",
	toolMirrorX:   "Mirror X",
	toolMirrorZ:   "Mirror Z",
	toolClear:     "Clear room",
	toolSelect:    "Select box",
	toolFill:      "Fill",
	toolReplace:   "Replace",
	toolCopy:      "Copy",
	toolPaste:     "Paste",
	toolHideLayer: "Hide layer",
	toolShowLayer: "Show layer",
}

// toolbar is the toolbar's state: the button that asked to be sure, plus
// one; its next click does what it asked. 0 for none.
type toolbar struct {
	asking int
	plan   int // the blueprint a Save question is about
}

// toolAsking says whether this button's question still applies. A Save
// question belongs to the blueprint that was chosen when it was asked.
func (g *game) toolAsking(t tool) bool {
	return g.tools.asking == int(t)+1 && (t != toolSave || g.tools.plan == g.chosenPlan)
}

// toolLabel gives a button's words: what it asks, while it asks.
func (g *game) toolLabel(t tool) string {
	if !g.toolAsking(t) {
		return toolNames[t]
	}
	switch t {
	case toolSave:
		return fmt.Sprintf("Replace %d?", g.chosenPlan+1)
	case toolLoad:
		return "Replace build?"
	case toolClear:
		return "Clear it all?"
	}
	return toolNames[t]
}

// sure says whether a button that asks first may go on: it asks on the
// first click, when ask is true, and goes on on the next.
func (g *game) sure(t tool, ask bool) bool {
	if !ask || g.toolAsking(t) {
		g.tools.asking = 0
		return true
	}
	g.tools.asking = int(t) + 1
	g.tools.plan = g.chosenPlan
	return false
}

// useTool does what a toolbar button does.
func (g *game) useTool(t tool) {
	if g.at.realm != proto.Workshop || g.busy() {
		return
	}
	if g.tools.asking == int(toolSave)+1 && g.tools.plan != g.chosenPlan {
		g.tools.asking = 0
	}
	if g.tools.asking != int(t)+1 {
		g.tools.asking = 0 // another button forgets the question
	}
	built := build.TakeBlueprint(g.valley, workshop.Chunk) != nil
	switch t {
	case toolUndo:
		g.undo()
	case toolRedo:
		g.redo()
	case toolSave:
		if g.shop.saving != 0 {
			return
		}
		slot := g.chosenPlan
		if !built {
			g.say("Build something first, then save it")
			return
		}
		if !g.sure(t, g.blueprints[slot] != nil) {
			return
		}
		name := fmt.Sprintf("Blueprint %d", slot+1)
		if g.blueprints[slot] != nil {
			name = g.blueprintNames[slot]
		}
		g.shop.ask = askReplace // asked already, here
		g.saveBlueprint(slot, name)
	case toolSaveNew:
		if g.shop.saving != 0 {
			return
		}
		if !built {
			g.say("Build something first, then save it")
			return
		}
		to := server.FirstEmpty(g.blueprints[:])
		if to < 0 {
			g.say(fmt.Sprintf("All %d blueprints are full: delete one in the Game Guide", build.Slots))
			return
		}
		g.saveBlueprint(to, fmt.Sprintf("Blueprint %d", to+1))
	case toolLoad:
		if g.blueprints[g.chosenPlan] == nil {
			g.say(fmt.Sprintf("Blueprint %d is empty: choose one on your build bar or in the Game Guide", g.chosenPlan+1))
			return
		}
		if !g.sure(t, built) {
			return
		}
		g.shop.ask = askLoad // asked already, here
		g.loadBlueprint(g.chosenPlan, !built)
	case toolMirrorX:
		g.tell(proto.MirrorRoom{Axis: 0})
	case toolMirrorZ:
		g.tell(proto.MirrorRoom{Axis: 2})
	case toolClear:
		if built && g.sure(t, true) {
			g.tell(proto.ClearRoom{})
		}
	default:
		g.useBoxTool(t)
	}
}

// toolbarTop is the toolbar's distance from the top of the screen.
const toolbarTop = 16

// toolbarPointerFree says whether the pointer can use the toolbar. Unlike
// the build bar, it is usable in first person too when Alt frees the mouse.
func (g *game) toolbarPointerFree(captured bool) bool {
	return !captured && !g.inMenu()
}

// toolRows are the toolbar's rows: the first button of each, and the
// first past the last row.
var toolRows = [...]tool{toolUndo, toolSelect, tools}

// toolbarBottom is the bottom of the toolbar's last row.
const toolbarBottom = float32(toolbarTop + (len(toolRows)-1)*(ui.ButtonHeight+barGap) - barGap)

// toolbarBoxes gives the toolbar's button boxes in design units: each row
// in the middle of the screen, one under the other.
func toolbarBoxes(g *game, width float32, measure func(string) float32) [tools]ui.Rect {
	var boxes [tools]ui.Rect
	y := float32(toolbarTop)
	for row := 0; row+1 < len(toolRows); row++ {
		first, past := toolRows[row], toolRows[row+1]
		total := float32(past-first-1) * barGap
		for t := first; t < past; t++ {
			boxes[t].W = max(measure(g.toolLabel(t)), measure(toolNames[t])) + 32
			total += boxes[t].W
		}
		x := (width - total) / 2
		for t := first; t < past; t++ {
			boxes[t].X, boxes[t].Y, boxes[t].H = x, y, ui.ButtonHeight
			x += boxes[t].W + barGap
		}
		y += ui.ButtonHeight + barGap
	}
	return boxes
}

// useToolbarAt uses the toolbar button under a point in design units.
// The HUD is show-only during play, so gameplay routes its mouse press
// here just as it separately routes presses on the build bar.
func (g *game) useToolbarAt(boxes [tools]ui.Rect, x, y float32) bool {
	for t := tool(0); t < tools; t++ {
		if boxes[t].Has(x, y) {
			g.useTool(t)
			return true
		}
	}
	return false
}

// drawToolbar draws the workshop's toolbar. A line under it says how to
// use it while the mouse turns the view.
func (s *scene) drawToolbar(g *game, free bool) {
	k := s.hud
	boxes := toolbarBoxes(g, k.W(), func(text string) float32 {
		return k.Measure(text, ui.Heading, ui.Strong)
	})
	for t := tool(0); t < tools; t++ {
		kind := ui.Quiet
		switch {
		case g.toolAsking(t):
			kind = ui.Destructive
		case t == toolSelect && g.selecting:
			kind = ui.Primary
		}
		k.Button(boxes[t], g.toolLabel(t), kind, g.toolUsable(t))
	}
	hint := g.boxHint()
	if !free {
		hint = "Hold Left Alt to use the toolbar"
	}
	if hint != "" {
		// On a panel: the sky and the build behind it are too light for it.
		w := k.Measure(hint, ui.Body, ui.Plain) + 2*barPad
		r := ui.Rect{X: (k.W() - w) / 2, Y: toolbarBottom + barGap, W: w, H: 7 * ui.Grid}
		k.PlainPanel(r)
		k.LabelIn(r, hint, ui.Body, ui.Plain, ui.Text)
	}
}
