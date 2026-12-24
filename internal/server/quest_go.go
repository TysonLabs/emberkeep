package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Going somewhere (quest.Go): past some places in a row, to any one of
// several, and there jumping or standing still.

const (
	jumpGap   = 0.3  // seconds between two jumps that count
	jumpAlong = 1.5  // after the Show hint Pip jumps too, this often
	stillSlip = 0.05 // how far somebody who stands still may move, in blocks
	foundLate = 20.0 // seconds after the Show hint until any place will do
)

// goes looks whether a keeper is where their step sends them.
func (s *Server) goes(p *player, v questView, dt float64) {
	g, m := v.s.Go, p.moreOf(v)
	if v.q.SceneOf(v.i) == "" && s.slips(p, v) {
		return // quest_trail.go
	}
	n, all := g.Way(v.e)
	if !all {
		if s.isAt(p, v, g.Through[n]) {
			s.credit(p, v, quest.Did{What: quest.DidReach, N: n + 1})
		}
		return
	}
	at := s.thereNow(p, v)
	switch {
	case g.Jumps > 0:
		if at && p.eased(v) && s.now >= m.jumped+jumpAlong {
			m.jumped = s.now
			s.credit(p, v, quest.Did{What: quest.DidJump})
		}
	case g.Still > 0:
		// Whoever moves loses nothing: it goes on where it was.
		if at && v.of == p && dist3(p.pos, m.stillAt) <= stillSlip {
			if m.still += dt; m.still >= 1 {
				m.still--
				s.apply(p, p, v, quest.Did{What: quest.DidStill})
			}
		}
		m.stillAt = p.pos
	case at, len(g.Any) > 0 && p.eased(v) && p.q.idle >= questShow+foundLate:
		s.credit(p, v, quest.Did{What: quest.DidReach})
	}
}

// thereNow says whether a keeper is at the place of a go step, or at any of
// those that do as well.
func (s *Server) thereNow(p *player, v questView) bool {
	g := v.s.Go
	return s.isAt(p, v, g.To) || slices.ContainsFunc(g.Any, func(pl quest.Place) bool { return s.isAt(p, v, pl) })
}

// questJump is a keeper who jumped.
func (s *Server) questJump(p *player) {
	v, ok := s.current(p)
	if !ok || v.s.Go == nil || v.s.Go.Jumps == 0 {
		return
	}
	if _, all := v.s.Go.Way(v.e); !all || !s.thereNow(p, v) {
		return
	}
	if m := p.moreOf(v); s.now >= m.jumped+jumpGap {
		m.jumped = s.now
		s.credit(p, v, quest.Did{What: quest.DidJump})
	}
}
