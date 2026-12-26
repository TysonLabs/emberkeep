package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The short-lived solid things of #480 (combat.Raise: Little Wall, Up You
// Go, Low Wall). They are in the server's fight only, never in a world's
// blocks, so nothing saves them, nobody builds on them and nothing is left
// when they go. Here they stop creatures and shots. A keeper's own body is
// moved by their game, which is told of each as a Laid and lets it stop
// and carry the body (physics.Solid).

// solid is one that is up.
type solid struct {
	in          int
	by          *player
	area        combat.Area
	height      float64
	shots       string // combat.PassAll, StopFoes or StopAll
	from, until float64
	said        proto.Laid // as the games were told
	walks       *walking   // a wall that goes forward (#469), or nil
	flowers     bool       // a mix has made it flower (#469): once
}

// coverHeight is how tall a raised thing must be for a creature not to hit
// over it, in blocks: Low Wall is knee-high and is no cover.
const coverHeight = 1.5

// solidStep is how far apart the places are that are looked at for a
// raised thing in the way, in blocks: less than the thinnest.
const solidStep = 0.1

// raiseSolid puts up a blow's raised thing. The enemies on its ground take
// the skill's harm and its toss, and are moved out of it: off a pillar on
// their own side, off a wall to its far side.
func (s *Server) raiseSolid(p *player, b blow) {
	r := b.skill.Raise
	at := b.point
	sin, cos := math.Sincos(b.yaw)
	if r.Ahead > 0 {
		at = [3]float64{p.pos[0] + cos*r.Ahead, p.pos[1], p.pos[2] + sin*r.Ahead}
	}
	if r.Ring {
		at = p.pos
	}
	area := r.Ground(at, b.yaw)
	s.strikeArea(p, area, b.skill.Harm, b.lands, proto.CauseBlow, func(t *thing) {
		if t.steady() {
			s.touches(p, t, b.skill, b.lands)
			return
		}
		if r.Ring {
			s.putOut(t, at, area.Radius+t.girth+solidStep-flat(t.pos, at))
		} else if r.Radius > 0 {
			s.putOut(t, at, r.Radius+t.girth+solidStep-flat(t.pos, at))
		} else {
			ahead := (t.pos[0]-area.At[0])*cos + (t.pos[2]-area.At[2])*sin
			s.putOut(t, [3]float64{t.pos[0] - cos, t.pos[1], t.pos[2] - sin}, r.Depth+t.girth+solidStep-ahead)
		}
		if b.skill.Toss > 0 {
			s.toss(t, b.skill.Toss, b.lands)
		}
		s.touches(p, t, b.skill, b.lands)
	})
	if r.Ring {
		for _, a := range fence(r, at) {
			o := &solid{in: p.in, by: p, area: a, height: r.Height, shots: r.Shots, from: b.lands, until: b.lands + r.Seconds}
			s.parts.solids = append(s.parts.solids, o)
			s.raised(o, b.family, b.n, twistLook(b.skill))
		}
		return
	}
	o := &solid{in: p.in, by: p, area: area, height: r.Height, shots: r.Shots, from: b.lands, until: b.lands + r.Seconds}
	if w := r.Walks; w != nil {
		o.walks = &walking{by: p, skill: b.skill, yaw: b.yaw, left: w.Blocks, pushed: map[*thing]bool{}}
	}
	s.parts.solids = append(s.parts.solids, o)
	s.raised(o, b.family, b.n, twistLook(b.skill))
}

// barred gives where a creature that goes to a place gets to with the
// raised things in its way: up to the first, then along it. One that
// already stands in one may walk out.
func (s *Server) barred(t *thing, to [3]float64) [3]float64 {
	var in []*solid
	for _, o := range s.parts.solids {
		if o.in == t.in && s.now < o.until && !o.area.Inside(t.pos, t.girth) {
			in = append(in, o)
		}
	}
	if len(in) == 0 {
		return to
	}
	reach := func(from, to [3]float64) [3]float64 {
		last := from
		n := int(math.Ceil(flat(from, to) / solidStep))
		for i := 1; i <= n; i++ {
			at := to
			for j := range at {
				at[j] = from[j] + (to[j]-from[j])*float64(i)/float64(n)
			}
			for _, o := range in {
				if o.area.Inside(at, t.girth) {
					return last
				}
			}
			last = at
		}
		return to
	}
	at := reach(t.pos, to)
	if at == to {
		return to
	}
	x := reach(at, [3]float64{to[0], at[1], at[2]})
	z := reach(at, [3]float64{at[0], at[1], to[2]})
	if flat(x, at) >= flat(z, at) {
		return x
	}
	return z
}

// covered says whether a raised thing keeps the hit of a creature's attack
// from a player: it stands between them, tall enough. A thrown shot is
// stopped in its flight or not at all, and what comes from a rooted
// creature or the end boss comes out of the ground.
func (s *Server) covered(t *thing, p *player) bool {
	if len(s.parts.solids) == 0 || t.steady() || t.brain.attack != nil && t.brain.attack.Lob > 0 {
		return false
	}
	n := int(math.Ceil(flat(t.pos, p.pos) / solidStep))
	for _, o := range s.parts.solids {
		if o.in != t.in || o.height < coverHeight || s.now < o.from || s.now >= o.until {
			continue
		}
		for i := 0; i <= n; i++ {
			at := t.pos
			for j := range at {
				at[j] += (p.pos[j] - t.pos[j]) * float64(i) / float64(max(1, n))
			}
			if o.area.Inside(at, 0) {
				return true
			}
		}
	}
	return false
}

// stopsShot gives the first place a step of a keeper's shot meets a solid
// block, or a raised thing that stops keepers' shots.
func (s *Server) stopsShot(in int, from, to [3]float64) ([3]float64, float64, bool) {
	hit, share, blocked := solidBetween(s.blocksOf(in), from, to)
	for _, o := range s.parts.solids {
		if o.in != in || o.shots != combat.StopAll || s.now >= o.until {
			continue
		}
		n := int(math.Ceil(max(flat(from, to), math.Abs(to[1]-from[1])) / solidStep))
		for i := 0; i <= n; i++ {
			k := float64(i) / float64(max(1, n))
			if blocked && k >= share {
				break
			}
			at := from
			for j := range at {
				at[j] += (to[j] - from[j]) * k
			}
			if at[1] <= o.area.At[1]+o.height && o.area.Inside(at, 0) {
				hit, share, blocked = at, k, true
				break
			}
		}
	}
	return hit, share, blocked
}
