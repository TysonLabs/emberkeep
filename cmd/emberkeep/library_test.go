package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheBarPagesThroughEveryBlueprint(t *testing.T) {
	if planPages != 13 || build.Slots != 100 {
		t.Fatalf("%d blueprints on %d pages", build.Slots, planPages)
	}
	g := &game{planning: true}
	g.pickBar(3)
	if g.chosenPlan != 3 {
		t.Fatalf("key 4 on the first page chose %d", g.chosenPlan)
	}
	g.chosenPlan = pagePlan(g.chosenPlan, 1)
	if g.chosenPlan != 11 {
		t.Errorf("the next page chose %d, want 11", g.chosenPlan)
	}
	g.pickBar(7)
	if g.chosenPlan != 15 {
		t.Errorf("key 8 on page 2 chose %d", g.chosenPlan)
	}
	// Back round to the last page, which is short: its last blueprint.
	if got := pagePlan(7, -1); got != 99 {
		t.Errorf("the page before the first, at place 8, chose %d, want 99", got)
	}
	if got := pagePlan(99, 1); got != 3 {
		t.Errorf("the page after the last chose %d, want 3", got)
	}
	g.chosenPlan = 98
	g.pickBar(5) // slot 102: there is none
	if g.chosenPlan != 98 {
		t.Errorf("a slot past the last was chosen: %d", g.chosenPlan)
	}
	g.turnBar(2)
	if g.chosenPlan != 0 {
		t.Errorf("the wheel past the last blueprint went to %d", g.chosenPlan)
	}
	g.turnBar(-1)
	if g.chosenPlan != 99 {
		t.Errorf("the wheel before the first went to %d", g.chosenPlan)
	}
	// Blocks still turn through the eight blocks.
	g.planning, g.slot = false, 7
	g.turnBar(1)
	if g.slot != 0 {
		t.Errorf("the blocks turned to %d", g.slot)
	}
}

func TestTheBarShowsThePageOfTheChosenBlueprint(t *testing.T) {
	shapes := make([]*build.Shape, build.Slots)
	names := make([]string, build.Slots)
	one := new(world.World)
	one.Set(1, 1, 1, world.Brick)
	shapes[97], _ = build.ReadBlueprint(one.AppendChunk(nil, 0, 0, 0))
	names[97] = "Far"
	items := blueprintItems(shapes, names, 98)
	if len(items) != barSlots || items[1].name != "Far" || items[1].shape == nil {
		t.Fatalf("the last page shows %+v", items)
	}
	if !items[0].empty || items[0].name != "Empty" || !items[4].empty || items[4].name != "" {
		t.Error("the last page does not end in blank boxes past slot 100")
	}
}

func TestRenameAndDuplicateAskTheServer(t *testing.T) {
	g, link := shopGame(t, false)
	g.pickBlueprint(2)
	g.renameBlueprint(2, "New")
	if g.blueprintNames[2] != "New" || g.shop.name.Text != "New" {
		t.Fatal("the accepted rename is not reflected while the server answers")
	}
	g.duplicateBlueprint(2)
	g.renameBlueprint(5, "Nothing") // an empty slot
	g.duplicateBlueprint(5)
	want := []proto.Request{proto.RenameBlueprint{Slot: 2, Name: "New"}, proto.DuplicateBlueprint{Slot: 2}}
	if len(link.asked) != len(want) || link.asked[0] != want[0] || link.asked[1] != want[1] {
		t.Fatalf("asked %#v", link.asked)
	}
	if g.shop.pick != 0 {
		t.Errorf("the copy's slot, the first empty, is not chosen: %d", g.shop.pick)
	}
	if g.shop.name.Text != "New" {
		t.Errorf("the chosen copy offers the name %q, want New", g.shop.name.Text)
	}
}
