package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTwoClicksChooseABoxInTheRoom(t *testing.T) {
	g, _ := shopGame(t, true)
	g.at.menu = false
	m, f := workshop.Min, workshop.Floor
	if g.toolUsable(toolFill) || g.toolUsable(toolCopy) || g.toolUsable(toolPaste) {
		t.Fatal("box tools are usable with no box and no copy")
	}
	g.useTool(toolSelect)
	if !g.selecting || g.boxHint() != "Click a block: one corner of the box" {
		t.Fatal("Select box did not start choosing")
	}
	g.markCorner([3]int{m - 3, f, m}) // outside the room
	g.markCorner([3]int{m + 5, f + 2, m + 1})
	if lo, hi, ok := g.sel.shown(); !ok || lo != [3]int{m + 5, f + 2, m + 1} || hi != [3]int{m + 6, f + 3, m + 2} {
		t.Fatalf("one corner shows %v %v %v", lo, hi, ok)
	}
	g.markCorner([3]int{m + 2, f, m + 4})
	lo, hi, ok := g.sel.box()
	if !ok || lo != [3]int{m + 2, f, m + 1} || hi != [3]int{m + 6, f + 3, m + 5} {
		t.Fatalf("the box is %v %v %v", lo, hi, ok)
	}
	if g.selecting || !g.toolUsable(toolFill) {
		t.Error("choosing the second corner did not end choosing, or Fill is not usable")
	}
}

func TestASelectionClickCannotTurnIntoABuildEdit(t *testing.T) {
	g, _ := shopGame(t, true)
	g.selecting = true
	// work calls buildButtons before it routes this press to markCorner.
	if dig, place := g.buildButtons(true, [2]bool{true, false}, [2]bool{true, false}, 0); !dig || place {
		t.Fatal("the test press was not held as a build press")
	}
	g.markCorner(workshop.Lo)
	if dig, place := g.buildButtons(true, [2]bool{}, [2]bool{true, false}, buildRepeat); dig || place {
		t.Fatal("the corner-selection press repeated as a build edit")
	}
}

func TestTheBoxToolsAskTheServer(t *testing.T) {
	g, link := shopGame(t, true) // planks at (Min+2, Floor, Min+2)
	g.at.menu = false
	m, f := workshop.Min, workshop.Floor
	g.sel = selection{corners: [2][3]int{{m + 2, f, m + 2}, {m + 4, f + 1, m + 3}}, set: 2}
	lo, hi := [3]int{m + 2, f, m + 2}, [3]int{m + 5, f + 2, m + 4}
	g.slot = 1 // brick
	g.useTool(toolFill)
	g.useTool(toolReplace)
	g.useTool(toolCopy)
	want := []proto.Request{
		proto.FillBox{Lo: lo, Hi: hi, Block: world.Brick},
		proto.ReplaceBox{Lo: lo, Hi: hi, From: world.Planks, To: world.Brick},
		proto.CopyBox{Lo: lo, Hi: hi},
	}
	if len(link.asked) != len(want) {
		t.Fatalf("asked %#v", link.asked)
	}
	for i := range want {
		if link.asked[i] != want[i] {
			t.Errorf("request %d is %#v, want %#v", i, link.asked[i], want[i])
		}
	}
	if g.clipboard == nil || g.clipboard.Blocks != 1 {
		t.Fatalf("the game's own copy is %+v", g.clipboard)
	}
	g.useTool(toolPaste)
	if !g.planning || !g.pasting {
		t.Fatal("Paste did not start placing the copy")
	}
	if shape, slot := g.planShape(); shape != g.clipboard || slot != build.Clipboard {
		t.Errorf("pasting places %v from slot %d", shape, slot)
	}
	g.pickBar(2) // a blueprint: no longer the copy
	if _, slot := g.planShape(); slot != 2 || g.pasting {
		t.Errorf("choosing a blueprint still pastes (slot %d)", slot)
	}
}

func TestBoxToolsDoNothingWithAnEmptyMyBlockSlot(t *testing.T) {
	g, link := shopGame(t, true)
	m, f := workshop.Min, workshop.Floor
	g.sel = selection{corners: [2][3]int{{m + 2, f, m + 2}, {m + 4, f + 1, m + 3}}, set: 2}
	g.blockPage = 1 // slot 0 is an unpainted My Block, so g.block is Air
	g.slot = 0
	g.useTool(toolFill)
	g.useTool(toolReplace)
	if len(link.asked) != 0 {
		t.Fatalf("empty My Block slot sent box edits: %#v", link.asked)
	}
}

func TestChangingBlueprintPagesEndsPasting(t *testing.T) {
	g, _ := shopGame(t, true)
	g.planning, g.pasting, g.chosenPlan = true, true, 2
	g.turnPlanPage(1)
	if g.pasting || g.chosenPlan != 2+barSlots {
		t.Errorf("page change left pasting %v and chose blueprint %d", g.pasting, g.chosenPlan)
	}
}

func TestReplaceNeedsABlockAtTheFirstCorner(t *testing.T) {
	g, link := shopGame(t, true)
	g.at.menu = false
	m, f := workshop.Min, workshop.Floor
	g.sel = selection{corners: [2][3]int{{m + 9, f, m + 9}, {m + 2, f, m + 2}}, set: 2} // air first
	g.useTool(toolReplace)
	if len(link.asked) != 0 {
		t.Errorf("replacing air asked %#v", link.asked)
	}
}

func TestTheSlicerHidesTheTopLayers(t *testing.T) {
	g, _ := shopGame(t, false)
	g.at.menu = false
	m, f := workshop.Min, workshop.Floor
	for y := f; y < f+4; y++ {
		g.valley.Set(m+3, y, m+3, world.Brick)
	}
	if g.topLayer() != 4 || g.toolUsable(toolShowLayer) {
		t.Fatalf("top layer %d; Show layer usable with all shown", g.topLayer())
	}
	g.useTool(toolHideLayer)
	g.useTool(toolHideLayer)
	if g.shownLayers() != 2 || g.boxHint() != "Showing layers 1 to 2" {
		t.Fatalf("shown %d layers, hint %q", g.shownLayers(), g.boxHint())
	}
	if w := g.aimWorld(); w.At(m+3, f+1, m+3) != world.Brick || w.At(m+3, f+2, m+3) != world.Air {
		t.Error("the pointer aims at a hidden layer, or not at a shown one")
	}
	g.useTool(toolHideLayer)
	if g.shownLayers() != 1 || g.toolUsable(toolHideLayer) {
		t.Error("the last layer can be hidden")
	}
	for range 3 {
		g.useTool(toolShowLayer)
	}
	if g.shownLayers() != 0 || g.aimWorld() != g.valley {
		t.Error("showing every layer again did not end the slice")
	}
	g.slice = 2
	g.at.realm = proto.Land
	if g.shownLayers() != 0 {
		t.Error("the land is sliced")
	}
	g.leaveBoxTools()
	if g.slice != 0 || g.sel.set != 0 {
		t.Error("leaving the workshop kept the box tools")
	}
}

func TestTheToolbarHasTwoRowsInTheSmallestWindow(t *testing.T) {
	g, _ := shopGame(t, true)
	measure := func(text string) float32 { return float32(len(text)) * 11 } // wider than Heading Strong
	boxes := toolbarBoxes(g, 1024, measure)
	for to := tool(0); to < tools; to++ {
		if r := boxes[to]; r.X < 0 || r.X+r.W > 1024 {
			t.Errorf("%s is off the screen: %+v", toolNames[to], r)
		}
	}
	if boxes[toolSelect].Y <= boxes[toolUndo].Y || boxes[toolShowLayer].Y+boxes[toolShowLayer].H != toolbarBottom {
		t.Error("the second row is not under the first, or toolbarBottom is wrong")
	}
}
