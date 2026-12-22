package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheToolbarClearsAndMirrorsTheRoomAsSteps(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	// Not in the workshop: nothing.
	s.Handle(ann.who, proto.ClearRoom{})
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	w := s.workshop(ann.who)
	cell := [3]int{workshop.Min + 2, workshop.Floor, workshop.Min + 20}
	s.Handle(ann.who, proto.EditStep{})
	s.Handle(ann.who, proto.Place{Cell: cell, Size: 1, Block: world.Brick})
	s.Events(ann.who)
	s.Snapshot()

	s.Handle(ann.who, proto.MirrorRoom{Axis: 0})
	far := workshop.Min + workshop.Size - 1 - 2
	if w.At(cell[0], cell[1], cell[2]) != world.Air || w.At(far, cell[1], cell[2]) != world.Brick {
		t.Fatal("the room was not mirrored on x")
	}
	if !s.Changed() || len(s.Events(ann.who)) == 0 {
		t.Error("a mirror is not saved, or the room was not sent")
	}
	s.Handle(ann.who, proto.MirrorRoom{Axis: 1}) // not an axis
	s.Handle(ann.who, proto.ClearRoom{})
	if w.At(far, cell[1], cell[2]) != world.Air {
		t.Fatal("the room was not cleared")
	}
	if w.At(workshop.Min+1, workshop.Floor-1, workshop.Min+1) == world.Air {
		t.Error("clearing took the floor")
	}
	s.Handle(ann.who, proto.Undo{})
	s.Handle(ann.who, proto.Undo{})
	if w.At(cell[0], cell[1], cell[2]) != world.Brick {
		t.Error("undoing the clear and the mirror did not give the build back")
	}
}

func TestAMirrorNeverPutsABlockInABody(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	w := s.workshop(ann.who)
	cell := [3]int{workshop.Min + 2, workshop.Floor, workshop.Min + 20}
	s.Handle(ann.who, proto.Place{Cell: cell, Size: 1, Block: world.Brick})
	far := workshop.Min + workshop.Size - 1 - 2
	p := s.at(ann.who)
	p.pos = [3]float64{float64(far) + 0.5, float64(cell[1]), float64(cell[2]) + 0.5}
	steps := len(p.history.undo)
	s.Handle(ann.who, proto.MirrorRoom{Axis: 0})
	if w.At(far, cell[1], cell[2]) != world.Air || w.At(cell[0], cell[1], cell[2]) != world.Brick {
		t.Error("the mirror put a block where she stands, or lost the build")
	}
	if len(p.history.undo) != steps {
		t.Error("a refused mirror made a step")
	}
}

func TestBoxFillReplaceCopyAndPaste(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	// Not in the workshop: nothing.
	s.Handle(ann.who, proto.CopyBox{Lo: workshop.Lo, Hi: workshop.Hi})
	if s.at(ann.who).clipboard != nil {
		t.Fatal("a box was copied outside the workshop")
	}
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	w := s.workshop(ann.who)
	m := workshop.Min
	f := workshop.Floor
	// A box that reaches out of the room: only the room's part is filled.
	s.Handle(ann.who, proto.FillBox{Lo: [3]int{m - 5, f, m + 2}, Hi: [3]int{m + 2, f + 1, m + 3}, Block: world.Brick})
	if w.At(m, f, m+2) != world.Brick || w.At(m+1, f, m+2) != world.Brick || w.At(m-1, f, m+2) != world.Air {
		t.Fatal("the fill did not fill the room's part of the box only")
	}
	s.Handle(ann.who, proto.ReplaceBox{Lo: [3]int{m, f, m + 2}, Hi: [3]int{m + 1, f + 1, m + 3}, From: world.Brick, To: world.Planks})
	if w.At(m, f, m+2) != world.Planks || w.At(m+1, f, m+2) != world.Brick {
		t.Fatal("the replace did not change only its box")
	}
	s.Handle(ann.who, proto.CopyBox{Lo: [3]int{m, f, m + 2}, Hi: [3]int{m + 2, f + 1, m + 3}})
	clip := s.at(ann.who).clipboard
	if clip == nil || clip.Blocks != 2 {
		t.Fatalf("the copy is %+v", clip)
	}
	at := [3]int{m + 10, f, m + 10}
	s.Handle(ann.who, proto.Stamp{Slot: build.Clipboard, At: at})
	if w.At(m+9, f, m+10) == world.Air && w.At(m+10, f, m+10) == world.Air {
		t.Error("the copy was not pasted")
	}
	// Each is one step: undo the paste, the replace and the fill.
	for range 3 {
		s.Handle(ann.who, proto.Undo{})
	}
	if w.At(m, f, m+2) != world.Air || w.At(m+10, f, m+10) != world.Air || w.At(m+9, f, m+10) != world.Air {
		t.Error("undo did not take back the fill, the replace and the paste")
	}
	// An empty box keeps the copy there was.
	s.Handle(ann.who, proto.CopyBox{Lo: [3]int{m + 20, f + 20, m + 20}, Hi: [3]int{m + 21, f + 21, m + 21}})
	if s.at(ann.who).clipboard != clip {
		t.Error("copying an empty box lost the copy")
	}
}

func TestUndoTakesBackTheLastCopyPlacedOnTheLand(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	base := [3]int{workshop.Min + 10, workshop.Floor, workshop.Min + 10}
	s.Handle(ann.who, proto.Place{Cell: base, Size: 2, Block: world.Brick})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 0, Name: "Cube"})
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	s.Events(ann.who)
	bob.hear()

	// Nothing placed yet: Undo does nothing.
	if n := s.Handle(ann.who, proto.Undo{}); n != 0 {
		t.Fatalf("undo with no copy changed %d", n)
	}
	hers := own(s, ann.who)
	hers[1] += 2
	if n := s.Handle(ann.who, proto.Stamp{Slot: 0, At: hers}); n != 8 {
		t.Fatalf("the stamp placed %d blocks", n)
	}
	bob.hear()
	if bob.world.At(hers[0], hers[1], hers[2]) != world.Brick {
		t.Fatal("Bob does not see the copy")
	}
	// One of its blocks is broken: Undo leaves that cell as it is.
	s.Handle(ann.who, proto.Break{Cell: hers, Size: 1})
	if n := s.Handle(ann.who, proto.Undo{}); n != 7 {
		t.Fatalf("undo took back %d blocks, want 7", n)
	}
	bob.hear()
	if bob.world.At(hers[0]-1, hers[1]+1, hers[2]-1) != world.Air {
		t.Error("Bob still sees the copy")
	}
	if !s.Changed() {
		t.Error("taking back a copy is not saved")
	}
	// Once only.
	s.Handle(ann.who, proto.Stamp{Slot: 0, At: hers})
	s.Handle(ann.who, proto.Undo{})
	if n := s.Handle(ann.who, proto.Undo{}); n != 0 {
		t.Errorf("a second undo took back %d", n)
	}
}
