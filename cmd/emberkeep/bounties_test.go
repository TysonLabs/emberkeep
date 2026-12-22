package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The game learns the Keep's chests and the day's bounties on joining.
// Beside a chest the Tab prompt offers it; Tab opens it on the server,
// and then the chest shows open, with its loot's toasts. Beside the quest
// board the prompt says Bounties and Tab opens the board (#451).
func TestAKeepChestOpensAndTheBoardOpensBounties(t *testing.T) {
	g, _, _ := joined(t)
	if len(g.keepLoot.chests) == 0 || len(g.keepLoot.offers) != 3 {
		t.Fatalf("joined with %d chests and %d bounties offered", len(g.keepLoot.chests), len(g.keepLoot.offers))
	}
	c := g.keepLoot.chests[0]
	if !g.keepLoot.shut(c) {
		t.Fatalf("chest %s is open before it was opened", c.ID)
	}
	g.player.Pos = [3]float64{c.Pos[0] + 1, c.Pos[1], c.Pos[2]}
	g.tell(proto.Moved{Pos: g.player.Pos})
	g.hear(g.link.Events())
	if w := g.promptWord(); w != "Open chest" {
		t.Fatalf("beside the chest the prompt says %q", w)
	}
	if !g.mayTravel() {
		t.Error("the prompt does not show beside the chest")
	}
	if !g.pressKeep() {
		t.Fatal("Tab beside the chest did not open it")
	}
	g.hear(g.link.Events())
	if g.keepLoot.shut(c) {
		t.Fatal("the chest is still shut after opening it")
	}
	if w := g.promptWord(); w != "Opened today" {
		t.Errorf("beside the opened chest the prompt says %q", w)
	}
	var chest, loot bool
	for _, ts := range g.gear.toasts {
		chest = chest || ts.kind == toastChest
		loot = loot || ts.kind == toastEssence
	}
	if !chest || !loot {
		t.Errorf("opening the chest showed toasts %+v", g.gear.toasts)
	}
	// Tab again only says it is opened.
	g.gear.toasts = nil
	g.pressKeep()
	g.hear(g.link.Events())
	if len(g.gear.toasts) != 1 || !strings.Contains(g.gear.toasts[0].words, "already") {
		t.Errorf("opening it again showed %+v", g.gear.toasts)
	}

	x, y, z, _, ok := g.land.KeepBoard()
	if !ok {
		t.Fatal("the land has no quest board")
	}
	g.player.Pos = [3]float64{float64(x) + 2.5, float64(y), float64(z) + 0.5}
	if w := g.promptWord(); w != "Bounties" {
		t.Fatalf("at the board the prompt says %q", w)
	}
	if g.pressKeep() {
		t.Error("Tab at the board asked to open a chest")
	}
	g.toggleGuide()
	if !g.at.menu || !g.guide.board {
		t.Error("Tab at the board did not open the board")
	}
	g.closeMenu()
	g.player.Pos[0] += 12
	g.toggleGuide()
	if g.guide.board {
		t.Error("the Guide away from the board opened the board")
	}
}

// The board's words for a reward say what it gives, and an uncommon
// weapon in its own colour.
func TestABountysRewardInWords(t *testing.T) {
	_, b := keepLootRules()
	for _, bt := range b.List {
		w, uncommon := rewardWords(bt.Reward)
		if !strings.HasPrefix(w, "+") || !strings.Contains(w, "XP") {
			t.Errorf("%s's reward reads %q", bt.ID, w)
		}
		if bt.Group == 3 && (!uncommon || !strings.Contains(w, "Uncommon weapon")) {
			t.Errorf("%s's reward reads %q, want an Uncommon weapon", bt.ID, w)
		}
	}
	if s := shortGoal(keep.Bounty{Goal: keep.Goal{Kind: keep.GoalDefeat, Creature: "bloom_spitter"}}); s != "Bloom spitters" {
		t.Errorf("a creature's goal reads %q", s)
	}
}
