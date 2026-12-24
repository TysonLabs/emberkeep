package server

import (
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// foundMix keeps in the Codex that a keeper put a skill through with's
// (their own, when with is the keeper) and a mix came of it: both have
// found it, and each is told once. The first in this world to find it is
// kept too. It says whether it was new to the keeper p.
//
// The Codex's own part (#483) has a function of this name for the same
// thing: with it, this file goes.
func (s *Server) foundMix(p, with *player, id string) bool {
	who := p.name
	if with != p {
		who += ", with " + with.name
	}
	firsts, first := s.firsts.With(id, who)
	if first = first && len(firsts) <= codex.MaxFirsts; first {
		s.firsts, s.dirty = firsts, true
		for _, o := range s.players {
			if o.here {
				o.out = append(o.out, proto.Firsts{Firsts: firsts})
			}
		}
	}
	keep := func(o *player) bool {
		k, found := o.known.Find(id)
		if !found || len(k.Found) > codex.MaxKnown {
			return false
		}
		o.known, s.dirty = k, true
		o.out = append(o.out, proto.CodexNote{What: proto.CodexFound, Entry: id, First: first, At: s.now})
		return true
	}
	if with != p {
		keep(with)
	}
	return keep(p)
}
