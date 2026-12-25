package main

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/hints"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Codex the game is built with, and what was wrong in it. A wrong
// entry is left out; the game log says why when the game starts.
var codexBook, codexWrong = hints.Load()

// keeplessBook is codexBook in a world with no giant Keep (#549): with none
// of the categories of the Keep's secrets, which nobody can find there, so
// they are neither shown nor counted.
var keeplessBook = codexBook.Without(func(c *codex.Category) bool {
	return slices.ContainsFunc(c.Entries, func(e *codex.Entry) bool { return e.Unlock.Type == codex.FindSecret })
})

// codexOf gives the Codex as a land's keepers see it.
func codexOf(l worldgen.Land) *codex.Book {
	if !l.HasKeep() {
		return keeplessBook
	}
	return codexBook
}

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

// meet finds the Codex entries that meeting something finds, and tells the
// server, which keeps them (#483, codexhints.go).
func (g *game) meet(kind, target string) {
	if g.found == nil {
		g.found = codex.Found{}
		codexBook.Begin(g.found)
	}
	for _, e := range codexBook.Meet(g.found, kind, target) {
		glog.Printf("codex: found %s", e.ID)
		g.tellMet(e)
	}
}
