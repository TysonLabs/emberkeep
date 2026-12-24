package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the Twists of the Sword & Shield and the Bow do beside the shared
// parts (#481; the data is combat's steel.go).

// trap is a parcel that waits for an enemy (combat.Trap: Parting Gift).
type trap struct {
	in   int
	by   *player
	def  *combat.Trap
	said proto.Laid
}

// parcel is how big a trap's parcel is, in blocks.
var parcel = [3]float64{1, 1, 1}

// afterBlow is what a blow where the body stands leaves behind it: a
// second blow (Aftershock), and walls at the end of its ground.
func (s *Server) afterBlow(p *player, b blow) {
	if a := b.skill.After; a != nil {
		area := strikeOn(p.pos, b.yaw, b.reach, a.Length, a.Width)
		in, when, look := p.in, b.lands+a.Delay, twistLook(b.skill)
		// One Spot shows it from the first blow to a moment after its own.
		s.showArea(in, p, b.family, b.n, look, area, b.lands, when+burstShown)
		s.parts.dues = append(s.parts.dues, due{by: p, at: when, do: func() {
			if p.in == in {
				s.strikeArea(p, area, a.Harm, when, proto.CauseBlow, func(t *thing) { s.moved(p, t, b.skill, when) })
				s.mixOn(b.cast(p), b.skill, area, when) // the same slam (#484)
			}
		}})
	}
	if e := b.skill.Edge; e != nil {
		s.edgeWall(p, b, strikeOn(p.pos, b.yaw, b.reach-e.Depth, e.Depth, e.Width))
		if e.Sides > 0 {
			sin, cos := math.Sincos(b.yaw)
			middle := b.reach - e.Depth - e.Sides/2
			for _, side := range []float64{-1, 1} {
				out := side * (e.Width/2 - e.Depth)
				from := [3]float64{p.pos[0] + cos*middle - sin*out, p.pos[1], p.pos[2] + sin*middle + cos*out}
				s.edgeWall(p, b, strikeOn(from, b.yaw+side*math.Pi/2, 0, e.Depth, e.Sides))
			}
		}
	}
}

// strikeOn gives a rectangle that starts so far ahead of a place, the way
// yaw faces.
func strikeOn(at [3]float64, yaw, ahead, length, width float64) combat.Area {
	sin, cos := math.Sincos(yaw)
	return combat.Area{Form: combat.Strip, At: [3]float64{at[0] + cos*ahead, at[1], at[2] + sin*ahead}, Length: length, Width: width, Facing: yaw}
}

// edgeWall puts up one wall of a blow's edge, and moves the enemies on its
// ground out the way it faces: away from the keeper.
func (s *Server) edgeWall(p *player, b blow, area combat.Area) {
	e := b.skill.Edge
	sin, cos := math.Sincos(area.Facing)
	s.strikeArea(p, area, 0, b.lands, proto.CauseBlow, func(t *thing) {
		ahead := (t.pos[0]-area.At[0])*cos + (t.pos[2]-area.At[2])*sin
		s.shove(t, [3]float64{t.pos[0] - cos, t.pos[1], t.pos[2] - sin}, area.Length+t.girth+solidStep-ahead)
	})
	o := &solid{in: p.in, by: p, area: area, height: e.Height, shots: e.Shots, from: b.lands, until: b.lands + e.Seconds}
	s.parts.solids = append(s.parts.solids, o)
	s.raised(o, b.family, b.n, twistLook(b.skill))
}

// turnsAgain gives the next turn of a blow that goes on turning (Spinning
// Top), and whether there is one. It is a blow on its way as any other, so
// what gives up a blow gives up the turns still to come.
func (b blow) turnsAgain() (blow, bool) {
	if b.skill.Around <= 0 || b.turn+1 >= b.skill.Turns() {
		return blow{}, false
	}
	if b.turn == 0 {
		b.first = b.lands
	}
	b.turn++
	b.lands += b.skill.TurnEvery()
	return b, true
}

// guards gives what of a creature's hit is left behind a player's raised
// shield at a moment, by where the creature stands (Raise Shield).
func (p *player) guards(by *thing, harm int, at float64) int {
	g := p.guard
	if g == nil || at < p.guardFrom || at >= p.guardUntil {
		return harm
	}
	if flat(by.pos, p.pos) > 1e-9 && offWay(p, by.pos) > g.Arc/2+1e-9 {
		return harm // from the side or behind
	}
	taken := int(math.Round(float64(harm) * g.Share))
	if g.Share > 0 {
		taken = max(1, taken)
	}
	return taken
}

// offWay gives how far a place is from the way a player faces, in radians.
func offWay(p *player, at [3]float64) float64 {
	return math.Abs(math.Remainder(math.Atan2(at[2]-p.pos[2], at[0]-p.pos[0])-p.yaw, 2*math.Pi))
}

// shelters says whether a player's raised shield is over a friend too
// (Umbrella): one of the nearest few close behind them.
func (s *Server) shelters(o, friend *player) bool {
	if o == friend || o.guard == nil || o.guard.Shelter == nil || !o.here || o.down {
		return false
	}
	sh := o.guard.Shelter
	behind := func(q *player) bool {
		return q != o && q.here && !q.down && q.in == o.in && flat(q.pos, o.pos) <= sh.Radius && math.Abs(q.pos[1]-o.pos[1]) <= combat.Tall &&
			(flat(q.pos, o.pos) < 1e-9 || offWay(o, q.pos) >= math.Pi/2)
	}
	if !behind(friend) {
		return false
	}
	nearer := 0
	d := flat(friend.pos, o.pos)
	for _, q := range s.players {
		qd := flat(q.pos, o.pos)
		if q != friend && behind(q) && (qd < d || qd == d && q.number < friend.number) {
			nearer++
		}
	}
	return nearer < sh.Most
}

// leapt is what a dash back leaves (Leap Back's Twists): a parcel where it
// began, and a drawn shot that is ready.
func (s *Server) leapt(p *player, b blow) {
	m := b.skill.Move
	if m.Ready > 0 {
		p.parts.readyUntil = b.lands + m.Ready
	}
	if m.Trap == nil {
		return
	}
	s.lastID++
	t := &trap{in: p.in, by: p, def: m.Trap}
	t.said = proto.Laid{ID: s.lastID, Who: p.number, What: proto.LaidTrap, Type: b.family, Skill: b.n, Twist: twistLook(b.skill), Pos: b.from, Yaw: b.yaw,
		Size: parcel, Count: 1, From: b.lands, Until: b.lands + m.Trap.Seconds}
	s.parts.traps = append(s.parts.traps, t)
	s.tellIn(t.in, nil, t.said)
}

// readyDraw gives how long a shot was drawn, in milliseconds: to the full
// for the first one after an Eagle Hop.
func (s *Server) readyDraw(p *player, k *combat.Skill, ms int) int {
	if k.Draw == nil || s.now >= p.parts.readyUntil {
		return ms
	}
	p.parts.readyUntil = 0
	return max(ms, int(math.Ceil(k.Draw.Full*1000)))
}

// springTrap lets a trap hold the enemy that touches it, the nearest to its
// middle, and says whether it still waits.
func (s *Server) springTrap(t *trap) bool {
	if s.now >= t.said.Until {
		return false
	}
	area := combat.Area{Form: combat.Circle, At: t.said.Pos, Radius: t.def.Radius}
	var first *thing
	for _, o := range s.things {
		if o.in == t.in && o.brain != nil && s.mayHurt(t.by, o, s.now) && area.Inside(o.pos, o.girth) &&
			(first == nil || flat(o.pos, area.At) < flat(first.pos, area.At)) {
			first = o
		}
	}
	if first == nil {
		return true
	}
	s.pin(first, s.now+t.def.Pin)
	s.tellIn(t.in, nil, proto.LaidGone{ID: t.said.ID, By: t.by.number, At: s.now})
	return false
}

// bounceLean is how far a shot that bounced leans toward an enemy, in
// radians: a little more than as it left, for nobody aims off a wall well.
const bounceLean = 25 * math.Pi / 180

// bounceLeast is the least way a shot has left as it bounces, in blocks.
const bounceLeast = 12.0

// bounce sends a shot on off the block it stopped at (Ricochet), and says
// whether it did. It flies the way that is left of its range, and may hit
// again whom it has hit.
func (s *Server) bounce(f *shot, when float64) bool {
	sh := f.skill.Shot
	if f.hitOn.Hit != proto.HitBlock {
		return false
	}
	dir := bounced(s.blocksOf(f.in), f.pos, f.dir)
	k := *f.skill
	c := *sh
	c.Bounces--
	c.Range = max(bounceLeast, sh.Range-dist3(f.from, f.pos))
	k.Shot = &c
	off := 0.02 // off the face it hit
	if dir == [3]float64{-f.dir[0], -f.dir[1], -f.dir[2]} {
		off = solidStep // or out of the raised thing it is just inside
	}
	for i := range f.pos {
		f.pos[i] += dir[i] * off
	}
	s.turnShot(f, proto.ShotBounces, nil, &k, s.leanToEnemy(f, dir, c.Range, when), c.Range, when)
	return true
}

func dist3(a, b [3]float64) float64 {
	_, d := toward(a, b)
	return d
}

// bounced gives the way a shot goes on off the face of a block it met at a
// place: a mirror's. One that met no face, such as a raised thing, goes
// back the way it came.
func bounced(blocks *world.World, at, dir [3]float64) [3]float64 {
	solid := func(p [3]float64) bool {
		x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1])), int(math.Floor(p[2]))
		return blocks != nil && world.InWorld(x, y, z) && blocks.At(x, y, z).Solid()
	}
	best, side := -1, 0.0
	for i := range at {
		if math.Abs(at[i]-math.Round(at[i])) > 1e-6 || math.Abs(dir[i]) <= side {
			continue
		}
		in, out := at, at
		for j := range at {
			in[j] += dir[j] * 1e-4
			out[j] += dir[j] * 1e-4
		}
		in[i], out[i] = at[i]+math.Copysign(1e-4, dir[i]), at[i]-math.Copysign(1e-4, dir[i])
		if solid(in) && !solid(out) {
			best, side = i, math.Abs(dir[i])
		}
	}
	if best < 0 {
		return [3]float64{-dir[0], -dir[1], -dir[2]}
	}
	dir[best] = -dir[best]
	return dir
}

// leanToEnemy gives the way a shot that bounced flies: leant to the enemy
// nearest its way within bounceLean and reach, with no block between.
func (s *Server) leanToEnemy(f *shot, dir [3]float64, reach, when float64) [3]float64 {
	out, best := dir, math.Cos(bounceLean)
	for _, t := range s.things {
		if t.in != f.in || !s.mayHurt(f.by, t, when) {
			continue
		}
		to, d := toward(f.pos, chest(t.pos))
		along := to[0]*dir[0] + to[1]*dir[1] + to[2]*dir[2]
		if d > reach || along <= best {
			continue
		}
		if _, _, blocked := solidBetween(s.blocksOf(f.in), f.pos, chest(t.pos)); !blocked {
			out, best = to, along
		}
	}
	return out
}

// trailEvery is how often a road speeds up the friends on it, in seconds.
const trailEvery = 0.1

// leaveTrail lays a shot's road where it flew (Light Path): a placed strip
// that harms nothing and speeds friends up.
func (s *Server) leaveTrail(f *shot, when float64) {
	t := f.skill.Shot.Trail
	length := flat(f.from, f.pos)
	if length < 1 {
		return
	}
	k := &combat.Skill{Twist: f.skill.Twist, Spot: &combat.Spot{Strip: &combat.StripShape{Length: length, Width: t.Width}, Seconds: t.Seconds, Every: trailEvery, Haste: &t.Haste}}
	at := [3]float64{f.from[0], f.from[1] - shotRise, f.from[2]}
	yaw := math.Atan2(f.dir[2], f.dir[0])
	g := &spot{in: f.in, by: f.by, skill: k, n: f.n, family: f.family, at: at, yaw: yaw, way: yaw, from: when, next: when, until: when + t.Seconds}
	g.told, g.toldAt = at, when
	s.spots = append(s.spots, g)
	g.id = s.tellSpot(f.in, f.by, proto.Spot{Who: f.by.number, Family: f.family, Skill: f.n, At: at, Length: length, Width: t.Width, Yaw: yaw,
		From: when, Until: g.until, Twist: twistLook(k)})
	for _, o := range s.players { // whoever stands on it starts at once
		if o.here && o.in == f.in && !o.down && g.area().Inside(o.pos, physics.HalfWidth) {
			s.giveHaste(o, f.by, &t.Haste, when)
		}
	}
}
