package server

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Crossbow's own parts (#469, docs/storyboards/crossbow.md; their data
// is combat's weapon_crossbow.go): what comes of a bolt where it ends, the
// three clicks of the Big Wind-Up, and the two boots of the mastery. Its mix,
// the Rocket Boot, is at the end.

var (
	_ = doesOwn("washing_line", ownHooks{Hit: (*Server).fireWatched, Tick: (*Server).tickBolts, Drop: (*Server).dropBolts})
	_ = doesOwn("back_in_stock", ownHooks{Hit: (*Server).fireWatched})
	_ = doesOwn("lace_pegs", ownHooks{Hit: (*Server).fireWatched})
	_ = doesOwn("lost_property", ownHooks{Touch: (*Server).dropCrate})
	_ = doesOwn("wind_up", ownHooks{LetGo: (*Server).letWindUpGo})
	_ = doesOwn("lost_boots", ownHooks{Hit: (*Server).lostBoots})
)

// boltsKept are the Crossbow's bolts that do something where they end, and
// the mastery boots which have begun to fall.
type boltsKept struct {
	flying []*shot
	boots  map[*player][]int
}

// fireWatched fires a skill's shot and keeps an eye on it: at its end the
// skill's own parts do what they do.
func (s *Server) fireWatched(p *player, b blow) bool {
	if b.skill.Shot == nil {
		return false
	}
	kept := keeps[boltsKept](s)
	if slices.ContainsFunc(kept.flying, func(f *shot) bool { return f.skill == b.skill && f.at == b.lands && f.by == p }) {
		return true // another of the skill's parts has fired it
	}
	n := len(s.shots)
	s.fire(p, b)
	s.loose(p, b)
	kept.flying = append(kept.flying, s.shots[n])
	return true
}

// tickBolts does what the bolts that have ended leave.
func (s *Server) tickBolts() {
	kept := keeps[boltsKept](s)
	var over []*shot
	kept.flying = keepIf(kept.flying, func(f *shot) bool {
		if slices.Contains(s.shots, f) {
			return true
		}
		over = append(over, f)
		return false
	})
	for _, f := range over {
		if !f.by.here || f.by.in != f.in {
			continue
		}
		when := min(s.now, f.at+f.gone/f.skill.Shot.Speed)
		if l, ok := combat.Own[combat.WashingLine](f.skill); ok {
			s.hangOut(f, l, when)
		}
		if o, ok := combat.Own[combat.BackInStock](f.skill); ok {
			s.putInStock(f, o, when)
		}
		if l, ok := combat.Own[combat.LacePegs](f.skill); ok && f.on != nil {
			s.pegDown(f, l, when)
		}
	}
}

func (s *Server) dropBolts(p *player) {
	kept := keeps[boltsKept](s)
	kept.flying = keepIf(kept.flying, func(f *shot) bool { return f.by != p })
	for _, id := range kept.boots[p] {
		s.endShown(id, s.now)
	}
	delete(kept.boots, p)
}

// lineWide is how wide the ground under a washing line is shown, in blocks.
const lineWide = 1.0

// hangOut is a lace that snaps tight along the way a bolt flew: every enemy
// the bolt went through hangs on it.
func (s *Server) hangOut(f *shot, l combat.WashingLine, when float64) {
	long := flat(f.from, f.pos)
	if len(f.hit) == 0 || long < 1 {
		return // nothing to hang out
	}
	at := [3]float64{f.from[0], f.from[1] - shotRise, f.from[2]}
	area := combat.Area{Form: combat.Strip, At: at, Length: long, Width: lineWide, Facing: math.Atan2(f.dir[2], f.dir[0])}
	s.showArea(f.in, f.by, f.family, f.n, twistLook(f.skill), area, when, when+l.Seconds)
	for _, t := range f.hit {
		if !s.has(t) || !s.mayHurt(f.by, t, when) {
			continue
		}
		if l.Harm > 0 && s.hurtBy(f.by, t, l.Harm, when, proto.CauseSpot) {
			s.defeat(t, when)
			continue
		}
		s.stop(t, f.by, l.Seconds, when)
	}
}

// putInStock leaves a bolt standing where it ended, for its keeper alone.
// That the skill is ready again is their own game's to do, which keeps the
// waits: it is told who took the bolt (proto.LaidGone).
func (s *Server) putInStock(f *shot, o combat.BackInStock, when float64) {
	d := f.gone - boltBack
	if n := len(f.hit); n > 0 {
		d = min(d, flat(f.from, f.hit[n-1].pos)+o.Past)
	}
	at := [3]float64{f.from[0] + f.dir[0]*d, f.from[1] + f.dir[1]*d - shotRise, f.from[2] + f.dir[2]*d}
	s.leavePickup(f.by, f.skill, f.family, f.n, at, when, o.Seconds, func(q *player) bool { return q == f.by }, func(*player) {})
}

// boltBack is how far before the wall it hit a bolt stands, in blocks: a
// body has to get there.
const boltBack = 0.6

// pegDown pegs the shadow of whoever a bolt hit, and of the nearest others,
// for as long as the shot pins.
func (s *Server) pegDown(f *shot, l combat.LacePegs, when float64) {
	seconds := f.skill.Shot.Pin
	peg := func(t *thing) {
		area := combat.Area{Form: combat.Circle, At: t.pos, Radius: t.girth + tagWider}
		e := areaSpot(f.by, f.family, f.n, twistLook(f.skill), area, when, when+seconds)
		e.Chase = t.id
		s.tellSpot(f.in, f.by, e)
	}
	if s.has(f.on) && f.on.brain != nil {
		peg(f.on)
	}
	if l.Count < 2 {
		return
	}
	var near []*thing
	for _, t := range s.things {
		if t != f.on && t.brain != nil && s.mayHurt(f.by, t, when) && flat(t.pos, f.pos) <= l.Reach+t.girth {
			if _, _, blocked := solidBetween(s.blocksOf(f.in), f.pos, chest(t.pos)); !blocked {
				near = append(near, t)
			}
		}
	}
	slices.SortStableFunc(near, func(a, b *thing) int { return cmp.Compare(flat(a.pos, f.pos), flat(b.pos, f.pos)) })
	for _, t := range near[:min(len(near), l.Count-1)] {
		if s.hurtBy(f.by, t, f.skill.Harm, when, proto.CauseShot) {
			s.defeat(t, when)
			continue
		}
		s.pin(t, when+seconds)
		peg(t)
	}
}

// dropCrate drops a crate on an enemy a bolt pinned: a moment later, where
// the enemy is by then.
func (s *Server) dropCrate(p *player, t *thing, k *combat.Skill, at float64) {
	l, ok := combat.Own[combat.LostProperty](k)
	if !ok {
		return
	}
	family, n, in := p.char.Hand, s.placeOf(p, k), t.in
	area := combat.Area{Form: combat.Circle, At: t.pos, Radius: t.girth + tagWider}
	e := areaSpot(p, family, n, twistLook(k), area, at, at+l.After+l.Seconds)
	e.Chase = t.id
	id := s.tellSpot(in, p, e)
	s.parts.dues = append(s.parts.dues, due{by: p, at: at + l.After, do: func() {
		when := at + l.After
		if p.in != in || !s.has(t) || !s.mayHurt(p, t, when) {
			s.endShown(id, s.now)
			return
		}
		if s.hurtBy(p, t, l.Harm, when, proto.CauseSpot) {
			s.endShown(id, s.now)
			s.defeat(t, when)
			return
		}
		s.stop(t, p, l.Seconds, when)
	}})
}

// windUpLate is how long after the crank is let go the bolt leaves, in
// seconds: the clip's from "let go" to where everything goes.
const windUpLate = 0.11

// letWindUpGo fires the bolt of a wind-up that was let go, or ran out: with
// a click for each turn, and one for each friend at the crank. A dodge roll
// lets go too, so nobody loses what they wound; to put the weapon away or to
// go down does not fire it.
func (s *Server) letWindUpGo(p *player, b blow) {
	w, ok := combat.Own[combat.WindUp](b.skill)
	if !ok || p.down || !p.fighting {
		return
	}
	clicks := b.turn
	if b.lands <= s.now {
		clicks++ // it ran out: its last click has just come
	}
	if w.Friends > 0 {
		for _, o := range s.players {
			if o != p && o.here && o.in == p.in && !o.down && flat(o.pos, p.pos) <= w.Friends && math.Abs(o.pos[1]-p.pos[1]) <= combat.Tall {
				clicks++
			}
		}
	}
	b.skill = w.Shoots(b.skill, clicks)
	b.lands = s.now + windUpLate
	in, turned := p.in, b.turn > 0
	s.parts.dues = append(s.parts.dues, due{by: p, at: b.lands, do: func() {
		if p.in != in || p.down || !p.fighting {
			return
		}
		if turned {
			b.yaw = p.aim // they turned while they wound
		}
		s.fire(p, b)
	}})
}

// lostBoots lets the two giant boots land once the cupboard is empty. The
// cupboard itself is the skill's own spot.
func (s *Server) lostBoots(p *player, b blow) bool {
	l, ok := combat.Own[combat.LostBoots](b.skill)
	if !ok || b.skill.Spot == nil {
		return false
	}
	in, when := p.in, b.lands+l.After
	area := combat.Area{Form: combat.Circle, At: l.Middle(b.skill.Spot.Fan, p.pos, b.yaw), Radius: l.Radius}
	id := s.showArea(in, p, b.family, b.n, twistLook(b.skill), area, when-bootsFall, when+bootsStand)
	kept := keeps[boltsKept](s)
	if kept.boots == nil {
		kept.boots = map[*player][]int{}
	}
	kept.boots[p] = append(kept.boots[p], id)
	s.parts.dues = append(s.parts.dues, due{by: p, at: when, do: func() {
		kept.boots[p] = slices.DeleteFunc(kept.boots[p], func(n int) bool { return n == id })
		if len(kept.boots[p]) == 0 {
			delete(kept.boots, p)
		}
		if !p.here || p.in != in || p.down {
			s.endShown(id, s.now)
			return
		}
		s.strikeArea(p, area, l.Harm, when, proto.CauseSpot, func(t *thing) {
			if l.Knock > 0 {
				s.shove(t, area.At, l.Knock)
			}
		})
	}})
	return false
}

// How long before they land the two boots are seen to fall, and how long
// they stand there after, laces tied in a bow. In seconds.
const (
	bootsFall  = 0.7
	bootsStand = 0.9
)

// kickOn sends a shot that goes through the ground of a mix on, farther, to
// kick up and not back (combat.MixKick: Rocket Boot).
func (s *Server) kickOn(m *combat.Mix, k castKey, g *spot, f *shot, at float64) {
	if f.said.Mix == m.ID {
		return
	}
	s.mixed(m, k, g, f.pos, at)
	c, sh := *f.skill, *f.skill.Shot
	sh.Range = min(farthestShot, sh.Range*m.Kick.Farther)
	c.Shot, c.Knock = &sh, 0
	f.skill, f.mix.kick = &c, m.Kick.Toss
	s.retell(f, m, at)
}

// farthestShot is the farthest any shot flies, in blocks (rule 3).
const farthestShot = 32.0

// kickBlow is the same mix for a Twist whose boot is no shot: it hops, or
// its keeper rides it. Whoever is in its way goes up in the air. It says
// whether it mixed.
func (s *Server) kickBlow(p *player, b blow) bool {
	k := b.skill
	if len(s.spots) == 0 || k.Shot != nil || k.Skips == nil && k.Move == nil {
		return false
	}
	for _, m := range s.mixTable().With(b.family, k) {
		if m.Kick == nil {
			continue
		}
		area := combat.Area{Form: combat.Strip, At: b.from, Facing: b.yaw}
		if k.Skips != nil {
			area.Length, area.Width = k.Skips.Apart*float64(k.Skips.Count), 2*k.Skips.Radius
		} else {
			area.Length, area.Width = k.Move.Blocks, k.Move.Width
		}
		for _, g := range s.spots {
			if !s.mixable(m, b.cast(p), g, b.lands) || !area.Meets(s.mixArea(g)) {
				continue
			}
			s.mixed(m, b.cast(p), g, g.at, b.lands)
			s.asMix(m, func() { s.showArea(p.in, p, b.family, b.n, twistLook(k), area, b.lands, b.lands+mixShown) })
			for _, t := range slices.Clone(s.things) {
				if s.mayHurt(p, t, b.lands) && s.inside(t.in, area, t.pos, t.girth) {
					s.toss(t, m.Kick.Toss, b.lands)
				}
			}
			return true
		}
	}
	return false
}
