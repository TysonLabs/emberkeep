package server

import (
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A fight that is won by covering everybody and not by harm (quest.Scene.Hit,
// #470): no blow takes anything from its creatures. Each counts once, as the
// skill the step asks for lands on it. Then it stands there for a moment, for
// all to see, and trots off. After the answer was shown any blow will do.

// coverFor is how long a covered creature stands there, in seconds.
const coverFor = 2.5

// covers gives the skill a quest's fight is won with, or nil.
func (r *run) covers() *quest.Hit {
	if r == nil || r.quest == nil || r.quest.step.Scene == nil {
		return nil
	}
	return r.quest.step.Scene.Hit
}

// coverFoes covers every creature a keeper's blow is on, if it is a blow like
// that.
func (s *Server) coverFoes(p *player, weapon string, skill int, drawn float64, on func([3]float64) bool) {
	r := s.questFightOf(p)
	h := r.covers()
	if h == nil || !h.Is(weapon, skill, drawn) && !s.answered(r) {
		return
	}
	for _, t := range r.foes {
		if _, done := r.quest.cover[t]; done || !t.active(s.now) || !on(t.pos) {
			continue
		}
		r.quest.cover[t] = s.now + coverFor
		s.stop(t, p, coverFor+1, s.now)
		s.tellThing(t, proto.Hurt{ID: t.id, By: p.number, Health: t.health, Cause: proto.CauseSpot})
		s.questCount(r)
	}
}

// uncover lets those go who stood there long enough.
func (s *Server) uncover(r *run) {
	var gone []*thing
	for _, t := range r.foes {
		if at, ok := r.quest.cover[t]; ok && s.now >= at {
			gone = append(gone, t)
		}
	}
	for _, t := range gone {
		s.defeat(t, s.now)
	}
}

// covering says whether a set piece has creatures who stand there covered:
// it is not over before they went.
func (s *Server) covering(c *questScene) bool {
	for _, r := range s.questFights {
		if r.in == c.in && len(r.quest.cover) > 0 {
			return true
		}
	}
	return false
}
