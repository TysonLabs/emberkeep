package server

import (
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/flow"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Water flows on the land only (#388): the grounds, the workshops and the
// dungeons keep theirs still. A dungeon's flood water lies in shallow
// strips along its walls and goes down all at once (dungeon.go); flowing,
// it would spill over the floor.

// startWater starts the land's water moving, once the land is made or
// loaded. Water never runs past the land's edge into the empty world.
func (s *Server) startWater() {
	s.water = flow.New(s.world, func(x, z int) bool { return s.land.KindAt(x, z) != worldgen.Beyond })
}

// waterTick moves the land's water when a step is due, and sends the
// chunks it changed to everyone on the land: each chunk once a step,
// however many of its blocks changed.
func (s *Server) waterTick(dt float64) {
	changed := s.water.Tick(dt)
	if len(changed) == 0 {
		return
	}
	s.dirty = true
	for _, c := range build.ChunksOf(changed) {
		ev := proto.Chunk{At: c, Data: s.world.AppendChunk(nil, c[0], c[1], c[2])}
		for _, o := range s.players {
			if o.here && o.in == proto.Land {
				o.out = sendChunk(o.out, ev)
			}
		}
	}
}
