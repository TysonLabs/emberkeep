package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the games are told of the shared skill parts (#480, protocol 29's
// messages in proto's fight.go), and what a keeper who arrives is told of
// what already stands. Nothing here decides anything.

// shown is a Spot the games of a world were told of, kept until it is over
// so that a keeper who arrives sees it too.
type shown struct {
	in    int
	by    *player // whose it is, so that it goes when they leave; nil for one that stays
	spot  proto.Spot
	moved *proto.SpotMoved // where it was last said to be, or nil
}

// tellSpot tells a world of a Spot and gives its ID. by is the player it
// goes with when they leave, or nil.
func (s *Server) tellSpot(in int, by *player, e proto.Spot) int {
	s.lastID++
	e.ID = s.lastID
	if s.mixes.now != "" {
		e.Mix = s.mixes.now // #484
	}
	s.parts.shown = append(s.parts.shown, &shown{in: in, by: by, spot: e})
	s.tellIn(in, nil, e)
	return e.ID
}

// tellMoved tells a world where a Spot is at a moment.
func (s *Server) tellMoved(id int, pos [3]float64, yaw, at float64) {
	for _, w := range s.parts.shown {
		if w.spot.ID == id {
			e := proto.SpotMoved{ID: id, Pos: pos, Yaw: yaw, Time: at}
			w.moved = &e
			s.tellIn(w.in, nil, e)
		}
	}
}

// endShown ends a Spot at a moment, before its Until.
func (s *Server) endShown(id int, at float64) {
	for _, w := range s.parts.shown {
		if w.spot.ID == id && at < w.spot.Until {
			w.spot.Until = at
			s.tellIn(w.in, nil, proto.SpotEnded{ID: id, Why: proto.SpotOver, At: at})
		}
	}
}

// areaSpot gives the Spot that shows some ground of a player's skill that
// does nothing more by itself: a Patch. look is its skill's twistLook.
func areaSpot(p *player, f progress.Type, n, look int, a combat.Area, from, until float64) proto.Spot {
	e := proto.Spot{Who: p.number, Family: f, Skill: n, At: a.At, Radius: a.Radius, From: from, Until: until, Patch: true, Form: a.Form, Twist: look}
	switch a.Form {
	case combat.Strip:
		e.Length, e.Width, e.Yaw, e.Radius = a.Length, a.Width, a.Facing, 0
	case combat.Ring:
		e.Inner = a.Inner
	case combat.Sector:
		e.Arc, e.Yaw = a.Arc, a.Facing
	case combat.Triangle:
		e.Points = [2][3]float64{{a.B[0], a.At[1], a.B[1]}, {a.C[0], a.At[1], a.C[1]}}
	}
	return e
}

// showArea tells a world of some ground of a player's skill for a while,
// and gives its Spot's ID.
func (s *Server) showArea(in int, p *player, f progress.Type, n, look int, a combat.Area, from, until float64) int {
	return s.tellSpot(in, p, areaSpot(p, f, n, look, a, from, until))
}

// spotToldEvery is how often a game is told where a spot that drifts is,
// in seconds; it draws the way between.
const spotToldEvery = 0.1

// tellDrift tells of a spot that drifts after an enemy, when it has moved
// since it was last told and that is long enough ago.
func (s *Server) tellDrift(g *spot, at float64) {
	if g.at != g.told && at-g.toldAt >= spotToldEvery-1e-9 {
		g.told, g.toldAt = g.at, at
		s.tellMoved(g.id, g.at, g.yaw, at)
	}
}

// restSpot leaves a spot that moved where it is now, for good.
func (s *Server) restSpot(g *spot, at float64) {
	g.rests = true
	s.tellMoved(g.id, g.at, g.yaw, at)
}

// status tells a player's world of a state of theirs.
func (s *Server) status(p *player, what, by int, amount, until float64) {
	s.tellIn(p.in, nil, proto.Status{Who: p.number, What: what, By: by, Amount: amount, Until: until, At: s.now})
}

// thingStatus tells of a state of a creature.
func (s *Server) thingStatus(t *thing, what, by int, amount, until float64) {
	s.tellThing(t, proto.Status{Thing: t.id, What: what, By: by, Amount: amount, Until: until, At: s.now})
}

// partStates gives the states the shared parts gave a player that still
// hold.
func (s *Server) partStates(p *player) (out []proto.Event) {
	k := &p.parts
	if s.now < k.hasteUntil {
		out = append(out, proto.Status{Who: p.number, What: proto.StatusHaste, Amount: k.haste, Until: k.hasteUntil, At: s.now})
	}
	if s.now < k.slowUntil {
		out = append(out, proto.Status{Who: p.number, What: proto.StatusSlow, Amount: k.slow, Until: k.slowUntil, At: s.now})
	}
	if s.now < p.block.counter {
		out = append(out, proto.Status{Who: p.number, What: proto.StatusCounter, Until: p.block.counter, At: s.now}) // #635
	}
	if s.now < k.hiddenUntil {
		out = append(out, proto.Status{Who: p.number, What: proto.StatusHidden, Until: k.hiddenUntil, At: s.now})
	}
	if k.caught > 0 {
		out = append(out, proto.Status{Who: p.number, What: proto.StatusKeeps, Amount: float64(k.caught), At: s.now})
	}
	if s.now < p.flask.until {
		out = append(out, proto.Status{Who: p.number, What: proto.StatusDrinks, Until: p.flask.until, At: s.now}) // #670
	}
	return out
}

// thingStates gives the states of a creature that still hold, for a
// keeper who sees it only now.
func (s *Server) thingStates(t *thing) (out []proto.Event) {
	if !t.staggered(s.now) && s.now < t.parts.stopUntil {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusHeld, Until: t.parts.stopUntil, At: s.now}) // #469
	}
	out = append(out, s.staggerSaid(t, s.now, true)...) // #639
	if s.now < t.pinUntil {
		out = append(out, proto.Pinned{Thing: t.id, Until: t.pinUntil}) // still held (#371 S5)
	}
	if b := t.brain; b != nil && s.now < b.alert && manners[t.kind].antics == nil {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusAlert, Until: b.alert, At: s.now}) // #670; its bark is over
	}
	if t.evading() {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusEvading, Until: t.brain.wits.deadline + t.brain.wits.tune.Heal, At: s.now})
	}
	if t.grudge() {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusGrudge, Amount: 1, At: s.now})
	}
	if b := t.brain; b != nil && s.now < b.course.roar {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusRoar, Until: b.course.roar, At: s.now})
	}
	if b := t.brain; b != nil && (manners[t.kind].antics != nil || movesOf[t.kind] != nil) {
		if b.attack != nil && s.now < b.recoverAt(t) {
			out = append(out, t.windUpEvent(b.area))
			for _, area := range b.more {
				out = append(out, t.windUpEvent(area))
			}
			if b.landed && b.last() && s.now < b.openAt(t) {
				out = append(out, proto.Opened{ID: t.id, At: max(b.hitAt(), b.course.openedFrom), Until: b.openAt(t)})
			}
		}
		if m := b.mood; m != nil && m.what != 0 && s.now < m.until {
			out = append(out, proto.Status{Thing: t.id, What: m.what, Until: m.until, At: s.now})
			if m.open() {
				out = append(out, proto.Opened{ID: t.id, At: m.from, Until: m.until})
			}
		}
	}
	k := &t.parts
	add := func(what int, amount, until float64) {
		out = append(out, proto.Status{Thing: t.id, What: what, By: k.sleepBy, Amount: amount, Until: until, At: s.now})
	}
	switch drowsy := s.drowsyUntil(t); {
	case s.now < drowsy:
		add(proto.StatusDrowsy, k.drowsy, drowsy)
	case t.asleep(s.now):
		add(proto.StatusAsleep, 0, k.sleepUntil)
	}
	if s.now < k.wanderUntil {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusWander, Until: k.wanderUntil, At: s.now})
	}
	return out
}

// drowsyUntil gives when a creature stops being drowsy: as it falls
// asleep, or for a steady one, which never does, at the sleep's end.
func (s *Server) drowsyUntil(t *thing) float64 {
	if t.steady() {
		return t.parts.sleepUntil
	}
	return t.parts.sleepFrom
}

// tellSleep tells of each creature that fell asleep since the last Tick,
// and of each that something woke.
func (s *Server) tellSleep() {
	for _, t := range s.things {
		k := &t.parts
		switch asleep := t.asleep(s.now); {
		case asleep && !k.sleepTold:
			s.thingStatus(t, proto.StatusAsleep, k.sleepBy, 0, k.sleepUntil)
		case !asleep && k.sleepTold:
			s.thingStatus(t, proto.StatusAsleep, 0, 0, 0)
		default:
			continue
		}
		k.sleepTold = !k.sleepTold
	}
}

// tellStanding tells a player who has come into a world of what the shared
// parts, the placed skills and the shots have there now, and of their own
// states. All of that may have begun long ago, and a game learns the
// server's time from what it hears: so it is told, with the time, how fast
// they run, even when that is no faster.
func (s *Server) tellStanding(p *player) {
	s.tellStraws(p) // #484
	was := len(p.out)
	for _, w := range s.parts.shown {
		if w.in != p.in || w.spot.Until <= s.now {
			continue
		}
		p.out = append(p.out, w.spot)
		if w.moved != nil {
			p.out = append(p.out, *w.moved)
		}
	}
	for _, o := range s.parts.solids {
		if o.in == p.in && s.now < o.until {
			p.out = append(p.out, o.said)
		}
	}
	p.out = append(p.out, s.standingCups(p.in)...)
	for _, o := range s.parts.ember.embers {
		if o.in == p.in && s.now < o.said.Until {
			p.out = append(p.out, o.said) // #482
		}
	}
	for _, t := range s.parts.traps {
		if t.in == p.in && s.now < t.said.Until {
			p.out = append(p.out, t.said)
		}
	}
	for _, o := range s.parts.pickups {
		if o.in == p.in && s.now < o.said.Until {
			p.out = append(p.out, o.said)
		}
	}
	for _, f := range s.shots {
		if f.in == p.in {
			p.out = append(p.out, f.saidAll()...)
		}
	}
	for _, m := range s.parts.marks {
		if m.in == p.in {
			p.out = append(p.out, m.shot.said, m.stuck())
		}
	}
	p.out = append(p.out, s.partStates(p)...)
	if len(p.out) > was && s.now >= p.parts.hasteUntil {
		p.out = append(p.out, proto.Status{Who: p.number, What: proto.StatusHaste, At: s.now})
	}
}

// saidAll gives what the games were told of a shot that flies: that it
// was thrown, and how it last turned.
func (f *shot) saidAll() []proto.Event {
	if f.turn == nil {
		return []proto.Event{f.said}
	}
	return []proto.Event{f.said, *f.turn}
}

// stuck gives the turn that says where a mark is now.
func (m *mark) stuck() proto.ShotTurned {
	e := proto.ShotTurned{ID: m.shot.id, How: proto.ShotSticks, Pos: m.at, At: m.from}
	if m.on != nil {
		e.Thing = m.on.id
	}
	return e
}

// unmark tells that a mark is gone where it is.
func (s *Server) unmark(m *mark) { s.tellIn(m.in, nil, proto.ShotEnded{ID: m.shot.id, Pos: m.at}) }

// raised tells a world of a raised thing: the middle of its ground, and
// its size.
func (s *Server) raised(o *solid, f progress.Type, n, look int) {
	s.lastID++
	e := proto.Laid{ID: s.lastID, Who: o.by.number, What: proto.LaidPillar, Type: f, Skill: n, Twist: look, Pos: o.area.At,
		Size: [3]float64{2 * o.area.Radius, o.height, 2 * o.area.Radius}, From: o.from, Until: o.until}
	if a := o.area; a.Form == combat.Strip {
		sin, cos := math.Sincos(a.Facing)
		e.What, e.Yaw, e.Size = proto.LaidWall, a.Facing, [3]float64{a.Width, o.height, a.Length}
		e.Pos[0] += cos * a.Length / 2
		e.Pos[2] += sin * a.Length / 2
	}
	o.said = e
	s.tellIn(o.in, nil, e)
}

// fallen takes from a player who went down what the shared parts gave
// them: their haste and hiding, a creature's chill, the shots they keep, their parries and the
// stars of a shape not closed.
func (s *Server) fallen(p *player) {
	s.fallMixes(p) // a mix's travelling or ticking result ends with its keeper (#469)
	k := p.parts
	if s.now < k.hasteUntil {
		s.status(p, proto.StatusHaste, 0, 0, 0)
	}
	if s.now < k.slowUntil {
		s.status(p, proto.StatusSlow, 0, 0, 0)
	}
	if s.now < k.hiddenUntil {
		s.status(p, proto.StatusHidden, 0, 0, 0)
	}
	if k.caught > 0 {
		s.status(p, proto.StatusKeeps, 0, 0, 0)
	}
	for _, id := range k.starIDs {
		s.endShown(id, s.now)
	}
	s.parts.parries = keepIf(s.parts.parries, func(y *parry) bool {
		if y.by == p {
			s.endShown(y.id, s.now)
		}
		return y.by != p
	})
	p.parts = keeperParts{}
	s.ownDrop(p) // #469
}
