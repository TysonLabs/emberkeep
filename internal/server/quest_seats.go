package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The Great Hall at supper (quest.Stage.Seats, #470): one set piece for every
// quest that fills a seat. Each keeper sees the giants they have helped, in
// their seats, and in a scene step whoever takes a seat by that quest comes
// in and sits down. The chairs of the others are empty: nobody is told of a
// giant before they met them.

// guestAfter is how long keepers are in the hall before the one who comes
// does, in seconds.
const guestAfter = 2.5

// seat gives one of the cast's seat in the Great Hall, 0 for none and for the
// Old Keeper, who is there for everybody.
func (s *Server) seat(who string) int {
	m, ok := s.questBook().Cast.Member(who)
	if !ok || who == oldKeeper {
		return 0
	}
	return m.Seat
}

// helped says whether a keeper has done a quest that seats one of the cast.
func (s *Server) helped(p *player, who string) bool {
	return s.questBook().Seated(p.journal, who)
}

// guest says whether one of the cast is who takes a seat in the scene a
// keeper is in: whoever sits there already does not come in again.
func (s *Server) guest(p *player, who string) bool {
	c := p.q.scene
	q := s.questBook().Quest(c.quest)
	return c.comes > 0 && q != nil && slices.Contains(q.Rewards.Seats, who) && !s.helped(p, who) && !s.cameIn(p, who)
}

// supper says whether one with a seat is in the hall for a keeper who is.
func (s *Server) supper(p *player, who string) bool {
	if s.guest(p, who) {
		return s.now >= p.q.scene.comes
	}
	return s.helped(p, who) || s.cameIn(p, who)
}

// atSupper gives how one of the cast is in the hall: whoever comes stands for
// a moment first.
func (s *Server) atSupper(p *player, m quest.Member) string {
	switch {
	case s.seat(m.ID) == 0:
		return ""
	case s.guest(p, m.ID) && s.now < p.q.scene.comes+quest.ComeStandFor:
		return castmodel.Stand
	}
	return castmodel.Sit
}

// supperMark gives the seat of the one who comes, also before they do.
func (s *Server) supperMark(p *player) (questSpot, bool) {
	c := p.q.scene
	for _, m := range c.stage.Cast {
		if c.stage.Seats && s.guest(p, m.Who) {
			return questSpot{in: c.in, at: m.At, reach: quest.DefaultWithin}, true
		}
	}
	return questSpot{}, false
}
