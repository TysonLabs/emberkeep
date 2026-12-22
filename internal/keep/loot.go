package keep

import (
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The Keep's loot (part K10, #451, docs/keep.md "Loot for each keeper"):
// its chests, where each stands and what it gives, and what its
// creatures drop by their level. Every chest and every drop is each
// keeper's own: a keeper opens each chest for themself, and each keeper
// in a ward rolls their own drop when a creature falls. The numbers are in
// data/keep/loot.json, checked against the wards and the gear's materials.

// LootFile is the file's path in the data folder.
const LootFile = "keep/loot.json"

const lootVersion = 1

// MaxChests is the most chests the Keep may have: the wire and the save
// take no more.
const MaxChests = 128

// Loot is data/keep/loot.json.
type Loot struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	// ChestReach is how near a chest a keeper must stand to open it, in
	// blocks.
	ChestReach float64 `json:"chest_reach_blocks"`
	// Bands are the drops and chests by creature level: each band names
	// its levels, and the bands cover 1 to dungeon.MaxLevel in order.
	Bands []LootBand `json:"bands"`
	// SecretChest is what a hidden room's chest gives, once for good.
	SecretChest Reward `json:"secret_chest"`
	// Chests are the wards' chests, which fill again each day.
	Chests []Chest `json:"chests"`
}

// LootBand is what the creatures and the chests of some levels give.
type LootBand struct {
	Levels [2]int `json:"levels"`
	// Drop is what a creature drops for each keeper in its ward, and
	// StrongDrop what a strong one (loot strong_enemy in wards.json)
	// drops.
	Drop       gear.Win `json:"drop"`
	StrongDrop gear.Win `json:"strong_drop"`
	// Chest is what a ward's chest of these levels gives each day.
	Chest Reward `json:"chest"`
}

// Reward is XP for the keeper and the weapon in hand, and a gear win.
type Reward struct {
	XP int `json:"xp"`
	gear.Win
}

// Chest is a chest in a ward. At names a block column; the server puts
// the chest on the ward's highest floor there. Its level is its ward's
// highest. ID is saved: never change or reuse one.
type Chest struct {
	ID   string     `json:"id"`
	Ward string     `json:"ward"`
	At   [2]float64 `json:"at"`
}

// Band gives the band of a level, the first for a level under the bands
// and the last for one over them.
func (l *Loot) Band(level int) LootBand {
	for _, b := range l.Bands {
		if level <= b.Levels[1] {
			return b
		}
	}
	return l.Bands[len(l.Bands)-1]
}

// ReadLoot reads and checks data/keep/loot.json against the wards and the
// gear's tuning.
func ReadLoot(name string, b []byte, w *Wards, t *gear.Tuning) (*Loot, error) {
	l, err := readLoot(b, w, t)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return l, nil
}

func readLoot(b []byte, w *Wards, t *gear.Tuning) (*Loot, error) {
	if _, err := strictjson.Version(b, lootVersion); err != nil {
		return nil, err
	}
	l := new(Loot)
	if err := strictjson.Decode(b, l); err != nil {
		return nil, err
	}
	if err := l.check(w, t); err != nil {
		return nil, err
	}
	return l, nil
}

// maxXP is the most XP one reward may give: a level's worth and more.
const maxXP = 5000

// checkReward checks a reward's XP and its win.
func checkReward(at string, r Reward, t *gear.Tuning) error {
	if r.XP < 0 || r.XP > maxXP {
		return fmt.Errorf("%s.xp: %d is not from 0 to %d", at, r.XP, maxXP)
	}
	return t.CheckWin(at, r.Win)
}

// check refuses numbers out of their ranges, bands that leave a level out
// or overlap, chests with ids that are not ids or are used twice, and
// chests outside their ward.
func (l *Loot) check(w *Wards, t *gear.Tuning) error {
	var errs []error
	bad := func(at, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: "+format, append([]any{at}, args...)...))
	}
	if !(l.ChestReach >= 1 && l.ChestReach <= 16) {
		bad("chest_reach_blocks", "%v is not from 1 to 16", l.ChestReach)
	}
	next := 1
	for i, b := range l.Bands {
		at := fmt.Sprintf("bands[%d]", i)
		if b.Levels[0] != next || b.Levels[1] < b.Levels[0] || b.Levels[1] > dungeon.MaxLevel {
			bad(at+".levels", "%v does not start at %d and end by %d", b.Levels, next, dungeon.MaxLevel)
		}
		next = b.Levels[1] + 1
		for _, e := range []error{t.CheckWin(at+".drop", b.Drop), t.CheckWin(at+".strong_drop", b.StrongDrop), checkReward(at+".chest", b.Chest, t)} {
			if e != nil {
				errs = append(errs, e)
			}
		}
	}
	if next != dungeon.MaxLevel+1 {
		bad("bands", "the levels end at %d, not %d", next-1, dungeon.MaxLevel)
	}
	if err := checkReward("secret_chest", l.SecretChest, t); err != nil {
		errs = append(errs, err)
	}
	if len(l.Chests) > MaxChests {
		bad("chests", "%d chests, at most %d", len(l.Chests), MaxChests)
	}
	wards := map[string]Ward{}
	for _, wd := range w.Wards {
		wards[wd.Name] = wd
	}
	ids := map[string]bool{}
	for i, c := range l.Chests {
		at := fmt.Sprintf("chests[%d]", i)
		if !SecretIDOK(c.ID) || ids[c.ID] {
			bad(at+".id", "%q is not an id (a to z, 0 to 9 and _) or is used twice", c.ID)
		}
		ids[c.ID] = true
		wd, ok := wards[c.Ward]
		if !ok {
			bad(at+".ward", "%q is no ward of wards.json", c.Ward)
			continue
		}
		if x, z := c.At[0]+0.5, c.At[1]+0.5; !Inside(wd.Points, x, z) || c.At[0] != math.Floor(c.At[0]) || c.At[1] != math.Floor(c.At[1]) {
			bad(at+".at", "%v is not a block column inside %s", c.At, c.Ward)
		}
	}
	return errors.Join(errs...)
}

var shippedLoot struct {
	once sync.Once
	loot *Loot
	err  error
}

// ShippedLoot gives the game's loot, read once.
func ShippedLoot() (*Loot, error) {
	shippedLoot.once.Do(func() {
		w, err := ShippedWards()
		var b []byte
		if err == nil {
			b, err = data.Keep.ReadFile(LootFile)
		}
		if err == nil {
			shippedLoot.loot, err = ReadLoot(LootFile, b, w, gear.Built())
		}
		shippedLoot.err = err
	})
	return shippedLoot.loot, shippedLoot.err
}
