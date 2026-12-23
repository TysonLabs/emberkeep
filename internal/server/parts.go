package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The shared skill parts of #480 on the server (docs/skills.md, "Shared
// parts"; the data is combat's parts.go). This file holds what they keep,
// their turn in each Tick, and the parts of spots, waves and stars; the
// others are in parts_shots.go, parts_states.go and parts_solids.go.
//
// Games are told of a part only where an event of today says it (a Spot, a
// Shot, a ThingMoved, a Cancelled); docs/skills.md lists what needs more.
// Protocol 29 has the messages for it (proto's fight.go), not sent yet.

// parts is what the shared parts keep on the server. None of it is saved.
type parts struct {
	waves   []*sweep
	dues    []due
	marks   []*mark
	parries []*parry
	solids  []*solid
	flights []*shot // shots that start while the shots fly: a hop, a way home
	at      float64 // the time the thrown shots of enemies were followed to
}

// keeperParts is what the shared parts keep of a keeper.
type keeperParts struct {
	haste, hasteUntil float64 // how many times their speed they run, until when
	hiddenUntil       float64 // enemies do not see them until then
	caught            int     // the thrown shots they keep, and the harm of each
	caughtHarm        int
	stars             [][3]float64 // Join the Stars: those down, of skill starsOf, until starsUntil
	starsOf           int
	starsUntil        float64
}

// thingParts is what the shared parts keep of a creature.
type thingParts struct {
	airFrom, airUntil, airHigh float64 // a toss: from when, until when, how high
	wanderUntil                float64
	// It is drowsy, at drowsy of its speed, until sleepFrom, and sleeps
	// from then until sleepUntil.
	sleepFrom, sleepUntil, drowsy float64
	beside                        []*player // who stands against it while it is drowsy or asleep
}

// due is something a player's skill does later.
type due struct {
	by *player
	at float64
	do func()
}

// sweep is a travelling shape on its way.
type sweep struct {
	in          int
	by          *player
	w           *combat.Wave
	harm        int
	cause       int // what its Hurt says: of a blow, or of the spot it ends
	knock, toss float64
	at          [3]float64
	yaw         float64
	start       float64
	front, far  float64 // how far its front is, and how far it goes
	hit         map[*thing]bool
}

// parry is a fan before a keeper that no enemy's thrown shot passes.
type parry struct {
	in          int
	by          *player
	def         *combat.Parry
	family      progress.Type
	n           int
	from, until float64
}

// tickParts moves the shared parts on to now, after the blows, the shots
// and the spots and before the creatures.
func (s *Server) tickParts() {
	ps := &s.parts
	var now []due
	ps.dues = keepIf(ps.dues, func(d due) bool {
		if d.at > s.now {
			return true
		}
		now = append(now, d)
		return false
	})
	for _, d := range now {
		d.do()
	}
	ps.waves = keepIf(ps.waves, s.moveWave)
	ps.marks = keepIf(ps.marks, s.holdMark)
	s.meetLobs()
	ps.parries = keepIf(ps.parries, func(y *parry) bool { return y.until > s.now })
	ps.solids = keepIf(ps.solids, func(o *solid) bool { return o.until > s.now })
	ps.at = s.now
}

// keepIf keeps the values of a slice that say so, in place.
func keepIf[T any](all []T, keep func(T) bool) []T {
	rest := all[:0]
	for _, v := range all {
		if keep(v) {
			rest = append(rest, v)
		}
	}
	clear(all[len(rest):])
	return rest
}

// dropParts takes away everything the shared parts keep of a player who
// left.
func (s *Server) dropParts(p *player) {
	ps := &s.parts
	ps.waves = keepIf(ps.waves, func(w *sweep) bool { return w.by != p })
	ps.dues = keepIf(ps.dues, func(d due) bool { return d.by != p })
	ps.marks = keepIf(ps.marks, func(m *mark) bool { return m.by != p })
	ps.parries = keepIf(ps.parries, func(y *parry) bool { return y.by != p })
	ps.solids = keepIf(ps.solids, func(o *solid) bool { return o.by != p })
	p.parts = keeperParts{}
}

// hitPart does the hit of a blow whose skill is one of the parts that are
// a whole skill, and says whether it was one.
func (s *Server) hitPart(p *player, b blow) bool {
	k := b.skill
	switch {
	case k.Wave != nil:
		s.sendWave(p, b.family, b.n, k.Wave, k.Harm, proto.CauseBlow, k.Knock, k.Toss, p.pos, b.yaw, b.lands)
	case k.Parry != nil:
		s.parts.parries = append(s.parts.parries, &parry{in: p.in, by: p, def: k.Parry, family: b.family, n: b.n, from: b.lands, until: b.lands + k.Parry.Seconds})
	case k.Raise != nil:
		s.raiseSolid(p, b)
	case k.Stars != nil:
		s.putStar(p, b)
	case k.Recall != nil:
		s.recall(p, b)
	default:
		return false
	}
	return true
}

// strikeArea takes harm from every enemy a player may hurt on some ground
// at a moment, for a cause (proto.CauseBlow and the others), and does after
// to each it does not beat.
func (s *Server) strikeArea(p *player, area combat.Area, harm int, at float64, cause int, after func(*thing)) {
	var beaten, left []*thing
	for _, t := range s.things {
		switch {
		case !s.mayHurt(p, t, at) || !area.Inside(t.pos, t.girth):
		case harm > 0 && s.hurtBy(p, t, harm, at, cause):
			beaten = append(beaten, t)
		default:
			left = append(left, t)
		}
	}
	if after != nil {
		for _, t := range left {
			after(t)
		}
	}
	for _, t := range beaten {
		s.defeat(t, at)
	}
}

// showArea tells a world of the ground of a player's skill that does
// nothing more by itself, as a Spot with Patch.
func (s *Server) showArea(in int, p *player, f progress.Type, n int, a combat.Area, from, until float64) {
	e := proto.Spot{Who: p.number, Family: f, Skill: n, At: a.At, Radius: a.Radius, From: from, Until: until, Patch: true, Twist: twistLook(s.held(p).Pick(n))}
	if a.Form == combat.Strip {
		e.Length, e.Width, e.Yaw, e.Radius = a.Length, a.Width, a.Facing, 0
	}
	s.lastID++
	e.ID = s.lastID
	s.tellIn(in, nil, e)
}

// moveSpot moves a spot that follows (combat.Follow) on to a moment: to
// its user while they are up in its world, towards the nearest enemy, or
// on along its way until a solid block.
func (s *Server) moveSpot(g *spot, to float64) {
	f := g.skill.Spot.Follow
	dt := to - max(g.moved, g.from)
	g.moved = to
	if f == nil {
		return
	}
	switch f.Who {
	case combat.FollowUser:
		if g.by.here && g.by.in == g.in && !g.by.down {
			g.at = g.by.pos
		}
		return
	case combat.FollowEnemy:
		var near *thing
		for _, t := range s.things {
			if s.mayHurt(g.by, t, to) && (near == nil || flat(t.pos, g.at) < flat(near.pos, g.at)) {
				near = t
			}
		}
		if near == nil || !(dt > 0) {
			return
		}
		if d := flat(near.pos, g.at); d > 1e-9 {
			k := min(1, f.Speed*dt/d)
			s.slideSpot(g, (near.pos[0]-g.at[0])*k, (near.pos[2]-g.at[2])*k)
		}
	case combat.FollowWay:
		if dt > 0 {
			sin, cos := math.Sincos(g.way)
			s.slideSpot(g, cos*f.Speed*dt, sin*f.Speed*dt)
		}
	}
}

// slideSpot moves a spot along the ground, unless a solid block is in the
// way at the height of a body's middle.
func (s *Server) slideSpot(g *spot, dx, dz float64) {
	from := [3]float64{g.at[0], g.at[1] + shotRise, g.at[2]}
	to := [3]float64{from[0] + dx, from[1], from[2] + dz}
	if _, _, blocked := solidBetween(s.blocksOf(g.in), from, to); !blocked {
		g.at[0], g.at[2] = to[0], to[2]
	}
}

// endSpot is what a spot does as it ends (combat.End): a heal, a harm, or
// a ring that travels out.
func (s *Server) endSpot(g *spot) {
	e := g.skill.Spot.End
	if e == nil {
		return
	}
	if e.Wave != nil {
		s.sendWave(g.by, g.family, g.n, e.Wave, e.Harm, proto.CauseSpot, e.Knock, 0, g.at, g.yaw, g.until)
		return
	}
	area := g.area()
	if e.Radius > 0 {
		area = combat.Area{Form: combat.Circle, At: g.at, Radius: e.Radius}
	}
	if e.Heal > 0 {
		for _, o := range s.players {
			if o.here && o.in == g.in && !o.down && area.Inside(o.pos, physics.HalfWidth) {
				s.mend(o, g.by, e.Heal)
			}
		}
		return // each heal is told by its Mended
	}
	s.showArea(g.in, g.by, g.family, g.n, area, g.until, g.until+burstShown)
	s.strikeArea(g.by, area, e.Harm, g.until, proto.CauseSpot, func(t *thing) {
		if e.Knock > 0 {
			s.shove(t, g.at, e.Knock)
		}
	})
}

// sendWave starts a travelling shape from a place, the way yaw faces. A
// strip goes no farther than the first solid block on its middle line.
// The whole ground it will pass is told at its start, as a Spot with
// Patch.
func (s *Server) sendWave(p *player, f progress.Type, n int, w *combat.Wave, harm, cause int, knock, toss float64, at [3]float64, yaw, when float64) {
	v := &sweep{in: p.in, by: p, w: w, harm: harm, cause: cause, knock: knock, toss: toss, at: at, yaw: yaw, start: when, front: w.From, far: w.Far(), hit: map[*thing]bool{}}
	area := combat.Area{Form: combat.Circle, At: at, Radius: w.To}
	if !w.Ring() {
		sin, cos := math.Sincos(yaw)
		from := [3]float64{at[0], at[1] + shotRise, at[2]}
		if _, share, blocked := solidBetween(s.blocksOf(p.in), from, [3]float64{from[0] + cos*v.far, from[1], from[2] + sin*v.far}); blocked {
			v.far *= share
		}
		area = combat.Area{Form: combat.Strip, At: at, Length: v.far, Width: w.Width, Facing: yaw}
	}
	if v.far-v.front < 0.1 {
		return // a wall right in front of it
	}
	s.showArea(p.in, p, f, n, area, when, when+(v.far-v.front)/w.Speed)
	s.parts.waves = append(s.parts.waves, v)
}

// moveWave moves a wave on to now, hits each enemy it passes once, and
// says whether it goes on.
func (s *Server) moveWave(v *sweep) bool {
	front := min(v.far, v.w.From+(s.now-v.start)*v.w.Speed)
	if front <= v.front {
		return true
	}
	area := v.w.Swept(v.at, v.yaw, v.front, front)
	v.front = front
	var beaten []*thing
	for _, t := range s.things {
		if t.in != v.in || v.hit[t] || !s.mayHurt(v.by, t, s.now) || !area.Inside(t.pos, t.girth) {
			continue
		}
		v.hit[t] = true
		if s.hurtBy(v.by, t, v.harm, s.now, v.cause) {
			beaten = append(beaten, t)
			continue
		}
		if v.knock > 0 {
			s.shove(t, v.pushFrom(t), v.knock)
		}
		if v.toss > 0 {
			s.toss(t, v.toss, s.now)
		}
	}
	for _, t := range beaten {
		s.defeat(t, s.now)
	}
	return front < v.far
}

// pushFrom gives the place a wave pushes a creature away from: a ring's
// middle; for a strip a place behind the creature on its way, or with
// Aside the middle line beside it.
func (v *sweep) pushFrom(t *thing) [3]float64 {
	if v.w.Ring() {
		return v.at
	}
	sin, cos := math.Sincos(v.yaw)
	if !v.w.Aside {
		return [3]float64{t.pos[0] - cos, t.pos[1], t.pos[2] - sin}
	}
	right := -(t.pos[0]-v.at[0])*sin + (t.pos[2]-v.at[2])*cos
	side := 1.0
	if right < 0 {
		side = -1
	}
	return [3]float64{t.pos[0] + sin*side, t.pos[1], t.pos[2] - cos*side}
}

// starShown is the radius of a star's own circle, in blocks.
const starShown = 0.5

// putStar puts a star of a triangle down (combat.Stars). The third closes
// the shape, and its harm comes Delay later. A star too long after the
// first, or of another skill, starts a new shape.
func (s *Server) putStar(p *player, b blow) {
	st, k := b.skill.Stars, &p.parts
	if len(k.stars) == 0 || k.starsOf != b.n || b.lands > k.starsUntil {
		k.stars, k.starsOf, k.starsUntil = nil, b.n, b.lands+st.Seconds
	}
	at := st.Place(k.stars, b.point)
	k.stars = append(k.stars, at)
	when := b.lands + st.Delay
	if len(k.stars) < combat.StarCount {
		when = k.starsUntil
	}
	s.showArea(p.in, p, b.family, b.n, combat.Area{Form: combat.Circle, At: at, Radius: starShown}, b.lands, when)
	if len(k.stars) < combat.StarCount {
		return
	}
	area := combat.Area{Form: combat.Triangle, At: k.stars[0], B: [2]float64{k.stars[1][0], k.stars[1][2]}, C: [2]float64{at[0], at[2]}}
	k.stars = nil
	in, harm := p.in, b.skill.Harm
	s.parts.dues = append(s.parts.dues, due{by: p, at: when, do: func() {
		if p.in == in {
			s.strikeArea(p, area, harm, when, proto.CauseSpot, nil)
		}
	}})
}
