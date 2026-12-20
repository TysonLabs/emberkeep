package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the creatures of a sparring run do: pick a player, move, and attack.
// It is the same for the same moves of the players: nothing is random.
//
// A creature picks the nearest player who is up, and keeps that target
// until another is at least switchGap nearer, looking again at most every
// recheck seconds, or at once when its target is down or out of the run.
// It moves its own way until its target is in range and its cooldown is
// over, then attacks: the ground is fixed when the wind-up starts, at where
// the target stood then. The hit is judged with that ground, the creature
// is open, recovers, and waits its cooldown.

// How creatures choose and move. Distances are in blocks across the ground,
// speeds in blocks a second.
const (
	switchGap = 2.0 // another player must be this much nearer to take a creature's eye
	recheck   = 1.0 // seconds between looks for a nearer player
	apart     = 1.2 // creatures keep their middles this far apart
	houndNear = 5.0 // a Cinderhound circles its target no nearer than this
	houndFar  = 7.0 // and no farther than this
	closeIn   = 2.5 // a creature that walks to its target stops this near it
)

// manner is how a kind of creature moves and attacks.
type manner struct {
	attack *creature.Attack
	speed  float64
	circle bool // circles its target while its attack waits, as a Cinderhound does
}

var manners = map[int]manner{
	proto.Sproutling:  {creature.SeedlingHop, 4, false},
	proto.Cinderhound: {creature.EmberLunge, 5, true},
	proto.Brambleback: {creature.BrambleRoll, 3, false},
}

// brain is what a creature of a run has in mind.
type brain struct {
	at     float64 // when it last moved on
	target *player
	looked float64 // when it last looked for a nearer player
	ready  float64 // when its next wind-up may start
	turn   float64 // the way it circles: 1 or -1

	// The attack under way, if one is.
	attack *creature.Attack
	start  float64     // when its wind-up started
	from   [3]float64  // where the creature stood then
	way    [2]float64  // the way it travels, across the ground: a unit
	toArea float64     // from its middle to the middle of the ground, for a leap
	area   combat.Area // the ground, fixed at the start
	in     []*player   // who was in the ground at the start
	landed bool
	closed bool
	carves int // how many of the attack's carves are done (see carveTimes)
}

// winding says whether a creature's attack is under way and has not hit.
func (b *brain) winding() bool { return b != nil && b.attack != nil && !b.landed }

// shelled says whether a blow that lands at a moment bounces off the
// creature's shell: from the start of a shelled attack's wind-up to its hit.
func (b *brain) shelled(at float64) bool {
	return b != nil && b.attack != nil && b.attack.Shell && at >= b.start && at <= b.start+b.attack.WindUp
}

// up says whether a player is in the run and not down.
func (r *run) up(p *player) bool { return r.has(p) && !p.down }

func flat(a, b [3]float64) float64 { return math.Hypot(a[0]-b[0], a[2]-b[2]) }

// look picks a creature's target. It keeps the one it has unless another
// player who is up is at least switchGap nearer, and it looks at most every
// recheck seconds, but at once when it has no target who is up.
func (s *Server) look(t *thing) {
	b, r := t.brain, t.run
	if b.target != nil && r.up(b.target) && s.now < b.looked+recheck {
		return
	}
	var best *player
	for _, p := range r.players {
		if !p.down && (best == nil || flat(p.pos, t.pos) < flat(best.pos, t.pos)) {
			best = p
		}
	}
	b.looked = s.now
	switch {
	case best == nil:
		b.target = nil
	case b.target == nil || !r.up(b.target):
		b.target = best
	case best != b.target && flat(best.pos, t.pos) <= flat(b.target.pos, t.pos)-switchGap:
		b.target = best
	}
}

// think moves the creatures of every run on to now: the sparring run's
// in a fight, and each dungeon run's (#324).
func (s *Server) think() {
	if r := s.spar; r != nil && r.phase == proto.SparFight {
		s.thinkRun(r)
	}
	for _, r := range s.dungeons {
		if r.phase == proto.DungeonFight {
			s.thinkRun(r)
		}
	}
}

// thinkRun moves the creatures of one run on to now.
func (s *Server) thinkRun(r *run) {
	for _, t := range r.foes {
		if t.brain == nil || !t.active(s.now) {
			continue
		}
		b := t.brain
		if b.at < t.since+sparCue {
			b.at = t.since + sparCue
		}
		if b.attack != nil {
			s.follow(t)
		}
		if b.attack == nil {
			s.roam(t)
		}
		b.at = s.now
	}
}

// follow moves an attack under way on to now: the travel, the hit, the end
// of the open time and the end of the recovery, each at its planned time.
func (s *Server) follow(t *thing) {
	b := t.brain
	a := b.attack
	f := a.Forward(s.now-b.start, b.toArea)
	s.moveTo(t, [3]float64{b.from[0] + b.way[0]*f, b.from[1], b.from[2] + b.way[1]*f}, t.yaw)
	if !b.landed && s.now >= b.start+a.WindUp {
		s.landAttack(t, b.start+a.WindUp)
	}
	if b.landed && t.in == proto.Grounds {
		// A furrow that grows carves in steps; each is done at its time.
		times := s.carveTimes(a)
		for b.carves < len(times) && s.now >= b.start+times[b.carves] {
			b.carves++
			s.carveAttack(t, b.carves, len(times), b.start+times[b.carves-1])
		}
	}
	if b.landed && !b.closed && s.now >= b.start+a.OpenEnd {
		b.closed = true
		s.tellIn(t.in, nil, proto.Closed{ID: t.id, At: b.start + a.OpenEnd})
	}
	if s.now >= b.start+a.RecoverEnd {
		b.ready = b.start + a.RecoverEnd + a.Cooldown
		b.attack, b.in = nil, nil
	}
}

// landAttack is the hit of an attack. A player is hit if they are in the ground
// at their last two Moved reports: out of it at either counts as out, which
// is fair to a game whose last report is late. A player who was in it when
// the wind-up started and is out of it now dodged it cleanly.
func (s *Server) landAttack(t *thing, at float64) {
	b := t.brain
	b.landed = true
	s.tellIn(t.in, nil, proto.Landed{ID: t.id, At: at})
	for _, p := range t.run.players {
		if !t.run.up(p) {
			continue
		}
		if b.area.Inside(p.pos, physics.HalfWidth) && b.area.Inside(p.prev, physics.HalfWidth) {
			s.harm(p, t, t.hits(b.attack.Harm), at)
			continue
		}
		for _, q := range b.in {
			if q == p {
				p.dodges++
				s.tellIn(t.in, nil, proto.Dodged{Who: p.number, ID: t.id, Count: p.dodges, At: at})
			}
		}
	}
	s.tellIn(t.in, nil, proto.Opened{ID: t.id, At: at, Until: b.start + b.attack.OpenEnd})
}

// roam moves a creature with no attack under way, and starts one when its
// target is in range and its cooldown is over. After every player was down
// at once it waits where it is.
func (s *Server) roam(t *thing) {
	b := t.brain
	if s.now < t.run.calm {
		return
	}
	s.look(t)
	p := b.target
	if p == nil {
		return
	}
	m := manners[t.kind]
	d := flat(p.pos, t.pos)
	if d <= m.attack.Range && s.now >= b.ready {
		s.windUp(t, m.attack, p)
		return
	}
	dt := s.now - b.at
	if !(dt > 0) {
		return
	}
	// The way to go: towards the target, or for a circler waiting on its
	// attack, round it at houndNear to houndFar.
	var wx, wz float64
	if d > 0 {
		wx, wz = (p.pos[0]-t.pos[0])/d, (p.pos[2]-t.pos[2])/d
	}
	speed := m.speed * s.slowAt(t) // Sticky Rain (#322)
	step := speed * dt
	switch {
	case m.circle && s.now < b.ready && d < houndNear:
		wx, wz = -wx, -wz
		step = min(step, houndNear-d)
	case m.circle && s.now < b.ready && d <= houndFar:
		wx, wz = -wz*b.turn, wx*b.turn
	case m.circle && s.now < b.ready:
		step = min(step, d-houndFar)
	default:
		step = min(step, max(0, d-closeIn))
	}
	step = max(step, 0) // a creature that stays still still makes room
	to := s.room(t, [3]float64{t.pos[0] + wx*step, t.pos[1], t.pos[2] + wz*step})
	// Making room never takes a creature faster than it moves: what it
	// cannot do in this tick it does in the next.
	if d := flat(to, t.pos); d > speed*dt {
		k := speed * dt / d
		to = [3]float64{t.pos[0] + (to[0]-t.pos[0])*k, t.pos[1], t.pos[2] + (to[2]-t.pos[2])*k}
	}
	s.moveTo(t, to, math.Atan2(wz, wx))
}

// room gives where a creature that wants to go to a place may stand: apart
// from the other creatures, out of the players, and on the sand. If the sand's
// edge stops a circler, it turns the other way round.
func (s *Server) room(t *thing, to [3]float64) [3]float64 {
	push := func(c [3]float64, gap float64) {
		d := flat(to, c)
		if d >= gap {
			return
		}
		if d < 1e-9 {
			// Right on it: step aside along +X, the same way each time.
			to[0] = c[0] + gap
			return
		}
		to[0] = c[0] + (to[0]-c[0])/d*gap
		to[2] = c[2] + (to[2]-c[2])/d*gap
	}
	// On the sand first, so that making room is not undone by it: room
	// made along the edge stays room.
	if kept := s.keep(t, to); kept != to {
		to = kept
		t.brain.turn = -t.brain.turn
	}
	for _, o := range t.run.foes {
		if o != t {
			push(o.pos, apart)
		}
	}
	for _, p := range s.players {
		// Players who enter the grounds during a run only watch it, but they
		// still have bodies for creatures to make room around.
		if p.here && p.in == t.in {
			push(p.pos, t.girth+physics.HalfWidth)
		}
	}
	return s.keep(t, to)
}

// keep puts a creature's place where its run keeps it: on the sand, or
// inside its dungeon room's walls.
func (s *Server) keep(t *thing, to [3]float64) [3]float64 {
	if r := t.run; r != nil && r.delve != nil {
		return r.delve.lay.Rooms[r.delve.room].Keep(to, t.girth+roomGap)
	}
	return keep(to)
}

// keep puts a place on the sand, within sparKeep of the middle.
func keep(to [3]float64) [3]float64 {
	if d := math.Hypot(to[0]-proto.SparX, to[2]-proto.SparZ); d > sparKeep {
		to[0] = proto.SparX + (to[0]-proto.SparX)/d*sparKeep
		to[2] = proto.SparZ + (to[2]-proto.SparZ)/d*sparKeep
	}
	return to
}

// moveTo puts a creature somewhere, on the sand, and tells the grounds if
// that is a change.
func (s *Server) moveTo(t *thing, to [3]float64, yaw float64) {
	to = s.keep(t, to)
	if to == t.pos && yaw == t.yaw {
		return
	}
	t.pos, t.yaw = to, yaw
	s.tellIn(t.in, nil, proto.ThingMoved{ID: t.id, Pos: t.pos, Yaw: t.yaw})
}

// windUp starts an attack on a target: the ground is where the target
// stands now, and it never moves.
func (s *Server) windUp(t *thing, a *creature.Attack, p *player) {
	b := t.brain
	area, facing := a.Area(t.pos, p.pos)
	b.attack, b.start, b.from, b.area = a, s.now, t.pos, area
	b.landed, b.closed, b.carves, b.in = false, false, 0, nil
	b.way = [2]float64{math.Cos(facing), math.Sin(facing)}
	b.toArea = flat(area.At, t.pos)
	for _, o := range t.run.players {
		if t.run.up(o) && area.Inside(o.pos, physics.HalfWidth) {
			b.in = append(b.in, o)
		}
	}
	t.yaw = facing
	s.telegraphed(t, area, b.start+a.WindUp)
	s.tellIn(t.in, nil, proto.WindUp{
		ID: t.id, Attack: a.ID, Form: area.Form, At: area.At, Facing: facing,
		Radius: area.Radius, Length: area.Length, Width: area.Width,
		Start: b.start, WindUp: a.WindUp,
	})
}

// emberCount gives the embers for a run's clean dodges: 1 for finishing,
// 2 and 3 at more dodges. A run with the bonus wave asks for more.
func emberCount(dodges, waves int) int {
	two, three := 4, 8
	if waves > 3 {
		two, three = 5, 10
	}
	switch {
	case dodges >= three:
		return 3
	case dodges >= two:
		return 2
	}
	return 1
}
