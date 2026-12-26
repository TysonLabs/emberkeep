package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the Herb Satchel's skills do on the server (#468; the data is
// combat's weapon_herb_satchel.go): a sip that mends as its keeper walks, vines that
// hold, a smell that clings, and cups for the road.

// satchelParts is what they keep. None of it is saved.
type satchelParts struct {
	inCloud map[*thing]*spot // the creatures in a cloud that clings, and which
	smells  []*smell
	cups    []*cup
	carried map[*player]int // the health in the cup a keeper took along
}

// smell is what a creature took out of a cloud.
type smell struct {
	on     *thing
	of     *spot
	left   int // harms to come
	next   float64
	handed bool // it was passed on, or came from another creature
	shown  int  // its Spot
	told   float64
}

// cup is one that stands on the ground.
type cup struct {
	in   int
	by   *player
	heal int
	said proto.Laid // as the games were told
}

// cupReach is how near a keeper's middle comes to a cup to take it, in
// blocks.
const cupReach = 1.0

// sip starts a blow's Sip: its mends and its hiccups, each in its turn. Two
// Straws gives each mend to the most hurt friend near as well.
func (s *Server) sip(p *player, b blow) {
	k, in := b.skill.Sip, p.in
	later := func(at float64, do func()) {
		s.parts.dues = append(s.parts.dues, due{by: p, at: at, do: func() {
			if p.here && p.in == in && !p.down {
				do()
			}
		}})
	}
	for i := 1; i <= k.Ticks(); i++ {
		later(b.lands+k.Every*float64(i), func() {
			if o := s.mostHurt(p, k.Share); o != nil {
				s.mend(o, p, k.Heal)
			}
			s.mend(p, p, k.Heal)
		})
	}
	h := k.Hiccups
	if h == nil {
		return
	}
	for i := 1; i <= h.Count; i++ {
		at := b.lands + h.Every*float64(i)
		later(at, func() {
			area := combat.Area{Form: combat.Circle, At: p.pos, Radius: h.Radius}
			s.showArea(in, p, b.family, b.n, twistLook(b.skill), area, at, at+burstShown)
			for _, t := range s.things {
				if s.mayHurt(p, t, at) && s.inside(t.in, area, t.pos, t.girth) {
					s.shove(t, p.pos, h.Knock)
				}
			}
		})
	}
}

// mostHurt gives the friend within so many blocks of a keeper who lacks the
// largest share of their health, or nil when nobody there lacks any.
func (s *Server) mostHurt(p *player, within float64) (most *player) {
	if !(within > 0) {
		return nil // Quick Sip shares only with the Two Straws reach.
	}
	best := 1.0
	for _, o := range s.players {
		if o == p || !o.here || o.in != p.in || o.down || !s.mayHelp(p, o) || flat(o.pos, p.pos) > within {
			continue
		}
		if share := float64(o.health) / float64(o.vitals().Most); share < best {
			most, best = o, share
		}
	}
	return most
}

// inSpot does something to each creature that stands on some ground of a
// spot's player's as it lands.
func (s *Server) inSpot(g *spot, area combat.Area, at float64, do func(*thing)) {
	for _, t := range s.things {
		if s.mayHurt(g.by, t, at) && s.inside(t.in, area, t.pos, t.girth) {
			do(t)
		}
	}
}

// gather drags the creatures near a landing spot to its middle.
func (s *Server) gather(g *spot, at float64) {
	from := g.skill.Spot.Gather
	if from <= 0 {
		return
	}
	s.inSpot(g, combat.Area{Form: combat.Circle, At: g.at, Radius: from}, at, func(t *thing) {
		d, near := flat(t.pos, g.at), t.girth+0.4
		if t.steady() || d <= near {
			return
		}
		if _, _, blocked := solidBetween(s.blocksOf(t.in), chest(t.pos), chest(g.at)); blocked {
			return
		}
		s.shift(t, [3]float64{g.at[0] + (t.pos[0]-g.at[0])/d*near, t.pos[1], g.at[2] + (t.pos[2]-g.at[2])/d*near})
	})
}

// vines holds the creatures in a landing spot with a pin_s.
func (s *Server) vines(g *spot, at float64) {
	if hold := g.skill.Spot.Pin; hold > 0 {
		s.inSpot(g, g.area(), at, func(t *thing) { s.pin(t, at+hold) })
	}
}

// helps says whether a spot may help a fallen keeper up: once each. A
// Rekindle has one tick, and The Whole Garden ten.
func (g *spot) helps(p *player) bool {
	if g.helped[p] {
		return false
	}
	if g.helped == nil {
		g.helped = map[*player]bool{}
	}
	g.helped[p] = true
	return true
}

// layCups fills the cups of a teapot that lands: they stand round it.
func (s *Server) layCups(g *spot, at float64) {
	c := g.skill.Spot.Cups
	if c == nil {
		return
	}
	for i := range c.Count {
		sin, cos := math.Sincos(g.way + 2*math.Pi*(float64(i)+0.5)/float64(c.Count))
		s.lastID++
		u := &cup{in: g.in, by: g.by, heal: c.Heal, said: proto.Laid{ID: s.lastID, Who: g.by.number, What: proto.LaidPickup, Type: g.family, Skill: g.n,
			Twist: twistLook(g.skill), Pos: [3]float64{g.at[0] + 1.2*cos, g.at[1], g.at[2] + 1.2*sin}, Size: [3]float64{0.5, 0.5, 0.5}, Count: 1, From: at, Until: at + c.Seconds}}
		s.parts.cups = append(s.parts.cups, u)
		s.tellIn(u.in, nil, u.said)
	}
}

// standingCups gives what a keeper who arrives in a world is told of the
// cups there.
func (s *Server) standingCups(in int) (out []proto.Event) {
	for _, u := range s.parts.cups {
		if u.in == in && s.now < u.said.Until {
			out = append(out, u.said)
		}
	}
	return out
}

// tickSatchel moves all this on to now.
func (s *Server) tickSatchel() {
	s.tickCups()
	s.tickSmells()
}

// tickCups lets each keeper who comes to a cup and has none take it along,
// and drink it once they are at half their health or less.
func (s *Server) tickCups() {
	ps := &s.parts
	ps.cups = keepIf(ps.cups, func(u *cup) bool {
		if s.now >= u.said.Until {
			return false
		}
		for _, p := range s.players {
			if p.here && p.in == u.in && !p.down && s.mayHelp(u.by, p) && ps.carried[p] == 0 && flat(p.pos, u.said.Pos) <= cupReach && math.Abs(p.pos[1]-u.said.Pos[1]) < physics.Height {
				if ps.carried == nil {
					ps.carried = map[*player]int{}
				}
				ps.carried[p] = u.heal
				s.tellIn(u.in, nil, proto.LaidGone{ID: u.said.ID, By: p.number, At: s.now})
				return false
			}
		}
		return true
	})
	for _, p := range s.players {
		if heal := ps.carried[p]; heal > 0 && p.here && !p.down && 2*p.health <= p.vitals().Most {
			delete(ps.carried, p)
			s.mend(p, p, heal)
		}
	}
}

// tickSmells finds who leaves a cloud that clings, and lets what they took
// along do its harm.
func (s *Server) tickSmells() {
	ps := &s.parts
	in := map[*thing]*spot{}
	for _, g := range s.spots {
		if g.skill.Spot.Clings != nil {
			s.inSpot(g, g.area(), s.now, func(t *thing) { in[t] = g })
		}
	}
	for _, t := range s.things {
		if g := ps.inCloud[t]; g != nil && in[t] == nil && s.mayHurt(g.by, t, s.now) {
			s.cling(t, g, false)
		}
	}
	ps.inCloud = in
	var beaten []*thing
	for _, m := range ps.smells { // cling adds to them, for the next Tick
		c, by := m.of.skill.Spot.Clings, m.of.by
		if in[m.on] != nil || !s.has(m.on) || !s.mayHurt(by, m.on, s.now) {
			m.left = 0 // back in the cloud, or gone
			continue
		}
		if s.now-m.told >= spotToldEvery-1e-9 {
			m.told = s.now
			s.tellMoved(m.shown, m.on.pos, 0, s.now)
		}
		if !m.handed {
			for _, t := range s.things {
				if t != m.on && t.brain != nil && in[t] == nil && !s.smells(t) && s.mayHurt(by, t, s.now) && flat(t.pos, m.on.pos) <= c.Reach+t.girth+m.on.girth {
					m.handed = true
					s.cling(t, m.of, true)
					break
				}
			}
		}
		for m.left > 0 && m.next <= s.now+1e-9 {
			m.left--
			if s.hurtBy(by, m.on, m.of.skill.Harm, m.next, proto.CauseSpot) {
				beaten = append(beaten, m.on)
				m.left = 0
			}
			m.next += m.of.skill.Spot.Every
		}
	}
	ps.smells = keepIf(ps.smells, func(m *smell) bool {
		if m.left == 0 {
			s.endShown(m.shown, s.now)
		}
		return m.left > 0
	})
	for _, t := range beaten {
		s.defeat(t, s.now)
	}
}

// smells says whether a creature carries a smell already.
func (s *Server) smells(t *thing) bool {
	for _, m := range s.parts.smells {
		if m.on == t {
			return true
		}
	}
	return false
}

// cling starts a smell on a creature; second says another handed it on. It
// is shown as a small circle that goes with it.
func (s *Server) cling(t *thing, g *spot, second bool) {
	if s.smells(t) {
		return
	}
	sp := g.skill.Spot
	n := int(math.Floor(sp.Clings.Seconds/sp.Every + 1e-9))
	m := &smell{on: t, of: g, left: n, next: s.now + sp.Every, handed: second, told: s.now}
	area := combat.Area{Form: combat.Circle, At: t.pos, Radius: t.girth + 0.6}
	m.shown = s.showArea(t.in, g.by, g.family, g.n, twistLook(g.skill), area, s.now, s.now+sp.Clings.Seconds)
	s.parts.smells = append(s.parts.smells, m)
}

// dropSatchel takes away what a player who left had here.
func (s *Server) dropSatchel(p *player) {
	ps := &s.parts
	delete(ps.carried, p)
	ps.cups = keepIf(ps.cups, func(u *cup) bool {
		if u.by == p {
			s.tellIn(u.in, nil, proto.LaidGone{ID: u.said.ID, At: s.now})
		}
		return u.by != p
	})
	ps.smells = keepIf(ps.smells, func(m *smell) bool { return m.of.by != p })
	for t, g := range ps.inCloud {
		if g.by == p {
			delete(ps.inCloud, t)
		}
	}
}
