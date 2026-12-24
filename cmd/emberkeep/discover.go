package main

import (
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Codex the game is built with, and what was wrong in it. A wrong
// entry is left out; the game log says why when the game starts.
var codexBook, codexWrong = codex.Load(data.Codex, "codex")

// weaponCodex gives the Codex id of each weapon.
var weaponCodex = map[*combat.Weapon]string{combat.SwordAndShield: "sword_and_shield", combat.Of(progress.Bow): "bow"}

// placeCodex gives the Codex name of each world.
var placeCodex = map[int]string{proto.Land: "land", proto.Grounds: "grounds", proto.Workshop: "workshop"}

// sayCodexWrong logs what is wrong in the Codex, once at the start.
func sayCodexWrong() {
	for _, err := range codexWrong {
		glog.Printf("codex: left out: %v", err)
	}
}

// meet finds the Codex entries that meeting something finds. What is
// found lasts for this game only: nothing saves it per player yet.
func (g *game) meet(kind, target string) {
	if g.found == nil {
		g.found = codex.Found{}
		codexBook.Begin(g.found)
	}
	for _, e := range codexBook.Meet(g.found, kind, target) {
		glog.Printf("codex: found %s", e.ID)
	}
}
