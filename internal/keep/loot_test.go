package keep

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestTheShippedLootAndBountiesRead(t *testing.T) {
	l, err := ShippedLoot()
	if err != nil {
		t.Fatal(err)
	}
	b, err := ShippedBounties()
	if err != nil {
		t.Fatal(err)
	}
	w, _ := ShippedWards()
	// docs/keep.md: two chests in every ward, the day starts at 04:00,
	// three bounties a day.
	per := map[string]int{}
	for _, c := range l.Chests {
		per[c.Ward]++
	}
	for _, wd := range w.Wards {
		if per[wd.Name] != 2 {
			t.Errorf("%s has %d chests, want 2", wd.Name, per[wd.Name])
		}
	}
	if b.DayStarts != 4 || b.Groups != 3 || len(b.Offers(20000)) != 3 {
		t.Errorf("the board: day starts %d, %d groups, %d offers", b.DayStarts, b.Groups, len(b.Offers(20000)))
	}
	// The higher the band, the richer: more XP from a chest and a better
	// chance of an uncommon piece from a drop.
	for i := 1; i < len(l.Bands); i++ {
		lo, hi := l.Bands[i-1], l.Bands[i]
		if hi.Chest.XP <= lo.Chest.XP || hi.Drop.PieceChance*hi.Drop.UncommonShare <= lo.Drop.PieceChance*lo.Drop.UncommonShare {
			t.Errorf("band %v is not richer than band %v", hi.Levels, lo.Levels)
		}
	}
}

// Each level is in one band; a level outside them gets the nearest.
func TestALevelsBand(t *testing.T) {
	l, _ := ShippedLoot()
	for level := 1; level <= dungeon.MaxLevel; level++ {
		b := l.Band(level)
		if level < b.Levels[0] || level > b.Levels[1] {
			t.Errorf("level %d got band %v", level, b.Levels)
		}
	}
	if l.Band(0).Levels[0] != 1 || l.Band(99).Levels[1] != dungeon.MaxLevel {
		t.Error("a level outside the bands got no nearest band")
	}
}

// Every group offers one bounty a day; the offers change from day to day
// and come round again; the same day gives the same offers.
func TestTheBoardsOffers(t *testing.T) {
	b, _ := ShippedBounties()
	seen := map[string]bool{}
	for day := int64(20000); day < 20060; day++ {
		o := b.Offers(day)
		for g, id := range o {
			bt, ok := b.Bounty(id)
			if !ok || bt.Group != g+1 {
				t.Fatalf("day %d offers %q in group %d", day, id, g+1)
			}
			seen[id] = true
		}
		if strings.Join(o, ",") != strings.Join(b.Offers(day), ",") {
			t.Fatal("the same day gave other offers")
		}
		if strings.Join(o, ",") == strings.Join(b.Offers(day+1), ",") {
			t.Errorf("day %d and the next offer the same", day)
		}
	}
	if len(seen) != len(b.List) {
		t.Errorf("60 days offered %d of the %d bounties", len(seen), len(b.List))
	}
	if len(b.Offers(-3)) != 3 {
		t.Error("a day before 1970 offers nothing")
	}
}

// The readers refuse every kind of mistake, naming the field.
func TestLootAndBountiesMistakesAreRefused(t *testing.T) {
	w, _ := ShippedWards()
	loot, _ := data.Keep.ReadFile(LootFile)
	bounties, _ := data.Keep.ReadFile(BountiesFile)
	for _, c := range []struct {
		file, old, new, want string
	}{
		{"loot", `"chest_reach_blocks": 4`, `"chest_reach_blocks": 40`, "chest_reach_blocks"},
		{"loot", `"levels": [3, 5]`, `"levels": [4, 5]`, "bands[1].levels"},
		{"loot", `"levels": [9, 10]`, `"levels": [9, 9]`, "bands: the levels end at 9"},
		{"loot", `"material": "root_fibre", "chance": 0.4`, `"material": "gold", "chance": 0.4`, "bands[0].drop.material"},
		{"loot", `"piece_chance": 0.03}`, `"piece_chance": 1.5}`, "bands[0].drop.piece_chance"},
		{"loot", `"slot": "weapon"}`, `"slot": "head"}`, "bands[3].chest.slot"},
		{"loot", `"xp": 50,`, `"xp": -1,`, "secret_chest.xp"},
		{"loot", `"id": "garden_chest_east"`, `"id": "garden_chest_west"`, "chests[1].id"},
		{"loot", `"id": "garden_chest_east"`, `"id": "Garden"`, "chests[1].id"},
		{"loot", `"ward": "Garden Ward", "at": [-159, -33]`, `"ward": "Rose Ward", "at": [-159, -33]`, "chests[1].ward"},
		{"loot", `"at": [-159, -33]`, `"at": [159, -33]`, "chests[1].at"},
		{"loot", `"at": [-159, -33]`, `"at": [-159.5, -33]`, "chests[1].at"},
		{"bounties", `"day_starts_hour": 4`, `"day_starts_hour": 24`, "day_starts_hour"},
		{"bounties", `"groups": 3`, `"groups": 4`, "no bounty in group 4"},
		{"bounties", `"board_reach_blocks": 8`, `"board_reach_blocks": 1`, "board_reach_blocks"},
		{"bounties", `"id": "chest_round"`, `"id": "garden_sweep"`, "bounties[1].id"},
		{"bounties", `"id": "chest_round", "group": 1`, `"id": "chest_round", "group": 0`, "bounties[1].group"},
		{"bounties", `"text": "Open 3 chests in the Keep"`, `"text": ""`, "bounties[1].text"},
		{"bounties", `"text": "Open 3 chests in the Keep"`, `"text": "Open three of the Keep's chests, wherever they are, today"`, "bounties[1].text"},
		{"bounties", `"kind": "chest", "count": 3`, `"kind": "fish", "count": 3`, "bounties[1].goal.kind"},
		{"bounties", `"kind": "chest", "count": 3`, `"kind": "chest", "count": 0`, "bounties[1].goal.count"},
		{"bounties", `"kind": "chest", "count": 3`, `"kind": "chest", "ward": "Garden Ward", "count": 3`, "bounties[1].goal"},
		{"bounties", `"ward": "Barracks Ward", "creature": "cinderhound"`, `"ward": "Barracks Ward", "creature": "mire_newt"`, "bounties[2].goal.creature"},
		{"bounties", `"ward": "Garden Ward", "count": 8`, `"ward": "Rose Ward", "count": 8`, "bounties[0].goal.ward"},
		{"bounties", `"ward": "Middle Ward", "count": 1}`, `"ward": "Middle Ward", "count": 2}`, "bounties[7].goal"},
		{"loot", `{"id": "garden_chest_west"`, `{"id": "herb_nook"`, "chests[0].id"},
		{"loot", `"key": "gardeners_key", "chest"`, `"key": "golden_key", "chest"`, "keys[0].key"},
		{"loot", `"chest": "garden_chest_east", "chance": 0.5`, `"chest": "garden_chest_far", "chance": 0.5`, "keys[0].chest"},
		{"loot", `"chest": "garden_chest_east", "chance": 0.5`, `"chest": "garden_chest_east", "ward": "Garden Ward", "chance": 0.5`, "keys[0]: names a chest or a ward"},
		{"loot", `"ward": "Garden Ward", "chance": 0.03`, `"ward": "Rose Ward", "chance": 0.03`, "keys[1].ward"},
		{"loot", `"ward": "Garden Ward", "chance": 0.03`, `"ward": "Garden Ward", "chance": 0`, "keys[1].chance"},
		{"bounties", `"xp": 150, "essence": [10, 10]`, `"xp": 150, "essence": [10, 5]`, "bounties[0].reward.essence"},
		{"bounties", `"id": "meadow_sweep"`, `"id": "garden_sweep"`, "home_bounties[0].id"},
		{"bounties", `"id": "meadow_sweep", "group": 1`, `"id": "meadow_sweep", "group": 4`, "home_bounties[0].group"},
		{"bounties", `"zone": "mossy_meadowlands", "count": 10`, `"zone": "rose_garden", "count": 10`, "home_bounties[0].goal.zone"},
		{"bounties", `"zone": "mossy_meadowlands", "count": 10`, `"zone": "mossy_meadowlands", "ward": "Garden Ward", "count": 10`, "home_bounties[0].goal.ward"},
		{"bounties", `"kind": "defeat", "zone": "mossy_meadowlands", "count": 10`, `"kind": "chest", "count": 3`, "home_bounties[0].goal.kind"},
		{"bounties", `"zone": "mossy_meadowlands", "creature": "sproutling"`, `"zone": "mossy_meadowlands", "creature": "barf_blob"`, "home_bounties[1].goal.creature"},
		{"bounties", `"ward": "Garden Ward", "count": 8`, `"ward": "Garden Ward", "zone": "goblin_crags", "count": 8`, "bounties[0].goal.zone"},
	} {
		src := loot
		read := func(b []byte) error { _, err := ReadLoot(LootFile, b, w, gear.Built(), MustShipped()); return err }
		if c.file == "bounties" {
			src = bounties
			read = func(b []byte) error { _, err := ReadBounties(BountiesFile, b, w, gear.Built()); return err }
		}
		b := bytes.Replace(src, []byte(c.old), []byte(c.new), 1)
		if bytes.Equal(b, src) {
			t.Fatalf("%s: %q is not in the shipped file", c.file, c.old)
		}
		err := read(b)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s with %s: error %v, want one naming %q", c.file, c.new, err, c.want)
		}
	}
}

// A ledger keeps each list in id order, each id once; a new day takes the
// bounties away and keeps the chests.
func TestALedger(t *testing.T) {
	var l Ledger
	l = l.Today(100)
	l, fresh := l.Take("spire_sweep")
	if !fresh {
		t.Fatal("a first take is not new")
	}
	l, _ = l.Take("garden_sweep")
	if _, fresh := l.Take("garden_sweep"); fresh {
		t.Error("a second take is new")
	}
	l, n := l.Count("garden_sweep", 5, 8)
	if n != 5 {
		t.Errorf("counted %d, want 5", n)
	}
	if _, n = l.Count("garden_sweep", 5, 8); n != 8 {
		t.Errorf("counted %d past the goal, want 8", n)
	}
	if _, n = l.Count("chest_round", 1, 3); n != 0 {
		t.Error("a bounty not taken counted")
	}
	c := l.Claim("spire_sweep")
	if _, n = c.Count("spire_sweep", 1, 8); n != 0 {
		t.Error("a claimed bounty counted")
	}
	if l.Bounties[0].ID != "garden_sweep" || l.Bounties[1].ID != "spire_sweep" {
		t.Errorf("bounties out of order: %v", l.Bounties)
	}
	l = l.Open("b_chest", 100).Open("a_chest", 100).Open("b_chest", 101)
	if d, ok := l.OpenedOn("b_chest"); !ok || d != 101 || l.Chests[0].ID != "a_chest" {
		t.Errorf("chests %v", l.Chests)
	}
	if _, ok := l.OpenedOn("c_chest"); ok {
		t.Error("a chest never opened is opened")
	}
	next := l.Today(101)
	if len(next.Bounties) != 0 || len(next.Chests) != 2 || l.Today(100).Bounties == nil {
		t.Errorf("a new day: %+v", next)
	}
	kept := l.Keep(func(id string) bool { return id == "a_chest" }, func(id string) bool { return id == "spire_sweep" })
	if len(kept.Chests) != 1 || len(kept.Bounties) != 1 || len(l.Chests) != 2 {
		t.Errorf("kept %+v from %+v", kept, l)
	}
}

// A ledger's record reads back as it was written, and every mistake in
// one is refused.
func TestALedgersRecord(t *testing.T) {
	l := Ledger{Day: 20441, Bounties: []Taken{{ID: "garden_sweep", Count: 3}, {ID: "spire_sweep", Count: 8, Claimed: true}},
		Chests: []Opened{{ID: "garden_chest_east", Day: 20440}, {ID: "herb_nook", Day: 20000}}}
	b := append(l.Append(nil), 7)
	got, rest, err := ReadLedger(b)
	if err != nil || len(rest) != 1 || rest[0] != 7 {
		t.Fatalf("read %v, rest %v", err, rest)
	}
	if got.Day != l.Day || len(got.Bounties) != 2 || got.Bounties[1] != l.Bounties[1] || got.Chests[0] != l.Chests[0] {
		t.Errorf("read %+v, wrote %+v", got, l)
	}
	if _, _, err := ReadLedger(Ledger{}.Append(nil)); err != nil {
		t.Errorf("an empty ledger: %v", err)
	}
	good := l.Append(nil)
	for _, c := range []struct {
		name string
		b    []byte
	}{
		{"empty", nil},
		{"form 2", append([]byte{2}, good[1:]...)},
		{"short", good[:len(good)-1]},
		{"out of order", Ledger{Bounties: []Taken{{ID: "b"}, {ID: "a"}}}.Append(nil)},
		{"twice", Ledger{Chests: []Opened{{ID: "a"}, {ID: "a"}}}.Append(nil)},
		{"not an id", Ledger{Chests: []Opened{{ID: "A"}}}.Append(nil)},
		{"a count over the most", Ledger{Bounties: []Taken{{ID: "a", Count: maxGoal + 1}}}.Append(nil)},
		{"a claim of 2", bytes.Replace(Ledger{Bounties: []Taken{{ID: "a", Count: 1}}}.Append(nil), []byte{'a', 1, 0}, []byte{'a', 1, 2}, 1)},
		{"a day too far", Ledger{Day: maxDay + 1}.Append(nil)},
		{"too many chests", Ledger{Chests: make([]Opened, MaxChests+1)}.Append(nil)},
	} {
		if _, _, err := ReadLedger(c.b); !errors.Is(err, ErrLedger) {
			t.Errorf("%s: error %v, want ErrLedger", c.name, err)
		}
	}
}

// The Keep's rewards fit the end boss's band (#424: keeper level 9, a
// level 9 weapon and an uncommon weapon): a day of the whole Keep (every
// ward's chests, the three bounties, each creature once) does not reach
// level 8 alone, and two days do; and the high bounties give a sure
// uncommon weapon.
func TestADayOfTheKeepFitsTheBossBand(t *testing.T) {
	l, _ := ShippedLoot()
	b, _ := ShippedBounties()
	w, _ := ShippedWards()
	pt := progress.Built()
	day := 0
	for _, c := range l.Chests {
		for _, wd := range w.Wards {
			if wd.Name == c.Ward {
				day += l.Band(wd.Levels[1]).Chest.XP
			}
		}
	}
	for _, wd := range w.Wards {
		day += len(wd.Slots()) * pt.Awards.Enemy
	}
	for g := 1; g <= b.Groups; g++ {
		least := maxXP
		for _, o := range b.List {
			if o.Group == g {
				least = min(least, o.Reward.XP)
			}
		}
		day += least
	}
	level8 := 0
	for _, n := range pt.WeaponXP[:7] {
		level8 += n
	}
	if day >= level8 || 2*day < level8 {
		t.Errorf("a day of the Keep gives %d XP; level 8 takes %d: want one day short of it and two past it", day, level8)
	}
	for _, o := range b.List {
		if o.Group == b.Groups && (o.Reward.PieceChance < 1 || o.Reward.UncommonShare < 1 || o.Reward.Slot != "weapon") {
			t.Errorf("%s, a high bounty, does not give a sure uncommon weapon", o.ID)
		}
	}
}

// The wards' chests and the hidden rooms' are told in one message of at
// most MaxChests: a loot.json whose chests and the plan's rooms are more
// is refused.
func TestTooManyChestsWithTheRoomsAreRefused(t *testing.T) {
	w, err := ShippedWards()
	if err != nil {
		t.Fatal(err)
	}
	l, err := ShippedLoot()
	if err != nil {
		t.Fatal(err)
	}
	p := MustShipped()
	more := *l
	more.Chests = nil
	for i := range MaxChests - len(p.Secrets.Rooms) + 1 {
		c := l.Chests[0]
		c.ID = fmt.Sprintf("chest_%d", i)
		more.Chests = append(more.Chests, c)
	}
	more.Keys = nil
	if err := more.check(w, gear.Built(), p); err == nil || !strings.Contains(err.Error(), "hidden rooms' chests") {
		t.Errorf("%d chests with %d rooms: %v", len(more.Chests), len(p.Secrets.Rooms), err)
	}
	more.Chests = more.Chests[1:]
	if err := more.check(w, gear.Built(), p); err != nil {
		t.Errorf("%d chests with %d rooms: %v", len(more.Chests), len(p.Secrets.Rooms), err)
	}
}
