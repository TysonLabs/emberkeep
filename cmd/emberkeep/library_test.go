package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/myblock"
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

// TestTheBuildLibraryPutsItemsOnTheBar checks #311's picker without the
// screen: it opens in build mode only, and an item goes on a slot from a
// click (held) or the item pointed at, with 1 to 8.
func TestTheBuildLibraryPutsItemsOnTheBar(t *testing.T) {
	g, link := shopGame(t, false)
	g.at.menu = false
	g.mode = fighting
	g.toggleLibrary()
	if g.library.open {
		t.Fatal("the Library opened in fighting mode")
	}
	g.mode = building
	g.pasting = true
	g.library.tab = libPlans
	g.toggleLibrary()
	if !g.library.open || !g.inMenu() || g.pasting || g.library.tab != libPlans {
		t.Fatalf("open %v, in a menu %v, pasting %v, tab %v", g.library.open, g.inMenu(), g.pasting, g.library.tab)
	}

	if got := g.libraryItems(libBuilding); len(got) < build.Everyday || got[5] != (proto.BarSlot{Kind: proto.BarBlock, Index: 5}) {
		t.Errorf("the Building Blocks tab holds %+v", got)
	}
	if got := g.libraryItems(libPlans); len(got) != 1 || got[0] != (proto.BarSlot{Kind: proto.BarBlueprint, Index: 2}) {
		t.Errorf("the Blueprints tab holds %+v", got)
	}
	if got := g.libraryItems(libMine); len(got) != 0 {
		t.Errorf("the My Blocks tab of a player with none holds %+v", got)
	}

	// Pointing at the blueprint and pressing 6 puts it in slot 6, chooses
	// it and tells the server.
	plan := proto.BarSlot{Kind: proto.BarBlueprint, Index: 2}
	g.libraryKeys(plan, true, func(i int) bool { return i == 5 })
	if g.bar[5] != plan || g.slot != 5 || !g.planning() {
		t.Fatalf("after 6 the bar is %+v, slot %d", g.bar, g.slot+1)
	}
	if n := len(link.asked); n != 1 || link.asked[0].(proto.SetBar).Slots != g.bar {
		t.Fatalf("asked %#v", link.asked)
	}
	// A clicked item goes on the next slot pressed when nothing is pointed
	// at; the click is then let go.
	brick := proto.BarSlot{Kind: proto.BarBlock, Index: 1}
	g.library.held, g.library.holding = brick, true
	g.libraryKeys(proto.BarSlot{}, false, func(i int) bool { return i == 0 })
	if g.bar[0] != brick || g.library.holding {
		t.Errorf("a clicked item went to %+v, still held %v", g.bar[0], g.library.holding)
	}
	g.libraryKeys(proto.BarSlot{}, false, func(int) bool { return false })
	if len(link.asked) != 2 {
		t.Errorf("no key asked something: %#v", link.asked)
	}

	g.resetBar()
	if g.bar != proto.DefaultBar() || g.planning() {
		t.Error("Reset bar did not put the 8 blocks back")
	}

	// Esc closes it, and so does opening the Guide.
	g.escape()
	if g.library.open || g.menu.open {
		t.Error("Esc did not close the Library, or opened the menu")
	}
	g.toggleLibrary()
	g.toggleGuide()
	if g.library.open || !g.at.menu {
		t.Error("the Guide opened over the Library")
	}
}

// TestTheLibraryButtonClickOpensTheLibrary checks that opening on the
// button's press does not make the matching release close it again.
func TestTheLibraryButtonClickOpensTheLibrary(t *testing.T) {
	g, _ := shopGame(t, false)
	g.at.menu = false
	g.mode = building
	g.openLibraryButton(true)
	if !g.library.open || !g.library.skipButtonRelease {
		t.Fatal("the Library button did not remember the press that opened it")
	}

	// drawLibrary consumes this flag on the first mouse release. A later
	// click on the same button is then free to close the Library.
	g.releaseLibraryPointer(true)
	if g.library.skipButtonRelease || !g.library.open {
		t.Fatal("the opening click's release closed the Library")
	}
	g.releaseLibraryPointer(true)
	if g.library.open || !g.changingMode {
		t.Fatal("a later use of the Library button did not close it")
	}

	// A quick click caught by takeClicks can already be up without raylib
	// reporting a release. There is no future release to suppress then.
	g.openLibraryButton(false)
	if !g.library.open || g.library.skipButtonRelease {
		t.Fatal("a completed quick click left a later Library-button click suppressed")
	}
}

// TestLibraryKeysUseTheCurrentPointerTarget checks that moving off an
// item and pressing a number in the same frame uses a held item, not the
// item that was hovered in the preceding frame.
func TestLibraryKeysUseTheCurrentPointerTarget(t *testing.T) {
	g, _ := shopGame(t, false)
	held := proto.BarSlot{Kind: proto.BarBlock, Index: 1}
	stale := proto.BarSlot{Kind: proto.BarBlueprint, Index: 2}
	g.library.held, g.library.holding = held, true

	// stale is deliberately not passed: the current pointer is off the
	// grid, even though it was over stale in the preceding frame.
	g.libraryKeys(proto.BarSlot{}, false, func(i int) bool { return i == 4 })
	if g.bar[4] != held || g.bar[4] == stale {
		t.Fatalf("slot 5 got the previous frame's hover: %+v", g.bar[4])
	}
}

// TestTheLibraryShortcutsLeaveIt checks + Paint new block and
// + Open Workshop.
func TestTheLibraryShortcutsLeaveIt(t *testing.T) {
	g, link := shopGame(t, false)
	g.at = travel{realm: proto.Land}
	g.mode = building
	lava := myblock.Blank(myblock.Small)
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 0, Block: lava})
	g.toggleLibrary()
	g.paintNewBlock()
	if g.library.open || !g.at.menu || g.guide.entry != guideMyBlocks || g.guide.painting == nil || g.guide.painting.slot != 1 {
		t.Fatalf("Paint new block: Library %v, Guide %v at %v, painting %+v", g.library.open, g.at.menu, g.guide.entry, g.guide.painting)
	}
	g.closeMenu()
	g.toggleLibrary()
	g.openWorkshop()
	if g.library.open || g.at.going != proto.Workshop {
		t.Error("Open Workshop did not go to the workshop")
	}
	if last := link.asked[len(link.asked)-1]; last != (proto.Travel{To: proto.Workshop}) {
		t.Errorf("the last request is %#v", last)
	}
}

// TestTheLibraryFitsAboveTheBar checks its layout at the smallest window
// and the usual one: inside the screen, above the bar, its grid inside it.
func TestTheLibraryFitsAboveTheBar(t *testing.T) {
	for _, screen := range [][2]float32{{ui.MinWidth, ui.MinHeight}, {1280, 720}, {1920, 1080}} {
		p := planLibrary(screen[0], screen[1])
		bar := planBar(barCells, screen[0], screen[1])
		if p.panel.Y < 0 || p.panel.Y+p.panel.H > bar.panel.Y || p.rows < libMinRows {
			t.Errorf("on %v the Library is %v with %d rows, the bar at %v", screen, p.panel, p.rows, bar.panel)
		}
		last := p.cells[len(p.cells)-1]
		if last.X+last.W > p.panel.X+p.panel.W || last.Y+last.H+float32(ui.Grid+ui.Small) > p.foot || p.foot+float32(ui.Body) > p.panel.Y+p.panel.H {
			t.Errorf("on %v the grid or its line leaves the panel", screen)
		}
		if last := p.tabs[libTabs-1]; p.reset.X < last.X+last.W || p.reset.Y != last.Y || p.reset.Y+p.reset.H > p.body.Y {
			t.Errorf("on %v Reset bar is over the tabs or the pictures", screen)
		}
		if p.panel.X < 0 || p.body.H < smallRow+libHeading {
			t.Errorf("on %v there is no room for a row of pictures: %v in %v", screen, p.body, p.panel)
		}
	}
	if barCells != barSlots+1 || libraryCell != barSlots {
		t.Error("the Library's button is not the cell after the 8 slots")
	}
}
