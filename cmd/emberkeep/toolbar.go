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
	tools
)

// toolNames are the toolbar's words.
var toolNames = [tools]string{
	toolUndo:    "Undo",
	toolRedo:    "Redo",
	toolSave:    "Save",
	toolSaveNew: "Save as new",
	toolLoad:    "Load",
	toolMirrorX: "Mirror X",
	toolMirrorZ: "Mirror Z",
	toolClear:   "Clear room",
}

// toolbar is the toolbar's state: the button that asked to be sure, plus
// one; its next click does what it asked. 0 for none.
type toolbar struct {
	asking int
}

// toolLabel gives a button's words: what it asks, while it asks.
func (g *game) toolLabel(t tool) string {
	if g.tools.asking != int(t)+1 {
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
	if !ask || g.tools.asking == int(t)+1 {
		g.tools.asking = 0
		return true
	}
	g.tools.asking = int(t) + 1
	return false
}

// useTool does what a toolbar button does.
func (g *game) useTool(t tool) {
	if g.at.realm != proto.Workshop || g.busy() {
		return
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
			g.say(fmt.Sprintf("Blueprint %d is empty: press X and choose one", g.chosenPlan+1))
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
	}
}

// toolbarTop is the toolbar's distance from the top of the screen.
const toolbarTop = 16

// drawToolbar draws the workshop's toolbar and does what is clicked. A
// line under it says how to use it while the mouse turns the view.
func (s *scene) drawToolbar(g *game, free bool) {
	k := s.hud
	widths := [tools]float32{}
	total := float32(0)
	for t := tool(0); t < tools; t++ {
		widths[t] = max(k.Measure(g.toolLabel(t), ui.Heading, ui.Strong), k.Measure(toolNames[t], ui.Heading, ui.Strong)) + 32
		total += widths[t]
	}
	total += float32(tools-1) * barGap
	x := (k.W() - total) / 2
	for t := tool(0); t < tools; t++ {
		kind := ui.Quiet
		if g.tools.asking == int(t)+1 {
			kind = ui.Destructive
		}
		if k.Button(ui.Rect{X: x, Y: toolbarTop, W: widths[t], H: ui.ButtonHeight}, g.toolLabel(t), kind, true) {
			g.useTool(t)
		}
		x += widths[t] + barGap
	}
	if !free {
		hint := "Hold Left Alt to use the toolbar"
		w := k.Measure(hint, ui.Small, ui.Plain)
		k.Label((k.W()-w)/2, toolbarTop+ui.ButtonHeight+6, hint, ui.Small, ui.Plain, ui.TextDim)
	}
}
