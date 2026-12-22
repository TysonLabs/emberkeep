package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestUndoAndRedoInTheWorkshop(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	at := func(x int) world.BlockID {
		return s.workshop(ann.who).At(workshop.Min+x, workshop.Floor, workshop.Min+20)
	}
	place := func(x int) {
		s.Handle(ann.who, proto.Place{Cell: [3]int{workshop.Min + x, workshop.Floor, workshop.Min + 20}, Size: 1, Block: world.Brick})
	}
	// Undo with nothing done does nothing.
	s.Handle(ann.who, proto.Undo{})

	// One press: one block. Then a held drag: three blocks, one step.
	s.Handle(ann.who, proto.EditStep{})
	place(1)
	s.Handle(ann.who, proto.EditStep{})
	place(3)
	place(4)
	place(5)
	s.Events(ann.who)
	s.Snapshot()

	s.Handle(ann.who, proto.Undo{})
	if at(1) != world.Brick || at(3) != world.Air || at(5) != world.Air {
		t.Fatal("undo did not take back the whole drag, or took more")
	}
	if !s.Changed() {
		t.Error("an undo is not saved")
	}
	told := false
	for _, e := range s.Events(ann.who) {
		if c, ok := e.(proto.Chunk); ok && c.At == workshop.Chunk {
			told = true
		}
	}
	if !told {
		t.Error("the game was not sent the room")
	}
	s.Handle(ann.who, proto.Undo{})
	if at(1) != world.Air {
		t.Fatal("the second undo did not take back the first press")
	}
	s.Handle(ann.who, proto.Redo{})
	s.Handle(ann.who, proto.Redo{})
	if at(1) != world.Brick || at(4) != world.Brick {
		t.Fatal("redo did not do both steps again")
	}
	s.Handle(ann.who, proto.Redo{}) // nothing left to redo
	if at(5) != world.Brick {
		t.Fatal("a redo with nothing to redo changed the room")
	}

	// A new step forgets what could be redone.
	s.Handle(ann.who, proto.Undo{})
	s.Handle(ann.who, proto.EditStep{})
	place(8)
	s.Handle(ann.who, proto.Redo{})
	if at(3) != world.Air || at(8) != world.Brick {
		t.Fatal("a redo after a new step brought back an old one")
	}

	// Undo is for the workshop: on the land it does nothing.
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	s.Handle(ann.who, proto.Undo{})
	if at(8) != world.Brick {
		t.Error("undo on the land changed the workshop")
	}
}

func TestLoadingABlueprintIsOneStepToUndo(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	a := [3]int{workshop.Min + 3, workshop.Floor, workshop.Min + 20}
	b := [3]int{workshop.Min + 9, workshop.Floor, workshop.Min + 20}
	s.Handle(ann.who, proto.EditStep{})
	s.Handle(ann.who, proto.Place{Cell: a, Size: 1, Block: world.Brick})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 0, Name: "A"})
	s.Handle(ann.who, proto.EditStep{})
	s.Handle(ann.who, proto.Break{Cell: a, Size: 1})
	s.Handle(ann.who, proto.Place{Cell: b, Size: 1, Block: world.Planks})
	s.Handle(ann.who, proto.LoadBlueprint{Slot: 0})
	w := s.workshop(ann.who)
	if w.At(a[0], a[1], a[2]) != world.Brick || w.At(b[0], b[1], b[2]) != world.Air {
		t.Fatal("the blueprint did not load")
	}
	// The next edit, with no EditStep between, is still a step of its own.
	s.Handle(ann.who, proto.Place{Cell: b, Size: 1, Block: world.Stone})
	s.Handle(ann.who, proto.Undo{})
	if w.At(b[0], b[1], b[2]) != world.Air || w.At(a[0], a[1], a[2]) != world.Brick {
		t.Fatal("undo after a load took back more than the edit after it")
	}
	s.Handle(ann.who, proto.Undo{})
	if w.At(a[0], a[1], a[2]) != world.Air || w.At(b[0], b[1], b[2]) != world.Planks {
		t.Error("undo did not take back the load")
	}
}

func TestUndoNeverPutsABlockInABody(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	cell := [3]int{workshop.Min + 6, workshop.Floor, workshop.Min + 6}
	s.Handle(ann.who, proto.EditStep{})
	s.Handle(ann.who, proto.Place{Cell: cell, Size: 1, Block: world.Brick})
	s.Handle(ann.who, proto.EditStep{})
	s.Handle(ann.who, proto.Break{Cell: cell, Size: 1})
	// She stands where the block was.
	p := s.at(ann.who)
	p.pos = [3]float64{float64(cell[0]) + 0.5, float64(cell[1]), float64(cell[2]) + 0.5}
	s.Handle(ann.who, proto.Undo{})
	if s.workshop(ann.who).At(cell[0], cell[1], cell[2]) != world.Air {
		t.Error("undo put a block where she stands")
	}
	if len(p.history.undo) != 2 {
		t.Errorf("a refused undo lost its step: %d left", len(p.history.undo))
	}
}

func TestTheUndoHistoryIsCapped(t *testing.T) {
	t.Parallel()
	var h history
	for i := 0; i < maxSteps+5; i++ {
		h.push([]byte{byte(i)})
	}
	if len(h.undo) != maxSteps || h.undo[0][0] != 5 || h.undo[maxSteps-1][0] != maxSteps+4 {
		t.Errorf("the history keeps %d steps, from %d", len(h.undo), h.undo[0][0])
	}
}
