//go:build fixturegen

package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/gear"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/madelook"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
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
	if s.land.HasKeep() && (len(p.finds.Keys) != 1 || len(p.finds.Found) != 1) {
		t.Fatalf("the Keep has no smiths_key or herb_nook: %+v", p.finds)
	}
	if s.land.HasKeep() {
		s.open = map[string]bool{"herb_nook": true}
	}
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
		{Slot: loot.MainHand, Rarity: loot.Epic, Line: gear.Magic, Gild: 2, Numbers: loot.Numbers{Attack: 31}},
		{Slot: loot.Helm, Rarity: loot.Uncommon, Line: gear.Support, Numbers: loot.Numbers{Defense: 6, Health: 4}},
		{Slot: loot.Amulet, Rarity: loot.Common, Line: gear.Melee, Numbers: loot.Numbers{Health: 5}},
	} {
		g.ID = p.kit.Next
		p.kit.Next++
		p.kit.Pieces = append(p.kit.Pieces, g)
		if g.Slot != loot.MainHand {
			p.kit.Worn[g.Slot] = g.ID
		}
	}
	form19(t, s, m)
	form20(s)
	form21(s)
}

// form19 is what form 19 added (#461).
func form19(t *testing.T, s *Server, m *fixtureManifest) {
	p, q := s.players[0], s.players[1]
	p.char.Weapons[progress.SwordShield].Twists = progress.Twists{Picks: [progress.Perks]uint8{2, 0, 1}, Mastery: 1}
	boots := gear.Piece{ID: p.kit.Next, Slot: loot.Legs, Line: gear.Support, Keepsake: "gardeners_boots", Numbers: loot.Numbers{Defense: 3}}
	p.kit.Next++
	p.kit.Pieces = append(p.kit.Pieces, boots)
	p.kit.Worn[loot.Legs] = boots.ID
	j := quest.Journal{Following: "late_book"}.With(quest.Entry{ID: "late_book", Step: "bring", Count: 1, Marks: []string{"book_1"}, Choices: []string{"which"}})
	j = j.With(quest.Entry{ID: "first_lesson", Done: true})
	j, _ = j.Remember("the_fine")
	j, _ = j.Open("reading_lamp")
	j, _ = j.Meet("pip")
	p.journal = j
	p.known, _ = codex.Known{}.Find("golden_arrow")
	p.known, _ = p.known.Glimpse("puddle_jump")
	p.known, _ = p.known.Tried("sprout_hop", 2)
	s.firsts, _ = s.firsts.With("golden_arrow", p.name)
	m.Firsts = s.firsts
	look := madelook.Look{ID: 1, Name: "Sir Splash", Maker: p.name, Type: progress.Bow, Sound: 4, Wobbly: true}
	for _, b := range madelook.Boxes(look.Type) {
		part := make(madelook.Part, b.Cubes())
		for i := range part {
			part[i] = byte(i / 50 % 5)
		}
		look.Parts = append(look.Parts, part)
	}
	if err := look.Check(); err != nil {
		t.Fatal(err)
	}
	p.looks = madelook.Shelf{Next: 2, Looks: []madelook.Look{look}, Marks: []string{"bloomwarden"}}
	p.looks.Worn[progress.Bow] = 1

	// Bob is new: no lesson done, so nothing in hand, and one type unlocked.
	q.char.Weapons = [progress.Types]progress.Weapon{}
	for f := range q.char.Weapons {
		q.char.Weapons[f].Level = 1
	}
	q.char.Unlock(progress.FireStaff)
	q.char.Hand = progress.NoWeapon
}

// form20 is what form 20 added (#469, #470): the later weapon types, and a step
// done out of turn.
func form20(s *Server) {
	p := s.players[0]
	last := progress.Type(progress.Types - 1)
	p.char.Unlock(progress.HerbSatchel)
	p.char.Weapons[progress.HerbSatchel].Level = 4
	p.char.Weapons[progress.HerbSatchel].Twists.Picks[0] = 2
	p.char.Weapons[last].Level, p.char.Weapons[last].XP = 3, 12
	e, _ := p.journal.Quest("late_book")
	e.Did = []string{"stamp"}
	p.journal = p.journal.With(e)
}

// form21 is what form 21 added (#472): where what was built for a quest is.
func form21(s *Server) {
	p := s.players[0]
	p.journal = p.journal.With(quest.Entry{ID: "first_lesson", Done: true, At: [3]int{1700, 260, 41}})
}

func fixturePlayerExtras(p *player, fp *fixturePlayer) {
	fp.Keys, fp.Found = p.finds.Keys, p.finds.Found
	fp.Chests, fp.Bounties = ledgerIDs(p.ledger)
	fp.carried(p)
	fp.kept(p)
}
