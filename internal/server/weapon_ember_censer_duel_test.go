package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// In a duel the censer helps its own side only: not a rival who stands nearer,
// and a rival is what the orb goes to when no mate is hurt (#606, #667).
func TestTheCensersMovesHelpOnlyTheirSideOfADuel(t *testing.T) {
	t.Parallel()
	sign := combat.Of(progress.EmberCenser).Signature
	for name, skill := range map[string]int{"HearthMend": 0, "Pulse": sign} {
		s, all := duelists(t, 4)
		a, b := all[0], all[1]
		arm(a, progress.EmberCenser, combat.SignatureNumber, progress.Twists{})
		begin(t, s, 2, false, true, a, b)
		mate, other := s.duel.teams[0][1], s.duel.teams[1][1]
		goTo(s, a, 0, 0)
		goTo(s, b, 1.5, 0)
		goTo(s, other, 0, 2)
		goTo(s, mate, -3.5, 0)
		for _, p := range all {
			p.health = 40
		}
		s.Handle(a.number, proto.Strike{Skill: skill})
		pass(s, 0.7)
		if mate.health <= 40 || b.health > 40 || other.health > 40 {
			t.Errorf("%s: mate %d, rivals %d and %d of 40", name, mate.health, b.health, other.health)
		}
	}
}
