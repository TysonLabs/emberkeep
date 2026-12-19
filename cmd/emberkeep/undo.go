package main

import "github.com/TysonLabs/emberkeep/internal/proto"

// Undo and redo in the workshop (#296): the server keeps the steps (see
// internal/server/undo.go) and sends the room back as it was. The game
// says where a step begins: a press of a mouse button, not its repeats,
// so one press or one held drag is one step.

// markStep tells the server that a new step begins, when a mouse button
// is pressed in the workshop with the mouse turning the view.
func (g *game) markStep(captured bool, press [2]bool) {
	if g.at.realm == proto.Workshop && captured && (press[0] || press[1]) {
		g.tell(proto.EditStep{})
	}
}

// undoKeys takes Ctrl+Z (undo), and Ctrl+Y or Ctrl+Shift+Z (redo), in the
// workshop. On the land Ctrl+Z takes back the last copy placed
// (placing.go).
func (g *game) undoKeys(ctrl, shift, z, y bool) {
	if !ctrl {
		return
	}
	if g.at.realm != proto.Workshop {
		if z && !shift {
			g.undoCopy()
		}
		return
	}
	switch {
	case z && !shift:
		g.undo()
	case y, z && shift:
		g.redo()
	}
}

// undo asks the server to take back the last step in the workshop.
func (g *game) undo() {
	if g.at.realm == proto.Workshop && !g.busy() {
		g.tell(proto.Undo{})
	}
}

// redo asks the server to do again the step undo took back.
func (g *game) redo() {
	if g.at.realm == proto.Workshop && !g.busy() {
		g.tell(proto.Redo{})
	}
}
