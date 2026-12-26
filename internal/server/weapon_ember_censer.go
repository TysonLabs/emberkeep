package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the server does for the Ember Censer's own parts (#606): Hearth-Mend,
// an orb that finds its own way, and Sanctuary Pulse, a ring that heals.

var (
	_ = doesOwn("hearth_mend", ownHooks{Hit: (*Server).hearthMend, Tick: (*Server).steerOrbs})
	_ = doesOwn("sanctuary_pulse", ownHooks{Hit: (*Server).sanctuaryPulse, Drop: (*Server).pulseDrop})
)

// orbs is what the server keeps of the orbs that go to somebody, and of the
// falls a Pulse has shortened.
type orbs struct {
	going map[*shot]*orb
	short map[*player]float64 // the downAt of the fall
}

// orb is one that goes to somebody: a hurt friend or an enemy.
type orb struct {
	friend *player
	foe    *thing
	told   [3]float64 // the way the games know, and since when
	toldAt float64
}

// The games are told of an orb's new way when it is this far off the one they
// know, in radians, and not more often than this, in seconds.
const (
	orbTurns = 2 * math.Pi / 180
	orbEvery = 0.1
)

// hearthMend sends the orb of a blow whose moment has come. The server alone
// says to whom: the reticle only chooses between enemies.
func (s *Server) hearthMend(p *player, b blow) bool {
	h, _ := combat.Own[combat.HearthMend](b.skill)
	from := chest(p.pos)
	k, sh := *b.skill, *b.skill.Shot
	k.Shot = &sh
	o := &orb{friend: s.hurtNear(p, from, sh.Range)}
	way := b.way(from)
	if o.friend != nil {
		k.Harm, sh.Mend, sh.Pierce = 0, h.Heal, false // it touches no enemy on its way (flyMend)
		way, _ = toward(from, chest(o.friend.pos))
	} else if o.foe = s.orbFoe(p, b, from, way, h.Aim*math.Pi/180); o.foe != nil {
		way, _ = toward(from, onBody(o.foe, from, way))
	}
	if o.friend != nil || o.foe != nil {
		sh.Range += h.Past
	}
	b.skill = &k
	s.fireWay(p, b, way)
	if o.friend != nil || o.foe != nil {
		o.told, o.toldAt = way, b.lands
		all := keeps[orbs](s)
		if all.going == nil {
			all.going = map[*shot]*orb{}
		}
		all.going[s.shots[len(s.shots)-1]] = o
	}
	s.loose(p, b)
	return true
}

// hurtNear gives the hurt friend nearest to a place, within reach and with no
// wall between, or nil.
func (s *Server) hurtNear(p *player, from [3]float64, reach float64) *player {
	var out *player
	f := &shot{in: p.in, by: p}
	for _, o := range s.players {
		_, d := toward(from, chest(o.pos))
		if d <= reach && f.hurtFriend(o) && s.mayHelp(p, o) && s.clear(p.in, from, chest(o.pos)) {
			out, reach = o, d
		}
	}
	return out
}

// orbFoe gives the enemy an orb goes to: the one the reticle is on, else the
// one nearest its line, at most aim off it, in range and with no wall between.
// It is nil when the reticle is on another thing that a shot may hit.
func (s *Server) orbFoe(p *player, b blow, from, way [3]float64, aim float64) *thing {
	// A graze by the orb's wide edge is not a reticle selection.
	on, met := s.under(p, b, from, way)
	if met && on == nil {
		return nil // a prop or quest target
	}
	var out *thing
	for _, t := range s.things {
		at := onBody(t, from, way)
		to, d := toward(from, at)
		if !s.mayHurt(p, t, b.lands) || d > b.skill.Shot.Range+t.girth || !s.clear(p.in, from, at) {
			continue
		}
		if t == on && b.target != nil && offBody(*b.target, t) <= t.girth+bodyRim {
			return t
		}
		if off := combat.OffWay(way, to); off <= aim {
			out, aim = t, off
		}
	}
	return out
}

// steerOrbs turns each orb to where the one it goes to is now. One whose
// friend is whole or down, or whose enemy is hit or gone, flies straight on.
func (s *Server) steerOrbs() {
	all := keeps[orbs](s)
	if len(all.going) == 0 {
		return
	}
	still := map[*shot]*orb{}
	for _, f := range s.shots {
		o := all.going[f]
		if o == nil {
			continue
		}
		var at [3]float64
		switch {
		case o.friend != nil && f.hurtFriend(o.friend) && s.mayHelp(f.by, o.friend):
			at = chest(o.friend.pos)
		case o.foe != nil && !slices.Contains(f.hit, o.foe) && s.has(o.foe) && s.mayHurt(f.by, o.foe, s.now):
			at = onBody(o.foe, f.pos, f.dir)
		default:
			continue
		}
		still[f] = o
		dir, d := toward(f.pos, at)
		if d < aimLeast {
			continue
		}
		// A shot is where it would be had it always flown this way.
		f.dir, f.from = dir, along(f.pos, dir, -f.gone)
		if combat.OffWay(o.told, dir) > orbTurns && s.now-o.toldAt >= orbEvery-1e-9 {
			o.told, o.toldAt = dir, s.now
			f.turn = &proto.ShotTurned{ID: f.id, How: proto.ShotHops, Pos: f.pos, Dir: dir, Speed: f.skill.Shot.Speed, Range: f.skill.Shot.Range - f.gone, At: s.now}
			s.tellIn(f.in, nil, *f.turn)
		}
	}
	all.going = still
}

// sanctuaryPulse heals the keeper and every friend in the circle, and lets
// those who are down there wait less.
func (s *Server) sanctuaryPulse(p *player, b blow) bool {
	h, _ := combat.Own[combat.SanctuaryPulse](b.skill)
	area := combat.Area{Form: combat.Circle, At: p.pos, Radius: b.skill.Around}
	for _, o := range s.players {
		switch {
		case !o.here || o.in != p.in || !s.mayHelp(p, o) || !s.inside(o.in, area, o.pos, physics.HalfWidth):
		case o.down:
			s.waitsLess(o, h.Down)
		default:
			s.mend(o, p, h.Heal)
		}
	}
	return true
}

// waitsLess leaves a keeper who is down share of what they still have to wait
// for: their Hearth-Bubble's time, the time until they get up by themselves,
// or in a dungeon the help they still need from a friend. Only the first
// Pulse of a fall does: with two, the second would leave next to nothing.
func (s *Server) waitsLess(p *player, share float64) {
	r, all := s.runOf(p), keeps[orbs](s)
	if r == nil || all.short[p] == p.downAt {
		return
	}
	if all.short == nil {
		all.short = map[*player]float64{}
	}
	all.short[p] = p.downAt
	less := func(at float64) float64 { return s.now + max(0, at-s.now)*share }
	switch {
	case r.kw != nil:
		p.bubbleUntil = less(p.bubbleUntil)
		for _, e := range s.fallNews(r, p) {
			s.tellOf(r, e)
		}
	case p.upAt > 0:
		p.upAt = less(p.upAt)
		s.tellOf(r, proto.Downed{Who: p.number, At: p.downAt, UpAt: p.upAt})
	default:
		p.revive = 1 - (1-p.revive)*share
		rate := 0.0
		if p.helped {
			rate = 1 / s.reviveTime(r)
		}
		s.tellOf(r, proto.Revive{Who: p.number, Share: p.revive, Rate: rate, At: s.now})
	}
}

// pulseDrop forgets the fall of a keeper who left.
func (s *Server) pulseDrop(p *player) {
	if !p.here {
		delete(keeps[orbs](s).short, p)
	}
}
