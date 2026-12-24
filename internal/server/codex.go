package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/hints"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What each keeper has found of the Codex (#483), kept in the saved world.
// A game says what it met itself (CodexMet); the mixes (#484) and the
// Echoes (#486) are found here, by foundMix, learnedEcho and triedEcho,
// with the id of their entry. The rules are the same for each: an id that
// is not in the game's Codex changes nothing.

// seesFrom is how near a keeper must be to a friend's skill to have seen
// it, in blocks.
const seesFrom = 32.0

// codexMet keeps an entry a game says its keeper met.
func (s *Server) codexMet(p *player, id string) {
	if e := hints.Book().Entry(id); e == nil || e.Hinted() || e.Unlock.Type == codex.Start {
		return // the server finds a mix and an Echo itself, and every game has the start's
	}
	s.keepFound(p, id, false)
}

// keepFound keeps an entry found and tells the keeper, and says whether it
// is new.
func (s *Server) keepFound(p *player, id string, first bool) bool {
	k, ok := p.known.Find(id)
	if !ok || len(k.Found) > codex.MaxKnown {
		return false
	}
	p.known, s.dirty = k, true
	p.out = append(p.out, proto.CodexNote{What: proto.CodexFound, Entry: id, First: first, At: s.now})
	return true
}

// foundMix keeps that a keeper put a skill through with's (nil, or the
// keeper, for their own) and a mix came of it: both have found it. It is
// for every time, and does something only at the first. It says whether it
// was new to the keeper p.
func (s *Server) foundMix(p, with *player, id string) bool {
	if e := hints.Book().Entry(id); e == nil || e.Mix == nil {
		return false
	}
	who := p.name
	if with != nil && with != p {
		who += ", with " + with.name
	}
	first := s.foundFirst(id, who)
	if with != nil && with != p {
		s.keepFound(with, id, first)
	}
	return s.keepFound(p, id, first)
}

// learnedEcho keeps that a keeper learned an Echo, and says whether it was
// new to them.
func (s *Server) learnedEcho(p *player, id string) bool {
	if e := hints.Book().Entry(id); e == nil || e.Echo == nil {
		return false
	}
	return s.keepFound(p, id, s.foundFirst(id, p.name))
}

// triedEcho keeps a keeper's try at an Echo, of so many leaves in one
// fight, if it is their best yet. It is told as their best, never as a
// miss.
func (s *Server) triedEcho(p *player, id string, leaves int) {
	if e := hints.Book().Entry(id); e == nil || e.Echo == nil {
		return
	}
	k, ok := p.known.Tried(id, leaves)
	if !ok {
		return
	}
	p.known, s.dirty = k, true
	p.out = append(p.out, proto.CodexNote{What: proto.CodexTry, Entry: id, Leaves: min(leaves, codex.EchoLeaves), At: s.now})
}

// foundFirst keeps who in this world found a mix or an Echo first and tells
// everyone, and says whether it was who.
func (s *Server) foundFirst(id, who string) bool {
	f, ok := s.firsts.With(id, who)
	if !ok || len(f) > codex.MaxFirsts {
		return false
	}
	s.firsts, s.dirty = f, true
	s.tellEveryone(proto.Firsts{Firsts: f})
	return true
}

// seesSkill keeps that a skill which goes into a mix was seen, by the
// keeper who does it and by those near: that half of the mix's hint shows
// in its colours from then on.
func (s *Server) seesSkill(p *player, f progress.Type, n int) {
	id, ok := hints.InMix(f, n)
	if !ok {
		return
	}
	for _, o := range s.players {
		if !o.here || o.in != p.in || math.Hypot(o.pos[0]-p.pos[0], o.pos[2]-p.pos[2]) > seesFrom {
			continue
		}
		if k, ok := o.known.Glimpse(id); ok && len(k.Half) <= codex.MaxKnown {
			o.known, s.dirty = k, true
			o.out = append(o.out, proto.CodexNote{What: proto.CodexHalf, Entry: id, At: s.now})
		}
	}
}
