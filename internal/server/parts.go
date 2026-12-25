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
// What the games are told of them is in parts_told.go.

// parts is what the shared parts keep on the server. None of it is saved.
type parts struct {
	waves        []*sweep
	dues         []due
	marks        []*mark
	parries      []*parry
	solids       []*solid
	traps        []*trap    // parcels that wait (steel.go, #481)
	flights      []*shot    // shots that start while the shots fly: a hop, a way home
	shown        []*shown   // the Spots the games were told of (parts_told.go)
	ember        emberParts // the Fire Staff's and the Ember Censer's Twists (parts_ember.go, #482)
	tags         []*tag     // weaponshapes.go (#469)
	pickups      []*pickup
	satchelParts         // shapes the Herb Satchel brought (weapon_herb_satchel.go, #468)
	own          []any   // what each weapon's own part keeps (ownparts.go)
	at           float64 // the time the thrown shots of enemies were followed to
}

// keeperParts is what the shared parts keep of a keeper.
type keeperParts struct {
	haste, hasteUntil float64 // how many times their speed they run, until when
	slow, slowUntil   float64 // the share of their speed a chill leaves them, until when (#578)
	hiddenUntil       float64 // enemies do not see them until then
	caught            int     // the thrown shots they keep, and the harm of each
	caughtHarm        int
	stars             [][3]float64 // Join the Stars: those down, of skill starsOf, until starsUntil
	starIDs           []int        // their Spots
	starsOf           int
	starsUntil        float64
	didLast           string // the mix that a skill they did at didAt is the first half of (#484)
	didAt             float64
	ward              kept    // what their ward does at its end (#482)
	pressed           pressed // the first press of a skill that has a second (#469)
	readyUntil        float64 // the next drawn shot is at its full draw until then (#481)
}

// thingParts is what the shared parts keep of a creature.
type thingParts struct {
	stopUntil                  float64 // it stands still until then (#469)
	airFrom, airUntil, airHigh float64 // a toss: from when, until when, how high
	wanderUntil                float64
	// It is drowsy, at drowsy of its speed, until sleepFrom, and sleeps
	// from then until sleepUntil.
	sleepFrom, sleepUntil, drowsy float64
	sleepBy                       int       // the player whose Lullaby it is
	tuck                          int       // how many touches a blanket still keeps off it (#469: Tucked In)
	tuckOwn                       bool      // its vines' own hit is still to be kept off, at tuckAt and no later
	tuckAt, tuckedOf              float64   // when they came, and the sleep it was tucked in for (its sleepFrom)
	sleepTold                     bool      // the games were told it sleeps
	openFrom, openUntil           float64   // it glows from the Old Keeper's arrow (#485)
	beside                        []*player // who stands against it while it is drowsy or asleep
	rides                         bool      // a ball carries it along (#482)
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
	skill       *combat.Skill         // whose touches it leaves (#469), or nil
	also        func(*thing, float64) // what a mix does to each it hits and does not beat (#484), or nil
	cast        castKey               // the use of a skill it is of, with skill
	shown       int                   // its Spot
	mix         string                // the mix that made it, or ""
	grown       *growing              // what a mix made of it (#469: mixes_later.go), or nil
}

// parry is a fan before a keeper that no enemy's thrown shot passes.
type parry struct {
	id          int // its Spot's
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
	s.tickEmber()   // #482
	s.tickFlowers() // #469: mixes_herb.go, before the fences push
	s.tickShapes()  // #469
	ps.marks = keepIf(ps.marks, func(m *mark) bool {
		stays := s.holdMark(m)
		if !stays {
			s.unmark(m)
		}
		return stays
	})
	s.meetLobs()
	s.tellSleep()
	ps.shown = keepIf(ps.shown, func(w *shown) bool { return w.spot.Until > s.now })
	ps.parries = keepIf(ps.parries, func(y *parry) bool { return y.until > s.now })
	ps.solids = keepIf(ps.solids, func(o *solid) bool { return o.until > s.now })
	s.tickSatchel()
	ps.traps = keepIf(ps.traps, s.springTrap)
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
	ps.waves = keepIf(ps.waves, func(w *sweep) bool {
		if w.by == p {
			w.letGo()
		}
		return w.by != p
	})
	s.dropMixes(p) // #469
	ps.dues = keepIf(ps.dues, func(d due) bool { return d.by != p })
	ps.marks = keepIf(ps.marks, func(m *mark) bool {
		if m.by == p {
			s.unmark(m)
		}
		return m.by != p
	})
	ps.solids = keepIf(ps.solids, func(o *solid) bool {
		if o.by == p {
			s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, At: s.now})
		}
		return o.by != p
	})
	ps.traps = keepIf(ps.traps, func(t *trap) bool {
		if t.by == p {
			s.tellIn(t.in, nil, proto.LaidGone{ID: t.said.ID, At: s.now})
		}
		return t.by != p
	})
	s.fallen(p)
	s.dropEmber(p)  // #482
	s.dropShapes(p) // #469
	s.dropSatchel(p)
	for _, w := range ps.shown {
		if w.by == p {
			s.endShown(w.spot.ID, s.now)
		}
	}
}

// hitPart does the hit of a blow whose skill is one of the parts that are
// a whole skill, and says whether it was one.
func (s *Server) hitPart(p *player, b blow) bool {
	k := b.skill
	switch {
	case k.Wave != nil:
		if v := s.sendWave(p, b.family, b.n, twistLook(b.skill), k.Wave, k.Harm, proto.CauseBlow, k.Knock, k.Toss, p.pos, b.yaw, b.lands); v != nil {
			v.skill, v.cast = k, b.cast(p)
		}
	case k.Parry != nil:
		s.startParry(p, b)
	case k.Raise != nil:
		s.raiseSolid(p, b)
	case k.Stars != nil:
		s.putStar(p, b)
	case k.Recall != nil:
		s.recall(p, b)
	case k.Sip != nil:
		s.sip(p, b)
	default:
		return false
	}
	return true
}

// startParry puts a parry up, and shows it as a fan that turns with its
// user, or as a circle when it is all round.
func (s *Server) startParry(p *player, b blow) { s.putParry(p, b, b.skill.Parry) }

func (s *Server) putParry(p *player, b blow, def *combat.Parry) {
	y := &parry{in: p.in, by: p, def: def, family: b.family, n: b.n, from: b.lands, until: b.lands + def.Seconds}
	area := combat.Area{Form: combat.Sector, At: p.pos, Radius: def.Radius, Arc: def.Arc, Facing: p.yaw}
	if def.Arc >= 2*math.Pi-1e-6 {
		area = combat.Area{Form: combat.Circle, At: p.pos, Radius: def.Radius}
	}
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), area, y.from, y.until)
	e.Follow = p.number
	y.id = s.tellSpot(p.in, p, e)
	s.parts.parries = append(s.parts.parries, y)
}

// strikeArea takes harm from every enemy a player may hurt on some ground
// at a moment, for a cause (proto.CauseBlow and the others), and does after
// to each it does not beat.
func (s *Server) strikeArea(p *player, area combat.Area, harm int, at float64, cause int, after func(*thing)) {
	var beaten, left []*thing
	for _, t := range s.things {
		switch {
		case !s.mayHurt(p, t, at) || !s.inside(t.in, area, t.pos, t.girth):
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

// moveSpot moves a spot that follows (combat.Follow) on to a moment: to
// its user until they go down or leave its world, towards the nearest
// enemy, or on along its way until a solid block.
func (s *Server) moveSpot(g *spot, to float64) {
	f := g.skill.Spot.Follow
	dt := to - max(g.moved, g.from)
	g.moved = to
	if f == nil || g.rests {
		return
	}
	switch f.Who {
	case combat.FollowUser:
		if p := g.host(); p.here && p.in == g.in && !p.down {
			g.at = p.pos
		} else {
			s.restSpot(g, to)
		}
	case combat.FollowEnemy:
		var near *thing
		for _, t := range s.things {
			if s.mayHurt(g.by, t, to) && (near == nil || flat(t.pos, g.at) < flat(near.pos, g.at)) {
				near = t
			}
		}
		if near == nil || !(dt > 0) {
			break
		}
		if d := flat(near.pos, g.at); d > 1e-9 {
			k := min(1, f.Speed*dt/d)
			s.slideSpot(g, (near.pos[0]-g.at[0])*k, (near.pos[2]-g.at[2])*k)
		}
		s.tellDrift(g, to)
	case combat.FollowWay:
		if dt > 0 {
			sin, cos := math.Sincos(g.way)
			if !s.slideSpot(g, cos*f.Speed*dt, sin*f.Speed*dt) {
				s.restSpot(g, to)
			}
		}
	}
}

// slideSpot moves a spot along the ground, unless a solid block is in the
// way at the height of a body's middle, and says whether it moved.
func (s *Server) slideSpot(g *spot, dx, dz float64) bool {
	from := [3]float64{g.at[0], g.at[1] + shotRise, g.at[2]}
	to := [3]float64{from[0] + dx, from[1], from[2] + dz}
	_, _, blocked := solidBetween(s.blocksOf(g.in), from, to)
	if !blocked {
		g.at[0], g.at[2] = to[0], to[2]
	}
	return !blocked
}

// endSpot is what a spot does as it ends (combat.End): a heal, a harm, or
// a ring that travels out.
func (s *Server) endSpot(g *spot) {
	s.passOn(g) // #482
	s.leave(g)
	e := g.skill.Spot.End
	if e == nil {
		return
	}
	if e.Wave != nil {
		s.sendWave(g.by, g.family, g.n, twistLook(g.skill), e.Wave, e.Harm, proto.CauseSpot, e.Knock, 0, g.at, g.yaw, g.until)
		return
	}
	area := s.endArea(g)
	if e.Heal > 0 {
		// The ground is told for its look and its sound (Late Bloom's
		// flowers); each heal is told by its Mended.
		look := areaSpot(g.by, g.family, g.n, twistLook(g.skill), area, g.until, g.until+burstShown)
		look.Heal = true
		s.tellSpot(g.in, g.by, look)
		for _, o := range s.players {
			if o.here && o.in == g.in && !o.down && s.inside(o.in, area, o.pos, physics.HalfWidth) {
				s.mend(o, g.by, e.Heal)
			}
		}
		return
	}
	s.showArea(g.in, g.by, g.family, g.n, twistLook(g.skill), area, g.until, g.until+burstShown)
	s.strikeArea(g.by, area, e.Harm, g.until, proto.CauseSpot, func(t *thing) {
		if e.Knock > 0 {
			s.shove(t, g.at, e.Knock)
		}
	})
}

// sendWave starts a travelling shape from a place, the way yaw faces. A
// strip goes no farther than the first solid block on its middle line.
// The whole ground it will pass is told at its start, as a Spot with
// Patch and Thick.
func (s *Server) sendWave(p *player, f progress.Type, n, look int, w *combat.Wave, harm, cause int, knock, toss float64, at [3]float64, yaw, when float64) *sweep {
	v := &sweep{in: p.in, by: p, w: w, harm: harm, cause: cause, knock: knock, toss: toss, at: at, yaw: yaw, start: when, front: w.From, far: w.Far(), hit: map[*thing]bool{}, mix: s.mixes.now}
	area := combat.Area{Form: combat.Ring, At: at, Inner: w.From, Radius: w.To}
	if !w.Ring() {
		sin, cos := math.Sincos(yaw)
		from := [3]float64{at[0], at[1] + shotRise, at[2]}
		if _, share, blocked := solidBetween(s.blocksOf(p.in), from, [3]float64{from[0] + cos*v.far, from[1], from[2] + sin*v.far}); blocked {
			v.far *= share
		}
		area = combat.Area{Form: combat.Strip, At: at, Length: v.far, Width: w.Width, Facing: yaw}
	}
	if v.far-v.front < 0.1 {
		return nil // a wall right in front of it
	}
	e := areaSpot(p, f, n, look, area, when, when+(v.far-v.front)/w.Speed)
	e.Thick = w.Thick
	v.shown = s.tellSpot(p.in, p, e)
	s.parts.waves = append(s.parts.waves, v)
	return v
}

// moveWave moves a wave on to now, hits each enemy it passes once, and
// says whether it goes on.
func (s *Server) moveWave(v *sweep) bool {
	front := min(v.far, v.w.From+(s.now-v.start)*v.w.Speed)
	if front <= v.front {
		return true
	}
	if s.growWave(v, front) { // #469: The Giant Snowball
		front = min(v.far, (s.now-v.start)*v.w.Speed)
	}
	area := v.w.Swept(v.at, v.yaw, v.front, front)
	v.front = front
	var beaten []*thing
	for _, t := range s.things {
		if t.in != v.in || v.hit[t] || !s.mayHurt(v.by, t, s.now) || !s.inside(t.in, area, t.pos, t.girth) {
			continue
		}
		v.hit[t] = true
		if s.hurtBy(v.by, t, v.harm, s.now, v.cause) {
			beaten = append(beaten, t)
			continue
		}
		if v.takesUp(t) {
			// a grown one carries it along (#469)
		} else if v.knock > 0 {
			s.shove(t, v.pushFrom(t), v.knock)
		}
		if v.toss > 0 {
			s.toss(t, v.toss, s.now)
		}
		if v.skill != nil {
			s.touches(v.by, t, v.skill, s.now)
		}
		if v.also != nil {
			v.also(t, s.now)
		}
	}
	for _, t := range beaten {
		s.defeat(t, s.now)
	}
	s.carryOn(v)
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
	st, k, look := b.skill.Stars, &p.parts, twistLook(b.skill)
	if len(k.stars) == 0 || k.starsOf != b.n || b.lands > k.starsUntil {
		for _, id := range k.starIDs {
			s.endShown(id, b.lands)
		}
		k.stars, k.starIDs, k.starsOf, k.starsUntil = nil, nil, b.n, b.lands+st.Seconds
	}
	at := st.Place(k.stars, b.point)
	k.stars = append(k.stars, at)
	when := b.lands + st.Delay
	if len(k.stars) < combat.StarCount {
		when = k.starsUntil
	}
	k.starIDs = append(k.starIDs, s.showArea(p.in, p, b.family, b.n, look, combat.Area{Form: combat.Circle, At: at, Radius: starShown}, b.lands, when))
	if len(k.stars) < combat.StarCount {
		return
	}
	area := combat.Area{Form: combat.Triangle, At: k.stars[0], B: [2]float64{k.stars[1][0], k.stars[1][2]}, C: [2]float64{at[0], at[2]}}
	for _, id := range k.starIDs {
		s.endShown(id, when)
	}
	k.stars, k.starIDs = nil, nil
	in, harm := p.in, b.skill.Harm
	s.showArea(in, p, b.family, b.n, look, area, b.lands, when)
	s.parts.dues = append(s.parts.dues, due{by: p, at: when, do: func() {
		if p.in == in {
			s.showArea(in, p, b.family, b.n, look, area, when, when+burstShown)
			s.strikeArea(p, area, harm, when, proto.CauseSpot, nil)
		}
	}})
}
