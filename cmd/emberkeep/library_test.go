package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestTheGuidePanelPagesThroughEveryBlueprint(t *testing.T) {
	if planPages != 13 || build.Slots != 100 {
		t.Fatalf("%d blueprints on %d pages", build.Slots, planPages)
	}
	if got := pagePlan(3, 1); got != 11 {
		t.Errorf("the next page chose %d, want 11", got)
	}
	// Back round to the last page, which is short: its last blueprint.
	if got := pagePlan(7, -1); got != 99 {
		t.Errorf("the page before the first, at place 8, chose %d, want 99", got)
	}
	if got := pagePlan(99, 1); got != 3 {
		t.Errorf("the page after the last chose %d, want 3", got)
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
