package server

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func myBlocksIn(events []proto.Event) (out []proto.MyBlock) {
	for _, e := range events {
		if m, ok := e.(proto.MyBlock); ok {
			out = append(out, m)
		}
	}
	return out
}

func lava() myblock.Block {
	b := myblock.Blank(myblock.Small)
	b.Name = "Lava"
	for i := range b.Pixels {
		b.Pixels[i] = myblock.Orange
		if i%3 == 0 {
			b.Pixels[i] = myblock.Red
		}
	}
	return b
}

func TestOwnBlocksArePaintedToldPlacedAndSaved(t *testing.T) {
	s := newServer(t, 2)
	ann, bo := join(t, s, "Ann"), join(t, s, "Bo")
	ann.hear()
	bo.hear()

	// Pictures and slots that are not allowed change nothing.
	s.Snapshot()
	bad := lava()
	bad.Pixels[5] = byte(len(myblock.Palette))
	for _, r := range []proto.Request{
		proto.PaintBlock{Slot: 0, Block: bad},
		proto.PaintBlock{Slot: world.CustomSlots, Block: lava()},
		proto.PaintBlock{Slot: -1, Block: lava()},
		proto.PaintBlock{Slot: 0, Block: myblock.Block{Name: "Lava\n", Size: myblock.Small, Same: true, Pixels: make([]byte, 256)}},
		proto.ForgetBlock{Slot: 3},
	} {
		s.Handle(ann.who, r)
	}
	if s.Changed() || len(myBlocksIn(s.Events(ann.who))) != 0 {
		t.Fatal("a request that is not allowed changed a block")
	}

	// Ann paints slot 7: both players are told, in any world.
	s.Handle(bo.who, proto.Travel{To: proto.Workshop})
	s.Events(bo.who)
	s.Handle(ann.who, proto.PaintBlock{Slot: 7, Block: lava()})
	for _, c := range []*client{ann, bo} {
		got := myBlocksIn(s.Events(c.who))
		if len(got) != 1 || got[0].Who != ann.who || got[0].Slot != 7 || got[0].Block.Name != "Lava" {
			t.Fatalf("player %d was told %+v", c.who, got)
		}
	}
	mine, _ := world.Custom(ann.who-1, 7)

	// Ann places it on her land; Bo may not place Ann's block, nor Ann an
	// unpainted one of her own.
	at := own(s, ann.who)
	s.Handle(ann.who, proto.Place{Cell: at, Size: 1, Block: mine})
	if s.World().At(at[0], at[1], at[2]) != mine {
		t.Fatal("Ann's own block was not placed")
	}
	ann.hear()
	s.Handle(bo.who, proto.Travel{To: proto.Land})
	bo.hear()
	theirs := own(s, bo.who)
	unpainted, _ := world.Custom(ann.who-1, 8)
	s.Handle(bo.who, proto.Place{Cell: theirs, Size: 1, Block: mine})
	s.Handle(ann.who, proto.Place{Cell: [3]int{at[0] + 2, at[1], at[2]}, Size: 1, Block: unpainted})
	s.Handle(bo.who, proto.PlacePiece{Cell: theirs, Size: 1, Block: mine})
	if s.World().At(theirs[0], theirs[1], theirs[2]) != world.Air || s.World().At(at[0]+2, at[1], at[2]) != world.Air {
		t.Error("a block was placed by a player who may not use it")
	}

	// In her workshop, Fill takes her own painted block, not Bo's.
	s.Handle(bo.who, proto.PaintBlock{Slot: 0, Block: lava()})
	bos, _ := world.Custom(bo.who-1, 0)
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	lo := [3]int{workshop.Min + 2, workshop.Floor, workshop.Min + 2}
	hi := [3]int{lo[0] + 2, lo[1] + 1, lo[2] + 1}
	s.Handle(ann.who, proto.FillBox{Lo: lo, Hi: hi, Block: bos})
	if len(s.at(ann.who).history.undo) != 0 {
		t.Error("Ann filled a box with Bo's block")
	}
	s.Handle(ann.who, proto.FillBox{Lo: lo, Hi: hi, Block: mine})
	if len(s.at(ann.who).history.undo) != 1 {
		t.Error("Ann could not fill a box with her own block")
	}

	// Saved and read again; a player who joins is told every block.
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if b := loaded.players[ann.who-1].blocks[7]; b == nil || b.Name != "Lava" || !bytes.Equal(b.Pixels, lava().Pixels) {
		t.Fatalf("Ann's block was saved as %+v", b)
	}
	if loaded.World().At(at[0], at[1], at[2]) != mine {
		t.Error("the placed block was not saved")
	}
	// Bo's key joins as Bo: the events after the welcome include both
	// players' blocks.
	joined, err := loaded.Join(hello("Bo"))
	if err != nil {
		t.Fatal(err)
	}
	if got := myBlocksIn(loaded.Events(joined)); len(got) != 2 {
		t.Errorf("a player who joins is told %d blocks, want 2", len(got))
	}

	// Forgetting a slot tells everyone; the placed block stays.
	s.Events(bo.who)
	s.Handle(ann.who, proto.ForgetBlock{Slot: 7})
	if got := myBlocksIn(s.Events(bo.who)); len(got) != 1 || got[0].Block.Size != 0 {
		t.Errorf("Bo was told %+v", got)
	}
	if s.World().At(at[0], at[1], at[2]) != mine {
		t.Error("forgetting a block took the placed one away")
	}
}

func TestASaveFromBeforeOwnBlocksStillLoads(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	s.Handle(ann.who, proto.PaintBlock{Slot: 2, Block: lava()})
	var old bytes.Buffer
	if _, err := s.Snapshot().writeForm(&old, 3); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(old.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.players[0].blocks[2] != nil {
		t.Error("a form 3 save has own blocks")
	}
}
