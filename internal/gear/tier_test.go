package gear

import (
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// with gives a kit one more piece, and the piece.
func with(k Kit, p Piece) (Kit, Piece) {
	k = k.clone()
	p = k.add(p)
	return k, p
}

func made(t *testing.T, s loot.Slot, tier loot.Tier, r loot.Rarity, w progress.Type) Piece {
	t.Helper()
	it, ok := loot.Built().Piece(s, tier, r, w)
	if !ok {
		t.Fatalf("no %s %s %s", tier.ID(), r.ID(), s.ID())
	}
	return PieceOf(it)
}

// Every slot takes a piece of a tier; a weapon for both hands and an off-hand
// piece take each other off; and what comes off is in the pack, a full one
// too.
func TestEquipIsWornsRule(t *testing.T) {
	tn := Built()
	k := Start(tn, progress.SwordShield)
	for len(k.Pack()) < tn.PackSize {
		k, _ = with(k, Piece{Slot: loot.Helm, Line: Melee})
	}
	wear := func(p Piece) Piece {
		t.Helper()
		k, p = with(k, p)
		n, err := k.Equip(p.ID)
		if err != nil || n.Worn[p.Slot] != p.ID || len(n.Pieces) != len(k.Pieces) {
			t.Fatalf("wearing %+v: %v, worn %v", p, err, n.Worn)
		}
		for s, id := range k.Worn {
			if id != 0 && n.Worn[s] != id && n.IsWorn(id) {
				t.Errorf("piece %d is worn in another slot", id)
			}
		}
		k = n
		return p
	}
	for s := range loot.Slots {
		wear(made(t, s, loot.CragCrystal, loot.Rare, progress.SwordShield))
	}
	shield := k.Worn[loot.OffHand]
	bow := wear(made(t, loot.MainHand, loot.BogHide, loot.Common, progress.Bow))
	if k.Worn[loot.OffHand] != 0 {
		t.Error("a shield is worn with a bow")
	}
	k, err := k.Equip(shield)
	if err != nil || k.Worn[loot.MainHand] != 0 || k.Worn[loot.OffHand] != shield || k.IsWorn(bow.ID) {
		t.Errorf("the shield again: %v, %v", err, k.Worn)
	}
	// Spring weapons have the same hands.
	if n := k.HoldType(tn, progress.FireStaff); n.Worn[loot.OffHand] != 0 || n.Worn[loot.MainHand] == 0 {
		t.Errorf("a Spring Fire Staff: %v", n.Worn)
	}
	if again, err := ReadRecord(k.Append(nil), tn); err != nil || !again.Equal(k) {
		t.Errorf("the record: %v", err)
	}
}

// Going to a bow and back leaves a keeper as strong as they were.
func TestTheShieldComesBackWithTheSword(t *testing.T) {
	tn := Built()
	k := Start(tn, progress.SwordShield)
	k, weak := with(k, made(t, loot.OffHand, loot.MeadowCopper, loot.Common, 0))
	k, good := with(k, made(t, loot.OffHand, loot.AmberGilt, loot.Epic, 0))
	k, _ = k.Equip(good.ID)
	was := tn.Stats(k, progress.SwordShield)
	k = k.HoldType(tn, progress.Bow)
	if k.IsWorn(good.ID) {
		t.Fatal("a shield with a bow")
	}
	if k = k.HoldType(tn, progress.SwordShield); tn.Stats(k, progress.SwordShield) != was || k.IsWorn(weak.ID) {
		t.Errorf("back with %+v, was %+v", tn.Stats(k, progress.SwordShield), was)
	}
	// A keeper with the lesser shield on keeps it: it is their choice.
	k, _ = k.Equip(weak.ID)
	if k = k.HoldType(tn, progress.EmberCenser); !k.IsWorn(weak.ID) {
		t.Error("another shield was put on")
	}
}

// The catalogue makes a tier's pieces for the tier's material only, and
// salvage gives some of it back. The hearth's Spring work is for Spring pieces.
func TestATiersPieceAtTheHearth(t *testing.T) {
	tn := Built()
	k := rich(Start(tn, progress.SwordShield))
	if _, _, err := k.CraftTier(tn, loot.Cape, loot.BogHide, 0); !errors.Is(err, ErrCost) {
		t.Errorf("with no Bog-Hide: %v", err)
	}
	if _, _, err := k.CraftTier(tn, loot.Cape, loot.NoTier, 0); !errors.Is(err, ErrSlot) {
		t.Errorf("a cape of no tier: %v", err)
	}
	if _, _, err := k.CraftTier(tn, loot.MainHand, loot.BogHide, progress.NoWeapon); !errors.Is(err, ErrSlot) {
		t.Errorf("a weapon of no type: %v", err)
	}
	for s := range loot.Slots {
		item, cost, ok := TierCost(s, loot.BogHide, progress.Sling)
		if !ok || len(cost.Materials) != 1 || cost.Essence != 0 {
			t.Fatalf("%s costs %+v, %v", s.ID(), cost, ok)
		}
		id := loot.Built().TierList[loot.BogHide-1].Material.ID
		k.Materials[id] = cost.Materials[id]
		n, p, err := k.CraftTier(tn, s, loot.BogHide, progress.Sling)
		if err != nil || n.Materials[id] != 0 || n.Essence != k.Essence || p.item() != item || len(n.Pieces) != len(k.Pieces)+1 {
			t.Fatalf("%s: %+v, %v", s.ID(), p, err)
		}
		if _, _, err := n.Upgrade(tn, p.ID, seeded(1)); !errors.Is(err, ErrQuality) {
			t.Errorf("%s was upgraded: %v", s.ID(), err)
		}
		back, got, err := n.BreakDown(tn, p.ID)
		if err != nil || got.Essence != 0 || got.Stuff.Material != id || got.Stuff.Count < 1 || got.Stuff.Count >= cost.Materials[id] || back.Materials[id] != got.Stuff.Count {
			t.Errorf("%s breaks into %+v, %v", s.ID(), got, err)
		}
	}
	k, epic := with(k, made(t, loot.Helm, loot.BogHide, loot.Epic, 0))
	k, two := with(k, made(t, loot.Helm, loot.BogHide, loot.Epic, 0))
	if _, _, err := k.Gild(tn, epic.ID); !errors.Is(err, ErrQuality) || k.Duplicate(two) {
		t.Errorf("a tier's Epic piece is gilded, or gives fragments: %v", err)
	}
	k, shield := with(k, shieldOf(Piece{Rarity: loot.Epic}))
	k, _ = with(k, shieldOf(Piece{Rarity: loot.Epic}))
	if _, got, err := k.BreakDown(tn, shield.ID); err != nil || got.Fragments != 0 || got.Essence != tn.BreakDown.Essence[0] {
		t.Errorf("a free shield breaks into %+v, %v", got, err)
	}
	if _, _, err := k.Gild(tn, shield.ID); !errors.Is(err, ErrQuality) {
		t.Errorf("a shield with no numbers is gilded: %v", err)
	}
}

// A win in a zone gives a piece of its tier, as often as one of no zone gives
// a Spring one, and a full pack gives its material instead.
func TestAZonesWin(t *testing.T) {
	tn := Built()
	k := Start(tn, progress.Bow)
	spring := Win{Essence: Range{1, 1}, PieceChance: 0.3, UncommonShare: 0.5}
	zone := spring
	zone.Tier = loot.AmberGilt
	count := [2]int{}
	slots := map[loot.Slot]bool{}
	for i := range uint64(2000) {
		for j, w := range []Win{spring, zone} {
			_, f := k.Reward(tn, w, progress.Bow, seeded(i))
			count[j] += len(f.Pieces)
			for _, p := range f.Pieces {
				if p.Tier != w.Tier || p.Rarity > loot.Uncommon || p.Slot == loot.MainHand && p.Type != progress.Bow {
					t.Fatalf("found %+v", p)
				}
				if j == 1 {
					slots[p.Slot] = true
				}
			}
		}
	}
	if count[0] != count[1] || len(slots) != int(loot.Slots) {
		t.Errorf("%d Spring pieces and %d of the tier, of slots %v", count[0], count[1], slots)
	}
	for len(k.Pack()) < tn.PackSize {
		k, _ = with(k, Piece{Slot: loot.Helm, Line: Melee})
	}
	zone.PieceChance = 1
	n, f := k.Reward(tn, zone, progress.Bow, seeded(1))
	if len(f.Pieces) != 0 || f.Materials["amber_sap"] < 1 || n.Materials["amber_sap"] != f.Materials["amber_sap"] || len(n.Pieces) != len(k.Pieces) {
		t.Errorf("a full pack: %+v", f)
	}
	for range 200 { // bare hands: never a weapon
		if _, f := StartBare(tn).Reward(tn, zone, progress.NoWeapon, seeded(uint64(len(f.Pieces)))); len(f.Pieces) == 1 && f.Pieces[0].Slot == loot.MainHand {
			t.Fatal("a weapon for bare hands")
		}
	}
}

// A form 4 record holds every kind of piece, and refuses those there cannot
// be.
func TestTheRecordOfTheNewModel(t *testing.T) {
	tn := Built()
	c := loot.Built()
	k := rich(Start(tn, progress.SwordShield))
	for _, tier := range c.TierList {
		k.Materials[tier.Material.ID] = 7
	}
	add := func(p Piece) {
		k, p = with(k, p)
		k, _ = k.Equip(p.ID)
	}
	for s := range loot.Slots {
		add(made(t, s, loot.AshenObsidian, loot.Epic, progress.SwordShield))
	}
	for _, u := range c.Uniques {
		it, _ := c.Unique(u.ID)
		k, _ = with(k, PieceOf(it))
	}
	perk := made(t, loot.Boots, loot.BogHide, loot.Rare, 0)
	perk.Perk = loot.MuckWalker
	add(perk)
	add(shieldOf(Piece{Rarity: loot.Epic}))
	got, err := ReadRecord(k.Append(nil), tn)
	if err != nil || !got.Equal(k) {
		t.Fatalf("read %+v, %v; want %+v", got, err, k)
	}

	// A saved keeper with a shield beside a weapon that takes both hands now.
	both := k.HoldType(tn, progress.Bow)
	for _, p := range both.Pieces {
		if p.Slot == loot.OffHand {
			both.Worn[loot.OffHand] = p.ID
		}
	}
	if got, err := ReadRecord(both.Append(nil), tn); err != nil || got.Worn[loot.OffHand] != 0 || got.Worn[loot.MainHand] == 0 || len(got.Pieces) != len(both.Pieces) {
		t.Errorf("a shield with a bow is read as %v, %v", got.Worn, err)
	}

	relic, _ := c.Unique(c.Uniques[0].ID)
	for name, p := range map[string]Piece{
		"a perk on an uncommon piece": {Slot: loot.Boots, Tier: loot.BogHide, Rarity: loot.Uncommon, Perk: loot.MuckWalker},
		"no such perk":                {Slot: loot.Boots, Tier: loot.BogHide, Rarity: loot.Rare, Perk: "flying"},
		"a legendary of no name":      {Slot: loot.Boots, Tier: loot.BogHide, Rarity: loot.Legendary},
		"an epic signature piece":     {Slot: relic.Slot, Tier: relic.Tier, Rarity: loot.Epic, Unique: relic.Unique, Type: relic.Weapon},
		"no such signature piece":     {Slot: loot.Boots, Tier: loot.BogHide, Rarity: loot.Legendary, Unique: "spoon"},
		"a gilded piece of a tier":    {Slot: loot.Boots, Tier: loot.BogHide, Rarity: loot.Epic, Gild: 1},
		"a keepsake of a tier":        {Slot: loot.Amulet, Tier: loot.BogHide, Keepsake: "lullaby"},
		"a rare Spring piece":         {Slot: loot.Boots, Rarity: loot.Rare},
		"a Spring perk":               {Slot: loot.Boots, Rarity: loot.Epic, Perk: loot.MuckWalker},
		"a Spring cape":               {Slot: loot.Cape},
		"a Spring ring":               {Slot: loot.Ring},
		"a cloth shield":              {Slot: loot.OffHand, Line: Cloth},
		"a Spring shield's number":    {Slot: loot.OffHand, Numbers: loot.Numbers{Defense: 1}},
		"a gilded Spring shield":      {Slot: loot.OffHand, Rarity: loot.Epic, Gild: 1},
		"an amulet's attack":          {Slot: loot.Amulet, Numbers: loot.Numbers{Attack: 1}},
		"a sixth rarity":              {Slot: loot.Boots, Tier: loot.BogHide, Rarity: loot.Rarities},
		"a seventh tier":              {Slot: loot.Boots, Tier: loot.Tiers},
		"too much":                    {Slot: loot.Boots, Tier: loot.BogHide, Numbers: loot.Numbers{Health: maxStat + 1}},
	} {
		n, _ := with(k, p)
		if _, err := ReadRecord(n.Append(nil), tn); !errors.Is(err, ErrRecord) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A shield gives nothing while a lent weapon takes both hands.
func TestLentBowSuspendsShieldStats(t *testing.T) {
	tn := Built()
	k, shield := with(StartBare(tn), made(t, loot.OffHand, loot.BogHide, loot.Common, 0))
	k, err := k.Equip(shield.ID)
	if err != nil {
		t.Fatal(err)
	}
	lent := k.HoldType(tn, progress.Bow)
	if got := tn.Stats(lent, progress.Bow); got != (Stats{}) {
		t.Errorf("shield counted with lent bow: %+v", got)
	}
	if got := tn.Stats(lent, progress.NoWeapon); got != tn.Of(shield, progress.NoWeapon) || got.Armour == 0 {
		t.Errorf("shield after returning bow: %+v", got)
	}
}
