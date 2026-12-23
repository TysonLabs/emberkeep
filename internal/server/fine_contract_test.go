//go:build w3

package server

// What the server builder must make true (docs/fine-building.md). Run with
// go test -tags w3 -run TestFine ./internal/server. When they pass, take the
// tag off.

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

var (
	fineLamp   = world.Fitting{ID: world.LitFitting, At: [3]uint8{4, 4, 4}}
	fineBarrel = world.Fitting{ID: 7, At: [3]uint8{8, 0, 8}, Turn: 1}
)

// fineTwo gives a server with Ann and Bob on it, and a place on her land.
func fineTwo(t *testing.T) (s *Server, ann, bob *client, at [3]int) {
	t.Helper()
	s = newServer(t, 2)
	ann, bob = join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	at = own(s, ann.who)
	at[1]++
	return s, ann, bob, at
}

// A keeper places and takes fittings on their own land only; everyone sees
// it; it is saved.
func TestFineFittingsOnOwnLandOnly(t *testing.T) {
	t.Parallel()
	s, ann, bob, at := fineTwo(t)
	for _, f := range []world.Fitting{fineLamp, fineBarrel} {
		if s.Handle(ann.who, proto.PlaceFitting{Cell: at, Fitting: f}) != 1 {
			t.Fatalf("%+v was not placed on her own land", f)
		}
	}
	ann.hear()
	bob.hear()
	if len(bob.world.Fittings(at[0], at[1], at[2])) != 2 {
		t.Fatal("Bob does not see them")
	}
	his := own(s, bob.who)
	for _, r := range []proto.Request{
		proto.PlaceFitting{Cell: at, Fitting: fineLamp},
		proto.PlaceFitting{Cell: his, Fitting: fineLamp},
		proto.PlaceFitting{Cell: at, Fitting: world.Fitting{ID: 2999}},
		proto.TakeFitting{Cell: at, Fitting: world.Fitting{ID: 9}},
	} {
		if n := s.Handle(ann.who, r); n != 0 {
			t.Errorf("%+v changed %d blocks", r, n)
		}
	}
	if s.Handle(bob.who, proto.TakeFitting{Cell: at, Fitting: fineLamp}) != 0 {
		t.Error("Bob took her lamp")
	}
	var buf bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	if l, err := Load(&buf, 0); err != nil || len(l.World().Fittings(at[0], at[1], at[2])) != 2 {
		t.Errorf("the fittings were not saved: %v", err)
	}
	if s.Handle(ann.who, proto.TakeFitting{Cell: at, Fitting: fineLamp}) != 1 {
		t.Error("she could not take her own lamp")
	}
	// A refused request puts the asking game's own copy right.
	ann.hear()
	ann.world.AddFitting(his[0], his[1], his[2], fineLamp)
	s.Handle(ann.who, proto.PlaceFitting{Cell: his, Fitting: fineLamp})
	ann.hear()
	bob.hear()
}

// An edit of one block tells the block, not its chunk.
func TestFineEditsTellOneBlock(t *testing.T) {
	t.Parallel()
	s, ann, bob, at := fineTwo(t)
	for i, r := range []proto.Request{
		proto.PlacePiece{Cell: at, Size: 4, Block: world.Stone},
		proto.PlacePiece{Cell: at, Sub: [3]int{4, 0, 0}, Size: 4, Block: world.Planks},
		proto.Paint{Cell: at, Sub: [3]int{0, 0, 0}, Size: 1, Block: world.Brick},
		proto.PlaceFitting{Cell: at, Fitting: world.Fitting{ID: 7, At: [3]uint8{8, 8, 8}}},
		proto.BreakPiece{Cell: at, Size: 2},
	} {
		if s.Handle(ann.who, r) != 1 {
			t.Fatalf("request %d: %+v did not change one block", i, r)
		}
		bob.hear()
		if bob.chunks != 0 || bob.cells != 1 {
			t.Errorf("request %d told %d chunks and %d blocks, want one block", i, bob.chunks, bob.cells)
		}
		ann.hear()
	}
}

// Paint changes the type and not the shape, on the painter's land only.
func TestFinePaint(t *testing.T) {
	t.Parallel()
	s, ann, bob, at := fineTwo(t)
	s.Handle(ann.who, proto.PlacePiece{Cell: at, Size: 4, Block: world.Stone})
	if s.Handle(bob.who, proto.Paint{Cell: at, Size: world.Parts, Block: world.Brick}) != 0 {
		t.Error("Bob painted her block")
	}
	for _, r := range []proto.Paint{
		{Cell: at, Size: 5, Block: world.Brick}, {Cell: at, Size: world.Parts, Block: world.Water},
		{Cell: at, Sub: [3]int{9, 0, 0}, Size: 1, Block: world.Brick}, {Cell: at, Size: 1 << 20, Block: world.Brick},
	} {
		if s.Handle(ann.who, r) != 0 {
			t.Errorf("%+v was done", r)
		}
	}
	if s.Handle(ann.who, proto.Paint{Cell: at, Size: world.Parts, Block: world.Brick}) != 1 || s.World().At(at[0], at[1], at[2]) != world.Brick || s.World().PartAt(at[0], at[1], at[2]).Left() != 64 {
		t.Error("her block is not painted, or lost its shape")
	}
}

// Undo and Redo work on the land as in the workshop, a press at a time,
// and leave alone what somebody else, or a later edit, changed.
func TestFineUndoOnTheLand(t *testing.T) {
	t.Parallel()
	s, ann, _, at := fineTwo(t)
	before := s.World().Clone()
	press := func(rs ...proto.Request) {
		t.Helper()
		s.Handle(ann.who, proto.EditStep{})
		for _, r := range rs {
			if s.Handle(ann.who, r) == 0 {
				t.Fatalf("%+v did nothing", r)
			}
		}
	}
	press(proto.PlacePiece{Cell: at, Size: 4, Block: world.Stone}, proto.PlacePiece{Cell: at, Sub: [3]int{4, 0, 0}, Size: 4, Block: world.Planks})
	one := s.World().Clone()
	press(proto.PlaceFitting{Cell: [3]int{at[0], at[1] + 1, at[2]}, Fitting: fineBarrel})
	press(proto.Break{Cell: at, Size: 1})
	two := s.World().Clone()
	for range 2 {
		s.Handle(ann.who, proto.Undo{})
	}
	if !s.World().Same(one) {
		t.Fatal("two presses undone is not the first press")
	}
	s.Handle(ann.who, proto.Undo{})
	if !s.World().Same(before) {
		t.Fatal("all undone is not the land as it was")
	}
	for range 4 {
		s.Handle(ann.who, proto.Redo{})
	}
	if !s.World().Same(two) {
		t.Fatal("all done again is not the land as it became")
	}
	ann.hear()
}
