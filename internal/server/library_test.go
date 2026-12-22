package server

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheLibraryRenamesCopiesAndKeepsAHundred(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	s.Handle(ann.who, proto.Place{Cell: [3]int{workshop.Min + 3, workshop.Floor, workshop.Min + 3}, Size: 1, Block: world.Brick})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 99, Name: "Last"})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 0, Name: "First"})
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	s.Events(ann.who)
	s.Snapshot()

	// From the land: a bad name, an empty slot and a slot past the last
	// change nothing.
	for _, r := range []proto.Request{
		proto.RenameBlueprint{Slot: 99, Name: "no!"},
		proto.RenameBlueprint{Slot: 5, Name: "Empty"},
		proto.RenameBlueprint{Slot: build.Slots, Name: "Past"},
		proto.DuplicateBlueprint{Slot: 5},
		proto.DuplicateBlueprint{Slot: -1},
	} {
		s.Handle(ann.who, r)
	}
	if s.Changed() || len(blueprintsIn(s.Events(ann.who))) != 0 || s.at(ann.who).names[99] != "Last" {
		t.Fatal("a request that is not allowed changed the library")
	}
	s.Handle(ann.who, proto.RenameBlueprint{Slot: 99, Name: "  Big   house "})
	if b := blueprintEvents(s.Events(ann.who))[99]; b.Name != "Big house" || len(b.Data) == 0 || !s.Changed() {
		t.Fatalf("the rename answered %+v", b)
	}
	s.Handle(ann.who, proto.DuplicateBlueprint{Slot: 99})
	copied := blueprintEvents(s.Events(ann.who))
	if b, ok := copied[1]; !ok || b.Name != "Big house" || !bytes.Equal(b.Data, s.at(ann.who).blueprints[99]) || s.at(ann.who).shapes[1] == nil {
		t.Fatalf("the copy went to %v", copied)
	}

	// The last slot is saved and read again.
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if p := loaded.players[ann.who-1]; p.names[99] != "Big house" || p.shapes[99] == nil || p.names[1] != "Big house" {
		t.Error("the library was not saved")
	}

	// A full library copies nothing.
	p := s.at(ann.who)
	for i := range p.shapes {
		p.setBlueprint(i, "Full", p.blueprints[99])
	}
	s.Events(ann.who)
	s.Handle(ann.who, proto.DuplicateBlueprint{Slot: 3})
	if len(blueprintsIn(s.Events(ann.who))) != 0 {
		t.Error("a full library made a copy")
	}
}
