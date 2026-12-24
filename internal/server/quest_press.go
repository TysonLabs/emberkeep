package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The key in time (use.beat) and the key held (use.hold).
//
// The rings are the server's clock's, the same for everybody: friends press
// on one beat. A ring that was pressed on is over for that keeper. A press
// too soon is a "clonk" and costs nothing; after three the glow waits, and
// any press counts, as after the Show hint.

const (
	beatRest   = 0.5 // seconds from a ring that closed to the next: a late press still counts
	beatClonks = 3
	holdPress  = 0.25 // what one press of a key that is not held is worth, in seconds
	holdGap    = 0.45 // presses this near one another are one long one
)

// questHold is a key held on a thing: since from, if it was never let go, and
// last pressed at last.
type questHold struct {
	spot       int
	from, last float64
}

// ring gives which ring it is now, when it opened and when it closes. A
// keeper who pressed on this one has the next, which has not opened yet.
func (s *Server) ring(m *questMore, beat float64) (n int, from, until float64) {
	n = max(1, int(math.Floor(s.now/(beat+beatRest)))+1)
	if n <= m.beat {
		n = m.beat + 1
	}
	from = float64(n-1) * (beat + beatRest)
	return n, from, from + beat
}

// patient says that the glow waits for a keeper.
func (p *player) patient(v questView) bool {
	return p.eased(v) || p.q.more.key == v.key() && p.q.more.clonks >= beatClonks
}

// ringOn puts the ring on a thing, or how far the key was held.
func (s *Server) ringOn(p *player, v questView, n int, e *proto.QuestProp) {
	if !p.looksAt(v) || p.q.more.key != v.key() {
		return
	}
	u, m := v.s.Use, &p.q.more
	if u.Beat > 0 && !p.patient(v) {
		_, e.From, e.Until = s.ring(m, u.Beat)
	}
	if h := m.hold; u.Hold > 0 && h.spot == n && s.now-h.last <= holdGap {
		e.From, e.Until = h.from, h.from+u.Hold
	}
}

// pressThing is the key on a thing that wants it in time, or held.
func (s *Server) pressThing(p *player, v questView, r proto.PropAct, does string) bool {
	u, m := v.s.Use, p.moreOf(v)
	use := func() bool {
		return s.credit(p, v, quest.Did{What: quest.DidUse, Prop: r.Prop, Spot: r.Spot}) != quest.Nothing
	}
	if u.Hold > 0 && !p.eased(v) {
		h := &m.hold
		if h.spot != r.Spot {
			*h = questHold{spot: r.Spot, from: s.now, last: s.now}
		}
		if s.now-h.last > holdGap || h.from == h.last {
			// It was let go: it goes on where it was.
			h.from = s.now - (h.last - h.from) - holdPress
		}
		h.last = s.now
		if s.now-h.from < u.Hold-1e-6 {
			p.q.idle = 0
			return true
		}
		m.hold = questHold{}
		return use()
	}
	if u.Beat == 0 || p.patient(v) {
		return use()
	}
	n, from, until := s.ring(m, u.Beat)
	early := max(0.35, min(0.6, u.Beat*0.35))
	switch {
	case s.now < from:
		return true // a second press on the last ring
	case s.now >= until-early, does == quest.DoesAnyBeat:
		m.beat = n
		return use()
	}
	m.clonks++
	s.wrongGuess(p, v, r.Prop, r.Spot)
	return true
}
