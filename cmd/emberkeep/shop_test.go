package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// shopGame is a game in its workshop with the Guide open, and a slot 2
// filled with a one-block blueprint called Old.
func shopGame(t *testing.T, built bool) (*game, *said) {
	t.Helper()
	one := new(world.World)
	one.Set(1, 1, 1, world.Brick)
	room := workshop.Build()
	if built {
		room.Set(workshop.Min+2, workshop.Floor, workshop.Min+2, world.Planks)
	}
	link := new(said)
	g := &game{valley: room, link: link, at: travel{realm: proto.Workshop, menu: true}, bar: proto.DefaultBar()}
	g.learnBlueprint(proto.Blueprint{Slot: 2, Name: "Old", Data: one.AppendChunk(nil, 0, 0, 0)})
	return g, link
}

func TestAnEmptyRoomSavesNothing(t *testing.T) {
	g, link := shopGame(t, false)
	for _, slot := range []int{2, 5} { // a filled slot and an empty one
		g.pickBlueprint(slot)
		g.saveBlueprint(slot, "Gone")
		g.saveBlueprint(slot, "Gone")
	}
	if len(link.asked) != 0 || g.blueprints[2] == nil {
		t.Errorf("an empty room asked %#v", link.asked)
	}
}

func TestSaveKeepsTheGuideOpenAndShowsTheSlotFill(t *testing.T) {
	g, link := shopGame(t, true)
	g.pickBlueprint(5)
	g.saveBlueprint(5, "Bench")
	if len(link.asked) != 1 || link.asked[0] != (proto.SaveBlueprint{Slot: 5, Name: "Bench"}) {
		t.Fatalf("saving to an empty slot asked %#v", link.asked)
	}
	if !g.at.menu {
		t.Error("saving closed the Guide")
	}
	if g.blueprintName(5) != "Saving" {
		t.Errorf("while the server answers the slot says %q", g.blueprintName(5))
	}
	one := new(world.World)
	one.Set(1, 1, 1, world.Planks)
	g.learnBlueprint(proto.Blueprint{Slot: 5, Name: "Bench", Data: one.AppendChunk(nil, 0, 0, 0)})
	if g.blueprintName(5) != "Bench" || g.blueprints[5] == nil || g.shop.saving != 0 {
		t.Errorf("after the answer the slot says %q", g.blueprintName(5))
	}
}

func TestDeleteAsksFirst(t *testing.T) {
	g, link := shopGame(t, true)
	g.pickBlueprint(2)
	g.deleteBlueprint(2)
	if len(link.asked) != 0 || g.blueprints[2] == nil || g.shop.ask != askDelete {
		t.Fatal("the first click of Delete deleted")
	}
	// Choosing another slot forgets the question.
	g.pickBlueprint(3)
	g.pickBlueprint(2)
	g.deleteBlueprint(2)
	if len(link.asked) != 0 {
		t.Fatal("a question asked over another slot was answered here")
	}
	g.deleteBlueprint(2)
	if len(link.asked) != 1 || link.asked[0] != (proto.DeleteBlueprint{Slot: 2}) || g.blueprints[2] != nil {
		t.Fatalf("Delete asked %#v", link.asked)
	}
	if !g.at.menu || g.shop.name.Text != "Blueprint 3" {
		t.Errorf("after Delete the Guide is open %v, offering the name %q", g.at.menu, g.shop.name.Text)
	}
	g.deleteBlueprint(2) // an empty slot: nothing to delete
	if len(link.asked) != 1 {
		t.Error("an empty slot was deleted again")
	}
}

func TestTheWorkshopArrivalAimsWithinReach(t *testing.T) {
	eye, look := workshopArrival(workshop.Start)
	d := math.Hypot(math.Hypot(float64(look[0]-eye[0]), float64(look[1]-eye[1])), float64(look[2]-eye[2]))
	if d >= armReach {
		t.Errorf("the arrival camera looks %.1f blocks away, past the reach of %v", d, armReach)
	}
	x, z := int(look[0]), int(look[2])
	if !workshop.Inside(x, int(look[1]), z) {
		t.Errorf("the arrival camera looks at %v, outside the room", look)
	}
}
