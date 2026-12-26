package server

import (
	"github.com/TysonLabs/emberkeep/internal/combos"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A boss at half its health (#635): once in a fight, when the move under way
// is over, it roars. It attacks nobody then, and may be hit. After it, it
// makes its other moves. newCourse takes it back. The Nature Elemental has
// phases of his own (boss.go).

// roars says whether a boss roars now, and starts it when that is due.
func (s *Server) roars(t *thing) bool {
	b := t.brain
	if !b.course.half && 2*t.health <= t.most {
		b.course.half, b.course.next, b.course.move = true, 0, nil
		b.course.roar = s.now + combos.Built().Roar
		b.ready = max(b.ready, b.course.roar)
		s.thingStatus(t, proto.StatusRoar, 0, 0, b.course.roar)
		s.phaseIs(t, proto.PhaseHalf)
	}
	return s.now < b.course.roar
}
