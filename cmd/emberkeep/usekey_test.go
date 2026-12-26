package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// byHearth puts the player beside their hearth.
func byHearth(g *game) {
	x, z := g.land.Grid().Centre(g.land.Layout.Place(me))
	g.player.Pos[0], g.player.Pos[2] = x+1, z+1
}

// Beside the hearth F opens the Hearth station, and F, Tab and Esc close it.
// Tab there opens the Guide's own page, which F does not close (#507).
func TestFOpensTheHearthAndTabTheGuide(t *testing.T) {
	g, _, _ := joined(t)
	byHearth(g)
	if w := g.promptWord(); w != "Hearth" || promptKey(w) != "F" {
		t.Fatalf("the prompt is %s %q", promptKey(w), w)
	}
	for name, shut := range map[string]func(){
		"F":   g.pressUse,
		"Tab": g.toggleGuide,
		"Esc": func() { g.escape(); g.escape() }, // the station, then its page
	} {
		g.pressUse()
		if !g.at.menu || !g.guide.hearth.open || g.closeKeys() != "F, Tab or Esc" {
			t.Fatalf("F opened the Guide %v, the Hearth %v; the foot names %q", g.at.menu, g.guide.hearth.open, g.closeKeys())
		}
		if shut(); g.inMenu() || g.guide.hearth.open || g.guide.used {
			t.Errorf("%s does not close the Hearth", name)
		}
	}
	g.toggleGuide()
	if !g.at.menu || g.guide.hearth.open || g.guide.entry != guideLand || g.closeKeys() != "Tab or Esc" {
		t.Fatalf("Tab opened the Guide %v, the Hearth %v, at %d; the foot names %q", g.at.menu, g.guide.hearth.open, g.guide.entry, g.closeKeys())
	}
	if g.pressUse(); !g.at.menu {
		t.Error("F closed the Guide that Tab opened")
	}
	if g.toggleGuide(); g.at.menu {
		t.Error("Tab does not close the Guide")
	}
}

// Tab opens the Guide and uses nothing, at whatever F would use; F closes the
// board and the arch's page that it opened (#507).
func TestTabIsOnlyTheGuide(t *testing.T) {
	g, _, _ := joinedOld(t) // the giant Keep's chest, board and arch
	c := g.keepLoot.chests[0]
	x, y, z, _, _ := g.land.KeepBoard()
	a := g.land.KeepArches()[0]
	for name, at := range map[string]struct {
		pos  [3]float64
		page bool // F opens a page here
	}{
		"a chest":   {[3]float64{c.Pos[0] + 1, c.Pos[1], c.Pos[2]}, false},
		"the board": {[3]float64{float64(x) + 2.5, float64(y), float64(z) + 0.5}, true},
		"an arch":   {[3]float64{float64(a.X0+a.X1) / 2, float64(a.Y0), float64(a.Z1) - 2}, true},
	} {
		g.player.Pos = at.pos
		g.tell(proto.Moved{Pos: at.pos})
		g.hear(g.link.Events())
		if w := g.promptWord(); w == "" || promptKey(w) != "F" {
			t.Errorf("%s: the prompt is %s %q", name, promptKey(w), w)
		}
		g.toggleGuide()
		g.hear(g.link.Events())
		if !g.at.menu || g.guide.board || g.guide.party != "" || g.guide.entry != guideLand || !g.keepLoot.shut(c) {
			t.Errorf("%s: Tab opened the Guide %v at %d, the board %v, the party page %q, the chest shut %v",
				name, g.at.menu, g.guide.entry, g.guide.board, g.guide.party, g.keepLoot.shut(c))
		}
		g.toggleGuide()
		if at.page {
			if g.pressUse(); !g.at.menu {
				t.Errorf("%s: F opens nothing", name)
			}
			if g.pressUse(); g.at.menu {
				t.Errorf("%s: F does not close what it opened", name)
			}
		}
	}
	// By Pip Tab asks the server nothing.
	h, link := newcomer()
	h.player.Pos = [3]float64{0, 8, 5}
	if w := h.promptWord(); promptKey(w) != "F" || !strings.Contains(w, "Pip") {
		t.Fatalf("by Pip the prompt is %s %q", promptKey(w), w)
	}
	if h.toggleGuide(); !h.at.menu || h.questModal() || len(link.asked) != 0 {
		t.Errorf("Tab by Pip: the Guide %v, a talk %v, asked %+v", h.at.menu, h.questModal(), link.asked)
	}
	h.toggleGuide()
	if h.pressUse(); h.at.menu || !h.talkOpen() {
		t.Error("F by Pip does not talk")
	}
}

// With nothing to use F does nothing, and only the word Guide has the Tab key.
func TestFWithNothingToUse(t *testing.T) {
	g, sent := sparrer()
	g.player.Pos = [3]float64{proto.SparX, 8, proto.SparZ - 8}
	if w := g.promptWord(); w != "Guide" || promptKey(w) != "Tab" {
		t.Errorf("in the grounds the prompt is %s %q", promptKey(w), w)
	}
	n := len(sent.asked)
	if g.pressUse(); g.inMenu() || g.flying || len(sent.asked) != n {
		t.Errorf("F with nothing near: a menu %v, flying %v, asked %+v", g.inMenu(), g.flying, sent.asked[n:])
	}
	g.player.Pos = [3]float64{proto.SparX, 8, proto.SparZ}
	if g.pressUse(); !g.at.menu || g.guide.entry != guideSparring {
		t.Error("F in the ring does not open Sparring")
	}
}

// F and Z do nothing while something else has the keys: a name, the painter,
// a menu, a talk or a fight's screen (#507).
func TestFAndZWaitWhileTheKeysAreTaken(t *testing.T) {
	for name, set := range map[string]func(g *game){
		"typing a name":      func(g *game) { g.at.menu, g.guide.used = true, true; g.shop.name.Focus() },
		"the painter":        func(g *game) { g.at.menu, g.guide.used = true, true; g.guide.painting = &painter{} },
		"the game menu":      func(g *game) { g.escape() },
		"Inventory":          func(g *game) { g.openRPG(rpgInventory) },
		"the Library":        func(g *game) { g.library.open = true },
		"the Guide":          func(g *game) { g.toggleGuide() },
		"the Echo wheel":     func(g *game) { g.echoes.wheel = true },
		"the wheel of signs": func(g *game) { g.pings.wheel = true },
		"a Sparring end":     func(g *game) { g.sparUI.modal = modalEnd },
		"Dungeon Clear":      func(g *game) { g.dungeon = &delving{phase: proto.DungeonClear} },
	} {
		g, _, _ := joined(t)
		byHearth(g)
		set(g)
		guide, rpg := g.at.menu, g.rpg.open
		if !g.inMenu() {
			t.Fatalf("%s: nothing is open", name)
		}
		g.pressUse()
		g.pressFly(false, true)
		if !g.inMenu() || g.at.menu != guide || g.rpg.open != rpg || g.guide.hearth.open || g.flying {
			t.Errorf("%s: after F and Z the Guide is %v, the Hearth %v, flying %v", name, g.at.menu, g.guide.hearth.open, g.flying)
		}
	}
	// A talk goes on with Space, not with F.
	g, link := newcomer()
	g.player.Pos = [3]float64{0, 8, 5}
	g.pressUse()
	if !g.talkOpen() {
		t.Fatal("no talk")
	}
	was, n := *g.quests.talk, len(link.asked)
	was.age, g.quests.talk.age = 5, 5
	if g.pressUse(); g.quests.talk == nil || g.quests.talk.at != was.at || g.quests.talk.talk.ID != was.talk.ID || len(link.asked) != n {
		t.Error("F goes on in a talk")
	}
}

// Z flies only while the debug text shows, and lands without it. With Ctrl it
// is undo. No key hint of the players names it, and the debug text does.
func TestZFliesOnlyAsADebugTool(t *testing.T) {
	g, _, _ := joined(t)
	at := eye(&g.player) // as in play: over their own land
	g.cam.X, g.cam.Y, g.cam.Z = float32(at[0]), float32(at[1]), float32(at[2])
	if g.pressFly(false, false); g.flying {
		t.Fatal("Z flies with no debug text")
	}
	if g.pressFly(true, true); g.flying {
		t.Fatal("Ctrl+Z flies")
	}
	if g.pressFly(false, true); !g.flying {
		t.Fatal("Z does not fly with the debug text")
	}
	if g.pressFly(true, false); !g.flying {
		t.Error("Ctrl+Z lands")
	}
	if !strings.Contains(g.controlHelp(), "Z walk") {
		t.Errorf("in flight the debug text says %q", g.controlHelp())
	}
	if g.pressFly(false, false); g.flying {
		t.Error("Z does not land with no debug text")
	}
	for _, third := range []bool{false, true} {
		g.third = third
		if h := g.controlHelp(); !strings.Contains(h, "F use") || !strings.Contains(h, "Z fly") {
			t.Errorf("the debug text says %q", h)
		}
	}
	for e, words := range guideText {
		if strings.Contains(strings.ToLower(words), "flying") {
			t.Errorf("the Guide's entry %d speaks of flying: %q", e, words)
		}
	}
}
