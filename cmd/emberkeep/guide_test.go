package main

import "testing"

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
