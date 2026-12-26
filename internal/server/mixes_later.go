package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The mixes of two later weapons (#469, docs/skills.md "Mixes"): a pillar
// that is chopped down and rolls, a marble that grows on ice, a parade of
// ghosts, a spark that runs round a bell's ring and a cloud that follows an
// enemy about. The rules at the top of mixes.go hold for them too. No message
// is new: each is a Spot with the mix's id.

// mixesLater is what they keep. None of it is saved.
type mixesLater struct {
	rings  []*spot // circles that count for a while after they are over (combat.Mix.Still)
	rounds []*rounding
	clouds []*mixCloud
}

// mixLater lets a blow that has hit go through what these mixes look for,
// and says whether it mixed.
func (s *Server) mixLater(p *player, b blow) bool {
	for _, m := range s.mixTable().With(b.family, b.skill) {
		switch {
		case m.Roll != nil && m.Roll.Harm > 0 && s.topples(m, p, b),
			m.Parade > 0 && s.parades(m, p, b),
			m.Cloud != nil && s.clouds(m, p, b),
			m.Flower != nil && s.flowers(m, p, b),
			m.Lids != nil && s.serves(m, p, b):
			return true
		}
	}
	return false
}

// mixHarm gives a mix's own harm as a keeper does it with a weapon type: with
// their gear and their levels, as a skill's.
func (s *Server) mixHarm(p *player, f progress.Type, harm int) int {
	k := combat.Stronger(&combat.Skill{Harm: harm}, s.gearStats(p).Damage)
	return s.levelled(p, k, f).Harm
}

// pillarHangs is how long a pillar stands still before it goes over, in
// seconds, so that it is seen to fall.
const pillarHangs = 0.15

// topples lets a blow knock a raised pillar over: it rolls on the way the
// blow went (Bowling). It is the harm of whose pillar it was.
func (s *Server) topples(m *combat.Mix, p *player, b blow) bool {
	area, ok := s.blowGround(p, b)
	if c := s.mixCastOf(b.cast(p)); !ok || c != nil && c.spot != nil {
		return false
	}
	for _, o := range s.parts.solids {
		if o.in != p.in || b.lands < o.from || b.lands >= o.until || !o.by.here || o.by.in != o.in ||
			!m.First.Is(o.said.Type, combat.Of(o.said.Type).Pick(o.said.Skill)) || !area.Meets(o.area) {
			continue
		}
		s.mixed(m, b.cast(p), &spot{by: o.by}, o.area.At, b.lands)
		s.wandEnd(o)
		r := m.Roll
		w := &combat.Wave{Length: r.Past, Width: max(o.height, 2*o.area.Radius), Speed: r.Speed, Thick: r.Thick, Aside: true}
		s.asMix(m, func() {
			s.sendWave(o.by, o.said.Type, o.said.Skill, 0, w, s.mixHarm(o.by, o.said.Type, r.Harm), proto.CauseSpot, r.Knock, 0, o.area.At, b.yaw, b.lands+pillarHangs)
		})
		return true
	}
	return false
}

// growing is a wave that a mix made bigger: who it carries, and how far
// beside its middle line each is.
type growing struct {
	most   int
	riders []*thing
	side   []float64
}

// growWave lets a wave that rolls onto a spot, as its front goes on to a
// distance, grow there (The Giant Snowball): it goes on as one that began
// where its front was. It says whether it grew.
func (s *Server) growWave(v *sweep, front float64) bool {
	if v.skill == nil || v.grown != nil || len(s.spots) == 0 {
		return false
	}
	area := v.w.Swept(v.at, v.yaw, v.front, front)
	for _, m := range s.mixTable().With(v.cast.family, v.skill) {
		if m.Grow == nil {
			continue
		}
		for _, g := range s.spots {
			if !s.mixable(m, v.cast, g, s.now) || !area.Meets(s.mixArea(g)) {
				continue
			}
			sin, cos := math.Sincos(v.yaw)
			from := [3]float64{v.at[0] + cos*v.front, v.at[1], v.at[2] + sin*v.front}
			s.mixed(m, v.cast, g, from, s.now)
			s.endShown(v.shown, s.now)
			w := *v.w
			w.Width, w.Thick = min(combat.MostGrown, w.Width*m.Grow.Times), w.Thick*m.Grow.Times
			v.w, v.grown = &w, &growing{most: m.Grow.Carries}
			v.mix = m.ID
			v.at, v.start, v.far, v.front = from, v.start+v.front/w.Speed, v.far-v.front, 0
			way := combat.Area{Form: combat.Strip, At: from, Length: v.far, Width: w.Width, Facing: v.yaw}
			e := areaSpot(v.by, v.cast.family, v.cast.n, 0, way, s.now, s.now+max(0.05, v.start+v.far/w.Speed-s.now))
			e.Thick = w.Thick
			s.asMix(m, func() { v.shown = s.tellSpot(v.in, v.by, e) })
			return true
		}
	}
	return false
}

// takesUp says whether a wave that grew takes a creature it hit along: the
// first few, and never a steady one.
func (v *sweep) takesUp(t *thing) bool {
	g := v.grown
	if g == nil || t.steady() || len(g.riders) >= g.most {
		return false
	}
	sin, cos := math.Sincos(v.yaw)
	side := -(t.pos[0]-v.at[0])*sin + (t.pos[2]-v.at[2])*cos
	g.riders, g.side = append(g.riders, t), append(g.side, max(-v.w.Width/2, min(v.w.Width/2, side)))
	return true
}

// carryOn moves who a wave carries along with its front, and puts them down
// at its end.
func (s *Server) carryOn(v *sweep) {
	if v.grown == nil {
		return
	}
	sin, cos := math.Sincos(v.yaw)
	for i, t := range v.grown.riders {
		if !s.has(t) || t.health <= 0 {
			continue
		}
		s.interrupt(t, s.now)
		t.parts.rides = v.front < v.far
		side := v.grown.side[i]
		s.shift(t, [3]float64{v.at[0] + cos*v.front - sin*side, t.pos[1], v.at[2] + sin*v.front + cos*side})
	}
}

// letGo sets down who a wave carries that ends before its time.
func (v *sweep) letGo() {
	if v.grown != nil {
		for _, t := range v.grown.riders {
			t.parts.rides = false
		}
	}
}

// parades lets a Little Boo that was called in a march bring its friends
// (The Ghost Parade). They walk behind the drummer, and take turns to copy.
func (s *Server) parades(m *combat.Mix, p *player, b blow) bool {
	i := slices.IndexFunc(keeps[daggersKept](s).boos, func(o *boo) bool { return o.by == p })
	if i < 0 {
		return false
	}
	o := keeps[daggersKept](s).boos[i]
	for _, g := range s.spots {
		if !s.mixable(m, b.cast(p), g, b.lands) || !s.inside(p.in, g.area(), p.pos, physics.HalfWidth) {
			continue
		}
		s.mixed(m, b.cast(p), g, g.at, b.lands)
		o.more = m.More
		drummer := g.host()
		e := areaSpot(p, b.family, b.n, 0, circleAt(drummer.pos, coatRound), b.lands, o.until)
		e.Follow, e.Yaw = drummer.number, drummer.yaw
		s.asMix(m, func() { o.parade = s.tellSpot(p.in, p, e) })
		return true
	}
	return false
}

// rounding is a spark on its way round the edge of a circle.
type rounding struct {
	in     int
	by     *player
	at     [3]float64
	radius float64
	yaw    float64 // where it began, seen from the middle
	start  float64
	gone   float64 // blocks along the edge
	def    combat.MixRound
	harm   int
	hit    map[*thing]bool // whom it or its shot has hit: each once
}

// ringsOn keeps a circle that counts for a mix after it is over.
func (s *Server) ringsOn(g *spot) {
	for _, m := range s.mixTable() {
		if m.Still > 0 && m.First.Is(g.family, g.skill) {
			s.mixes.later.rings = append(s.mixes.later.rings, g)
			return
		}
	}
}

// mixGrounds gives the spots a mix looks at for a shot.
func (s *Server) mixGrounds(m *combat.Mix) []*spot {
	if m.Still > 0 {
		return s.mixes.later.rings
	}
	return s.spots
}

// shotOver says whether a shot with its feet at a place is over the ground of
// a spot, or, for a spark that is to run round it, over its edge.
func (s *Server) shotOver(m *combat.Mix, g *spot, feet [3]float64, wide float64) bool {
	area := s.mixArea(g)
	if m.Round != nil {
		area = combat.Area{Form: combat.Ring, At: area.At, Inner: max(0, area.Radius-shotStep), Radius: area.Radius + shotStep}
	}
	return area.Inside(feet, wide/2)
}

// runRound sends a spark of a shot round the edge of a circle, from where the
// shot met it (Ding-a-Zap). The shot flies on.
func (s *Server) runRound(m *combat.Mix, g *spot, f *shot, at float64) {
	o := &rounding{in: f.in, by: f.by, at: g.at, radius: s.mixArea(g).Radius, yaw: math.Atan2(f.pos[2]-g.at[2], f.pos[0]-g.at[0]),
		start: at, def: *m.Round, harm: f.skill.Harm, hit: map[*thing]bool{}}
	f.mix.round = o.hit
	s.mixed(m, f.cast(), g, f.pos, at)
	e := areaSpot(f.by, f.family, f.n, 0, combat.Area{Form: combat.Circle, At: o.at, Radius: o.radius}, at, at+2*math.Pi*o.radius/o.def.Speed)
	e.Yaw = o.yaw
	s.asMix(m, func() { s.tellSpot(o.in, o.by, e) })
	s.mixes.later.rounds = append(s.mixes.later.rounds, o)
}

// runOn moves a spark on to now along its circle, and says whether it has
// still to go.
func (s *Server) runOn(o *rounding) bool {
	if !o.by.here || o.by.in != o.in {
		return false
	}
	whole := 2 * math.Pi * o.radius
	goes := min(whole, max(0, s.now-o.start)*o.def.Speed)
	for {
		sin, cos := math.Sincos(o.yaw + o.gone/o.radius)
		when := o.start + o.gone/o.def.Speed
		here := combat.Area{Form: combat.Circle, At: [3]float64{o.at[0] + cos*o.radius, o.at[1], o.at[2] + sin*o.radius}, Radius: o.def.Thick / 2}
		var beaten []*thing
		for _, t := range s.things {
			if o.hit[t] || !s.mayHurt(o.by, t, when) || !s.inside(t.in, here, t.pos, t.girth) {
				continue
			}
			o.hit[t] = true
			if s.hurtBy(o.by, t, o.harm, when, proto.CauseSpot) {
				beaten = append(beaten, t)
			}
		}
		for _, t := range beaten {
			s.defeat(t, when)
		}
		if o.gone >= goes {
			return o.gone < whole
		}
		o.gone = min(goes, o.gone+shotStep)
	}
}

// mixCloud is a small cloud over an enemy.
type mixCloud struct {
	in    int
	by    *player
	on    *thing
	def   combat.MixCloud
	harm  int
	next  float64
	left  int
	shown int
}

// clouds turns the smoke a blow's circle touches to a small cloud over the
// enemy nearest it (Little Thundercloud). With nobody near the smoke stays as
// it is, for another time. Who hid in it stays hidden as long as they would
// have.
func (s *Server) clouds(m *combat.Mix, p *player, b blow) bool {
	ground, ok := s.blowGround(p, b)
	if !ok {
		return false
	}
	for _, g := range s.spots {
		if !s.mixable(m, b.cast(p), g, b.lands) || !ground.Meets(s.mixArea(g)) {
			continue
		}
		var on *thing
		for _, t := range s.things {
			if d := flat(t.pos, g.at); d <= m.Cloud.Reach+t.girth && s.mayHurt(p, t, b.lands) && (on == nil || d < flat(on.pos, g.at)) {
				on = t
			}
		}
		if on == nil {
			return false
		}
		s.mixed(m, b.cast(p), g, g.at, b.lands)
		if hide := g.skill.Spot.Hide; hide > 0 {
			until := g.until + hide
			s.keepersIn(g.in, g.area(), func(o *player) {
				if until > o.parts.hiddenUntil && s.mayHelp(g.by, o) {
					o.parts.hiddenUntil = until
					s.status(o, proto.StatusHidden, g.by.number, 0, until)
				}
			})
		}
		s.useUp(g, b.lands)
		c := &mixCloud{in: p.in, by: p, on: on, def: *m.Cloud, harm: s.mixHarm(p, b.family, m.Cloud.Harm), next: b.lands + m.Cloud.Every, left: m.Cloud.Ticks}
		e := areaSpot(p, b.family, b.n, 0, combat.Area{Form: combat.Circle, At: on.pos, Radius: c.def.Radius}, b.lands, b.lands+c.def.Every*float64(c.left)+burstShown)
		e.Chase = on.id
		s.asMix(m, func() { c.shown = s.tellSpot(p.in, p, e) })
		s.mixes.later.clouds = append(s.mixes.later.clouds, c)
		return true
	}
	return false
}

// rains lets a cloud zap the enemy under it as often as is due, and says
// whether it stays.
func (s *Server) rains(c *mixCloud) bool {
	for c.left > 0 && c.next <= s.now+1e-9 {
		if !s.has(c.on) || c.on.in != c.in || !s.mayHurt(c.by, c.on, c.next) {
			s.endShown(c.shown, s.now)
			return false
		}
		if s.hurtBy(c.by, c.on, c.harm, c.next, proto.CauseSpot) {
			s.defeat(c.on, c.next)
			s.endShown(c.shown, s.now)
			return false
		}
		c.left--
		c.next += c.def.Every
	}
	return c.left > 0
}

// tickMixesLater moves them on to now.
func (s *Server) tickMixesLater() {
	k := &s.mixes.later
	still := 0.0
	for _, m := range s.mixTable() {
		still = max(still, m.Still)
	}
	k.rings = keepIf(k.rings, func(g *spot) bool { return s.now <= g.until+still })
	k.rounds = keepIf(k.rounds, s.runOn)
	k.clouds = keepIf(k.clouds, s.rains)
	s.tickLids()
	s.tickTucked()
}

// fallMixes takes away the continuing results of a player's mixes. Their
// ordinary grounds stay and may still mix, as every placed skill did before.
func (s *Server) fallMixes(p *player) {
	s.dropHerb(p)
	k := &s.mixes.later
	k.rounds = keepIf(k.rounds, func(o *rounding) bool { return o.by != p })
	k.clouds = keepIf(k.clouds, func(c *mixCloud) bool { return c.by != p }) // its Spot goes with their others
	s.parts.waves = keepIf(s.parts.waves, func(w *sweep) bool {
		if w.by != p || w.mix == "" {
			return true
		}
		w.letGo()
		return false
	})
	for _, w := range s.parts.shown {
		if w.by == p && w.spot.Mix != "" {
			s.endShown(w.spot.ID, s.now)
		}
	}
}

// dropMixes takes away the mix state of a player who left their world.
func (s *Server) dropMixes(p *player) {
	k := &s.mixes.later
	k.rings = keepIf(k.rings, func(g *spot) bool { return g.by != p })
	s.fallMixes(p)
}
