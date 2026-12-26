package server

import (
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Downed and revive in a dungeon run (#326), in place of Sparring's
// getting up by itself. A keeper whose health is gone kneels where they
// are, cannot act and cannot be hurt (Downed with UpAt 0). A friend who
// is up and stands within the file's revive reach helps them up: after
// its seconds of standing by, in all, they get up where they knelt with
// the revive health and a short safe time (Revive tells how far along it
// is; a friend who steps away pauses it). A keeper alone in the run has
// the run's second winds: going down uses one, and they get up by
// themself after its wind seconds (NoteWind). Every keeper down with no
// second wind coming: the party fell (DungeonFell). The room's foes go,
// and "Try again" brings the keepers back at the way into that room,
// whole, with the room's foes (and in the end dungeon a new boss) out
// again. Nothing earned is lost.

// revive gives the tier's revive numbers.
func (s *Server) revive() *dungeon.Revive { return &s.tier().Party.Revive }

// reviveTime gives how long a friend stands by to help a keeper up in a run:
// on the open land its own time (#609), anywhere else the tier's.
func (s *Server) reviveTime(r *run) float64 {
	if r.kw != nil {
		return s.wardRules().Revive
	}
	return s.revive().Seconds
}

// delveDown downs a keeper in a dungeon run: a second wind gets a keeper
// alone up, if they have one left; anyone else waits for a friend.
func (s *Server) delveDown(r *run, p *player, at float64) {
	dv := r.delve
	p.down, p.downAt, p.upAt = true, at, 0
	p.revive, p.helped, p.wind = 0, false, false
	s.dropBlows(p)
	if dv.winds > 0 && len(r.players) == 1 {
		dv.winds--
		p.upAt, p.wind = at+s.revive().WindSeconds, true
		tellParty(r, r.dungeonState())
	}
	s.tellOf(r, proto.Downed{Who: p.number, At: at, UpAt: p.upAt})
	s.fellCheck(r, at)
}

// fellCheck ends a fight whose keepers are all down with no second wind
// coming: the party fell. Outside a fight there are no foes to fear, so
// they all get up.
func (s *Server) fellCheck(r *run, at float64) {
	for _, o := range r.players {
		if !o.down || o.upAt > 0 {
			return
		}
	}
	if s.spared(r) {
		return // the Old Keeper stands them up (#485)
	}
	if r.phase != proto.DungeonFight {
		for _, o := range r.players {
			o.upAt = s.now
			s.getUp(o)
		}
		return
	}
	s.fell(r, at)
}

// fell ends the fight in the room the party fell in: its foes go, and
// with them the end boss and its seedlings, and "Try again?" shows.
func (s *Server) fell(r *run, at float64) {
	s.clearSeedlings(r)
	s.clearFoes(r)
	r.delve.boss = nil
	s.enterPhase(r, proto.DungeonFell, r.delve.room, at, at+dungeonShown)
}

// tryAgain starts the room the party fell in again: each keeper is up and
// whole at the way into it, the second winds are back, and its foes come
// out again; in the end dungeon's arena, a whole new boss.
func (s *Server) tryAgain(r *run) {
	dv := r.delve
	place := dv.lay.Rooms[dv.room]
	dv.winds = dv.windsMost
	for _, p := range r.players {
		s.dropBlows(p)
		p.resetVitals()
		s.refill(p) // #670
		p.pos, p.yaw = place.Entry, dv.lay.StartYaw
		p.prev, p.settling, p.safeUntil = p.pos, true, s.now+s.revive().Safe
		s.tellIn(r.in, nil, proto.Up{Who: p.number, Pos: p.pos, Yaw: p.yaw, Health: p.health, SafeUntil: p.safeUntil})
	}
	r.calm = s.now + calmTime
	if place.Grows == nil {
		tellParty(r, proto.DungeonNote{Note: proto.NoteBack, At: s.now})
	}
	s.spawnRoom(r, dv.room, s.now)
}

// revives moves on the helping up of each downed keeper in a run who
// waits for a friend: the time a friend stood by since the last tick
// counts, and the keepers are told when a friend comes or goes.
func (s *Server) revives(r *run) {
	dt := s.now - r.ticked
	r.ticked = s.now
	reach, takes := s.revive().Reach, s.reviveTime(r)
	for _, p := range r.players {
		if !p.down || p.upAt > 0 || p.gate != nil {
			continue
		}
		if p.helped {
			p.revive += dt / takes
		}
		if p.revive >= 1-1e-9 {
			s.lanternHelped(p) // #485
			p.upAt = s.now
			s.getUp(p)
			continue
		}
		near := false
		for _, o := range r.players {
			if o != p && !o.down && (!p.arena.shut() || p.arena.has(o)) && flat(o.pos, p.pos) <= reach {
				near = true
				break
			}
		}
		if near != p.helped {
			p.helped = near
			rate := 0.0
			if near {
				rate = 1 / takes
			}
			s.tellOf(r, proto.Revive{Who: p.number, Share: p.revive, Rate: rate, At: s.now})
		}
	}
}

// delveUp stands a downed keeper up where they knelt, with the revive
// health and safe time: helped up by a friend, or by a second wind.
func (s *Server) delveUp(r *run, p *player) {
	rv := s.revive()
	p.prev = p.pos
	p.down, p.health = false, min(rv.Health, p.most())
	p.safeUntil = p.upAt + rv.Safe
	p.settling = true
	p.revive, p.helped = 0, false
	if p.wind || r.quest != nil || r.delve != nil && r.phase != proto.DungeonFight {
		s.refill(p) // #670: not for a friend's help in the middle of a fight
	}
	s.tellUp(r, proto.Up{Who: p.number, Pos: p.pos, Yaw: p.yaw, Health: p.health, SafeUntil: p.safeUntil})
	if p.wind {
		p.wind = false
		p.out = append(p.out, proto.DungeonNote{Note: proto.NoteWind, At: p.upAt})
	}
}

// bossAim picks the keeper the end boss aims its next attack at: of those
// who are up, the one it aimed at longest ago, the nearest first, so its
// attacks go round a party (#326). While a Shield Bang taunts it, it aims
// at the keeper who banged (#371 S3).
func (s *Server) bossAim(t *thing) *player {
	bf, r := t.brain.boss, t.run
	if bf.aimed == nil {
		bf.aimed = map[*player]float64{}
	}
	if p := s.taunted(t); p != nil {
		bf.aimed[p] = s.now + 1e-9 // Shield Bang taunts the boss too (#371 S3)
		return p
	}
	var best *player
	for _, p := range r.players {
		if !s.sees(r, p) || walled(p, t) {
			continue // down, hidden in smoke (#480), or outside his shut room (#670)
		}
		if best == nil {
			best = p
			continue
		}
		a, b := bf.aimed[p], bf.aimed[best]
		if a < b || a == b && flat(p.pos, t.pos) < flat(best.pos, t.pos) {
			best = p
		}
	}
	if best != nil {
		bf.aimed[best] = s.now + 1e-9 // never 0: aimed at
	}
	return best
}
