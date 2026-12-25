package server

import (
	"sync"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// In the Home layout (#549) no Keep stands in the land, and the set pieces
// that are copies of a part of it are as they are in an Old world of the same
// seed. That Keep is made for them once and dropped when they are cut from
// it. It takes some seconds, so it begins beside the game when the first
// keeper comes, long before a quest leads anybody into one.

// planBlocks makes the blocks of the Keep for a land that has none; a test
// puts one that remembers.
var planBlocks = worldgen.Land.KeepCopy

// makePlan begins to make the set pieces that are copies of the Keep, in a
// land without one.
func (s *Server) makePlan() {
	if s.land.HasKeep() || s.plan != nil {
		return
	}
	land, blocks := s.land, planBlocks
	if s.generate != nil {
		blocks = func(l worldgen.Land) *world.World { return s.generate(l.KeepPlan()) }
	}
	var stages []*quest.Stage
	for _, st := range s.questBook().Stages {
		if st.Copy != nil && st.Copy.Of == quest.InKeep {
			stages = append(stages, st)
		}
	}
	s.plan = sync.OnceValue(func() map[string]*world.World {
		out := map[string]*world.World{}
		if len(stages) == 0 {
			return out
		}
		from := blocks(land)
		for _, st := range stages {
			w := new(world.World)
			copyStage(w, st, from, keepCorner(land, st))
			out[st.ID] = w
		}
		return out
	})
	ready := make(chan struct{})
	s.planReady = ready
	go func(build func() map[string]*world.World) {
		build()
		close(ready)
	}(s.plan)
}

// stageReady lets the game loop retry entry on a later tick while the
// background Keep is still being built after a restart.
func (s *Server) stageReady(st *quest.Stage) bool {
	if s.land.HasKeep() || st.Copy == nil || st.Copy.Of != quest.InKeep {
		return true
	}
	s.makePlan()
	select {
	case <-s.planReady:
		return true
	default:
		return false
	}
}

// stageOfPlan gives the blocks a set piece copies from the Keep, for a land
// without one. It waits for them when they are not made yet.
func (s *Server) stageOfPlan(st *quest.Stage) *world.World {
	s.makePlan()
	w := s.plan()[st.ID]
	if w == nil { // the book has changed since: a test's
		s.plan = nil
		s.makePlan()
		w = s.plan()[st.ID]
	}
	return w
}
