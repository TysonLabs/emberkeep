package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/survival"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Health Orbs (#670). An orb belongs to one keeper: only their game is told of
// it, and it goes to them by itself when they come near. They come from a
// creature that is defeated, on one roll for everyone who took part, and from a
// boss whose health falls past a notch of its bar. Seedlings, quests' foes,
// Sparring and duels give none: their defeats never come here.

// orb is a Health Orb that lies for one keeper.
type orb struct {
	id    int
	at    [3]float64
	until float64
	w     *world.World // where it lies: it is gone when its keeper is elsewhere
}

const (
	orbGap  = 1.2 // blocks between two orbs of a keeper
	orbRing = 3.0 // how far beyond a boss's side its orbs lie
	orbHigh = 2.5 // how far above or below them a keeper takes an orb
)

// elite says whether a creature gives an orb more often: a pack's leader, a
// strong foe or a boss.
func (t *thing) elite() bool {
	if d := t.den(); d != nil {
		return d.kind.Loot != encounter.LootNone
	}
	return t.loot != gear.FromEnemy || t.bossy()
}

// bossy says whether a creature's bar has notches: the bosses of the land's
// arenas and courts, those with a Heroic banner, and the bosses of the dungeons
// and of the Keep's wards.
func (t *thing) bossy() bool {
	if d := t.den(); d != nil {
		return d.pocket.Role == encounter.Arena || d.pocket.Role == encounter.Court || heroic.Built().Boss(d.kind.ID) != nil
	}
	if t.slot != nil {
		return dungeon.MiniBoss(t.slot.kindID)
	}
	return t.run != nil && t.run.delve != nil && (t.loot == gear.FromBoss || t.loot == gear.FromEndBoss)
}

// orbFrom rolls once for an orb of a defeated creature, with a copy for each
// keeper who took part.
func (s *Server) orbFrom(t *thing, there []*player) {
	n := &survival.Built().Orb
	hurt := slices.ContainsFunc(there, func(p *player) bool {
		return float64(p.health) < n.HurtBelow*float64(p.most())
	})
	if s.rand().Float64() >= n.ChanceOf(t.elite(), hurt) {
		return
	}
	for _, p := range there {
		s.layOrbs(p, t, 1, proto.OrbCreature)
	}
}

// notch gives the orbs of the notches a boss's health has fallen past. Each
// gives them once in a fight: health it gets back does not bring them again.
func (s *Server) notch(t *thing) {
	past := survival.Passed(t.health, t.most) - t.notches
	if past <= 0 || t.run == nil || !t.bossy() {
		return
	}
	t.notches += past
	n := survival.Built().Orb.Notch
	each := 0
	for range past {
		each += n[0] + s.rand().IntN(n[1]-n[0]+1)
	}
	for _, p := range t.run.players {
		if a := t.arena(); a != nil {
			if !a.has(p) {
				continue
			}
		} else if d := t.den(); d != nil && !d.pocket.holds(p.pos, d.pocket.leash()) || walled(p, t) {
			continue
		}
		s.layOrbs(p, t, each, proto.OrbNotch)
	}
}

// orbLand says where a creature's orbs may lie: where it fights.
func (s *Server) orbLand(t *thing) func(x, y, z int) bool {
	middle := func(x, y, z int) [3]float64 { return [3]float64{float64(x) + 0.5, float64(y), float64(z) + 0.5} }
	switch d := t.den(); {
	case d != nil && d.pocket.arena != nil && d.pocket.arena.sealed: // within its edge
		return func(x, y, z int) bool {
			at := middle(x, y, z)
			return s.wild(x, z) && d.pocket.arena.edge.Holds(at[0], at[2], 0.5) && math.Abs(at[1]-d.pocket.y) <= pocketTall
		}
	case d != nil:
		return func(x, y, z int) bool {
			return s.wild(x, z) && d.pocket.holds(middle(x, y, z), d.pocket.leash())
		}
	case t.run.kw != nil:
		return func(x, y, z int) bool { return t.run.kw.holds(middle(x, y, z)) }
	}
	room := t.run.delve.lay.Rooms[t.run.delve.room]
	return func(x, y, z int) bool { return room.Inside(middle(x, y, z), 1) }
}

// layOrbs lays orbs of a creature for a keeper, on ground that they can walk
// to, apart from each other and clear of a blow that is on its way.
func (s *Server) layOrbs(p *player, t *thing, count, source int) {
	w := s.worldOf(p)
	if w == nil || p.in != t.in || !p.here {
		return
	}
	places := lootPlaces(w, p.pos, t.pos, s.orbLand(t))
	if len(places) == 0 {
		return // no way there: they hang on a wall, or stand outside
	}
	danger := make([]float64, len(places))
	for i, at := range places {
		if s.marked(t.in, at) {
			danger[i] = 100
		}
	}
	n := &survival.Built().Orb
	for i := range count {
		want := t.pos
		if source == proto.OrbNotch {
			turn := 2 * math.Pi * (float64(i) + 0.8*s.rand().Float64()) / float64(count)
			ring := t.girth + orbRing
			want = [3]float64{t.pos[0] + ring*math.Cos(turn), t.pos[1], t.pos[2] + ring*math.Sin(turn)}
		}
		best, cost := places[0], math.Inf(1)
		for k, at := range places {
			c := flat(at, want) + danger[k]
			if source == proto.OrbNotch && flat(at, t.pos) < t.girth+1 {
				c += 10 // under the boss
			}
			if slices.ContainsFunc(p.orbs, func(o *orb) bool { return flat(o.at, at) < orbGap }) {
				c += 50
			}
			if c < cost {
				best, cost = at, c
			}
		}
		if len(p.orbs) >= n.MostLive {
			s.orbGone(p, p.orbs[0], proto.OrbOver) // the oldest makes room
			p.orbs = p.orbs[1:]
		}
		s.lastID++
		o := &orb{id: s.lastID, at: best, until: s.now + n.Lasts, w: w}
		p.orbs = append(p.orbs, o)
		p.out = append(p.out, proto.Orb{ID: o.id, Source: source, Thing: t.id, Pos: o.at, From: s.now, Until: o.until})
	}
}

// marked says whether an attack that is on its way will hit a place.
func (s *Server) marked(in int, at [3]float64) bool {
	return slices.ContainsFunc(s.things, func(t *thing) bool {
		return t.in == in && t.brain != nil && t.brain.winding() && t.brain.inside(at, 0.5)
	})
}

func (s *Server) orbGone(p *player, o *orb, why int) {
	p.out = append(p.out, proto.OrbGone{ID: o.id, Why: why, At: s.now})
}

// dropOrbs takes away every orb of a keeper.
func (s *Server) dropOrbs(p *player) {
	for _, o := range p.orbs {
		s.orbGone(p, o, proto.OrbOver)
	}
	p.orbs = nil
}

// orbTick gives a keeper the orbs they are near to, and takes away the old. One
// who needs neither a charge nor health leaves them where they lie.
func (s *Server) orbTick(p *player) {
	if len(p.orbs) == 0 {
		return
	}
	n, w := &survival.Built().Orb, s.worldOf(p)
	p.orbs = slices.DeleteFunc(p.orbs, func(o *orb) bool {
		switch {
		case o.w != w || s.now >= o.until:
			s.orbGone(p, o, proto.OrbOver)
		case p.down || flat(p.pos, o.at) > n.Reach || math.Abs(p.pos[1]-o.at[1]) > orbHigh:
			return false
		case p.flask.charges < s.mostCharges(p):
			p.flask.charges++
			s.orbGone(p, o, proto.OrbCharge)
		case p.health < p.most():
			s.orbGone(p, o, proto.OrbHeal)
			s.heal(p, int(math.Round(n.Heal*float64(p.most()))))
		default:
			return false
		}
		return true
	})
}
