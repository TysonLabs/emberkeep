package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The held block and the Perfect Parry (#635). A game only says that the
// button went down or up; the server decides what the shield is worth. The
// numbers are the block section of data/movement/fluidity.json, and the
// shares of poise in data/knockback/knockback.json.

// blockHeld is the Until of the Guarded of a held block, in seconds from
// now: it has no end of its own, and is told again as it is lowered.
const blockHeld = 1e6

// holding is a keeper's held block.
type holding struct {
	button  bool    // their game says the button is down
	up      bool    // the shield is up
	from    float64 // since when
	timed   bool    // it may parry just after that
	pressed float64 // the last press that was no resume
	any     bool    // there was one
	// counter is until when their next blow is a counter, after a parry.
	counter float64
}

// block takes a press or a release of the block button. A press without a
// release before it is a game that raises the shield again after a blow, as
// the button is still down: it blocks and never parries. Nor does a press
// too soon after the last one, so tapping is no parry that never ends.
func (s *Server) block(p *player, on bool) {
	k := &p.block
	if !on {
		k.button = false
		s.unblock(p)
		return
	}
	again := k.button
	k.button = true
	timed := !again && (!k.any || s.now >= k.pressed+fluidity.Tuned().Block.ParryRestMS/1000-1e-9)
	if !again {
		k.pressed, k.any = s.now, true
	}
	if k.up || !p.fighting || p.down || p.char.Hand != progress.SwordShield {
		return
	}
	k.up, k.from, k.timed = true, s.now, timed
	s.delveRoll(p) // the shield was used: Brave and bold (#325)
	s.echoStop(p)  // #486
	s.tellIn(p.in, nil, s.guardSaid(p))
}

// unblock lowers a held block. A Raise Shield that is on stays.
func (s *Server) unblock(p *player) {
	if !p.block.up {
		return
	}
	p.block.up = false
	s.tellIn(p.in, nil, s.guardSaid(p))
}

// guardSaid is what tells a game of a keeper's shield now: a held block, else
// a Raise Shield that is on, else that it is down.
func (s *Server) guardSaid(p *player) proto.Guarded {
	switch {
	case p.block.up:
		return proto.Guarded{Who: p.number, From: p.block.from, Until: s.now + blockHeld}
	case p.guard != nil && s.now < p.guardUntil:
		return proto.Guarded{Who: p.number, From: p.guardFrom, Until: p.guardUntil}
	}
	return proto.Guarded{Who: p.number, From: s.now, Until: s.now}
}

// facesHit says whether a hit from a thing meets a held block at a moment.
func (p *player) facesHit(by *thing, at float64) bool {
	k, arc := &p.block, fluidity.Tuned().Block.ArcDeg*math.Pi/180
	return k.up && at >= k.from && (flat(by.pos, p.pos) <= 1e-9 || offWay(p, by.pos) <= arc/2+1e-9)
}

// behind gives the harm that gets through a held block.
func (p *player) behind(by *thing, harm int, at float64) int {
	if harm <= 0 || !p.facesHit(by, at) {
		return harm
	}
	return max(1, int(math.Round(float64(harm)*fluidity.Tuned().Block.HarmShare)))
}

// inTime says whether a held block went up just before a moment, so that it
// parries a blow from the front. The press counts from when it is heard, as a
// dodge roll does (dodgeRoll).
func (p *player) inTime(by *thing, at float64) bool {
	return p.block.timed && p.facesHit(by, at) && at-p.block.from <= fluidity.Tuned().Block.ParryMS/1000+1e-9
}

// parries says whether a keeper turns away the attack of a creature that
// lands on them at a moment.
func (p *player) parries(t *thing, at float64) bool {
	return t.brain.attack.Parry && at >= p.safeUntil && p.inTime(t, at)
}

// parried is what a keeper's perfect parry gives them: their next blow is a
// counter. What it does to the creature is wear.
func (s *Server) parried(p *player, t *thing, at float64) {
	p.foughtAt = s.now // no rest in the middle of a fight (#670)
	p.block.counter = at + fluidity.Tuned().Block.CounterMS/1000
	s.tellThing(t, proto.Parried{Who: p.number, Thing: t.id, At: at})
	s.status(p, proto.StatusCounter, 0, 0, p.block.counter)
	s.diaryStruck(p, t, 0, true) // #622
}

// endCounter also tells observers when a fight ends before the next hit.
func (s *Server) endCounter(p *player) {
	if p.block.counter > s.now {
		s.status(p, proto.StatusCounter, 0, 0, s.now)
	}
	p.block.counter = 0
}

// countered ends a keeper's counter as it hits.
func (s *Server) countered(p *player, t *thing, at float64) {
	s.endCounter(p)
	if t.brain != nil && t.health > 0 {
		s.wear(t, s.knocks().Poise.Counter, at)
	}
}

// turned is what a parry does to the creature. One of no rank reels. One with
// a poise is not stopped, but loses a large part of it.
func (s *Server) turned(t *thing, at float64) {
	if s.wear(t, s.knocks().Poise.Parry, at) || t.health <= 0 {
		return
	}
	n := s.stands(t)
	reels := fluidity.Tuned().Block.ReelMS / 1000
	if n.Poise > 0 || n.Timed > 0 || t.brain == nil || reels <= 0 {
		return
	}
	t.poise = poise{from: at, until: at + reels, harm: s.knocks().Poise.Harm}
	s.interrupt(t, at)
	for _, e := range s.staggerSaid(t, at, false) {
		s.tellThing(t, e)
	}
}
