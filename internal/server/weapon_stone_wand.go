package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the parts only the Stone Wand has do (#469,
// docs/storyboards/stone-wand.md; their numbers are combat's
// weapon_stone_wand.go). No message is new: a stone is a Laid, and a tower,
// its fall, the teeth and a stone that drops are Patches, which a game draws.
// A Catapult is a Patch that goes with each keeper it throws: their own game
// moves the body. Nothing here is ever a block of the land.

var (
	_ = doesOwn("wand_dust", ownHooks{Hit: (*Server).wandDust})
	_ = doesOwn("wand_catapult", ownHooks{Hit: (*Server).wandCatapult, Tick: (*Server).wandFly})
	_ = doesOwn("wand_lookout", ownHooks{Hit: (*Server).wandLookout})
	_ = doesOwn("wand_flop", ownHooks{Hit: (*Server).wandShove, Tick: (*Server).tickWandWalls})
	_ = doesOwn("wand_steps", ownHooks{Hit: (*Server).wandSteps, Tick: (*Server).tickWandSteps, Drop: (*Server).dropWand})
	_ = doesOwn("wand_teeth", ownHooks{Hit: (*Server).wandTeeth})
	_ = doesOwn("wand_tower", ownHooks{Hit: (*Server).wandTower, Tick: (*Server).tickWandTowers})
)

// wandKept is what they keep on a server.
type wandKept struct {
	flung    []*axeFlung
	lookouts []wandTop
	walls    []*wandWall
	stairs   []*wandStairs
	towers   []*wandStands
}

// wandHeap is how long what fell lies there before it is gone, in seconds.
const wandHeap = 2.0

// wandDust shows the ground a pillar or a wall comes out of.
func (s *Server) wandDust(p *player, b blow) bool {
	s.wandPuff(p, b)
	return false
}

func (s *Server) wandPuff(p *player, b blow) {
	s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), wandGroundOf(p, b), b.lands, b.lands+burstShown)
}

// wandGroundOf gives the ground of a blow that raises something.
func wandGroundOf(p *player, b blow) combat.Area {
	r, at := b.skill.Raise, b.point
	if r.Ahead > 0 {
		sin, cos := math.Sincos(b.yaw)
		at = [3]float64{p.pos[0] + cos*r.Ahead, p.pos[1], p.pos[2] + sin*r.Ahead}
	}
	return r.Ground(at, b.yaw)
}

// wandCatapult puts up a pillar that throws: its enemies at once, and the
// keepers on it when it has lifted them.
func (s *Server) wandCatapult(p *player, b blow) bool {
	c, _ := combat.Own[combat.WandCatapult](b.skill)
	r, area := b.skill.Raise, wandGroundOf(p, b)
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+r.Seconds)
	e.Yaw = b.yaw // the games draw it as it bends
	s.tellSpot(p.in, p, e)
	k := keeps[wandKept](s)
	sin, cos := math.Sincos(b.yaw)
	s.strikeArea(p, area, b.skill.Harm, b.lands, proto.CauseBlow, func(t *thing) {
		defer s.touches(p, t, b.skill, b.lands)
		if t.steady() {
			return
		}
		to := [3]float64{t.pos[0] + cos*c.Blocks, t.pos[1], t.pos[2] + sin*c.Blocks}
		if at, _, blocked := solidBetween(s.blocksOf(t.in), chest(t.pos), chest(to)); blocked {
			d := max(0, flat(at, t.pos)-t.girth)
			to = [3]float64{t.pos[0] + cos*d, t.pos[1], t.pos[2] + sin*d}
		}
		k.flung = keepIf(k.flung, func(f *axeFlung) bool { return f.t != t })
		s.toss(t, c.Up, b.lands)
		k.flung = append(k.flung, &axeFlung{t: t, from: t.pos, to: to, start: b.lands, ends: t.parts.airUntil})
	})
	o := &solid{in: p.in, by: p, area: area, height: r.Height, shots: r.Shots, from: b.lands, until: b.lands + r.Seconds}
	s.parts.solids = append(s.parts.solids, o)
	s.raised(o, b.family, b.n, twistLook(b.skill))
	at := b.lands + c.After
	s.axeLater(p, at, func() {
		for _, o := range s.players {
			up := o.pos[1] - area.At[1]
			if !o.here || o.in != p.in || o.down || up < -1 || up > r.Height+1 || !area.Inside(o.pos, 0) {
				continue
			}
			e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: o.pos, Radius: 1}, at, at+c.Seconds)
			e.Follow, e.Yaw = o.number, b.yaw
			s.tellSpot(p.in, p, e)
		}
	})
	return true
}

// wandFly moves the enemies a Catapult threw on their way.
func (s *Server) wandFly() {
	k := keeps[wandKept](s)
	k.flung = keepIf(k.flung, func(f *axeFlung) bool {
		if !s.has(f.t) {
			return false
		}
		u := max(0, min(1, (s.now-f.start)/(f.ends-f.start)))
		at := f.from
		for i := range at {
			at[i] += (f.to[i] - f.from[i]) * u
		}
		if u < 1 {
			s.moveTo(f.t, at, f.t.yaw)
			return true
		}
		s.shift(f.t, at) // it stands where there is room
		return false
	})
}

// wandTop is a Lookout: the shots of who stands on it go further.
type wandTop struct {
	on      *solid
	further float64
}

func (s *Server) wandLookout(p *player, b blow) bool {
	l, _ := combat.Own[combat.WandLookout](b.skill)
	s.wandPuff(p, b)
	s.raiseSolid(p, b)
	k := keeps[wandKept](s)
	k.lookouts = keepIf(k.lookouts, func(t wandTop) bool { return slices.Contains(s.parts.solids, t.on) })
	k.lookouts = append(k.lookouts, wandTop{s.parts.solids[len(s.parts.solids)-1], l.Further})
	return true
}

// fromLookout gives a skill that shoots with the range it has from where a
// keeper stands: farther from the top of a Lookout.
func (s *Server) fromLookout(p *player, k *combat.Skill) *combat.Skill {
	if k == nil || k.Shot == nil {
		return k
	}
	for _, t := range keeps[wandKept](s).lookouts {
		o := t.on
		if o.in != p.in || s.now >= o.until || !slices.Contains(s.parts.solids, o) || !o.area.Inside(p.pos, 0) || p.pos[1] < o.area.At[1]+o.height-0.3 {
			continue
		}
		far, shot := *k, *k.Shot
		shot.Range *= t.further
		far.Shot = &shot
		return &far
	}
	return k
}

// wandWall is a Shove on its way: it falls flat where it stops.
type wandWall struct {
	on *solid
	b  blow
}

func (s *Server) wandShove(p *player, b blow) bool {
	s.wandPuff(p, b)
	s.raiseSolid(p, b)
	k := keeps[wandKept](s)
	k.walls = append(k.walls, &wandWall{s.parts.solids[len(s.parts.solids)-1], b})
	return true
}

func (s *Server) tickWandWalls() {
	k := keeps[wandKept](s)
	k.walls = keepIf(k.walls, func(w *wandWall) bool {
		o := w.on
		if !slices.Contains(s.parts.solids, o) || o.walks == nil {
			return false
		}
		if o.walks.left > 0 && s.now < o.until-0.05 {
			return true
		}
		f, _ := combat.Own[combat.WandFlop](w.b.skill)
		sin, cos := math.Sincos(o.area.Facing)
		ahead := combat.Area{Form: combat.Strip, At: [3]float64{o.area.At[0] + cos*o.area.Length, o.area.At[1], o.area.At[2] + sin*o.area.Length},
			Length: f.Length, Width: o.area.Width, Facing: o.area.Facing}
		s.wandEnd(o)
		s.showArea(o.in, o.by, w.b.family, w.b.n, twistLook(w.b.skill), ahead, s.now, s.now+wandHeap)
		s.strikeArea(o.by, ahead, f.Harm, s.now, proto.CauseSpot, nil)
		return false
	})
}

// wandEnd takes a raised thing away before its time.
func (s *Server) wandEnd(o *solid) {
	if o.until > s.now {
		o.until = s.now
		s.tellIn(o.in, nil, proto.LaidGone{ID: o.said.ID, At: s.now})
	}
}

// wandStairs is one use of the Stepping Stones.
type wandStairs struct {
	in     int
	b      blow
	by     *player
	def    combat.WandSteps
	stones []*wandStone
	until  float64
	// Follow Me: how high its stones are, and where the keeper was last.
	level float64
	was   [3]float64
	way   [2]float64
}

// wandStone is one stone: whether somebody has stood on it, and the moment
// they were last on it.
type wandStone struct {
	on    *solid
	stood bool
	last  float64
}

// The size of a stone, and how its steps come one after the other.
const (
	wandStoneThick = 0.35
	wandStoneEvery = 0.07 // seconds between two
	wandStoneOff   = 0.15 // and from the last foot on it to its fall
	wandStoneWide  = 1.7  // a Follow Me's, along and across
	wandStoneApart = 1.25 // and from the middle of one to the next
	wandStoneLead  = 2.6  // how far before the feet they come up
	wandStoneMost  = 30   // of one use at a time
	wandStoneFall  = 32.0 // blocks a second, a second
	wandBonk       = 1.2  // the radius of what is under one
	wandStoneRise  = 0.3  // a Follow Me's top over the ground
)

func (s *Server) wandSteps(p *player, b blow) bool {
	d, _ := combat.Own[combat.WandSteps](b.skill)
	k := keeps[wandKept](s)
	st := &wandStairs{in: p.in, b: b, by: p, def: d, until: b.lands + d.Seconds}
	k.stairs = append(k.stairs, st)
	if d.Follow {
		sin, cos := math.Sincos(b.yaw)
		st.level, st.was, st.way = p.pos[1]+wandStoneRise, p.pos, [2]float64{cos, sin}
		s.wandPave(st)
		return true
	}
	s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), d.Strip(p.pos, b.yaw), b.lands, b.lands+burstShown)
	sin, cos := math.Sincos(b.yaw)
	long := d.Length / float64(d.Count)
	for i := range d.Count {
		along := long * (float64(i) + 0.5)
		at := [3]float64{p.pos[0] + cos*along, p.pos[1] + d.High*float64(i+1)/float64(d.Count), p.pos[2] + sin*along}
		later := wandStoneEvery * float64(i)
		s.wandStone(st, at, d.Width, long, b.yaw, b.lands+later, st.until+later)
	}
	return true
}

// wandStone puts a stone in the air, its top at a place. Only the keepers'
// own games are stopped by it: its ground here holds nothing, so creatures
// and shots go on under it.
func (s *Server) wandStone(st *wandStairs, top [3]float64, wide, long, yaw, from, until float64) {
	s.lastID++
	at := top
	at[1] -= wandStoneThick
	o := &solid{in: st.in, by: st.by, area: combat.Area{Form: noGround, At: at}, height: wandStoneThick, from: from, until: until,
		said: proto.Laid{ID: s.lastID, Who: st.by.number, What: proto.LaidWall, Type: st.b.family, Skill: st.b.n, Twist: twistLook(st.b.skill),
			Pos: at, Yaw: yaw, Size: [3]float64{wide, wandStoneThick, long}, From: from, Until: until}}
	s.parts.solids = append(s.parts.solids, o)
	s.tellIn(st.in, nil, o.said)
	st.stones = append(st.stones, &wandStone{on: o, last: from})
}

func (s *Server) tickWandSteps() {
	k := keeps[wandKept](s)
	k.stairs = keepIf(k.stairs, func(st *wandStairs) bool {
		if !st.by.here || st.by.in != st.in || s.blocksOf(st.in) == nil {
			return false // the keeper went on, or the world has closed: what stands goes by its own time
		}
		if st.def.Follow && s.now < st.until && !st.by.down {
			s.wandPave(st)
		}
		if st.def.Drop > 0 {
			for _, n := range st.stones {
				s.wandStood(st, n)
			}
		}
		st.stones = keepIf(st.stones, func(n *wandStone) bool { return n.on.until > s.now })
		return len(st.stones) > 0 || st.def.Follow && s.now < st.until
	})
}

// wandStood lets a stone drop when who stood on it has left it, and just
// before its time is up.
func (s *Server) wandStood(st *wandStairs, n *wandStone) {
	o := n.on
	if s.now < o.from || o.until <= s.now {
		return
	}
	size, top := o.said.Size, o.said.Pos[1]+o.said.Size[1]
	f := combat.Area{Form: combat.Strip, Length: size[2], Width: size[0], Facing: o.said.Yaw}
	sin, cos := math.Sincos(o.said.Yaw)
	f.At = [3]float64{o.said.Pos[0] - cos*size[2]/2, o.said.Pos[1], o.said.Pos[2] - sin*size[2]/2}
	for _, p := range s.players {
		if p.here && p.in == st.in && !p.down && math.Abs(p.pos[1]-top) < 0.3 && f.Inside(p.pos, physics.HalfWidth*0.6) {
			n.stood, n.last = true, s.now
		}
	}
	if !(n.stood && s.now-n.last > wandStoneOff) && s.now < o.until-0.05 {
		return
	}
	s.wandEnd(o)
	ground := st.b.from[1]
	if y, ok := s.wandFloor(st.in, o.said.Pos); ok {
		ground = y
	}
	high := max(0.1, o.said.Pos[1]-ground)
	area := combat.Area{Form: combat.Circle, At: [3]float64{o.said.Pos[0], ground, o.said.Pos[2]}, Radius: wandBonk}
	lands := s.now + math.Sqrt(2*high/wandStoneFall)
	e := areaSpot(st.by, st.b.family, st.b.n, twistLook(st.b.skill), area, s.now, lands+0.6)
	e.Inner, e.Yaw = high, o.said.Yaw // how far it falls
	s.tellSpot(st.in, st.by, e)
	s.axeLater(st.by, lands, func() { s.strikeArea(st.by, area, st.def.Drop, lands, proto.CauseSpot, nil) })
}

// wandFloor gives the top of the ground under a place, looking down as far
// as a keeper can climb the steps from.
func (s *Server) wandFloor(in int, at [3]float64) (float64, bool) {
	b := s.blocksOf(in)
	if b == nil {
		return 0, false
	}
	x, y, z := int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))
	for n := range 12 {
		if b.At(x, y-n, z).Solid() {
			return float64(y - n + 1), true
		}
	}
	return 0, false
}

// wandPave puts stones under the feet of a keeper with a Follow Me and a
// little way before them, the way they go.
func (s *Server) wandPave(st *wandStairs) {
	p := st.by
	if d := flat(p.pos, st.was); d > 0.02 {
		st.way = [2]float64{(p.pos[0] - st.was[0]) / d, (p.pos[2] - st.was[2]) / d}
		st.was = p.pos
	}
	blocks := s.blocksOf(st.in)
	if blocks == nil {
		return
	}
	solid := func(x, y, z float64) bool {
		return blocks.At(int(math.Floor(x)), int(math.Floor(y)), int(math.Floor(z))).Solid()
	}
	if solid(p.pos[0], p.pos[1]-0.05, p.pos[2]) {
		st.level = p.pos[1] + wandStoneRise // they walk on the land: up a hill it goes with them
	}
	for d := 0.0; d <= wandStoneLead+1e-9; d += wandStoneLead / 4 {
		at := [3]float64{p.pos[0] + st.way[0]*d, st.level, p.pos[2] + st.way[1]*d}
		near := slices.ContainsFunc(st.stones, func(n *wandStone) bool {
			return n.on.until > s.now+0.5 && math.Abs(n.on.said.Pos[1]+wandStoneThick-st.level) < 0.05 && flat(n.on.said.Pos, at) < wandStoneApart
		})
		if near || len(st.stones) >= wandStoneMost || solid(at[0], at[1]+0.1, at[2]) {
			continue
		}
		s.wandStone(st, at, wandStoneWide, wandStoneWide, math.Atan2(st.way[1], st.way[0]), s.now, min(s.now+st.def.Lasts, st.until+1))
		if st.def.Bump > 0 {
			ground := combat.Area{Form: combat.Circle, At: at, Radius: wandStoneWide / 2}
			s.strikeArea(p, ground, st.def.Bump, s.now, proto.CauseSpot, nil)
		}
	}
}

// wandTeeth shows the teeth. A wave takes the blow along a strip by itself;
// a ring first sends out whoever is inside it.
func (s *Server) wandTeeth(p *player, b blow) bool {
	d, _ := combat.Own[combat.WandTeeth](b.skill)
	look := twistLook(b.skill)
	if w := b.skill.Wave; w != nil {
		area := combat.Area{Form: combat.Strip, At: p.pos, Length: w.Length, Width: w.Width, Facing: b.yaw}
		s.showArea(p.in, p, b.family, b.n, look, area, b.lands, b.lands+d.Stands+w.Length/w.Speed)
		return false
	}
	r := b.skill.Raise
	area := r.Ground(p.pos, b.yaw)
	s.showArea(p.in, p, b.family, b.n, look, area, b.lands, b.lands+burstShown)
	area.Form, area.Inner = combat.Circle, 0
	s.strikeArea(p, area, b.skill.Harm, b.lands, proto.CauseBlow, func(t *thing) {
		s.putOut(t, p.pos, area.Radius+t.girth+solidStep-flat(t.pos, p.pos))
		s.touches(p, t, b.skill, b.lands)
	})
	quiet := *b.skill
	quiet.Harm, quiet.Toss, quiet.Shapes = 0, 0, combat.Shapes{} // they have had it
	b.skill = &quiet
	s.raiseSolid(p, b)
	return true
}

// wandStands is a tower, or a row of them, that waits to be pulled.
type wandStands struct {
	in    int
	by    *player
	b     blow
	def   combat.WandTower
	at    [3]float64
	yaw   float64
	until float64
	shown int
}

// wandTower puts a tower up, and with a second press pulls its last brick.
func (s *Server) wandTower(p *player, b blow) bool {
	d, _ := combat.Own[combat.WandTower](b.skill)
	k := keeps[wandKept](s)
	if d.Pull {
		for i, t := range k.towers {
			if t.by == p && t.in == p.in {
				k.towers = slices.Delete(k.towers, i, i+1)
				if t.def.Towers == 1 {
					t.yaw = b.yaw // a row can only go the way it stands
				}
				s.wandFall(t, b.lands)
				break
			}
		}
		return true
	}
	area := d.Ground(p.pos, b.yaw)
	t := &wandStands{in: p.in, by: p, b: b, def: d, at: area.At, yaw: b.yaw, until: b.lands + d.Builds + d.Stands}
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: area.At, Radius: 1}, b.lands, t.until)
	e.Yaw, e.Patch = b.yaw, false // where it lands is the patch, and has the effect
	t.shown = s.tellSpot(p.in, p, e)
	k.towers = append(k.towers, t)
	return true
}

func (s *Server) tickWandTowers() {
	k := keeps[wandKept](s)
	var now []*wandStands
	k.towers = keepIf(k.towers, func(t *wandStands) bool {
		if !t.by.here || t.by.in != t.in {
			s.endShown(t.shown, s.now)
			return false
		}
		if s.now < t.until {
			return true
		}
		now = append(now, t)
		return false
	})
	for _, t := range now {
		s.wandFall(t, t.until)
	}
}

// wandFall lets a tower go at a moment. A row's go one after the other, each
// on its own piece of the ground.
func (s *Server) wandFall(t *wandStands, at float64) {
	s.endShown(t.shown, at)
	d, n := t.def, float64(t.def.Towers)
	last := at + d.Falls + d.Every*(n-1)
	area := combat.Area{Form: combat.Strip, At: t.at, Length: d.Length, Width: d.Width, Facing: t.yaw}
	e := areaSpot(t.by, t.b.family, t.b.n, twistLook(t.b.skill), area, at, last+wandHeap)
	e.Patch = false
	s.tellSpot(t.in, t.by, e)
	sin, cos := math.Sincos(t.yaw)
	for i := range d.Towers {
		piece, lands := area, at+d.Falls+d.Every*float64(i)
		piece.Length /= n
		piece.At[0] += cos * piece.Length * float64(i)
		piece.At[2] += sin * piece.Length * float64(i)
		s.wandLater(t.by, t.in, lands, func() {
			s.showArea(t.in, t.by, t.b.family, t.b.n, twistLook(t.b.skill), piece, lands, lands+burstShown)
			s.strikeArea(t.by, piece, t.b.skill.Harm, lands, proto.CauseSpot, nil)
		})
	}
}

// wandLater is axeLater for what goes on when its keeper has gone down: a
// tower that is on its way falls.
func (s *Server) wandLater(p *player, in int, at float64, do func()) {
	s.parts.dues = append(s.parts.dues, due{by: p, at: at, do: func() {
		if p.here && p.in == in {
			do()
		}
	}})
}

// dropWand forgets a keeper who fell or left. Their stones and walls go as
// every weapon's do.
func (s *Server) dropWand(p *player) {
	k := keeps[wandKept](s)
	k.towers = keepIf(k.towers, func(t *wandStands) bool {
		if t.by == p {
			s.endShown(t.shown, s.now)
		}
		return t.by != p
	})
	k.stairs = keepIf(k.stairs, func(st *wandStairs) bool { return st.by != p })
	k.walls = keepIf(k.walls, func(w *wandWall) bool { return w.on.by != p })
}
