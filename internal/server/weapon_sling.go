package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the server does for the Sling's own parts (internal/combat's
// weapon_sling.go).
var (
	_ = doesOwn("sling_lob", ownHooks{Hit: (*Server).slingLob})
	_ = doesOwn("sling_puppies", ownHooks{Hit: (*Server).slingPuppies})
	_ = doesOwn("sling_ants", ownHooks{Hit: (*Server).slingAntsCome, Touch: (*Server).slingAntsFind, Tick: (*Server).slingAntsWalk, Drop: (*Server).slingAntsGo})
	_ = doesOwn("sling_cloud", ownHooks{Hit: (*Server).slingCloud})
)

// slingLob throws a pot: its circle shows while it is up, and its spot lands
// when it comes down, whatever its keeper does by then. The Spot told for the
// flight has where it was thrown from in Points, so that a game can draw it.
func (s *Server) slingLob(p *player, b blow) bool {
	lob, ok := combat.Own[combat.SlingLob](b.skill)
	if !ok || b.skill.Spot == nil {
		return false
	}
	in, look := p.in, twistLook(b.skill)
	area := combat.Area{Form: combat.Circle, At: b.point, Radius: b.skill.Spot.Radius}
	up := areaSpot(p, b.family, b.n, look, area, b.lands, b.lands+lob.Air)
	up.Points[0] = p.pos
	s.tellSpot(in, p, up)
	b.lands += lob.Air
	s.parts.dues = append(s.parts.dues, due{by: p, at: b.lands, do: func() {
		if p.in != in {
			return
		}
		s.questStrike(p, b) // a quest's things and creatures it lands on (#470)
		s.place(p, b)
		if lob.Leaves > 0 {
			s.showArea(in, p, b.family, b.n, look, area, b.lands, b.lands+lob.Leaves)
		}
	}})
	return true
}

// puppySpeed is how fast a little ball hops, in blocks a second: slowly, so
// that it is seen, as the little balls of a Fireball.
const puppySpeed = splitSpeed

// slingPuppies drops a little ball at each skip of a Bouncy Ball. The skips are
// the shared part's, and go on by themselves.
func (s *Server) slingPuppies(p *player, b blow) bool {
	pup, ok := combat.Own[combat.SlingPuppies](b.skill)
	k := b.skill.Skips
	if !ok || k == nil {
		return false
	}
	in, at := p.in, p.pos
	sin, cos := math.Sincos(b.yaw)
	chased := map[*thing]bool{}
	small := *b.skill
	small.Harm, small.Knock, small.Shapes, small.Skips = pup.Harm, 0, combat.Shapes{}, nil
	small.Shot = &combat.Shot{Speed: puppySpeed, Range: pup.Reach + 1, Width: 1}
	for i := range k.Count {
		next := [3]float64{at[0] + cos*k.Apart, at[1], at[2] + sin*k.Apart}
		if _, _, blocked := solidBetween(s.blocksOf(in), chest(at), chest(next)); blocked {
			break // the ball goes no farther
		}
		at = next
		when := b.lands + float64(i)*k.Every
		s.parts.dues = append(s.parts.dues, due{by: p, at: when, do: func() {
			if p.in == in && !p.down {
				s.slingPuppy(p, b, &small, pup.Reach, next, when, chased)
			}
		}})
	}
	return false
}

// slingPuppy lets one little ball go after an enemy no other one chases. With
// none it hops a little way on.
func (s *Server) slingPuppy(p *player, b blow, k *combat.Skill, far float64, at [3]float64, when float64, chased map[*thing]bool) {
	from := chest(at)
	var to *thing
	for _, t := range s.things {
		if chased[t] || !s.mayHurt(p, t, when) || flat(t.pos, at) > far+t.girth || to != nil && flat(t.pos, at) >= flat(to.pos, at) {
			continue
		}
		if _, _, blocked := solidBetween(s.blocksOf(p.in), from, chest(t.pos)); !blocked {
			to = t
		}
	}
	sin, cos := math.Sincos(b.yaw)
	dir, reach := [3]float64{cos, 0, sin}, splitSpare
	if to != nil {
		chased[to] = true
		if d, far := toward(from, chest(to.pos)); far > 1e-6 {
			dir, reach = d, far+to.girth+1
		}
	}
	o := s.startShot(p, p.in, k, b.family, b.n, from, dir, reach, when)
	o.little, o.only, o.reach = true, to, reach
	s.parts.flights = append(s.parts.flights, o)
}

// slingAnts are the ants out now.
type slingAnts struct {
	hungry map[*player]bool // whose ants still look for a guest
	lines  []*antLine
}

// antLine is six ants and the creature they have.
type antLine struct {
	by          *player
	on          *thing
	in, shown   int
	at, dir     [3]float64 // where they took it, and the way they go
	from, until float64
	blocks      float64 // 0 for a steady one, which they only tickle
	harm        int
}

// slingAntsCome sends a throw's ants out. They have found nobody yet.
func (s *Server) slingAntsCome(p *player, _ blow) bool {
	a := keeps[slingAnts](s)
	if a.hungry == nil {
		a.hungry = map[*player]bool{}
	}
	a.hungry[p] = true
	return false
}

// antsWider is how much wider than its creature the ground of the ants is
// shown, in blocks.
const antsWider = 0.5

// slingAntsFind lets the ants take the first creature with its feet in the jam.
func (s *Server) slingAntsFind(p *player, t *thing, k *combat.Skill, at float64) {
	a := keeps[slingAnts](s)
	ants, ok := combat.Own[combat.SlingAnts](k)
	if !ok || !a.hungry[p] {
		return
	}
	for _, l := range a.lines {
		if l.on == t {
			return // a friend's ants have it
		}
	}
	delete(a.hungry, p)
	l := &antLine{by: p, on: t, in: t.in, at: t.pos, from: at + ants.Wait, until: at + ants.Wait + ants.Carry, blocks: ants.Blocks, harm: ants.Harm}
	if t.steady() {
		l.blocks = 0
	}
	s.stop(t, p, l.until-at, at)
	var d float64
	if l.dir, d = toward([3]float64{p.pos[0], t.pos[1], p.pos[2]}, t.pos); d < 1e-6 {
		l.dir = [3]float64{math.Cos(p.yaw), 0, math.Sin(p.yaw)}
	}
	area := combat.Area{Form: combat.Circle, At: t.pos, Radius: t.girth + antsWider}
	e := areaSpot(p, p.char.Hand, s.placeOf(p, k), twistLook(k), area, at, l.until)
	e.Chase = t.id
	l.shown = s.tellSpot(t.in, p, e)
	a.lines = append(a.lines, l)
}

// slingAntsWalk carries what the ants have on to now, past whoever stands in
// the way, and puts it down with a bump at the end.
func (s *Server) slingAntsWalk() {
	a := keeps[slingAnts](s)
	var beaten []*antLine
	a.lines = keepIf(a.lines, func(l *antLine) bool {
		t := l.on
		if !s.has(t) || t.in != l.in {
			s.endShown(l.shown, s.now)
			return false
		}
		far := l.blocks * max(0, min(1, (s.now-l.from)/(l.until-l.from)))
		if far > 0 {
			s.moveTo(t, [3]float64{l.at[0] + l.dir[0]*far, t.pos[1], l.at[2] + l.dir[2]*far}, t.yaw)
		}
		if s.now < l.until {
			return true
		}
		if l.blocks > 0 {
			s.shift(t, t.pos) // out of the others
		}
		if s.mayHurt(l.by, t, s.now) && s.hurtBy(l.by, t, l.harm, s.now, proto.CauseSpot) {
			beaten = append(beaten, l)
		}
		return false
	})
	for _, l := range beaten {
		s.defeat(l.on, s.now)
	}
}

// slingAntsGo calls a keeper's ants home. One they carry is put down.
func (s *Server) slingAntsGo(p *player) {
	a := keeps[slingAnts](s)
	delete(a.hungry, p)
	a.lines = keepIf(a.lines, func(l *antLine) bool {
		if l.by == p {
			s.endShown(l.shown, s.now)
		}
		return l.by != p
	})
}

// slingCloud leaves the smoke a keeper pops out of where they threw the pot
// down.
func (s *Server) slingCloud(p *player, b blow) bool {
	c, ok := combat.Own[combat.SlingCloud](b.skill)
	if !ok {
		return false
	}
	k := *b.skill
	k.Move, k.Shapes = nil, combat.Shapes{}
	k.Spot = &combat.Spot{AtSelf: true, Radius: c.Radius, Seconds: c.Seconds, Every: 0.1, Hide: 1}
	b.skill = &k
	s.placeAt(p, b, b.from)
	if until := b.lands + c.Hide; until > p.parts.hiddenUntil {
		p.parts.hiddenUntil = until
		s.status(p, proto.StatusHidden, p.number, 0, until)
	}
	return false
}
