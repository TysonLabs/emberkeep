package server

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the Twists and masteries of the Fire Staff and the Ember Censer do
// besides the parts every weapon shares (#482, docs/skills.md; the data is
// combat's parts_ember.go).

// emberParts is what they keep on the server. None of it is saved.
type emberParts struct {
	balls  []*ball
	embers []*ember
	lit    []*spot // glows given while the spots act (takeLit)
}

// ball is a ball that rolls on from where a shot landed (combat.Rolls).
type ball struct {
	shot        *shot
	in          int
	at, dir     [3]float64 // where it landed, on the ground, and its way
	start       float64
	was, far    float64 // how far it has rolled, and how far it goes
	hit, riders []*thing
	side        []float64 // how far to the right of its middle each rider is
}

// ember is what a spot left for a hurt keeper to take (combat.Leaves).
type ember struct {
	in    int
	by    *player
	def   combat.Leaves
	said  proto.Laid
	apart bool // its own user has stepped away from it since
}

// kept is the ward a player has, when it does something at its end: whose
// skill it is, and its look.
type kept struct {
	def    combat.Ward
	by     *player
	family progress.Type
	n      int
	look   int
	until  float64
}

// tickEmber moves the balls and the embers on to now.
func (s *Server) tickEmber() {
	e := &s.parts.ember
	e.balls = keepIf(e.balls, s.rollBall)
	e.embers = keepIf(e.embers, s.holdEmber)
}

// dropEmber takes away what a player who left has of all this.
func (s *Server) dropEmber(p *player) {
	e := &s.parts.ember
	e.balls = keepIf(e.balls, func(b *ball) bool {
		if b.shot.by == p {
			for _, t := range b.riders {
				t.parts.rides = false
			}
		}
		return b.shot.by != p
	})
	e.embers = keepIf(e.embers, func(o *ember) bool {
		if o.by == p {
			s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, At: s.now})
		}
		return o.by != p
	})
	s.spots = keepIf(s.spots, func(g *spot) bool { return g.on != p })
	for _, o := range s.players {
		if o.parts.ward.by == p {
			o.parts.ward = kept{} // the ward stays, and just ends
		}
	}
}

// split sends the little shots out from where a ball burst (combat.Split).
func (s *Server) split(f *shot, when float64) {
	sp := f.skill.Shot.Split
	if sp == nil {
		return
	}
	from := along(f.pos, f.dir, -0.1) // a little back from the wall it may have hit
	if low := f.ground(s, combat.Tall)[1] + shotRise; from[1] < low {
		if up := [3]float64{from[0], low, from[2]}; s.clear(f.in, from, up) {
			from = up // off the ground it burst on, to where shots fly
		}
	}
	var near []*thing
	for _, t := range s.things {
		if !s.mayHurt(f.by, t, when) || offBody(from, t) > sp.Reach+t.girth {
			continue
		}
		if _, _, blocked := solidBetween(s.blocksOf(f.in), from, chest(t.pos)); !blocked {
			near = append(near, t)
		}
	}
	slices.SortStableFunc(near, func(a, b *thing) int {
		if first := f.hitOn.Thing; f.hitOn.Hit == proto.HitThing && (a.id == first) != (b.id == first) {
			if a.id == first {
				return 1
			}
			return -1
		}
		return cmp.Compare(offBody(from, a), offBody(from, b))
	})
	k := *f.skill
	k.Harm = sp.Harm
	k.Shot = &combat.Shot{Speed: splitSpeed, Range: sp.Reach + 1, Width: 1}
	way := math.Atan2(f.dir[2], f.dir[0])
	for i := range sp.Count {
		sin, cos := math.Sincos(way + math.Pi/float64(sp.Count) + 2*math.Pi*float64(i)/float64(sp.Count))
		dir, reach := [3]float64{cos, 0, sin}, splitSpare
		var to *thing
		if i < len(near) {
			to = near[i]
			dir, reach = toward(from, chest(to.pos))
			reach += to.girth + 1 // it may have moved off by then
		}
		o := s.startShot(f.by, f.in, &k, f.family, f.n, from, dir, reach, when)
		o.step = f.step
		o.only, o.little = to, true
		o.reach = reach
		o.mix.cast = f.cast() // all one cast (#484)
		s.parts.flights = append(s.parts.flights, o)
	}
}

// A little shot flies slowly, so that it is seen, and one with no enemy
// goes splitSpare blocks.
const (
	splitSpeed = 12.0
	splitSpare = 3.0
)

// passes says whether a little shot flies past a creature: it is meant for
// another one, or for none.
func (f *shot) passes(t *thing) bool { return f.little && f.only != t }

// farthest gives how far a shot flies.
func (f *shot) farthest() float64 {
	if f.little {
		return f.reach
	}
	return f.skill.Shot.Range
}

// rollOn starts a ball that rolls on from where a shot landed (combat.Rolls),
// and says whether there was ground and room for one.
func (s *Server) rollOn(f *shot, when float64) bool {
	r := f.skill.Shot.Rolls
	level := math.Hypot(f.dir[0], f.dir[2])
	if r == nil || level < 1e-9 {
		return false
	}
	at := f.ground(s, combat.Tall)
	if _, _, floor := solidBetween(s.blocksOf(f.in), along(at, [3]float64{0, 1, 0}, shotOff), along(at, [3]float64{0, -1, 0}, shotOff)); !floor {
		return false // up in the air
	}
	b := &ball{shot: f, in: f.in, at: at, dir: [3]float64{f.dir[0] / level, 0, f.dir[2] / level}, start: when, far: r.Blocks}
	if _, share, blocked := solidBetween(s.blocksOf(f.in), chest(at), along(chest(at), b.dir, b.far)); blocked {
		b.far *= share
	}
	if b.far < rollLeast {
		return false
	}
	area := combat.Area{Form: combat.Strip, At: b.at, Length: b.far, Width: r.To, Facing: math.Atan2(b.dir[2], b.dir[0])}
	e := areaSpot(f.by, f.family, f.n, twistLook(f.skill), area, when, when+b.far/r.Speed)
	e.Thick = 1
	s.tellSpot(f.in, f.by, e)
	s.parts.ember.balls = append(s.parts.ember.balls, b)
	return true
}

// rollLeast is the least way a ball rolls, in blocks.
const rollLeast = 1.0

// rollBall moves a ball on to now, hits who it meets, carries its riders
// along, and bursts at the end of its way. It says whether it rolls on.
func (s *Server) rollBall(b *ball) bool {
	f, r := b.shot, b.shot.skill.Shot.Rolls
	goes := min(b.far, max(0, s.now-b.start)*r.Speed)
	for {
		var beaten []*thing
		centre := [3]float64{b.at[0] + b.dir[0]*b.was, b.at[1], b.at[2] + b.dir[2]*b.was}
		when := b.start + b.was/r.Speed
		area := combat.Area{Form: combat.Circle, At: centre, Radius: r.Wide(b.was/r.Blocks) / 2}
		for _, t := range s.things {
			if t.in != b.in || slices.Contains(b.hit, t) || !s.mayHurt(f.by, t, when) || !s.inside(t.in, area, t.pos, t.girth) {
				continue
			}
			b.hit = append(b.hit, t)
			if s.hurtBy(f.by, t, f.skill.Harm, when, proto.CauseShot) {
				beaten = append(beaten, t)
				continue
			}
			s.ignite(f.by, t, f.skill.Shot.Burn, when)
			if !t.steady() {
				b.riders = append(b.riders, t)
				right := -(t.pos[0]-centre[0])*b.dir[2] + (t.pos[2]-centre[2])*b.dir[0]
				b.side = append(b.side, max(-area.Radius, min(area.Radius, right)))
			}
		}
		for _, t := range beaten {
			s.defeat(t, s.now)
		}
		if f.by.here && f.by.in == b.in {
			s.mixOn(f.cast(), f.skill, area, when) // it rolls through what lies there (#484)
		}
		if b.was >= goes {
			break
		}
		b.was = min(goes, b.was+shotStep)
	}
	over := b.was >= b.far
	for i, t := range b.riders {
		if !s.has(t) || t.health <= 0 {
			continue
		}
		s.interrupt(t, s.now)
		t.parts.rides = !over
		s.shift(t, [3]float64{b.at[0] + b.dir[0]*b.was - b.dir[2]*b.side[i], t.pos[1], b.at[2] + b.dir[2]*b.was + b.dir[0]*b.side[i]})
	}
	if over {
		f.pos = [3]float64{b.at[0] + b.dir[0]*b.far, b.at[1] + shotRise, b.at[2] + b.dir[2]*b.far}
		f.on = nil // it has rolled away from what it hit
		s.blast(f, b.start+b.far/r.Speed, b.hit)
	}
	return !over
}

// starsAfter lets the small spots of one that landed fall round it
// (combat.SmallSpots). Each is told from the start as a Patch that lasts until
// it lands.
func (s *Server) starsAfter(g *spot) {
	a := g.skill.Spot.After
	if a == nil {
		return
	}
	look := twistLook(g.skill)
	for i := range a.Count {
		at, in := a.Place(i, g.at, g.way)
		area, when := combat.Area{Form: combat.Circle, At: at, Radius: a.Radius}, g.from+in
		s.showArea(g.in, g.by, g.family, g.n, look, area, g.from, when)
		s.parts.dues = append(s.parts.dues, due{by: g.by, at: when, do: func() {
			if g.by.in == g.in {
				s.showArea(g.in, g.by, g.family, g.n, look, area, when, when+burstShown)
				s.strikeArea(g.by, area, a.Harm, when, proto.CauseSpot, nil)
			}
		}})
	}
}

// host gives the keeper a spot that follows goes with: its user, or the one
// a glow was given to.
func (g *spot) host() *player {
	if g.on != nil {
		return g.on
	}
	return g.by
}

// light gives a keeper a glow of a spot at a moment (combat.Glow). Their old
// one of the same skill goes: two suns do not add up.
func (s *Server) light(g *spot, p *player, at float64) {
	d := g.skill.Spot.Glow
	old := func(o *spot) bool {
		if o.on != p || o.by != g.by || o.skill.ID != g.skill.ID {
			return true
		}
		s.endShown(o.id, at)
		return false
	}
	s.parts.ember.lit = keepIf(s.parts.ember.lit, old)
	for _, o := range s.spots {
		if !old(o) {
			o.next = math.Inf(1) // tickSpots takes it away
			o.until, o.dark = at, true
		}
	}
	k := *g.skill
	k.Harm = 0
	k.Spot = &combat.Spot{AtSelf: true, Radius: glowRadius, Seconds: d.Seconds, Every: d.Every, Heal: d.Heal, Follow: &combat.Follow{Who: combat.FollowUser}}
	o := &spot{in: g.in, by: g.by, on: p, skill: &k, n: g.n, family: g.family, at: p.pos, from: at, next: at + d.Every, until: at + d.Every*float64(k.Spot.Ticks())}
	o.told, o.toldAt = o.at, at
	// At is where it comes from: a game shows it hop over from there.
	o.id = s.tellSpot(g.in, g.by, proto.Spot{Who: g.by.number, Family: g.family, Skill: g.n, At: g.at, Radius: glowRadius, From: at, Until: o.until, Heal: true, Follow: p.number, Twist: twistLook(g.skill)})
	s.parts.ember.lit = append(s.parts.ember.lit, o)
}

// glowRadius is how wide a keeper's glow is drawn. It heals them alone.
const glowRadius = 1.5

// takeLit puts the glows given while the spots acted with them.
func (s *Server) takeLit() {
	s.spots = append(s.spots, s.parts.ember.lit...)
	s.parts.ember.lit = nil
}

// passOn is a spot's glow that goes out as the spot ends: to the most hurt
// friend within its reach, or to its user when no friend is hurt.
func (s *Server) passOn(g *spot) {
	d := g.skill.Spot.Glow
	if d == nil || d.Reach == 0 {
		return
	}
	reach := combat.Area{Form: combat.Circle, At: g.at, Radius: d.Reach}
	hurt := func(o *player) bool {
		return o.here && o.in == g.in && !o.down && s.mayHelp(g.by, o) && o.health < o.most() && s.inside(o.in, reach, o.pos, physics.HalfWidth)
	}
	var to *player
	share := func(o *player) float64 { return float64(o.health) / float64(o.most()) }
	for _, o := range s.players {
		if o != g.by && hurt(o) && (to == nil || share(o) < share(to)) {
			to = o
		}
	}
	if to == nil && hurt(g.by) {
		to = g.by
	}
	if to != nil {
		s.light(g, to, g.until)
	}
}

// leave leaves a spot's ember in its middle as the spot ends
// (combat.Leaves). It takes the place of its user's last one.
func (s *Server) leave(g *spot) {
	d := g.skill.Spot.Leaves
	if d == nil {
		return
	}
	e := &s.parts.ember
	e.embers = keepIf(e.embers, func(o *ember) bool {
		if o.by == g.by {
			s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, At: g.until})
		}
		return o.by != g.by
	})
	s.lastID++
	o := &ember{in: g.in, by: g.by, def: *d, said: proto.Laid{ID: s.lastID, Who: g.by.number, What: proto.LaidPickup, Type: g.family, Skill: g.n, Twist: twistLook(g.skill),
		Pos: g.at, Size: [3]float64{emberSize, emberSize, emberSize}, Count: 1, From: g.until, Until: g.until + d.Seconds}}
	s.tellIn(o.in, nil, o.said)
	e.embers = append(e.embers, o)
}

// emberSize is how big an ember is, in blocks.
const emberSize = 0.7

// holdEmber lets the hurt keeper nearest an ember take it, if one is within
// its reach, and says whether it is still there.
func (s *Server) holdEmber(o *ember) bool {
	if s.now >= o.said.Until {
		return false // the games know when
	}
	near := combat.Area{Form: combat.Circle, At: o.said.Pos, Radius: o.def.Reach}
	if !s.inside(o.by.in, near, o.by.pos, 0) || o.by.in != o.in {
		o.apart = true
	}
	var to *player
	for _, p := range s.players {
		if p.here && p.in == o.in && !p.down && s.mayHelp(o.by, p) && 2*(p.most()-p.health) >= o.def.Heal && s.inside(p.in, near, p.pos, 0) && (p != o.by || o.apart) &&
			(to == nil || flat(p.pos, o.said.Pos) < flat(to.pos, o.said.Pos)) {
			to = p
		}
	}
	if to == nil {
		return true
	}
	s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, By: to.number, At: s.now})
	s.mend(to, o.by, o.def.Heal)
	return false
}

// keepWard remembers what a ward a spot just gave does at its end. One that
// does nothing leaves what the ward it was laid over does.
func (s *Server) keepWard(p *player, g *spot, at float64) {
	w := g.skill.Spot.Ward
	k := &p.parts.ward
	if w.Pop == nil && w.Mends == 0 && k.by != nil && at < k.until {
		k.until = p.wardUntil
		return
	}
	*k = kept{def: *w, by: g.by, family: g.family, n: g.n, look: twistLook(g.skill), until: p.wardUntil}
}

// wardUsed is the last of a ward being used up at a moment: it pops
// (combat.Pop).
func (s *Server) wardUsed(p *player, at float64) {
	k := p.parts.ward
	p.parts.ward = kept{}
	if k.def.Pop == nil {
		return
	}
	area := combat.Area{Form: combat.Circle, At: p.pos, Radius: k.def.Pop.Radius}
	s.showArea(p.in, k.by, k.family, k.n, k.look, area, at, at+popShown)
	for _, t := range s.things {
		if s.mayHurt(p, t, at) && s.inside(t.in, area, t.pos, t.girth) {
			s.shove(t, p.pos, k.def.Pop.Knock)
		}
	}
}

// popShown is how long a pop, or a ward that soaks in, shows, in seconds.
const popShown = 0.6

// tickWards ends the wards whose time is over that heal their wearer with
// what is left of them (combat.Ward.Mends). It comes after the creatures'
// turn, so a hit from before the ward's end still meets it.
func (s *Server) tickWards() {
	for _, p := range s.players {
		k := p.parts.ward
		if k.by == nil || p.ward <= 0 || s.now < p.wardUntil {
			continue
		}
		left := int(math.Round(float64(p.ward) * k.def.Mends))
		p.parts.ward, p.ward, p.wardFrom, p.wardUntil = kept{}, 0, 0, 0
		if left <= 0 || !p.here || p.down {
			continue
		}
		e := areaSpot(k.by, k.family, k.n, k.look, combat.Area{Form: combat.Circle, At: p.pos, Radius: 1}, s.now, s.now+popShown)
		e.Heal, e.Follow = true, p.number
		s.tellSpot(p.in, k.by, e)
		s.mend(p, k.by, left)
	}
}

// fuseRuns gives how far the spark of a strip whose end is at its far end
// runs (combat.End.Far): its length, or up to a solid block.
func (s *Server) fuseRuns(g *spot) float64 {
	l := g.skill.Spot.Strip.Length
	sin, cos := math.Sincos(g.yaw)
	from := chest(g.at)
	if _, share, blocked := solidBetween(s.blocksOf(g.in), from, [3]float64{from[0] + cos*l, from[1], from[2] + sin*l}); blocked {
		return max(0.5, l*share)
	}
	return l
}

// endArea gives the ground of what a spot does at its end.
func (s *Server) endArea(g *spot) combat.Area {
	e := g.skill.Spot.End
	switch {
	case e.Far:
		sin, cos := math.Sincos(g.yaw)
		d := s.fuseRuns(g)
		return combat.Area{Form: combat.Circle, At: [3]float64{g.at[0] + cos*d, g.at[1], g.at[2] + sin*d}, Radius: e.Radius}
	case e.Radius > 0:
		return combat.Area{Form: combat.Circle, At: g.at, Radius: e.Radius}
	}
	return g.area()
}
