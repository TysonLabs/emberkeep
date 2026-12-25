package server

import (
	"bytes"
	"encoding/json"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// keptStrength is what a saved keeper had before #604, as a build from before
// gear record form 4 reckoned it: that of 3d057d9a for forms 18 to 22, and that
// of 62ad0fda (2.8.0) for form 23, which gives the same for the others.
type keptStrength struct {
	Pieces int                   `json:"pieces"`
	Swords int                   `json:"swords"` // Swords & Shields among them
	Might  map[string][3]float64 `json:"might"`  // by weapon type in hand: harm, health, armour
}

// savedStrength reads testdata/saves/strength.json: by world, and by keeper.
func savedStrength(t *testing.T) map[string]map[string]keptStrength {
	t.Helper()
	all, err := readStrength()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

var readStrength = sync.OnceValues(func() (all map[string]map[string]keptStrength, err error) {
	b, err := os.ReadFile(filepath.Join("testdata", "saves", "strength.json"))
	if err == nil {
		err = json.Unmarshal(b, &all)
	}
	return all, err
})

// No keeper of a saved world from before #604 is weaker with any weapon in
// hand, or has fewer pieces.
func TestSavedKeepersAreNoWeaker(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("testdata", "saves", "form-*.emberkeep"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		world := strings.TrimSuffix(filepath.Base(f), ".emberkeep")
		if savedStrength(t)[world] == nil && world < "form-24" {
			t.Errorf("strength.json has no %s", world)
		}
	}
	for world, keepers := range savedStrength(t) {
		t.Run(world, func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(filepath.Join("testdata", "saves", world+".emberkeep"))
			if err != nil {
				t.Fatal(err)
			}
			s, err := Load(bytes.NewReader(data), 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(s.players) != len(keepers) {
				t.Fatalf("%d keepers, not %d", len(s.players), len(keepers))
			}
			for name, was := range keepers {
				p := s.named(name)
				if len(p.kit.Pieces) != was.Pieces+was.Swords {
					t.Errorf("%s has %d pieces, had %d and %d Swords & Shields", name, len(p.kit.Pieces), was.Pieces, was.Swords)
				}
				for hand, w := range was.Might {
					f, _ := progress.TypeByID(hand)
					m := s.gearTuning().Might(p.kit, p.char, f, s.tuning())
					if m.Harm < w[0]-1e-9 || float64(m.Health) < w[1] || m.Armour < w[2]-1e-9 {
						t.Errorf("%s with a %s has %+v, had %v", name, hand, m, w)
					}
				}
			}
		})
	}
}

// piece gives a piece of a tier, as the catalogue has it.
func tierPiece(t *testing.T, s loot.Slot, tier loot.Tier, r loot.Rarity, w progress.Type) gear.Piece {
	t.Helper()
	it, ok := loot.Built().Piece(s, tier, r, w)
	if !ok {
		t.Fatal("no such piece")
	}
	return gear.PieceOf(it)
}

// A keeper crafts a tier's piece for its material, wears it, breaks another
// down for some of it back, and finds all of it in the world loaded again.
func TestATiersPieceIsCraftedWornAndSaved(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	p := s.at(ann.who)
	cape := proto.Craft{Slot: loot.Cape, Tier: loot.BogHide, Rarity: loot.Uncommon}
	s.Handle(ann.who, cape)
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotEnough {
		t.Fatalf("with no Bog-Hide: %+v", g)
	}
	kit := p.kit
	kit.Materials = map[string]int{"bog_hide_moss_iron": 100}
	p.kit = kit
	for _, r := range []proto.Craft{
		{Slot: loot.Cape, Tier: loot.BogHide, Rarity: loot.Epic},
		{Slot: loot.Cape, Tier: loot.Tiers, Rarity: loot.Uncommon},
		{Slot: loot.Slots, Tier: loot.BogHide, Rarity: loot.Uncommon},
		{Slot: -1, Tier: loot.BogHide, Rarity: loot.Uncommon},
		{Slot: loot.Cape, Rarity: loot.Common},
		{Slot: loot.Helm, Rarity: loot.Uncommon},
		{Slot: loot.MainHand, Tier: loot.BogHide, Rarity: loot.Uncommon, Weapon: progress.Types},
	} {
		s.Handle(ann.who, r)
		if g := lastGear(t, s, ann.who); g.Refused != proto.NotThat || !g.Kit.Equal(kit) {
			t.Errorf("%+v: %+v", r, g.Refused)
		}
	}
	made := func() gear.Piece {
		t.Helper()
		s.Handle(ann.who, cape)
		g := lastGear(t, s, ann.who)
		got, ok := g.Kit.Piece(g.Piece)
		if g.Refused != proto.Kept || !ok || got.Slot != loot.Cape || got.Tier != loot.BogHide || got.Rarity != loot.Uncommon {
			t.Fatalf("crafting: %+v", g)
		}
		return got
	}
	worn, other := made(), made()
	left := p.kit.Materials["bog_hide_moss_iron"]
	s.Handle(ann.who, proto.Equip{Piece: worn.ID})
	if want := playerMost + worn.Health; !p.kit.IsWorn(worn.ID) || p.vitals().Most != want {
		t.Errorf("a cape of %+v gives %+v, want %d", worn, p.vitals(), want)
	}
	s.Handle(ann.who, proto.BreakDown{Piece: other.ID})
	if got := p.kit.Materials["bog_hide_moss_iron"]; got <= left || got >= 100 {
		t.Errorf("salvage left %d Bog-Hide, had %d", got, left)
	}
	if l := saveAndLoad(t, s); !l.players[0].kit.Equal(p.kit) {
		t.Errorf("loaded %+v, saved %+v", l.players[0].kit, p.kit)
	}
}

// #604's working assumption (player.mayWear): a keeper may wear a weapon they
// own of a type no quest has unlocked. A piece for the off-hand takes a weapon
// for both hands off, and the hands are bare; the others are told.
func TestWearingWhatOneOwns(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	bob := join(t, s, "Bob")
	s.giveWeapon(p, progress.SwordShield)
	staff := give(s, ann.who, tierPiece(t, loot.MainHand, loot.BogHide, loot.Epic, progress.FireStaff))
	shield := give(s, ann.who, tierPiece(t, loot.OffHand, loot.BogHide, loot.Epic, 0))
	s.Handle(ann.who, proto.Equip{Piece: shield})
	if p.char.Hand != progress.SwordShield || !p.kit.IsWorn(shield) {
		t.Fatal("no shield beside the sword")
	}
	s.Events(bob.who)
	s.Handle(ann.who, proto.Equip{Piece: staff})
	if p.char.Hand != progress.FireStaff || p.kit.IsWorn(shield) || p.char.Has(progress.FireStaff) {
		t.Fatalf("a staff no quest unlocked: %v in hand, worn %v", p.char.Hand, p.kit.Worn)
	}
	if w := events[proto.Wielded](s, bob.who); len(w) != 1 || w[0].Family != progress.FireStaff {
		t.Errorf("Bob was told %+v", w)
	}
	s.Handle(ann.who, proto.SetWeapon{Family: progress.SwordShield})
	s.Handle(ann.who, proto.SetWeapon{Family: progress.FireStaff})
	if p.char.Hand != progress.FireStaff || !p.kit.IsWorn(staff) {
		t.Error("the staff was not taken up again")
	}
	if q := saveAndLoad(t, s); q.named("Ann").char.Hand != progress.FireStaff {
		t.Error("the staff is not in hand after loading")
	}
	pieces := len(p.kit.Pieces)
	s.Handle(ann.who, proto.Equip{Piece: shield})
	if p.char.Hand != progress.NoWeapon || p.kit.Worn[loot.MainHand] != 0 || len(p.kit.Pieces) != pieces {
		t.Errorf("a shield with a staff on: %v in hand, worn %v", p.char.Hand, p.kit.Worn)
	}
	if w := events[proto.Wielded](s, bob.who); len(w) == 0 || w[len(w)-1].Family != progress.NoWeapon {
		t.Errorf("Bob was told %+v", w)
	}
	// While a quest lends a weapon, neither hand changes.
	s.lend(p, progress.Bow)
	was := p.kit
	for _, id := range []uint32{staff, shield} {
		s.Handle(ann.who, proto.Equip{Piece: id})
		if !p.kit.Equal(was) || p.char.Hand != progress.Bow {
			t.Error("a hand changed with a lent weapon in it")
		}
	}
}

// Going down takes nothing a keeper wears or carries.
func TestGoingDownTakesNoGear(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	p := s.players[who[0]-1]
	for slot := range loot.Slots {
		id := give(s, who[0], tierPiece(t, slot, loot.CragCrystal, loot.Epic, progress.SwordShield))
		give(s, who[0], tierPiece(t, slot, loot.CragCrystal, loot.Rare, progress.SwordShield))
		s.Handle(who[0], proto.Equip{Piece: id})
	}
	was := p.kit
	if slices.Contains(was.Worn[:], 0) {
		t.Fatalf("worn %v", was.Worn)
	}
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	if !s.harm(p, s.spar.foes[0], 1e6, s.now) || !p.down {
		t.Fatal("not down")
	}
	if !p.kit.Equal(was) {
		t.Errorf("going down left %+v", p.kit)
	}
	pass(s, 30)
	if !p.kit.Equal(was) {
		t.Errorf("some time after going down: %+v", p.kit)
	}
}

// A creature of a zone gives pieces of the zone's tier; one of the Keep's
// wards gives Spring ones.
func TestAZonesCreatureGivesItsTier(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	s.rolls = rand.New(rand.NewPCG(6, 4))
	s.makePockets()
	found := func(th *thing) map[loot.Tier]int {
		n := map[loot.Tier]int{}
		for range 400 {
			s.wardDrop(s.at(ann.who), th)
			for _, f := range events[proto.Found](s, ann.who) {
				for _, p := range f.Found.Pieces {
					n[p.Tier]++
				}
			}
			s.at(ann.who).kit = gear.Start(s.gearTuning(), progress.SwordShield)
		}
		return n
	}
	for zone, tier := range map[string]loot.Tier{"bubbling_bog": loot.BogHide, "goblin_crags": loot.CragCrystal} {
		pk := &pocket{zone: &packZone{tune: tuneOf(zone)}}
		th := &thing{level: 8, slot: &wardSlot{den: &den{pocket: pk}}, run: &run{kw: &keepWard{}}}
		if got := found(th); len(got) != 1 || got[tier] == 0 {
			t.Errorf("%s gave %v", zone, got)
		}
	}
	if got := found(&thing{level: 8, run: &run{kw: &keepWard{}}}); !maps.Equal(got, map[loot.Tier]int{loot.NoTier: got[loot.NoTier]}) || got[loot.NoTier] == 0 {
		t.Errorf("a ward gave %v", got)
	}
}

// A type taken in hand with no piece of it left gives way to a shield too.
func TestShieldDisplacesBowAfterSalvage(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	s.giveWeapon(p, progress.SwordShield)
	bow, _ := s.giveWeapon(p, progress.Bow)
	shield := give(s, ann.who, tierPiece(t, loot.OffHand, loot.BogHide, loot.Uncommon, 0))
	s.Handle(ann.who, proto.BreakDown{Piece: bow})
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if p.char.Hand != progress.Bow {
		t.Fatal("could not select unlocked bow")
	}
	s.Handle(ann.who, proto.Equip{Piece: shield})
	if !p.kit.IsWorn(shield) || p.char.Hand != progress.NoWeapon || p.kit.Worn[loot.MainHand] != 0 {
		t.Errorf("shield left hand %v and worn %v", p.char.Hand, p.kit.Worn)
	}
}

// What a keeper wears is as it was after a loan, also of a type they own.
func TestLoanOverBareHandsPreservesShield(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	bow, _ := s.giveWeapon(p, progress.Bow)
	shield := give(s, ann.who, tierPiece(t, loot.OffHand, loot.BogHide, loot.Uncommon, 0))
	s.Handle(ann.who, proto.Equip{Piece: shield})
	s.lend(p, progress.Bow)
	s.takeBack(p)
	if p.char.Hand != progress.NoWeapon || !p.kit.IsWorn(shield) || p.kit.IsWorn(bow) {
		t.Errorf("returning loan left hand %v and worn %v", p.char.Hand, p.kit.Worn)
	}
}

// A keeper can sweep loot up to the ground-loot limit before finishing a
// quest. Its gifts still have to fit in the saved gear record.
func TestQuestGiftsAfterSweepingLootLoad(t *testing.T) {
	t.Parallel()
	s, _, p := bare(t)
	s.giveWeapon(p, progress.SwordShield)
	item := s.gearTuning().Item(tierPiece(t, loot.Helm, loot.BogHide, loot.Rare, 0))
	for range 2000 - len(p.kit.Pieces) {
		p.drops = []*groundDrop{{item: item}}
		s.sweepLoot(p)
		p.out = nil
	}
	s.questGive(p, s.questBook().Quest("hide_and_seek"))
	if len(p.kit.Pieces) != 2002 {
		t.Fatal("expected the sling and Night Light above the ground-loot limit")
	}
	if !saveAndLoad(t, s).players[0].kit.Equal(p.kit) {
		t.Error("the saved kit lost loot or quest gifts")
	}
}
