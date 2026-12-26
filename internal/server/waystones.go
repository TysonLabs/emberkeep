package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/record"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Fast travel (#633). A keeper who comes near a waystone lights it for the
// whole world, and it stays lit in the save. From anywhere on the land a
// keeper goes to a lit one at once, for nothing, but not out of a fight. The
// places are Land.Waystones; the one at home is always lit and is never saved.

const (
	waystoneNear = 6.0 // so near to a waystone, in blocks, one lights it
	waystoneHigh = 4.0 // and no further over or under it
	// warpAside is how far from its place one arrives when that is taken.
	warpAside = 5
	// warpFloor is how far up or down the floor there may be.
	warpFloor = 2
	// warpMark is how near to a danger mark one is in danger, in blocks.
	warpMark = 4.0
)

// waystone gives the land's waystone of a zone, "" for the one at home.
func (s *Server) waystone(zone string) (worldgen.Waystone, bool) {
	all := s.land.Waystones()
	i := slices.IndexFunc(all, func(w worldgen.Waystone) bool { return w.Zone == zone })
	if i < 0 {
		return worldgen.Waystone{}, false
	}
	return all[i], true
}

// lit says whether one may travel to a zone's waystone.
func (s *Server) lit(zone string) bool { return zone == "" || slices.Contains(s.waystones, zone) }

// waystoneTick lights the waystones that keepers have come to.
func (s *Server) waystoneTick() {
	for _, w := range s.land.Waystones() {
		if s.lit(w.Zone) || len(s.waystones) >= feats.MaxWaystones {
			continue
		}
		for _, p := range s.players {
			if p.here && p.in == proto.Land && !p.down && flat(p.pos, w.Pos) <= waystoneNear && math.Abs(p.pos[1]-w.Pos[1]) <= waystoneHigh {
				s.waystones, _ = record.With(s.waystones, w.Zone)
				s.dirty = true
				s.tellEveryone(proto.Waystones{Lit: s.waystones, New: w.Zone, Who: p.number})
				break
			}
		}
	}
}

// warp takes a keeper where a Warp asks, or tells them why not.
func (s *Server) warp(p *player, r proto.Warp) {
	var to [3]float64
	var friend *player
	note := proto.WarpNoPlace // from a dungeon, the grounds, a workshop or a scene
	switch {
	case r.Who != 0:
		if friend, note = s.warpFriend(p, r.Who); note < 0 && p.in != proto.Land {
			note = proto.WarpNoPlace
		}
	case p.in == proto.Land:
		to, note = s.warpGoal(r.Waystone)
	}
	if note < 0 && s.inDanger(p) {
		note = proto.WarpDanger
	}
	at, yaw := to, p.yaw
	if note < 0 {
		ok := false
		if friend != nil {
			at, ok = s.besideFriend(p, friend)
			yaw = math.Atan2(friend.pos[2]-at[2], friend.pos[0]-at[0]) // facing them
		} else {
			at, ok = s.warpSpot(p, to, warpFloor, nil)
		}
		if !ok {
			note = proto.WarpNoPlace
		}
	}
	if note >= 0 {
		p.out = append(p.out, proto.WarpNote{Note: note, Waystone: r.Waystone, Who: r.Who})
		return
	}
	s.dropBlows(p)
	s.putAt(p, at, yaw)
	s.dirty = true
}

// warpGoal gives where one arrives by a zone's waystone, or the note that says
// why one may not; the note is -1 when one may.
func (s *Server) warpGoal(zone string) (to [3]float64, note int) {
	if !s.lit(zone) {
		return to, proto.WarpUnlit
	}
	w, ok := s.waystone(zone)
	if !ok {
		return to, proto.WarpNoPlace // a zone this land does not have
	}
	return w.Arrive, -1
}

// inDanger says whether a keeper is in a fight: down, with a blow of their own
// under way, facing quest foes, with a creature after them, or by a danger mark.
func (s *Server) inDanger(p *player) bool {
	if p.down || len(p.blows) > 0 || s.dueling(p) {
		return true
	}
	// Quest foes can all be after another member of the party.
	if r := s.questFightOf(p); r != nil && len(r.foes) > 0 {
		return true
	}
	return slices.ContainsFunc(s.things, func(t *thing) bool {
		b := t.brain
		return t.in == p.in && b != nil && (b.target == p || b.winding() && b.inside(p.pos, warpMark))
	})
}

// warpSpot finds free ground at a place of the land or a little aside of it,
// clear of creatures and of other keepers. More may ask more of it.
func (s *Server) warpSpot(p *player, to [3]float64, floor int, more func([3]float64) bool) (at [3]float64, ok bool) {
	for ring := range warpAside + 1 {
		for dx := -ring; dx <= ring; dx++ {
			for dz := -ring; dz <= ring; dz++ {
				if max(dx, -dx, dz, -dz) != ring {
					continue
				}
				at = s.onFloor(proto.Land, [3]float64{to[0] + float64(dx), to[1], to[2] + float64(dz)}, floor)
				if s.freeAt(p, at) && (more == nil || more(at)) {
					return at, true
				}
			}
		}
	}
	return at, false
}

// freeAt says whether a keeper can stand at a place of the land with nobody
// and nothing in it.
func (s *Server) freeAt(p *player, at [3]float64) bool {
	if !s.standsIn(proto.Land, int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))) || !s.land.FitsOpen(at[0], at[2], physics.HalfWidth) {
		return false
	}
	body := physics.Player{Pos: at}
	if body.Free(s.world); body.Pos != at {
		return false
	}
	// Raised walls and pillars stop keepers but are absent from the blocks.
	for _, o := range s.parts.solids {
		if o.in != proto.Land || s.now < o.from || s.now >= o.until {
			continue
		}
		base := o.area.At[1]
		if at[1] < base+o.height && at[1]+physics.Height > base && o.area.Inside([3]float64{at[0], base, at[2]}, physics.HalfWidth) {
			return false
		}
	}
	return !slices.ContainsFunc(s.players, func(o *player) bool {
		return o != p && o.here && o.in == proto.Land && flat(o.pos, at) < 1.5 && math.Abs(o.pos[1]-at[1]) < 4
	}) && !slices.ContainsFunc(s.things, func(t *thing) bool {
		return t.in == proto.Land && !t.hidden && flat(t.pos, at) < t.girth+2 && math.Abs(t.pos[1]-at[1]) < 4
	})
}
