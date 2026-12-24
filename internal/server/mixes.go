package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The mixes (#484, docs/skills.md "Mixes"): a skill that goes through what
// a friend's skill left on the ground. Which there are and what each does
// is data (combat.Mix); here the server sees that two touch and does it,
// with the shared skill parts (parts.go).
//
// The rules that hold for every one:
//   - A spot mixes once, and one cast mixes once. A mix that only gives a
//     shot a small burn counts for neither.
//   - A mix that uses a spot up gives at once what was left in it: to every
//     enemy on its ground, and then to whoever the new shape reaches, each
//     once. It is the harm of the keeper whose spot it was.
//   - A shape touches a spot at the moment the shape hits, not when the
//     Tick sees it: a spot that was over by then does not mix, and one that
//     ends in the same Tick does.
//   - The skill that goes through does all it does without the mix, but for
//     a shot that carries a mend: that harms no one.

// mixing is what the mixes keep on the server. None of it is saved.
type mixing struct {
	table    combat.Mixes // the mixes it plays by, nil for the built-in ones; tests set it
	now      string       // the mix whose Spots and Shots are being told
	casts    []*mixCast   // the casts that mixed lately
	blankets []*blanket
}

// castKey says which use of a skill something is of: the shots of one blow
// have the same.
type castKey struct {
	by     *player
	family progress.Type
	n      int
	at     float64
}

// mixCast is a cast that mixed: the spot it went through, or none for a mix
// that leaves both free, and the mixes it was told of.
type mixCast struct {
	key  castKey
	spot *spot
	told []string
	at   float64
}

// castKept is how long a cast that mixed is remembered, in seconds: longer
// than any shot flies.
const castKept = 10.0

// shotMix is what the mixes have done to a shot.
type shotMix struct {
	cast castKey
	// burn is the small burn it leaves, of the mix burnOf; one of a mix at
	// a time burns on a creature.
	burn   *combat.Burn
	burnOf string
	// left is what a spot had left, which goes along with it, by the keeper
	// whose spot it was; given has had it.
	left  int
	by    *player
	given map[*thing]bool
}

// blanket is a ward that does not run out while its keeper stays on a
// spot. until is what the games were told of it.
type blanket struct {
	who     *player
	on      *spot
	seconds float64
	until   float64
}

func (s *Server) mixTable() combat.Mixes {
	if s.mixes.table != nil {
		return s.mixes.table
	}
	return combat.BuiltMixes()
}

// mixCastOf gives what is remembered of a cast, or nil.
func (s *Server) mixCastOf(k castKey) *mixCast {
	for _, c := range s.mixes.casts {
		if c.key == k {
			return c
		}
	}
	return nil
}

// mixable says whether a cast may mix with a spot at a moment by a mix.
func (s *Server) mixable(m *combat.Mix, k castKey, g *spot, at float64) bool {
	if !m.First.Is(g.family, g.skill) || m.Within > 0 || g.in != k.by.in || at < g.from || at > g.until+1e-9 ||
		!g.by.here || g.by.in != g.in || g.skill.Spot.Friendly() != (m.Mend > 0 || m.WardWaits) || k == g.cast() {
		return false
	}
	if m.Burn != nil {
		return true
	}
	c := s.mixCastOf(k)
	return (g.mixed == castKey{} || g.mixed == k) && (c == nil || c.spot == nil || c.spot == g)
}

// cast gives which use of a skill put a spot down.
func (g *spot) cast() castKey { return castKey{g.by, g.family, g.n, g.from} }

// mixed says that a cast of a player went through a spot (nil for one that
// needs none) and a mix came of it: neither mixes again, unless the mix
// leaves them free, and their world is told, once for a cast.
func (s *Server) mixed(m *combat.Mix, k castKey, g *spot, pos [3]float64, at float64) {
	c := s.mixCastOf(k)
	if c == nil {
		c = &mixCast{key: k, at: at}
		s.mixes.casts = append(s.mixes.casts, c)
	}
	with := k.by
	if g != nil {
		with = g.by
		if m.Burn == nil {
			c.spot, g.mixed = g, k
		}
	}
	if slices.Contains(c.told, m.ID) {
		return
	}
	c.told = append(c.told, m.ID)
	s.tellIn(k.by.in, nil, proto.Mixed{Mix: m.ID, Who: k.by.number, With: with.number, Pos: pos, At: at})
	s.findMix(k.by, m.ID, at)
	if with != k.by {
		s.findMix(with, m.ID, at)
	}
}

// findMix puts a mix in a keeper's Codex, and tells them when it is new.
// The first in this world to find it is kept too.
func (s *Server) findMix(p *player, id string, at float64) {
	k, found := p.known.Find(id)
	if !found {
		return
	}
	p.known, s.dirty = k, true
	firsts, first := s.firsts.With(id, p.name)
	if first = first && len(firsts) <= codex.MaxFirsts; first {
		s.firsts = firsts
		for _, o := range s.players {
			if o.here {
				o.out = append(o.out, proto.Firsts{Firsts: firsts})
			}
		}
	}
	p.out = append(p.out, proto.CodexNote{What: proto.CodexFound, Entry: id, First: first, At: at})
}

// asMix does something whose Spots and Shots say they are a mix's.
func (s *Server) asMix(m *combat.Mix, do func()) {
	s.mixes.now = m.ID
	do()
	s.mixes.now = ""
}

// left gives the harm a spot has still to take from an enemy that stays in
// it: its ticks to come, and what it does at its end.
func (g *spot) left() int {
	sp := g.skill.Spot
	out := 0
	if g.next <= g.until+1e-9 {
		out = g.skill.Harm * (int(math.Floor((g.until-g.next)/sp.Every+1e-9)) + 1)
	}
	if sp.End != nil {
		out += sp.End.Harm
	}
	return out
}

// useUp takes a spot away at a moment, and gives what was left in it at
// once to every enemy on its ground. It gives how much that was, and who
// had it.
func (s *Server) useUp(g *spot, at float64) (left int, given map[*thing]bool) {
	left, given = g.left(), map[*thing]bool{}
	s.spots = slices.DeleteFunc(slices.Clone(s.spots), func(o *spot) bool { return o == g })
	for _, w := range s.parts.shown {
		if w.spot.ID == g.id && at < w.spot.Until {
			w.spot.Until = at
			s.tellIn(w.in, nil, proto.SpotEnded{ID: g.id, Why: proto.SpotUsed, At: at})
		}
	}
	area := g.area()
	for _, t := range s.things {
		if s.mayHurt(g.by, t, at) && area.Inside(t.pos, t.girth) {
			given[t] = true
		}
	}
	return left, given
}

// mixBlow lets a blow that has hit go through what lies on its ground
// (fight.go's hit). Shots mix as they fly (mixShot).
func (s *Server) mixBlow(p *player, b blow) {
	k := castKey{p, b.family, b.n, b.lands}
	if area, ok := s.blowGround(p, b); ok {
		for _, m := range s.mixTable().With(b.family, b.skill) {
			if m.Burst == nil && m.Wave == nil && m.Roll == nil {
				continue
			}
			for _, g := range s.spots {
				if s.mixable(m, k, g, b.lands) && area.Meets(g.area()) {
					s.mixGround(m, k, g, b.lands)
					return
				}
			}
		}
	}
	// What a later skill of the same keeper may go with, unless it has
	// mixed: one cast mixes once.
	for _, m := range s.mixTable() {
		if m.Within > 0 && m.First.Is(b.family, b.skill) && !p.down {
			p.parts.didLast, p.parts.didAt = m.ID, b.lands
		}
	}
}

// blowGround gives the ground a blow that has hit covers, and false for one
// that covers none: a shot, a raised shield, a hop back.
func (s *Server) blowGround(p *player, b blow) (combat.Area, bool) {
	k := b.skill
	sin, cos := math.Sincos(b.yaw)
	switch {
	case k.Around > 0:
		at := p.pos
		if k.Move != nil && k.Move.Blocks == 0 {
			at[1] = b.from[1]
		}
		return combat.Area{Form: combat.Circle, At: at, Radius: k.Around}, true
	case k.Spot != nil:
		key := castKey{p, b.family, b.n, b.lands}
		for _, g := range s.spots {
			if g.cast() == key {
				return g.area(), true
			}
		}
		return combat.Area{}, false
	case k.Wave != nil && k.Wave.Ring():
		return combat.Area{Form: combat.Circle, At: p.pos, Radius: k.Wave.To}, true
	case k.Wave != nil:
		return combat.Area{Form: combat.Strip, At: p.pos, Length: k.Wave.Length, Width: k.Wave.Width, Facing: b.yaw}, true
	case k.Raise != nil:
		at := b.point
		if k.Raise.Ahead > 0 {
			at = [3]float64{p.pos[0] + cos*k.Raise.Ahead, p.pos[1], p.pos[2] + sin*k.Raise.Ahead}
		}
		return k.Raise.Ground(at, b.yaw), true
	case k.Move != nil && !k.Move.Back && k.Harm > 0:
		return combat.Area{Form: combat.Strip, At: b.from, Length: k.Move.Blocks, Width: k.Act.Wide, Facing: b.yaw}, true
	case k.Shot != nil || k.Guard != nil || k.Move != nil || k.Parry != nil || k.Stars != nil || k.Recall != nil || !(b.reach > 0):
		return combat.Area{}, false
	case k.Act.Wide > 0:
		return combat.Area{Form: combat.Strip, At: p.pos, Length: b.reach, Width: k.Act.Wide, Facing: b.yaw}, true
	}
	return combat.Area{Form: combat.Sector, At: p.pos, Radius: b.reach, Arc: min(2*math.Pi, 2*k.Act.Arc), Facing: b.yaw}, true
}

// mixShown is how long the circle of a mix that bursts is told of, in
// seconds: time for its shape to climb.
const mixShown = 0.8

// mixGround does a mix that gives what was left in a spot in a new shape,
// round the middle of the spot's ground.
func (s *Server) mixGround(m *combat.Mix, k castKey, g *spot, at float64) {
	s.mixed(m, k, g, g.at, at)
	area := g.area()
	left, given := s.useUp(g, at)
	s.asMix(m, func() {
		if m.Burst != nil {
			area = combat.Area{Form: combat.Circle, At: g.at, Radius: max(m.Burst.Radius, area.Radius)}
			s.showArea(g.in, g.by, g.family, g.n, twistLook(g.skill), area, at, at+mixShown)
			s.strikeArea(g.by, area, left, at, proto.CauseSpot, func(t *thing) {
				if m.Toss > 0 {
					s.toss(t, m.Toss, at)
				}
			})
			if more := int(math.Round(float64(left) * m.More)); more > 0 {
				s.strikeArea(k.by, area, more, at, proto.CauseSpot, nil)
			}
			return
		}
		also := func(t *thing, at float64) {
			if d := m.Drowsy; d != nil {
				s.makeDrowsy(t, g.by, d, at)
			}
		}
		s.strikeArea(g.by, area, left, at, proto.CauseSpot, func(t *thing) { also(t, at) })
		w := m.Wave
		if r := m.Roll; r != nil {
			w = &combat.Wave{Length: area.Length + r.Past, Width: area.Width, Speed: r.Speed, Thick: r.Thick}
		}
		n := len(s.parts.waves)
		s.sendWave(g.by, g.family, g.n, twistLook(g.skill), w, left, proto.CauseSpot, 0, 0, g.at, g.yaw, at)
		if len(s.parts.waves) > n {
			v := s.parts.waves[n]
			v.hit, v.also = given, also
		}
	})
}

// makeDrowsy slows a creature for a while, as before a Lullaby's sleep but
// with none after it. A Lullaby it is under stays.
func (s *Server) makeDrowsy(t *thing, by *player, d *combat.MixDrowsy, at float64) {
	k := &t.parts
	if t.brain == nil || at < k.sleepUntil {
		return
	}
	k.drowsy, k.sleepBy = d.Slow, by.number
	k.sleepFrom, k.sleepUntil = at+d.Seconds, at+d.Seconds
	s.thingStatus(t, proto.StatusDrowsy, k.sleepBy, k.drowsy, k.sleepUntil)
}

// mixShot lets a shot go through what lies on the ground under it, where it
// is on its flight. It says whether the shot is over: it went on as
// another.
func (s *Server) mixShot(f *shot) bool {
	if (f.mix.cast == castKey{}) {
		f.mix.cast = castKey{f.by, f.family, f.n, f.at}
	}
	if len(s.spots) == 0 || !f.by.here || f.by.in != f.in {
		return false
	}
	ms := s.mixTable().With(f.family, f.skill)
	sh := f.skill.Shot
	at := f.at + f.gone/sh.Speed
	feet := f.pos
	feet[1] -= shotRise
	for _, m := range ms {
		for _, g := range s.spots {
			if !s.mixable(m, f.mix.cast, g, at) || !g.area().Inside(feet, sh.Width/2) {
				continue
			}
			switch {
			case m.Burn != nil:
				if f.mix.burnOf == m.ID {
					continue
				}
				k := combat.Stronger(&combat.Skill{Burn: m.Burn}, s.gearStats(f.by).Damage)
				f.mix.burn, f.mix.burnOf = s.levelled(f.by, k, f.family).Burn, m.ID
				s.mixed(m, f.mix.cast, g, f.pos, at)
				s.retell(f, m, at)
			case m.Follow:
				s.mixed(m, f.mix.cast, g, f.pos, at)
				area := g.area()
				f.mix.left, f.mix.given = s.useUp(g, at)
				f.mix.by = g.by
				s.retell(f, m, at)
				s.strikeArea(g.by, area, f.mix.left, at, proto.CauseSpot, nil)
			case m.Mend > 0:
				if s.carries(f, m, g, at) {
					return true
				}
				continue
			default:
				s.mixGround(m, f.mix.cast, g, at)
			}
			break // one spot by this mix; it may still go with another mix
		}
	}
	return false
}

// retell tells a shot's world that it goes on as a mix's: the same shot,
// from where it is.
func (s *Server) retell(f *shot, m *combat.Mix, at float64) {
	f.said.From, f.said.At, f.said.Range, f.said.Mix = f.pos, at, max(shotStep, f.skill.Shot.Range-f.gone), m.ID
	f.said.Dir, f.said.Speed = f.dir, f.skill.Shot.Speed
	f.turn = nil
	s.tellIn(f.in, nil, f.said)
}

// carryAssist is how far a shot turns to a hurt friend ahead, in radians:
// half of what is between two arrows of Triple Shot, so that one of them
// turns and the others stay as they are.
const carryAssist = 6.5 * math.Pi / 180

// carries turns a shot into one that takes a mend to a hurt friend ahead
// of it and harms no one. With no such friend it flies on as it was.
func (s *Server) carries(f *shot, m *combat.Mix, g *spot, at float64) bool {
	sh := f.skill.Shot
	reach := sh.Range - f.gone
	dir, ok := s.hurtAhead(f, reach)
	if !ok {
		return false
	}
	s.mixed(m, f.mix.cast, g, f.pos, at)
	k := s.levelled(g.by, &combat.Skill{ID: f.skill.ID, Shot: &combat.Shot{Speed: sh.Speed, Range: reach, Width: sh.Width, Mend: m.Mend}}, g.family)
	o := &shot{id: f.id, in: f.in, by: f.by, skill: k, family: f.family, n: f.n, from: f.pos, dir: dir, pos: f.pos, at: at, last: at, said: f.said, mix: shotMix{cast: f.mix.cast}}
	o.said.Mends = true
	s.retell(o, m, at)
	s.parts.flights = append(s.parts.flights, o)
	return true
}

// hurtAhead gives the way to the hurt friend most nearly ahead of a shot,
// within reach blocks and with no solid block between, and whether there is
// one.
func (s *Server) hurtAhead(f *shot, reach float64) (out [3]float64, ok bool) {
	best := carryAssist
	flatWay := math.Hypot(f.dir[0], f.dir[2])
	for _, o := range s.players {
		dir, d := toward(f.pos, chest(o.pos))
		along := math.Hypot(dir[0], dir[2])
		if !f.hurtFriend(o) || d > reach || along < 1e-9 || flatWay < 1e-9 {
			continue
		}
		angle := math.Acos(max(-1, min(1, (dir[0]*f.dir[0]+dir[2]*f.dir[2])/along/flatWay)))
		if angle > best {
			continue
		}
		if _, _, blocked := solidBetween(s.blocksOf(f.in), f.pos, chest(o.pos)); !blocked {
			out, best, ok = dir, angle, true
		}
	}
	return out, ok
}

// mixHits gives a creature a shot hit, and did not beat, what the shot has
// of its mixes: what was left in the spot it took along, and a small burn.
func (s *Server) mixHits(f *shot, t *thing, at float64) {
	x := &f.mix
	if x.left > 0 && !x.given[t] && x.by.here && s.mayHurt(x.by, t, at) {
		x.given[t] = true
		if s.hurtBy(x.by, t, x.left, at, proto.CauseShot) {
			s.defeat(t, at)
			return
		}
	}
	if x.burn == nil || slices.ContainsFunc(s.burns, func(b *burn) bool { return b.t == t && b.mix == x.burnOf && b.left > 0 }) {
		return
	}
	n := len(s.burns)
	s.ignite(f.by, t, x.burn, at)
	if len(s.burns) > n {
		s.burns[n].mix = x.burnOf
	}
}

// mixWard lets a ward a spot gave a player at a moment wait while they stay
// on another spot (Warm Blanket).
func (s *Server) mixWard(g *spot, p *player, at float64) {
	for _, m := range s.mixTable().With(g.family, g.skill) {
		if !m.WardWaits {
			continue
		}
		for _, on := range s.spots {
			if !s.mixable(m, g.cast(), on, at) || !on.area().Inside(p.pos, physics.HalfWidth) {
				continue
			}
			s.mixed(m, g.cast(), on, on.at, at)
			sec := g.skill.Spot.Ward.Seconds
			b := &blanket{who: p, on: on, seconds: sec, until: on.until + sec}
			s.mixes.blankets = append(keepIf(s.mixes.blankets, func(o *blanket) bool { return o.who != p }), b)
			p.wardUntil = b.until
			s.tellIn(p.in, nil, proto.Warded{Who: p.number, By: g.by.number, Left: p.ward, Until: p.wardUntil})
			return
		}
	}
}

// mixDash gives the ground of a dash as its blow hits: wider when it comes
// soon after another skill of the same keeper (One-Keeper Band), and as it
// was for any other.
func (s *Server) mixDash(p *player, b blow, area combat.Area) combat.Area {
	for _, m := range s.mixTable().With(b.family, b.skill) {
		start := b.lands - b.skill.Act.HitTime()
		if m.Wider == 0 || p.parts.didLast != m.ID || b.lands < p.parts.didAt || start-p.parts.didAt > m.Within {
			continue
		}
		p.parts.didLast = ""
		area.Width *= m.Wider
		s.mixed(m, castKey{p, b.family, b.n, b.lands}, nil, p.pos, b.lands)
		s.asMix(m, func() { s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+mixShown) })
		break
	}
	return area
}

// tickMixes moves the mixes on to now: the wards that wait, and what is
// remembered.
func (s *Server) tickMixes() {
	s.mixes.casts = keepIf(s.mixes.casts, func(c *mixCast) bool { return s.now-c.at < castKept })
	s.mixes.blankets = keepIf(s.mixes.blankets, func(b *blanket) bool {
		p := b.who
		switch {
		case !p.here || p.ward <= 0 || p.wardUntil != b.until:
			return false // used up, taken away, or another ward's now
		case s.now >= b.on.until:
			return false // the spot ran its time: the ward runs out as was told
		case p.in == b.on.in && slices.Contains(s.spots, b.on) && b.on.area().Inside(p.pos, physics.HalfWidth):
			return true
		}
		p.wardUntil = s.now + b.seconds
		s.tellIn(p.in, nil, proto.Warded{Who: p.number, Left: p.ward, Until: p.wardUntil})
		return false
	})
}
