package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A step that the whole server hears of (quest.Step.TellAll, #470): every
// keeper who is on is told once for each party. One who comes later is told
// of what was ever done, with no time: they do not see it again, and what
// lasts of it, as the Spire's bell, is so for them too. Nothing of it is
// saved, as it is in the journals.

// toldAll is one thing the whole server was told of.
type toldAll struct {
	key string
	who int
	at  float64
}

// toldFor is how long after one of a party did the step the same is not told
// again for their friends, in seconds: they saw it together.
const toldFor = 120

func (s *Server) tellAll(p *player, v questView) {
	key := v.q.ID + "/" + v.s.ID
	s.questTold = slices.DeleteFunc(s.questTold, func(t toldAll) bool { return s.now > t.at+toldFor })
	for _, t := range s.questTold {
		if o := s.at(t.who); t.key == key && (o == p || o != nil && slices.Contains(partyOf(p), o)) {
			return
		}
	}
	s.questTold = append(s.questTold, toldAll{key, p.number, s.now})
	for _, o := range s.players {
		if o.here {
			o.out = append(o.out, proto.QuestTold{Who: p.number, Quest: v.q.ID, Step: v.s.ID, At: s.now})
		}
	}
}

// toldBefore tells a keeper who joins what of it any keeper has done.
func (s *Server) toldBefore(p *player) {
	for _, q := range s.questBook().Quests {
		for i := range q.Steps {
			if !q.Steps[i].TellAll {
				continue
			}
			for _, o := range s.players {
				if e, ok := o.journal.Quest(q.ID); ok && q.Past(e, i) {
					p.out = append(p.out, proto.QuestTold{Who: o.number, Quest: q.ID, Step: q.Steps[i].ID})
					break
				}
			}
		}
	}
}
