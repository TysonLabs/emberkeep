package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The perks of worn gear (#604, "Perks" in docs/loot_and_gear.md). How much
// each does is perk_numbers in data/gear/catalogue.json. Muck Walker and the
// light of Lantern Light are the games' own: they move and light the keeper.

// perkHit is harm of a perk on its way to a creature. It lands in tickPerks and
// not at once: a hit is often in the middle of a walk over s.things.
type perkHit struct {
	by    *player
	on    *thing
	harm  int
	at    float64
	cause int
}

// wears says whether a keeper has a perk now.
func (p *player) wears(perk string) bool { return p.kit.HasPerk(perk, p.char.Hand) }

// within says whether two places are within so many blocks, along the ground and
// up and down.
func within(a, b [3]float64, blocks float64) bool {
	return flat(a, b) <= blocks && math.Abs(a[1]-b[1]) <= blocks
}

// shareOf gives a share of some harm, at least 1.
func shareOf(harm int, share float64) int { return max(1, int(math.Round(float64(harm)*share))) }

// perksHit is what a keeper's perks do for a hit on a creature: raw is its harm
// before the creature's level and glow, and did what it took.
func (s *Server) perksHit(p *player, t *thing, raw, did int, at float64, cause int) {
	switch cause {
	case proto.CauseBlow, proto.CauseShot, proto.CauseSpot:
	default:
		return // a burn is no hit, and a perk sets off no perk
	}
	if t.health > 0 && p.wears(loot.BigShove) {
		s.bigShove(p, t, did, at)
	}
	if p.wears(loot.WarmSpark) {
		s.warmSpark(p, t, raw, at)
	}
}

// heavy says whether a creature is too big for Big Shove: a boss, a leader, a
// wide one or one that never leaves its place.
func (t *thing) heavy() bool {
	return t.steady() || manners[t.kind].big || t.loot == gear.FromStrongEnemy || t.loot == gear.FromBoss || t.loot == gear.FromEndBoss
}

// bigShove pushes a creature away from the keeper for a big hit, only as far as
// it could walk there itself.
func (s *Server) bigShove(p *player, t *thing, did int, at float64) {
	n := &loot.Built().PerkNumbers.BigShove
	if t.heavy() || at < t.shovedAt || float64(did) < n.HealthShare*float64(t.most) {
		return
	}
	t.shovedAt = at + n.Rest
	dx, dz, d := t.pos[0]-p.pos[0], t.pos[2]-p.pos[2], flat(t.pos, p.pos)
	if d < 1e-9 {
		dx, dz, d = math.Cos(p.yaw), math.Sin(p.yaw), 1
	}
	to, _ := s.leapTo(t, [3]float64{t.pos[0] + dx/d*n.Blocks, t.pos[1], t.pos[2] + dz/d*n.Blocks})
	// It stops at the first body in its way: room made only where it ends
	// could put it out on that body's far side. A body it is pushed away from,
	// as the keeper who hit it from up close, does not stop it.
	steps := int(math.Ceil(flat(t.pos, to) / solidStep))
	last := t.pos
	for i := 1; i <= steps; i++ {
		u := float64(i) / float64(steps)
		at := [3]float64{t.pos[0] + (to[0]-t.pos[0])*u, t.pos[1], t.pos[2] + (to[2]-t.pos[2])*u}
		if r := s.room(t, at); (r[0]-at[0])*dx+(r[2]-at[2])*dz < -1e-9 {
			break
		}
		last = at
	}
	if last != t.pos {
		s.shift(t, last)
	}
}

// warmSpark throws a spark from a creature that was hit to the nearest other
// one.
func (s *Server) warmSpark(p *player, t *thing, raw int, at float64) {
	n := &loot.Built().PerkNumbers.WarmSpark
	if at < p.sparkAt {
		return
	}
	var to *thing
	for _, o := range s.things {
		if o == t || o.brain == nil || !s.mayHurt(p, o, at) || o.asleep(at) || !within(t.pos, o.pos, n.Blocks) || to != nil && flat(t.pos, o.pos) >= flat(t.pos, to.pos) {
			continue
		}
		if _, _, blocked := solidBetween(s.blocksOf(t.in), chest(t.pos), chest(o.pos)); !blocked {
			to = o
		}
	}
	if to == nil {
		return
	}
	p.sparkAt = at + n.Rest
	lands := at + n.Flight
	s.perkHits = append(s.perkHits, perkHit{p, to, shareOf(raw, n.HarmShare), lands, proto.CauseSpark})
	s.tellThing(t, proto.PerkSpark{Who: p.number, From: t.id, To: to.id, At: at, Lands: lands})
}

// thorns gives a share of a melee hit on a keeper back to the attacker. harm is
// the hit's before armour.
func (s *Server) thorns(p *player, by *thing, harm int, at float64) {
	n := &loot.Built().PerkNumbers.ThornBounce
	if by.brain == nil || by.brain.attack == nil || by.brain.attack.Lob > 0 || !within(p.pos, by.pos, n.Blocks+by.girth+physics.HalfWidth) || !p.wears(loot.ThornBounce) {
		return
	}
	s.perkHits = append(s.perkHits, perkHit{p, by, shareOf(harm, n.HarmShare), at, proto.CauseThorns})
}

// tickPerks lands the sparks and the thorns whose time has come.
func (s *Server) tickPerks() {
	if len(s.perkHits) == 0 {
		return
	}
	var now []perkHit
	s.perkHits = keepIf(s.perkHits, func(h perkHit) bool {
		if h.at > s.now {
			return true
		}
		now = append(now, h)
		return false
	})
	for _, h := range now {
		if h.by.here && s.has(h.on) && s.mayHurt(h.by, h.on, h.at) && s.hurtBy(h.by, h.on, h.harm, h.at, h.cause) {
			s.defeat(h.on, h.at)
		}
	}
}

// befriended gives the harm of a hit on a keeper after the Good Friend of
// another of the fight who is near and up: once, however many there are.
func (s *Server) befriended(r *run, p *player, harm int) int {
	n := &loot.Built().PerkNumbers.GoodFriend
	for _, o := range r.players {
		if o != p && harm > 0 && r.up(o) && o.in == p.in && within(o.pos, p.pos, n.Blocks) && o.wears(loot.GoodFriend) {
			return shareOf(harm, 1-n.LessShare)
		}
	}
	return harm
}

// luckyFinds gives how much more of a material Lucky Finder finds with so much
// of it: a part of one is found by chance.
func (s *Server) luckyFinds(p *player, count int) int {
	if !p.wears(loot.LuckyFinder) {
		return 0
	}
	whole, part := math.Modf(float64(count) * loot.Built().PerkNumbers.LuckyFinder.MoreShare)
	if s.rand().Float64() < part {
		whole++
	}
	return int(whole)
}

// secondWind gives some health back to each keeper of a beaten creature's
// fight who has the perk.
func (s *Server) secondWind(r *run, t *thing) {
	if r == nil {
		return
	}
	for _, p := range r.players {
		if !p.down && p.health > 0 && t.minds(p) && p.wears(loot.SecondWind) {
			s.mend(p, p, int(math.Ceil(float64(p.most())*loot.Built().PerkNumbers.SecondWind.HealthShare)))
		}
	}
}
