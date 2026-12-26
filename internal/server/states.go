package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The states a skill leaves (#371, S3, docs/skills.md): a keeper's
// raised shield (Raise Shield) and ward (Ember Shield), a creature's
// taunt (Shield Bang) and pin (Snare Arrow). A spot's slow (Drowsy Smoke)
// is in slowAt (weapons.go).

// raise is a raised shield's blow at its hit: for the guard's seconds,
// hits from the front take less harm (guarded).
func (s *Server) raise(p *player, b blow) {
	g := b.skill.Guard
	p.guard, p.guardFrom, p.guardUntil = g, b.lands, b.lands+g.Seconds
	s.tellIn(p.in, nil, s.guardSaid(p))
}

// lower ends a player's raised shield and held block at once: a dodge roll, the weapon
// put away, going down or leaving a run. Everyone in their world is told
// it is down, if it was still up.
func (s *Server) lower(p *player) {
	up := p.block.up || p.guard != nil && s.now < p.guardUntil
	p.guard, p.guardFrom, p.guardUntil, p.block.up = nil, 0, 0, false
	if up {
		s.tellIn(p.in, nil, s.guardSaid(p))
	}
}

// unward takes a player's ward away, telling everyone in their world if
// it still held.
func (s *Server) unward(p *player) {
	held := p.ward > 0 && s.now < p.wardUntil
	p.ward, p.wardFrom, p.wardUntil = 0, 0, 0
	p.parts.ward = kept{}
	if held {
		s.tellIn(p.in, nil, proto.Warded{Who: p.number, Until: s.now})
	}
}

// guarded gives the harm a hit from a creature takes from a player with
// their shield raised at a moment: the guard's share of it, at least 1,
// for a hit from within the guard's arc of the way they face, else all
// of it. A friend's Umbrella does the same for those behind it.
func (s *Server) guarded(p *player, by *thing, harm int, at float64) int {
	if harm <= 0 {
		return harm
	}
	taken := min(p.guards(by, harm, at), p.behind(by, harm, at)) // the better one, not both (#635)
	for _, o := range s.players {
		if s.shelters(o, p) {
			taken = min(taken, o.guards(by, harm, at)) // Umbrella (#481)
		}
	}
	return taken
}

// warded gives the harm left of a hit after a player's ward at a moment
// takes what it can, and tells everyone in their world what is left of
// the ward.
func (s *Server) warded(p *player, harm int, at float64) int {
	if p.ward <= 0 || harm <= 0 || at < p.wardFrom || at >= p.wardUntil {
		return harm
	}
	took := min(p.ward, harm)
	p.ward -= took
	s.tellIn(p.in, nil, proto.Warded{Who: p.number, Left: p.ward, Until: p.wardUntil})
	if p.ward == 0 {
		s.wardUsed(p, at) // Pop (#482)
	}
	return harm - took
}

// giveWard gives a player a spot's ward at a moment, from a player's
// skill. A ward they still have that takes more stays; the time is the
// new ward's.
func (s *Server) giveWard(p, by *player, w *combat.Ward, at float64) {
	if !s.mayHelp(by, p) {
		return // #635
	}
	left := w.Absorb
	from := at
	if at >= p.wardFrom && at < p.wardUntil {
		left = max(left, p.ward)
		from = p.wardFrom // the existing protection continues without a gap
	}
	p.ward, p.wardFrom, p.wardUntil = left, from, at+w.Seconds
	s.tellIn(p.in, nil, proto.Warded{Who: p.number, By: by.number, Left: p.ward, Until: p.wardUntil})
}

// taunt makes a creature an around hit reached pick the player as its
// target until the moment given, whatever is nearer (Shield Bang). The
// dummy has no mind to change.
func (s *Server) taunt(p *player, t *thing, until float64) {
	if b := t.brain; b != nil {
		b.taunt, b.tauntUntil, b.target = p, until, p
	}
}

// untaunt ends a keeper's Shield Bang taunts and parry counter on going
// down or leaving the run. Neither resumes after a quick revive.
func (s *Server) untaunt(p *player) {
	s.endCounter(p)
	for _, t := range s.things {
		if b := t.brain; b != nil && b.taunt == p {
			b.taunt, b.tauntUntil = nil, 0
		}
	}
}

// taunted gives the player a creature is taunted by now, if they are
// still up in its run and not hidden, or nil.
func (s *Server) taunted(t *thing) *player {
	b := t.brain
	if b == nil || b.taunt == nil || s.now >= b.tauntUntil || t.run == nil || !s.sees(t.run, b.taunt) {
		return nil
	}
	return b.taunt
}

// pin holds a creature a shot hit from walking until a moment (Snare
// Arrow). The dummy does not walk.
func (s *Server) pin(t *thing, until float64) {
	if t.of != nil {
		s.hinder(t, until-s.now, s.now) // #635
		return
	}
	if t.brain != nil {
		t.pinUntil = max(t.pinUntil, until)
		s.tellThing(t, proto.Pinned{Thing: t.id, Until: t.pinUntil}) // its vines (#371 S5)
	}
}

// charge is a dash's blow at its hit (#371 S4: Shield Charge): every
// enemy in the strip from where the body started, along the way the blow
// faces, as long as the dash up to the first solid block and as wide as
// the clip's shape, takes the skill's harm and is pushed. A dash back
// (Leap Back) hits nothing. The body's move is the game's, in its
// physics ticks (combat.MoveStep).
func (s *Server) charge(p *player, b blow) {
	m := b.skill.Move
	if m.Back || m.Trap != nil || m.Ready > 0 {
		s.leapt(p, b) // #481
	}
	if m.Back || b.skill.Harm <= 0 {
		return
	}
	length := m.Blocks
	from := [3]float64{b.from[0], b.from[1] + shotRise, b.from[2]}
	sin, cos := math.Sincos(b.yaw)
	to := [3]float64{from[0] + cos*length, from[1], from[2] + sin*length}
	if _, at, blocked := solidBetween(s.blocksOf(p.in), from, to); blocked {
		length *= at // it stops at a wall
	}
	area := s.mixDash(p, b, combat.Area{Form: combat.Strip, At: b.from, Length: length, Width: b.skill.Across(), Facing: b.yaw}) // #484
	var beaten []*thing
	for _, t := range s.things {
		if !s.mayHurt(p, t, b.lands) || !s.inside(t.in, area, t.pos, t.girth) {
			continue
		}
		if s.hurt(p, t, b.skill.Harm, b.lands) {
			beaten = append(beaten, t)
			continue
		}
		if b.skill.Knock > 0 {
			s.knock(p, t, b.skill.Knock)
		}
		s.heavyPoise(t, b.family, b.n, false, b.lands) // #639
		s.moved(p, t, b.skill, b.lands)
	}
	for _, t := range beaten {
		s.defeat(t, b.lands)
	}
}

// rekindle gets a downed keeper in a dungeon run or a ward of the Keep
// (#443) up at a moment, as a friend's help does (#371 S4: Rekindle). A
// keeper down in Sparring gets up by themselves, on the ring's edge, so a
// Rekindle leaves them.
func (s *Server) rekindle(p *player, at float64) {
	if r := s.runOf(p); r == nil || r.delve == nil && r.kw == nil && r.quest == nil || !p.down {
		return
	}
	p.upAt = at
	s.getUp(p)
}
