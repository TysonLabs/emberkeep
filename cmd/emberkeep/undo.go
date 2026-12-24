package main

import "github.com/TysonLabs/emberkeep/internal/proto"

// Undo and redo (#296), in the workshop and on the player's own land (#459
// part 5): the server keeps the steps (see internal/server/undo.go) and
// sends the blocks back as they were. The game says where a step begins: a
// press of a mouse button, not its repeats, so one press or one held drag
// is one step.

// undoable says whether there is undo in the world the player is in.
func (g *game) undoable() bool { return g.at.realm == proto.Workshop || g.at.realm == proto.Land }

// markStep tells the server that a new step begins, when a mouse button
// is pressed with the mouse turning the view.
func (g *game) markStep(captured bool, press [2]bool) {
	if g.undoable() && captured && (press[0] || press[1]) {
		g.tell(proto.EditStep{})
	}
}

// undoKeys takes Ctrl+Z (undo), and Ctrl+Y or Ctrl+Shift+Z (redo).
func (g *game) undoKeys(ctrl, shift, z, y bool) {
	switch {
	case !ctrl:
	case z && !shift:
		g.undo()
	case y, z && shift:
		g.redo()
	}
}

// undo asks the server to take back the last step.
func (g *game) undo() {
	if g.undoable() && !g.busy() {
		g.tell(proto.Undo{})
	}
}

// redo asks the server to do again the step undo took back.
func (g *game) redo() {
	if g.undoable() && !g.busy() {
		g.tell(proto.Redo{})
	}
}
