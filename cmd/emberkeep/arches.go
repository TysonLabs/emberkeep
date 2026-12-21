package main

import (
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Keep's dungeon arches (#429): a player who walks into an arch's
// passage in the Hearthyard is offered its dungeon. Tab there opens the
// Guide's party page for it ("Your Party" first, as the Dungeons page's
// Go does, #326), or, for the end dungeon while it is locked, the
// Dungeons page, where its card says what opens it.

// inArch gives the arch whose passage the player stands in.
func (g *game) inArch() (worldgen.KeepArch, bool) {
	if g.at.realm != proto.Land || g.flying || g.busy() {
		return worldgen.KeepArch{}, false
	}
	x, y, z := g.player.Pos[0], g.player.Pos[1], g.player.Pos[2]
	for _, a := range g.land.KeepArches() {
		if x >= float64(a.X0) && x < float64(a.X1) && z >= float64(a.Z0) && z < float64(a.Z1) &&
			y >= float64(a.Y0)-1 && y < float64(a.Y1) {
			return a, true
		}
	}
	return worldgen.KeepArch{}, false
}

// archWord is the prompt in an arch: Enter and the dungeon's name.
func archWord(a worldgen.KeepArch) string {
	if d := dungeonTier().Any(a.Dungeon); d != nil {
		return "Enter " + d.Name
	}
	return "Enter " + a.Name
}

// openArch opens the Guide on the arch's dungeon.
func (g *game) openArch(a worldgen.KeepArch) {
	t := dungeonTier()
	g.guide.entry = guideDungeons
	d := t.Any(a.Dungeon)
	if d == nil || t.IsEnd(d) && !t.EndOpen(g.deeds) {
		return // the Dungeons page, with the lock on the end dungeon's card
	}
	g.guide.party, g.partyNote = d.ID, partyNote{}
}
