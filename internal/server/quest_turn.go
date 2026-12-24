package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A thing in hand that is turned until it fits (carry.turns, carry.flip). It
// goes in by itself as it fits, at its place.

// turnHand turns what a keeper carries.
func (s *Server) turnHand(p *player, v questView, r proto.PropAct) bool {
	if v.s.Carry == nil || !v.s.Carry.Fitted() || !finite(r.Turn) || math.Abs(r.Turn) > 100 {
		return false
	}
	p.q.hand.turn = ((int(math.Round(r.Turn/(math.Pi/2))) % 4) + 4) % 4
	p.q.hand.flip = r.Flip
	return true
}

// fitsIn says whether what a keeper carries goes in as they hold it. After
// the Show hint it turns itself.
func (s *Server) fitsIn(p *player, v questView) bool {
	c := v.s.Carry
	return c == nil || c.Prop != p.q.hand.prop || p.eased(v) || c.Fits(p.q.hand.turn, p.q.hand.flip)
}

// offPlace says whether a keeper holds a thing at its place that does not fit
// as it is.
func (s *Server) offPlace(p *player, v questView) bool {
	return v.s.Carry != nil && p.q.hand != nil && p.q.hand.quest == v.q.ID && p.q.hand.prop == v.s.Carry.Prop &&
		s.isAt(p, v, v.s.Carry.To) && !s.fitsIn(p, v)
}
