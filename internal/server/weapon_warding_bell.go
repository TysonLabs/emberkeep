package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Warding Bell's own parts on the server (docs/storyboards/warding-bell.md;
// the data is combat's weapon_warding_bell.go): the echo of every ring, the
// bells of light, the Doorbell, Off to Bed, Pass the Yawn and the Evening
// Song. The games are told of them with Spots and Shots, as of every skill.

var (
	_ = doesOwn("bell_echo", ownHooks{Hit: (*Server).bellDing})
	_ = doesOwn("bell_swell", ownHooks{Hit: (*Server).bellSwell})
	_ = doesOwn("bell_door", ownHooks{Hit: (*Server).bellDoor, Tick: (*Server).bellDoors, Drop: (*Server).bellGone})
	_ = doesOwn("bell_cover", ownHooks{Hit: (*Server).bellCover, Tick: (*Server).bellCovers})
	_ = doesOwn("bell_bed", ownHooks{Hit: (*Server).bellBed, Tick: (*Server).bellShuffle})
	_ = doesOwn("bell_yawn", ownHooks{Hit: (*Server).bellYawn, Tick: (*Server).bellYawns})
	_ = doesOwn("bell_song", ownHooks{Hit: (*Server).bellSong})
)

// bellKept is what the bell keeps on a server.
type bellKept struct {
	doors  []*bellDoor
	covers []*bellCover
	beds   []*bellSleep
	yawns  []*bellSleep
}

// How long the bell's rings are seen, in seconds. They change nothing.
const (
	bellRingShown = 0.9 // an echo, or a ring of the song
	bellOverhead  = 1.8 // the Spire's own bell, with the mastery's first ring
	bellBump      = 0.5 // where the Doorbell bounced an enemy off
	bellDrift     = 0.8 // a yawn on its way
)

// bellSpot tells a world of a ring of a skill of the bell for a while, and
// gives its Spot's id.
func (s *Server) bellSpot(in int, p *player, b blow, at [3]float64, radius, from, seconds float64, helps bool) int {
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: at, Radius: radius}, from, from+seconds)
	e.Heal = helps
	return s.tellSpot(in, p, e)
}

// bellHears gives the keepers of a world a ring round a place reaches. down
// says whether it reaches the fallen too.
func (s *Server) bellHears(in int, at [3]float64, radius float64, down bool) (out []*player) {
	area := combat.Area{Form: combat.Circle, At: at, Radius: radius}
	for _, o := range s.players {
		if o.here && o.in == in && (down || !o.down) && s.inside(o.in, area, o.pos, physics.HalfWidth) {
			out = append(out, o)
		}
	}
	return out
}

// bellWard gives a keeper a ward from the bell. One that takes more, or that
// lasts longer, stays so.
func (s *Server) bellWard(o, by *player, absorb int, seconds, at float64) {
	if at < o.wardUntil && o.ward > 0 {
		seconds = max(seconds, o.wardUntil-at)
	}
	s.giveWard(o, by, &combat.Ward{Absorb: absorb, Seconds: seconds}, at)
}

// bellLater does something for a keeper's skill at a later moment, if they
// are still up and in the same world.
func (s *Server) bellLater(p *player, at float64, do func()) {
	in := p.in
	s.parts.dues = append(s.parts.dues, due{by: p, at: at, do: func() {
		if p.here && p.in == in && !p.down {
			do()
		}
	}})
}

// bellDing sends Ding's echo after its ring: the same shot, softer, wider and
// slower, through everyone, from where the keeper is then.
func (s *Server) bellDing(p *player, b blow) bool {
	e, ok := combat.Own[combat.BellEcho](b.skill)
	if !ok || b.skill.Shot == nil {
		return false
	}
	k, sh := *b.skill, *b.skill.Shot
	k.Harm, sh.Width, sh.Speed, sh.Pierce = e.Harm, e.Width, e.Speed, true
	k.Shot, b.skill = &sh, &k
	b.lands += e.Delay
	s.bellLater(p, b.lands, func() { s.fire(p, b) })
	return false
}

// bellSwell rings Big Bell's echo.
func (s *Server) bellSwell(p *player, b blow) bool {
	e, ok := combat.Own[combat.BellSwell](b.skill)
	sp := b.skill.Spot
	if !ok || sp == nil || sp.Ward == nil {
		return false
	}
	at, in, when := p.pos, p.in, b.lands+e.Delay
	heard := s.bellHears(in, at, sp.Radius, false)
	s.bellLater(p, when, func() {
		type ring struct {
			at     [3]float64
			radius float64
		}
		rings := []ring{{at, sp.Radius}}
		if e.Sing > 0 {
			for _, o := range heard {
				if o != p && o.here && o.in == in && !o.down {
					rings = append(rings, ring{o.pos, e.Sing})
				}
			}
		}
		var had []*player
		for _, r := range rings {
			s.bellSpot(in, p, b, r.at, r.radius, when, bellRingShown, true)
			for _, o := range s.bellHears(in, r.at, r.radius, false) {
				if slices.Contains(had, o) {
					continue // once for each keeper
				}
				had = append(had, o)
				left := 0
				if when >= o.wardFrom && when < o.wardUntil {
					left = o.ward
				}
				s.bellWard(o, p, max(left, min(left+e.Absorb, sp.Ward.Absorb+e.Absorb)), sp.Ward.Seconds, when)
			}
		}
	})
	return false
}

// bellDoor is a Doorbell that stands.
type bellDoor struct {
	in    int
	by    *player
	b     blow
	def   combat.BellDoor
	at    [3]float64
	until float64
	again map[*thing]float64 // when it bumps each enemy again
	shown int
}

func (s *Server) bellDoor(p *player, b blow) bool {
	def, _ := combat.Own[combat.BellDoor](b.skill)
	k := keeps[bellKept](s)
	shown := s.bellSpot(p.in, p, b, p.pos, def.Radius, b.lands, def.Seconds, false)
	k.doors = append(k.doors, &bellDoor{in: p.in, by: p, b: b, def: def, at: p.pos, until: b.lands + def.Seconds, again: map[*thing]float64{}, shown: shown})
	return false
}

// bellDoors bumps the enemies that came too near a Doorbell out of it.
func (s *Server) bellDoors() {
	k := keeps[bellKept](s)
	k.doors = keepIf(k.doors, func(d *bellDoor) bool {
		if s.now >= d.until || !d.by.here || d.by.in != d.in {
			s.endShown(d.shown, s.now)
			return false
		}
		area := combat.Area{Form: combat.Circle, At: d.at, Radius: d.def.Radius}
		for _, t := range s.things {
			if t.steady() || s.now < d.again[t] || !s.mayHurt(d.by, t, s.now) || !s.inside(t.in, area, t.pos, 0) {
				continue
			}
			d.again[t] = s.now + d.def.Every
			s.bellSpot(d.in, d.by, d.b, t.pos, 1, s.now, bellBump, false)
			s.interrupt(t, s.now)
			s.shove(t, d.at, d.def.Knock)
		}
		return true
	})
}

// bellGone takes a Doorbell away with its keeper.
func (s *Server) bellGone(p *player) {
	k := keeps[bellKept](s)
	k.doors = keepIf(k.doors, func(d *bellDoor) bool {
		if d.by == p {
			s.endShown(d.shown, s.now)
		}
		return d.by != p
	})
	k.beds = keepIf(k.beds, func(c *bellSleep) bool { return c.by != p })
	k.yawns = keepIf(k.yawns, func(c *bellSleep) bool { return c.by != p })
}

// bellCover is a bell of light over a keeper, as wide as bellLight.
type bellCover struct {
	in          int
	on          *player
	id          int // its Spot's
	from, until float64
}

const bellLight = 1.1

// bellCover puts a bell of light over the user and the friends beside them,
// and with Room for Two over the nearest friend as well.
func (s *Server) bellCover(p *player, b blow) bool {
	c, _ := combat.Own[combat.BellCover](b.skill)
	who := []*player{p}
	if sp := b.skill.Spot; sp != nil {
		for _, o := range s.bellHears(p.in, p.pos, sp.Radius, false) {
			if o != p {
				who = append(who, o)
			}
		}
	}
	if c.Reach > 0 {
		var near *player
		for _, o := range s.bellHears(p.in, p.pos, c.Reach, false) {
			if !slices.Contains(who, o) && (near == nil || flat(o.pos, p.pos) < flat(near.pos, p.pos)) {
				near = o
			}
		}
		if near != nil {
			who = append(who, near)
		}
	}
	k := keeps[bellKept](s)
	for _, o := range who {
		s.bellWard(o, p, c.Absorb, c.Seconds, b.lands)
		k.covers = keepIf(k.covers, func(v *bellCover) bool {
			if v.on == o {
				s.endShown(v.id, b.lands) // a new one in its place
			}
			return v.on != o
		})
		v := &bellCover{in: p.in, on: o, from: b.lands, until: b.lands + c.Seconds}
		e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: o.pos, Radius: bellLight}, v.from, v.until)
		e.Heal, e.Follow = true, o.number
		v.id = s.tellSpot(p.in, p, e)
		k.covers = append(k.covers, v)
	}
	return false
}

// bellCovers ends each bell of light whose ward is used up.
func (s *Server) bellCovers() {
	k := keeps[bellKept](s)
	k.covers = keepIf(k.covers, func(v *bellCover) bool {
		if s.now >= v.until {
			return false
		}
		if o := v.on; !o.here || o.in != v.in || o.down || o.ward <= 0 {
			s.endShown(v.id, s.now)
			return false
		}
		return true
	})
}

// bellSleep is a lullaby whose sleepers do something: they shuffle, or yawn.
type bellSleep struct {
	in     int
	by     *player
	b      blow
	at     float64 // when it was sung
	until  float64
	left   int             // the yawns it still has
	yawned map[*thing]bool // who has yawned
	last   float64         // when the sleepers were moved to
}

func bellSings(p *player, b blow) *bellSleep {
	c := &bellSleep{in: p.in, by: p, b: b, at: b.lands, last: b.lands, yawned: map[*thing]bool{}}
	if sl := b.skill.Spot.Sleep; sl != nil {
		c.until = b.lands + b.skill.Spot.Seconds + sl.Drowsy + sl.Seconds
	}
	return c
}

func (s *Server) bellBed(p *player, b blow) bool {
	k := keeps[bellKept](s)
	k.beds = append(keepIf(k.beds, func(c *bellSleep) bool { return c.by != p }), bellSings(p, b))
	return false
}

// sleeper says whether a creature sleeps to a lullaby.
func (c *bellSleep) sleeper(s *Server, t *thing) bool {
	return t.in == c.in && t.asleep(s.now) && t.parts.sleepBy == c.by.number && t.parts.sleepFrom > c.at
}

// bellShuffle walks the sleepers of each Off to Bed towards where its keeper
// points. They go as creatures go: they keep to their ground, stop at walls,
// and walk round keepers and each other. A keeper in the way is not touched, so
// that nothing wakes.
func (s *Server) bellShuffle() {
	k := keeps[bellKept](s)
	k.beds = keepIf(k.beds, func(c *bellSleep) bool {
		if s.now >= c.until || !c.by.here || c.by.in != c.in {
			return false
		}
		def, _ := combat.Own[combat.BellBed](c.b.skill)
		step := def.Speed * (s.now - c.last)
		c.last = s.now
		sin, cos := math.Sincos(c.by.yaw)
		bed := [3]float64{c.by.pos[0] + cos*def.Ahead, c.by.pos[1], c.by.pos[2] + sin*def.Ahead}
		for _, t := range s.things {
			if t.brain == nil || t.brain.attack != nil || !c.sleeper(s, t) || t.parts.airUntil > 0 {
				continue
			}
			d := flat(bed, t.pos)
			if d < 0.5 {
				continue
			}
			g := min(1, step/d)
			dx, dz := (bed[0]-t.pos[0])*g, (bed[2]-t.pos[2])*g
			to := s.room(t, [3]float64{t.pos[0] + dx, t.pos[1], t.pos[2] + dz})
			if m := flat(to, t.pos); m > step {
				to[0], to[2] = t.pos[0]+(to[0]-t.pos[0])*step/m, t.pos[2]+(to[2]-t.pos[2])*step/m
			}
			if !s.bellNudges(t, to) {
				s.moveTo(t, to, math.Atan2(dz, dx))
			}
		}
		return true
	})
}

// bellNudges says whether a sleeper that goes somewhere would bump into a
// keeper there.
func (s *Server) bellNudges(t *thing, to [3]float64) bool {
	for _, o := range s.players {
		if d := flat(o.pos, to); o.here && o.in == t.in && !o.down && d <= t.girth+physics.HalfWidth+2*touchGap && d < flat(o.pos, t.pos) {
			return true
		}
	}
	return false
}

func (s *Server) bellYawn(p *player, b blow) bool {
	y, _ := combat.Own[combat.BellYawn](b.skill)
	k, c := keeps[bellKept](s), bellSings(p, b)
	c.left = y.Most
	// The last to nod off may be one yawn after another.
	c.until += float64(y.Most) * (c.until - c.at)
	k.yawns = append(keepIf(k.yawns, func(c *bellSleep) bool { return c.by != p }), c)
	return false
}

// bellYawns passes each yawn on: a creature that has just fallen asleep makes
// the nearest one awake drowsy.
func (s *Server) bellYawns() {
	k := keeps[bellKept](s)
	k.yawns = keepIf(k.yawns, func(c *bellSleep) bool {
		if s.now >= c.until || c.left <= 0 || !c.by.here || c.by.in != c.in {
			return false
		}
		def, _ := combat.Own[combat.BellYawn](c.b.skill)
		sl := c.b.skill.Spot.Sleep
		for _, t := range s.things {
			if c.left <= 0 || c.yawned[t] || !c.sleeper(s, t) {
				continue
			}
			c.yawned[t] = true
			var next *thing
			for _, o := range s.things {
				if o == t || o.in != c.in || o.brain == nil || o.steady() || s.now < o.parts.sleepUntil || c.yawned[o] || !s.mayHurt(c.by, o, s.now) || flat(o.pos, t.pos) > def.Reach {
					continue
				}
				if next == nil || flat(o.pos, t.pos) < flat(next.pos, t.pos) {
					next = o
				}
			}
			if next == nil {
				continue
			}
			c.left--
			q := &next.parts
			q.sleepFrom, q.drowsy = s.now+sl.Drowsy, sl.Slow
			q.sleepUntil, q.sleepBy = q.sleepFrom+sl.Seconds, c.by.number
			s.thingStatus(next, proto.StatusDrowsy, q.sleepBy, q.drowsy, q.sleepFrom)
			e := areaSpot(c.by, c.b.family, c.b.n, twistLook(c.b.skill), combat.Area{Form: combat.Circle, At: t.pos, Radius: 1.2}, s.now, s.now+bellDrift)
			e.Vel = [3]float64{(next.pos[0] - t.pos[0]) / bellDrift, 0, (next.pos[2] - t.pos[2]) / bellDrift}
			s.tellSpot(c.in, c.by, e)
		}
		return true
	})
}

// bellSong rings the Evening Song, ring by ring, each from where the keeper is
// then.
func (s *Server) bellSong(p *player, b blow) bool {
	g, _ := combat.Own[combat.BellSong](b.skill)
	in := p.in
	for i, r := range g.Rings {
		at := b.lands + float64(i)*g.Every
		ring := func() {
			heard := s.bellRing(p, b, g, r, p.pos, at, i == 0)
			if i != len(g.Rings)-1 || !g.Again {
				return
			}
			s.bellLater(p, at+g.Every, func() {
				for _, o := range heard {
					if o != p && o.here && o.in == in && !o.down {
						s.bellRing(p, b, g, r, o.pos, at+g.Every, false)
					}
				}
			})
		}
		if i == 0 {
			ring()
			continue
		}
		s.bellLater(p, at, ring)
	}
	return true
}

// bellRing is one ring of the song round a place, and gives whom it reached.
func (s *Server) bellRing(p *player, b blow, g combat.BellSong, r combat.BellRing, at [3]float64, when float64, one bool) []*player {
	shown := bellRingShown
	if one && g.Again {
		shown = bellOverhead
	}
	s.bellSpot(p.in, p, b, at, r.Radius, when, shown, true)
	heard := s.bellHears(p.in, at, r.Radius, true)
	for _, o := range heard {
		s.bellWard(o, p, r.Absorb, g.Seconds, when)
	}
	return heard
}
