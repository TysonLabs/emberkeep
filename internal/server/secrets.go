package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/build"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Keep's secrets (#444, docs/keep.md "Secrets"). The server owns them:
// which doors are open is the world's, kept by the rooms' ids (Server.open);
// the keys a keeper carries and the rooms they have found are the keeper's
// (player.finds). Only the server changes a secret's blocks, and it sends
// their chunks to everyone on the land, so every keeper sees a door open
// or a lever pulled, and those near are told who did it.
//
// A pushed wall and a locked door open for good. A lever opens its door
// and closes it again; it does not close while a keeper is in the room or
// in its doorway, so nobody is ever shut in.

const (
	// SecretReach is how near a keeper's middle is to the middle of a
	// lever, a door's front or a key's rest to use it, in blocks.
	SecretReach = 5.0
	// secretTold is how far from a secret the keepers are who are told
	// what happened there.
	secretTold = 48.0
)

// secretsLaid works out where the Keep's secrets are in this land, once.
func (s *Server) secretsLaid() worldgen.KeepSecrets {
	if s.secrets == nil {
		sec := s.land.KeepSecrets()
		s.secrets = &sec
	}
	return *s.secrets
}

// openRooms gives the ids of the open doors, in order.
func (s *Server) openRooms() []string {
	var ids []string
	for id, open := range s.open {
		if open {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// layOpen puts every door and lever's blocks as the world's state says:
// open doors as air and their levers pulled, the others closed and up. It
// runs on load, after the Keep may have been made again (Restamp), which
// lays every door closed: the state is kept by the rooms' ids, so it comes
// back. It sends nothing: nobody is on the land yet. Open ids the Keep no
// longer has are forgotten.
func (s *Server) layOpen() {
	sec := s.secretsLaid()
	for id := range s.open {
		if _, ok := sec.Room(id); !ok {
			delete(s.open, id)
		}
	}
	for _, c := range s.doorCells(sec, nil) {
		s.world.Set(c[0], c[1], c[2], world.BlockID(c[3]))
	}
}

// doorCells gives the cells of the doors and levers to set, with the block
// each is to be, for the rooms in only (nil: every room), as the world's
// state says.
func (s *Server) doorCells(sec worldgen.KeepSecrets, only map[string]bool) [][4]int {
	var out [][4]int
	for _, r := range sec.Rooms {
		if only != nil && !only[r.ID] {
			continue
		}
		open := s.open[r.ID]
		for _, c := range r.Door {
			b := c.Block
			if open {
				b = world.Air
			}
			out = append(out, [4]int{c.X, c.Y, c.Z, int(b)})
		}
	}
	for _, l := range sec.Levers {
		if only != nil && !only[l.Room] {
			continue
		}
		b := world.Lever
		if s.open[l.Room] {
			b = world.LeverPulled
		}
		out = append(out, [4]int{l.At[0], l.At[1], l.At[2], int(b)})
	}
	return out
}

// setRoom opens or closes a room's door for everyone: its blocks and its
// levers' change, and their chunks go to everyone on the land.
func (s *Server) setRoom(id string, open bool) {
	if open {
		if s.open == nil {
			s.open = map[string]bool{}
		}
		s.open[id] = true
	} else {
		delete(s.open, id)
	}
	s.dirty = true
	var changed [][3]int
	glow := false
	for _, c := range s.doorCells(s.secretsLaid(), map[string]bool{id: true}) {
		old := s.world.At(c[0], c[1], c[2])
		if !s.world.Set(c[0], c[1], c[2], world.BlockID(c[3])) {
			continue
		}
		changed = append(changed, [3]int{c[0], c[1], c[2]})
		glow = glow || old.Glows() || world.BlockID(c[3]).Glows()
	}
	for _, c := range build.ChangedIn(s.world, changed, glow) {
		ev := proto.Chunk{At: c, Data: s.world.AppendChunk(nil, c[0], c[1], c[2])}
		for _, o := range s.players {
			if o.here && o.in == proto.Land {
				o.out = sendChunk(o.out, ev)
			}
		}
	}
}

// OpenEverySecret opens every hidden room's door and pulls every lever,
// for a picture of the Keep's secrets open (the game's -secrets open).
func (s *Server) OpenEverySecret() {
	for _, r := range s.secretsLaid().Rooms {
		s.setRoom(r.ID, true)
	}
}

// nearSecret says whether a keeper's middle is within SecretReach of a cell's
// middle.
func nearSecret(p *player, c [3]int) bool {
	dx := p.pos[0] - (float64(c[0]) + 0.5)
	dy := p.pos[1] + 1 - (float64(c[1]) + 0.5)
	dz := p.pos[2] - (float64(c[2]) + 0.5)
	return math.Sqrt(dx*dx+dy*dy+dz*dz) <= SecretReach
}

// tellNear tells every keeper on the land within secretTold of a cell.
func (s *Server) tellNear(c [3]int, e proto.Event) {
	for _, o := range s.players {
		if !o.here || o.in != proto.Land {
			continue
		}
		if math.Hypot(o.pos[0]-float64(c[0]), o.pos[2]-float64(c[2])) <= secretTold {
			o.out = append(o.out, e)
		}
	}
}

// useSecret does what a keeper asks of a secret they stand at. A keeper
// who is not on the land, or not near it, is told nothing: their game
// offers only what is near.
func (s *Server) useSecret(p *player, id string) {
	if p.in != proto.Land || !keepplan.SecretIDOK(id) {
		return
	}
	sec := s.secretsLaid()
	note := func(n int, about string) proto.SecretNote {
		return proto.SecretNote{Note: n, ID: about, Who: p.number, Name: p.name}
	}
	for _, l := range sec.Levers {
		if l.ID != id || !nearSecret(p, l.At) {
			continue
		}
		room, _ := sec.Room(l.Room)
		if s.open[l.Room] {
			if s.pulledTogether(p, l.Room) {
				return
			}
			if s.inRoom(room) {
				p.out = append(p.out, note(proto.SecretInside, l.Room))
				return
			}
			s.setRoom(l.Room, false)
			s.tellNear(l.At, note(proto.SecretClosed, l.Room))
			return
		}
		s.setRoom(l.Room, true)
		s.pulled = leverPull{room: l.Room, who: p.number, at: s.now}
		s.tellNear(l.At, note(proto.SecretOpened, l.Room))
		return
	}
	if room, ok := sec.Room(id); ok && nearSecret(p, room.Front) {
		switch {
		case s.open[id] || room.Opens == keepplan.OpenLever:
			// Open already, or opened by its levers only.
		case room.Opens == keepplan.OpenKey && !p.finds.Has(room.Key):
			p.out = append(p.out, note(proto.SecretNeedKey, room.Key))
		default:
			s.setRoom(id, true)
			s.tellNear(room.Front, note(proto.SecretOpened, id))
		}
		return
	}
	if _, ok := sec.Key(id); ok {
		for _, r := range sec.Rests {
			if r.Key == id && nearSecret(p, r.At) {
				s.giveKey(p, id)
				return
			}
		}
	}
}

// giveKey gives a keeper a key, if they have not got it: from its rest
// now, and from wherever part K10 finds keys (a chest, a creature's
// drop), by the key's id.
func (s *Server) giveKey(p *player, key string) {
	f, ok := p.finds.Take(key)
	if !ok {
		p.out = append(p.out, proto.SecretNote{Note: proto.SecretHave, ID: key, Who: p.number, Name: p.name})
		return
	}
	p.finds, s.dirty = f, true
	p.out = append(p.out, proto.Secrets{Finds: p.finds}, proto.SecretNote{Note: proto.SecretKey, ID: key, Who: p.number, Name: p.name})
}

// inRoom says whether any keeper on the land is in a room or its doorway,
// or overlaps them.
func (s *Server) inRoom(r worldgen.KeepRoom) bool {
	for _, o := range s.players {
		if o.here && o.in == proto.Land && inside(o.pos, r, physics.HalfWidth) {
			return true
		}
	}
	return false
}

// inside says whether a keeper is in a room, its passage or its doorway:
// their middle with reach 0, or any part of them with reach
// physics.HalfWidth.
func inside(pos [3]float64, r worldgen.KeepRoom, reach float64) bool {
	x0, y0, z0, x1, y1, z1 := r.X0, r.Y0, r.Z0, r.X1, r.Y1, r.Z1
	for _, c := range r.Door {
		x0, y0, z0 = min(x0, c.X), min(y0, c.Y), min(z0, c.Z)
		x1, y1, z1 = max(x1, c.X+1), max(y1, c.Y+1), max(z1, c.Z+1)
	}
	// The passage between the door and the room is in the box too.
	return pos[0]+reach > float64(x0) && pos[0]-reach < float64(x1) &&
		pos[2]+reach > float64(z0) && pos[2]-reach < float64(z1) &&
		pos[1]+3 > float64(y0) && pos[1] < float64(y1)
}

// reopenLeverRoom opens the door when a keeper appears inside a lever's
// room. Besides a move arriving after the door closed, this covers coming
// home from another world and reconnecting where the keeper left the land.
func (s *Server) reopenLeverRoom(pos [3]float64, reach float64) {
	for _, r := range s.secretsLaid().Rooms {
		if r.Opens == keepplan.OpenLever && !s.open[r.ID] && inside(pos, r, reach) {
			s.setRoom(r.ID, true)
		}
	}
}

// findRooms gives a keeper who has walked into a hidden room they had
// not found its find: the room's XP, a SecretFound for everyone near, and
// their finds.
func (s *Server) findRooms(p *player) {
	if p.in != proto.Land {
		return
	}
	sec := s.secretsLaid()
	// A keeper is never shut in a lever's room: their move in may come
	// after a friend's lever closed the door behind them, so the door
	// opens again (Codex F1). Their middle must be past the door's face:
	// a keeper only leaning on the closed door outside does not open it.
	s.reopenLeverRoom(p.pos, 0)
	if len(p.finds.Found) == len(sec.Rooms) {
		return
	}
	x, y, z := int(math.Floor(p.pos[0])), int(math.Floor(p.pos[1])), int(math.Floor(p.pos[2]))
	for _, r := range sec.Rooms {
		if x < r.X0 || x >= r.X1 || z < r.Z0 || z >= r.Z1 || y < r.Y0 || y >= r.Y1 {
			continue
		}
		f, ok := p.finds.Find(r.ID)
		if !ok {
			return
		}
		p.finds, s.dirty = f, true
		p.out = append(p.out, proto.Secrets{Finds: p.finds})
		s.tellNear(r.Front, proto.SecretNote{Note: proto.SecretFound, ID: r.ID, Who: p.number, Name: p.name})
		if sec.XP > 0 {
			s.gained(p, p.char.Gain(s.tuning(), sec.XP), xpFrom{proto.XPSecret, p.pos})
		}
		return
	}
}

// keptFinds gives a keeper's finds with only the keys and rooms the Keep
// still has.
func (s *Server) keptFinds(f keepplan.Finds) keepplan.Finds {
	sec := s.secretsLaid()
	return f.Keep(func(id string) bool { _, ok := sec.Key(id); return ok },
		func(id string) bool { _, ok := sec.Room(id); return ok })
}
