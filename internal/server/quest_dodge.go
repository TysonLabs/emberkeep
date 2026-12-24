package server

import "github.com/TysonLabs/emberkeep/internal/quest"

// dodging says whether a fight is about getting out of danger shapes, and not
// about calming what makes them (quest.Defeat.Dodges).
func (f *questFight) dodging() bool { return f.step.Defeat != nil && f.step.Defeat.Dodges > 0 }

// questDodged is a keeper who was in a creature's danger shape and got out of
// it in time: it counts for their step, and for a friend's on the same one.
func (s *Server) questDodged(p *player, t *thing) {
	if t.run == nil || t.run.quest == nil || !t.run.quest.dodging() {
		return
	}
	f := t.run.quest
	s.credit(p, questView{q: f.q, i: f.i, s: f.step, of: p}, quest.Did{What: quest.DidDodge})
}
