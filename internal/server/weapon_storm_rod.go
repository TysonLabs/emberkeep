package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the parts only the Storm Rod has do (#469,
// docs/storyboards/storm-rod.md; their data is combat's weapon_storm_rod.go).
// No message is new. A Patch of the rod's with an Inner is lightning: it
// came from Inner blocks away, along Yaw. One that is no Patch and follows a
// keeper is a star they wear, Inner its place, or, for Blink, a friend who
// took a hand: their own game moves the body, as for a Ski Jump.

var (
	_ = doesOwn("leap_water", ownHooks{Stops: (*Server).leapsOn, Drop: (*Server).dropStorm})
	_ = doesOwn("leap_home", ownHooks{})
	_ = doesOwn("leap_star", ownHooks{Tick: (*Server).tickIts})
	_ = doesOwn("take_hand", ownHooks{Hit: (*Server).offerHand, Asked: (*Server).takeHand})
	_ = doesOwn("static_socks", ownHooks{Strikes: (*Server).shuffles, Hit: (*Server).socksOn, Hurts: (*Server).socksHurt, Tick: (*Server).tickSocks})
	_ = doesOwn("hair_raising", ownHooks{})
	_ = doesOwn("pass_spark", ownHooks{})
	_ = doesOwn("vane_strikes", ownHooks{Hit: (*Server).plantVane, Tick: (*Server).tickVanes})
	_ = doesOwn("vane_wind", ownHooks{})
	_ = doesOwn("vane_catch", ownHooks{})
	_ = doesOwn("star_poke", ownHooks{Strikes: (*Server).pokesStar})
)

// stormKept is what they keep on a server.
type stormKept struct {
	socks []*socks
	its   []*itStar
	hands []*hand
	vanes map[*spot]*vane
}

// boltShown is how long lightning is told of, in seconds; boltLow is the
// shortest there is.
const (
	boltShown = 0.35
	boltLow   = 0.3
	boltWide  = 0.6
)

// showBolt tells a world of lightning along the ground from one place to
// another.
func (s *Server) showBolt(in int, p *player, k *combat.Skill, n int, from, to [3]float64, wide, at float64) {
	d := flat(from, to)
	if d < boltLow {
		return
	}
	e := areaSpot(p, progress.StormRod, n, twistLook(k), combat.Area{Form: combat.Circle, At: to, Radius: wide}, at, at+boltShown)
	e.Inner, e.Yaw = d, math.Atan2(to[2]-from[2], to[0]-from[0])
	e.Points[0] = from // it may come from higher or lower (#505)
	s.tellSpot(in, p, e)
}

func feet(p [3]float64) [3]float64 { return [3]float64{p[0], p[1] - shotRise, p[2]} }

// overWater says whether a creature stands in water, or right over it.
func (s *Server) overWater(t *thing) bool {
	w := s.blocksOf(t.in)
	if w == nil {
		return false
	}
	x, y, z := int(math.Floor(t.pos[0])), int(math.Floor(t.pos[1]+1e-6)), int(math.Floor(t.pos[2]))
	return w.At(x, y, z).Liquid() || w.At(x, y-1, z).Liquid()
}

// leapsOn sends Leapfrog's lightning on from the enemy it hit: to the next
// one, or, after the last, home. The last one may wear a star.
func (s *Server) leapsOn(f *shot, when float64) bool {
	if f.on == nil {
		return false
	}
	s.showBolt(f.in, f.by, f.skill, f.n, feet(f.from), feet(f.pos), boltWide, when)
	k := f.skill
	if w, _ := combat.Own[combat.LeapWater](k); s.overWater(f.on) && k.Shot.Hops != nil {
		c, sh, h := *k, *k.Shot, *k.Shot.Hops
		h.Reach = max(h.Reach, w.Reach)
		c.Shot, sh.Hops = &sh, &h
		f.skill = &c
	}
	on := s.hop(f, when)
	f.skill = k
	if on {
		s.parts.flights[len(s.parts.flights)-1].skill.Shot.Hops = k.Shot.Hops // as far as ever from the next
		return true
	}
	if d, ok := combat.Own[combat.LeapStar](k); ok {
		o := &itStar{in: f.in, by: f.by, on: f.on, at: f.on.pos, def: d, skill: k, n: f.n, until: when + d.Delay}
		e := areaSpot(f.by, f.family, f.n, twistLook(k), combat.Area{Form: combat.Circle, At: o.at, Radius: d.Radius}, when, o.until)
		e.Chase, e.Patch = f.on.id, false // the pop is the patch, and has the effect
		o.shown = s.tellSpot(f.in, f.by, e)
		kept := keeps[stormKept](s)
		kept.its = append(kept.its, o)
	}
	if d, ok := combat.Own[combat.LeapHome](k); ok {
		c, sh := *k, *k.Shot
		sh.Hops = nil
		c.Shot = &sh
		by, in := f.by, f.in
		if !s.turnHome(f, &c, when, &home{hits: map[*thing]int{}}) { // it harms nobody on its way
			s.giveHaste(by, by, &combat.Haste{Share: d.Share, Seconds: d.Seconds}, when)
			return false
		}
		s.parts.dues = append(s.parts.dues, due{by: by, at: when + dist3(f.pos, chest(by.pos))/sh.Speed, do: func() {
			if by.in == in && !by.down {
				s.giveHaste(by, by, &combat.Haste{Share: d.Share, Seconds: d.Seconds}, s.now)
			}
		}})
		return true
	}
	return false
}

// itStar is the star of You're It, over the last enemy's head.
type itStar struct {
	in    int
	by    *player
	on    *thing
	at    [3]float64
	def   combat.LeapStar
	skill *combat.Skill
	n     int
	until float64
	shown int
}

func (s *Server) tickIts() {
	k := keeps[stormKept](s)
	var now []*itStar
	k.its = keepIf(k.its, func(o *itStar) bool {
		if s.has(o.on) {
			o.at = o.on.pos
		}
		if o.until > s.now {
			return true
		}
		now = append(now, o)
		return false
	})
	for _, o := range now {
		if o.by.here && o.by.in == o.in {
			area := combat.Area{Form: combat.Circle, At: o.at, Radius: o.def.Radius}
			s.showArea(o.in, o.by, progress.StormRod, o.n, twistLook(o.skill), area, o.until, o.until+burstShown)
			s.strikeArea(o.by, area, o.def.Harm, o.until, proto.CauseSpot, nil)
		}
	}
}

// hand is a Blink that friends may come along with.
type hand struct {
	id, in int
	by     *player
	def    combat.TakeHand
	at     [3]float64
	until  float64
	look   int
	n      int
	took   []*player
}

func (s *Server) offerHand(p *player, b blow) bool {
	d, _ := combat.Own[combat.TakeHand](b.skill)
	h := &hand{in: p.in, by: p, def: d, at: b.from, until: b.lands + d.Seconds, look: twistLook(b.skill), n: b.n}
	e := areaSpot(p, b.family, b.n, h.look, combat.Area{Form: combat.Circle, At: h.at, Radius: d.Reach}, b.lands, h.until)
	e.Patch = false
	h.id = s.tellSpot(p.in, p, e)
	k := keeps[stormKept](s)
	k.hands = append(keepIf(k.hands, func(o *hand) bool { return s.now < o.until }), h)
	return false // and the Blink itself
}

// takeHand is a friend who said yes: they pressed Use on the hand. Nobody is
// moved by standing near.
func (s *Server) takeHand(p *player, id int) {
	for _, h := range keeps[stormKept](s).hands {
		if h.id != id || p == h.by || s.now >= h.until || p.in != h.in || p.down || !h.by.here || h.by.in != h.in || h.by.down ||
			slices.Contains(h.took, p) || flat(p.pos, h.at) > h.def.Reach+physics.HalfWidth || math.Abs(p.pos[1]-h.at[1]) > physics.Height {
			continue
		}
		h.took = append(h.took, p)
		m, yaw := combat.HandMove(p.pos, h.by.pos)
		e := areaSpot(h.by, progress.StormRod, h.n, h.look, combat.Area{Form: combat.Circle, At: p.pos, Radius: boltWide}, s.now, s.now+m.Seconds+boltShown)
		e.Patch, e.Follow, e.Yaw, e.Inner = false, p.number, yaw, m.Blocks
		s.tellSpot(h.in, h.by, e)
		return
	}
}

// socks are the stars of one Static Socks: who gathered them, and who wears
// them now.
type socks struct {
	in        int
	by, on    *player
	skill     *combat.Skill
	def       combat.StaticSocks
	n         int
	from      float64 // the shuffle began
	lands     float64 // its poke, and whether it came
	landed    bool
	stars     int
	walked    float64
	at        [3]float64
	ready     bool // they wait for a hit
	until     float64
	shown     []int
	touched   *thing // the enemy that was hit
	touchedAt float64
}

// shuffles starts the stars as the feet start to shuffle.
func (s *Server) shuffles(p *player, r proto.Strike, k *combat.Skill) *combat.Skill {
	d, ok := combat.Own[combat.StaticSocks](k)
	if !ok {
		return k
	}
	s.dropSocks(func(o *socks) bool { return o.by == p })
	kept := keeps[stormKept](s)
	lands := s.now + k.Act.HitTime()
	kept.socks = append(kept.socks, &socks{in: p.in, by: p, on: p, skill: k, def: d, n: r.Skill, from: s.now, lands: lands, at: p.pos, until: lands + d.Seconds})
	return k
}

// socksOn is the poke: the shuffle gave the first star.
func (s *Server) socksOn(p *player, b blow) bool {
	for _, o := range keeps[stormKept](s).socks {
		if o.by == p && !o.landed {
			o.landed = true
			s.addStar(o, b.lands)
		}
	}
	return true
}

// addStar gives whoever wears the stars another, until they are all there.
func (s *Server) addStar(o *socks, at float64) {
	if o.stars < o.def.Stars {
		o.stars++
		s.showStar(o, o.stars-1, at)
	}
}

func (s *Server) showStar(o *socks, i int, at float64) {
	e := areaSpot(o.by, progress.StormRod, o.n, twistLook(o.skill), combat.Area{Form: combat.Circle, At: o.on.pos, Radius: boltWide}, at, o.lands+o.def.Seconds+o.def.Keep)
	e.Patch, e.Follow, e.Inner = false, o.on.number, float64(i)
	o.shown = append(o.shown, s.tellSpot(o.in, o.by, e))
}

func (s *Server) hideStars(o *socks) {
	for _, id := range o.shown {
		s.endShown(id, s.now)
	}
	o.shown = nil
}

// dropSocks lets some go for nothing.
func (s *Server) dropSocks(gone func(*socks) bool) {
	k := keeps[stormKept](s)
	k.socks = keepIf(k.socks, func(o *socks) bool {
		if gone(o) {
			s.hideStars(o)
			return false
		}
		return true
	})
}

// socksHurt is a hit of whoever wears the stars: they go with it.
func (s *Server) socksHurt(p *player, t *thing, _ int, at float64, cause int) {
	if cause != proto.CauseBlow && cause != proto.CauseShot {
		return // lightning from the planted rod is not a poke
	}
	for _, o := range keeps[stormKept](s).socks {
		if o.on == p && o.ready && o.touched == nil {
			o.touched, o.touchedAt = t, at
		}
	}
}

func (s *Server) tickSocks() {
	s.dropSocks(func(o *socks) bool {
		return !o.by.here || !o.on.here || o.by.in != o.in || o.on.in != o.in || o.on.down ||
			!o.landed && s.now > o.lands+0.1 || // a dodge roll cancelled it
			o.ready && o.touched == nil && s.now >= o.until
	})
	var now []*socks
	k := keeps[stormKept](s)
	for _, o := range k.socks {
		if !o.ready {
			o.walked += min(flat(o.on.pos, o.at), 1) // a leap is no shuffle
			o.at = o.on.pos
			if o.landed && o.walked >= o.def.Every {
				o.walked -= o.def.Every
				s.addStar(o, s.now)
			}
			if o.landed && (o.stars >= o.def.Stars || s.now >= o.until) {
				o.ready, o.until = true, s.now+o.def.Keep
			}
		}
		if d, ok := combat.Own[combat.PassSpark](o.skill); ok && o.ready && o.on == o.by && o.touched == nil {
			for _, f := range s.players {
				if f != o.by && f.here && f.in == o.in && !f.down && f.fighting && flat(f.pos, o.by.pos) <= d.Reach && math.Abs(f.pos[1]-o.by.pos[1]) <= physics.Height {
					s.hideStars(o)
					o.on, o.until = f, s.now+o.def.Keep
					for i := range o.stars {
						s.showStar(o, i, s.now)
					}
					break
				}
			}
		}
		if o.touched != nil {
			now = append(now, o)
		}
	}
	for _, o := range now {
		s.popSocks(o)
	}
}

// popSocks lets the stars go round the enemy that was hit.
func (s *Server) popSocks(o *socks) {
	s.dropSocks(func(x *socks) bool { return x == o })
	area := combat.Area{Form: combat.Circle, At: o.touched.pos, Radius: o.def.Radius}
	s.showArea(o.in, o.by, progress.StormRod, o.n, twistLook(o.skill), area, o.touchedAt, o.touchedAt+burstShown)
	lifts, floats := combat.Own[combat.HairRaising](o.skill)
	s.strikeArea(o.by, area, o.stars*o.skill.Harm, o.touchedAt, proto.CauseSpot, func(t *thing) {
		if floats {
			s.toss(t, tossFall*lifts.Seconds*lifts.Seconds/8, o.touchedAt) // as high as takes that long
		}
	})
}

// vane is a planted rod: when it strikes next, and the shots it caught.
type vane struct {
	harm   int
	next   float64
	caught int
	gulps  []int
}

// plantVane plants the rod. The spot harms nobody by itself.
func (s *Server) plantVane(p *player, b blow) bool {
	d, _ := combat.Own[combat.VaneStrikes](b.skill)
	k, harm := *b.skill, b.skill.Harm
	k.Harm, b.skill = 0, &k
	s.place(p, b)
	kept := keeps[stormKept](s)
	if kept.vanes == nil {
		kept.vanes = map[*spot]*vane{}
	}
	g := s.spots[len(s.spots)-1]
	kept.vanes[g] = &vane{harm: harm, next: b.lands + d.First}
	return true
}

func (s *Server) tickVanes() {
	k := keeps[stormKept](s)
	for g := range k.vanes {
		if !slices.Contains(s.spots, g) {
			delete(k.vanes, g)
		}
	}
	for _, g := range slices.Clone(s.spots) {
		v := k.vanes[g]
		if v == nil || !g.by.here || g.by.in != g.in {
			continue
		}
		c, catches := combat.Own[combat.VaneCatch](g.skill)
		if n := g.by.parts.caught; catches && n > 0 {
			// The shared part keeps a caught shot for its user's next
			// attack: this one goes to the star.
			g.by.parts.caught = 0
			s.status(g.by, proto.StatusKeeps, g.by.number, 0, 0)
			for range min(n, c.Most-v.caught) {
				v.caught++
				e := areaSpot(g.by, g.family, g.n, twistLook(g.skill), combat.Area{Form: combat.Circle, At: g.at, Radius: boltWide / 2}, s.now, g.until)
				e.Patch, e.Inner = false, float64(v.caught)
				v.gulps = append(v.gulps, s.tellSpot(g.in, g.by, e))
			}
		}
		if s.now >= v.next && v.next <= g.until {
			if t := s.nearestIn(g); t != nil {
				s.vaneStrikes(g, v, t, c)
				v.next += 1
				v.next = max(v.next, s.now+0.5) // it waited for somebody
			}
		}
	}
}

// nearestIn gives the enemy nearest a spot's middle, inside it.
func (s *Server) nearestIn(g *spot) (near *thing) {
	for _, t := range s.things {
		if t.brain != nil && s.mayHurt(g.by, t, s.now) && s.inside(t.in, g.area(), t.pos, t.girth) && (near == nil || flat(t.pos, g.at)-t.girth < flat(near.pos, g.at)-near.girth) {
			near = t
		}
	}
	return near
}

// vaneStrikes turns the arrow and strikes one enemy, and with shots caught
// those round it.
func (s *Server) vaneStrikes(g *spot, v *vane, t *thing, c combat.VaneCatch) {
	yaw, at := math.Atan2(t.pos[2]-g.at[2], t.pos[0]-g.at[0]), s.now
	s.tellMoved(g.id, g.at, yaw, at)
	harm, wide := v.harm, boltWide
	if v.caught > 0 {
		harm = int(math.Round(float64(harm) * (1 + c.Share*float64(v.caught))))
		wide = c.Wider * float64(v.caught)
	}
	s.showBolt(g.in, g.by, g.skill, g.n, g.at, t.pos, max(wide, boltWide), at)
	wind, blows := combat.Own[combat.VaneWind](g.skill)
	after := func(o *thing) {
		if blows {
			s.shove(o, g.at, wind.Blocks)
		}
	}
	if v.caught > 0 {
		s.strikeArea(g.by, combat.Area{Form: combat.Circle, At: t.pos, Radius: wide}, harm, at, proto.CauseSpot, after)
	} else if s.hurtBy(g.by, t, harm, at, proto.CauseSpot) {
		s.defeat(t, at)
	} else {
		after(t)
	}
	for _, id := range v.gulps {
		s.endShown(id, at)
	}
	v.caught, v.gulps = 0, nil
}

// pokesStar gives a press that puts up a star which is not the last one its
// quick poke, as the keeper's own game does (combat.Fighter.UseSkill).
func (s *Server) pokesStar(p *player, r proto.Strike, k *combat.Skill) *combat.Skill {
	if _, ok := combat.Own[combat.StarPoke](k); !ok || k.Stars == nil {
		return k
	}
	up := 0
	if p.parts.starsOf == r.Skill && s.now <= p.parts.starsUntil {
		up = len(p.parts.stars)
	}
	for _, b := range p.blows {
		if b.n == r.Skill && b.skill.Stars != nil {
			up++
		}
	}
	if (up+1)%combat.StarCount == 0 {
		return k
	}
	return k.Poked()
}

// dropStorm forgets a keeper who fell or left.
func (s *Server) dropStorm(p *player) {
	k := keeps[stormKept](s)
	s.dropSocks(func(o *socks) bool { return o.by == p || o.on == p })
	k.its = keepIf(k.its, func(o *itStar) bool {
		if o.by == p {
			s.endShown(o.shown, s.now)
		}
		return o.by != p
	})
	k.hands = keepIf(k.hands, func(h *hand) bool {
		if h.by == p {
			s.endShown(h.id, s.now)
		}
		return h.by != p
	})
}
