package server

import (
	"maps"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Mirrors that throw a ray (use.aim). The ray goes from the first mirror to
// the next, and from the last one to the things of the step: one that it
// passes over is lit and stays lit. A mirror that found the next one stays as
// it is. Turning is all there is to do, and the way up and down is the ray's
// own: so one key is enough, and holding it round finds everything.

const (
	aimWide  = 0.03 // half the width of the ray, in radians
	aimMost  = 0.5  // the farthest one ask turns a mirror
	aimStart = 0.9  // how far from its first goal a mirror begins
)

// spotAt gives where one of a prop's things stands.
func (s *Server) spotAt(p *player, v questView, prop string, n int) ([3]float64, bool) {
	pr, ok := v.q.Prop(prop)
	if !ok || n < 1 || n > len(pr.Spots) {
		return [3]float64{}, false
	}
	at, ok := s.questPlace(p, v.q, v.q.SceneOf(v.i), pr.Spots[n-1].Place)
	return at.at, ok && at.in == p.in
}

// goals gives the ways of what a mirror is to find: the next mirror, or each
// thing that is not lit yet, by its spot.
func (s *Server) goals(p *player, v questView, n int) (ways map[int]float64, ok bool) {
	u := v.s.Use
	from, ok := s.spotAt(p, v, u.Aim, n)
	if !ok {
		return nil, false
	}
	ways = map[int]float64{}
	if n < u.Mirrors {
		to, ok := s.spotAt(p, v, u.Aim, n+1)
		ways[n+1] = math.Atan2(to[2]-from[2], to[0]-from[0])
		return ways, ok
	}
	pr, _ := v.q.Prop(u.Prop)
	for k := range pr.Spots {
		if to, ok := s.spotAt(p, v, u.Prop, k+1); ok && !slices.Contains(v.e.Marks, pr.Mark(k+1)) {
			ways[k+1] = math.Atan2(to[2]-from[2], to[0]-from[0])
		}
	}
	return ways, true
}

// mirrors sets the mirrors of a step up, and after the Show hint turns all but
// the last the right way.
func (s *Server) mirrors(p *player, v questView) {
	m := p.moreOf(v)
	if m.aims == nil {
		m.aims = map[int]float64{}
		for _, o := range partyOf(p) { // who comes later finds them as they stand
			if o != p && o.here && o.in == p.in && o.looksAt(v) && o.q.more.key == v.key() && len(o.q.more.aims) > 0 {
				m.aims = maps.Clone(o.q.more.aims)
				break
			}
		}
	}
	for n := 1; n <= v.s.Use.Mirrors; n++ {
		_, set := m.aims[n]
		if set && !(p.eased(v) && n < v.s.Use.Mirrors) {
			continue
		}
		ways, ok := s.goals(p, v, n)
		if !ok || len(ways) == 0 {
			continue
		}
		first := slices.Min(keysOf(ways))
		if p.eased(v) && n < v.s.Use.Mirrors {
			m.aims[n] = ways[first]
		} else {
			m.aims[n] = math.Remainder(ways[first]-aimStart, 2*math.Pi)
		}
	}
}

func keysOf(m map[int]float64) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// passesOn says whether a mirror throws the ray on the next one.
func (s *Server) passesOn(p *player, v questView, n int) bool {
	aim, set := p.q.more.aims[n]
	ways, ok := s.goals(p, v, n)
	return set && ok && n < v.s.Use.Mirrors && math.Abs(turnTo(aim, ways[n+1])) < 1e-6
}

// toTurn gives the mirror that is to turn now: the first that does not pass
// the ray on.
func (s *Server) toTurn(p *player, v questView) int {
	for n := 1; n < v.s.Use.Mirrors; n++ {
		if !s.passesOn(p, v, n) {
			return n
		}
	}
	return max(1, v.s.Use.Mirrors)
}

// mirrorAt says how a mirror stands: the way it throws the ray, and done when
// it passes it on.
func (s *Server) mirrorAt(p *player, v questView, n int, e *proto.QuestProp) {
	if !p.looksAt(v) || p.q.more.key != v.key() || n > v.s.Use.Mirrors {
		return
	}
	e.Yaw = p.q.more.aims[n]
	if s.passesOn(p, v, n) {
		e.State = proto.PropDone
	}
}

// turnMirror turns a mirror towards where a keeper asks, for them and for the
// friends who share the step, and lights what the ray passes over.
func (s *Server) turnMirror(p *player, v questView, r proto.PropAct) bool {
	u := v.s.Use
	if u == nil || u.Aim == "" || u.Aim != r.Prop || r.Spot < 1 || r.Spot > u.Mirrors || !finite(r.Turn) || !p.looksAt(v) {
		return false
	}
	at, ok := s.spotAt(p, v, u.Aim, r.Spot)
	if !ok || !isNear(p.pos, at, questArm) {
		return false
	}
	m := p.moreOf(v)
	was, set := m.aims[r.Spot]
	if !set {
		return false
	}
	if s.passesOn(p, v, r.Spot) {
		return true // it stays
	}
	by := max(-aimMost, min(aimMost, turnTo(was, r.Turn)))
	aim := math.Remainder(was+by, 2*math.Pi)
	ways, _ := s.goals(p, v, r.Spot)
	passes := func(way float64) bool {
		to := turnTo(was, way)
		return to >= min(0, by)-aimWide && to <= max(0, by)+aimWide
	}
	if r.Spot < u.Mirrors && passes(ways[r.Spot+1]) {
		aim = ways[r.Spot+1]
	}
	m.aims[r.Spot] = aim
	p.q.idle = 0
	for _, o := range partyOf(p) {
		if s.shares(p, o, v) && o.looksAt(v) {
			// One that passes the ray on for them stays.
			if om := o.moreOf(v); om.aims != nil && !s.passesOn(o, v, r.Spot) {
				om.aims[r.Spot] = aim
			}
		}
	}
	if r.Spot < u.Mirrors || s.toTurn(p, v) != r.Spot {
		return true // the ray does not come this far yet
	}
	lit := keysOf(ways)
	slices.Sort(lit)
	for _, n := range lit {
		if !passes(ways[n]) {
			continue
		}
		if out := s.credit(p, v, quest.Did{What: quest.DidUse, Prop: u.Prop, Spot: n}); out == quest.StepDone {
			break
		}
	}
	return true
}
