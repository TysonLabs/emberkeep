package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the Spear's own parts do (#469, docs/storyboards/spear.md; their
// numbers are combat's weapon_spear.go). The keeper's own game moves the
// body: it waits, flies back and floats (cmd/emberkeep/weapon_spear.go).

var (
	_ = doesOwn("spear_waits", ownHooks{Hit: (*Server).spearShown, Tick: (*Server).spearWaits})
	_ = doesOwn("spear_stare", ownHooks{Hit: (*Server).spearStare})
	_ = doesOwn("spear_face", ownHooks{Strikes: (*Server).spearFace, Tick: (*Server).spearFaces, Drop: (*Server).spearDrop})
	_ = doesOwn("spear_perch", ownHooks{Hit: (*Server).spearPerch, Tick: (*Server).spearPerches, Drop: (*Server).spearDrop})
	_ = doesOwn("spear_slings", ownHooks{Hit: (*Server).spearSlings})
	_ = doesOwn("spear_fence", ownHooks{Hit: (*Server).spearFence, Tick: (*Server).spearFences})
	_ = doesOwn("spear_floats", ownHooks{Hit: (*Server).spearFloats, LetGo: (*Server).spearLands, Struck: (*Server).spearOver})
	_ = doesOwn("spear_breeze", ownHooks{Hit: (*Server).spearBreeze})
)

// spearKept is what the Spear's parts keep on a server.
type spearKept struct {
	faces  []spearStares
	fences []*spearFenced
	floats map[*player]float64 // until when each floats
	poles  []*solid            // the spears that are stood on
}

// spearStares is a guardian's face that looks down a line until the blow.
type spearStares struct {
	by    *player
	seed  uint32
	shown int
	until float64
}

// spearFenced is a fence that enemies bounce off.
type spearFenced struct {
	in      int
	by      *player
	n       int
	skill   *combat.Skill
	ring    bool
	at      [3]float64
	from    float64
	until   float64
	bounced map[*thing]float64
}

// spearClear gives how much of a way of so many blocks is free of solid
// blocks.
func (s *Server) spearClear(p *player, yaw, blocks float64) float64 {
	sin, cos := math.Sincos(yaw)
	from := chest(p.pos)
	if _, share, blocked := solidBetween(s.blocksOf(p.in), from, [3]float64{from[0] + cos*blocks, from[1], from[2] + sin*blocks}); blocked {
		return blocks * share
	}
	return blocks
}

func spearLine(at [3]float64, yaw, length, width float64) combat.Area {
	return combat.Area{Form: combat.Strip, At: at, Length: length, Width: width, Facing: yaw}
}

// spearWaits lets a line begin where its keeper has walked to by the time
// they go.
func (s *Server) spearWaits() {
	for _, p := range s.players {
		for i := range p.blows {
			b := &p.blows[i]
			w, ok := combat.Own[combat.SpearWaits](b.skill)
			if ok && w.Walks && b.skill.Move.To == "" && s.now <= b.lands-b.skill.Act.HitTime()+w.Seconds {
				b.from = p.pos
			}
		}
	}
}

// spearShown shows the line a keeper went along, for a moment.
func (s *Server) spearShown(p *player, b blow) bool {
	if m := b.skill.Move; m != nil && !m.Back && b.skill.Harm > 0 && b.skill.Around == 0 {
		area := spearLine(b.from, b.yaw, s.spearClear(p, b.yaw, m.Blocks), b.skill.Across())
		s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+burstShown)
	}
	return false
}

// spearStare holds the first enemy on the line, before the blow goes through
// all of them.
func (s *Server) spearStare(p *player, b blow) bool {
	v, _ := combat.Own[combat.SpearStare](b.skill)
	m := b.skill.Move
	if m == nil {
		return false
	}
	area := spearLine(b.from, b.yaw, m.Blocks, b.skill.Across())
	sin, cos := math.Sincos(b.yaw)
	along := func(t *thing) float64 { return (t.pos[0]-b.from[0])*cos + (t.pos[2]-b.from[2])*sin }
	var near *thing
	for _, t := range s.things {
		if t.fair() && s.mayHurt(p, t, b.lands) && s.inside(t.in, area, t.pos, t.girth) && (near == nil || along(t) < along(near)) {
			near = t
		}
	}
	if near == nil {
		return false
	}
	if _, _, blocked := solidBetween(s.blocksOf(p.in), chest(b.from), chest(near.pos)); blocked {
		return false
	}
	s.stop(near, p, v.Seconds, b.lands)
	falls := b.lands + v.Seconds
	s.parts.dues = append(s.parts.dues, due{by: p, at: falls, do: func() {
		if s.mayHurt(p, near, falls) && s.has(near) && s.hurtBy(p, near, v.Falls, falls, proto.CauseSpot) {
			s.defeat(near, falls)
		}
	}})
	// The two look at each other: from the spear's eyes to the enemy's.
	end := [3]float64{b.from[0] + cos*m.Blocks, b.from[1], b.from[2] + sin*m.Blocks}
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), spearLine(end, math.Atan2(near.pos[2]-end[2], near.pos[0]-end[0]), max(0.5, flat(near.pos, end)), 0.5), b.lands, b.lands+v.Seconds)
	e.Inner = 1 // the games draw a stare, not a line
	s.tellSpot(p.in, p, e)
	return false
}

// spearFace holds everybody on a line for as long as the great face stares.
func (s *Server) spearFace(p *player, r proto.Strike, k *combat.Skill) *combat.Skill {
	v, ok := combat.SpearFaceOf(k)
	if !ok {
		return k
	}
	area := spearLine(p.pos, r.Yaw, s.spearClear(p, r.Yaw, k.Move.Blocks), k.Across())
	for _, t := range s.things {
		if s.mayHurt(p, t, s.now) && s.inside(t.in, area, t.pos, t.girth) {
			s.stop(t, p, v.Seconds, s.now)
		}
	}
	until := s.now + k.Act.HitTime()
	e := areaSpot(p, p.char.Hand, r.Skill, twistLook(k), area, s.now, until)
	e.Follow, e.Inner = p.number, 2 // the games draw the face
	kept := keeps[spearKept](s)
	kept.faces = append(kept.faces, spearStares{by: p, seed: r.Seed, shown: s.tellSpot(p.in, nil, e), until: until})
	return k
}

// spearFaces takes a face down whose blow was given up: a roll, a fall.
func (s *Server) spearFaces() {
	kept := keeps[spearKept](s)
	kept.faces = keepIf(kept.faces, func(f spearStares) bool {
		if s.now >= f.until {
			return false
		}
		if !slices.ContainsFunc(f.by.blows, func(b blow) bool { return b.seed == f.seed }) {
			s.endShown(f.shown, s.now)
			return false
		}
		return true
	})
}

// spearDrop forgets a keeper who fell or left.
func (s *Server) spearDrop(p *player) {
	kept := keeps[spearKept](s)
	kept.faces = keepIf(kept.faces, func(f spearStares) bool {
		if f.by == p {
			s.endShown(f.shown, s.now)
		}
		return f.by != p
	})
	delete(kept.floats, p)
	kept.fences = keepIf(kept.fences, func(f *spearFenced) bool { return f.by != p })
	kept.poles = keepIf(kept.poles, func(o *solid) bool { return o.by != p })
	// Leave and travel remove shared solids through dropOwn. A fall calls only
	// the weapon drops, so take the Spear's standing things down here too.
	s.parts.solids = keepIf(s.parts.solids, func(o *solid) bool {
		if o.by != p || o.said.Type != progress.Spear {
			return true
		}
		s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, By: p.number, At: s.now})
		return false
	})
}

// spearPerch stands the spear up under its keeper: a thin pole that rises
// with them. It is higher than a blow from the ground reaches.
func (s *Server) spearPerch(p *player, b blow) bool {
	v, _ := combat.Own[combat.SpearPerch](b.skill)
	o := &solid{in: p.in, by: p, area: combat.Area{Form: combat.Circle, At: p.pos, Radius: combat.SpearPole}, height: v.Height, from: b.lands, until: b.lands + v.Seconds}
	s.parts.solids = append(s.parts.solids, o)
	s.raised(o, b.family, b.n, twistLook(b.skill))
	kept := keeps[spearKept](s)
	kept.poles = append(kept.poles, o)
	around := combat.Area{Form: combat.Circle, At: p.pos, Radius: v.Thump}
	s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), around, b.lands, b.lands+burstShown)
	s.strikeArea(p, around, v.Harm, b.lands, proto.CauseBlow, func(t *thing) { s.shove(t, around.At, v.Knock) })
	return true
}

// spearUp is how long a keeper has to be on top before the spear thinks they
// hopped off, in seconds.
const spearUp = 0.5

// spearPerches takes a spear up again as soon as its keeper is off it.
func (s *Server) spearPerches() {
	kept := keeps[spearKept](s)
	kept.poles = keepIf(kept.poles, func(o *solid) bool {
		if s.now >= o.until {
			return false
		}
		p := o.by
		if s.now < o.from+spearUp && p.here && !p.down && p.in == o.in {
			return true
		}
		if p.here && !p.down && p.in == o.in && flat(p.pos, o.area.At) < combat.SpearPole+0.8 && p.pos[1] > o.area.At[1]+o.height-1 {
			return true
		}
		o.until = s.now
		s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, By: p.number, At: s.now})
		return false
	})
}

// spearSlings throws the keeper back at the enemies once they are down.
func (s *Server) spearSlings(p *player, b blow) bool {
	v, _ := combat.Own[combat.SpearSlings](b.skill)
	in, at := p.in, b.lands+v.After
	s.parts.dues = append(s.parts.dues, due{by: p, at: at, do: func() {
		if !p.here || p.in != in || p.down || !p.fighting {
			return
		}
		area := spearLine(p.pos, b.yaw, s.spearClear(p, b.yaw, v.Blocks), v.Width)
		e := areaSpot(p, b.family, b.n, twistLook(b.skill), area, at, at+burstShown)
		e.Inner = 3 // the shaft lets go: their own game throws them (spearHears)
		s.tellSpot(in, p, e)
		lands := at + combat.SpearFlight/2
		s.parts.dues = append(s.parts.dues, due{by: p, at: lands, do: func() {
			if p.in == in && !p.down {
				s.strikeArea(p, area, v.Harm, lands, proto.CauseBlow, func(t *thing) { s.shove(t, area.At, v.Knock) })
			}
		}})
	}})
	return false
}

// spearFence puts up what enemies bounce off, and clears a ring: whoever is
// inside goes to the fence, which puts them out as it stands up.
func (s *Server) spearFence(p *player, b blow) bool {
	r := b.skill.Raise
	if r == nil {
		return false
	}
	f := &spearFenced{in: p.in, by: p, n: b.n, skill: b.skill, ring: r.Ring, at: p.pos, from: b.lands, until: b.lands + r.Seconds, bounced: map[*thing]float64{}}
	if r.Ring {
		for _, t := range s.things {
			if d := flat(t.pos, p.pos); !t.steady() && d < r.Radius && s.mayHurt(p, t, b.lands) && math.Abs(t.pos[1]-p.pos[1]) <= combat.Tall {
				s.putOut(t, p.pos, r.Radius-d)
			}
		}
	}
	area := r.Ground(p.pos, b.yaw)
	if r.Ahead > 0 {
		sin, cos := math.Sincos(b.yaw)
		area.At[0] += cos * r.Ahead
		area.At[2] += sin * r.Ahead
	}
	for _, t := range s.things { // the fence itself takes its harm now
		if t.in == p.in && s.inside(t.in, area, t.pos, t.girth) {
			f.bounced[t] = b.lands
		}
	}
	s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+burstShown)
	kept := keeps[spearKept](s)
	kept.fences = append(kept.fences, f)
	return false
}

// spearNear is how near an enemy is to a fence that it walks into, in
// blocks: they are stopped a step before it.
const spearNear = 2 * solidStep

// spearFences lets the enemies that walk into a fence bounce off it.
func (s *Server) spearFences() {
	kept := keeps[spearKept](s)
	kept.fences = keepIf(kept.fences, func(f *spearFenced) bool { return s.now < f.until })
	for _, f := range kept.fences {
		def, _ := combat.Own[combat.SpearFence](f.skill)
		for _, t := range slices.Clone(s.things) {
			last, was := f.bounced[t]
			if t.steady() && t.of == nil || was && s.now < last+def.Every || !s.mayHurt(f.by, t, s.now) {
				continue
			}
			for _, o := range s.parts.solids {
				if o.by != f.by || o.from != f.from || o.said.Skill != f.n || o.said.Type != progress.Spear || !s.inside(t.in, o.area, t.pos, t.girth+spearNear) {
					continue
				}
				f.bounced[t] = s.now
				if s.hurtBy(f.by, t, f.skill.Harm, s.now, proto.CauseSpot) {
					s.defeat(t, s.now)
					break
				}
				from := f.at
				if !f.ring { // back the way it came
					sin, cos := math.Sincos(o.area.Facing)
					side := 1.0
					if (t.pos[0]-o.area.At[0])*cos+(t.pos[2]-o.area.At[2])*sin < o.area.Length/2 {
						side = -1
					}
					from = [3]float64{t.pos[0] - cos*side, t.pos[1], t.pos[2] - sin*side}
				}
				s.shove(t, from, def.Knock)
				break
			}
		}
	}
}

// spearFloats lifts a keeper as their wheel starts: from then on what comes
// along the ground goes by under them.
func (s *Server) spearFloats(p *player, b blow) bool {
	if b.turn == 0 {
		kept := keeps[spearKept](s)
		if kept.floats == nil {
			kept.floats = map[*player]float64{}
		}
		kept.floats[p] = b.lands + b.skill.Held.Every*float64(b.skill.Held.Turns())
	}
	return false
}

// spearLands ends the floating as the wheel stops.
func (s *Server) spearLands(p *player, _ blow) { delete(keeps[spearKept](s).floats, p) }

// spearOver lets a blow from the ground pass under a keeper who floats over
// the one who strikes. What a boss or a rooted creature does comes out of
// the ground, and reaches them.
func (s *Server) spearOver(p *player, by *thing, harm int, at float64) int {
	if until, ok := keeps[spearKept](s).floats[p]; !ok || at > until || by.steady() || p.pos[1] < by.pos[1]+1 {
		return harm
	}
	return 0
}

// spearBreeze sends the wheel's wind down a strip with each of its hits.
func (s *Server) spearBreeze(p *player, b blow) bool {
	v, _ := combat.Own[combat.SpearBreeze](b.skill)
	s.sendWave(p, b.family, b.n, twistLook(b.skill), v.Wave(), v.Harm, proto.CauseSpot, v.Knock, 0, p.pos, b.yaw, b.lands)
	return false
}
