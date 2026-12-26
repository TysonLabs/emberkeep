package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/duel"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Friendly duels (#635): one against one or two against two, in the sparring
// ring of the training grounds. See "Friendly duels" in docs/server.md.
//
// Keepers never hurt each other, but for one case: the two sides of a round
// they all accepted, inside the ring, while it is fought. Server.rivals is
// the one place that says so. For the round each keeper of it has a body
// among the things (thing.of), so that a weapon finds a rival where it finds
// a creature, and mayHurt asks rivals. What reaches a body goes to duelStruck
// (harm) and hinder (every push, stop and slow), and nowhere else: no
// perk, quest, challenge, diary or XP hears of it.

const (
	duelRing   = 12.5 // the round is inside this of the middle, on the sand
	duelApart  = 5.0  // how far from the middle each side starts
	duelBeside = 1.5  // how far from its middle line each of two starts
	duelCount  = 3.0  // 3, 2, 1
	duelAnswer = 15.0 // how long a challenge waits for its answers
	duelAgain  = 15.0 // how long the ring waits for a rematch
	// A keeper asks this long after their last challenge at the earliest,
	// and one who did not accept is left alone by them for longer.
	duelAskRest  = 10.0
	duelTurnDown = 60.0
)

// bout is the duel that has the sparring ring, from the challenge to the end
// of the wait for a rematch. There is one at most, and none during a sparring
// run.
type bout struct {
	run, phase  int
	size        int
	teams       [2][]*player // teams[0][0] asked
	equal       bool
	score       [2]int
	from, until float64
	yes         map[*player]bool // accepted, or wants a rematch
	out         map[*player]bool // beaten or out of the ring, in this round
	bodies      map[*player]*thing
	rested      map[*player]float64 // when a slow may take hold again
	// done says that the round is decided: from then on nobody is hurt. The
	// next Tick ends it, for it is mostly decided in a walk over the things.
	// won is the side that won, or -1.
	done bool
	won  int
}

// duelTally is a keeper's line of the board beside the ring.
type duelTally struct{ wins, streak int }

func (d *bout) all() []*player { return slices.Concat(d.teams[0], d.teams[1]) }

// side gives the side a player is on, or -1.
func (d *bout) side(p *player) int {
	for i, team := range d.teams {
		if slices.Contains(team, p) {
			return i
		}
	}
	return -1
}

func (d *bout) said() proto.Duel {
	e := proto.Duel{Run: d.run, Phase: d.phase, EqualGear: d.equal, Score: d.score, From: d.from, Until: d.until}
	for i, team := range d.teams {
		for j, p := range team {
			e.Teams[i][j] = p.number
		}
	}
	return e
}

func (s *Server) duelNumbers() *duel.Tuning {
	if s.duelTuning != nil {
		return s.duelTuning
	}
	return duel.Built()
}

// underWay says whether a round is counted down or fought: the ring is taken.
func (d *bout) underWay() bool {
	return d != nil && (d.phase == proto.DuelCounting || d.phase == proto.DuelFighting)
}

// dueling says whether a player is in a round that is counted down or fought.
func (s *Server) dueling(p *player) bool { return s.duel.underWay() && s.duel.side(p) >= 0 }

func onSand(pos [3]float64) bool {
	return math.Hypot(pos[0]-proto.SparX, pos[2]-proto.SparZ) <= duelRing && pos[1] > groundsFloor-1
}

// rivals says whether one player may hurt another at a moment: only on the
// two sides of a round, while it is fought, both of them still in it and
// inside the ring, and the other not in the untouchable middle of a dodge roll,
// so that a dodged hit starts no burn either. This is the only harm there is
// between players.
func (s *Server) rivals(p, o *player, at float64) bool {
	d := s.duel
	if d == nil || d.phase != proto.DuelFighting || d.done || at < d.from || at >= d.until {
		return false
	}
	a, b := d.side(p), d.side(o)
	return a >= 0 && b >= 0 && a != b && !d.out[p] && !d.out[o] && !o.untouchable(at) &&
		p.here && o.here && p.in == proto.Grounds && o.in == proto.Grounds && onSand(p.pos) && onSand(o.pos)
}

// mayHelp says whether a player's skill may do good to another: always, but
// that a round is only helped from its own side, and nobody out of it is.
func (s *Server) mayHelp(by, p *player) bool {
	if !s.duel.underWay() || by == nil {
		return true
	}
	return s.duel.side(by) == s.duel.side(p) && !s.duel.out[by] && !s.duel.out[p]
}

// duelBars says whether a player may not strike now: during a round nobody in
// the grounds does but those who fight it, and they not before it starts.
func (s *Server) duelBars(p *player) bool {
	d := s.duel
	return d.underWay() && p.in == proto.Grounds && (d.phase != proto.DuelFighting || d.done || d.side(p) < 0 || d.out[p])
}

// duelStruck is a player's skill hitting a rival: the harm goes through the
// rival's armour, raised shield and ward, and is made fit for a duel.
func (s *Server) duelStruck(p *player, t *thing, harm int, at float64, melee bool) {
	o, d := t.of, s.duel
	if harm <= 0 || !s.rivals(p, o, at) {
		return
	}
	s.echoStopAt(o, at)
	harm = s.armoured(o, max(1, int(math.Round(float64(harm)*s.duelNumbers().HarmShare))))
	if melee && o.inTime(d.bodies[p], at) {
		// A parry in a duel takes the harm of a block, and only slows the
		// rival a moment, with a rest: nobody is locked (#635).
		s.tellThing(d.bodies[p], proto.Parried{Who: o.number, Thing: d.bodies[p].id, At: at})
		s.hinder(d.bodies[p], hinderPush, at)
	}
	harm = s.guarded(o, d.bodies[p], harm, at)
	harm = s.warded(o, harm, at)
	if harm <= 0 {
		return
	}
	harm = min(harm, o.health)
	o.health -= harm
	s.tellIn(proto.Grounds, nil, proto.PlayerHurt{Who: o.number, Harm: harm, Health: o.health, At: at, Keeper: p.number})
	if o.health == 0 {
		s.duelOut(o)
	}
}

// hinder is everything else a skill does to a rival, a push, a stop, a toss,
// a sleep: a short slow. The server cannot move a keeper's body smoothly, and
// a rival who cannot act has no fun, so nothing holds them. After a slow
// comes a rest in which none takes hold, whoever's it is, so they cannot be
// put one after the other.
func (s *Server) hinder(t *thing, seconds, at float64) {
	o, d, n := t.of, s.duel, s.duelNumbers().Slow
	seconds = min(seconds, n.Most)
	if !d.underWay() || d.phase != proto.DuelFighting || d.done || d.out[o] || o.untouchable(at) || !onSand(o.pos) || !(seconds > 0) || at < d.from || at < d.rested[o] {
		return
	}
	d.rested[o] = at + seconds + n.Rest
	k := &o.parts
	k.slow, k.slowUntil = n.Share, at+seconds
	s.status(o, proto.StatusSlow, 0, k.slow, k.slowUntil)
}

// duelSlows are the slowing grounds on the rivals who stand in them.
func (s *Server) duelSlows() {
	for _, g := range s.spots {
		if g.skill.Spot.Slow <= 0 || s.now < g.from || s.now > g.until {
			continue
		}
		for _, t := range s.things {
			if t.of != nil && s.mayHurt(g.by, t, s.now) && s.inside(t.in, g.area(), t.pos, t.girth) {
				s.hinder(t, s.duelNumbers().Slow.Most, s.now)
			}
		}
	}
}

// duelOut takes a player out of the round. The last of a side decides it.
func (s *Server) duelOut(p *player) {
	d := s.duel
	d.out[p] = true
	for i, team := range d.teams {
		if !d.done && !slices.ContainsFunc(team, func(o *player) bool { return !d.out[o] }) {
			d.done, d.won = true, 1-i
		}
	}
}

// duelRequest does what a player asks about a duel, if it may be done. Every
// number in it may be anything.
func (s *Server) duelRequest(p *player, r proto.DuelAct) {
	d := s.duel
	switch r.Act {
	case proto.DuelAsk:
		s.duelAsk(p, r)
	case proto.DuelAccept:
		if d == nil || d.phase != proto.DuelAsked || d.side(p) < 0 || d.teams[0][0].number != r.Who || !s.fitToDuel(p) {
			return
		}
		d.yes[p] = true
		s.duelReady()
	case proto.DuelDecline:
		if d == nil || d.phase != proto.DuelAsked || d.side(p) < 0 || d.teams[0][0].number != r.Who {
			return
		}
		s.quitDuel(p)
	case proto.DuelLeave:
		s.quitDuel(p)
	case proto.DuelRematch:
		if d == nil || d.phase != proto.DuelOver || d.side(p) < 0 || !s.fitToDuel(p) {
			return
		}
		d.yes[p] = true
		s.duelReady()
	}
}

// fitToDuel says whether a player stands in the ring, with a weapon.
func (s *Server) fitToDuel(p *player) bool {
	return p.here && p.in == proto.Grounds && !p.down && onSand(p.pos) && p.ownHand().Built() && !s.inRun(p)
}

// duelAsk is a challenge. For two against two each side is made up with those
// who stand in the ring: the one nearest the asker is on theirs.
func (s *Server) duelAsk(p *player, r proto.DuelAct) {
	o := s.at(r.Who)
	if s.duel != nil || s.spar != nil || o == nil || o == p || r.Size != 1 && r.Size != 2 || !s.fitToDuel(p) || !s.fitToDuel(o) {
		return
	}
	teams := [2][]*player{{p}, {o}}
	if r.Size == 2 {
		var rest []*player
		for _, q := range s.players {
			if q != p && q != o && s.fitToDuel(q) {
				rest = append(rest, q)
			}
		}
		if len(rest) < 2 {
			return
		}
		slices.SortStableFunc(rest, func(a, b *player) int {
			if flat(a.pos, p.pos) < flat(b.pos, p.pos) {
				return -1
			}
			return 1
		})
		teams = [2][]*player{{p, rest[0]}, {o, rest[1]}}
	}
	if last, ok := s.duelAsked[p]; ok && s.now < last+duelAskRest {
		return
	}
	for _, q := range slices.Concat(teams[0], teams[1]) {
		if s.now < s.duelLeft[[2]*player{p, q}] {
			return // they said no a moment ago
		}
	}
	if s.duelAsked == nil {
		s.duelAsked, s.duelLeft = map[*player]float64{}, map[[2]*player]float64{}
	}
	s.duelAsked[p] = s.now
	s.runs++
	s.duel = &bout{run: s.runs, phase: proto.DuelAsked, size: r.Size, teams: teams, equal: r.EqualGear,
		from: s.now, until: s.now + duelAnswer, yes: map[*player]bool{p: true}}
	s.tellDuel()
}

// tellDuel tells of the duel: a challenge only those it is for, and
// everything after it everyone in the grounds.
func (s *Server) tellDuel() {
	if s.duel.phase != proto.DuelAsked {
		s.tellIn(proto.Grounds, nil, s.duel.said())
		return
	}
	for _, p := range s.duel.all() {
		p.out = append(p.out, s.duel.said())
	}
}

// duelReady starts the countdown once everyone said yes.
func (s *Server) duelReady() {
	d := s.duel
	for _, p := range d.all() {
		if !d.yes[p] {
			return
		}
	}
	for _, p := range d.all() {
		if !s.fitToDuel(p) {
			s.quitDuel(p) // they walked off after they said yes
			return
		}
	}
	d.phase, d.from, d.until = proto.DuelCounting, s.now, s.now+duelCount
	d.yes, d.out, d.done, d.won = map[*player]bool{}, map[*player]bool{}, false, -1
	d.rested, d.bodies = map[*player]float64{}, map[*player]*thing{}
	s.clearRing()
	s.tellCarving(s.carving.HealAll(s.now))
	if !s.dummy.hidden {
		s.dummy.hidden = true
		s.tellIn(proto.Grounds, nil, proto.Vanished{ID: s.dummy.id, At: s.now})
	}
	s.tellDuel() // before the places, so that a game knows what they are for
	for i, team := range d.teams {
		z := duelApart * float64(1-2*i) // the asker's side is the far one
		for j, p := range team {
			p.equal = d.equal
			s.refresh(p)
			x := 0.0
			if len(team) == 2 {
				x = duelBeside * float64(1-2*j)
			}
			s.putAt(p, [3]float64{proto.SparX + x, groundsFloor, proto.SparZ + z}, math.Atan2(-z, 0))
		}
	}
}

// clearRing takes away every blow, shot, spot, trap and state in the grounds,
// a watcher's too: nothing from before a round, or from it, reaches past its
// start or its end.
func (s *Server) clearRing() {
	for _, p := range s.players {
		if p.here && p.in == proto.Grounds {
			s.dropBlows(p)
			s.dropOwn(p)
			s.unward(p)
		}
	}
}

// refresh makes a player whole, with nothing left on them.
func (s *Server) refresh(p *player) {
	p.resetVitals()
	if p.here {
		s.tellIn(p.in, nil, p.vitals())
	}
}

// duelTick moves the duel on to now.
func (s *Server) duelTick() {
	d := s.duel
	if d == nil {
		return
	}
	for _, p := range d.all() {
		if !p.here || p.in != proto.Grounds {
			s.quitDuel(p)
			return
		}
	}
	switch d.phase {
	case proto.DuelAsked:
		if s.now >= d.until {
			s.turnedDown(d)
			s.freeRing()
		}
	case proto.DuelCounting:
		if s.now < d.until {
			return
		}
		s.clearRing()
		d.phase, d.from, d.until = proto.DuelFighting, s.now, s.now+s.duelNumbers().Round
		for _, p := range d.all() {
			s.refresh(p)
			s.lastID++
			// It is of the dummy's kind, which has no mind and no legs, so
			// that no skill looks for either.
			t := &thing{in: proto.Grounds, id: s.lastID, kind: proto.Dummy, pos: p.pos, health: 1, most: 1, girth: physics.HalfWidth, of: p}
			d.bodies[p] = t
			s.things = append(s.things, t)
		}
		s.tellDuel()
	case proto.DuelFighting:
		s.duelFight(d)
	case proto.DuelOver:
		if s.now >= d.until {
			s.freeRing()
		}
	}
}

// checkRing records a step off the sand even if the keeper comes back
// before the next Tick. duelFight removes the body and ends the round.
func (s *Server) checkRing(p *player) {
	d := s.duel
	if d == nil || d.phase != proto.DuelFighting || d.done || d.out[p] || d.side(p) < 0 || onSand(p.pos) {
		return
	}
	harm := p.health
	p.health = 0
	s.tellIn(proto.Grounds, nil, proto.PlayerHurt{Who: p.number, Harm: harm, At: s.now})
	s.duelOut(p)
}

// duelFight is a Tick of a round that is fought.
func (s *Server) duelFight(d *bout) {
	for _, p := range d.all() {
		s.checkRing(p)
		if d.out[p] && d.bodies[p] != nil {
			s.dropBlows(p)
			s.dropOwn(p)
			s.unward(p)
			s.removeThing(d.bodies[p])
			delete(d.bodies, p)
		}
		if t := d.bodies[p]; t != nil {
			t.pos, t.yaw = p.pos, p.yaw
		}
	}
	if !d.done && s.now >= d.until {
		d.done, d.won = true, -1
		if a, b := d.left(0), d.left(1); a > b {
			d.won = 0
		} else if b > a {
			d.won = 1
		}
	}
	if d.done {
		s.endRound(true)
		return
	}
	s.duelSlows()
}

// left gives the share of its health a side has left, for a round that ran
// out of time.
func (d *bout) left(side int) float64 {
	has, most := 0, 0
	for _, p := range d.teams[side] {
		has, most = has+p.health, most+p.most()
	}
	return float64(has) / float64(most)
}

// endRound ends a round that is decided: everyone is whole, with their own
// gear, and the winner's line on the board grows. With again the ring waits
// for a rematch, else it is free.
func (s *Server) endRound(again bool) {
	d := s.duel
	d.phase, d.from, d.until, d.done = proto.DuelOver, s.now, s.now+duelAgain, true
	for _, t := range d.bodies {
		s.removeThing(t)
	}
	d.bodies = nil
	s.clearRing()
	for _, p := range d.all() {
		p.equal = false
		s.refresh(p)
	}
	if d.won >= 0 {
		d.score[d.won]++
		if s.duelBoard == nil {
			s.duelBoard = map[int]duelTally{}
		}
		for i, team := range d.teams {
			for _, p := range team {
				line := s.duelBoard[p.number]
				if i == d.won {
					line.wins++
					line.streak++
				} else {
					line.streak = 0
				}
				s.duelBoard[p.number] = line
			}
		}
		s.tellIn(proto.Grounds, nil, s.duelScores())
	}
	if !again {
		s.freeRing()
		return
	}
	s.tellDuel()
}

// quitDuel takes a player out of the duel: they left it, the ring, the
// grounds or the game. A round they were in is won by the other side, once
// it has begun; a challenge is off. Either way the ring is free.
func (s *Server) quitDuel(p *player) {
	d := s.duel
	if d == nil || d.side(p) < 0 {
		return
	}
	switch d.phase {
	case proto.DuelAsked:
		if asker := d.teams[0][0]; p != asker {
			s.duelLeft[[2]*player{asker, p}] = s.now + duelTurnDown
		}
		s.freeRing()
	case proto.DuelOver:
		s.freeRing()
	default:
		if d.phase == proto.DuelFighting && !d.done {
			d.won = 1 - d.side(p)
		}
		s.endRound(false)
	}
}

// turnedDown leaves those alone who did not answer a challenge in time.
func (s *Server) turnedDown(d *bout) {
	for _, p := range d.all() {
		if !d.yes[p] {
			s.duelLeft[[2]*player{d.teams[0][0], p}] = s.now + duelTurnDown
		}
	}
}

// freeRing forgets the duel. Its last word is a DuelOver with no Until.
func (s *Server) freeRing() {
	d := s.duel
	asked := d.phase == proto.DuelAsked
	e := d.said()
	e.Phase, e.Until = proto.DuelOver, 0
	s.duel = nil
	if asked {
		for _, p := range d.all() {
			if p.here {
				p.out = append(p.out, e)
			}
		}
		return
	}
	s.tellIn(proto.Grounds, nil, e)
	if d := s.dummy; d.hidden && s.spar == nil {
		d.hidden, d.health = false, d.most
		s.tellIn(proto.Grounds, nil, d.said())
	}
}

// duelScores gives the board, the most wins first. It is not saved.
func (s *Server) duelScores() (e proto.DuelScores) {
	for who, line := range s.duelBoard {
		e.Scores = append(e.Scores, proto.DuelScore{Who: who, Wins: line.wins, Streak: line.streak})
	}
	slices.SortFunc(e.Scores, func(a, b proto.DuelScore) int {
		if a.Wins != b.Wins {
			return b.Wins - a.Wins
		}
		if a.Streak != b.Streak {
			return b.Streak - a.Streak
		}
		return a.Who - b.Who
	})
	e.Scores = e.Scores[:min(len(e.Scores), proto.MaxDuelScores)]
	return e
}

// joinDuel tells a player who came into the grounds of the duel there and of
// the board.
func (s *Server) joinDuel(p *player) {
	if len(s.duelBoard) > 0 {
		p.out = append(p.out, s.duelScores())
	}
	d := s.duel
	if d == nil || d.phase == proto.DuelAsked {
		return
	}
	for _, o := range d.all() {
		p.out = append(p.out, o.vitals())
	}
	p.out = append(p.out, d.said())
}

// hinderPush is how long a push, a pull or a toss slows a rival, in seconds.
const hinderPush = 0.6

// hinderSleep is how long a spot's sleep slows a rival, 0 with none.
func hinderSleep(sp *combat.Spot) float64 {
	if sp.Sleep == nil {
		return 0
	}
	return sp.Sleep.Seconds
}

// fair says whether a thing is a creature or a rival, and not the dummy.
func (t *thing) fair() bool { return t.brain != nil || t.of != nil }
