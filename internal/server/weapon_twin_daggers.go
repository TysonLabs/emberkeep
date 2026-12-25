package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the parts only the Twin Daggers have do (#469,
// docs/storyboards/twin-daggers.md; their data is combat's
// weapon_twin_daggers.go). No message is new. Every one of these is a Patch of
// its skill: a strip is a run or a hop, with a violet copy left at its near
// end; a small circle that stands is the coat, one that goes with a keeper
// is Little Boo or the coat put on, and a big one is what bursts there. A
// hop's keeper is thrown by their own game, as a ski jump's is.

var (
	_ = doesOwn("second_cut", ownHooks{Hit: (*Server).cutTwice})
	_ = doesOwn("after_images", ownHooks{Hit: (*Server).slipped})
	_ = doesOwn("empty_coat", ownHooks{Hit: (*Server).slipped, Struck: (*Server).onTheCoat, Tick: (*Server).tickDaggers, Drop: (*Server).dropDaggers})
	_ = doesOwn("coat_on", ownHooks{Hit: (*Server).putCoatOn})
	_ = doesOwn("little_boo", ownHooks{Hit: (*Server).callBoo, Hurts: (*Server).booSaw, Tick: (*Server).tickBoo})
	_ = doesOwn("buttons", ownHooks{Touch: (*Server).slipLate})
	_ = doesOwn("needle", ownHooks{Tick: (*Server).tickButtons})
	_ = doesOwn("gold_buttons", ownHooks{})
	_ = doesOwn("burglars_dance", ownHooks{Hit: (*Server).lastTap})
)

// daggersKept is what they keep on a server.
type daggersKept struct {
	tricks []*trick
	coats  []*coat
	worn   map[*player]*wornCoat
	boos   []*boo
	copies []booCut
	fled   map[*thing]flight
	sewn   map[*spot]*sewing
	quiet  bool // a hit now is not one that Little Boo copies
}

// The sizes the Patches are told with, in blocks: a game tells them apart by
// these.
const (
	coatRound = 0.8 // a coat, Little Boo, and a coat put on
	coatBurst = 1.5 // a blow on a coat
	sewnRound = 1.2 // enemies sewn together
	shadeWide = 1.0 // the strip of a run or a hop
	shadeLast = 0.9 // how long the copies stay, in seconds
)

// trick is a blow that does something before its hit: a run leaves its
// copies, a coat is slipped out of at once, and a dance hops.
type trick struct {
	by     *player
	b      blow
	in     int
	landed bool
	shown  []int
	coat   *coat
	hops   int // how many have started, and tapped
	taps   int
	on     []*thing // whom each hop went to
}

// coat is an empty coat that stands.
type coat struct {
	in          int
	by          *player
	skill       *combat.Skill
	n           int
	at          [3]float64
	from, until float64
	left        int // the blows it still takes
	shown       int
	took        map[*thing]float64 // the start of the last attack of each that it took
}

type wornCoat struct {
	until float64
	left  int
	shown int
}

// boo is Little Boo, beside its host.
type boo struct {
	in       int
	by, host *player
	def      combat.LittleBoo
	skill    *combat.Skill
	n        int
	until    float64
	shown    int
	parade   int     // the Spot of its friends (#469: The Ghost Parade), or 0
	more     float64 // and the share they add to what it copies
}

// booCut is a hit that lands again.
type booCut struct {
	by   *player
	on   *thing
	harm int
	at   float64
}

type flight struct {
	from  [3]float64
	until float64
}

type sewing struct{ pulled, gold bool }

// daggerGround shows some ground of a skill of the daggers.
func (s *Server) daggerGround(p *player, k *combat.Skill, n int, a combat.Area, from, until float64) int {
	return s.showArea(p.in, p, progress.TwinDaggers, n, twistLook(k), a, from, until)
}

func circleAt(at [3]float64, r float64) combat.Area {
	return combat.Area{Form: combat.Circle, At: at, Radius: r}
}

// cutTwice lets the other hand cut the same ground a moment later.
func (s *Server) cutTwice(p *player, b blow) bool {
	c, _ := combat.Own[combat.SecondCut](b.skill)
	in, when := p.in, b.lands+c.Delay
	s.parts.dues = append(s.parts.dues, due{by: p, at: when, do: func() {
		if p.in != in || p.down || !p.fighting {
			return
		}
		area := combat.Area{Form: combat.Sector, At: p.pos, Radius: b.skill.Fan.Reach, Arc: b.skill.Fan.Arc, Facing: b.yaw}
		s.strikeArea(p, area, c.Harm, when, proto.CauseBlow, func(t *thing) {
			s.basicPush(t, b.family, b.n, p.pos, when)
		})
	}})
	return false
}

// trickOf gives the trick of a blow, started now if it has none yet, or nil
// for a blow that is none.
func (s *Server) trickOf(p *player, b blow) *trick {
	k := keeps[daggersKept](s)
	for _, t := range k.tricks {
		if t.by == p && t.b.n == b.n && t.b.lands == b.lands {
			return t
		}
	}
	_, images := combat.Own[combat.AfterImages](b.skill)
	_, dances := combat.Own[combat.Dance](b.skill)
	c, slips := combat.Own[combat.EmptyCoat](b.skill)
	if _, on := combat.Own[combat.CoatOn](b.skill); on {
		slips = false
	}
	if !images && !dances && !slips {
		return nil
	}
	t := &trick{by: p, b: b, in: p.in}
	k.tricks = append(k.tricks, t)
	switch {
	case images:
		// The copies stay on the way as they run.
		long, _ := s.openWay(p.in, b.from, b.yaw, b.skill.Move.Blocks)
		area := combat.Area{Form: combat.Strip, At: b.from, Length: max(0.5, long), Width: shadeWide, Facing: b.yaw}
		t.shown = append(t.shown, s.daggerGround(p, b.skill, b.n, area, s.now, b.lands+shadeLast))
	case slips:
		t.coat = &coat{in: p.in, by: p, skill: b.skill, n: b.n, at: b.from, from: s.now, until: b.lands + c.Seconds, left: c.Blows, took: map[*thing]float64{}}
		t.coat.shown = s.daggerGround(p, b.skill, b.n, circleAt(b.from, coatRound), s.now, t.coat.until)
		k.coats = append(keepIf(k.coats, func(o *coat) bool {
			if o.by == p {
				s.endShown(o.shown, s.now) // one coat each
			}
			return o.by != p
		}), t.coat)
	}
	return t
}

// openWay gives how far the way is open from a place, up to so many blocks.
func (s *Server) openWay(in int, from [3]float64, yaw, blocks float64) (float64, bool) {
	sin, cos := math.Sincos(yaw)
	a := chest(from)
	if _, at, blocked := solidBetween(s.blocksOf(in), a, [3]float64{a[0] + cos*blocks, a[1], a[2] + sin*blocks}); blocked {
		return blocks * at, true
	}
	return blocks, false
}

// tickDaggers starts the tricks of the blows on their way, goes on with the
// dances, and lets the coats take what lands on them.
func (s *Server) tickDaggers() {
	k := keeps[daggersKept](s)
	for _, p := range s.players {
		if p.here && !p.down {
			for _, b := range p.blows {
				s.trickOf(p, b)
			}
		}
	}
	k.tricks = keepIf(k.tricks, func(t *trick) bool {
		if !t.landed && !slices.ContainsFunc(t.by.blows, func(b blow) bool { return b.n == t.b.n && b.lands == t.b.lands }) {
			s.undone(t) // a roll gave the blow up
			return false
		}
		if t.landed {
			return false
		}
		s.dances(t, s.now)
		return true
	})
	k.coats = keepIf(k.coats, func(c *coat) bool {
		gone := s.now >= c.until || c.by.in != c.in
		if !gone {
			s.coatTakes(c)
		}
		if gone = gone || c.left <= 0; gone {
			s.endShown(c.shown, s.now)
		}
		return !gone
	})
	for _, p := range s.players {
		if w := k.worn[p]; w != nil && (s.now >= w.until || w.left <= 0) {
			s.endShown(w.shown, s.now)
			delete(k.worn, p)
		}
	}
	for t, f := range k.fled {
		if s.now >= f.until || !s.has(t) {
			delete(k.fled, t)
		}
	}
	for _, t := range slices.Clone(s.things) { // in the order they came, so that a fight goes the same each time
		if f, ok := k.fled[t]; ok {
			s.runsFrom(t, f)
		}
	}
}

// undone takes back what a blow did that was given up before its hit.
func (s *Server) undone(t *trick) {
	for _, id := range t.shown {
		s.endShown(id, s.now)
	}
	if t.coat != nil {
		t.coat.until = s.now
	}
}

// slipped is the hit of a slide or a run: its coat stands, or its copies fade,
// already.
func (s *Server) slipped(p *player, b blow) bool {
	if t := s.trickOf(p, b); t != nil {
		t.landed = true
	}
	return false
}

// inAttack says whether the attack a creature lands covers a place.
func inAttack(t *thing, at [3]float64) bool {
	return t.brain != nil && t.brain.attack != nil && t.brain.inside(at, physics.HalfWidth)
}

// onTheCoat gives what is left of a hit on a keeper whose coat takes it: all
// of a blow whose ground the coat stands on lands there, and one of the next
// lands on a coat they put back on.
func (s *Server) onTheCoat(p *player, by *thing, harm int, at float64) int {
	k := keeps[daggersKept](s)
	for _, c := range k.coats {
		if c.by == p && c.in == p.in && at >= c.from && at < c.until && c.left > 0 && inAttack(by, c.at) {
			return 0
		}
	}
	if w := k.worn[p]; w != nil && at < w.until && w.left > 0 {
		w.left--
		s.daggerGround(p, s.coatSkill(p), slipAway, circleAt(p.pos, coatBurst), at, at+burstShown)
		return 0
	}
	return harm
}

// slipAway is Slip Away's place in the weapon.
const slipAway = 2

func (s *Server) coatSkill(p *player) *combat.Skill {
	return combat.Of(progress.TwinDaggers).Twisted(p.char.Weapons[progress.TwinDaggers].Twists).Pick(slipAway)
}

// coatTakes lets a coat take the attacks that landed on its ground since it
// stands, each once. It shows, and a Moth Coat bursts at the first.
func (s *Server) coatTakes(c *coat) {
	for _, t := range slices.Clone(s.things) {
		if c.left <= 0 || t.in != c.in || !inAttack(t, c.at) || !t.brain.landed || t.brain.hitAt() < c.from || !s.mayHurt(c.by, t, s.now) {
			continue
		}
		if was, took := c.took[t]; took && was == t.brain.start {
			continue
		}
		c.took[t] = t.brain.start
		c.left--
		def, _ := combat.Own[combat.EmptyCoat](c.skill)
		if def.Moths == nil {
			s.daggerGround(c.by, c.skill, c.n, circleAt(c.at, coatBurst), s.now, s.now+burstShown)
			continue
		}
		c.left = 0
		area := circleAt(c.at, def.Moths.Radius)
		s.daggerGround(c.by, c.skill, c.n, area, s.now, s.now+def.Moths.Wander)
		muddle := &combat.Skill{Twist: c.skill.Twist, Shapes: combat.Shapes{Wander: def.Moths.Wander}}
		s.strikeArea(c.by, area, def.Moths.Harm, s.now, proto.CauseSpot, func(o *thing) { s.touches(c.by, o, muddle, s.now) })
	}
}

// putCoatOn is the end of the jump back into the coat: it takes the next
// blow that would hit its keeper.
func (s *Server) putCoatOn(p *player, b blow) bool {
	d, _ := combat.Own[combat.CoatOn](b.skill)
	k := keeps[daggersKept](s)
	for _, c := range k.coats {
		if c.by == p {
			c.until = b.lands // nobody is out of it any more
		}
	}
	if k.worn == nil {
		k.worn = map[*player]*wornCoat{}
	}
	if w := k.worn[p]; w != nil {
		s.endShown(w.shown, b.lands)
	}
	w := &wornCoat{until: b.lands + d.Seconds, left: d.Blows}
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), circleAt(p.pos, coatRound), b.lands, w.until)
	e.Follow = p.number
	w.shown = s.tellSpot(p.in, p, e)
	k.worn[p] = w
	return false
}

// callBoo lets Little Boo out: to its keeper, or with Lend to the friend
// they face.
func (s *Server) callBoo(p *player, b blow) bool {
	d, _ := combat.Own[combat.LittleBoo](b.skill)
	host := p
	if d.Lend > 0 {
		best := lendTurn
		for _, o := range s.players {
			if o == p || !o.here || o.down || o.in != p.in || flat(o.pos, p.pos) > d.Lend {
				continue
			}
			off := math.Abs(math.Remainder(math.Atan2(o.pos[2]-p.pos[2], o.pos[0]-p.pos[0])-b.yaw, 2*math.Pi))
			if off < best {
				host, best = o, off
			}
		}
	}
	k := keeps[daggersKept](s)
	k.boos = keepIf(k.boos, func(o *boo) bool {
		if o.by == p {
			s.booGoes(o, b.lands)
		}
		return o.by != p
	})
	o := &boo{in: p.in, by: p, host: host, def: d, skill: b.skill, n: b.n, until: b.lands + d.Seconds}
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), circleAt(host.pos, coatRound), b.lands, o.until)
	e.Follow = host.number
	o.shown = s.tellSpot(p.in, p, e)
	k.boos = append(k.boos, o)
	return true
}

// booGoes ends the Spots of a Little Boo, and of the friends it brought.
func (s *Server) booGoes(o *boo, at float64) {
	s.endShown(o.shown, at)
	s.endShown(o.parade, at)
}

// lendTurn is how far to the side of the way they face a keeper still points
// at a friend, in radians: a child need not aim.
const lendTurn = math.Pi / 3

// booSaw is a hit Little Boo may copy: a cut of its own keeper's daggers, or
// any hit of the friend whose hand it holds.
func (s *Server) booSaw(p *player, t *thing, harm int, at float64, cause int) {
	k := keeps[daggersKept](s)
	if k.quiet {
		return
	}
	for _, o := range k.boos {
		if o.host != p || o.in != t.in || at >= o.until {
			continue
		}
		if o.host == o.by && (cause != proto.CauseBlow || p.char.Hand != progress.TwinDaggers) || cause == proto.CauseBurn || cause == proto.CauseThorns || cause == proto.CauseSpark {
			continue
		}
		k.copies = append(k.copies, booCut{by: o.by, on: t, harm: max(1, int(math.Round(float64(harm)*o.def.Share*(1+o.more)))), at: at + o.def.Late})
	}
}

// quietly does harm that Little Boo does not copy.
func (s *Server) quietly(do func()) {
	k := keeps[daggersKept](s)
	was := k.quiet
	k.quiet = true
	do()
	k.quiet = was
}

// tap takes harm from one creature, if it may be hurt.
func (s *Server) tap(p *player, t *thing, harm int, at float64, cause int) {
	s.quietly(func() {
		if s.has(t) && s.mayHurt(p, t, at) && s.hurtBy(p, t, harm, at, cause) {
			s.defeat(t, at)
		}
	})
}

func (s *Server) tickBoo() {
	k := keeps[daggersKept](s)
	var now []booCut
	k.copies = keepIf(k.copies, func(c booCut) bool {
		if c.at > s.now {
			return true
		}
		now = append(now, c)
		return false
	})
	for _, c := range now {
		s.tap(c.by, c.on, c.harm, c.at, proto.CauseSpot)
	}
	k.boos = keepIf(k.boos, func(o *boo) bool {
		if !o.host.here || o.host.in != o.in || o.host.down {
			s.booGoes(o, s.now)
			return false
		}
		if s.now < o.until {
			return true
		}
		if o.def.Startle != nil {
			s.startle(o)
		}
		return false
	})
}

// startle is the Boo! of a Little Boo that goes: who is near runs away. A
// boss only slows down.
func (s *Server) startle(o *boo) {
	k, d := keeps[daggersKept](s), o.def.Startle
	area := circleAt(o.host.pos, d.Radius)
	s.daggerGround(o.by, o.skill, o.n, area, o.until, o.until+booShown)
	scare := &combat.Skill{Twist: o.skill.Twist, Shapes: combat.Shapes{Wander: d.Seconds}}
	s.strikeArea(o.by, area, d.Harm, s.now, proto.CauseSpot, func(t *thing) {
		if t.steady() {
			s.stop(t, o.by, d.Seconds, s.now)
			return
		}
		s.touches(o.by, t, scare, s.now)
		if k.fled == nil {
			k.fled = map[*thing]flight{}
		}
		k.fled[t] = flight{from: area.At, until: s.now + d.Seconds}
	})
}

// booShown is how long the big Boo! shows, in seconds.
const booShown = 0.8

// runsFrom moves a startled creature on away from what startled it, at its
// own speed.
func (s *Server) runsFrom(t *thing, f flight) {
	if dt := s.now - t.brain.at; dt > 0 && s.now >= t.parts.airUntil && !t.staggered(s.now) {
		s.putOut(t, f.from, s.pace(t)*min(dt, 0.2))
	}
}

// slipLate is an enemy that steps onto the buttons after they landed: it
// slips as the others did.
func (s *Server) slipLate(p *player, t *thing, k *combat.Skill, at float64) {
	for _, g := range s.spots {
		if g.skill == k && g.by == p && at > g.from+1e-9 && at <= g.until {
			s.tap(p, t, k.Spot.FirstHarm, at, proto.CauseSpot)
			return
		}
	}
}

// tickButtons does what the buttons of a Twist do: a thread pulls tight, and
// the gold ones lie there to be picked up.
func (s *Server) tickButtons() {
	k := keeps[daggersKept](s)
	for g := range k.sewn {
		if !slices.Contains(s.spots, g) {
			delete(k.sewn, g)
		}
	}
	for _, g := range slices.Clone(s.spots) {
		d, needle := combat.Own[combat.Needle](g.skill)
		gold, lucky := combat.Own[combat.GoldButtons](g.skill)
		if !needle && !lucky {
			continue
		}
		if k.sewn == nil {
			k.sewn = map[*spot]*sewing{}
		}
		w := k.sewn[g]
		if w == nil {
			w = &sewing{}
			k.sewn[g] = w
		}
		if lucky && !w.gold && g.by.in == g.in {
			w.gold = true
			for i := range gold.Count {
				a := g.way + math.Pi/4 + 2*math.Pi*float64(i)/float64(gold.Count)
				sin, cos := math.Sincos(a)
				r := g.skill.Spot.Radius * 0.6
				s.leavePickup(g.by, g.skill, g.family, g.n, [3]float64{g.at[0] + cos*r, g.at[1], g.at[2] + sin*r}, g.from, g.skill.Spot.Seconds, nil,
					func(o *player) { s.giveHaste(o, g.by, &gold.Haste, s.now) })
			}
		}
		if needle && !w.pulled && s.now >= g.from+d.After {
			w.pulled = true
			s.sewUp(g, d)
		}
	}
}

// sewUp pulls the enemies on the buttons together and holds them.
func (s *Server) sewUp(g *spot, d combat.Needle) {
	var on []*thing
	for _, t := range s.things {
		if t.brain != nil && s.mayHurt(g.by, t, s.now) && s.inside(t.in, g.area(), t.pos, t.girth) {
			on = append(on, t)
		}
	}
	if len(on) == 0 {
		return
	}
	for _, t := range on {
		if far := flat(t.pos, g.at); !t.steady() && far > t.girth {
			s.shift(t, [3]float64{g.at[0] + (t.pos[0]-g.at[0])/far*t.girth, t.pos[1], g.at[2] + (t.pos[2]-g.at[2])/far*t.girth})
		}
		s.stop(t, g.by, d.Hold, s.now)
	}
	s.showArea(g.in, g.by, g.family, g.n, twistLook(g.skill), circleAt(g.at, sewnRound), s.now, s.now+d.Hold)
}

// dances starts and lands the hops of a dance whose time has come.
func (s *Server) dances(t *trick, now float64) {
	d, ok := combat.Own[combat.Dance](t.b.skill)
	if !ok || t.by.in != t.in {
		return
	}
	for t.taps < d.Taps {
		tapAt := t.b.lands - d.TapsAt(t.taps)
		if t.hops == t.taps && now >= tapAt-combat.DanceFirst {
			t.hops++
			t.on = append(t.on, s.hopOn(t, d))
		}
		if t.hops == t.taps || now < tapAt-1e-9 {
			return
		}
		if on := t.on[t.taps]; on != nil {
			s.tap(t.by, on, t.b.skill.Harm, tapAt, proto.CauseBlow)
		}
		t.taps++
	}
}

// hopOn throws a dancer to the next enemy, and gives who that is: the one
// tapped least so far, and of those the nearest.
func (s *Server) hopOn(t *trick, d combat.Dance) *thing {
	p := t.by
	times := func(o *thing) (n int) {
		for _, was := range t.on {
			if was == o {
				n++
			}
		}
		return n
	}
	var next *thing
	for _, o := range s.things {
		if !s.mayHurt(p, o, s.now) || flat(o.pos, t.b.from)-o.girth > d.Within || math.Abs(o.pos[1]-p.pos[1]) > combat.Tall {
			continue
		}
		if _, _, blocked := solidBetween(s.blocksOf(p.in), chest(p.pos), chest(o.pos)); blocked {
			continue
		}
		if next == nil || times(o) < times(next) || times(o) == times(next) && flat(o.pos, p.pos) < flat(next.pos, p.pos) {
			next = o
		}
	}
	if next == nil {
		return nil
	}
	// One danced round is tapped from another side each time.
	side := math.Atan2(p.pos[2]-next.pos[2], p.pos[0]-next.pos[0])
	if times(next) > 0 {
		side += 2 * math.Pi / 3
	}
	sin, cos := math.Sincos(side)
	r := next.girth + physics.HalfWidth + tapGap
	to := [3]float64{next.pos[0] + cos*r, p.pos[1], next.pos[2] + sin*r}
	yaw, far := math.Atan2(to[2]-p.pos[2], to[0]-p.pos[0]), flat(to, p.pos)
	if far < 0.5 {
		yaw, far = side+math.Pi, 0.5
	}
	lasts := s.now + shadeLast
	if d.Encore > 0 {
		lasts = t.b.lands + d.Encore + shadeLast // the gang stays for the bow
	}
	t.shown = append(t.shown, s.daggerGround(p, t.b.skill, t.b.n, combat.Area{Form: combat.Strip, At: p.pos, Length: far, Width: shadeWide, Facing: yaw}, s.now, lasts))
	return next
}

// tapGap is how far from its side a dancer lands by an enemy, in blocks.
const tapGap = 0.6

// lastTap is the end of a dance: the last tap, and with the whole gang every
// tap once more, all at once.
func (s *Server) lastTap(p *player, b blow) bool {
	t := s.trickOf(p, b)
	s.dances(t, b.lands)
	t.landed = true
	d, _ := combat.Own[combat.Dance](b.skill)
	if d.Encore > 0 {
		in, when := p.in, b.lands+d.Encore
		s.parts.dues = append(s.parts.dues, due{by: p, at: when, do: func() {
			if p.in != in || p.down {
				return
			}
			for _, o := range t.on {
				if o != nil {
					s.tap(p, o, b.skill.Harm, when, proto.CauseBlow)
				}
			}
		}})
	}
	return true
}

// dropDaggers forgets a keeper who fell or left.
func (s *Server) dropDaggers(p *player) {
	k := keeps[daggersKept](s)
	k.tricks = keepIf(k.tricks, func(t *trick) bool {
		if t.by == p {
			s.undone(t)
		}
		return t.by != p
	})
	k.coats = keepIf(k.coats, func(c *coat) bool {
		if c.by == p {
			s.endShown(c.shown, s.now)
		}
		return c.by != p
	})
	if w := k.worn[p]; w != nil {
		s.endShown(w.shown, s.now)
		delete(k.worn, p)
	}
	k.boos = keepIf(k.boos, func(o *boo) bool {
		gone := o.by == p || o.host == p
		if gone {
			s.booGoes(o, s.now)
		}
		return !gone
	})
	k.copies = keepIf(k.copies, func(c booCut) bool { return c.by != p })
}
