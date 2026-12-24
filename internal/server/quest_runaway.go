package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Things that run, each its own way (quest.Spot.Does). In a chase every spot
// of the prop is one of them, caught once. What creeps after a keeper is
// brought by walking and not by hand (carry).
//
// Each has breath for a few runs only. After the Show hint the nearest one
// waits to be taken, and what creeps comes along whoever looks at it.

const (
	flyHigh    = 3.0 // how high a thing flies over the straight way
	slowRound  = 4.0 // the ring the slow one flies, in blocks from its place
	slowSpeed  = 3.0
	slowHigh   = 1.5
	unseenHigh = 6.0 // how high the shy one is while somebody looks
	unseenUp   = 5.0 // how fast it goes up, and down
	unseenLow  = 2.0 // from here down it can be taken
	unseenFar  = 24.0

	sneezeWarn = 1.6 // seconds of "ah, ah" before the choo
	sneezeFar  = 6.0 // blocks it flies back
	sneezeRest = 1.0
	sneezeWide = 3.0 // creatures so near are blown back (cmd/emberkeep draws the circle)
	sneezeBlow = 3.0 // by so many blocks

	creepNear  = 12.0 // how near a keeper must have been for it to come along
	creepLooks = 11.0 // from how far a look stops it
	creepGap   = 2.2  // how far behind it stays
	creepSpeed = 7.5
	creepFlees = 6.0
	creepShy   = 6.0 // it backs off from one who looks from nearer than this
	crumbEvery = 0.8
	crumbsMost = 600
)

// runaway is one of the things of a chase.
type runaway struct {
	at    [3]float64
	yaw   float64
	runs  int
	on    bool       // flying to to
	from  [3]float64 // where it took off
	to    [3]float64
	high  float64 // over its place, for the shy one
	rest  float64 // it does nothing before this
	ahBy  float64 // when it sneezes, 0 for no sneeze coming
	dizzy float64 // it sits dizzy until this; 0 is not dizzy
}

// runaways says whether a step's chase is of things that each run their own
// way.
func runaways(v questView) bool {
	if v.s.Chase == nil || v.s.Chase.Prop == "" {
		return false
	}
	pr, ok := v.q.Prop(v.s.Chase.Prop)
	return ok && slices.ContainsFunc(pr.Spots, func(sp quest.Spot) bool { return sp.Does != "" })
}

// runAll moves the runaways of a keeper's step.
func (s *Server) runAll(p *player, v questView, dt float64) {
	pr, _ := v.q.Prop(v.s.Chase.Prop)
	m := p.moreOf(v)
	if m.runs == nil {
		m.runs = map[int]*runaway{}
	}
	tired := s.tired(p, v)
	for n := 1; n <= len(pr.Spots); n++ {
		home, ok := s.spotAt(p, v, pr.ID, n)
		if !ok || slices.Contains(v.e.Marks, pr.Mark(n)) {
			continue
		}
		w := m.runs[n]
		if w == nil {
			w = &runaway{at: home}
			m.runs[n] = w
		}
		if n == tired {
			s.lands(p, w)
		} else {
			s.runsOff(p, v, pr, n, w, home, dt)
		}
		if isNear(p.pos, w.at, catchNear) && s.catchOne(p, v, n, catchNear) {
			return // v is of before it
		}
	}
}

// tired gives the runaway that waits to be taken after the Show hint: the
// nearest. 0 is none.
func (s *Server) tired(p *player, v questView) int {
	if !p.eased(v) {
		return 0
	}
	best, far := 0, math.Inf(1)
	pr, _ := v.q.Prop(v.s.Chase.Prop)
	for n, w := range p.q.more.runs {
		if d := flat(p.pos, w.at); !slices.Contains(v.e.Marks, pr.Mark(n)) && (d < far || d == far && n < best) {
			best, far = n, d
		}
	}
	return best
}

// lands puts a runaway down where it is, and there it stays.
func (s *Server) lands(p *player, w *runaway) {
	if w.on || w.high > 0 {
		w.on, w.high = false, 0
		w.at = s.floorBy(p.in, w.at)
	}
	w.ahBy = 0
	if w.dizzy > 0 {
		w.dizzy = math.Inf(1)
	}
}

// runsOff lets a runaway do what it does.
func (s *Server) runsOff(p *player, v questView, pr quest.Prop, n int, w *runaway, home [3]float64, dt float64) {
	switch pr.Spots[n-1].Does {
	case quest.DoesHops:
		t := questThing{v.q.ID, pr.ID, n}
		if h := p.q.hops[t]; (h == nil || h.n < hopMost && s.now >= h.next) && isNear(p.pos, w.at, hopNear) {
			s.hopAway(p, t, w.at)
		}
		if h := p.q.hops[t]; h != nil {
			w.at, w.yaw = h.at, h.yaw
		}
	case quest.DoesFar:
		s.fliesFar(p, v, w, dt)
	case quest.DoesSlow:
		a := s.now * slowSpeed / slowRound
		sin, cos := math.Sincos(a)
		w.at = [3]float64{home[0] + cos*slowRound, home[1] + slowHigh, home[2] + sin*slowRound}
		w.yaw = a + math.Pi/2
	case quest.DoesUnseen:
		if p.sees(w.at, unseenFar) {
			w.high = min(unseenHigh, w.high+unseenUp*dt)
		} else {
			w.high = max(0, w.high-unseenUp*dt)
		}
		w.at = [3]float64{home[0], home[1] + w.high, home[2]}
	case quest.DoesSneezes:
		s.sneezes(p, w)
	}
}

// fliesFar takes the one that flies away to the place of the path that is
// farthest from the keeper, over their heads.
func (s *Server) fliesFar(p *player, v questView, w *runaway, dt float64) {
	if !w.on {
		if w.runs >= runMost || !isNear(p.pos, w.at, runNear) {
			return
		}
		far, scene := -1.0, v.q.SceneOf(v.i)
		for _, pl := range v.s.Chase.Path {
			if at, ok := s.questPlace(p, v.q, scene, pl); ok && at.in == p.in && flat(p.pos, at.at) > far {
				far, w.to = flat(p.pos, at.at), at.at
			}
		}
		if far < runNear {
			w.runs = runMost // nowhere to fly to
			return
		}
		w.on, w.from = true, w.at
		w.runs++
	}
	all, gone := flat(w.from, w.to), flat(w.from, w.at)+runSpeed*dt
	w.yaw = math.Atan2(w.to[2]-w.from[2], w.to[0]-w.from[0])
	if all == 0 || gone >= all {
		w.at, w.on = w.to, false
		return
	}
	k := gone / all
	for i := range w.at {
		w.at[i] = w.from[i] + (w.to[i]-w.from[i])*k
	}
	w.at[1] += flyHigh * min(1, 4*k*(1-k)*2)
}

// sneezes goes "ah, ah" as a keeper comes near, flies back with the choo and
// sits dizzy for a while. It hurts nobody: a creature near it is blown back.
func (s *Server) sneezes(p *player, w *runaway) {
	switch {
	case w.dizzy > 0:
		if s.now >= w.dizzy {
			w.dizzy, w.rest = 0, s.now+sneezeRest
		}
	case w.ahBy > 0:
		if s.now < w.ahBy {
			return
		}
		for _, t := range s.things {
			if t.in == p.in && isNear(t.pos, w.at, sneezeWide) {
				s.shove(t, w.at, sneezeBlow)
			}
		}
		away := math.Atan2(w.at[2]-p.pos[2], w.at[0]-p.pos[0])
		for _, turn := range [...]float64{0, 0.7, -0.7, 1.4, -1.4, 2.4, -2.4, math.Pi} {
			if to, ok := s.stepTo(p.in, w.at, away+turn, sneezeFar); ok {
				w.at, w.yaw = to, away+turn
				break
			}
		}
		w.ahBy, w.dizzy = 0, s.now+quest.DizzyFor
	case s.now >= w.rest && isNear(p.pos, w.at, runNear):
		w.ahBy = s.now + sneezeWarn
	}
}

// ready says whether a runaway can be taken now.
func (s *Server) ready(p *player, v questView, n int, w *runaway) bool {
	if s.tired(p, v) == n {
		return true
	}
	pr, _ := v.q.Prop(v.s.Chase.Prop)
	switch pr.Spots[n-1].Does {
	case quest.DoesSneezes:
		return w.dizzy > 0
	case quest.DoesUnseen:
		return w.high <= unseenLow
	}
	return !w.on
}

// catchOne catches one of the runaways, if it is within so many blocks and
// can be taken.
func (s *Server) catchOne(p *player, v questView, n int, reach float64) bool {
	w := p.q.more.runs[n]
	if w == nil || !isNear(p.pos, w.at, reach) || !s.ready(p, v, n, w) {
		return false
	}
	return s.credit(p, v, quest.Did{What: quest.DidCatch, Prop: v.s.Chase.Prop, Spot: n}) != quest.Nothing
}

// runawayAt says how one of the runaways is, or false for one that is not
// there yet. Its moment is the sneeze that comes, and Flip that it sits dizzy
// until then.
func (s *Server) runawayAt(p *player, v questView, n int, e *proto.QuestProp) bool {
	if !p.looksAt(v) || p.q.more.key != v.key() || p.q.more.runs[n] == nil {
		return false
	}
	w := p.q.more.runs[n]
	e.Pos, e.Yaw = w.at, w.yaw
	switch {
	case w.dizzy > 0:
		e.Flip = true
		if !math.IsInf(w.dizzy, 1) {
			e.From, e.Until = w.dizzy-quest.DizzyFor, w.dizzy
		}
	case w.ahBy > 0:
		e.From, e.Until = w.ahBy-sneezeWarn, w.ahBy
	case s.tired(p, v) == n:
		pr, _ := v.q.Prop(v.s.Chase.Prop)
		e.Flip = pr.Spots[n-1].Does == quest.DoesSneezes // it stays dizzy
	}
	return true
}

func (s *Server) marksRunaways(p *player, v questView, on func(proto.QuestProp)) {
	tired := s.tired(p, v)
	for _, e := range s.questProps(p, v) {
		if e.Prop == v.s.Chase.Prop && (tired == 0 || tired == e.Spot) {
			on(e)
		}
	}
}

// --- What creeps after ---

// creeper is a thing that comes along behind a keeper, by the way they went:
// so it finds every stair and door that they did.
type creeper struct {
	at     [3]float64
	yaw    float64
	crumbs [][3]float64
	next   int // the crumb it goes to
	seen   bool
	comes  bool // it has begun to come along
}

// creepAll moves the things of a carry step that creep after a keeper, and
// brings those that are where they go.
func (s *Server) creepAll(p *player, v questView, dt float64) {
	pr, _ := v.q.Prop(v.s.Carry.Prop)
	m := p.moreOf(v)
	for i, sp := range pr.Spots {
		n := i + 1
		if sp.Does != quest.DoesCreeps || slices.Contains(v.e.Marks, pr.Mark(n)) {
			continue
		}
		c := m.creeps[n]
		if c == nil {
			home, ok := s.spotAt(p, v, pr.ID, n)
			if !ok {
				continue
			}
			c = &creeper{at: home, crumbs: [][3]float64{home}}
			if m.creeps == nil {
				m.creeps = map[int]*creeper{}
			}
			m.creeps[n] = c
		}
		s.creep(p, v, c, dt)
		if c.comes && flat(p.pos, c.at) <= creepShy && s.isAt(p, v, v.s.Carry.To) {
			s.credit(p, v, quest.Did{What: quest.DidBring, Prop: pr.ID, Spot: n})
			return // v is of before it
		}
	}
}

func (s *Server) creep(p *player, v questView, c *creeper, dt float64) {
	if !c.comes {
		if !isNear(p.pos, c.at, creepNear) {
			return
		}
		c.comes = true
	}
	if last := c.crumbs[len(c.crumbs)-1]; apart3(last, p.pos) >= crumbEvery && len(c.crumbs) < crumbsMost {
		c.crumbs = append(c.crumbs, p.pos)
	}
	c.seen = !p.eased(v) && p.sees(c.at, creepLooks) && math.Abs(p.pos[1]-c.at[1]) <= questTall
	if c.seen {
		if flat(p.pos, c.at) < creepShy && c.next > 0 && c.toward(c.crumbs[c.next-1], creepFlees*dt) {
			c.next-- // back the way it came
		}
		c.yaw = math.Atan2(p.pos[2]-c.at[2], p.pos[0]-c.at[0])
		return
	}
	step := creepSpeed * dt
	if left := len(c.crumbs) - c.next; float64(left)*crumbEvery > 12 {
		step *= 2.5 // it hurries, not to be left out
	}
	for step > 0 && c.next < len(c.crumbs) && apart3(c.at, p.pos) > creepGap {
		to := c.crumbs[c.next]
		d := apart3(c.at, to)
		if d > 12 {
			c.at, d = to, 0 // the keeper went by no road
		}
		if !c.toward(to, step) {
			return
		}
		step -= d
		c.next++
	}
	if len(c.crumbs) >= crumbsMost && c.next > crumbsMost/2 {
		c.crumbs, c.next = slices.Clone(c.crumbs[c.next-1:]), 1
	}
}

// toward moves it, and says whether it is there.
func (c *creeper) toward(to [3]float64, far float64) bool {
	w := questWalk{pos: c.at, yaw: c.yaw}
	there := w.goTo(to, far)
	c.at, c.yaw = w.pos, w.yaw
	return there
}

func apart3(a, b [3]float64) float64 { return math.Hypot(flat(a, b), a[1]-b[1]) }

// marksCreeper puts the mark on what is to come along, and once it does on
// where it goes.
func (s *Server) marksCreeper(p *player, v questView, place func(quest.Place)) bool {
	if v.s.Carry == nil || !p.looksAt(v) || p.q.more.key != v.key() {
		return false
	}
	for _, c := range p.q.more.creeps {
		if c.comes {
			place(v.s.Carry.To)
			return true
		}
	}
	return false
}
