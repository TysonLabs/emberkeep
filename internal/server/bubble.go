package server

import (
	"math"
	"slices"

	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Hearth-Bubble (#609): a keeper knocked out on the open land, in a ward
// of the Keep or at an encounter site, stays where they fell. They cannot act
// or be hurt. A friend who stands by for revive_s helps them up there
// (revives, delveUp). With no help the bubble opens by itself bubble_s after
// the fall, and they are up and whole: where they fell if that is a place to
// stand with no creature that could reach it, or else on the last safe ground
// they stood on, or else in the Hearthyard. So nobody gets up into the fight
// that felled them. One who fell in a boss's fight gets up at the gate of its
// arena, and after a few seconds with nobody in it up (arena.go, #670). When everyone at a place is down, their bubbles open
// together, with the first of them. Nothing is lost.
//
// A dungeon, the sparring ring and a quest's fight have rules of their own
// (downed.go, spar.go, quest_fight.go), which none of this touches.

// opensAt gives when a downed keeper's bubble opens if no friend helps them.
// With nobody up near them it is when the first bubble there does.
func (r *run) opensAt(p *player, rules *keepplan.Wards) float64 {
	at := p.downAt + rules.Bubble
	for _, o := range r.players {
		if o == p || r.kw.packs != nil && !r.kw.packs.together(p.pos, o.pos) {
			continue // the packs' run is the whole land's: this one is far away
		}
		if !o.down {
			return p.downAt + rules.Bubble
		}
		// Their deadline may already have moved up with a keeper who left.
		at = min(at, o.bubbleUntil)
	}
	return at
}

// openBubbles opens the bubbles of a ward whose time has come, but for a
// keeper whom a friend is helping up now, or the Old Keeper is coming for.
// A wipe replaces the usual deadline with the last fall's retry time.
func (s *Server) openBubbles(kw *keepWard, rules *keepplan.Wards) {
	r := kw.run
	for _, p := range r.players {
		if !p.down {
			continue
		}
		at := r.opensAt(p, rules)
		if p.gate != nil {
			at = p.gateAt // nobody in the boss's fight was up (#670)
		}
		if at < p.bubbleUntil || p.gate != nil && at != p.bubbleUntil {
			p.bubbleUntil = at
			for _, e := range s.fallNews(r, p) {
				s.tellOf(r, e)
			}
		}
	}
	for _, p := range slices.Clone(r.players) {
		if p.down && !p.helped && s.now >= p.bubbleUntil && s.now >= p.bubbleHeld {
			s.openBubble(kw, p, rules)
		}
	}
}

// openBubble gets a keeper up by themselves, whole, on safe ground.
func (s *Server) openBubble(kw *keepWard, p *player, rules *keepplan.Wards) {
	fell, hearth := p.pos, false
	gate, faces, gated := s.fogGate(p)
	switch {
	case s.safeGround(p.pos):
	case gated:
		p.pos, p.yaw = gate, faces // #670
	case p.safeSpot != nil && s.safeGround(*p.safeSpot):
		p.pos = *p.safeSpot
	default:
		x, z, ok := s.land.KeepLanding()
		if !ok {
			x, z = s.home(p.number)
		}
		p.pos, p.yaw, hearth = physics.Spawn(s.world, x, z).Pos, -math.Pi/2, true // facing north, to the hearth
	}
	p.resetVitals()
	s.refill(p) // #670
	p.prev, p.settling, p.safeUntil = p.pos, true, s.now+s.revive().Safe
	if a := p.arena; a != nil && p.pos != fell {
		a.leaves(p) // told before they are up, or its edge would hold their body
		s.tellArena(a, 0)
	}
	s.tellUp(kw.run, proto.Up{Who: p.number, Pos: p.pos, Yaw: p.yaw, Health: p.health, SafeUntil: p.safeUntil})
	if p.pos != fell {
		s.dirty = true // where they stand is saved
		s.watchAt(p, rules)
		if kw.packs == nil && !kw.holds(p.pos) || kw.packs != nil && kw.packs.zoneAt(p) == nil {
			s.outOfWard(p, hearth)
		}
		s.tell(p, p.shown())
	}
	p.out = append(p.out, p.vitals())
}

// tellUp tells of a keeper who is up again. On the open land that is everyone
// there: one who saw the fall may have walked out of the ward's reach since,
// and their game would show the bubble for good.
func (s *Server) tellUp(r *run, up proto.Up) {
	if r.kw != nil {
		s.tellIn(proto.Land, nil, up)
		return
	}
	s.tellOf(r, up)
}

// safeGround says whether a keeper may get up at a place of the land: firm,
// dry ground with room for them, and no creature that could reach them there.
func (s *Server) safeGround(pos [3]float64) bool {
	return !s.fought(pos) && s.firm(pos)
}

// fought says whether creatures of the land go for a keeper at a place: in a
// ward of the Keep with a creature out, or where the creatures of a site that
// is not cleared fight, awake or not.
func (s *Server) fought(pos [3]float64) bool {
	for _, kw := range s.keepWards {
		if kw.run != nil && len(kw.run.foes) > 0 && kw.holds(pos) {
			return true
		}
	}
	return s.packs != nil && slices.ContainsFunc(s.packs.pockets, func(pk *pocket) bool {
		return !pk.cleared && pk.fights(pos)
	})
}

// firm says whether a body stands still at a place: on the ground, out of the
// water and in nothing solid. It asks the game's own body, so stairs and the
// small pieces of a build are ground too.
func (s *Server) firm(pos [3]float64) bool {
	b := physics.Player{Pos: pos}
	// A block placed here since the last visit can stop a downward
	// step just like a floor, even when the body is inside the block.
	b.Free(s.world)
	if b.Pos != pos {
		return false
	}
	b.Step(s.world, physics.Input{})
	x, y, z := int(math.Floor(pos[0])), int(math.Floor(pos[1])), int(math.Floor(pos[2]))
	return b.OnGround && !b.Swimming && !s.world.At(x, y, z).Liquid() &&
		flat(b.Pos, pos) < 0.05 && math.Abs(b.Pos[1]-pos[1]) < 0.05
}

// noteSafeGround keeps the last safe ground of every keeper who is up on the
// land.
func (s *Server) noteSafeGround() {
	for _, p := range s.players {
		if p.here && !p.down && !p.settling && p.in == proto.Land && (p.safeSpot == nil || *p.safeSpot != p.pos) && s.safeGround(p.pos) {
			at := p.pos
			p.safeSpot = &at
		}
	}
}
