package server

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The three mixes with the Herb Satchel (#469, docs/skills.md "Mixes"): a
// fence of spears that flowers and hugs who bumps it, a storm of lids that
// serves the tea, and a vine that tucks a sleeper in. The rules at the top of
// mixes.go hold for them too, and none takes harm from anybody. No message is
// new. What each makes ends when the keeper who made it falls or leaves; the
// fence, the teapot and the sleep are their own keeper's, and stay.

// mixesHerb is what they keep. None of it is saved.
type mixesHerb struct {
	fences []*flowering
	tucked []*tucked
}

// flowering is a fence with flowers on it.
type flowering struct {
	by    *player  // whose vine it is
	of    []*solid // the fence: one piece, or those of a ring
	hold  float64
	held  map[*thing]bool // whom it held: each once
	shown int
	told  [3]float64 // where a fence that walks was last told to be
	at    float64    // and when
}

// tucked is a sleeper in a blanket.
type tucked struct {
	by    *player
	on    *thing
	until float64 // when its sleep ends
	shown int
}

// flowers lets the vines of a blow climb a fence they touch (The Garden
// Fence).
func (s *Server) flowers(m *combat.Mix, p *player, b blow) bool {
	area, ok := s.blowGround(p, b)
	if c := s.mixCastOf(b.cast(p)); !ok || c != nil && c.spot != nil {
		return false
	}
	is := func(o *solid) bool {
		return o.in == p.in && b.lands >= o.from && b.lands < o.until && !o.flowers && o.by.here && o.by.in == o.in && m.First.Is(o.said.Type, combat.Of(o.said.Type).Pick(o.said.Skill))
	}
	i := slices.IndexFunc(s.parts.solids, func(o *solid) bool { return is(o) && area.Meets(o.area) })
	if i < 0 {
		return false
	}
	first := s.parts.solids[i]
	f := &flowering{by: p, hold: m.Flower.Hold, held: map[*thing]bool{}, at: b.lands}
	var mid [3]float64
	for _, o := range s.parts.solids {
		if is(o) && o.by == first.by && o.from == first.from && o.said.Skill == first.said.Skill {
			f.of = append(f.of, o)
			for j := range mid {
				mid[j] += o.said.Pos[j]
			}
		}
	}
	ground := first.area
	if n := float64(len(f.of)); n > 1 { // a ring of them
		for j := range mid {
			mid[j] /= n
		}
		ground = combat.Area{Form: combat.Circle, At: mid, Radius: flat(mid, first.said.Pos)}
	}
	for _, o := range f.of {
		o.flowers = true
	}
	s.mixed(m, b.cast(p), &spot{by: first.by}, first.said.Pos, b.lands)
	f.told = ground.At
	s.asMix(m, func() { f.shown = s.showArea(p.in, p, b.family, b.n, 0, ground, b.lands, first.until) })
	s.mixes.herb.fences = append(s.mixes.herb.fences, f)
	return true
}

// tickFlowers holds the enemies that walk into a fence that flowers. It comes
// before the fence itself pushes them back.
func (s *Server) tickFlowers() {
	h := &s.mixes.herb
	h.fences = keepIf(h.fences, func(f *flowering) bool {
		f.of = keepIf(f.of, func(o *solid) bool { return s.now < o.until && slices.Contains(s.parts.solids, o) })
		if len(f.of) == 0 {
			s.endShown(f.shown, s.now) // it was taken down
			return false
		}
		for _, t := range s.things {
			if !t.fair() || f.held[t] || s.now < t.pinUntil || !s.mayHurt(f.by, t, s.now) ||
				!slices.ContainsFunc(f.of, func(o *solid) bool { return o.in == t.in && o.area.Inside(t.pos, t.girth+spearNear) }) {
				continue
			}
			f.held[t] = true
			s.pin(t, s.now+f.hold)
		}
		if o := f.of[0]; o.walks != nil && o.area.At != f.told && s.now-f.at >= spotToldEvery-1e-9 {
			f.told, f.at = o.area.At, s.now
			s.tellMoved(f.shown, f.told, o.area.Facing, s.now)
		}
		return true
	})
}

// serves lets a storm that begins on a teapot's ground send out its lids,
// each with a cup for one hurt friend (Room Service). With nobody to serve
// nothing happens, and the pot may mix another time.
func (s *Server) serves(m *combat.Mix, p *player, b blow) bool {
	ground, ok := s.blowGround(p, b)
	if !ok {
		return false
	}
	for _, g := range s.spots {
		if !s.mixable(m, b.cast(p), g, b.lands) || !ground.Meets(s.mixArea(g)) {
			continue
		}
		friends := s.guests(p, m.Lids.Reach)
		if len(friends) == 0 {
			return false
		}
		s.mixed(m, b.cast(p), g, g.at, b.lands)
		from := chest(p.pos)
		for _, to := range friends[:min(len(friends), m.Lids.Most)] {
			dir, d := toward(from, to.at)
			k := s.levelled(g.by, &combat.Skill{ID: b.skill.ID, Shot: &combat.Shot{Speed: m.Lids.Speed, Range: d + lidPast, Width: lidWide, Mend: m.Lids.Mend}}, g.family)
			s.lastID++
			f := &shot{id: s.lastID, in: p.in, by: p, skill: k, family: b.family, n: b.n, from: from, dir: dir, pos: from, at: b.lands, last: b.lands, step: p.q.key, mix: shotMix{cast: b.cast(p)}, guest: to.who}
			f.said = proto.Shot{ID: f.id, Who: p.number, Family: b.family, Skill: b.n, From: from, Dir: dir, Speed: m.Lids.Speed, Range: d + lidPast, At: b.lands, Mends: true, Width: lidWide, Mix: m.ID}
			s.tellIn(p.in, nil, f.said)
			s.parts.flights = append(s.parts.flights, f)
		}
		return true
	}
	return false
}

// A lid is lidWide blocks wide, flies lidPast blocks on past where its guest
// stood, and turns after one who has gone lidTurns blocks from its way.
const (
	lidWide  = 1.2
	lidPast  = 1.0
	lidTurns = 0.4
)

// guest is a friend who may have a cup: a keeper, or one of straw.
type guest struct {
	who   *player // nil for one of straw
	at    [3]float64
	share float64 // of their health they have
}

// guests gives the hurt friends a keeper can see within so many blocks, the
// most hurt first, and after them the straw keepers, to try it on.
func (s *Server) guests(p *player, reach float64) (out []guest) {
	from := chest(p.pos)
	add := func(g guest) {
		if _, d := toward(from, g.at); d > reach {
			return
		}
		if _, _, blocked := solidBetween(s.blocksOf(p.in), from, g.at); !blocked {
			out = append(out, g)
		}
	}
	for _, o := range s.players {
		if o != p && o.here && o.in == p.in && !o.down && s.mayHelp(p, o) && o.health < o.most() {
			add(guest{o, chest(o.pos), float64(o.health) / float64(o.most())})
		}
	}
	if p.in == proto.Grounds && s.spar == nil {
		for _, o := range s.mixes.straws {
			add(guest{nil, chest(o.said.Pos), 1})
		}
	}
	slices.SortStableFunc(out, func(a, b guest) int { return cmp.Compare(a.share, b.share) })
	return out
}

// tickLids turns each lid after its guest, who may have walked on, so that a
// cup comes to who it is for.
func (s *Server) tickLids() {
	s.shots = keepIf(s.shots, func(f *shot) bool {
		o := f.guest
		if o == nil || !f.hurtFriend(o) || s.now-f.said.At > lidLasts {
			return true
		}
		dir, d := toward(f.pos, chest(o.pos))
		off := 0.0
		for i := range dir {
			off += (dir[i] - f.dir[i]) * (dir[i] - f.dir[i])
		}
		if d*math.Sqrt(off) < lidTurns && f.gone+d <= f.skill.Shot.Range {
			return true
		}
		k := *f.skill
		sh := *k.Shot
		sh.Range, k.Shot = d+lidPast, &sh
		n := s.turnShot(f, proto.ShotHops, nil, &k, dir, sh.Range, s.now)
		n.guest = o
		return false
	})
	s.takeFlights()
}

// lidLasts is how long a lid goes after its guest, in seconds: one who runs
// from their tea that long gets none.
const lidLasts = 3.0

// tucks lets the vines of a blow tuck in the sleepers they reach (Tucked In).
// It comes before the blow itself, whose own small harm must not wake them.
// Whoever a Lullaby has made drowsy counts too: they are on their way.
func (s *Server) tucks(p *player, b blow) {
	for _, m := range s.mixTable().With(b.family, b.skill) {
		if m.Tuck == nil {
			continue
		}
		area, ok := vineGround(p, b)
		if !ok {
			return
		}
		var with *player
		for _, t := range s.things {
			k := &t.parts
			// A dummy never sleeps: it lies in its blanket to show how it goes.
			if t.brain != nil && t.steady() || k.sleepUntil <= b.lands || k.sleepUntil <= k.sleepFrom || k.tuckedOf == k.sleepFrom ||
				!s.mayHurt(p, t, b.lands) || !s.inside(t.in, area, t.pos, t.girth) {
				continue
			}
			by := s.at(k.sleepBy)
			if by == nil || by.in != p.in {
				continue
			}
			if with == nil {
				with = by
				s.mixed(m, b.cast(p), &spot{by: by}, t.pos, b.lands)
			}
			k.tuck, k.tuckOwn, k.tuckAt, k.tuckedOf = m.Tuck.Touches, true, b.lands, k.sleepFrom
			e := areaSpot(p, b.family, b.n, 0, combat.Area{Form: combat.Circle, At: t.pos, Radius: t.girth + 0.3}, b.lands, k.sleepUntil)
			e.Chase, e.Yaw = t.id, t.yaw
			c := &tucked{by: p, on: t, until: k.sleepUntil}
			s.asMix(m, func() { c.shown = s.tellSpot(p.in, p, e) })
			s.mixes.herb.tucked = append(s.mixes.herb.tucked, c)
		}
		return
	}
}

// vineGround gives the ground the vines of a blow come up on, before they
// have: as far as a Group Hug pulls from.
func vineGround(p *player, b blow) (combat.Area, bool) {
	switch k := b.skill; {
	case k.Spot != nil:
		return combat.Area{Form: combat.Circle, At: b.point, Radius: max(k.Spot.Radius, k.Spot.Gather)}, true
	case k.Raise != nil && k.Raise.Ahead == 0: // After You
		return k.Raise.Ground(b.point, b.yaw), true
	}
	return combat.Area{}, false
}

// tickTucked takes the blankets away of those who had their touch, woke up or
// went to sleep anew.
func (s *Server) tickTucked() {
	h := &s.mixes.herb
	h.tucked = keepIf(h.tucked, func(c *tucked) bool {
		if s.has(c.on) && c.on.parts.tuck > 0 && c.on.parts.sleepUntil == c.until && s.now < c.until {
			return true
		}
		s.untuck(c)
		return false
	})
}

func (s *Server) untuck(c *tucked) {
	c.on.parts.tuck = 0
	s.endShown(c.shown, s.now)
}

// dropHerb takes away what a player who fell or left had made of these mixes.
func (s *Server) dropHerb(p *player) {
	h := &s.mixes.herb
	h.fences = keepIf(h.fences, func(f *flowering) bool {
		if f.by == p {
			s.endShown(f.shown, s.now)
		}
		return f.by != p
	})
	h.tucked = keepIf(h.tucked, func(c *tucked) bool {
		if c.by == p {
			s.untuck(c)
		}
		return c.by != p
	})
	lid := func(f *shot) bool {
		m := s.mixTable().Of(f.said.Mix)
		if f.by != p || m == nil || m.Lids == nil {
			return true
		}
		s.tellIn(f.in, nil, proto.ShotEnded{ID: f.id, Pos: f.pos})
		return false
	}
	s.shots, s.parts.flights = keepIf(s.shots, lid), keepIf(s.parts.flights, lid)
}
