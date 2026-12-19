package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheToolbarClearsAndMirrorsTheRoomAsSteps(t *testing.T) {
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
