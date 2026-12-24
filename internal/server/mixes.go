package server

import (
	"math"
	"slices"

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
//   - A cast is one however often it hits: the turns of a Spinning Top, an
//     Aftershock, the little balls of a split one and an arrow on its way
//     home are all of it, and each may be the one that mixes.
//   - The skill that goes through does all it does without the mix, but for
//     a shot that carries a mend: that harms no one.

// mixing is what the mixes keep on the server. None of it is saved.
type mixing struct {
	table    combat.Mixes // the mixes it plays by, nil for the built-in ones; tests set it
	now      string       // the mix whose Spots and Shots are being told
	casts    []*mixCast   // the casts that mixed lately
	blankets []*blanket
	straws   []*straw   // straw.go
	later    mixesLater // mixes_later.go (#469)
	herb     mixesHerb  // mixes_herb.go (#469)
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
	// kick is how high it throws who it hits (#469: Rocket Boot).
	kick float64
	// round is whom a spark of it that runs round a ring has hit, or it: each
	// once (#469: Ding-a-Zap). nil for a shot with none.
	round map[*thing]bool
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
	if !m.First.Is(g.family, g.skill) || m.Within > 0 || g.dark || g.in != k.by.in || at < g.from || at > g.until+m.Still+1e-9 ||
		!g.by.here || g.by.in != g.in || !m.Suits(g.skill.Spot.Friendly()) || k == g.cast() {
		return false
	}
	if m.Burn != nil || m.Longer > 0 {
		return true
	}
	c := s.mixCastOf(k)
	return (g.mixed == castKey{} || g.mixed == k) && (c == nil || c.spot == nil || c.spot == g)
}

// cast gives which use of a skill put a spot down.
func (g *spot) cast() castKey { return castKey{g.by, g.family, g.n, g.from} }

// cast gives which use of a skill a blow is of: every turn of a Spinning
// Top is of one.
func (b blow) cast(p *player) castKey {
	if b.turn > 0 {
		return castKey{p, b.family, b.n, b.first}
	}
	return castKey{p, b.family, b.n, b.lands}
}

// cast gives which use of a skill a shot is of.
func (f *shot) cast() castKey {
	if (f.mix.cast == castKey{}) {
		f.mix.cast = castKey{f.by, f.family, f.n, f.at}
	}
	return f.mix.cast
}

// mixArea gives the ground a spot has for a mix: its own, or for a Fuse as
// far as its spark runs.
func (s *Server) mixArea(g *spot) combat.Area {
	area := g.area()
	if e := g.skill.Spot.End; e != nil && e.Far {
		area.Length = s.fuseRuns(g)
	}
	return area
}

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
		if m.Burn == nil && m.Longer == 0 {
			c.spot, g.mixed = g, k
		}
	}
	if slices.Contains(c.told, m.ID) {
		return
	}
	c.told = append(c.told, m.ID)
	s.tellIn(k.by.in, nil, proto.Mixed{Mix: m.ID, Who: k.by.number, With: with.number, Pos: pos, At: at})
	s.foundMix(k.by, with, m.ID)
	s.lanternMixed(k.by, with) // the party's lantern (#485)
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
// once to every enemy on its ground, and on the ground of its end (a
// Fuse's burst). It gives how much that was, and who is to have it.
func (s *Server) useUp(g *spot, at float64) (left int, given map[*thing]bool) {
	left, given = g.left(), map[*thing]bool{}
	s.spots = slices.DeleteFunc(slices.Clone(s.spots), func(o *spot) bool { return o == g })
	for _, w := range s.parts.shown {
		if w.spot.ID == g.id && at < w.spot.Until {
			w.spot.Until = at
			s.tellIn(w.in, nil, proto.SpotEnded{ID: g.id, Why: proto.SpotUsed, At: at})
		}
	}
	area, end := s.mixArea(g), combat.Area{}
	if e := g.skill.Spot.End; e != nil && e.Harm > 0 && e.Wave == nil {
		end = s.endArea(g)
	}
	for _, t := range s.things {
		if s.mayHurt(g.by, t, at) && (s.inside(t.in, area, t.pos, t.girth) || end.Radius > 0 && s.inside(t.in, end, t.pos, t.girth)) {
			given[t] = true
		}
	}
	return left, given
}

// giveLeft takes from those who stood on a used up spot what was left in
// it, and does after to each it does not beat.
func (s *Server) giveLeft(by *player, given map[*thing]bool, left int, at float64, after func(*thing)) {
	for _, t := range slices.Clone(s.things) {
		switch {
		case !given[t]:
		case left > 0 && s.hurtBy(by, t, left, at, proto.CauseSpot):
			s.defeat(t, at)
		case after != nil:
			after(t)
		}
	}
}

// mixBlow lets a blow that has hit go through what lies on its ground
// (fight.go's hit). Shots mix as they fly (mixShot).
func (s *Server) mixBlow(p *player, b blow) {
	if s.kickBlow(p, b) {
		return // #469: a Twist's boot, that is no shot
	}
	if s.mixLater(p, b) {
		return // #469: mixes_later.go
	}
	if area, ok := s.blowGround(p, b); ok && s.mixOn(b.cast(p), b.skill, area, b.lands) {
		return
	}
	// What a later skill of the same keeper may go with, unless it has
	// mixed: one cast mixes once.
	for _, m := range s.mixTable() {
		if m.Within > 0 && m.First.Is(b.family, b.skill) && !p.down {
			p.parts.didLast, p.parts.didAt = m.ID, b.lands
		}
	}
}

// mixOn lets some ground a cast's skill hits at a moment go through what
// lies there, and says whether it mixed.
func (s *Server) mixOn(k castKey, skill *combat.Skill, area combat.Area, at float64) bool {
	for _, m := range s.mixTable().With(k.family, skill) {
		if m.Burst == nil && m.Wave == nil && m.Roll == nil {
			continue
		}
		for _, g := range s.spots {
			if s.mixable(m, k, g, at) && area.Meets(s.mixArea(g)) {
				s.mixGround(m, k, g, at)
				return true
			}
		}
	}
	return false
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
	case k.Shape().Wide > 0: // The Whole Keep has a size of its own (#481)
		return combat.Area{Form: combat.Strip, At: p.pos, Length: b.reach, Width: k.Shape().Wide, Facing: b.yaw}, true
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
	area := s.mixArea(g)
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
		s.giveLeft(g.by, given, left, at, func(t *thing) { also(t, at) })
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
	k := f.cast()
	if len(s.spots)+len(s.mixes.later.rings) == 0 || !f.by.here || f.by.in != f.in {
		return false
	}
	ms := s.mixTable().With(f.family, f.skill)
	sh := f.skill.Shot
	at := f.at + f.gone/sh.Speed
	feet := f.pos
	feet[1] -= shotRise
	for _, m := range ms {
		for _, g := range s.mixGrounds(m) {
			if !s.mixable(m, k, g, at) || !s.shotOver(m, g, feet, sh.Width) {
				continue
			}
			switch {
			case m.Burn != nil:
				if f.mix.burnOf == m.ID {
					continue
				}
				small := combat.Stronger(&combat.Skill{Burn: m.Burn}, s.gearStats(f.by).Damage)
				f.mix.burn, f.mix.burnOf = s.levelled(f.by, small, f.family).Burn, m.ID
				s.mixed(m, k, g, f.pos, at)
				s.retell(f, m, at)
			case m.Follow:
				s.mixed(m, k, g, f.pos, at)
				f.mix.left, f.mix.given = s.useUp(g, at)
				f.mix.by = g.by
				s.retell(f, m, at)
				s.giveLeft(g.by, f.mix.given, f.mix.left, at, nil)
			case m.Kick != nil:
				s.kickOn(m, k, g, f, at) // #469: Rocket Boot (weapon_crossbow.go)
			case m.Round != nil:
				if f.mix.round == nil {
					s.runRound(m, g, f, at) // #469: Ding-a-Zap
				}
			case m.Mend > 0:
				if s.carries(f, m, g, at) {
					return true
				}
				continue
			default:
				s.mixGround(m, k, g, at)
			}
			break // one spot by this mix; it may still go with another mix
		}
	}
	return false
}

// retell tells a shot's world that it goes on as a mix's: the same shot,
// from where it is. One on its way home still is (#481: Boomerangs).
func (s *Server) retell(f *shot, m *combat.Mix, at float64) {
	f.said.From, f.said.At, f.said.Range, f.said.Mix = f.pos, at, max(shotStep, f.farthest()-f.gone), m.ID
	f.said.Dir, f.said.Speed = f.dir, f.skill.Shot.Speed
	f.turn = nil
	s.tellIn(f.in, nil, f.said)
	if f.home != nil {
		dir, d := toward(f.pos, chest(f.by.pos))
		f.turn = &proto.ShotTurned{ID: f.id, How: proto.ShotReturns, Pos: f.pos, Dir: dir, Speed: f.said.Speed, Range: d, At: at}
		s.tellIn(f.in, nil, *f.turn)
	}
}

// carryAssist gives how far a shot turns to a hurt friend ahead, in
// radians: a little more than half of what is between two arrows of its
// fan, so that one of them always turns and the others stay as they are,
// in a Fan of Five too.
func carryAssist(sh *combat.Shot) float64 { return sh.Spread/2 + 0.5*math.Pi/180 }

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
	o := &shot{id: f.id, in: f.in, by: f.by, skill: k, family: f.family, n: f.n, from: f.pos, dir: dir, pos: f.pos, at: at, last: at, said: f.said, drawn: f.drawn, step: f.step, mix: shotMix{cast: f.mix.cast}}
	o.said.Mends, o.said.Twist = true, 0 // it flies as no Twist's arrow now
	s.retell(o, m, at)
	s.parts.flights = append(s.parts.flights, o)
	return true
}

// hurtAhead gives the way to the hurt friend most nearly ahead of a shot,
// within reach blocks and with no solid block between, and whether there is
// one.
func (s *Server) hurtAhead(f *shot, reach float64) (out [3]float64, ok bool) {
	best := carryAssist(f.skill.Shot)
	flatWay := math.Hypot(f.dir[0], f.dir[2])
	var hurt [][3]float64
	for _, o := range s.players {
		if f.hurtFriend(o) {
			hurt = append(hurt, chest(o.pos))
		}
	}
	if f.in == proto.Grounds && s.spar == nil {
		for _, o := range s.mixes.straws {
			hurt = append(hurt, chest(o.said.Pos)) // a friend to try it on
		}
	}
	for _, to := range hurt {
		dir, d := toward(f.pos, to)
		along := math.Hypot(dir[0], dir[2])
		if d > reach || along < 1e-9 || flatWay < 1e-9 {
			continue
		}
		angle := math.Acos(max(-1, min(1, (dir[0]*f.dir[0]+dir[2]*f.dir[2])/along/flatWay)))
		if angle > best {
			continue
		}
		if _, _, blocked := solidBetween(s.blocksOf(f.in), f.pos, to); !blocked {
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
	if x.kick > 0 {
		s.toss(t, x.kick, at)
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
			if on.on != nil && on.on != p { // a glow given to a keeper is theirs alone (#482)
				continue
			}
			if !s.mixable(m, g.cast(), on, at) || !s.inside(p.in, on.area(), p.pos, physics.HalfWidth) {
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
		if m.Wider == 0 || p.parts.didLast != m.ID || start < p.parts.didAt-1e-9 || start-p.parts.didAt > m.Within {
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
	s.tickMixesLater() // #469
	s.mixes.casts = keepIf(s.mixes.casts, func(c *mixCast) bool { return s.now-c.at < castKept })
	s.mixes.blankets = keepIf(s.mixes.blankets, func(b *blanket) bool {
		p := b.who
		switch {
		case !p.here || p.ward <= 0 || p.wardUntil != b.until:
			return false // used up, taken away, or another ward's now
		case s.now >= b.on.until && !b.on.dark:
			return false // the spot ran its time: the ward runs out as was told
		case p.in == b.on.in && slices.Contains(s.spots, b.on) && s.inside(p.in, b.on.area(), p.pos, physics.HalfWidth):
			return true
		}
		p.wardUntil = s.now + b.seconds
		if p.parts.ward.by != nil {
			p.parts.ward.until = p.wardUntil // what it does at its end waits too (#482)
		}
		s.tellIn(p.in, nil, proto.Warded{Who: p.number, Left: p.ward, Until: p.wardUntil})
		return false
	})
}
