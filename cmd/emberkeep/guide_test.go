package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestHoldingAltFreesTheMouse(t *testing.T) {
	g := new(game)
	if !g.wantsMouse(true, false) || g.wantsMouse(true, true) {
		t.Error("holding Left Alt does not free the mouse, or the mouse is free without it")
	}
	g.at.menu = true // the Guide frees it too
	if g.wantsMouse(true, false) {
		t.Error("the Guide does not free the mouse")
	}
}

func TestEveryGuideEntryHasWords(t *testing.T) {
	for e := guideEntry(0); e < guideEntries; e++ {
		if guideRows[e].name == "" || guideRows[e].icon == "" || guideText[e] == "" {
			t.Errorf("entry %d has no name, icon or words", e)
		}
	}
}

func TestTheGuideUsesTheCurrentTravelAndBlueprintControls(t *testing.T) {
	if text := guideText[guideLand]; !strings.Contains(text, "from anywhere") || strings.Contains(text, "stand beside") {
		t.Errorf("the land entry gives the old travel rule: %q", text)
	}
	if text := guideText[guideWorkshop]; !strings.Contains(text, "1/8") || !strings.Contains(text, "press X") || strings.Contains(text, "Blueprint brush") {
		t.Errorf("the workshop entry gives the old brush controls: %q", text)
	}

	w := workshop.Build()
	w.Set(workshop.Min, workshop.Floor, workshop.Min, world.Brick)
	g := &game{valley: w, link: new(said)}
	g.saveBlueprint(0, "Wall")
	if !strings.Contains(g.said, "press X") || strings.Contains(g.said, "Blueprint brush") {
		t.Errorf("saving a blueprint gives the old brush controls: %q", g.said)
	}
}

func TestTheWorkshopGuideFitsTheSmallestWindow(t *testing.T) {
	intro := guideIntro(guideWorkshop, proto.Workshop)
	introHeight := float32(0)
	if intro != "" {
		// Even one line and the normal space below it is too tall; the real
		// workshop introduction wraps to several lines at this width.
		introHeight = float32(ui.Body) + 8 + 16
	}
	panelHeight := float32(ui.MinHeight - 48)
	footerTop := panelHeight - codexEdge - float32(ui.Small)
	goHomeBottom := float32(codexHead+16+44+shopTall+8+ui.ButtonHeight) + introHeight
	if goHomeBottom > footerTop {
		t.Errorf("the workshop's Go home button ends at %v, under the Guide footer at %v", goHomeBottom, footerTop)
	}
}

func TestTheGuideEndsTheGameMenuFadeWhenItOpens(t *testing.T) {
	g := fighter()
	g.at.realm = proto.Grounds
	g.escape()
	g.menu.pass(menuFade, false)
	g.escape()
	if !g.menu.closing || !g.menu.drawn() {
		t.Fatal("the game menu is not fading out")
	}

	g.toggleGuide()
	if !g.at.menu {
		t.Fatal("the Guide did not open during the game menu fade")
	}
	if g.menu.closing || g.menu.drawn() {
		t.Error("the game menu still fades over the Guide")
	}
}

func TestShowMenuReplacesTheAutomaticWorkshopGuide(t *testing.T) {
	for _, what := range []string{"guide", "settings"} {
		t.Run(what, func(t *testing.T) {
			g := fighter()
			g.at.realm = proto.Workshop
			g.at.menu = true // -workshop -demo opened its default Guide

			showMenu(g, what)
			switch what {
			case "guide":
				if !g.at.menu || g.guide.entry != guideWorkshop || g.menu.open {
					t.Errorf("explicit Guide: open %v, entry %d, game menu %v", g.at.menu, g.guide.entry, g.menu.open)
				}
			case "settings":
				if g.at.menu || !g.menu.open || g.menu.pane != paneSettings {
					t.Errorf("explicit Settings: Guide %v, game menu %v, pane %d", g.at.menu, g.menu.open, g.menu.pane)
				}
			}
		})
	}
}

func TestYourLandsLibraryFitsTheSmallestWindowFromAnywhere(t *testing.T) {
	panelHeight := float32(ui.MinHeight - 48)
	footerTop := panelHeight - codexEdge - float32(ui.Small)
	for _, realm := range []int{proto.Grounds, proto.Workshop} {
		if guideIntro(guideLand, realm) != "" {
			t.Fatalf("away from the land (%d), Your land's page has its words", realm)
		}
		// The title, Go home, then the library.
		bottom := float32(codexHead + 16 + 44 + ui.ButtonHeight + barGap + 8 + libraryTall)
		if bottom > footerTop {
			t.Errorf("from %d the library ends at %v, under the Guide footer at %v", realm, bottom, footerTop)
		}
	}
}
