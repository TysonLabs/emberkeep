package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Where a keeper's shots go (#505): to the place under their reticle, from
// the middle of their body, up, down or level, with the aim help for small
// children, and where a shot that stopped is over the ground.

// tallKinds are the heights of the creatures that are taller than a keeper, by
// kind: a shot at the head of one hits it.
var tallKinds = func() map[int]float64 {
	out := map[int]float64{}
	for id, kind := range kindNumbers {
		if k := creature.Named(id); k != nil && k.Tall > physics.Height {
			out[kind] = k.Tall
		}
	}
	return out
}()

// tall gives how high a thing is to a shot, in blocks: never less than a
// keeper, for a small one is hard enough to hit.
func (t *thing) tall() float64 { return max(physics.Height, tallKinds[t.kind]) }

// mayAim says whether a Strike's Target is one a keeper may aim at: numbers,
// and not too far off.
func (p *player) mayAim(at [3]float64) bool {
	return at == [3]float64{} || finite(at[:]...) && dist3(at, p.pos) <= proto.MaxTarget
}

// takesAim gives a blow the place its keeper aimed at.
func (p *player) takesAim(b blow, at [3]float64) blow {
	if at == [3]float64{} || b.skill.Shot == nil && b.skill.Held == nil {
		return b
	}
	from := chest(p.pos)
	if way, d := toward(from, at); d > aimLeast {
		b.rise = math.Asin(max(-1, min(1, way[1])))
	}
	b.target = &at
	return b
}

// aimLeast is the least way to a place that says which way it is, in blocks.
const aimLeast = 0.05

// aimsNow turns a blow to where its keeper aims by now: a shot that leaves at
// the end of a held skill.
func (p *player) aimsNow(b blow, yaw float64) blow {
	b.yaw, b.rise, b.target = yaw, p.rise, nil
	return b
}

// way gives the way a blow's shot leaves a place: to the place under the
// reticle. The keeper may have walked on since they aimed. When that brought
// them past the place, or there is none, it goes the way the blow faces.
func (b blow) way(from [3]float64) [3]float64 {
	ahead := combat.WayTo(b.yaw, b.rise)
	if b.target == nil {
		return ahead
	}
	to, d := toward(from, *b.target)
	if d <= aimLeast || to[0]*ahead[0]+to[1]*ahead[1]+to[2]*ahead[2] <= 0 {
		return ahead
	}
	return to
}

// fire starts the shots of a blow whose moment has come: one, or Count
// in a fan Spread apart (#371: Triple Shot), the middle one to the place under
// the reticle. Only a middle one leans with the assist; the others rise or
// fall as it does, so that a fan stays flat.
func (s *Server) fire(p *player, b blow) {
	sh := b.skill.Shot
	n := max(1, sh.Count)
	way := b.way(chest(p.pos))
	middle := way
	if n%2 == 1 {
		middle = s.lean(p, b, way, sh.Assist)
	}
	fan := way
	if middle != way && n > 1 {
		if level := math.Hypot(way[0], way[2]); level > 1e-9 {
			fan = combat.WayTo(math.Atan2(way[2], way[0]), math.Asin(max(-1, min(1, middle[1]))))
		}
	}
	for k := range n {
		dir := middle
		if off := (float64(k) - float64(n-1)/2) * sh.Spread; off != 0 {
			dir = combat.Aside(fan, off)
		}
		s.fireWay(p, b, dir)
	}
}

// fireOne starts one shot of a blow: off to the right of the place under the
// reticle, leant toward an enemy within assist.
func (s *Server) fireOne(p *player, b blow, off, assist float64) {
	s.fireWay(p, b, s.lean(p, b, combat.Aside(b.way(chest(p.pos)), off), assist))
}

// fireWay starts one shot of a blow from the middle of the body.
func (s *Server) fireWay(p *player, b blow, dir [3]float64) {
	from := chest(p.pos)
	f := &shot{in: p.in, by: p, skill: b.skill, family: b.family, n: b.n, from: from, dir: dir, pos: from, at: b.lands, last: b.lands, drawn: b.drawn, step: b.step}
	s.shots = append(s.shots, f)
	s.tellShot(f, b.skill.Shot.Range)
}

// lean gives the way of a shot of a blow with the aim help (Shot.Assist): to
// the enemy nearest the reticle's line, within assist, in range and with no
// wall between. A shot that already goes to an enemy keeps to that one, at the
// height the reticle has on it, and one that goes to another thing a shot may
// hit is left alone. A shot that mends looks for hurt friends.
func (s *Server) lean(p *player, b blow, way [3]float64, assist float64) [3]float64 {
	if assist <= 0 {
		return way
	}
	from, sh := chest(p.pos), b.skill.Shot
	if sh.Mend > 0 {
		return s.leanToFriend(p, b, way, assist)
	}
	on, stop := s.under(p, b, from, way)
	if stop {
		if on == nil {
			return way
		}
		// To its middle: it may walk on while the shot flies.
		at := onBody(on, from, way)
		if to, d := toward(from, at); d > aimLeast && s.clear(p.in, from, at) {
			return to
		}
		return way
	}
	out, best := way, assist
	for _, t := range s.things {
		if !s.mayHurt(p, t, b.lands) {
			continue
		}
		at := onBody(t, from, way)
		at[1] = max(at[1], t.pos[1]+shotRise)
		to, d := toward(from, at)
		if flat(from, at) < 1e-9 || d > sh.Range+t.girth {
			continue
		}
		if off := combat.OffWay(way, to); off <= best && s.clear(p.in, from, at) {
			out, best = to, off
		}
	}
	return out
}

// bodyRim is how far inside its head and its feet a creature is aimed at, in
// blocks.
const bodyRim = 0.3

// onBody gives the place on the middle line of a thing's body that a way from
// a place is nearest to in height.
func onBody(t *thing, from, way [3]float64) [3]float64 {
	y := t.pos[1] + shotRise
	if level := math.Hypot(way[0], way[2]); level > 1e-9 {
		y = from[1] + way[1]/level*flat(from, t.pos)
	}
	return [3]float64{t.pos[0], max(t.pos[1]+bodyRim, min(t.pos[1]+t.tall()-bodyRim, y)), t.pos[2]}
}

// under gives what a shot of a blow would come to with no help: the enemy the
// reticle is on, else the first one, or for a shot that goes on through them
// the one it goes through most nearly in the middle; or nil for a pane, a
// lantern or a quest's thing that wants a shot. ok is false when it comes to
// none of them before its range or a wall.
func (s *Server) under(p *player, b blow, from, way [3]float64) (on *thing, ok bool) {
	sh := b.skill.Shot
	far := s.shotGets(p.in, from, way, sh.Range)
	to := along(from, way, far)
	first, best := 2.0, math.Inf(1)
	for _, t := range s.things {
		at, met := shotMeets(from, to, t, sh.Width)
		if !met || !s.mayHurt(p, t, b.lands) {
			continue
		}
		rank := at
		if sh.Pierce {
			mid, _ := toward(from, onBody(t, from, way))
			rank = combat.OffWay(way, mid)
		}
		if b.target != nil && offBody(*b.target, t) <= t.girth+bodyRim {
			rank -= 10 // the reticle is on it
		}
		if first = min(first, at); rank < best {
			on, best = t, rank
		}
	}
	f := &shot{in: p.in, by: p, skill: b.skill, family: b.family, n: b.n, drawn: b.drawn, step: b.step}
	if at, met := s.propMet(f, from, to); met && at < first {
		on, first = nil, at
	}
	if at, met := s.questMet(f, from, to); met && at < first {
		on, first = nil, at
	}
	return on, first <= 1
}

// along gives the place so far along a way.
func along(from, way [3]float64, far float64) [3]float64 {
	for i := range from {
		from[i] += way[i] * far
	}
	return from
}

// lookStep is how far one look along a shot's way goes, in blocks: short, for
// solidBetween looks at every block of the box round it.
const lookStep = 1.0

// shotGets gives how far a shot gets along a way before a wall, at most far.
func (s *Server) shotGets(in int, from, way [3]float64, far float64) float64 {
	for gone := 0.0; gone < far; gone += lookStep {
		step := min(lookStep, far-gone)
		if _, share, blocked := s.stopsShot(in, along(from, way, gone), along(from, way, gone+step)); blocked {
			return gone + step*share
		}
	}
	return far
}

// clear says whether a shot gets from one place to another.
func (s *Server) clear(in int, from, to [3]float64) bool {
	way, d := toward(from, to)
	return s.shotGets(in, from, way, d) >= d
}

// offBody gives how far a place is from a thing's upright body, in blocks:
// along the ground alone, as long as the place is no higher and no lower than
// the body.
func offBody(at [3]float64, t *thing) float64 {
	over := max(0, t.pos[1]-at[1], at[1]-t.pos[1]-t.tall())
	return math.Hypot(flat(at, t.pos), over)
}

// groundUnder gives the place on the ground under a place, at most so far
// down. With no ground there it is as far down as a shot flies over it.
func (s *Server) groundUnder(in int, at [3]float64, most float64) [3]float64 {
	if down, _, ok := solidBetween(s.blocksOf(in), at, [3]float64{at[0], at[1] - most, at[2]}); ok {
		return down
	}
	return [3]float64{at[0], at[1] - shotRise, at[2]}
}

// fallsFar is how far down what a shot leaves behind falls, in blocks.
const fallsFar = 64.0

// ground gives the place on the ground under a shot that stopped. One that
// stopped on a creature has its ground under that one's feet, and one on a
// wall a little before the wall.
func (f *shot) ground(s *Server, most float64) [3]float64 {
	at := f.pos
	if f.hitOn.Hit == proto.HitBlock {
		at = along(at, f.dir, -shotOff)
	}
	if f.hitOn.Hit == proto.HitThing && f.on != nil {
		at[1] = max(f.on.pos[1], min(at[1], f.on.pos[1]+shotRise))
	}
	return s.groundUnder(f.in, at, most)
}

// underFlight gives where a level strip along the whole way of a shot starts:
// under where the shot left, as high as the ground is under the middle of its
// way.
func (s *Server) underFlight(f *shot) [3]float64 {
	mid := s.groundUnder(f.in, along(f.from, f.dir, dist3(f.from, f.pos)/2), fallsFar)
	return [3]float64{f.from[0], mid[1], f.from[2]}
}

// shotOff is how far before the block it hit a shot counts as standing, in
// blocks.
const shotOff = 0.05
