package server

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// blueprintsIn gives the Blueprint events among a player's events.
func blueprintsIn(evs []proto.Event) map[int][]byte {
	out := map[int][]byte{}
	for _, e := range evs {
		if b, ok := e.(proto.Blueprint); ok {
			out[b.Slot] = append([]byte(nil), b.Data...)
		}
	}
	return out
}

func TestBlueprintsAreSavedInTheWorkshopAndStampedOnOwnLand(t *testing.T) {
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()

	// Saving is for the workshop alone.
	if s.Handle(ann.who, proto.SaveBlueprint{Slot: 0}); len(blueprintsIn(s.Events(ann.who))) != 0 {
		t.Fatal("a blueprint was saved on the land")
	}
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	s.Events(ann.who)
	// A small tower: 2 by 2, 4 high.
	base := [3]int{workshop.Min + 10, workshop.Floor, workshop.Min + 10}
	s.Handle(ann.who, proto.Place{Cell: base, Size: 2, Block: world.Brick})
	s.Handle(ann.who, proto.Place{Cell: [3]int{base[0], base[1] + 2, base[2]}, Size: 2, Block: world.Planks})
	s.Events(ann.who)
	for _, slot := range []int{-1, 8} {
		s.Handle(ann.who, proto.SaveBlueprint{Slot: slot})
	}
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 2})
	got := blueprintsIn(s.Events(ann.who))
	if len(got) != 1 || got[2] == nil {
		t.Fatalf("saving to slot 2 told her %d blueprints", len(got))
	}
	if shape := s.at(ann.who).shapes[2]; shape == nil || shape.Blocks != 16 || shape.Size(0) != [3]int{2, 4, 2} {
		t.Fatalf("the blueprint is %+v", shape)
	}

	// Home, she stamps it on her own land; Bob sees it.
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	s.Events(ann.who)
	bob.hear()
	hers := own(s, ann.who)
	hers[1] += 2 // clear of the ground
	if n := s.Handle(ann.who, proto.Stamp{Slot: 2, At: hers, Turn: 1}); n != 16 {
		t.Fatalf("the stamp placed %d blocks", n)
	}
	ann.hear() // her copy, with the chunks resent, is the server's
	bob.hear()
	if bob.world.At(hers[0], hers[1]+3, hers[2]) != world.Planks {
		t.Error("Bob does not see the top of her tower")
	}
	// Not on Bob's land, not from an empty slot, not from a slot that is none.
	his := own(s, bob.who)
	his[1] += 2
	// Her game stamps its own copy first; the refusal puts it right.
	build.Stamp(ann.world, s.at(ann.who).shapes[2], his, 0, nil)
	for _, r := range []proto.Stamp{{Slot: 2, At: his}, {Slot: 0, At: hers}, {Slot: 9, At: hers}, {Slot: -1, At: hers}} {
		if n := s.Handle(ann.who, r); n != 0 {
			t.Errorf("%+v placed %d", r, n)
		}
	}
	ann.hear()

	// Blueprints are saved with the world, and told again on joining.
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(loaded.players[ann.who-1].blueprints[2], got[2]) || loaded.players[ann.who-1].shapes[2] == nil {
		t.Fatal("her blueprint was not saved")
	}
	who, err := loaded.Join(hello("Ann"))
	if err != nil {
		t.Fatal(err)
	}
	if again := blueprintsIn(loaded.Events(who)); !bytes.Equal(again[2], got[2]) || len(again) != 1 {
		t.Error("joining again she was not told her blueprint")
	}

	// An empty workshop empties the slot.
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	s.Handle(ann.who, proto.Break{Cell: base, Size: 2})
	s.Handle(ann.who, proto.Break{Cell: [3]int{base[0], base[1] + 2, base[2]}, Size: 2})
	s.Events(ann.who)
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 2})
	if b, told := blueprintsIn(s.Events(ann.who))[2]; !told || len(b) != 0 || s.at(ann.who).shapes[2] != nil {
		t.Error("saving an empty workshop did not empty the slot")
	}
}

// formOne gives a saved world of form 1, as servers before blueprints
// wrote it: one hexagon, no players, no chunks.
func formOne(form uint64) []byte {
	var out bytes.Buffer
	out.WriteString(saveMagic)
	z := gzip.NewWriter(&out)
	for _, v := range []uint64{form, 7, 1, 0, 0} {
		z.Write(binary.AppendUvarint(nil, v))
	}
	z.Close()
	return out.Bytes()
}

func TestAWorldOfFormOneStillLoads(t *testing.T) {
	if _, err := Load(bytes.NewReader(formOne(1)), 0); err != nil {
		t.Errorf("form 1 does not load: %v", err)
	}
	if _, err := ReadLand(bytes.NewReader(formOne(1))); err != nil {
		t.Errorf("form 1's land does not read: %v", err)
	}
	if _, err := Load(bytes.NewReader(formOne(3)), 0); err == nil || !strings.Contains(err.Error(), "form 3") {
		t.Errorf("form 3 loaded: %v", err)
	}
}
