package loot

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the catalogue is, in the data folder.
const File = "gear/catalogue.json"

// version is the version of catalogue.json this code reads.
const version = 1

// The most the file may ask for.
const (
	maxNumber = 1000 // a number of a piece, at the start or in one step
	maxCount  = 1000 // materials in one cost or drop
	maxPieces = 10   // pieces in one drop
)

// Catalogue is a catalogue.json as it is read: every piece there is, what
// it costs, what it gives back and what drops it. It is never changed once
// read.
type Catalogue struct {
	Version  int                        `json:"$schema_version"`
	Note     string                     `json:"note,omitempty"`
	SlotList [Slots]SlotName            `json:"slots"`
	Weapons  [progress.Types]WeaponName `json:"weapons"`
	TierList [Tiers - 1]TierInfo        `json:"tiers"`
	Rows     [rows]Row                  `json:"stats"`
	Crafted  string                     `json:"craft_rarity"`
	Salvaged [Rarities]int              `json:"salvage"`
	Perks    [len(perkIDs)]Perk         `json:"perks"`
	Uniques  []Unique                   `json:"uniques"`
	// PerkNumbers is how much each perk does.
	PerkNumbers PerkNumbers `json:"perk_numbers"`
	// PerkChance is how often a piece that drops has a perk.
	PerkChance struct {
		Rare float64 `json:"rare"`
		Epic float64 `json:"epic"`
	} `json:"perk_chance"`
	Drops struct {
		Enemy      Drop `json:"enemy"`
		PackLeader Drop `json:"pack_leader"`
		Boss       Drop `json:"boss"`
		RaidBoss   Drop `json:"raid_boss"`
		// Of a boss beaten in its Heroic challenge (#635).
		HeroicLeader Drop `json:"heroic_leader"`
		HeroicBoss   Drop `json:"heroic_boss"`
	} `json:"drops"`

	// crafted is Crafted, and uniques are Uniques as pieces, once read.
	crafted Rarity
	uniques []Item
}

// SlotName is a slot's id, its name on screen and the noun for a piece of
// it that has no name of its own.
type SlotName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Noun string `json:"noun"`
}

// WeaponName is a weapon type's id, the noun in its pieces' names and
// whether it takes both hands.
type WeaponName struct {
	ID        string `json:"id"`
	Noun      string `json:"noun"`
	TwoHanded bool   `json:"two_handed"`
}

// TierInfo is a tier: the zone it is from, its one material and its
// pieces' names.
type TierInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Zone is the zone's id in world/zones.json; a Raid is no zone of the
	// land, and Zone is then the raid's own id.
	Zone     string   `json:"zone"`
	Raid     bool     `json:"raid"`
	Material Material `json:"material"`
	// WeaponWord is the word before a weapon's noun ("Copper" Bow), and
	// Pieces the name of every other slot's piece, by slot id.
	WeaponWord string            `json:"weapon_word"`
	Pieces     map[string]string `json:"pieces"`
}

// Material is a zone's crafting material.
type Material struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Row is what the pieces of a slot give and cost. A main-hand piece that
// takes both hands has a row of its own, after the slots.
type Row struct {
	ID string `json:"id"`
	// Cost is how much of its tier's material a piece costs.
	Cost int `json:"cost"`
	// Start is what a common piece of the first tier gives; each later
	// tier and each higher rarity adds the same again.
	Start     Triple `json:"start"`
	PerTier   Triple `json:"per_tier"`
	PerRarity Triple `json:"per_rarity"`
}

const (
	twoHandedRow = int(Slots)
	rows         = twoHandedRow + 1
)

// Triple is Numbers in the file: attack, defense, health.
type Triple [3]int

func (t Triple) sum() int { return t[0] + t[1] + t[2] }

// Perk is one of the perks there are.
type Perk struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Words tell a child what it does.
	Words string `json:"words"`
	// Slots are the ids of the slots whose Rare and Epic pieces may drop
	// with it; none for a perk that only uniques have.
	Slots []string `json:"slots"`
}

// The perks, a closed list: the game has code for each.
const (
	MuckWalker    = "muck_walker"
	BreathBlocker = "breath_blocker"
	BigShove      = "big_shove"
	LanternLight  = "lantern_light"
	SecondWind    = "second_wind"
	WarmSpark     = "warm_spark"
	LuckyFinder   = "lucky_finder"
	GoodFriend    = "good_friend"
	ThornBounce   = "thorn_bounce"
)

// PerkNumbers is how much each perk does. Muck Walker is whole or not at all,
// and nothing breathes Heartfire yet, so neither has a number. Shares are
// from 0 to 1.
type PerkNumbers struct {
	// BigShove pushes an enemy Blocks back for a hit that takes at least
	// HealthShare of its full health, and the same enemy not again for Rest.
	BigShove struct {
		HealthShare float64 `json:"health_share"`
		Blocks      float64 `json:"blocks"`
		Rest        float64 `json:"rest_s"`
	} `json:"big_shove"`
	// LanternLight lights the dark so far round its keeper.
	LanternLight struct {
		Blocks float64 `json:"blocks"`
	} `json:"lantern_light"`
	// SecondWind gives HealthShare of the keeper's most health back.
	SecondWind struct {
		HealthShare float64 `json:"health_share"`
	} `json:"second_wind"`
	// WarmSpark does HarmShare of a hit to one more enemy within Blocks, after
	// Flight, at most once each Rest.
	WarmSpark struct {
		HarmShare float64 `json:"harm_share"`
		Blocks    float64 `json:"blocks"`
		Flight    float64 `json:"flight_s"`
		Rest      float64 `json:"rest_s"`
	} `json:"warm_spark"`
	// LuckyFinder adds MoreShare to the materials of a drop.
	LuckyFinder struct {
		MoreShare float64 `json:"more_share"`
	} `json:"lucky_finder"`
	// GoodFriend takes LessShare off a hit on another keeper within Blocks.
	GoodFriend struct {
		LessShare float64 `json:"less_share"`
		Blocks    float64 `json:"blocks"`
	} `json:"good_friend"`
	// ThornBounce gives HarmShare of a hit back to an attacker whose body is
	// within Blocks.
	ThornBounce struct {
		HarmShare float64 `json:"harm_share"`
		Blocks    float64 `json:"blocks"`
	} `json:"thorn_bounce"`
}

// The most a perk may do.
const (
	maxPerkBlocks  = 16
	maxPerkSeconds = 60
)

func (n *PerkNumbers) check() error {
	for _, v := range []struct {
		at       string
		is, most float64
	}{
		{"big_shove.health_share", n.BigShove.HealthShare, 1},
		{"big_shove.blocks", n.BigShove.Blocks, maxPerkBlocks},
		{"big_shove.rest_s", n.BigShove.Rest, maxPerkSeconds},
		{"lantern_light.blocks", n.LanternLight.Blocks, maxPerkBlocks},
		{"second_wind.health_share", n.SecondWind.HealthShare, 1},
		{"warm_spark.harm_share", n.WarmSpark.HarmShare, 1},
		{"warm_spark.blocks", n.WarmSpark.Blocks, maxPerkBlocks},
		{"warm_spark.flight_s", n.WarmSpark.Flight, 1},
		{"warm_spark.rest_s", n.WarmSpark.Rest, maxPerkSeconds},
		{"lucky_finder.more_share", n.LuckyFinder.MoreShare, 1},
		{"good_friend.less_share", n.GoodFriend.LessShare, 1},
		{"good_friend.blocks", n.GoodFriend.Blocks, maxPerkBlocks},
		{"thorn_bounce.harm_share", n.ThornBounce.HarmShare, 1},
		{"thorn_bounce.blocks", n.ThornBounce.Blocks, maxPerkBlocks},
	} {
		if !(v.is > 0 && v.is <= v.most) {
			return fmt.Errorf("perk_numbers.%s: %v is not above 0 and at most %v", v.at, v.is, v.most)
		}
	}
	return nil
}

var perkIDs = [...]string{MuckWalker, BreathBlocker, BigShove, LanternLight, SecondWind, WarmSpark, LuckyFinder, GoodFriend, ThornBounce}

// Unique is a signature piece. It is always Legendary.
type Unique struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slot string `json:"slot"`
	Tier string `json:"tier"`
	// Weapon is a main-hand piece's weapon type, "" for every other piece.
	Weapon string `json:"weapon,omitempty"`
	// Model is its model's file name, without .vox, or "" while there is no
	// file: the piece is then known but does not drop (UniquesOf).
	Model string `json:"model"`
	Perk  string `json:"perk"`
}

// Drop is what a kind of win drops for one keeper.
type Drop struct {
	// Materials is the least and the most of the zone's material, at
	// MaterialChance.
	MaterialChance float64 `json:"material_chance"`
	Materials      [2]int  `json:"materials"`
	// Pieces is how many pieces may drop, each at PieceChance, and
	// Rarities the percent of them of each rarity. Legendary is 0: a
	// Legendary piece is a unique, at UniqueChance beside the others.
	Pieces       int           `json:"pieces"`
	PieceChance  float64       `json:"piece_chance"`
	Rarities     [Rarities]int `json:"rarities"`
	UniqueChance float64       `json:"unique_chance"`
}

// Read reads a catalogue.json. name is the file's name, for messages.
func Read(name string, b []byte) (*Catalogue, error) {
	c, err := read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}

func read(b []byte) (*Catalogue, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	c := new(Catalogue)
	if err := strictjson.Decode(b, c); err != nil {
		return nil, err
	}
	for _, check := range []func() error{c.checkNames, c.checkRows, c.checkPerks, c.checkUniques, c.checkDrops} {
		if err := check(); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// checkNames checks the slots, the weapons and the tiers: each list whole
// and in its order, with every name.
func (c *Catalogue) checkNames() error {
	for i, s := range c.SlotList {
		if s.ID != slotIDs[i] || s.Name == "" || s.Noun == "" {
			return fmt.Errorf("slots[%d]: id %q, want %q with a name and a noun: the slots are in the order %v", i+1, s.ID, slotIDs[i], slotIDs)
		}
	}
	for i, w := range c.Weapons {
		if want := progress.Type(i).ID(); w.ID != want || w.Noun == "" {
			return fmt.Errorf("weapons[%d]: id %q, want %q with a noun: the weapons are in the order of progress.json", i+1, w.ID, want)
		}
	}
	seen := map[string]bool{}
	once := func(at, id string) error {
		if !goodID(id) || seen[id] {
			return fmt.Errorf("%s: %q is not an id (a to z, 0 to 9 and _) or is there twice", at, id)
		}
		seen[id] = true
		return nil
	}
	for i, t := range c.TierList {
		at := fmt.Sprintf("tiers[%d]", i+1)
		if t.ID != tierIDs[i+1] || t.Name == "" || t.WeaponWord == "" || t.Material.Name == "" {
			return fmt.Errorf("%s: id %q, want %q with a name, a weapon_word and a material's name: the tiers are in the order %v", at, t.ID, tierIDs[i+1], tierIDs[1:])
		}
		if err := once(at+".zone", t.Zone); err != nil {
			return err
		}
		if err := once(at+".material.id", t.Material.ID); err != nil {
			return err
		}
		if len(t.Pieces) != int(Slots)-1 {
			return fmt.Errorf("%s.pieces: has %d, want a name for each slot but main_hand", at, len(t.Pieces))
		}
		for s := range Slots {
			if s != MainHand && t.Pieces[s.ID()] == "" {
				return fmt.Errorf("%s.pieces: no %q", at, s.ID())
			}
		}
	}
	return nil
}

// checkRows checks the numbers, the costs and what salvage gives back.
func (c *Catalogue) checkRows() error {
	cheapest := maxCount
	for i, r := range c.Rows {
		want := "two_handed"
		if i < int(Slots) {
			want = slotIDs[i]
		}
		at := "stats." + want
		if r.ID != want {
			return fmt.Errorf("stats[%d]: id %q, want %q: the slots in their order, then two_handed", i+1, r.ID, want)
		}
		if r.Cost < 1 || r.Cost > maxCount {
			return fmt.Errorf("%s.cost: %d is not from 1 to %d", at, r.Cost, maxCount)
		}
		cheapest = min(cheapest, r.Cost)
		for _, t := range []struct {
			name string
			Triple
		}{{"start", r.Start}, {"per_tier", r.PerTier}, {"per_rarity", r.PerRarity}} {
			for _, n := range t.Triple {
				if n < 0 || n > maxNumber {
					return fmt.Errorf("%s.%s: %v is not from 0 to %d", at, t.name, t.Triple, maxNumber)
				}
			}
			if t.sum() == 0 {
				return fmt.Errorf("%s.%s: gives nothing", at, t.name)
			}
		}
	}
	r, ok := RarityByID(c.Crafted)
	if !ok || r.HasPerk() {
		return fmt.Errorf("craft_rarity: %q is not common or uncommon: a crafted piece has no perk", c.Crafted)
	}
	c.crafted = r
	for i, n := range c.Salvaged {
		if n < 1 || n >= cheapest || i > 0 && n < c.Salvaged[i-1] {
			return fmt.Errorf("salvage[%d]: %d is not from 1 to below the cheapest cost, %d, and at least the rarity before", i+1, n, cheapest)
		}
	}
	return nil
}

func (c *Catalogue) checkPerks() error {
	for i, p := range c.Perks {
		at := fmt.Sprintf("perks[%d]", i+1)
		if p.ID != perkIDs[i] || p.Name == "" || p.Words == "" {
			return fmt.Errorf("%s: id %q, want %q with a name and words: the perks are in the order %v", at, p.ID, perkIDs[i], perkIDs)
		}
		for j, s := range p.Slots {
			if _, ok := SlotByID(s); !ok || slices.Contains(p.Slots[:j], s) {
				return fmt.Errorf("%s.slots: %q is not a slot or is there twice", at, s)
			}
		}
	}
	if err := c.PerkNumbers.check(); err != nil {
		return err
	}
	if err := share("perk_chance.rare", c.PerkChance.Rare); err != nil {
		return err
	}
	return share("perk_chance.epic", c.PerkChance.Epic)
}

func (c *Catalogue) checkUniques() error {
	seen := map[string]bool{}
	for i, u := range c.Uniques {
		at := fmt.Sprintf("uniques[%d]", i+1)
		slot, okSlot := SlotByID(u.Slot)
		tier, okTier := TierByID(u.Tier)
		weapon, okWeapon := progress.TypeByID(u.Weapon)
		switch {
		case !goodID(u.ID) || u.Model != "" && !goodID(u.Model) || u.Name == "":
			return fmt.Errorf("%s: needs an id (a to z, 0 to 9 and _), a name and a model of the same letters, or \"\" for none yet", at)
		case seen[u.ID]:
			return fmt.Errorf("%s: %q twice", at, u.ID)
		case !okSlot:
			return fmt.Errorf("%s.slot: %q is not a slot", at, u.Slot)
		case !okTier:
			return fmt.Errorf("%s.tier: %q is not a tier", at, u.Tier)
		case !slices.Contains(perkIDs[:], u.Perk):
			return fmt.Errorf("%s.perk: %q is not one of perks", at, u.Perk)
		case slot == MainHand && !(okWeapon && weapon.Built()):
			return fmt.Errorf("%s.weapon: %q is not a weapon of the game", at, u.Weapon)
		case slot != MainHand && u.Weapon != "":
			return fmt.Errorf("%s.weapon: only a main-hand piece has one", at)
		}
		seen[u.ID] = true
		item, _ := c.Piece(slot, tier, Legendary, weapon)
		item.Unique, item.Perk = u.ID, u.Perk
		c.uniques = append(c.uniques, item)
	}
	return nil
}

func (c *Catalogue) checkDrops() error {
	for from := range Sources {
		d, at := c.drop(from), "drops."+sourceIDs[from]
		if err := share(at+".material_chance", d.MaterialChance); err != nil {
			return err
		}
		if err := share(at+".piece_chance", d.PieceChance); err != nil {
			return err
		}
		if err := share(at+".unique_chance", d.UniqueChance); err != nil {
			return err
		}
		if m := d.Materials; m[0] < 1 || m[1] > maxCount || m[0] > m[1] {
			return fmt.Errorf("%s.materials: %v is not from 1 to %d, least first", at, m, maxCount)
		}
		if d.Pieces < 0 || d.Pieces > maxPieces {
			return fmt.Errorf("%s.pieces: %d is not from 0 to %d", at, d.Pieces, maxPieces)
		}
		sum := 0
		for _, n := range d.Rarities {
			if n < 0 || n > 100 {
				return fmt.Errorf("%s.rarities: %v are not percents", at, d.Rarities)
			}
			sum += n
		}
		if sum != 100 || d.Rarities[Legendary] != 0 {
			return fmt.Errorf("%s.rarities: %v are not percents that make 100 with 0 legendary (that is unique_chance)", at, d.Rarities)
		}
	}
	return nil
}

// CheckZones checks that each tier's zone is one of the land's. A raid is
// not.
func (c *Catalogue) CheckZones(is func(id string) bool) error {
	for i, t := range c.TierList {
		if !t.Raid && !is(t.Zone) {
			return fmt.Errorf("tiers[%d].zone: %q is not in world/zones.json", i+1, t.Zone)
		}
	}
	return nil
}

func share(at string, c float64) error {
	if math.IsNaN(c) || c < 0 || c > 1 {
		return fmt.Errorf("%s: %v is not from 0 to 1", at, c)
	}
	return nil
}

// goodID says whether an id is a to z, 0 to 9 and _, 1 to 32 long.
func goodID(id string) bool {
	if id == "" || len(id) > 32 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

// SlotByID gives the slot of an id, and false for none.
func SlotByID(id string) (Slot, bool) {
	i := slices.Index(slotIDs[:], id)
	return Slot(i), i >= 0
}

// RarityByID gives the rarity of an id, and false for none.
func RarityByID(id string) (Rarity, bool) {
	for r := range Rarities {
		if rarities[r].id == id {
			return r, true
		}
	}
	return 0, false
}

// TierByID gives the tier of an id, and false for none.
func TierByID(id string) (Tier, bool) {
	if i := slices.Index(tierIDs[:], id); i > 0 {
		return Tier(i), true
	}
	return NoTier, false
}

var built = sync.OnceValue(func() *Catalogue {
	b, err := data.Gear.ReadFile(File)
	if err == nil {
		var c *Catalogue
		if c, err = Read(File, b); err == nil {
			return c
		}
	}
	panic(err)
})

// Built gives the catalogue built into the program. A built-in file that
// does not read is a mistake in the program: a test reads it.
func Built() *Catalogue { return built() }
