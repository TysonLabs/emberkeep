package playtest

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestTheGamesScenesRead(t *testing.T) {
	t.Parallel()
	all, err := Built()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("no scenes")
	}
	for _, s := range all {
		b, err := s.JSON()
		if err != nil {
			t.Fatal(err)
		}
		again, err := Read(s.ID, b)
		if err != nil || !reflect.DeepEqual(again, s) {
			t.Errorf("%s does not come back as it was: %v", s.ID, err)
		}
		for level := 1; level <= 10; level++ {
			at := s.AtLevel(level).WithWeaponInTest("bow")
			if err := at.Check(); err != nil {
				t.Errorf("%s at level %d with a bow: %v", s.ID, level, err)
			}
		}
	}
}

// WithWeaponInTest is WithWeapon on a value.
func (s Scene) WithWeaponInTest(id string) Scene { return s.WithWeapon(id) }

func TestABadSceneIsRefused(t *testing.T) {
	t.Parallel()
	good, err := data.Playtest.ReadFile("playtest/crystal_troll.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ was, is, want string }{
		{`"level": 6`, `"level": 11`, "level 11"},
		{`"level": 6`, `"level": 6, "levle": 1`, "levle"},
		{`{"id": "bow"}`, `{"id": "bwo"}`, `"bwo"`},
		{`{"id": "bow"}`, `{"id": "bow", "twists": [3]}`, "no choice 3"},
		{`{"id": "bow"}`, `{"id": "bow", "level": 1, "twists": [1]}`, "open at level"},
		{`{"id": "bow"}`, `{"id": "bow", "mastery": 1}`, "mastery is open"},
		{`{"id": "bow"}`, `{"id": "bow", "bar": [8]}`, "bar"},
		{`"goblin_crags"`, `"goblin_craggs"`, "no zone"},
		{`"arena"`, `"arenas"`, "arenas"},
		{`"zone": "goblin_crags", "site": "arena"`, `"spot": "moon"`, "moon"},
		{`"hour": 11`, `"hour": 24`, "hour"},
		{`"hour": 11`, `"party": 5`, "party"},
		{`"hour": 11`, `"home_stage": 5`, "home_stage"},
		{`"hour": 11`, `"quest": "none_such"`, "none_such"},
		{`"hour": 11`, `"step": "2"`, "of no quest"},
		{`"hour": 11`, `"essence": -1`, "essence"},
		{`"hour": 11`, `"materials": {"gold": 1}`, "gold"},
		{`"hour": 11`, `"creatures": [{"id": "dodo"}]`, "dodo"},
		{`"hour": 11`, `"creatures": [{"id": "crystal_troll_boss", "count": 21}]`, "20 at most"},
		{`"$schema_version": 2`, `"$schema_version": 1`, `"rarity" for "quality"`},
		{`"hour": 11`, `"gear": [{"slot": "head", "rarity": "common", "line": "melee"}]`, "main_hand off_hand"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "rarity": "rare", "line": "melee"}]`, "want a tier"},
		{`"hour": 11`, `"gear": [{"slot": "ring", "rarity": "common", "line": "melee"}]`, "want a tier"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "rarity": "common"}]`, "want a tier, or a Spring piece's line"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "tier": "tin", "rarity": "common"}]`, "meadow_copper"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "tier": "bog_hide", "rarity": "legendary"}]`, "a unique"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "tier": "bog_hide", "rarity": "epic", "gild": 1}]`, "no gild"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "tier": "bog_hide", "rarity": "rare", "perk": "second_wind"}]`, "lucky_finder"},
		{`"hour": 11`, `"gear": [{"slot": "chest", "tier": "bog_hide", "rarity": "uncommon", "perk": "second_wind"}]`, "rare or epic"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "tier": "bog_hide", "rarity": "rare", "weapon": "bow"}]`, "only main_hand"},
		{`"hour": 11`, `"gear": [{"unique": "gold_boots"}]`, "bog_walker_boots"},
		{`"hour": 11`, `"gear": [{"unique": "bog_walker_boots", "slot": "boots"}]`, "nothing else"},
		{`"hour": 11`, `"gear": [{"unique": "crystal_troll_maul", "pack": true}]`, "a great_axe, and the weapons have none"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "rarity": "common", "line": "melee", "gild": 1}]`, "gild"},
		{`"hour": 11`, `"gear": [{"slot": "helm", "rarity": "common", "line": "melee"}, {"slot": "helm", "tier": "bog_hide", "rarity": "common"}]`, "two pieces"},
		{`"hour": 11`, `"gear": [{"slot": "main_hand", "rarity": "common", "weapon": "spear"}]`, "spear"},
	} {
		b := bytes.Replace(good, []byte(c.was), []byte(c.is), 1)
		if bytes.Equal(b, good) {
			t.Fatalf("the file has no %s", c.was)
		}
		if _, err := Read("x", b); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s for %s: %v; want it refused with %q", c.is, c.was, err, c.want)
		}
	}
}

func TestTheListsAreWhatASceneAccepts(t *testing.T) {
	t.Parallel()
	troll, err := Find("crystal_troll")
	if err != nil {
		t.Fatal(err)
	}
	bosses := 0
	for _, k := range Creatures() {
		s := troll.Clone()
		s.Creatures = []Creature{{ID: k.ID, Level: k.Levels[0]}}
		if err := s.Check(); err != nil {
			t.Error(err)
		}
		if k.Boss {
			bosses++
		}
	}
	if bosses == 0 {
		t.Error("no boss among the creatures")
	}
	for _, w := range Places() {
		s := troll.Clone()
		s.Place = w.Place("", 0)
		if err := s.Check(); err != nil {
			t.Error(err)
		}
	}
}

// Every piece of the catalogue can be in a scene, and is there what the
// catalogue says; so can every Spring piece.
func TestASceneTakesEveryPiece(t *testing.T) {
	t.Parallel()
	cat := loot.Built()
	good := func(p Piece) gear.Piece {
		t.Helper()
		s := Scene{Version: Version, ID: "x", Name: "x", Do: "x", Level: 1, Gear: []Piece{p}}
		s.Weapons = []Weapon{{ID: "sword_shield"}}
		g, err := p.Made()
		if w, ok := g.WeaponType(); ok {
			s.Weapons = []Weapon{{ID: w.ID()}}
		}
		if err = errors.Join(err, s.Check()); err != nil {
			t.Fatalf("%+v: %v", p, err)
		}
		if back := Of(g); back != p {
			t.Errorf("%+v is written %+v", p, back)
		}
		return g
	}
	for _, slot := range slots() {
		for tier := loot.MeadowCopper; tier < loot.Tiers; tier++ {
			for r := loot.Common; r < loot.Legendary; r++ {
				p, w := Piece{Slot: slot.ID(), Tier: tier.ID(), Rarity: r.ID()}, progress.NoWeapon
				if slot == loot.MainHand {
					w = progress.Bow
					p.Weapon = w.ID()
				}
				if perks := PerksOf(slot); r.HasPerk() && len(perks) > 0 {
					p.Perk = perks[0]
				}
				want, _ := cat.Piece(slot, tier, r, w)
				if g := good(p); g.Numbers != want.Numbers || g.Perk != p.Perk || g.Tier != tier || g.Rarity != r {
					t.Errorf("%+v is %+v, want %+v", p, g, want)
				}
			}
		}
		if gear.Spring(slot) {
			p := Piece{Slot: slot.ID(), Rarity: "epic", Gild: gear.MaxGild}
			if slot == loot.MainHand {
				p.Weapon = "bow"
			} else {
				p.Line = "magic"
			}
			good(p)
		}
	}
	for _, u := range cat.Uniques {
		if g := good(Piece{Unique: u.ID}); g.Rarity != loot.Legendary || g.Perk != u.Perk {
			t.Errorf("%s is %+v", u.ID, g)
		}
	}
	for _, id := range Materials() {
		s := Scene{Version: Version, ID: "x", Name: "x", Do: "x", Level: 1, Materials: map[string]int{id: 3}}
		if err := s.Check(); err != nil {
			t.Error(err)
		}
	}
	if len(Materials()) != len(gear.Built().Materials)+len(cat.TierList) {
		t.Errorf("materials %v", Materials())
	}
}

// No keeper of a scene has a weapon for both hands and an off-hand piece on,
// and WithWeapon puts the piece in the pack.
func TestBothHandsLeaveNoOffHand(t *testing.T) {
	t.Parallel()
	shield := Piece{Slot: "off_hand", Tier: "bog_hide", Rarity: "rare", Perk: "good_friend"}
	s := Scene{ID: "x", Name: "x", Do: "x", Level: 1, Weapons: []Weapon{{ID: "sword_shield"}}, Gear: []Piece{shield}}
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	for _, hands := range [][]Weapon{{{ID: "bow"}, {ID: "sword_shield"}}, nil} {
		s.Weapons = hands
		if err := s.Check(); err == nil || !strings.Contains(err.Error(), "off_hand") {
			t.Errorf("an off-hand piece with %v: %v", hands, err)
		}
	}
	s.Weapons = []Weapon{{ID: "sword_shield"}}
	o := s.WithWeapon("bow")
	if err := o.Check(); err != nil || !o.Gear[0].Pack {
		t.Errorf("with a bow, %+v: %v", o.Gear, err)
	}
}

func TestSceneClothIsCommonArmour(t *testing.T) {
	t.Parallel()
	for _, p := range []Piece{
		{Slot: "amulet", Line: "cloth", Rarity: "common"},
		{Slot: "helm", Line: "cloth", Rarity: "epic", Gild: 1},
	} {
		if _, err := p.Made(); err == nil || !strings.Contains(err.Error(), "cloth") {
			t.Errorf("invalid cloth %+v gave %v", p, err)
		}
	}
	if _, err := (Piece{Slot: "helm", Line: "cloth", Rarity: "common"}).Made(); err != nil {
		t.Fatal(err)
	}
}

func TestSceneRefusesRepeatedKeepsake(t *testing.T) {
	t.Parallel()
	for _, pack := range []bool{false, true} {
		s := Scene{ID: "x", Name: "x", Do: "x", Level: 1, Gear: []Piece{
			{Keepsake: "night_light", Pack: pack},
			{Keepsake: "night_light", Pack: true},
		}}
		if err := s.Check(); err == nil || !strings.Contains(err.Error(), "night_light") {
			t.Errorf("repeated keepsake gave %v", err)
		}
	}
}
