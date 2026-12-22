//go:build fixturegen

package server

import (
	"testing"

	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
)

// fixtureExtras adds to a saved world for TestWriteSaveFixture what the
// forms since 16 hold. An older form's world was written with these left
// out (an empty fixtureExtras), at the commit that brought in its form.
func fixtureExtras(t *testing.T, s *Server, m *fixtureManifest) {
	// Form 16 (#444): the Keep's open doors and each keeper's finds.
	p := s.players[0]
	f, _ := keepplan.Finds{}.Take("smiths_key")
	f, _ = f.Find("herb_nook")
	p.finds = s.keptFinds(f)
	if len(p.finds.Keys) != 1 || len(p.finds.Found) != 1 {
		t.Fatalf("the Keep has no smiths_key or herb_nook: %+v", p.finds)
	}
	s.open = map[string]bool{"herb_nook": true}
	m.Open = s.openRooms()

	// Form 17 (#451): each keeper's ledger: a chest opened, a bounty taken.
	l := keepplan.Ledger{Day: 20000}.Open(s.keepLoot().Chests[0].ID, 20000)
	l, _ = l.Take(s.keepBounties().List[0].ID)
	p.ledger = s.keptLedger(l)
	if len(p.ledger.Chests) != 1 || len(p.ledger.Bounties) != 1 {
		t.Fatalf("the ledger was not kept: %+v", p.ledger)
	}
}

func fixturePlayerExtras(p *player, fp *fixturePlayer) {
	fp.Keys, fp.Found = p.finds.Keys, p.finds.Found
	fp.Chests, fp.Bounties = ledgerIDs(p.ledger)
}
