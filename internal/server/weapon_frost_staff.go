package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the parts only the Frost Staff has do (#469,
// docs/storyboards/frost-staff.md; their data is combat's
// weapon_frost_staff.go). No message is new: a stamp on an enemy is a spot that
// goes with it and its shatter a Patch, the ice round an enemy and the
// flake over a hushed one are Patches that go with it, and a ski jump is one
// that goes with its keeper, whose own game throws the body.

var (
	_ = doesOwn("overdue_stamp", ownHooks{Hit: (*Server).stampOverdue, Tick: (*Server).tickStamps, Drop: (*Server).dropFrost})
	_ = doesOwn("ski_ramp", ownHooks{Tick: (*Server).tickRamps})
	_ = doesOwn("snowman", ownHooks{Hit: (*Server).beSnowman, Tick: (*Server).tickSnowmen})
	_ = doesOwn("catching_cold", ownHooks{Touch: (*Server).chill, Tick: (*Server).tickColds})
	_ = doesOwn("ice_blocks", ownHooks{Hit: (*Server).iceOver, Touch: (*Server).iceBlock})
	_ = doesOwn("ice_shelf", ownHooks{Hit: (*Server).shelve})
	_ = doesOwn("indoor_voices", ownHooks{Touch: (*Server).hush, Tick: (*Server).tickHushed})
	_ = doesOwn("globe_shake", ownHooks{Hit: (*Server).shakeGlobe})
	_ = doesOwn("globe_rolls", ownHooks{Tick: (*Server).tickGlobes})
)

// frostKept is what they keep on a server.
type frostKept struct {
	stamps  []*overdue
	ramps   map[*spot]map[*player]*skier
	snowmen map[*player]*snowman
	colds   []*cold
	hushed  map[*thing]float64
	globes  map[*spot][3]float64 // where a globe that rolls was last
}

// overdue is one use of Overdue: its stamps, which shatter together.
type overdue struct {
	in     int
	by     *player
	skill  *combat.Skill
	family progress.Type
	n      int
	on     []*thing // each stamp's enemy; none for a stamp on the ground
	at     [][3]float64
	shown  []int
	until  float64
}

// stampOverdue puts the stamps on the enemies nearest the point.
func (s *Server) stampOverdue(p *player, b blow) bool {
	o, _ := combat.Own[combat.OverdueStamp](b.skill)
	sp := b.skill.Spot
	area := combat.Area{Form: combat.Circle, At: b.point, Radius: sp.Radius}
	var near []*thing
	for _, t := range s.things {
		if t.brain != nil && s.mayHurt(p, t, b.lands) && s.inside(t.in, area, t.pos, t.girth) {
			near = append(near, t)
		}
	}
	slices.SortStableFunc(near, func(a, c *thing) int {
		if flat(a.pos, b.point) < flat(c.pos, b.point) {
			return -1
		}
		return 1
	})
	near = near[:min(len(near), o.Marks)]
	u := &overdue{in: p.in, by: p, skill: b.skill, family: b.family, n: b.n, on: near, until: b.lands + sp.Seconds}
	tell := func(at [3]float64, chase int) {
		e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: at, Radius: o.Burst}, b.lands, u.until)
		e.Chase, e.Patch = chase, false // the shatter is the patch, and has the effect
		u.at, u.shown = append(u.at, at), append(u.shown, s.tellSpot(p.in, p, e))
	}
	for _, t := range near {
		tell(t.pos, t.id)
	}
	if len(near) == 0 {
		tell(b.point, 0)
	}
	k := keeps[frostKept](s)
	k.stamps = append(k.stamps, u)
	return true
}

func (s *Server) tickStamps() {
	k := keeps[frostKept](s)
	var now []*overdue
	k.stamps = keepIf(k.stamps, func(u *overdue) bool {
		for i, t := range u.on {
			if s.has(t) {
				u.at[i] = t.pos
			} else {
				u.until = min(u.until, s.now) // paid early: they all go
			}
		}
		if u.until > s.now {
			return true
		}
		now = append(now, u)
		return false
	})
	for _, u := range now {
		s.shatter(u)
	}
}

// shatter lets the stamps of one use go off at once.
func (s *Server) shatter(u *overdue) {
	for _, id := range u.shown {
		s.endShown(id, u.until)
	}
	if !u.by.here || u.by.in != u.in {
		return
	}
	o, _ := combat.Own[combat.OverdueStamp](u.skill)
	var areas []combat.Area
	for _, at := range u.at {
		a := combat.Area{Form: combat.Circle, At: at, Radius: o.Burst}
		areas = append(areas, a)
		s.showArea(u.in, u.by, u.family, u.n, twistLook(u.skill), a, u.until, u.until+burstShown)
	}
	for _, t := range slices.Clone(s.things) {
		hit := slices.ContainsFunc(areas, func(a combat.Area) bool { return s.inside(t.in, a, t.pos, t.girth) })
		if hit && s.mayHurt(u.by, t, u.until) && s.hurtBy(u.by, t, u.skill.Harm, u.until, proto.CauseSpot) {
			s.defeat(t, u.until)
		}
	}
}

// skier is a keeper on a path with a ramp: how far along it they are, when
// they last went on, and whether they have jumped.
type skier struct {
	along, went float64
	jumped      bool
}

// The ramp is the last rampLong blocks of the path. Who has gone on along
// it within the last stillGoing seconds is thrown.
const (
	rampLong   = 1.6
	stillGoing = 0.25
)

func (s *Server) tickRamps() {
	k := keeps[frostKept](s)
	for g := range k.ramps {
		if !slices.Contains(s.spots, g) {
			delete(k.ramps, g)
		}
	}
	for _, g := range s.spots {
		r, ok := combat.Own[combat.SkiRamp](g.skill)
		if !ok {
			continue
		}
		if k.ramps == nil {
			k.ramps = map[*spot]map[*player]*skier{}
		}
		if k.ramps[g] == nil {
			k.ramps[g] = map[*player]*skier{}
		}
		sin, cos := math.Sincos(g.yaw)
		for _, p := range s.players {
			if !p.here || p.in != g.in || p.down {
				continue
			}
			along := (p.pos[0]-g.at[0])*cos + (p.pos[2]-g.at[2])*sin
			w := k.ramps[g][p]
			if w == nil {
				w = &skier{along: along, went: math.Inf(-1)}
				k.ramps[g][p] = w
			}
			if along > w.along+0.01 {
				w.went = s.now
			}
			w.along = along
			if w.jumped || along < g.skill.Spot.Strip.Length-rampLong || s.now-w.went > stillGoing || !s.inside(p.in, g.area(), p.pos, physics.HalfWidth) {
				continue
			}
			w.jumped = true
			e := areaSpot(g.by, g.family, g.n, twistLook(g.skill), combat.Area{Form: combat.Circle, At: p.pos, Radius: 1}, s.now, s.now+r.Seconds)
			e.Follow, e.Yaw = p.number, g.yaw
			s.tellSpot(g.in, g.by, e)
		}
	}
}

// snowman is a keeper who stands still as one, until a moment.
type snowman struct {
	at    [3]float64
	until float64
	shown int
}

// budged is how far a snowman may be pushed and still be one, in blocks.
const budged = 0.3

func (s *Server) beSnowman(p *player, b blow) bool {
	d, _ := combat.Own[combat.Snowman](b.skill)
	k := keeps[frostKept](s)
	if k.snowmen == nil {
		k.snowmen = map[*player]*snowman{}
	}
	until := b.lands + d.Hide
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: p.pos, Radius: 0.8}, b.lands, until)
	e.Follow = p.number
	k.snowmen[p] = &snowman{at: p.pos, until: until, shown: s.tellSpot(p.in, p, e)}
	if until > p.parts.hiddenUntil {
		p.parts.hiddenUntil = until
		s.status(p, proto.StatusHidden, p.number, 0, until)
	}
	return false // and the snap itself
}

func (s *Server) tickSnowmen() {
	for _, p := range s.players {
		w := keeps[frostKept](s).snowmen[p]
		switch {
		case w == nil:
		case s.now >= w.until:
			delete(keeps[frostKept](s).snowmen, p)
		case flat(p.pos, w.at) > budged || len(p.blows) > 0:
			s.melt(p, w)
		}
	}
}

// melt ends a snowman before its time. A cloud they hide in as well keeps
// its own hiding.
func (s *Server) melt(p *player, w *snowman) {
	delete(keeps[frostKept](s).snowmen, p)
	s.endShown(w.shown, s.now)
	if p.parts.hiddenUntil == w.until {
		p.parts.hiddenUntil = s.now
		s.status(p, proto.StatusHidden, p.number, 0, s.now)
	}
}

// iceOver shows the ice on the ground of a circle that freezes, for as long
// as who it froze stands still.
func (s *Server) iceOver(p *player, b blow) bool {
	if d, _ := combat.Own[combat.IceBlocks](b.skill); d.Ground {
		area := combat.Area{Form: combat.Circle, At: p.pos, Radius: b.skill.Around}
		s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+b.skill.Stop)
	}
	return false
}

// iceBlock shows the ice round a creature that a skill stopped.
func (s *Server) iceBlock(p *player, t *thing, k *combat.Skill, at float64) {
	s.showIce(p, t, k, at, at+k.Stop)
}

func (s *Server) showIce(p *player, t *thing, k *combat.Skill, at, until float64) {
	if t.steady() {
		return
	}
	e := areaSpot(p, progress.FrostStaff, s.placeOf(p, k), twistLook(k), combat.Area{Form: combat.Circle, At: t.pos, Radius: t.girth + tagWider}, at, until)
	e.Chase = t.id
	s.tellSpot(t.in, p, e)
}

// cold is a Cold Snap that goes on from one enemy to the next.
type cold struct {
	by     *player
	skill  *combat.Skill
	def    combat.CatchingCold
	from   float64 // the hit it is of
	left   int
	frozen map[*thing]float64 // until when
}

func (s *Server) chill(p *player, t *thing, k *combat.Skill, at float64) {
	if t.steady() {
		return
	}
	d, _ := combat.Own[combat.CatchingCold](k)
	kept := keeps[frostKept](s)
	i := slices.IndexFunc(kept.colds, func(c *cold) bool { return c.by == p && c.from == at })
	if i < 0 {
		kept.colds = append(kept.colds, &cold{by: p, skill: k, def: d, from: at, left: d.Times, frozen: map[*thing]float64{}})
		i = len(kept.colds) - 1
	}
	kept.colds[i].frozen[t] = at + k.Stop
}

// bumps is how near two creatures touch, in blocks between their sides.
const bumps = 0.5

func (s *Server) tickColds() {
	k := keeps[frostKept](s)
	k.colds = keepIf(k.colds, func(c *cold) bool {
		for t, until := range c.frozen {
			if s.now >= until || !s.has(t) {
				delete(c.frozen, t)
			}
		}
		if len(c.frozen) == 0 || c.left == 0 {
			return false
		}
		for _, t := range slices.Clone(s.things) {
			if _, is := c.frozen[t]; is || c.left == 0 || t.steady() || !s.mayHurt(c.by, t, s.now) || s.now < t.parts.stopUntil {
				continue
			}
			for o := range c.frozen {
				if o.in == t.in && flat(o.pos, t.pos) <= o.girth+t.girth+bumps {
					c.left--
					c.frozen[t] = s.now + c.def.Stop
					s.stop(t, c.by, c.def.Stop, s.now)
					s.showIce(c.by, t, c.skill, s.now, s.now+c.def.Stop)
					break
				}
			}
		}
		return true
	})
}

// shelve puts the shelf of ice up. The shush itself comes too.
func (s *Server) shelve(p *player, b blow) bool {
	d, _ := combat.Own[combat.IceShelf](b.skill)
	k := *b.skill
	k.Harm, k.Raise = 0, d.Raised()
	b.skill = &k
	s.raiseSolid(p, b)
	return false
}

// hush keeps a creature from starting an attack, with a flake over it.
func (s *Server) hush(p *player, t *thing, k *combat.Skill, at float64) {
	if t.steady() {
		return
	}
	d, _ := combat.Own[combat.IndoorVoices](k)
	kept := keeps[frostKept](s)
	if kept.hushed == nil {
		kept.hushed = map[*thing]float64{}
	}
	until := at + d.Seconds
	if until <= kept.hushed[t] {
		return
	}
	kept.hushed[t] = until
	s.showIce(p, t, k, at, until)
}

func (s *Server) tickHushed() {
	k := keeps[frostKept](s)
	for t, until := range k.hushed {
		if s.now >= until || !s.has(t) {
			delete(k.hushed, t)
			continue
		}
		t.brain.ready = max(t.brain.ready, until)
	}
}

// shakeGlobe tosses whoever is in the keeper's own globe.
func (s *Server) shakeGlobe(p *player, b blow) bool {
	d, _ := combat.Own[combat.GlobeShake](b.skill)
	for _, g := range s.spots {
		if g.by != p || g.in != p.in || g.dark || g.skill.ID != b.skill.ID || g.family != b.family || b.lands > g.until {
			continue
		}
		s.showArea(g.in, p, b.family, b.n, twistLook(b.skill), g.area(), b.lands, b.lands+shakeShown)
		for _, t := range s.things {
			if t.brain != nil && s.mayHurt(p, t, b.lands) && s.inside(t.in, g.area(), t.pos, t.girth) {
				s.toss(t, d.Toss, b.lands)
			}
		}
	}
	return true
}

// shakeShown is how long a shaken globe shakes, in seconds.
const shakeShown = 0.6

// tickGlobes carries the enemies in a globe that rolls along with it.
func (s *Server) tickGlobes() {
	k := keeps[frostKept](s)
	for g := range k.globes {
		if !slices.Contains(s.spots, g) {
			delete(k.globes, g)
		}
	}
	for _, g := range s.spots {
		d, ok := combat.Own[combat.GlobeRolls](g.skill)
		if !ok {
			continue
		}
		was, seen := k.globes[g]
		if k.globes == nil {
			k.globes = map[*spot][3]float64{}
		}
		k.globes[g] = g.at
		if !seen {
			continue
		}
		area := g.area()
		area.At = was
		n := 0
		for _, t := range s.things {
			if n == d.Carries {
				break
			}
			if t.brain != nil && !t.steady() && s.mayHurt(g.by, t, s.now) && s.inside(t.in, area, t.pos, t.girth) {
				n++
				s.shift(t, [3]float64{t.pos[0] + g.at[0] - was[0], t.pos[1], t.pos[2] + g.at[2] - was[2]})
			}
		}
	}
}

// dropFrost forgets a keeper who fell or left. The spots and the shapes of
// theirs that are left go as every weapon's do.
func (s *Server) dropFrost(p *player) {
	k := keeps[frostKept](s)
	k.stamps = keepIf(k.stamps, func(u *overdue) bool {
		if u.by == p {
			for _, id := range u.shown {
				s.endShown(id, s.now)
			}
		}
		return u.by != p
	})
	if w := k.snowmen[p]; w != nil {
		s.endShown(w.shown, s.now)
		delete(k.snowmen, p)
	}
	k.colds = keepIf(k.colds, func(c *cold) bool { return c.by != p })
	for _, on := range k.ramps {
		delete(on, p)
	}
}

// slides lets a dash that starts on a friend's ice, or reaches it, go
// farther (combat.Mix.Longer: The Long Slide).
func (s *Server) slides(p *player, b blow) blow {
	m := b.skill.Move
	if m == nil || m.Back || b.skill.Harm <= 0 {
		return b
	}
	dash := combat.Area{Form: combat.Strip, At: b.from, Length: m.Blocks, Width: b.skill.Across(), Facing: b.yaw}
	for _, x := range s.mixTable().With(b.family, b.skill) {
		if x.Longer == 0 {
			continue
		}
		for _, g := range s.spots {
			if s.mixable(x, castKey{p, b.family, b.n, b.lands}, g, s.now) && dash.Meets(g.area()) {
				b.skill = x.Slid(b.skill)
				s.mixed(x, castKey{p, b.family, b.n, b.lands}, g, p.pos, s.now)
				dash.Length = b.skill.Move.Blocks
				s.asMix(x, func() { s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), dash, b.lands, b.lands+mixShown) })
				return b
			}
		}
	}
	return b
}
