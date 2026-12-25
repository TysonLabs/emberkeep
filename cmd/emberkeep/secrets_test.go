package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// standAtSecret puts the player at a cell, on its floor, and tells the
// server, as walking there does.
func standAtSecret(g *game, c [3]int) {
	g.player.Pos = [3]float64{float64(c[0]) + 0.5, float64(c[1]), float64(c[2]) + 0.5}
	g.tell(proto.Moved{Pos: g.player.Pos})
	g.hear(g.link.Events())
}

func keepRoomOf(t *testing.T, g *game, id string) worldgen.KeepRoom {
	t.Helper()
	r, ok := g.keepSecrets().Room(id)
	if !ok {
		t.Fatalf("no room %q", id)
	}
	return r
}

// At a cracked wall of the Keep the prompt offers to push it, and F
// pushes it open (the Guide stays shut); the door opens in the game's own
// world from the server's chunks, a toast says so, and the prompt goes.
// Walking in finds the room: its Codex entry and the toast.
func TestFPushesACrackedWallOpen(t *testing.T) {
	g, _, _ := joinedOld(t)
	r := keepRoomOf(t, g, "herb_nook")
	standAtSecret(g, r.Front)
	if w := g.promptWord(); w != "Push the cracked stone" {
		t.Fatalf("at the cracked wall the prompt says %q", w)
	}
	g.pressUse()
	if g.at.menu {
		t.Fatal("F at the cracked wall opened the Guide")
	}
	g.hear(g.link.Events())
	for _, c := range r.Door {
		if b := g.valley.At(c.X, c.Y, c.Z); b != world.Air {
			t.Fatalf("the game's door is %v at %d, %d, %d after the push", b, c.X, c.Y, c.Z)
		}
	}
	if len(g.gear.toasts) != 1 || !strings.Contains(g.gear.toasts[0].words, "door opens") {
		t.Errorf("the toasts are %+v", g.gear.toasts)
	}
	if w := g.promptWord(); w == "Push the cracked stone" {
		t.Error("the open door still offers a push")
	}
	if g.found["secret_herb_nook"] {
		t.Fatal("the room's Codex entry is found before the room")
	}
	standAtSecret(g, [3]int{(r.X0 + r.X1) / 2, r.Y0, (r.Z0 + r.Z1) / 2})
	if !g.found["secret_herb_nook"] || !g.secrets.finds.HasFound(r.ID) {
		t.Error("walking in did not find the room's Codex entry")
	}
	want := fmt.Sprintf("Secret found · 1 / %d", len(g.keepSecrets().Rooms))
	if last := g.gear.toasts[len(g.gear.toasts)-1]; last.words != want || !strings.HasPrefix(last.hint, "The Herbalist") || g.gear.big != "" {
		t.Errorf("the toast says %+v, want %q", last, want)
	}
}

// At a key's rest the prompt offers the key; F takes it, a toast says
// so, its Codex entry is found and the prompt goes. At its locked door,
// without the key the prompt says Locked and F tells which key; with it,
// Unlock.
func TestFTakesAKeyAndUnlocks(t *testing.T) {
	g, _, _ := joinedOld(t)
	r := keepRoomOf(t, g, "captains_strongroom")
	standAtSecret(g, r.Front)
	if w := g.promptWord(); w != "Locked" {
		t.Fatalf("at the locked door without its key the prompt says %q", w)
	}
	g.pressUse()
	g.hear(g.link.Events())
	if !strings.Contains(g.said, "the Smith's Key opens it") && !strings.Contains(g.said, "The Smith's Key opens it") {
		t.Errorf("F at the locked door says %q", g.said)
	}
	var rest worldgen.KeepRest
	for _, k := range g.keepSecrets().Rests {
		if k.Key == r.Key {
			rest = k
		}
	}
	standAtSecret(g, [3]int{rest.At[0] + 1, rest.At[1] - 1, rest.At[2]})
	if w := g.promptWord(); w != "Take the Smith's Key" {
		t.Fatalf("at the key's rest the prompt says %q", w)
	}
	g.pressUse()
	g.hear(g.link.Events())
	if !g.secrets.finds.Has(r.Key) || !g.found["key_"+r.Key] {
		t.Fatal("F at the rest did not take the key and find its Codex entry")
	}
	if n := len(g.gear.toasts); n == 0 || g.gear.toasts[n-1].kind != toastKey {
		t.Errorf("the toasts are %+v", g.gear.toasts)
	}
	if w := g.promptWord(); strings.HasPrefix(w, "Take") {
		t.Errorf("with the key the rest still offers %q", w)
	}
	standAtSecret(g, r.Front)
	if w := g.promptWord(); w != "Unlock" {
		t.Errorf("at the locked door with its key the prompt says %q", w)
	}
}

// The Codex knows how a secret is found.
func TestTheCodexFindsSecrets(t *testing.T) {
	f := codex.Found{}
	codexBook.Begin(f)
	if got := codexBook.Meet(f, codex.FindSecret, "herb_nook"); len(got) != 1 || got[0].ID != "secret_herb_nook" {
		t.Errorf("finding herb_nook finds %v", got)
	}
}

// The Guide button opens the Guide even at a secret: only F
// uses a secret, so a click never opens a door (Codex F2).
func TestTheGuideButtonAtASecretOpensTheGuide(t *testing.T) {
	g, _, _ := joinedOld(t)
	r := keepRoomOf(t, g, "herb_nook")
	standAtSecret(g, r.Front)
	g.useMicro(microGuide)
	if !g.at.menu {
		t.Fatal("the Guide button at the cracked wall did not open the Guide")
	}
	g.hear(g.link.Events())
	if c := r.Door[0]; g.valley.At(c.X, c.Y, c.Z) == world.Air {
		t.Error("the Guide button pushed the cracked wall open")
	}
}

// Tab switches from another menu to the Guide even at a secret: a world
// action must not pass through Inventory (or another modal) behind it.
func TestTabFromInventoryAtASecretOpensTheGuide(t *testing.T) {
	g, _, _ := joinedOld(t)
	r := keepRoomOf(t, g, "herb_nook")
	standAtSecret(g, r.Front)
	g.openRPG(rpgInventory)
	g.pressUse() // nothing: a menu is open
	g.toggleGuide()
	if !g.at.menu || g.rpg.open != rpgNone {
		t.Fatalf("Tab from Inventory opened Guide %v and left RPG pane %d open", g.at.menu, g.rpg.open)
	}
	g.hear(g.link.Events())
	if c := r.Door[0]; g.valley.At(c.X, c.Y, c.Z) == world.Air {
		t.Error("Tab from Inventory pushed the cracked wall open behind the menu")
	}
}
