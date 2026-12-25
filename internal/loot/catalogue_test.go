package loot

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestAMistakeInTheCatalogueIsRefused(t *testing.T) {
	b, err := data.Gear.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	good := string(b)
	for _, c := range []struct{ old, now, says string }{
		{`"$schema_version": 1`, `"$schema_version": 2`, "version"},
		{`"noun": "Helm"`, `"nuon": "Helm"`, `unknown field "nuon"`},
		{`{"id": "helm", "name": "Helm"`, `{"id": "hat", "name": "Helm"`, "slots[1]"},
		{`{"id": "bow", "noun": "Bow"`, `{"id": "bow", "noun": ""`, "weapons[2]"},
		{`"id": "bog_hide", "name"`, `"id": "bog", "name"`, "tiers[3]"},
		{`"id": "amber_sap"`, `"id": "meadow_copper_ore"`, "tiers[4].material.id"},
		{`"ring": "Copper Ring"`, `"rings": "Copper Ring"`, `tiers[1].pieces: no "ring"`},
		{`"cost": 14, "start": [0, 2, 1]`, `"cost": 0, "start": [0, 2, 1]`, "stats.helm.cost"},
		{`"start": [0, 2, 1]`, `"start": [0, -2, 1]`, "stats.helm.start"},
		{`"per_tier": [5, 0, 0]`, `"per_tier": [0, 0, 0]`, "stats.main_hand.per_tier"},
		{`"craft_rarity": "uncommon"`, `"craft_rarity": "rare"`, "craft_rarity"},
		{`[1, 2, 3, 5, 8]`, `[0, 2, 3, 5, 8]`, "salvage[1]"},
		{`[1, 2, 3, 5, 8]`, `[1, 2, 3, 5, 12]`, "salvage[5]"},
		{`[1, 2, 3, 5, 8]`, `[1, 2, 1, 5, 8]`, "salvage[3]"},
		{`{"id": "big_shove"`, `{"id": "huge_shove"`, "perks[3]"},
		{`"slots": ["ring"]`, `"slots": ["nose"]`, "perks[6].slots"},
		{`"perk": "muck_walker"`, `"perk": "muck"`, "uniques[3].perk"},
		{`"weapon": "great_axe"`, `"weapon": "maul"`, "uniques[2].weapon"},
		{`"tier": "bog_hide", "model"`, `"tier": "bog_hide", "weapon": "bow", "model"`, "uniques[3].weapon"},
		{`"model": ""`, `"model": "No File"`, "uniques[1]"},
		{`"id": "bog_walker_boots"`, `"id": "crystal_troll_maul"`, "twice"},
		{`"perk_chance": {"rare": 0.5`, `"perk_chance": {"rare": 1.5`, "perk_chance.rare"},
		{`"health_share": 0.35`, `"health_share": 1.35`, "perk_numbers.big_shove.health_share"},
		{`"more_share": 0.25`, `"more_share": 0`, "perk_numbers.lucky_finder.more_share"},
		{`"flight_s": 0.2`, `"flight_s": -1`, "perk_numbers.warm_spark.flight_s"},
		{`[70, 25, 5, 0, 0]`, `[70, 25, 6, 0, 0]`, "drops.enemy.rarities"},
		{`[70, 25, 5, 0, 0]`, `[70, 25, 0, 0, 5]`, "drops.enemy.rarities"},
		{`"material_chance": 1, "materials": [1, 2]`, `"material_chance": 1, "materials": [5, 3]`, "drops.boss.materials"},
	} {
		bad := strings.Replace(good, c.old, c.now, 1)
		if bad == good {
			t.Errorf("%s is not in the file", c.old)
			continue
		}
		if _, err := Read("x.json", []byte(bad)); err == nil || !strings.HasPrefix(err.Error(), "x.json: ") || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error with the file and %q", c.now, err, c.says)
		}
	}
}

// Every piece there is: a later tier or a higher rarity is never less in
// any number and is more in one. Every one can be crafted from its own
// zone's material alone, and gives some of it back, less than it cost.
func TestEveryPiece(t *testing.T) {
	c := Built()
	atLeast := func(a, b Numbers) bool {
		return a != b && a.Attack >= b.Attack && a.Defense >= b.Defense && a.Health >= b.Health
	}
	names := map[string]bool{}
	for s := range Slots {
		weapons := []progress.Type{progress.NoWeapon}
		if s == MainHand {
			weapons = progress.AllBuilt()
		}
		for _, w := range weapons {
			for tier := MeadowCopper; tier < Tiers; tier++ {
				made, cost, ok := c.Recipe(s, tier, w)
				if !ok || made.Slot != s || made.Tier != tier || made.Weapon != w || cost.Material != c.TierList[tier-1].Material.ID {
					t.Fatalf("%s of %s: the recipe is %+v for %+v, %v", s.ID(), tier.ID(), made, cost, ok)
				}
				if made.Perk != "" || made.Unique != "" {
					t.Errorf("a crafted piece has a perk or is a unique: %+v", made)
				}
				name := c.Name(made)
				if names[name] {
					t.Errorf("two pieces are called %q", name)
				}
				names[name] = true
				for r := range Rarities {
					p, _ := c.Piece(s, tier, r, w)
					back, ok := c.Salvage(p)
					if !ok || back.Material != cost.Material || back.Count < 1 || back.Count >= cost.Count {
						t.Errorf("%s %s gives back %+v; it costs %+v", r.ID(), name, back, cost)
					}
					if r > 0 {
						if less, _ := c.Piece(s, tier, r-1, w); !atLeast(p.Numbers, less.Numbers) {
							t.Errorf("%s: %s %+v, the rarity before %+v", name, r.ID(), p.Numbers, less.Numbers)
						}
					}
					if tier > MeadowCopper {
						if less, _ := c.Piece(s, tier-1, r, w); !atLeast(p.Numbers, less.Numbers) {
							t.Errorf("%s: %s %+v, the tier before %+v", name, r.ID(), p.Numbers, less.Numbers)
						}
					}
				}
			}
		}
	}
	for _, bad := range []struct {
		s Slot
		t Tier
		r Rarity
		w progress.Type
	}{{Slots, MeadowCopper, Common, 0}, {-1, MeadowCopper, Common, 0}, {Helm, NoTier, Common, 0}, {Helm, Tiers, Common, 0},
		{Helm, MeadowCopper, Rarities, 0}, {MainHand, MeadowCopper, Common, progress.NoWeapon}, {MainHand, MeadowCopper, Common, progress.Types}} {
		if p, ok := c.Piece(bad.s, bad.t, bad.r, bad.w); ok {
			t.Errorf("%+v is a piece: %+v", bad, p)
		}
	}
	if _, ok := c.Salvage(Item{}); ok {
		t.Error("a piece with no tier gives a zone's material")
	}
	if got := c.Name(Item{Slot: Chest}); got != "Coat" {
		t.Errorf("a chest piece with no tier is called %q", got)
	}
}

// The seven uniques of the design, each in its zone.
func TestTheUniques(t *testing.T) {
	c := Built()
	for id, want := range map[string]struct {
		zone, name string
		slot       Slot
		two        bool
	}{
		"meadowthorn_buckler":           {"mossy_meadowlands", "Mossy Ruin Golem's Meadowthorn Buckler", OffHand, false},
		"crystal_troll_maul":            {"goblin_crags", "Crystal Troll's Heavy Maul", MainHand, true},
		"bog_walker_boots":              {"bubbling_bog", "Bog-Walker Boots", Boots, false},
		"amber_lantern_staff":           {"whispering_amberwood", "Amber Lantern Staff", MainHand, true},
		"dread_knight_ashen_blade":      {"dragons_mountain_keep", "Dread Knight's Ashen Blade", MainHand, true},
		"heartfire_dragon_scale_shield": {"heartfire_dragon", "Heartfire Dragon Scale Shield", OffHand, false},
		"heartfire_greatsword":          {"heartfire_dragon", "Heartfire Greatsword", MainHand, true},
	} {
		u, ok := c.Unique(id)
		tier, okZone := c.TierOf(want.zone)
		if !ok || !okZone || u.Tier != tier || u.Slot != want.slot || u.TwoHanded != want.two || u.Rarity != Legendary || c.Name(u) != want.name {
			t.Errorf("%s: %+v called %q, want %+v", id, u, c.Name(u), want)
		}
		if _, ok := c.Perk(u.Perk); !ok {
			t.Errorf("%s has no perk", id)
		}
	}
	if len(c.Uniques) != 7 {
		t.Errorf("%d uniques, want 7", len(c.Uniques))
	}
	if buckler, _ := c.Unique("meadowthorn_buckler"); buckler.Perk != ThornBounce {
		t.Errorf("the Meadowthorn Buckler has %q", buckler.Perk)
	}
	if boots, _ := c.Unique("bog_walker_boots"); boots.Perk != MuckWalker {
		t.Errorf("the Bog-Walker Boots have %q", boots.Perk)
	}
	if shield, _ := c.Unique("heartfire_dragon_scale_shield"); shield.Perk != BreathBlocker {
		t.Errorf("the dragon's shield has %q", shield.Perk)
	}
}

// A unique with no model yet does not drop, an Epic piece does in its place,
// and naming its model in the file is all it takes to turn it on.
func TestAUniqueWithNoModelDoesNotDrop(t *testing.T) {
	b, err := data.Gear.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	const id = "meadowthorn_buckler"
	for _, model := range []string{"", id} {
		now := strings.Replace(string(b), `"model": ""`, `"model": "`+model+`"`, 1)
		c, err := Read("x.json", []byte(now))
		if err != nil {
			t.Fatal(err)
		}
		r, dropped, epics := rand.New(rand.NewPCG(1, 2)), 0, 0
		for range 2000 {
			for _, it := range c.Roll(FromRaidBoss, MeadowCopper, nil, r).Items[c.Drops.RaidBoss.Pieces:] {
				switch {
				case it.Unique == id:
					dropped++
				case it.Rarity == Epic:
					epics++
				default:
					t.Fatalf("in a unique's place: %+v", it)
				}
			}
		}
		if on := model != ""; on != (dropped == 2000) || on == (epics == 2000) {
			t.Errorf("with the model %q it dropped %d times, and an Epic piece %d times", model, dropped, epics)
		}
	}
	for tier := MeadowCopper; tier < Tiers; tier++ {
		for _, it := range Built().UniquesOf(tier) {
			for _, u := range Built().Uniques {
				if u.ID == it.Unique && u.Model == "" {
					t.Errorf("%s has no model and can drop", u.ID)
				}
			}
		}
	}
}

func TestDropsKeepTheRules(t *testing.T) {
	c := Built()
	r := rand.New(rand.NewPCG(6, 4))
	hands := []progress.Type{progress.Bow, progress.SwordShield, progress.NoWeapon}
	for from := range Sources {
		for tier := MeadowCopper; tier < Tiers; tier++ {
			uniques := 0
			for range 3000 {
				h := c.Roll(from, tier, hands, r)
				if h.Stuff.Count > 0 && h.Stuff.Material != c.TierList[tier-1].Material.ID {
					t.Fatalf("%s drops %+v", tier.ID(), h.Stuff)
				}
				for _, it := range h.Items {
					if it.Unique != "" {
						uniques++
						if u, _ := c.Unique(it.Unique); u != it || it.Tier != tier {
							t.Fatalf("a unique of %s: %+v", tier.ID(), it)
						}
						continue
					}
					plain := it
					plain.Perk = ""
					if want, ok := c.Piece(it.Slot, tier, it.Rarity, it.Weapon); !ok || plain != want {
						t.Fatalf("%+v is not a piece of the catalogue, %+v", it, want)
					}
					if it.Rarity == Legendary || it.Perk != "" && !it.Rarity.HasPerk() {
						t.Fatalf("an ordinary piece: %+v", it)
					}
					if it.Slot == MainHand && it.Weapon != progress.Bow && it.Weapon != progress.SwordShield {
						t.Fatalf("a weapon the keeper may not hold: %+v", it)
					}
				}
			}
			if want := from != FromEnemy && len(c.UniquesOf(tier)) > 0; (uniques > 0) != want {
				t.Errorf("%s in %s: %d uniques", sourceIDs[from], tier.ID(), uniques)
			}
		}
	}
	// A keeper with bare hands gets no ordinary weapon.
	for range 3000 {
		for _, it := range c.Roll(FromBoss, MeadowCopper, nil, r).Items {
			if it.Slot == MainHand {
				t.Fatalf("a weapon for bare hands: %+v", it)
			}
		}
	}
	for _, h := range []Haul{c.Roll(-1, BogHide, hands, r), c.Roll(Sources, BogHide, hands, r), c.Roll(FromBoss, NoTier, hands, r), c.Roll(FromBoss, Tiers, hands, r)} {
		if !reflect.DeepEqual(h, Haul{}) {
			t.Errorf("an unknown source or tier drops %+v", h)
		}
	}
}

func TestWearing(t *testing.T) {
	c := Built()
	piece := func(s Slot, w progress.Type) Item {
		p, ok := c.Piece(s, CragCrystal, Common, w)
		if !ok {
			t.Fatal("no such piece")
		}
		return p
	}
	sword, shield, axe := piece(MainHand, progress.SwordShield), piece(OffHand, 0), piece(MainHand, progress.GreatAxe)
	var w Worn
	total := 0
	wear := func(it Item, off ...Item) {
		t.Helper()
		before, change := w, w.Change(it)
		var came []*Item
		w, came = w.Wear(it)
		if len(came) != len(off) {
			t.Fatalf("%d pieces came off, want %d", len(came), len(off))
		}
		for i := range off {
			if *came[i] != off[i] {
				t.Errorf("%+v came off, want %+v", *came[i], off[i])
			}
		}
		if w[it.Slot] == nil || *w[it.Slot] != it {
			t.Errorf("%+v is not worn", it)
		}
		a, b := before.Numbers(), w.Numbers()
		if got := (Numbers{b.Attack - a.Attack, b.Defense - a.Defense, b.Health - a.Health}); got != change {
			t.Errorf("the card says %+v, the set changes by %+v", change, got)
		}
		total += 1 - len(came)
		n := 0
		for _, p := range w {
			if p != nil {
				n++
			}
		}
		if n != total {
			t.Errorf("%d pieces are worn, want %d: one is lost", n, total)
		}
	}
	wear(sword)
	wear(shield)
	wear(axe, sword, shield)
	wear(piece(Helm, 0))
	wear(shield, axe)
	wear(axe, shield)
	wear(sword, axe)
	wear(shield)
	wear(shield, shield)
	if got, off := w.Wear(Item{Slot: Slots}); got != w || len(off) != 1 || off[0].Slot != Slots {
		t.Errorf("a piece of no slot: %v came off", off)
	}
}

// The design's zone for each tier; only the last is a raid.
func TestEachTierIsFromItsZone(t *testing.T) {
	c := Built()
	for i, zone := range []string{"mossy_meadowlands", "goblin_crags", "bubbling_bog", "whispering_amberwood", "dragons_mountain_keep", "heartfire_dragon"} {
		tier := Tier(i + 1)
		if got, ok := c.TierOf(zone); !ok || got != tier || c.TierList[i].Raid != (tier == HeartfireDragonscale) {
			t.Errorf("%s gives %q, want %q", zone, got.ID(), tier.ID())
		}
	}
}
