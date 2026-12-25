package server

import (
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Home Keep rises with what the world's keepers have done (#549,
// docs/home-keep.md): after a deed the Home Hex is made again as it is at the
// stage their deeds reach. Only a world with the Home layout has one.

// raiseHome brings the Home Keep to the stage that the deeds of all the
// keepers of this world reach, those away too. Call it when a deed is done.
// Several stages may come at once. No block outside the Home Hex changes, and
// a keeper whose place is still free stays where they are.
func (s *Server) raiseHome() {
	if s.land.Layout != hexgrid.Home {
		return
	}
	deeds := make([]dungeon.Deeds, len(s.players))
	for i, p := range s.players {
		deeds[i] = p.deeds
	}
	stage := uint8(homekeep.Built().Reached(int(s.land.KeepStage), deeds))
	if stage != s.land.KeepStage {
		s.setHome(stage)
	}
}

// setHome makes the Home Hex again as it is at a stage, and tells the keepers.
// Only a playtest scene (scene.go) sets one that is lower.
func (s *Server) setHome(stage uint8) {
	s.land.KeepStage, s.dirty = stage, true
	var changed [][3]int
	glow := false
	s.land.RestampTelling(s.world, func(x, y, z int, was, is world.BlockID) {
		changed, glow = append(changed, [3]int{x, y, z}), glow || was.Glows() || is.Glows()
	})
	for _, c := range build.ChangedIn(s.world, changed, glow) {
		ev := proto.Chunk{At: c, Data: s.world.AppendChunk(nil, c[0], c[1], c[2])}
		for _, p := range s.players {
			if p.here && p.in == proto.Land {
				p.out = append(p.out, ev)
			}
		}
	}
	for _, p := range s.players {
		if p.here {
			p.out = append(p.out, proto.KeepStage{Stage: stage})
		}
		s.stepOut(p)
	}
}

// stepOut puts a keeper whose place on the land is in something solid now on
// the landing beside the Central Hearth. One who is away, or in another
// world, comes back to that place later: they are put there now.
func (s *Server) stepOut(p *player) {
	at, yaw := p.onLand()
	if !s.overlapsHeart(at) {
		return // what stands there is a player's own
	}
	body := physics.Player{Pos: at}
	if body.Free(s.world); body.Pos == at {
		return
	}
	x, z, ok := s.land.KeepLanding()
	if !ok {
		return
	}
	at = physics.Spawn(s.world, x, z).Pos
	switch {
	case p.in != proto.Land:
		p.left = at
	case p.here:
		s.putAt(p, at, yaw)
	default:
		p.pos = at
	}
}
