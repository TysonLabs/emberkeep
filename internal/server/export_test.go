package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
)

// LevelWeapons gives a keeper every weapon at a level, for a test outside
// the package. No game may be playing on the server yet.
func (s *Server) LevelWeapons(who, level int) {
	w := &s.players[who-1].char.Weapons
	for f := range w {
		w[f].Level = level
	}
}

// UnpaidPackXP gives a server with a keeper who has beaten part of a pack, and
// the XP they have coming and not yet paid, for a test outside the package.
func UnpaidPackXP(t *testing.T) (*Server, int) {
	t.Helper()
	s := bogServer(t, 1, encounter.Pocket)
	ann := join(t, s, "Ann")
	pk := s.packs.pockets[0]
	fallenAt(t, s, pk, ann)
	fallenEarns(t, s, ann, pk)
	return s, int(s.at(ann.who).packXP[pk] + 1e-9)
}

// KeeperXP gives the keeper XP of the first player of a server.
func KeeperXP(s *Server) int { return s.players[0].char.XP }
