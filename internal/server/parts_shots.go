package server

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The shots of #480: a keeper's that hops, returns, sticks or mends, and
// an enemy's thrown one that is stopped, turned back or caught.

// home is a shot on its way back to its user: it flies through
// everything, and takes harm from each enemy at most most times, counted
// with the others called home by the same Recall.
type home struct {
	hits map[*thing]int
	most int
}

// mark is where a shot stuck (combat.Stick): in a creature, or in the
// ground or a wall.
type mark struct {
	shot        *shot // the one that stuck
	in          int
	by          *player
	at          [3]float64
	on          *thing
	from, until float64
}

// homeNear is how near its user a shot is home, in blocks, and homeMost
// how far it flies after a user who runs from it.
const (
	homeNear = 0.5
	homeMost = 100.0
)

// chest gives the middle of a body whose feet are at pos: where shots fly.
func chest(pos [3]float64) [3]float64 { return [3]float64{pos[0], pos[1] + shotRise, pos[2]} }

// toward gives the unit vector from one place to another, and how far it
// is.
func toward(from, to [3]float64) (dir [3]float64, d float64) {
	for i := range dir {
		dir[i] = to[i] - from[i]
	}
	d = math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	if d < 1e-9 {
		return [3]float64{1, 0, 0}, 0
	}
	for i := range dir {
		dir[i] /= d
	}
	return dir, d
}

// startShot makes a shot of a player's skill from a place, that flies the
// way dir says at most reach blocks, and tells its world. It does not put
// it with the others: one that starts while they fly waits in flights.
func (s *Server) startShot(p *player, in int, k *combat.Skill, f progress.Type, n int, from, dir [3]float64, reach, when float64) *shot {
	o := &shot{in: in, by: p, skill: k, family: f, n: n, from: from, dir: dir, pos: from, at: when, last: when, step: p.q.key}
	s.tellShot(o, reach)
	return o
}

// tellShot gives a shot that starts its number, and tells its world.
func (s *Server) tellShot(f *shot, reach float64) {
	sh := f.skill.Shot
	s.lastID++
	f.id = s.lastID
	f.said = proto.Shot{ID: f.id, Who: f.by.number, Family: f.family, Skill: f.n, From: f.from, Dir: f.dir, Speed: sh.Speed, Range: reach, At: f.at,
		Mends: sh.Mend > 0, Width: sh.Width, Twist: twistLook(f.skill)}
	s.tellIn(f.in, nil, f.said)
}

// turnShot makes a shot go on another way from where it is, as a skill k,
// and tells its world how it turned and from which creature. The shot
// that goes on waits in flights.
func (s *Server) turnShot(f *shot, how int, t *thing, k *combat.Skill, dir [3]float64, reach, when float64) *shot {
	o := &shot{id: f.id, in: f.in, by: f.by, skill: k, family: f.family, n: f.n, from: f.pos, dir: dir, pos: f.pos, at: when, last: when, said: f.said, mix: f.mix, step: f.step}
	o.turn = &proto.ShotTurned{ID: f.id, How: how, Pos: f.pos, Dir: dir, Speed: k.Shot.Speed, Range: reach, At: when}
	if t != nil {
		o.turn.Thing = t.id
	}
	s.tellIn(f.in, nil, *o.turn)
	s.parts.flights = append(s.parts.flights, o)
	return o
}

// afterShot is what a shot does where it stopped: it hops to the next
// enemy, turns home, or sticks. It says whether it was one of these, and
// told its world so.
func (s *Server) afterShot(f *shot) bool {
	sh := f.skill.Shot
	if f.home != nil {
		return false
	}
	when := min(s.now, f.at+f.gone/sh.Speed)
	if sh.Trail != nil {
		s.leaveTrail(f, when) // #481: Light Path
	}
	switch {
	case s.ownStops(f, when):
		return true // #469
	case sh.Trap != nil:
		s.parcelAt(f.by, f.in, f.skill, f.family, f.n, sh.Trap, f.ground(s, fallsFar), math.Atan2(f.dir[2], f.dir[0]), when) // #469
		return false
	case sh.Bounces > 0:
		return s.bounce(f, when) // #481: Ricochet
	case sh.Hops != nil && f.on != nil:
		return s.hop(f, when)
	case sh.Returns:
		k := *f.skill
		c := *sh
		k.Shot = &c
		return s.turnHome(f, &k, when, &home{hits: map[*thing]int{}, most: 1})
	case sh.Sticks != nil:
		m := &mark{shot: f, in: f.in, by: f.by, at: f.pos, on: f.on, from: when, until: when + sh.Sticks.Seconds}
		s.parts.marks = append(s.parts.marks, m)
		s.tellIn(f.in, nil, m.stuck())
		// The oldest goes when there are too many.
		more := -sh.Sticks.Most
		for _, m := range s.parts.marks {
			if m.by == f.by {
				more++
			}
		}
		s.parts.marks = keepIf(s.parts.marks, func(m *mark) bool {
			if m.by == f.by && more > 0 {
				more--
				s.unmark(m)
				return false
			}
			return true
		})
		return true
	}
	return false
}

// hop sends a shot on from the enemy it hit to the nearest one it has not
// hit within its reach, with no solid block between, and says whether
// there was one.
func (s *Server) hop(f *shot, when float64) bool {
	h := f.skill.Shot.Hops
	hit := append(slices.Clone(f.hit), f.on)
	if len(hit) > h.Count {
		return false
	}
	var next *thing
	for _, t := range s.things {
		if t.in != f.in || slices.Contains(hit, t) || !s.mayHurt(f.by, t, when) || offBody(f.pos, t) > h.Reach+t.girth ||
			next != nil && offBody(f.pos, t) >= offBody(f.pos, next) {
			continue
		}
		if _, _, blocked := solidBetween(s.blocksOf(f.in), f.pos, chest(t.pos)); !blocked {
			next = t
		}
	}
	if next == nil {
		return false
	}
	k := *f.skill
	c := *k.Shot
	dir, d := toward(f.pos, chest(next.pos))
	c.Range = max(h.Reach, d) + next.girth + 1
	k.Shot = &c
	s.turnShot(f, proto.ShotHops, f.on, &k, dir, c.Range, when).hit = hit
	return true
}

// turnHome starts a shot's way back to its user from where it is, as a
// skill k, and says whether there is a way to go.
func (s *Server) turnHome(f *shot, k *combat.Skill, when float64, h *home) bool {
	dir, d := toward(f.pos, chest(f.by.pos))
	if d <= homeNear || f.by.in != f.in {
		return false
	}
	s.turnShot(f, proto.ShotReturns, f.on, k, dir, d, when).home = h
	return true
}

// flyHome moves a shot on its way back to where its user is now, and says
// whether it stopped: with its user, or because they left.
func (s *Server) flyHome(f *shot) bool {
	sh := f.skill.Shot
	left := (s.now - f.last) * sh.Speed
	f.last = s.now
	for left > 0 {
		if !f.by.here || f.by.in != f.in || f.gone > homeMost {
			return s.endShot(f)
		}
		dir, d := toward(f.pos, chest(f.by.pos))
		if d <= homeNear {
			s.tellIn(f.in, nil, proto.ShotTurned{ID: f.id, How: proto.ShotCaught, Pos: f.pos, At: s.now})
			return true
		}
		f.dir = dir
		if s.mixShot(f) {
			return true // it went on as another (#484)
		}
		step := min(left, shotStep, d)
		from, to, gone := f.pos, f.pos, f.gone
		for i := range to {
			to[i] += dir[i] * step
		}
		left -= step
		f.gone += step
		f.pos = to
		s.shotProps(f, from, to)
		for _, m := range s.pierced(f, from, to, gone, 0, false) {
			if f.home.hits[m.t] < f.home.most {
				f.home.hits[m.t]++
				s.shotHurts(f, m.t, gone+step*m.at)
			}
		}
	}
	return false
}

// holdMark keeps a mark with the creature it stuck in, and says whether it
// is still there. It stays on the ground where a creature that is gone
// stood.
func (s *Server) holdMark(m *mark) bool {
	if m.on != nil {
		if s.has(m.on) {
			m.at = chest(m.on.pos)
		} else {
			m.on = nil
		}
	}
	return m.until > s.now
}

// recall calls every mark of a player home through what is in the way
// (combat.Recall).
func (s *Server) recall(p *player, b blow) {
	rc := b.skill.Recall
	k := *b.skill
	k.Shot = &combat.Shot{Speed: rc.Speed, Width: rc.Width, Range: homeMost}
	h := &home{hits: map[*thing]int{}, most: rc.MostHits}
	s.parts.marks = keepIf(s.parts.marks, func(m *mark) bool {
		if m.by != p || m.in != p.in {
			return true
		}
		f := *m.shot
		f.pos, f.on, f.family, f.n = m.at, m.on, b.family, b.n
		if !s.turnHome(&f, &k, b.lands, h) {
			s.unmark(m)
		}
		return false
	})
	s.takeFlights()
}

// takeFlights puts the shots that started while the others flew with them.
func (s *Server) takeFlights() {
	s.shots = append(s.shots, s.parts.flights...)
	s.parts.flights = nil
}

// hurtFriend says whether a shot that mends may mend a player: a friend
// who is up in its world and not whole. A lid with a cup is for its guest only.
func (f *shot) hurtFriend(o *player) bool {
	return o != f.by && (f.guest == nil || f.guest == o) && o.here && o.in == f.in && !o.down && o.health < o.most()
}

// leanToFriend is lean for a shot that mends: to the hurt friend nearest the
// reticle's line within assist and its range.
func (s *Server) leanToFriend(p *player, b blow, way [3]float64, assist float64) [3]float64 {
	f, from := &shot{in: p.in, by: p}, chest(p.pos)
	out, best := way, assist
	for _, o := range s.players {
		dir, d := toward(from, chest(o.pos))
		if !f.hurtFriend(o) || d > b.skill.Shot.Range || d < aimLeast {
			continue
		}
		if off := combat.OffWay(way, dir); off <= best {
			out, best = dir, off
		}
	}
	return out
}

// flyMend moves a shot that mends on to now: it heals the first hurt
// friend it meets, touches no enemy, and stops there, on a solid block or
// at its range.
func (s *Server) flyMend(f *shot) bool {
	sh := f.skill.Shot
	_, homing := combat.Own[combat.HearthMend](f.skill)
	var chosen *player
	if homing {
		if o := keeps[orbs](s).going[f]; o != nil {
			chosen = o.friend
		}
	}
	goes := min(sh.Range, (s.now-f.at)*sh.Speed)
	f.last = s.now
	for f.gone < goes {
		step := min(goes-f.gone, shotStep)
		from, to := f.pos, f.pos
		for i := range to {
			to[i] += f.dir[i] * step
		}
		blockHit, blockAt, blocked := s.stopsShot(f.in, from, to)
		var friend *player
		first := 2.0
		for _, o := range s.players {
			if homing && o != chosen {
				continue
			}
			body := &thing{pos: o.pos, girth: physics.HalfWidth}
			if at, ok := shotMeets(from, to, body, sh.Width); ok && at < first && f.hurtFriend(o) && s.mayHelp(f.by, o) {
				// The widened collision body can reach around a corner.
				if homing && !s.clear(f.in, along(from, f.dir, at*step), chest(o.pos)) {
					continue
				}
				friend, first = o, at
			}
		}
		f.gone += step
		f.pos = to
		switch {
		case friend != nil && (!blocked || first < blockAt):
			s.mend(friend, f.by, sh.Mend)
			f.ends(proto.HitKeeper, friend.number, world.Air)
			return s.endShot(f)
		case blocked:
			f.pos = blockHit
			f.ends(proto.HitBlock, 0, blockFrom(s.blocksOf(f.in), blockHit, f.dir))
			return s.endShot(f)
		}
	}
	return f.gone >= sh.Range && s.endShot(f)
}

// meetLobs follows every shot the enemies have thrown (an attack with a
// Lob: Mud Lob, Thorn Lob, the Watering Can Splash) from the last Tick to
// now, along the ground from the thrower to where it lands, and lets what
// keepers put in its way meet it. It runs before the creatures' turn, so
// a shot met now does not land now.
func (s *Server) meetLobs() {
	for _, t := range slices.Clone(s.things) {
		b := t.brain
		if b == nil || !b.winding() || b.attack.Lob <= 0 {
			continue
		}
		thrown, lands := b.start+b.attack.WindUp, b.hitAt()
		if s.now < thrown {
			continue
		}
		from, to := max(s.parts.at, thrown), min(s.now, lands)
		for i := -1; i < len(b.more) && b.attack != nil; i++ {
			area := b.area
			if i >= 0 {
				area = b.more[i]
			}
			if area.Form == noGround {
				continue
			}
			steps := int(math.Ceil(flat(area.At, b.from)*(to-from)/max(1e-9, lands-thrown)/shotStep)) + 1
			for k := 0; k <= steps; k++ {
				at := from + (to-from)*float64(k)/float64(steps)
				share := 1.0
				if lands > thrown {
					share = (at - thrown) / (lands - thrown)
				}
				pos := area.At
				for j := range pos {
					pos[j] = b.from[j] + (area.At[j]-b.from[j])*share
				}
				if c, ok := s.meetsLob(t, pos, at, at == thrown); ok {
					s.lobMet(t, i, pos, at, c)
					break
				}
			}
		}
	}
}

// noGround is the form of an attack's ground whose shot never lands: it
// holds nothing (combat.Area.Inside).
const noGround = -1

// catcher is what met a thrown shot, and whose it is.
type catcher struct {
	by     *player
	shots  *combat.Shots
	family progress.Type
	n      int
}

// meetsLob gives what meets a thrown shot of a creature at a place and a
// moment: a raised thing, a spot, a raised shield or a parry; or as it is
// thrown a spot whose enemies cannot throw.
func (s *Server) meetsLob(t *thing, pos [3]float64, at float64, throwing bool) (catcher, bool) {
	drops := &combat.Shots{Does: combat.ShotStop}
	for _, o := range s.parts.solids {
		if o.in == t.in && o.shots != combat.PassAll && at >= o.from && at < o.until && o.area.Inside(pos, 0) {
			return catcher{by: o.by, shots: drops}, true
		}
	}
	for _, g := range s.spots {
		sp := g.skill.Spot
		if g.in != t.in || at < g.from || at > g.until {
			continue
		}
		if throwing && sp.NoThrow && s.inside(t.in, g.area(), t.pos, t.girth) {
			return catcher{by: g.by, shots: drops}, true
		}
		if sp.Shots != nil && g.area().Inside(pos, 0) {
			return catcher{g.by, sp.Shots, g.family, g.n}, true
		}
	}
	for _, p := range s.players {
		if g := p.guard; g != nil && g.Shots != nil && p.here && p.in == t.in && !p.down && at >= p.guardFrom && at < p.guardUntil && p.fronts(t, pos, g.Arc, combat.GuardShots) {
			return catcher{p, g.Shots, p.char.Hand, 0}, true
		}
	}
	for _, y := range s.parts.parries {
		p := y.by
		if y.in == t.in && p.here && p.in == t.in && !p.down && at >= y.from && at < y.until && p.fronts(t, pos, y.def.Arc, y.def.Radius) {
			return catcher{p, &y.def.Shots, y.family, y.n}, true
		}
	}
	return catcher{}, false
}

// fronts says whether a creature's thrown shot at a place is within reach
// blocks of a player and comes from their front: from a creature that
// stands within arc of the way they face, as a raised shield judges a hit
// (guarded).
func (p *player) fronts(t *thing, pos [3]float64, arc, reach float64) bool {
	off := math.Abs(math.Remainder(math.Atan2(t.pos[2]-p.pos[2], t.pos[0]-p.pos[0])-p.yaw, 2*math.Pi))
	return off <= arc/2+1e-9 && (combat.Area{Form: combat.Circle, At: p.pos, Radius: reach}).Inside(pos, 0)
}

// lobMet ends one thrown shot of a creature's attack, the one onto its
// i-th further ground (-1 its first), where something met it. When it was
// the last, the attack is over and its ground fades (Cancelled).
func (s *Server) lobMet(t *thing, i int, pos [3]float64, at float64, c catcher) {
	b := t.brain
	area := &b.area
	if i >= 0 {
		area = &b.more[i]
	}
	by := 0 // the Old Keeper's shield belongs to nobody
	if c.by != nil {
		by = c.by.number
	}
	s.tellThing(t, proto.LobStopped{Thing: t.id, By: by, Back: c.shots.Does == combat.ShotTurn, Pos: chest(pos), At: at, Ground: area.At})
	left := 0
	for _, a := range append([]combat.Area{b.area}, b.more...) {
		if a.Form != noGround {
			left++
		}
	}
	if left == 1 {
		s.giveUp(t, at, b.recoverAt()+t.cooldown(b.attack))
	} else {
		// A keeper it would have hit did not dodge it.
		b.in = keepIf(b.in, func(p *player) bool { return !s.inside(p.in, *area, p.pos, physics.HalfWidth) })
		area.Form = noGround
	}
	switch c.shots.Does {
	case combat.ShotTurn:
		dir, _ := toward(chest(pos), chest(t.pos))
		s.throwShot(c, dir, chest(pos), at, c.shots.Harm)
	case combat.ShotCatch:
		if w := c.shots.Ward; w != nil {
			s.giveWard(s.nearestFriend(c.by), c.by, w, at)
			return
		}
		k := &c.by.parts
		k.caught, k.caughtHarm = min(c.shots.Most, k.caught+1), c.shots.Harm
		s.status(c.by, proto.StatusKeeps, c.by.number, float64(k.caught), 0)
	}
}

// The flight of a thrown shot that a keeper sends on, as the keepers' own
// shots fly.
const (
	sentSpeed = 30.0
	sentRange = 24.0
)

// throwShot sends an enemy's shot on as a keeper's.
func (s *Server) throwShot(c catcher, dir, from [3]float64, at float64, harm int) {
	k := &combat.Skill{Harm: harm, Shot: &combat.Shot{Speed: sentSpeed, Range: sentRange, Width: 1}}
	s.shots = append(s.shots, s.startShot(c.by, c.by.in, k, c.family, c.n, from, dir, sentRange, at))
}

// loose throws every shot a player caught with their basic attack: each at
// the next nearest enemy in range, or the way the blow faces.
func (s *Server) loose(p *player, b blow) {
	n := p.parts.caught
	p.parts.caught = 0
	if n == 0 {
		return
	}
	s.status(p, proto.StatusKeeps, p.number, 0, 0)
	var near []*thing
	for _, t := range s.things {
		if s.mayHurt(p, t, b.lands) && flat(t.pos, p.pos) <= sentRange {
			near = append(near, t)
		}
	}
	slices.SortStableFunc(near, func(a, b *thing) int { return cmp.Compare(flat(a.pos, p.pos), flat(b.pos, p.pos)) })
	for i := range n {
		dir := b.way(chest(p.pos))
		if len(near) > 0 {
			dir, _ = toward(chest(p.pos), chest(near[i%len(near)].pos))
		}
		s.throwShot(catcher{by: p, family: b.family, n: b.n}, dir, chest(p.pos), b.lands, p.parts.caughtHarm)
	}
}

// nearestFriend gives the player nearest another who is up in their world,
// or the player themself when they are alone.
func (s *Server) nearestFriend(p *player) *player {
	var best *player
	for _, o := range s.players {
		if o != p && o.here && o.in == p.in && !o.down && (best == nil || flat(o.pos, p.pos) < flat(best.pos, p.pos)) {
			best = o
		}
	}
	if best == nil {
		return p
	}
	return best
}
