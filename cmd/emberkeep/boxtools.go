package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The toolbar's second row (#296): a box of the room to fill, replace in
// or copy, the copy to paste, and the layer slicer. Select box, then
// click two blocks: they are the box's opposite corners. The box shows as
// a blue outline. Fill uses the block chosen in the build bar; Replace
// makes every block like the first corner's into it. Paste places the
// copy like a blueprint. Hide layer and Show layer hide the room's top
// layers, to build inside; hidden blocks cannot be aimed at.

// selection is the box being chosen: its corners, and how many are set.
type selection struct {
	corners [2][3]int
	set     int
}

// box gives the selected box, inside the room: lo inside, hi just past.
// ok is false until both corners are set.
func (s selection) box() (lo, hi [3]int, ok bool) {
	if s.set < 2 {
		return lo, hi, false
	}
	a, b := s.corners[0], s.corners[1]
	for i := range lo {
		lo[i], hi[i] = min(a[i], b[i]), max(a[i], b[i])+1
	}
	return build.Within(lo, hi, workshop.Lo, workshop.Hi)
}

// shown gives the box to outline: the selection, or its first corner
// alone while the second is chosen.
func (s selection) shown() (lo, hi [3]int, ok bool) {
	if s.set == 1 {
		c := s.corners[0]
		return c, [3]int{c[0] + 1, c[1] + 1, c[2] + 1}, true
	}
	return s.box()
}

// markCorner sets a corner of the box at a cell, from a click while
// selecting: the first, then the second; a third click starts again.
func (g *game) markCorner(cell [3]int) {
	// buildButtons sees the captured click before it is routed here. Forget
	// its held state so this same press cannot start building after the
	// second corner ends selection.
	g.hold = [2]holdRepeat{}
	if _, _, in := build.Within(cell, [3]int{cell[0] + 1, cell[1] + 1, cell[2] + 1}, workshop.Lo, workshop.Hi); !in {
		g.say("Choose a block inside the room")
		return
	}
	if g.sel.set == 2 {
		g.sel.set = 0
	}
	g.sel.corners[g.sel.set] = cell
	g.sel.set++
	if g.sel.set == 2 {
		g.selecting = false // the box is chosen: back to building
		lo, hi, _ := g.sel.box()
		g.say(fmt.Sprintf("Box chosen: %d by %d by %d", hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2]))
	}
}

// toolUsable says whether a toolbar button can be used now.
func (g *game) toolUsable(t tool) bool {
	_, _, boxed := g.sel.box()
	switch t {
	case toolFill, toolReplace, toolCopy:
		return boxed
	case toolPaste:
		return g.clipboard != nil
	case toolHideLayer:
		return g.slice != 1 && g.topLayer() > 1
	case toolShowLayer:
		return g.slice != 0
	}
	return true
}

// useBoxTool does what a button of the second row does.
func (g *game) useBoxTool(t tool) {
	if !g.toolUsable(t) {
		return
	}
	lo, hi, _ := g.sel.box()
	switch t {
	case toolSelect:
		g.selecting = !g.selecting
		if g.selecting {
			g.sel = selection{}
			g.pasting = false
			g.say("Click two blocks: the corners of the box")
		}
	case toolFill:
		block := g.block()
		if block == world.Air {
			g.say("Choose a block on your build bar first")
			return
		}
		g.tell(proto.FillBox{Lo: lo, Hi: hi, Block: block})
		g.say("Filled the box with " + title(block.String()))
	case toolReplace:
		from, to := g.valley.At(g.sel.corners[0][0], g.sel.corners[0][1], g.sel.corners[0][2]), g.block()
		if to == world.Air {
			g.say("Choose a block on your build bar first")
			return
		}
		if from == world.Air || from == to {
			g.say("Make the first corner the block to replace, then choose the new one")
			return
		}
		g.tell(proto.ReplaceBox{Lo: lo, Hi: hi, From: from, To: to})
		g.say(fmt.Sprintf("Replaced %s with %s", title(from.String()), title(to.String())))
	case toolCopy:
		shape, err := build.ReadBlueprint(build.TakeBox(g.valley, workshop.Chunk, lo, hi))
		if err != nil || shape == nil {
			g.say("The box is empty: nothing to copy")
			return
		}
		g.clipboard = shape
		g.tell(proto.CopyBox{Lo: lo, Hi: hi})
		g.say("Copied. Click Paste to place the copy")
	case toolPaste:
		g.pasting, g.selecting = true, false
		g.say("Right-click to place the copy. G turns it")
	case toolHideLayer:
		if g.slice == 0 {
			g.slice = g.topLayer()
		}
		g.slice--
	case toolShowLayer:
		if g.slice++; g.slice >= g.topLayer() {
			g.slice = 0 // all of them
		}
	}
}

// topLayer gives how many layers of the room have something in them,
// counted from the floor.
func (g *game) topLayer() int {
	for y := workshop.Floor + workshop.Height - 1; y >= workshop.Floor; y-- {
		for z := workshop.Min; z < workshop.Min+workshop.Size; z++ {
			for x := workshop.Min; x < workshop.Min+workshop.Size; x++ {
				if g.valley.At(x, y, z) != world.Air || len(g.valley.Fittings(x, y, z)) > 0 {
					return y - workshop.Floor + 1
				}
			}
		}
	}
	return 0
}

// shownLayers gives how many of the room's layers are drawn and can be
// aimed at: 0 for all of them, and always 0 outside the workshop.
func (g *game) shownLayers() int {
	if g.at.realm != proto.Workshop {
		return 0
	}
	return g.slice
}

// aimWorld gives the world the pointer aims at: the room without its
// hidden layers while some are hidden.
func (g *game) aimWorld() *world.World {
	if n := g.shownLayers(); n > 0 {
		return workshop.Sliced(g.valley, n)
	}
	return g.valley
}

// planShape gives the shape a place copies while planning, and the slot
// to ask the server for: the copy while pasting, else the blueprint of the
// chosen bar slot (#311). It is nil while that slot is being saved.
func (g *game) planShape() (*build.Shape, int) {
	if g.pasting {
		return g.clipboard, build.Clipboard
	}
	plan, ok := g.barPlan()
	if !ok {
		return nil, 0
	}
	if free := keep.Free(plan); free != nil {
		return free.Shape, plan
	}
	return g.blueprints[plan], plan
}

// boxHint gives the line under the toolbar while the mouse is free.
func (g *game) boxHint() string {
	switch {
	case g.selecting && g.sel.set == 1:
		return "Click the box's other corner"
	case g.selecting:
		return "Click a block: one corner of the box"
	case g.shownLayers() > 0:
		return fmt.Sprintf("Showing layers 1 to %d", g.shownLayers())
	}
	return ""
}

// leaveBoxTools forgets the box, the paste and the slice: on leaving the
// workshop. The copy is kept.
func (g *game) leaveBoxTools() {
	g.sel, g.selecting, g.pasting, g.slice = selection{}, false, false, 0
}
