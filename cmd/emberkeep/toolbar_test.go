package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestTheToolbarSavesAndAsksFirst(t *testing.T) {
	g, link := shopGame(t, true) // a build in the room; slot 2 holds "Old"
	g.at.menu = false
	g.chosenPlan = 2
	old := g.blueprints[2]
	g.useTool(toolSave)
	if len(link.asked) != 0 || g.toolLabel(toolSave) != "Replace 3?" {
		t.Fatalf("saving over a filled slot did not ask first: %#v", link.asked)
	}
	g.useTool(toolSave)
	if len(link.asked) != 1 || link.asked[0] != (proto.SaveBlueprint{Slot: 2, Name: "Old"}) {
		t.Fatalf("the second click asked %#v", link.asked)
	}
	// Until that save's answer arrives, another click must not send a
	// second save with the generated name for the temporarily empty slot.
	g.useTool(toolSave)
	if len(link.asked) != 1 {
		t.Fatalf("a save while one was pending asked %#v", link.asked)
	}
	g.shop.saving = 0
	g.blueprints[2], g.blueprintNames[2] = old, "Old"
	g.useTool(toolSaveNew)
	if len(link.asked) != 2 || link.asked[1] != (proto.SaveBlueprint{Slot: 0, Name: "Blueprint 1"}) {
		t.Fatalf("save as new asked %#v", link.asked[1:])
	}
}

func TestTheToolbarSaveQuestionBelongsToItsBlueprint(t *testing.T) {
	g, link := shopGame(t, true)
	g.at.menu = false
	g.blueprints[3], g.blueprintNames[3] = g.blueprints[2], "Other"
	g.chosenPlan = 2
	g.useTool(toolSave)
	g.chosenPlan = 3
	g.useTool(toolSave)
	if len(link.asked) != 0 || g.toolLabel(toolSave) != "Replace 4?" {
		t.Fatalf("the question for blueprint 3 confirmed blueprint 4: %#v, %q", link.asked, g.toolLabel(toolSave))
	}
	g.useTool(toolSave)
	if len(link.asked) != 1 || link.asked[0] != (proto.SaveBlueprint{Slot: 3, Name: "Other"}) {
		t.Fatalf("confirming blueprint 4 asked %#v", link.asked)
	}
}

func TestAClickOnTheToolbarUsesItsButton(t *testing.T) {
	g, link := shopGame(t, true)
	g.at.menu = false
	boxes := toolbarBoxes(g, 1280, func(text string) float32 { return float32(len(text) * 10) })
	r := boxes[toolMirrorX]
	if !g.useToolbarAt(boxes, r.X+r.W/2, r.Y+r.H/2) {
		t.Fatal("the click was not on the toolbar")
	}
	if len(link.asked) != 1 || link.asked[0] != (proto.MirrorRoom{Axis: 0}) {
		t.Fatalf("the toolbar click asked %#v", link.asked)
	}
}

func TestTheToolbarPointerIsFreeInFirstPerson(t *testing.T) {
	g := &game{}
	if !g.toolbarPointerFree(false) {
		t.Error("a released first-person pointer cannot use the toolbar")
	}
	if g.toolbarPointerFree(true) {
		t.Error("a captured pointer can use the toolbar")
	}
	g.at.menu = true
	if g.toolbarPointerFree(false) {
		t.Error("a pointer in a menu can use the toolbar")
	}
}

func TestTheToolbarLoadsClearsAndMirrors(t *testing.T) {
	g, link := shopGame(t, true)
	g.at.menu = false
	g.chosenPlan = 2
	g.useTool(toolLoad) // over a build: it asks
	g.useTool(toolClear)
	if len(link.asked) != 0 || g.toolLabel(toolClear) != "Clear it all?" || g.toolLabel(toolLoad) != "Load" {
		t.Fatalf("asked %#v; another button did not forget the first question", link.asked)
	}
	g.useTool(toolClear)
	g.useTool(toolMirrorX)
	g.useTool(toolMirrorZ)
	g.useTool(toolUndo)
	g.useTool(toolRedo)
	want := []proto.Request{proto.ClearRoom{}, proto.MirrorRoom{Axis: 0}, proto.MirrorRoom{Axis: 2}, proto.Undo{}, proto.Redo{}}
	if len(link.asked) != len(want) {
		t.Fatalf("asked %#v", link.asked)
	}
	for i := range want {
		if link.asked[i] != want[i] {
			t.Errorf("request %d is %#v, want %#v", i, link.asked[i], want[i])
		}
	}
	g.useTool(toolLoad)
	g.useTool(toolLoad)
	if last := link.asked[len(link.asked)-1]; last != (proto.LoadBlueprint{Slot: 2}) {
		t.Errorf("Load asked %#v", last)
	}
}

func TestTheToolbarIsForTheWorkshop(t *testing.T) {
	g, link := shopGame(t, true)
	g.at.realm = proto.Land
	for to := tool(0); to < tools; to++ {
		g.useTool(to)
		g.useTool(to)
	}
	if len(link.asked) != 0 {
		t.Errorf("on the land the toolbar asked %#v", link.asked)
	}
}
