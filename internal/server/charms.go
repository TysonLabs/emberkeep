package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What keepsakes do (#466), from data/gear/keepsakes.json. Others hear what
// a keeper wears in their Outfit (outfit.go), and a game draws the looks and
// lights of it by itself. The server decides two things: when a charm is
// used (CharmUsed), and whom the help of one mends.

// useCharm keeps a UseCharm of a keepsake the keeper wears, and tells those
// who can see it, the keeper too, or only the party. One that is used at a
// place must be within its reach; any other is used where the keeper is.
func (s *Server) useCharm(p *player, r proto.UseCharm) {
	k, ok := gear.KeepsakeOf(r.Keepsake)
	if !ok || k.Use == nil || p.down || s.now < p.charmAgain {
		return
	}
	if g, ok := p.kit.WornIn(k.Slot); !ok || g.Keepsake != k.ID {
		return
	}
	at := p.pos
	if k.Use.Reach > 0 {
		at = r.At
		if !finite(at[0], at[1], at[2]) || math.Hypot(math.Hypot(at[0]-p.pos[0], at[2]-p.pos[2]), at[1]-p.pos[1]) > k.Use.Reach {
			return
		}
	}
	until := s.now + k.Use.Seconds
	p.charmAgain = until + k.Use.Wait
	p.charm = proto.CharmUsed{Who: p.number, Keepsake: k.ID, At: at, From: s.now, Until: until}
	p.charmIn = p.in
	s.sayCharm(p, k)
}

// sayCharm tells the charm a keeper uses, or that it is over, to those who
// may know of it.
func (s *Server) sayCharm(p *player, k *gear.Keepsake) {
	if k.Use == nil || !k.Use.Party {
		s.tellIn(p.in, nil, p.charm)
		return
	}
	for _, o := range partyOf(p) {
		if o.here && o.in == p.in {
			o.out = append(o.out, p.charm)
		}
	}
}

// stopCharm ends what a keeper's charm does before its time: they took it
// off, went down or went to another world. Those who knew of it hear that
// it is over; in another world nobody does.
func (s *Server) stopCharm(p *player) {
	p.charm.Until, p.charmAgain = s.now, s.now
	if k, ok := gear.KeepsakeOf(p.charm.Keepsake); ok && p.charmIn == p.in {
		s.sayCharm(p, k)
	}
}

// tellCharm tells dst, who came where src is, the charm src uses now.
func (s *Server) tellCharm(dst, src *player) {
	if s.now >= src.charm.Until || src.charmIn != src.in {
		return
	}
	if k, ok := gear.KeepsakeOf(src.charm.Keepsake); ok && (k.Use == nil || !k.Use.Party || slices.Contains(partyOf(src), dst)) {
		dst.out = append(dst.out, src.charm)
	}
}

// tickCharms ends the charms that are no longer worn, and lets the help of
// every keepsake worn mend those near its keeper who are hurt and not in a
// fight: a little, every so often. It never mends the keeper who wears it.
func (s *Server) tickCharms() {
	for _, p := range s.players {
		if !p.here {
			continue
		}
		if s.now < p.charm.Until {
			if _, on := p.wearing(p.charm.Keepsake); !on || p.down || p.charmIn != p.in {
				s.stopCharm(p)
			}
		}
		for slot := range loot.Slots {
			g, _ := p.kit.WornIn(slot)
			k, ok := gear.KeepsakeOf(g.Keepsake)
			if !ok {
				continue
			}
			help, ok := k.Effect(gear.EffectHelp, "")
			if !ok || p.down || s.now < p.helpAt {
				continue
			}
			p.helpAt = s.now + help.Every
			for _, o := range s.players {
				if o != p && o.here && o.in == p.in && !o.down && !s.embattled(o) && math.Hypot(o.pos[0]-p.pos[0], o.pos[2]-p.pos[2]) <= help.Blocks && math.Abs(o.pos[1]-p.pos[1]) <= help.Blocks {
					s.mend(o, p, help.Heal)
				}
			}
		}
	}
}

// wearing gives the keepsake of an id a keeper wears, and whether they do.
func (p *player) wearing(id string) (gear.Piece, bool) {
	g, ok := p.kit.Keepsake(id)
	return g, ok && p.kit.IsWorn(g.ID)
}

// embattled says whether a keeper is in a fight now: the foes of their
// Sparring wave or dungeon room are out, they duel, or a creature of the Keep's ward
// they stand in is after them.
func (s *Server) embattled(p *player) bool {
	if s.dueling(p) {
		return true
	}
	r := s.runOf(p)
	switch {
	case r == nil:
		return false
	case r.kw == nil:
		return len(r.foes) > 0
	}
	for _, t := range r.foes {
		if t.brain != nil && t.brain.target == p {
			return true
		}
	}
	return false
}
