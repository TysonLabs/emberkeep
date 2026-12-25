package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// outfit gives what others see of a player's gear besides their weapon.
// The made look over it (Outfit.Look) is #487's to add, with its MadeLook.
func (p *player) outfit(t *progress.Tuning) proto.Outfit {
	o := proto.Outfit{Who: p.number, Gear: p.kit.Shown(p.char.Hand), Lantern: p.wears(loot.LanternLight)}
	if h := p.char.Hand; h >= 0 && h < progress.Types {
		o.Twists = p.char.TwistsOn(t, h)
	}
	for _, id := range p.kit.Worn {
		if g, ok := p.kit.Piece(id); ok && g.Keepsake != "" {
			o.Keepsakes = append(o.Keepsakes, g.Keepsake)
		}
	}
	// What a quest gave them to wear for good is over it, whatever they have
	// on (#473): their friends see it too.
	if slices.Contains(p.journal.Opens, quest.BlanketCape) && len(o.Keepsakes) < proto.MaxKeepsakes {
		o.Keepsakes = append(o.Keepsakes, quest.BlanketCape)
	}
	return o
}

func sameOutfit(a, b proto.Outfit) bool {
	return a.Twists == b.Twists && a.Look == b.Look && a.Gear == b.Gear && a.Lantern == b.Lantern && slices.Equal(a.Keepsakes, b.Keepsakes)
}

// tellOutfit tells dst what src wears, unless it is nothing to see.
func (s *Server) tellOutfit(dst, src *player) {
	if o := src.outfit(s.tuning()); !sameOutfit(o, proto.Outfit{}) {
		dst.out = append(dst.out, o)
	}
}

// tellOutfits tells the others of each player whose outfit has changed
// since they were told.
func (s *Server) tellOutfits() {
	for _, p := range s.players {
		if !p.here {
			continue
		}
		if o := p.outfit(s.tuning()); !sameOutfit(o, p.outfitTold) {
			p.outfitTold = o
			s.tell(p, o)
		}
	}
}

// toldRecords queues for a keeper who joins their journal, what they know
// of the Codex, the world's firsts and their made looks (#461, #483, #487).
// They are kept and told; the rules that change them are their builders'.
func (s *Server) toldRecords(p *player) {
	p.out = append(p.out, proto.Journal{Journal: p.journal}, proto.Codex{Known: p.known}, proto.Firsts{Firsts: s.firsts}, proto.Looks{Shelf: p.looks})
}
