package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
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
