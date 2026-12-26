package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/combos"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The bosses' combos (#635), data/world/combos.json. A boss makes its moves
// in their order: a single blow, a combo, and again. Each blow of a combo is
// an attack of its own, with its own WindUp and Landed, so it is dodged,
// parried and rolled through as any other. Only the last is followed by
// Opened, and by the one long rest. What ends a combo early (its poise breaks,
// it is held, its target is gone, it goes home) ends it there: the blow that
// hit last then opens it as a single one does.

// course is where a boss is in its fight. Its zero value is a new fight.
type course struct {
	next int          // the move after the one under way
	move *combos.Move // the move under way, or nil
	step int          // which of its blows
	half bool         // it was at half its health: it has roared, or roars
	roar float64      // until when it roars, in server seconds
}

// movesOf are the moves of the kinds of creature that have them.
var movesOf = func() map[int]*combos.Boss {
	out := make(map[int]*combos.Boss)
	for i := range combos.Built().Bosses {
		b := &combos.Built().Bosses[i]
		kind, ok := kindNumbers[b.Creature]
		if !ok {
			panic(combos.File + ": there is no creature " + b.Creature)
		}
		out[kind] = b
	}
	return out
}()

// newCourse begins a boss's fight anew. Whatever makes a creature whole again
// calls it, through steadied.
func (t *thing) newCourse() {
	if t.brain != nil {
		t.brain.course = course{}
	}
}

// last says whether no blow follows the one under way.
func (b *brain) last() bool {
	return b.course.move == nil || b.course.step == len(b.course.move.Steps)-1
}

// rest gives how long after its last hit a boss's move leaves it open, or 0
// for an attack that is no move.
func (t *thing) rest() float64 {
	m := t.brain.course.move
	if m == nil || !t.brain.last() {
		return 0
	}
	if t.isHeroic() {
		return max(combos.LeastRest, m.Rest*heroic.Built().Wait)
	}
	return m.Rest
}

// begins starts a boss's next move on a target so far away, if it reaches it.
func (s *Server) begins(t *thing, moves []combos.Move, p *player, d float64) bool {
	b := t.brain
	m := &moves[b.course.next%len(moves)]
	a := m.Steps[0].Blow()
	if d <= a.Range && a.Leap && !s.canLeap(t, p.pos) {
		m = &moves[0] // no room to leap: its single blow, and the leap comes later
		a = m.Steps[0].Blow()
	} else if d <= a.Range {
		b.course.next++
	}
	switch far := manners[t.kind].far; {
	case d <= a.Range && !(a.Lob > 0 && s.hushed(t)):
		b.course.move, b.course.step = m, 0
		s.strikes(t, p.pos)
		return true
	case far != nil && d > a.Range && d <= max(b.reach, far.Range):
		s.windUp(t, far, p) // the Old Rootmother's Root Slam, for one out of reach
		return true
	}
	return false
}

// strikes starts the wind-up of the blow a move has come to, at a place.
func (s *Server) strikes(t *thing, aim [3]float64) {
	b := t.brain
	step := &b.course.move.Steps[b.course.step]
	a := step.Blow()
	area, facing := a.Area(t.pos, aim)
	areas := []combat.Area{area}
	switch {
	case step.Gaps:
		areas = splashes(area, facing, -0.5, 0.5)
	case a == creature.Splash:
		areas = splashes(area, facing, 0, -1, 1)
	}
	shift := step.Delay + t.heroicShift(a)
	if a.Lob > 0 {
		shift += a.Flight(flat(areas[0].At, t.pos))
	}
	s.startAttack(t, a, facing, areas, shift, max(1, int(math.Round(float64(a.Harm)*b.course.move.Share()))))
}

// splashes gives the Drowned Gardener's circles in a row across the way it
// throws, each so many gaps from the middle.
func splashes(middle combat.Area, facing float64, at ...float64) (out []combat.Area) {
	for _, k := range at {
		o := middle
		o.At[0] -= math.Sin(facing) * k * splashGap
		o.At[2] += math.Cos(facing) * k * splashGap
		out = append(out, o)
	}
	return out
}

// chains starts the next blow of a combo when it is due, and says whether it
// did. With its target gone, or no room to leap, the combo is over.
func (s *Server) chains(t *thing) bool {
	b := t.brain
	if b.last() || !b.landed {
		return false
	}
	step := &b.course.move.Steps[b.course.step+1]
	if s.now < b.hitAt()+step.After {
		return false
	}
	p, a := b.target, step.Blow()
	if p == nil || !t.run.up(p) || !s.sees(t.run, p) || !sameFloor(t, p) || a.Lob > 0 && s.hushed(t) {
		s.unchain(t)
		return false
	}
	// It goes no farther than the blow reaches: who walks out of it is out.
	aim := t.pos
	d := flat(p.pos, t.pos)
	way := b.way
	if step.Aim && d > 0 {
		way = [2]float64{(p.pos[0] - t.pos[0]) / d, (p.pos[2] - t.pos[2]) / d}
	}
	far := min(d, a.Range)
	if step.Gaps {
		far = min(flat(b.area.At, t.pos), a.Range) // between the splashes before it
	}
	aim[0], aim[2] = aim[0]+way[0]*far, aim[2]+way[1]*far
	if a.Leap && !s.canLeap(t, aim) {
		s.unchain(t)
		return false
	}
	b.course.step++
	s.strikes(t, aim)
	return true
}

// unchain ends a combo at a blow that has hit: that one opens the boss after
// all, for as long as a single one does. A wind-up is ended by giveUp.
func (s *Server) unchain(t *thing) {
	b := t.brain
	if b.last() {
		return
	}
	b.course.move = nil
	if b.attack != nil && b.landed && s.now < b.openAt(t) {
		s.tellThing(t, proto.Opened{ID: t.id, At: max(b.hitAt(), s.now), Until: b.openAt(t)})
	}
}
