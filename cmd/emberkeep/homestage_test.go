package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// A new stage of the Home Keep frees a player whose place a wall took, but
// only on the land: in a dungeon the wall there is not the Keep's. A world of
// the Old layout has no stages.
func TestTheHomeKeepRisesRoundThePlayer(t *testing.T) {
	in := [3]float64{8.5, 5, 8.5}
	for name, c := range map[string]struct {
		land        worldgen.Land
		realm       int
		stage       uint8
		stays, told bool
	}{
		"on the land":    {land: worldgen.FreshHome(7, 1), realm: proto.Land, told: true},
		"in a dungeon":   {land: worldgen.FreshHome(7, 1), realm: proto.Land + 1, stays: true, told: true},
		"the Old layout": {land: worldgen.FreshOld(7, 1), realm: proto.Land, stays: true},
	} {
		w := &world.World{}
		for y := range 7 {
			w.Set(8, y, 8, world.Stone)
		}
		g := &game{land: c.land, valley: w, player: physics.Player{Pos: in}}
		g.at.realm = c.realm
		g.keepRises(2)
		if stays := g.player.Pos == in; stays != c.stays {
			t.Errorf("%s: the player is at %v", name, g.player.Pos)
		}
		if told := g.land.KeepStage == 2; told != c.told {
			t.Errorf("%s: the land is at stage %d", name, g.land.KeepStage)
		}
	}
}
