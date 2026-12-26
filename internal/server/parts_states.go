package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The states of #480: what a skill does to a creature's body (a pull, a
// push, a toss) and mind (wandering, sleep, nothing to throw), and to a
// friend (haste, hidden). A rooted creature and the end boss are steady:
// they are not moved, tossed, muddled or put to sleep, only slowed.

// steady says whether a creature stands whatever is done to it. The dummy
// is steady: it has no mind and no legs.
func (t *thing) steady() bool { return t.brain == nil || t.rooted() || t.brain.boss != nil }

// rooted says whether a creature never leaves its place: the end boss, and
// a kind that grows there (manner.rooted).
func (t *thing) rooted() bool { return t.brain != nil && (t.brain.rooted || manners[t.kind].rooted) }

// shift puts a creature somewhere it may stand, with the attack it may be
// in the middle of.
func (s *Server) shift(t *thing, to [3]float64) {
	if t.of != nil || t.evading() {
		return // a keeper stands where their game says (#635), and nothing moves one that runs home (#670)
	}
	s.carry(t, s.barred(t, s.keep(t, s.room(t, to))))
}

// pull drags a creature to so many blocks from a player, unless it is
// nearer or a solid block is between them.
func (s *Server) pull(p *player, t *thing, to float64) {
	if t.of != nil {
		s.hinder(t, hinderPush, s.now) // #635
		return
	}
	d := flat(t.pos, p.pos)
	to = max(to, t.girth+physics.HalfWidth)
	if t.steady() || d <= to {
		return
	}
	if _, _, blocked := solidBetween(s.blocksOf(t.in), chest(t.pos), chest(p.pos)); blocked {
		return
	}
	s.shift(t, [3]float64{p.pos[0] + (t.pos[0]-p.pos[0])/d*to, t.pos[1], p.pos[2] + (t.pos[2]-p.pos[2])/d*to})
}

// tossFall is how fast a tossed creature falls, in blocks a second a
// second: a toss of 3 blocks is 1 s in the air.
const tossFall = 24.0

// toss throws a creature up. In the air it does nothing, and an attack it
// was winding up is given up.
func (s *Server) toss(t *thing, blocks, at float64) {
	if t.of != nil {
		s.hinder(t, hinderPush, at) // #635
		return
	}
	if t.steady() || t.evading() {
		return
	}
	s.interrupt(t, at)
	k := &t.parts
	k.airFrom, k.airUntil, k.airHigh = at, at+2*math.Sqrt(2*blocks/tossFall), blocks
}

// lift gives how high above the ground a creature is now: a toss's arc.
func (s *Server) lift(t *thing) float64 {
	k := &t.parts
	if s.now >= k.airUntil {
		return 0
	}
	u := 2*(s.now-k.airFrom)/(k.airUntil-k.airFrom) - 1
	return max(0, k.airHigh*(1-u*u))
}

// thrown says whether the attack under way is a lob whose shot is in the
// air at a moment: nothing done to the creature takes it back.
func (b *brain) thrown(at float64) bool {
	a := b.attack
	return a.Lob > 0 && at >= b.start+a.WindUp || a.Throw > 0 && at >= b.start+a.Throw
}

// interrupt makes a creature lose the attack it is winding up.
func (s *Server) interrupt(t *thing, at float64) {
	if b := t.brain; b.winding() && !b.thrown(at) {
		s.giveUp(t, at, at+t.cooldown(b.attack))
	} else if b != nil {
		s.unchain(t) // #635
	}
}

// giveUp ends a creature's attack before its hit: its ground fades, and
// its next may start at ready.
func (s *Server) giveUp(t *thing, at, ready float64) {
	b := t.brain
	s.tellThing(t, proto.Cancelled{ID: t.id, At: at})
	s.telegraphCancelled(t, at)
	b.attack, b.in, b.more, b.course.move, b.ready = nil, nil, nil, nil, max(b.ready, ready)
}

// moved does what a skill does to a creature its hit reached and did not
// beat: a pull, then a toss (#480).
func (s *Server) moved(p *player, t *thing, k *combat.Skill, at float64) {
	if k.Pull > 0 {
		s.pull(p, t, k.Pull)
	}
	if k.Toss > 0 {
		s.toss(t, k.Toss, at)
	}
	s.touches(p, t, k, at) // #469
}

// spotStates gives the states of a spot's tick: haste and hiding to the
// friends inside, and a push, a wander and sleep to the enemies.
func (s *Server) spotStates(g *spot, at float64) {
	sp, area := g.skill.Spot, g.area()
	if sp.Haste != nil || sp.Hide > 0 {
		for _, o := range s.players {
			if !o.here || o.in != g.in || o.down || !s.inside(o.in, area, o.pos, physics.HalfWidth) {
				continue
			}
			if sp.Haste != nil {
				s.giveHaste(o, g.by, sp.Haste, at)
			}
			if sp.Hide > 0 && s.mayHelp(g.by, o) {
				if until := at + sp.Hide; until > o.parts.hiddenUntil {
					o.parts.hiddenUntil = until
					s.status(o, proto.StatusHidden, g.by.number, 0, until)
				}
			}
		}
	}
	if sp.Push <= 0 && sp.Wander <= 0 && sp.Sleep == nil {
		return
	}
	for _, t := range s.things {
		if t.in != g.in || !t.fair() && sp.Sleep == nil || !s.mayHurt(g.by, t, at) || !s.inside(t.in, area, t.pos, t.girth) {
			continue
		}
		if t.of != nil {
			s.hinder(t, max(sp.Push*hinderPush, sp.Wander, hinderSleep(sp)), at) // #635
			continue
		}
		if sp.Push > 0 {
			s.shove(t, g.at, sp.Push)
		}
		if g.did[t] {
			continue // a spot muddles each creature once
		}
		if g.did == nil {
			g.did = map[*thing]bool{}
		}
		g.did[t] = true
		if sp.Wander > 0 && !t.steady() {
			s.interrupt(t, at)
			t.parts.wanderUntil = max(t.parts.wanderUntil, at+sp.Wander)
			s.thingStatus(t, proto.StatusWander, g.by.number, 0, t.parts.wanderUntil)
		}
		if sl := sp.Sleep; sl != nil { // a dummy only nods: it is steady
			k := &t.parts
			k.sleepFrom, k.drowsy = at+sl.Drowsy, sl.Slow
			k.sleepUntil, k.sleepBy = k.sleepFrom+sl.Seconds, g.by.number
			s.thingStatus(t, proto.StatusDrowsy, k.sleepBy, k.drowsy, s.drowsyUntil(t))
		}
	}
}

// giveHaste makes a player run faster from a moment. A faster haste they
// still have stays, with the longer time. by is whose skill it is.
func (s *Server) giveHaste(p, by *player, h *combat.Haste, at float64) {
	if !s.mayHelp(by, p) {
		return // #635
	}
	k := &p.parts
	was, until := k.haste, k.hasteUntil
	if at >= k.hasteUntil {
		k.haste = 0
	}
	k.haste = max(k.haste, h.Share)
	k.hasteUntil = max(k.hasteUntil, at+h.Seconds)
	if k.haste != was || k.hasteUntil != until {
		s.status(p, proto.StatusHaste, by.number, k.haste, k.hasteUntil)
	}
}

// giveSlow slows a player whom an attack hurt, if it is one that does
// (#578). It never adds up: a new hit takes the place of the last, so only
// its time starts again.
func (s *Server) giveSlow(p *player, a *creature.Attack, at float64) {
	if a.Slow <= 0 || p.down {
		return
	}
	k := &p.parts
	k.slow, k.slowUntil = a.Slow, at+a.SlowFor
	s.status(p, proto.StatusSlow, 0, k.slow, k.slowUntil)
}

// hasteOf gives how many times their speed a player runs at a moment, with
// a friend's haste and a creature's chill. The player's game moves the
// body, and is told the same (Status).
func (p *player) hasteOf(at float64) float64 {
	share := 1.0
	if p.down {
		return share
	}
	if at < p.parts.hasteUntil {
		share = p.parts.haste
	}
	if at < p.parts.slowUntil {
		share *= p.parts.slow
	}
	return share
}

// sees says whether the creatures of a run may pick a player: up in it,
// and not hidden in smoke.
func (s *Server) sees(r *run, p *player) bool {
	return r.up(p) && s.now >= p.parts.hiddenUntil && !s.inPeace(r, p)
}

// hushed says whether a creature stands in a spot where no enemy throws.
func (s *Server) hushed(t *thing) bool {
	for _, g := range s.spots {
		if g.in == t.in && g.skill.Spot.NoThrow && s.now >= g.from && s.now <= g.until && s.inside(t.in, g.area(), t.pos, t.girth) {
			return true
		}
	}
	return false
}

// asleep says whether a creature sleeps at a moment.
func (t *thing) asleep(at float64) bool {
	return !t.steady() && at >= t.parts.sleepFrom && at < t.parts.sleepUntil
}

// drowsing gives the share of its speed a Lullaby lets a creature walk at:
// drowsy before it sleeps, or for a steady one all the while.
func (s *Server) drowsing(t *thing) float64 {
	k := &t.parts
	if s.now < k.sleepFrom || t.steady() && s.now < k.sleepUntil {
		return k.drowsy
	}
	return 1
}

// wake ends a creature's sleep, if it sleeps at a moment: a hit or a touch.
func (t *thing) wake(at float64) {
	k := &t.parts
	switch {
	case !t.asleep(at):
	case k.tuckOwn && at <= k.tuckAt+1e-9: // the vines that put its blanket on do not use a touch
		k.tuckOwn = false
	case k.tuck > 0: // its blanket has this one (#469: Tucked In)
		k.tuck--
	default:
		k.sleepUntil = at
	}
}

// touchGap is how near a keeper's body touches a sleeper, in blocks.
const touchGap = 0.1

// touched wakes a sleeper a keeper walks into. One who already stood
// against it as it fell asleep does not wake it: the creatures come right
// up to a keeper, so it would never sleep.
func (s *Server) touched(t *thing) {
	k := &t.parts
	if s.now >= k.sleepUntil {
		k.beside = nil
		return
	}
	var beside []*player
	for _, p := range t.run.players {
		if t.run.up(p) && p.in == t.in && flat(p.pos, t.pos) <= t.girth+physics.HalfWidth+touchGap {
			beside = append(beside, p)
			if !slices.Contains(k.beside, p) {
				t.wake(s.now) // it does nothing to one that is only drowsy
			}
		}
	}
	k.beside = beside
}

// muddled is the turn of a creature that is in the air, asleep, staggered or
// wandering, in place of its own. It says whether it was one. An attack
// that has hit, and a shot it threw before, still run their course.
func (s *Server) muddled(t *thing) bool {
	b, k := t.brain, &t.parts
	staggers := b.boss == nil && t.staggered(s.now) // the end boss's turn sees to its own (#639)
	if t.steady() && !staggers {
		return false
	}
	s.touched(t)
	air := k.airUntil > 0
	stands := staggers || s.now < k.stopUntil // #469
	sleeps, wanders := t.asleep(s.now), s.now < k.wanderUntil
	if !air && !stands && !sleeps && !wanders && !k.rides {
		return false
	}
	s.interrupt(t, s.now)
	if b.attack != nil {
		s.follow(t)
	}
	switch {
	case air:
		up := t.pos
		up[1] += s.lift(t)
		s.tellThing(t, proto.ThingMoved{ID: t.id, Pos: up, Yaw: t.yaw})
		if s.now >= k.airUntil {
			k.airFrom, k.airUntil, k.airHigh = 0, 0, 0 // told on the ground
		}
	case stands, sleeps, k.rides:
	case b.attack == nil:
		s.wander(t)
	}
	return true
}

// A wandering creature turns every wanderTurn seconds and goes at
// wanderPace of its speed.
const (
	wanderTurn = 0.6
	wanderPace = 0.6
)

// wander walks a creature about in squiggles. Nothing is random: the way
// comes from the creature's number and the time.
func (s *Server) wander(t *thing) {
	b := t.brain
	dt := s.now - b.at
	if !(dt > 0) {
		return
	}
	yaw := float64(t.id)*2.4 + 1.9*b.turn*math.Floor(s.now/wanderTurn)
	step := s.pace(t) * wanderPace * dt
	s.moveTo(t, s.room(t, [3]float64{t.pos[0] + math.Cos(yaw)*step, t.pos[1], t.pos[2] + math.Sin(yaw)*step}), yaw)
}
