package server

import (
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Undo and redo in the workshop (#296, protocol 10). The room to build is
// one chunk, workshop.Chunk, so a step is the room's bytes from before
// it. A step begins with the first edit after an EditStep (the game sends
// one when a button is pressed), so the edits of one press or one held
// drag are one step. Loading a blueprint is a step of its own. The history
// is kept while the server runs and is not saved.

// maxSteps is the most steps a player can undo.
const maxSteps = 64

// history is a player's undo and redo in their workshop.
type history struct {
	undo, redo [][]byte // the room's bytes, the latest last
	open       bool     // a step is going on: more edits join it
}

// workshopEdit says whether a request edits the world it is asked in.
func workshopEdit(r proto.Request) bool {
	switch r.(type) {
	case proto.Break, proto.Place, proto.PlacePiece, proto.BreakPiece, proto.Stamp, proto.Chip:
		return true
	}
	return false
}

// push keeps the room as it was before a new step. A new step forgets
// what could be done again.
func (h *history) push(before []byte) {
	if len(h.undo) == maxSteps {
		h.undo = append(h.undo[:0], h.undo[1:]...)
	}
	h.undo = append(h.undo, before)
	h.redo = nil
}

// roomShape reads a room's own bytes: nil for an empty room.
func roomShape(room []byte) *build.Shape {
	s, _ := build.ReadBlueprint(room)
	return s
}

// roomBytes gives the bytes of the player's workshop room now.
func (s *Server) roomBytes(number int) []byte {
	c := workshop.Chunk
	return s.workshops[number].AppendChunk(nil, c[0], c[1], c[2])
}

// undoStep undoes (back) or redoes the player's last step in their own
// workshop: the room is put back as the step left it, and the step moves
// to the other list. It is refused, with StepAside, while something solid
// that is not there now would come back into a body.
func (s *Server) undoStep(p *player, back bool) {
	if workshopOwner(p.in) != p.number {
		return
	}
	from, to := &p.history.undo, &p.history.redo
	if !back {
		from, to = to, from
	}
	if len(*from) == 0 {
		return
	}
	room := (*from)[len(*from)-1]
	shape, err := build.ReadBlueprint(room)
	if err != nil {
		return // the room's own bytes: this does not happen
	}
	now := s.roomBytes(p.number)
	if shape.InTheWay(roomShape(now), workshop.Chunk, s.bodies(p.in)...) {
		p.out = append(p.out, proto.StepAside{})
		return
	}
	w, c := s.workshops[p.number], workshop.Chunk
	if w.LoadChunk(c[0], c[1], c[2], room) != nil {
		return
	}
	*from = (*from)[:len(*from)-1]
	*to = append(*to, now)
	p.history.open = false
	s.dirty = true
	p.out = sendChunk(p.out, proto.Chunk{At: c, Data: w.AppendChunk(nil, c[0], c[1], c[2])})
}

// roomStep does an edit of the whole room of the player's own workshop,
// as one step to undo: the toolbar's Clear and Mirror. The player is sent
// the room. An edit that would leave a solid block in a body is undone at
// once and answered with StepAside.
func (s *Server) roomStep(p *player, edit func(w *world.World) build.Edit) {
	if workshopOwner(p.in) != p.number {
		return
	}
	before := s.roomBytes(p.number)
	w, c := s.workshops[p.number], workshop.Chunk
	if edit(w).Changed == 0 {
		return
	}
	// Nothing solid may end up in a body: then the room is put back.
	now := s.roomBytes(p.number)
	if roomShape(now).InTheWay(roomShape(before), c, s.bodies(p.in)...) {
		w.LoadChunk(c[0], c[1], c[2], before)
		p.out = append(p.out, proto.StepAside{})
		return
	}
	p.history.push(before)
	p.history.open = false
	s.dirty = true
	p.out = sendChunk(p.out, proto.Chunk{At: c, Data: w.AppendChunk(nil, c[0], c[1], c[2])})
}

// copyBox keeps what is in a box of the player's own workshop as the
// player's copy, to paste with Stamp{Slot: build.Clipboard}. A box with
// nothing in it keeps the copy there was.
func (s *Server) copyBox(p *player, lo, hi [3]int) {
	if workshopOwner(p.in) != p.number {
		return
	}
	lo, hi, ok := build.Within(lo, hi, workshop.Lo, workshop.Hi)
	if !ok {
		return
	}
	data := build.TakeBox(s.workshops[p.number], workshop.Chunk, lo, hi)
	if shape, err := build.ReadBlueprint(data); err == nil && shape != nil {
		p.clipboard = shape
	}
}

// lastCopy is the last copy a player placed away from their workshop, in
// world in, for Undo there: one step back (#296).
type lastCopy struct {
	in     int
	placed build.Step
}
