package server

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the Throwing Axes' own parts do (#469,
// docs/storyboards/throwing-axes.md; their numbers are combat's
// weapon_throwing_axes.go).

var (
	_ = doesOwn("cleaver_way", ownHooks{Hit: (*Server).cleaversHome, Touch: (*Server).cleaverCarries, Tick: (*Server).flyCleavers, Drop: (*Server).dropCleavers})
	_ = doesOwn("cleaver_slide", ownHooks{Hit: (*Server).cleaverSlide})
	_ = doesOwn("cleaver_chop", ownHooks{Hit: (*Server).cleaverChop, Touch: (*Server).cleaverSalad})
	_ = doesOwn("cleaver_pan", ownHooks{Hit: (*Server).cleaverPan, Touch: (*Server).cleaverEgg})
	_ = doesOwn("cleaver_sink", ownHooks{Hit: (*Server).cleaverSink})
)

// cleaver is one on a way of its own: by some places, and then home (Long
// Way Home), or round its keeper's back and out again.
type cleaver struct {
	shot *shot
	k    *combat.Skill
	by   [][3]float64
	home *home
	// Out Again's: which of how many it is, and whether it goes round its
	// keeper's back now.
	i, n  int
	round bool
}

// cleaversKept is what the cleavers keep: those on their way, the middle that
// each keeper's close in on, and the pans that still bounce.
type cleaversKept struct {
	ways   []*cleaver
	middle map[*player]*cleaverMiddle
	pans   map[int]*shot
}

// cleaverMiddle is the line from a keeper that a whistle's cleavers carry
// to, and how far each creature was carried.
type cleaverMiddle struct {
	at      [3]float64
	yaw     float64
	carried map[*thing]float64
}

// How a cleaver lies and goes round, in blocks: over the ground where it
// landed, how near its keeper it turns, and how far from them it goes round.
const (
	cleaverLies  = 0.35
	cleaverTurns = 1.6
	cleaverRound = 1.3
)

// cleaversHome calls the cleavers home by a way of their own. It says no
// when they come straight.
func (s *Server) cleaversHome(p *player, b blow) bool {
	w, _ := combat.Own[combat.CleaverWay](b.skill)
	if w.Wide == 0 && w.Out == 0 {
		return false
	}
	var mine []*mark
	s.parts.marks = keepIf(s.parts.marks, func(m *mark) bool {
		if m.by != p || m.in != p.in {
			return true
		}
		mine = append(mine, m)
		return false
	})
	if len(mine) == 0 {
		return true
	}
	rc := b.skill.Recall
	k := *b.skill
	k.Shot = &combat.Shot{Speed: rc.Speed, Width: rc.Width, Range: homeMost}
	h := &home{hits: map[*thing]int{}, most: rc.MostHits}
	kept := keeps[cleaversKept](s)
	mid := &cleaverMiddle{at: p.pos, carried: map[*thing]float64{}}
	var x, z float64
	for _, m := range mine {
		x, z = x+m.at[0]-p.pos[0], z+m.at[2]-p.pos[2]
	}
	if mid.yaw = b.yaw; math.Hypot(x, z) > 0.5 {
		mid.yaw = math.Atan2(z, x)
	}
	if kept.middle == nil {
		kept.middle = map[*player]*cleaverMiddle{}
	}
	kept.middle[p] = mid
	for i, m := range mine {
		f := *m.shot
		f.pos, f.on, f.family, f.n, f.hit, f.gone, f.at, f.last = m.at, nil, b.family, b.n, nil, 0, b.lands, b.lands
		f.skill = &k
		c := &cleaver{shot: &f, k: &k, home: h, i: i, n: len(mine)}
		if w.Wide > 0 {
			c.by = mid.loop(m.at, chest(p.pos), w.Wide, i)
		}
		kept.ways = append(kept.ways, c)
		s.tellCleaver(c, b.lands)
	}
	return true
}

// loop gives the places a cleaver swings out by, from where it lies to its
// keeper: to the side of the middle it lies on, and one that lies on it
// goes to each side in turn.
func (m *cleaverMiddle) loop(from, to [3]float64, wide float64, i int) (by [][3]float64) {
	sin, cos := math.Sincos(m.yaw)
	side := -(from[0]-m.at[0])*sin + (from[2]-m.at[2])*cos
	way := math.Copysign(1, side)
	if math.Abs(side) < 0.5 {
		way = float64(1 - 2*(i%2))
	}
	wide = way * min(wide, 1+flat(from, to)/2)
	for _, u := range []float64{0.25, 0.5, 0.75} {
		at, out := from, wide*4*u*(1-u)
		for j := range at {
			at[j] += (to[j] - from[j]) * u
		}
		at[0] -= sin * out
		at[2] += cos * out
		by = append(by, at)
	}
	return by
}

// tellCleaver tells where a cleaver goes now: to its next place, or home.
func (s *Server) tellCleaver(c *cleaver, when float64) {
	f := c.shot
	e := proto.ShotTurned{ID: f.id, How: proto.ShotReturns, Pos: f.pos, Speed: c.k.Shot.Speed, At: when}
	to := chest(f.by.pos)
	if len(c.by) > 0 {
		e.How, to = proto.ShotHops, c.by[0]
	}
	e.Dir, e.Range = toward(f.pos, to)
	e.Range = max(e.Range, 0.01)
	f.dir, f.turn = e.Dir, &e
	s.tellIn(f.in, nil, e)
}

// flyCleavers moves the cleavers on their ways, rings the gongs whose pan has
// stopped, and lays on the ground those that landed on nothing.
func (s *Server) flyCleavers() {
	kept := keeps[cleaversKept](s)
	kept.ways = keepIf(kept.ways, func(c *cleaver) bool { return !s.flyCleaver(c) })
	s.takeFlights()
	s.cleaverGongs(kept)
	s.cleaversLie()
	for p := range kept.middle {
		if !p.here {
			delete(kept.middle, p)
		}
	}
}

// flyCleaver moves one on to now, and says whether it is done: it goes on
// as a shot, or is gone.
func (s *Server) flyCleaver(c *cleaver) bool {
	f := c.shot
	left := (s.now - f.last) * c.k.Shot.Speed
	f.last = s.now
	for left > 1e-9 {
		if !f.by.here || f.by.in != f.in || f.gone > homeMost {
			s.tellIn(f.in, nil, proto.ShotEnded{ID: f.id, Pos: f.pos})
			return true
		}
		to, near := chest(f.by.pos), cleaverTurns
		if len(c.by) > 0 {
			to, near = c.by[0], 0
		}
		dir, d := toward(f.pos, to)
		if d <= near+1e-9 {
			if s.cleaverThere(c, s.now-left/c.k.Shot.Speed) {
				return true
			}
			continue
		}
		step := min(left, shotStep, d-near)
		from, gone := f.pos, f.gone
		for i := range f.pos {
			f.pos[i] += dir[i] * step
		}
		left -= step
		f.gone += step
		f.dir = dir
		s.shotProps(f, from, f.pos)
		for _, m := range s.pierced(f, from, f.pos, gone, 0, false) {
			if c.home.hits[m.t] < c.home.most {
				c.home.hits[m.t]++
				hit := *f
				hit.at = s.now - gone/c.k.Shot.Speed // it is there now, whatever way it came
				s.shotHurts(&hit, m.t, gone)
			}
		}
	}
	return false
}

// cleaverThere is a cleaver that has come to the next place on its way, and
// says whether it goes on as a shot of its own.
func (s *Server) cleaverThere(c *cleaver, when float64) bool {
	f := c.shot
	w, _ := combat.Own[combat.CleaverWay](c.k)
	switch {
	case len(c.by) > 0:
		if c.by = c.by[1:]; len(c.by) > 0 || !c.round && w.Out > 0 {
			break
		}
		if c.round {
			s.cleaverOut(c, w, when)
			return true
		}
		if !s.turnHome(f, c.k, when, c.home) {
			s.tellIn(f.in, nil, proto.ShotTurned{ID: f.id, How: proto.ShotCaught, Pos: f.pos, At: when})
		}
		return true
	default: // Out Again: a hairpin round the back
		c.round = true
		at := chest(f.by.pos)
		sin, cos := math.Sincos(f.by.yaw)
		way := cleaverRound * float64(1-2*(c.i%2))
		p := func(along, right float64) [3]float64 {
			return [3]float64{at[0] + along*cos - right*sin, at[1], at[2] + along*sin + right*cos}
		}
		c.by = [][3]float64{p(0, way), p(-cleaverRound, 0), p(0, -way)}
	}
	s.tellCleaver(c, when)
	return false
}

// cleaverApart is how far apart cleavers go out again, in radians.
const cleaverApart = 12 * math.Pi / 180

// cleaverOut sends one out a second time, the way its keeper aims now, and
// it sticks where it lands.
func (s *Server) cleaverOut(c *cleaver, w combat.CleaverWay, when float64) {
	k := *c.k
	k.Harm = w.OutHarm
	k.Shot = &combat.Shot{Speed: c.k.Shot.Speed, Range: w.Out, Width: c.k.Shot.Width, Pierce: true, Sticks: cleaverSticks(s.weaponOf(progress.ThrowingAxes))}
	way := combat.Aside(combat.WayTo(c.shot.by.aim, c.shot.by.rise), (float64(c.i)-float64(c.n-1)/2)*cleaverApart)
	dir, _ := toward(c.shot.pos, along(chest(c.shot.by.pos), way, w.Out)) // from the keeper's side to the line before them
	s.turnShot(c.shot, proto.ShotHops, nil, &k, dir, w.Out, when)
}

// cleaverSticks gives how a tossed cleaver sticks: the basic attack's.
func cleaverSticks(w *combat.Weapon) *combat.Stick {
	if w != nil && w.Basic.Shot != nil && w.Basic.Shot.Sticks != nil {
		return w.Basic.Shot.Sticks
	}
	return &combat.Stick{Seconds: 8, Most: 4}
}

// cleaverCarries brings what a Long Way Home meets toward the middle.
func (s *Server) cleaverCarries(p *player, t *thing, k *combat.Skill, _ float64) {
	w, _ := combat.Own[combat.CleaverWay](k)
	m := keeps[cleaversKept](s).middle[p]
	if w.Carry == 0 || m == nil || t.steady() {
		return
	}
	sin, cos := math.Sincos(m.yaw)
	side := -(t.pos[0]-m.at[0])*sin + (t.pos[2]-m.at[2])*cos
	over := math.Copysign(min(math.Abs(side), w.Carry-m.carried[t]), side)
	if math.Abs(over) < 0.05 {
		return
	}
	m.carried[t] += math.Abs(over)
	s.shift(t, [3]float64{t.pos[0] + sin*over, t.pos[1], t.pos[2] - cos*over})
}

// dropCleavers takes away what is on its way of a keeper who fell or left.
func (s *Server) dropCleavers(p *player) {
	kept := keeps[cleaversKept](s)
	kept.ways = keepIf(kept.ways, func(c *cleaver) bool {
		if c.shot.by == p {
			s.tellIn(c.shot.in, nil, proto.ShotEnded{ID: c.shot.id, Pos: c.shot.pos})
		}
		return c.shot.by != p
	})
	delete(kept.middle, p)
}

// cleaversLie lets the cleavers that stuck in nobody and in no wall down to
// the ground, and those whose creature is gone.
func (s *Server) cleaversLie() {
	for _, m := range s.parts.marks {
		if m.shot.family != progress.ThrowingAxes || m.on != nil || m.shot.hitOn.Hit == proto.HitBlock {
			continue
		}
		down, _, ground := solidBetween(s.blocksOf(m.in), m.at, [3]float64{m.at[0], m.at[1] - 24, m.at[2]})
		if y := down[1] + cleaverLies; ground && math.Abs(m.at[1]-y) > 0.02 {
			m.at[1] = y
			s.tellIn(m.in, nil, m.stuck())
		}
	}
}

// traySurf is how wide a tray under a keeper's feet is told, in blocks: only
// a look, and narrower than one that is held up.
const traySurf = 0.8

// cleaverSlide is what a slide leaves: a tray held up at its end, or the
// cleavers dropped along it in place of the throw.
func (s *Server) cleaverSlide(p *player, b blow) bool {
	c, _ := combat.Own[combat.CleaverSlide](b.skill)
	if c.Tray > 0 {
		up := b
		up.lands += max(0, c.Seconds-b.skill.Act.HitTime())
		if up.lands > b.lands { // the games show the tray under the feet until then
			e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: p.pos, Radius: traySurf}, b.lands, up.lands)
			e.Follow = p.number
			s.tellSpot(p.in, p, e)
		}
		s.axeLater(p, up.lands, func() {
			s.putParry(p, up, &combat.Parry{Shots: combat.Shots{Does: combat.ShotTurn, Harm: c.TrayHarm}, Arc: combat.TrayArc, Radius: combat.TrayReach, Seconds: c.Tray})
		})
	}
	if c.Drops == 0 {
		// It goes to what they aimed at, wherever the slide has taken them.
		if t := s.cleaverTarget(p, b, b.from, 2*b.skill.Shot.Assist); t != nil {
			b.yaw = math.Atan2(t.pos[2]-p.pos[2], t.pos[0]-p.pos[0])
			at := chest(t.pos)
			b.rise, b.target = math.Atan2(at[1]-p.pos[1]-shotRise, flat(at, p.pos)), &at
		}
		s.fire(p, b)
		s.loose(p, b)
		return true
	}
	from, to := b.from, p.pos
	if flat(from, to) < 1 { // against a wall: one to each side
		sin, cos := math.Sincos(b.yaw)
		from = [3]float64{to[0] + sin*1.2, to[1], to[2] - cos*1.2}
		to = [3]float64{to[0] - sin*1.2, to[1], to[2] + cos*1.2}
	}
	for i := range c.Drops {
		at, u := from, 1.0
		if c.Drops > 1 {
			u = float64(i) / float64(c.Drops-1)
		}
		for j := range at {
			at[j] += (to[j] - from[j]) * u
		}
		const falls = shotRise - cleaverLies
		f := s.startShot(p, p.in, b.skill, b.family, b.n, chest(at), [3]float64{0, -1, 0}, falls, b.lands)
		f.pos[1], f.gone = at[1]+cleaverLies, falls
		s.afterShot(f) // it lies there
		area := combat.Area{Form: combat.Circle, At: at, Radius: c.Near}
		s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+burstShown)
		s.strikeArea(p, area, b.skill.Harm, b.lands, proto.CauseShot, nil)
	}
	return true
}

// cleaverChop throws the cleavers one, two, three: left, right and the
// middle, or all of them at one enemy.
func (s *Server) cleaverChop(p *player, b blow) bool {
	c, _ := combat.Own[combat.CleaverChop](b.skill)
	sh := *b.skill.Shot
	k := *b.skill
	k.Shot = &sh
	n, spread := max(1, sh.Count), sh.Spread
	sh.Count, sh.Spread = 0, 0
	ways := make([]float64, n)
	for i := range ways {
		ways[i] = (float64(i) - float64(n-1)/2) * spread
	}
	// The middle one last.
	slices.SortStableFunc(ways, func(a, b float64) int { return cmp.Compare(math.Abs(b), math.Abs(a)) })
	var target *thing
	if c.Hooks {
		target = s.cleaverTarget(p, b, p.pos, spread+sh.Assist)
	}
	for i, off := range ways {
		one := b
		one.skill, one.lands = &k, b.lands+c.Every*float64(i)
		assist := 0.0
		if i == n-1 {
			assist = sh.Assist
		} else {
			one.skill = c.First(&k)
		}
		throw := func() {
			if c.Hooks {
				s.cleaverHook(p, one, target, off/max(spread, 1e-9))
				return
			}
			s.fireOne(p, one, off, assist)
		}
		if i == 0 {
			throw()
		} else {
			s.axeLater(p, one.lands, throw)
		}
	}
	s.loose(p, b)
	return true
}

// cleaverTarget gives the enemy a blow was aimed at from a place: the one
// nearest to the reticle's line, within an angle and its shot's range, or nil.
func (s *Server) cleaverTarget(p *player, b blow, from [3]float64, most float64) (best *thing) {
	from = chest(from)
	way := b.way(from)
	for _, t := range s.things {
		to, _ := toward(from, onBody(t, from, way))
		if off := combat.OffWay(way, to); off <= most && offBody(from, t) <= b.skill.Shot.Range+t.girth && s.mayHurt(p, t, b.lands) {
			best, most = t, off
		}
	}
	return best
}

// cleaverHook throws one of three from side (-1 to 1) at an enemy, or
// straight on when there is none.
func (s *Server) cleaverHook(p *player, b blow, t *thing, side float64) {
	sin, cos := math.Sincos(b.yaw)
	from := chest(p.pos)
	dir := b.way(from) // beside one another, all the same way
	from[0] -= sin * side * 0.7
	from[2] += cos * side * 0.7
	if t != nil && s.has(t) {
		dir, _ = toward(from, chest(t.pos))
	}
	s.shots = append(s.shots, s.startShot(p, p.in, b.skill, b.family, b.n, from, dir, b.skill.Shot.Range, b.lands))
}

// cleaverSalad throws up what the last, low cleaver hits.
func (s *Server) cleaverSalad(_ *player, t *thing, k *combat.Skill, at float64) {
	if c, _ := combat.Own[combat.CleaverChop](k); c.Up > 0 {
		s.toss(t, c.Up, at)
	}
}

// cleaverPan throws the pan, and keeps the one that will be a gong.
func (s *Server) cleaverPan(p *player, b blow) bool {
	c, _ := combat.Own[combat.CleaverPan](b.skill)
	if c.Gong == 0 {
		return false
	}
	was := len(s.shots)
	s.fire(p, b)
	kept := keeps[cleaversKept](s)
	if kept.pans == nil {
		kept.pans = map[int]*shot{}
	}
	for _, f := range s.shots[was:] {
		kept.pans[f.id] = f
	}
	s.loose(p, b)
	return true
}

// cleaverGongs rings each pan that has stopped: a pan that hopped on is a
// new shot with the same number.
func (s *Server) cleaverGongs(kept *cleaversKept) {
	if len(kept.pans) == 0 {
		return
	}
	flies := map[int]*shot{}
	for _, f := range s.shots {
		flies[f.id] = f
	}
	var over []int
	for id := range kept.pans {
		if f := flies[id]; f != nil {
			kept.pans[id] = f
		} else {
			over = append(over, id)
		}
	}
	slices.Sort(over)
	for _, id := range over {
		f := kept.pans[id]
		delete(kept.pans, id)
		if !f.by.here || f.by.in != f.in {
			continue
		}
		c, _ := combat.Own[combat.CleaverPan](f.skill)
		area := combat.Area{Form: combat.Circle, At: f.ground(s, combat.Tall), Radius: c.Gong}
		s.showArea(f.in, f.by, f.family, f.n, twistLook(f.skill), area, s.now, s.now+gongRings)
		s.strikeArea(f.by, area, c.Harm, s.now, proto.CauseShot, func(t *thing) {
			if !t.steady() {
				s.interrupt(t, s.now)
				s.shove(t, area.At, c.Push)
			}
		})
	}
}

// gongRings is how long a gong is seen, in seconds.
const gongRings = 0.6

// cleaverEgg shows an egg on the head of what a pan hits, for as long as it
// wanders.
func (s *Server) cleaverEgg(p *player, t *thing, k *combat.Skill, at float64) {
	if c, _ := combat.Own[combat.CleaverPan](k); !c.Egg {
		return
	}
	e := areaSpot(p, progress.ThrowingAxes, s.placeOf(p, k), twistLook(k), combat.Area{Form: combat.Circle, At: t.pos, Radius: t.girth + tagWider}, at, at+max(k.Wander, 0.5))
	e.Chase = t.id
	s.tellSpot(t.in, p, e)
}

// cleaverSink lets the sink land before the keeper as their storm ends. The
// whole fall is told, so that the games show it come.
func (s *Server) cleaverSink(p *player, b blow) bool {
	c, _ := combat.Own[combat.CleaverSink](b.skill)
	lands := b.lands + b.skill.Spot.Seconds
	s.axeLater(p, lands-c.Falls, func() {
		sin, cos := math.Sincos(p.yaw)
		area := combat.Area{Form: combat.Circle, At: [3]float64{p.pos[0] + cos*c.Ahead, p.pos[1], p.pos[2] + sin*c.Ahead}, Radius: c.Radius}
		s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), area, lands-c.Falls, lands+gongRings)
		s.axeLater(p, lands, func() { s.strikeArea(p, area, c.Harm, lands, proto.CauseSpot, nil) })
	})
	return false
}
