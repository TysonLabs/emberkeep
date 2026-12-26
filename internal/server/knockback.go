package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/knockback"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Pushes and poise (#639). The numbers are data/knockback/knockback.json's.
// See "Pushes and poise" in docs/architecture.md.

// knocks gives the numbers in use: the built-in ones, unless a test has its
// own.
func (s *Server) knocks() *knockback.Tuning {
	if s.knockTuning != nil {
		return s.knockTuning
	}
	return knockback.Built()
}

// kindNames are the names of the creatures' folders, by their number.
var kindNames = func() map[int]string {
	names := map[int]string{}
	for _, of := range []map[string]int{kindNumbers, openLandKinds} {
		for name, kind := range of {
			names[kind] = name
		}
	}
	return names
}()

// stands gives how firmly a creature stands: the higher of what its rank and
// its kind stand.
func (s *Server) stands(t *thing) knockback.Stand {
	n := s.knocks()
	rank := n.Ranks.Common
	switch t.loot {
	case gear.FromStrongEnemy:
		rank = n.Ranks.Strong
	case gear.FromBoss:
		rank = n.Ranks.Boss
	case gear.FromEndBoss:
		rank = n.Ranks.EndBoss
	}
	kind := n.Creatures[kindNames[t.kind]]
	return knockback.Stand{Resists: max(rank.Resists, kind.Resists), Poise: max(rank.Poise, kind.Poise), Timed: max(rank.Timed, kind.Timed)}
}

// push is every push of a hit: a skill's, a basic attack's and Big Shove's.
// The creature goes so many blocks along a way (dx, dz), less what it
// resists, and only as it could walk: it stops at the first wall or edge. A
// skill's push goes past the other bodies (past), so that it moves a crowd,
// and ends where there is room; the others stop at the first body.
func (s *Server) push(t *thing, dx, dz, blocks float64, past bool) {
	if t.of != nil && blocks > 0 {
		s.hinder(t, hinderPush, s.now) // #635
		return
	}
	d := math.Hypot(dx, dz)
	blocks *= 1 - s.stands(t).Resists
	if t.steady() || t.evading() || d == 0 || blocks <= 0 {
		return
	}
	along := func(far float64) [3]float64 {
		return [3]float64{t.pos[0] + dx/d*far, t.pos[1], t.pos[2] + dz/d*far}
	}
	if past {
		// With no wall in its way it goes to the end, or to the edge of its
		// ground nearest to that. An end in a wall keeps it where it is: then
		// it goes in steps, up to the wall.
		end := along(blocks)
		if edge := s.keep(t, end); flat(edge, t.pos) > 1e-9 && s.pushedTo(t, edge, end) {
			return
		}
	}
	b, was, turn := t.brain, t.pos, t.brain.turn
	to := was
	steps := math.Ceil(blocks / solidStep)
	for i := 1.0; i <= steps; i++ {
		at := [3]float64{was[0] + dx/d*blocks*i/steps, t.pos[1], was[2] + dz/d*blocks*i/steps}
		line, ok := s.leapTo(t, at)
		if !ok {
			break
		}
		t.pos = line // in thought only
		// A body it is pushed away from, as the keeper who hit it from up
		// close, makes room ahead and does not stop it.
		r := s.room(t, line)
		if !past && (r[0]-line[0])*dx+(r[2]-line[2])*dz < -1e-9 {
			break
		}
		if r, ok = s.leapTo(t, r); ok {
			to = r
		} else if !past {
			break
		}
	}
	t.pos, b.turn = was, turn
	if to != was {
		s.carry(t, to)
	}
}

// pushedTo puts a creature where there is room at the end of a push, if no
// wall is in the way to it. It says whether it did.
func (s *Server) pushedTo(t *thing, edge, end [3]float64) bool {
	line, ok := s.leapTo(t, edge)
	if !ok {
		return false
	}
	turn, walk := t.brain.turn, *t
	walk.pos = line
	to, ok := s.leapTo(&walk, s.room(t, end))
	if !ok {
		t.brain.turn = turn
		return false
	}
	s.carry(t, to)
	return true
}

// carry puts a creature at a place that is known to be good, with the attack
// it may be in the middle of: its ground stays, and its body goes on from the
// new place.
func (s *Server) carry(t *thing, to [3]float64) {
	was := t.pos
	s.placeMoved(t, to, t.yaw)
	if b := t.brain; b.attack != nil && !b.thrown(s.now) {
		b.from[0] += t.pos[0] - was[0]
		b.from[2] += t.pos[2] - was[2]
	}
}

// shove is the push of a skill: so many blocks away from a place.
func (s *Server) shove(t *thing, from [3]float64, blocks float64) { s.pushFrom(t, from, blocks, true) }

// pushFrom pushes a creature so many blocks away from a place.
func (s *Server) pushFrom(t *thing, from [3]float64, blocks float64, past bool) {
	dx, dz := t.pos[0]-from[0], t.pos[2]-from[2]
	if math.Hypot(dx, dz) < 1e-9 {
		dx, dz = math.Cos(t.yaw+math.Pi), math.Sin(t.yaw+math.Pi) // back the way it came
	}
	s.push(t, dx, dz, blocks, past)
}

// knock is the push of a skill's knock_blocks: so many blocks away from its
// player. An attack that the creature is in the middle of goes on from where
// it began, as the balance of these skills was measured.
func (s *Server) knock(p *player, t *thing, blocks float64) {
	if t.of != nil {
		s.push(t, 1, 0, blocks, true) // #635
		return
	}
	if t.brain == nil {
		return
	}
	from := t.brain.from
	s.pushOff(p, t, blocks, true)
	t.brain.from = from
}

// pushOff pushes a creature so many blocks away from a player.
func (s *Server) pushOff(p *player, t *thing, blocks float64, past bool) {
	dx, dz := t.pos[0]-p.pos[0], t.pos[2]-p.pos[2]
	if math.Hypot(dx, dz) < 1e-9 {
		dx, dz = math.Cos(p.yaw), math.Sin(p.yaw)
	}
	s.push(t, dx, dz, blocks, past)
}

// basicPush is the push of a basic attack's hit, by its weapon's weight, away
// from a place. A creature is pushed so once in a while only, however many
// keepers hit it.
func (s *Server) basicPush(t *thing, weapon progress.Type, skill int, from [3]float64, at float64) {
	blocks := s.knocks().Weapons[weapon.ID()].Push
	if skill != 0 || blocks == 0 || t.brain == nil || t.brain.shelled(at) || at < t.pushedAt {
		return
	}
	t.pushedAt = at + s.knocks().BasicRest
	s.pushFrom(t, from, blocks, false)
}

// putOut moves a creature off some ground, away from a place, as a wall comes
// up there: no resistance keeps it in the wall, but it goes through nothing.
func (s *Server) putOut(t *thing, from [3]float64, blocks float64) {
	if t.steady() {
		return
	}
	dx, dz, d := t.pos[0]-from[0], t.pos[2]-from[2], flat(t.pos, from)
	if d < 1e-9 {
		dx, dz, d = math.Cos(t.yaw+math.Pi), math.Sin(t.yaw+math.Pi), 1
	}
	to, _ := s.leapTo(t, [3]float64{t.pos[0] + dx/d*blocks, t.pos[1], t.pos[2] + dz/d*blocks})
	s.shift(t, to)
}

// poise is how a creature's poise is.
type poise struct {
	drained float64 // since it was last full
	last    float64 // when it was last drained
	// It is staggered from from to until, and nothing drains it before
	// immune. harm is how many times the harm it takes while staggered.
	from, until, immune, harm float64
}

// staggered says whether a creature's poise is broken at a moment.
func (t *thing) staggered(at float64) bool { return at >= t.poise.from && at < t.poise.until }

// drainPoise takes so many points of a creature's poise at a moment, as a hit
// does, and says whether that broke it.
func (s *Server) drainPoise(t *thing, points, at float64) bool {
	return s.drain(t, points, s.stands(t).Poise, s.knocks().Poise.Refills, at)
}

// wear takes a share of a creature's whole poise, as good timing does: a
// perfect parry, its counter and a roll through an attack (#635). It is the
// one way to drain a timed_poise, which does not refill in a fight.
func (s *Server) wear(t *thing, share, at float64) bool {
	n := s.stands(t)
	if n.Poise == 0 {
		return s.drain(t, share*n.Timed, n.Timed, math.Inf(1), at)
	}
	return s.drain(t, share*n.Poise, n.Poise, s.knocks().Poise.Refills, at)
}

// drain is the one way to drain poise. full is how much there is of it, and it
// is full again after refills seconds undrained.
//
// A break gives up the attack the creature winds up, whatever it is, and
// staggers it for poise.window_s: it stands and takes harm_factor times the
// harm. Nothing drains it then, nor for immune_s after, and its poise is full
// again. So however many keepers hit it, it fights most of the time. With
// poise.on false in the data this does nothing at all.
func (s *Server) drain(t *thing, points, full, refills, at float64) bool {
	n, k := &s.knocks().Poise, &t.poise
	if !n.On || t.brain == nil || t.health <= 0 || t.evading() || points <= 0 || full == 0 || at < k.immune {
		return false
	}
	if at >= k.last+refills {
		k.drained = 0
	}
	k.drained, k.last = k.drained+points, max(k.last, at)
	if k.drained < full-1e-9 {
		return false
	}
	until := at + n.Window
	*k = poise{from: at, until: until, immune: until + n.Immune, harm: n.Harm}
	s.interrupt(t, at)
	for _, e := range s.staggerSaid(t, at, false) {
		s.tellThing(t, e)
	}
	return true
}

// staggerSaid is what tells a game that a creature is staggered, and so
// held, and open to harm. A longer hold or glow it already has stands.
func (s *Server) staggerSaid(t *thing, at float64, replay bool) (out []proto.Event) {
	k := &t.poise
	if !t.staggered(at) {
		return nil
	}
	out = append(out, proto.Status{Thing: t.id, What: proto.StatusStaggered, Until: k.until, At: at})
	if replay || t.parts.stopUntil < k.until {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusHeld, Until: max(k.until, t.parts.stopUntil), At: at})
	}
	if t.parts.openUntil < k.until {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusOpen, Amount: k.harm, Until: k.until, At: at})
	} else if replay {
		out = append(out, proto.Status{Thing: t.id, What: proto.StatusOpen, Amount: openHarm, Until: t.parts.openUntil, At: at})
	}
	return out
}

// steadied gives a creature its poise back whole, as a reset makes it whole
// itself. A stagger that is on ends for the games too; a hold or a glow from
// something else stands.
func (s *Server) steadied(t *thing) {
	if k := &t.parts; t.staggered(s.now) {
		s.thingStatus(t, proto.StatusStaggered, 0, 0, s.now)
		if k.stopUntil < t.poise.until {
			s.thingStatus(t, proto.StatusHeld, 0, 0, max(k.stopUntil, s.now))
		}
		if k.openUntil < t.poise.until {
			s.thingStatus(t, proto.StatusOpen, 0, openHarm, max(k.openUntil, s.now))
		}
	}
	t.poise = poise{}
	s.newCourse(t)
}

// heavyPoise is what a heavy blow or shot drains on top of hitPoise: a skill,
// by its place in its weapon, or the last blow of a combo (ends).
func (s *Server) heavyPoise(t *thing, weapon progress.Type, skill int, ends bool, at float64) {
	name := ""
	switch k := combat.Of(weapon).Pick(skill); {
	case skill == 0 && ends:
		name = knockback.Finisher
	case skill > 0 && k != nil:
		name = k.ID
	}
	s.drainPoise(t, s.knocks().Weapons[weapon.ID()].Heavy[name], at)
}

// hitPoise is what a keeper's hit drains, by the weight of the weapon in
// their hand. A burn and a perk's harm drain nothing.
func (s *Server) hitPoise(p *player, t *thing, at float64, cause int) {
	switch cause {
	case proto.CauseBlow, proto.CauseShot, proto.CauseSpot:
		s.drainPoise(t, s.knocks().Weapons[p.char.Hand.ID()].Poise, at)
	}
}
