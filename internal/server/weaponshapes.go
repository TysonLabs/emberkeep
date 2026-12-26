package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The shapes that two or more of the later weapons share (#469,
// docs/weapons.md, "Shapes"; the data is combat's weaponshapes.go).

// tag is a combat.Mark on a creature.
type tag struct {
	in     int
	by     *player
	on     *thing
	at     [3]float64 // where the creature is, or was
	def    *combat.Mark
	family progress.Type
	n      int
	look   int
	until  float64
	shown  int // its Spot
}

// pressed is what a skill's second press needs of its first.
type pressed struct {
	n     int // the skill's place, 0 for none
	from  [3]float64
	until float64
}

// pressLate is how much later than its time a second press may reach the
// server, in seconds.
const pressLate = 0.3

// secondPress gives the skill a second press does (combat.Again), or nil
// when there is none to do now. It is used up.
func (s *Server) secondPress(p *player, n int, k *combat.Skill) *combat.Skill {
	a := &p.parts.pressed
	if k == nil || k.Again == nil || a.n != n || s.now > a.until+pressLate {
		return nil
	}
	a.n = 0
	return k.Again.Skill
}

// goesTo gives a blow whose move goes to a place (combat.Move.To) with the
// way and the length that brings it there.
func (p *player) goesTo(b blow) blow {
	m := b.skill.Move
	if m == nil || m.To == "" {
		return b
	}
	to := b.point
	if m.To == combat.ToHome {
		to = p.parts.pressed.from
	}
	k := *b.skill
	k.Move, b.yaw = m.Toward(b.from, to, b.yaw)
	b.skill = &k
	return b
}

// letGo is a keeper who let go of a held skill's button: after its first
// hit it is over at once, and before that it hits once.
func (s *Server) letGo(p *player, n int) {
	var over []blow
	rest := p.blows[:0]
	for _, b := range p.blows {
		switch {
		case b.n != n || b.skill.Held == nil:
		case b.turn > 0:
			over = append(over, b)
			continue
		default:
			b.let = true
		}
		rest = append(rest, b)
	}
	p.blows = rest
	for _, b := range over {
		s.heldOver(p, b)
	}
}

// holdsAgain gives the next turn of a held skill, and whether there is one.
func (b blow) holdsAgain() (blow, bool) {
	h := b.skill.Held
	if b.let || b.turn+1 >= h.Turns() {
		return blow{}, false
	}
	b.turn++
	b.lands += h.Every
	return b, true
}

// heldTurn is one hit of a held skill: its circle or its fan is shown to
// everyone, and the first puts up what meets thrown shots.
func (s *Server) heldTurn(p *player, b blow) blow {
	h := b.skill.Held
	b.skill = b.skill.Grown(b.turn)
	if b.turn > 0 {
		b.yaw = p.yaw // it goes on the way its keeper faces now
	}
	area := combat.Area{Form: combat.Circle, At: p.pos, Radius: b.skill.Around}
	if f := b.skill.Fan; f != nil {
		area = combat.Area{Form: combat.Sector, At: p.pos, Radius: f.Reach, Arc: f.Arc, Facing: b.yaw}
	}
	s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+burstShown)
	if h.Shots != nil && b.turn == 0 {
		def := &combat.Parry{Shots: *h.Shots, Arc: 2 * math.Pi, Radius: max(b.skill.Around, area.Radius), Seconds: h.Every * float64(h.Turns())}
		s.putParry(p, b, def)
	}
	return b
}

// heldOver is a held skill's end.
func (s *Server) heldOver(p *player, b blow) {
	s.dropParry(p, b.n)
	for _, name := range b.skill.OwnNames() {
		if h := ownHooked[name].LetGo; h != nil {
			h(s, p, b)
		}
	}
}

// dropParry takes down the parries a keeper has up with a skill.
func (s *Server) dropParry(p *player, n int) {
	s.parts.parries = keepIf(s.parts.parries, func(y *parry) bool {
		gone := y.by == p && y.n == n
		if gone {
			s.endShown(y.id, s.now)
		}
		return !gone
	})
}

// placeOf gives the place of a skill in what a keeper holds: 0 for the
// basic attack.
func (s *Server) placeOf(p *player, k *combat.Skill) int {
	return slices.IndexFunc(s.weaponOf(p.char.Hand).Skills, func(o combat.Skill) bool { return o.ID == k.ID && k.ID != "" }) + 1
}

// touches does what a skill leaves on a creature its hit reached and did
// not beat, however it reached it: it stands still, wanders or is marked.
func (s *Server) touches(p *player, t *thing, k *combat.Skill, at float64) {
	if t.of != nil {
		if k.Stop > 0 || k.Wander > 0 {
			s.hinder(t, max(k.Stop, k.Wander), at) // #635
		}
		return
	}
	if t.brain == nil {
		return // the dummy
	}
	if k.Stop > 0 {
		s.stop(t, p, k.Stop, at)
	}
	if k.Wander > 0 && !t.steady() {
		s.interrupt(t, at)
		t.parts.wanderUntil = max(t.parts.wanderUntil, at+k.Wander)
		s.thingStatus(t, proto.StatusWander, p.number, 0, t.parts.wanderUntil)
	}
	if m := k.Mark; m != nil {
		g := &tag{in: t.in, by: p, on: t, at: t.pos, def: m, family: p.char.Hand, n: s.placeOf(p, k), look: twistLook(k), until: at + m.Seconds}
		e := areaSpot(p, g.family, g.n, g.look, combat.Area{Form: combat.Circle, At: t.pos, Radius: t.girth + tagWider}, at, g.until)
		e.Chase = t.id
		g.shown = s.tellSpot(t.in, p, e)
		s.parts.tags = append(s.parts.tags, g)
	}
	s.ownTouch(p, t, k, at)
}

// tagWider is how much wider than its creature a mark's ring is shown, in
// blocks.
const tagWider = 0.3

// stop makes a creature stand still for some seconds from a moment: it
// loses the attack it winds up and starts none. A steady one is slowed to
// combat.PinBoss instead, and goes on attacking.
func (s *Server) stop(t *thing, by *player, seconds, at float64) {
	if t.of != nil {
		s.hinder(t, seconds, at) // #635
		return
	}
	if t.brain == nil || at+seconds <= t.parts.stopUntil {
		return
	}
	if !t.steady() {
		s.interrupt(t, at)
	}
	t.parts.stopUntil = at + seconds
	if t.staggered(at) && t.parts.stopUntil <= t.poise.until {
		return // the hit that stops it broke its poise too: that holds it longer (#639)
	}
	s.thingStatus(t, proto.StatusHeld, by.number, 0, t.parts.stopUntil)
}

// stopped gives the share of its speed a creature that was made to stand
// still walks at.
func (s *Server) stopped(t *thing) float64 {
	switch {
	case s.now >= t.parts.stopUntil:
		return 1
	case t.steady():
		return combat.PinBoss
	}
	return 0
}

// setOff lets every mark of a keeper go off at a moment (sets_off).
func (s *Server) setOff(p *player, at float64) {
	for _, g := range s.parts.tags {
		if g.by == p {
			g.until = min(g.until, at)
		}
	}
}

// friendHit is a keeper's hit on a creature: it sets off the marks of
// others that wait for it.
func (s *Server) friendHit(p *player, t *thing, at float64) {
	for _, g := range s.parts.tags {
		if g.on == t && g.by != p && g.def.FriendHit {
			g.until = min(g.until, at)
		}
	}
}

// tickTags lets the marks whose time has come go off.
func (s *Server) tickTags() {
	var now []*tag
	s.parts.tags = keepIf(s.parts.tags, func(g *tag) bool {
		if s.has(g.on) {
			g.at = g.on.pos
		}
		if g.until > s.now {
			return true
		}
		now = append(now, g)
		return false
	})
	for _, g := range now {
		s.endShown(g.shown, g.until)
		s.goOff(g)
	}
}

// goOff is a mark that goes off: on its creature alone, or on every enemy
// round where it is, or was.
func (s *Server) goOff(g *tag) {
	m := g.def
	if !g.by.here || g.by.in != g.in {
		return
	}
	after := func(t *thing) {
		if m.Stop > 0 {
			s.stop(t, g.by, m.Stop, g.until)
		}
		if m.Knock > 0 {
			from := g.at
			if t == g.on {
				from = g.by.pos
			}
			s.shove(t, from, m.Knock)
		}
	}
	if m.Radius > 0 {
		area := combat.Area{Form: combat.Circle, At: g.at, Radius: m.Radius}
		s.showArea(g.in, g.by, g.family, g.n, g.look, area, g.until, g.until+burstShown)
		s.strikeArea(g.by, area, m.Harm, g.until, proto.CauseSpot, after)
		return
	}
	switch {
	case !s.has(g.on) || !s.mayHurt(g.by, g.on, g.until):
	case m.Harm > 0 && s.hurtBy(g.by, g.on, m.Harm, g.until, proto.CauseSpot):
		s.defeat(g.on, g.until)
	default:
		after(g.on)
	}
}

// skip starts a chain of circles (combat.Skips), the first now.
func (s *Server) skip(p *player, b blow) {
	from := p.pos
	if b.skill.Move != nil {
		from = b.from // its keeper goes along
	}
	s.skipOn(p, b, p.in, from, 1, map[*thing]bool{})
}

// hopsTo gives where on the ground a hop of a chain lands: up a step or down
// one, as high or deep as a blow still reaches.
func (s *Server) hopsTo(in int, at [3]float64, dx, dz float64) [3]float64 {
	return s.groundUnder(in, chest([3]float64{at[0] + dx, at[1], at[2] + dz}), shotRise+combat.Tall)
}

// skipOn lands the nth circle of a chain that was at a place, and lets the
// next one come.
func (s *Server) skipOn(p *player, b blow, in int, at [3]float64, n int, hit map[*thing]bool) {
	k := b.skill.Skips
	sin, cos := math.Sincos(b.yaw)
	next := s.hopsTo(in, at, cos*k.Apart, sin*k.Apart)
	if k.Seeks {
		var near *thing
		for _, t := range s.things {
			if s.mayHurt(p, t, b.lands) && !hit[t] && flat(t.pos, at) <= 2*k.Apart+t.girth && (near == nil || flat(t.pos, at) < flat(near.pos, at)) {
				near = t
			}
		}
		if near != nil {
			next = near.pos
			b.yaw = math.Atan2(next[2]-at[2], next[0]-at[0])
			hit[near] = true
		}
	}
	if _, _, blocked := solidBetween(s.blocksOf(in), chest(at), chest(next)); blocked {
		return
	}
	area := combat.Area{Form: combat.Circle, At: next, Radius: k.Radius}
	s.showArea(in, p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+burstShown)
	s.strikeArea(p, area, b.skill.Harm, b.lands, proto.CauseSpot, func(t *thing) {
		if b.skill.Knock > 0 {
			s.shove(t, next, b.skill.Knock)
		}
		s.moved(p, t, b.skill, b.lands)
	})
	if n >= k.Count {
		return
	}
	b.lands += k.Every
	s.parts.dues = append(s.parts.dues, due{by: p, at: b.lands, do: func() {
		if p.in == in && !p.down {
			s.skipOn(p, b, in, next, n+1, hit)
		}
	}})
}

// spotTouches does, once for each enemy inside a spot, what its skill
// leaves on those it hits: a toss, a push, a stop, a mark.
func (s *Server) spotTouches(g *spot, at float64) {
	k := g.skill
	if g.skill.Spot.Friendly() || !k.Touches() && k.Knock <= 0 && len(k.OwnNames()) == 0 {
		return
	}
	area := g.area()
	for _, t := range slices.Clone(s.things) {
		if !t.fair() || g.touched[t] || !s.mayHurt(g.by, t, at) || !s.inside(t.in, area, t.pos, t.girth) {
			continue
		}
		if g.touched == nil {
			g.touched = map[*thing]bool{}
		}
		g.touched[t] = true
		if k.Knock > 0 {
			s.shove(t, g.at, k.Knock)
		}
		if k.Toss > 0 {
			s.toss(t, k.Toss, at)
		}
		s.touches(g.by, t, k, at)
	}
}

// parcelAt leaves a parcel somewhere for a skill of a player's.
func (s *Server) parcelAt(p *player, in int, k *combat.Skill, f progress.Type, n int, def *combat.Trap, at [3]float64, yaw, when float64) {
	s.lastID++
	t := &trap{in: in, by: p, def: def}
	t.said = proto.Laid{ID: s.lastID, Who: p.number, What: proto.LaidTrap, Type: f, Skill: n, Twist: twistLook(k), Pos: at, Yaw: yaw,
		Size: parcel, Count: 1, From: when, Until: when + def.Seconds}
	s.parts.traps = append(s.parts.traps, t)
	s.tellIn(in, nil, t.said)
}

// burstParcel is a parcel with harm going off by the enemy that touched it.
func (s *Server) burstParcel(t *trap, first *thing) {
	area := combat.Area{Form: combat.Circle, At: t.said.Pos, Radius: t.def.Blast}
	after := func(o *thing) {
		if t.def.Knock > 0 {
			s.shove(o, area.At, t.def.Knock)
		}
		if t.def.Pin > 0 {
			s.pin(o, s.now+t.def.Pin)
		}
	}
	if t.def.Blast > 0 {
		s.showArea(t.in, t.by, t.said.Type, t.said.Skill, t.said.Twist, area, s.now, s.now+burstShown)
		s.strikeArea(t.by, area, t.def.Harm, s.now, proto.CauseSpot, after)
		return
	}
	if s.hurtBy(t.by, first, t.def.Harm, s.now, proto.CauseSpot) {
		s.defeat(first, s.now)
		return
	}
	after(first)
}

// fenceLong is about how long each straight piece of a ring is, in blocks.
const fenceLong = 1.6

// fence gives the straight walls that make a ring round a place
// (combat.Raise.Ring), as the ground of each.
func fence(r *combat.Raise, at [3]float64) (out []combat.Area) {
	n := max(6, int(math.Ceil(2*math.Pi*r.Radius/fenceLong)))
	wide := 2 * (r.Radius + r.Depth/2) * math.Tan(math.Pi/float64(n)) // they touch at the outside
	for i := range n {
		yaw := 2 * math.Pi * float64(i) / float64(n)
		sin, cos := math.Sincos(yaw)
		near := r.Radius - r.Depth/2
		out = append(out, combat.Area{Form: combat.Strip, At: [3]float64{at[0] + cos*near, at[1], at[2] + sin*near}, Length: r.Depth, Width: wide, Facing: yaw})
	}
	return out
}

// walking is what a wall that goes forward (combat.Walks) still has to do.
type walking struct {
	by     *player
	skill  *combat.Skill
	yaw    float64
	left   float64 // blocks to go
	last   float64 // when it was moved last
	told   float64 // and when it was last told of
	pushed map[*thing]bool
}

// walkSolids moves the walls that go forward on to now, and what stands
// before them with them.
func (s *Server) walkSolids() {
	for _, o := range s.parts.solids {
		w := o.walks
		if w == nil || s.now <= max(o.from, w.last) || w.left <= 0 {
			continue
		}
		def := w.skill.Raise.Walks
		step := min(w.left, def.Speed*(s.now-max(o.from, w.last)))
		w.last = s.now
		sin, cos := math.Sincos(w.yaw)
		mid := [3]float64{o.area.At[0] + cos*o.area.Length, o.area.At[1], o.area.At[2] + sin*o.area.Length}
		if _, _, blocked := solidBetween(s.blocksOf(o.in), chest(mid), chest([3]float64{mid[0] + cos*step, mid[1], mid[2] + sin*step})); blocked {
			w.left = 0
		} else {
			w.left -= step
			o.area.At[0] += cos * step
			o.area.At[2] += sin * step
			o.said.Pos[0] += cos * step
			o.said.Pos[2] += sin * step
		}
		var fresh, all []*thing
		for _, t := range s.things {
			if t.in == o.in && (!t.steady() || t.of != nil) && s.mayHurt(w.by, t, s.now) && s.inside(t.in, o.area, t.pos, t.girth) {
				all = append(all, t)
				if !w.pushed[t] {
					w.pushed[t] = true
					fresh = append(fresh, t)
				}
			}
		}
		for _, t := range fresh {
			if w.skill.Harm > 0 && s.hurtBy(w.by, t, w.skill.Harm, s.now, proto.CauseSpot) {
				s.defeat(t, s.now)
			} else {
				s.touches(w.by, t, w.skill, s.now)
			}
		}
		for _, t := range all {
			if !s.has(t) {
				continue
			}
			ahead := (t.pos[0]-o.area.At[0])*cos + (t.pos[2]-o.area.At[2])*sin
			s.shift(t, [3]float64{t.pos[0] + cos*(o.area.Length+t.girth+solidStep-ahead), t.pos[1], t.pos[2] + sin*(o.area.Length+t.girth+solidStep-ahead)})
		}
		if s.now-w.told >= spotToldEvery-1e-9 || w.left == 0 {
			w.told = s.now
			e := o.said
			s.tellIn(o.in, nil, e)
		}
	}
}

// pickup is a thing on the ground that a keeper takes by walking onto it:
// a bolt to use again, a gold button.
type pickup struct {
	in   int
	by   *player
	said proto.Laid
	may  func(*player) bool // who may take it; nil is anyone
	take func(*player)
}

// pickupNear is how near a keeper's middle takes a pickup, in blocks.
const pickupNear = 1.2

// leavePickup puts a pickup on the ground for some seconds, for a skill of
// a player's. take is done once, for the first keeper up who comes near
// and may have it. A weapon's own part calls it.
func (s *Server) leavePickup(p *player, k *combat.Skill, f progress.Type, n int, at [3]float64, when, seconds float64, may func(*player) bool, take func(*player)) {
	s.lastID++
	o := &pickup{in: p.in, by: p, may: may, take: take, said: proto.Laid{ID: s.lastID, Who: p.number, What: proto.LaidPickup, Type: f, Skill: n, Twist: twistLook(k),
		Pos: at, Size: [3]float64{0.6, 0.6, 0.6}, Count: 1, From: when, Until: when + seconds}}
	s.parts.pickups = append(s.parts.pickups, o)
	s.tellIn(o.in, nil, o.said)
}

func (s *Server) tickPickups() {
	s.parts.pickups = keepIf(s.parts.pickups, func(o *pickup) bool {
		if s.now >= o.said.Until {
			return false
		}
		for _, p := range s.players {
			if p.here && p.in == o.in && !p.down && s.now >= o.said.From && flat(p.pos, o.said.Pos) <= pickupNear &&
				math.Abs(p.pos[1]-o.said.Pos[1]) <= physics.Height && (o.may == nil || o.may(p)) {
				s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, By: p.number, At: s.now})
				o.take(p)
				return false
			}
		}
		return true
	})
}

// tickShapes moves these shapes on to now, with the shared parts.
func (s *Server) tickShapes() {
	s.walkSolids()
	s.tickTags()
	s.tickPickups()
	s.ownTick()
}

// dropShapes takes away what these shapes keep of a player who left.
func (s *Server) dropShapes(p *player) {
	ps := &s.parts
	ps.tags = keepIf(ps.tags, func(g *tag) bool { return g.by != p })
	ps.pickups = keepIf(ps.pickups, func(o *pickup) bool {
		if o.by == p {
			s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, At: s.now})
		}
		return o.by != p
	})
}
