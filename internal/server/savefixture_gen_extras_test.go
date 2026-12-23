//go:build fixturegen

package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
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

	// Form 18 (#459): a brick with a corner cut off and a corner of planks,
	// a lamp in the gap, and a barrel on the block beside it. m.Cells[1] is
	// the brick on top of a brick, and m.Cells[2] is beside the lower one.
	x, y, z := m.Cells[1][0], m.Cells[1][1], m.Cells[1][2]
	w := s.world
	w.TakePiece(x, y, z, 7, 7, 7)
	w.PaintCube(x, y, z, 0, 7, 0, world.Planks)
	m.Fine = [][7]int{{x, y, z, 7, 7, 7, 0}, {x, y, z, 0, 7, 0, int(world.Planks)}, {x, y, z, 1, 7, 0, int(world.Brick)}}
	m.Fittings = []fixtureFitting{
		{[3]int{x, y, z}, world.Fitting{ID: world.LitFitting, At: [3]uint8{15, 15, 15}, Turn: 3, Mirror: true}},
		{[3]int{x + 1, y, z}, world.Fitting{ID: 7, At: [3]uint8{8, 0, 8}, Turn: 1}},
	}
	for _, f := range m.Fittings {
		if !w.AddFitting(f.In[0], f.In[1], f.In[2], f.Fitting) {
			t.Fatalf("%+v was not added", f)
		}
	}

	// Weapon levels, perks, a mastery, a loadout and gear, for the split of
	// weapon types from families and the Twists of form 19.
	p.char.Hand = progress.Bow
	p.char.Weapons[progress.SwordShield] = progress.Weapon{Level: 10, Perks: [progress.Perks]uint8{1, 2, 2, 1}, Mastery: 1}
	p.char.Weapons[progress.Bow] = progress.Weapon{Level: 6, XP: 41, Perks: [progress.Perks]uint8{2, 1}}
	p.char.Loadout[progress.Bow] = [progress.BarSlots]uint8{4, 1, 0, 6}
	p.kit = p.kit.HoldType(s.gearTuning(), progress.Bow)
	for _, g := range []gear.Piece{
		{Slot: gear.Weapon, Quality: gear.EmberForged, Line: gear.Magic, Damage: 31, Gild: 2},
		{Slot: gear.Head, Quality: gear.Uncommon, Line: gear.Support, Armour: 6, Health: 4},
		{Slot: gear.Charm, Quality: gear.Common, Line: gear.Melee, Essence: 5},
	} {
		g.ID = p.kit.Next
		p.kit.Next++
		p.kit.Pieces = append(p.kit.Pieces, g)
		if g.Slot != gear.Weapon {
			p.kit.Worn[g.Slot] = g.ID
		}
	}
}

func fixturePlayerExtras(p *player, fp *fixturePlayer) {
	fp.Keys, fp.Found = p.finds.Keys, p.finds.Found
	fp.Chests, fp.Bounties = ledgerIDs(p.ledger)
	fp.carried(p)
}
