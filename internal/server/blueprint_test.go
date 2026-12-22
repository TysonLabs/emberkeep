package server

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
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
	for _, b := range blueprintEvents(evs) {
		out[b.Slot] = b.Data
	}
	return out
}

// blueprintEvents gives the Blueprint events among a player's events, by
// slot, with their bytes copied.
func blueprintEvents(evs []proto.Event) map[int]proto.Blueprint {
	out := map[int]proto.Blueprint{}
	for _, e := range evs {
		if b, ok := e.(proto.Blueprint); ok {
			b.Data = append([]byte(nil), b.Data...)
			out[b.Slot] = b
		}
	}
	return out
}

func TestBlueprintsAreSavedInTheWorkshopAndStampedOnOwnLand(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()

	// Saving is for the workshop alone.
	if s.Handle(ann.who, proto.SaveBlueprint{Slot: 0, Name: "Tower"}); len(blueprintsIn(s.Events(ann.who))) != 0 {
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
	for _, slot := range []int{-1, build.Slots} {
		s.Handle(ann.who, proto.SaveBlueprint{Slot: slot, Name: "Tower"})
	}
	// A name that is not one saves nothing; a name is kept as CleanName
	// keeps it.
	for _, name := range []string{"", "   ", "no!", "a\nb", strings.Repeat("x", 25)} {
		s.Handle(ann.who, proto.SaveBlueprint{Slot: 2, Name: name})
	}
	// A bad name is refused, and the game is told the slot as it still is
	// (empty), as it may have emptied its own copy while it waited.
	for slot, b := range blueprintsIn(s.Events(ann.who)) {
		if slot != 2 || len(b) != 0 || s.at(ann.who).shapes[2] != nil {
			t.Fatalf("blueprint %d was saved with a bad name, or to a slot that is none", slot)
		}
	}
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 2, Name: "  Small   tower "})
	told := blueprintEvents(s.Events(ann.who))
	if told[2].Name != "Small tower" {
		t.Fatalf("the blueprint is named %q", told[2].Name)
	}
	got := map[int][]byte{2: told[2].Data}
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
	if again := blueprintEvents(loaded.Events(who)); !bytes.Equal(again[2].Data, got[2]) || again[2].Name != "Small tower" || len(again) != 1 {
		t.Error("joining again she was not told her blueprint, by its name")
	}

	// An empty workshop saves nothing (protocol 10): the slot keeps its
	// blueprint, and the game is told it again.
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	s.Handle(ann.who, proto.Break{Cell: base, Size: 2})
	s.Handle(ann.who, proto.Break{Cell: [3]int{base[0], base[1] + 2, base[2]}, Size: 2})
	s.Events(ann.who)
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 2, Name: "Gone"})
	if b := blueprintEvents(s.Events(ann.who))[2]; !bytes.Equal(b.Data, got[2]) || b.Name != "Small tower" || s.at(ann.who).shapes[2] == nil {
		t.Error("saving an empty workshop changed the slot, or the game was not told it again")
	}
}

func TestDeleteEmptiesASlotFromAnyWorld(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	s.Handle(ann.who, proto.Place{Cell: [3]int{workshop.Min + 3, workshop.Floor, workshop.Min + 3}, Size: 1, Block: world.Brick})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 4, Name: "Brick"})
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	s.Events(ann.who)
	s.Snapshot()                                     // nothing changed since
	for _, slot := range []int{-1, build.Slots, 3} { // out of range, and an empty slot
		s.Handle(ann.who, proto.DeleteBlueprint{Slot: slot})
	}
	if s.Changed() || len(blueprintsIn(s.Events(ann.who))) != 0 {
		t.Fatal("deleting nothing changed something")
	}
	s.Handle(ann.who, proto.DeleteBlueprint{Slot: 4})
	if b, told := blueprintsIn(s.Events(ann.who))[4]; !told || len(b) != 0 {
		t.Error("the game was not told the slot is empty")
	}
	if p := s.at(ann.who); p.shapes[4] != nil || p.blueprints[4] != nil || p.names[4] != "" {
		t.Error("the slot was not emptied")
	}
	if !s.Changed() {
		t.Error("a delete is not saved")
	}
}

func TestAWorkshopBuildIsSavedWithTheWorld(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	s.Snapshot()
	cell := [3]int{workshop.Min + 5, workshop.Floor, workshop.Min + 6}
	s.Handle(ann.who, proto.Place{Cell: cell, Size: 2, Block: world.Planks})
	if !s.Changed() {
		t.Fatal("building in the workshop is not saved")
	}
	// Bob has been to his workshop and built nothing; neither is saved as
	// a build.
	atHearth(s, bob.who)
	s.Handle(bob.who, proto.Travel{To: proto.Workshop})

	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	w := loaded.Workshop(ann.who)
	if w == nil || w.At(cell[0], cell[1], cell[2]) != world.Planks || w.At(cell[0], cell[1]+1, cell[2]) != world.Planks {
		t.Fatal("her workshop's build was not saved")
	}
	if w.At(workshop.Min+1, workshop.Floor-1, workshop.Min+1) != world.Stone {
		t.Error("her loaded workshop has no floor")
	}
	if loaded.Workshop(bob.who) != nil {
		t.Error("an empty workshop was saved as a build")
	}
	// She goes back to it and finds it as she left it.
	who, err := loaded.Join(hello("Ann"))
	if err != nil {
		t.Fatal(err)
	}
	atHearth(loaded, who)
	loaded.Handle(who, proto.Travel{To: proto.Workshop})
	if loaded.workshop(who).At(cell[0], cell[1], cell[2]) != world.Planks {
		t.Error("going back to her workshop after a restart lost the build")
	}
}

func TestLoadingABlueprintIsSaved(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	cell := [3]int{workshop.Min + 3, workshop.Floor, workshop.Min + 3}
	s.Handle(ann.who, proto.Place{Cell: cell, Size: 1, Block: world.Brick})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 0, Name: "Brick"})
	s.Handle(ann.who, proto.Break{Cell: cell, Size: 1})
	s.Snapshot()
	s.Handle(ann.who, proto.LoadBlueprint{Slot: 0})
	if !s.Changed() {
		t.Error("loading a blueprint into the workshop is not saved")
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

// A world saved by an older Emberkeep, before the land was laid out anew
// (#368), is refused with a message that says to start a new
// world, not read into the wrong places.
func TestAWorldOfAnOlderFormIsRefused(t *testing.T) {
	t.Parallel()
	for form := uint64(1); form < oldestForm; form++ {
		_, err := Load(bytes.NewReader(formOne(form)), 0)
		if !errors.Is(err, ErrOldWorld) || !errors.Is(err, ErrSave) || !strings.Contains(err.Error(), "start a new world") {
			t.Errorf("form %d: %v", form, err)
		}
		if _, err := ReadLand(bytes.NewReader(formOne(form))); !errors.Is(err, ErrOldWorld) {
			t.Errorf("form %d's land: %v", form, err)
		}
	}
	for _, form := range []uint64{0, saveForm + 1} {
		_, err := Load(bytes.NewReader(formOne(form)), 0)
		if !errors.Is(err, ErrSave) || errors.Is(err, ErrOldWorld) || !strings.Contains(err.Error(), fmt.Sprintf("form %d", form)) {
			t.Errorf("form %d loaded or was called old: %v", form, err)
		}
		if newer := form > saveForm; errors.Is(err, ErrNewWorld) != newer {
			t.Errorf("form %d is called newer: %v", form, err)
		}
	}
	// The form written now is read.
	var saved bytes.Buffer
	if _, err := newServer(t, 1).Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(saved.Bytes()), 0); err != nil {
		t.Fatal(err)
	}
}

func TestABlueprintLoadsBackIntoTheWorkshop(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann := join(t, s, "Ann")
	ann.hear()
	atHearth(s, ann.who)
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	shop := new(world.World) // her copy of her workshop, from what she is sent
	hearIn := func() []proto.Event {
		evs := s.Events(ann.who)
		for _, e := range evs {
			if c, ok := e.(proto.Chunk); ok {
				if err := shop.LoadChunk(c.At[0], c.At[1], c.At[2], c.Data); err != nil {
					t.Fatal(err)
				}
			}
		}
		return evs
	}
	hearIn()
	base := [3]int{workshop.Min + 10, workshop.Floor, workshop.Min + 10}
	s.Handle(ann.who, proto.Place{Cell: base, Size: 2, Block: world.Brick})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 5, Name: "Block"})
	hearIn()
	// She clears the room and builds something else.
	s.Handle(ann.who, proto.Break{Cell: base, Size: 2})
	other := [3]int{workshop.Min + 20, workshop.Floor, workshop.Min + 20}
	s.Handle(ann.who, proto.Place{Cell: other, Size: 2, Block: world.Planks})
	hearIn()

	// Not from an empty slot, a slot that is none, or on the land.
	for _, slot := range []int{0, -1, 8} {
		s.Handle(ann.who, proto.LoadBlueprint{Slot: slot})
	}
	if s.Workshop(ann.who).At(other[0], other[1], other[2]) != world.Planks {
		t.Fatal("a bad load changed the workshop")
	}
	// Not into her body.
	p := s.at(ann.who)
	keep := p.pos
	p.pos = [3]float64{float64(base[0]) + 1, float64(base[1]), float64(base[2]) + 1}
	s.Handle(ann.who, proto.LoadBlueprint{Slot: 5})
	if s.Workshop(ann.who).At(base[0], base[1], base[2]) != world.Air {
		t.Fatal("the blueprint was loaded into her body")
	}
	p.pos = keep

	s.Handle(ann.who, proto.LoadBlueprint{Slot: 5})
	w := s.Workshop(ann.who)
	if w.At(base[0], base[1], base[2]) != world.Brick || w.At(other[0], other[1], other[2]) != world.Air {
		t.Fatal("loading did not put the blueprint in place of her build")
	}
	hearIn()
	if !shop.Same(w) {
		t.Error("her copy of the workshop is not the server's")
	}
	// She changes it and saves it again, under a new name.
	s.Handle(ann.who, proto.Place{Cell: [3]int{base[0], base[1] + 2, base[2]}, Size: 2, Block: world.Planks})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: 5, Name: "Taller"})
	told := blueprintEvents(hearIn())
	if told[5].Name != "Taller" || p.shapes[5].Blocks != 16 {
		t.Errorf("saved again it is %q with %d blocks", told[5].Name, p.shapes[5].Blocks)
	}

	s.Handle(ann.who, proto.Travel{To: proto.Land})
	s.Events(ann.who)
	s.Handle(ann.who, proto.LoadBlueprint{Slot: 5})
	if len(s.Events(ann.who)) != 0 {
		t.Error("a blueprint was loaded on the land")
	}
}
