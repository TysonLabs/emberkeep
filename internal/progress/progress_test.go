package progress

import (
	"encoding/binary"
	embedded "github.com/TysonLabs/emberkeep/data"

	"errors"
	"math"
	"strings"
	"testing"
)

func TestBuiltReads(t *testing.T) {
	tu := Built()
	if tu.PerkLevels != [Perks]int{3, 5, 7, 9} || tu.MasteryLevel != MaxLevel {
		t.Fatalf("perk levels %v, mastery %d", tu.PerkLevels, tu.MasteryLevel)
	}
	for f := Type(0); f < Types; f++ {
		if tu.Weapons[f].ID != f.ID() {
			t.Errorf("weapon %d is %q", f, tu.Weapons[f].ID)
		}
	}
}

// The curve is tuned toward Season 1's 2-4 hours (#322 item 3): keeper
// level 10 at about 2 h 15 min of solo dungeon runs at about 350 XP each 12
// minutes. This pins the shape so a tuning change is a decision, not a slip.
func TestBuiltPacing(t *testing.T) {
	tu := Built()
	perHour := 350.0 * 60 / 12
	cum, at := 0, map[int]float64{}
	for l, xp := range tu.KeeperXP {
		cum += xp
		at[l+2] = float64(cum) / perHour
	}
	for _, c := range []struct {
		level  int
		lo, hi float64 // hours
	}{{3, 0.25, 0.5}, {6, 0.75, 1.25}, {9, 1.75, 2.25}, {10, 2, 2.5}} {
		if h := at[c.level]; h < c.lo || h > c.hi {
			t.Errorf("level %d at %.2f h, want %.2f to %.2f", c.level, h, c.lo, c.hi)
		}
	}
}

func TestGainLevelsAndCap(t *testing.T) {
	tu := Built()
	c := New()
	g := c.Gain(tu, tu.KeeperXP[0]+5)
	if c.Level != 2 || c.XP != 5 || g.KeeperFrom != 1 || c.Weapons[SwordShield].Level != 2 {
		t.Fatalf("after one level: %+v, %+v", c, g)
	}
	if c.Weapons[Bow].Level != 1 {
		t.Fatalf("a type not in hand gained: %+v", c.Weapons[Bow])
	}
	c.Gain(tu, 1<<20)
	if c.Level != MaxLevel || c.XP != 0 || c.Weapons[SwordShield].Level != MaxLevel || c.Weapons[SwordShield].XP != 0 {
		t.Fatalf("past the cap: %+v", c)
	}
	if g := c.Gain(tu, 10); g.Changed() {
		t.Fatalf("a gain at both caps says it changed something: %+v", g)
	}
	// A new type in hand still levels with the keeper at the cap.
	c.Hand = Bow
	if g := c.Gain(tu, 10); !g.Changed() || c.Weapons[Bow].XP != 10 || c.XP != 0 {
		t.Fatalf("bow at keeper cap: %+v, %+v", g, c)
	}
}

func TestSparDailyCap(t *testing.T) {
	tu := Built()
	c := New()
	total := 0
	for i := 0; i < 1000; i++ {
		total += c.SparGain(tu, 100).XP
	}
	if total != tu.Awards.SparDailyCap {
		t.Fatalf("a day of Sparring gave %d, want the cap %d", total, tu.Awards.SparDailyCap)
	}
	if g := c.SparGain(tu, 101); g.XP != tu.Awards.SparEnemy {
		t.Fatalf("the next day gave %d", g.XP)
	}
}

func TestSparGainAtTheLevelCapsChangesNothing(t *testing.T) {
	tu := Built()
	c := New()
	c.Level = MaxLevel
	c.Weapons[c.Hand].Level = MaxLevel
	want := c
	if g := c.SparGain(tu, 100); g.Changed() || c != want {
		t.Fatalf("gain %+v changed a capped character from %+v to %+v", g, want, c)
	}
}

func TestPicks(t *testing.T) {
	tu := Built()
	c := New()
	if err := c.PickPerk(tu, Bow, 0, 1); !errors.Is(err, ErrLevel) {
		t.Fatalf("perk at level 1: %v", err)
	}
	c.Hand = Bow
	for c.Weapons[Bow].Level < tu.PerkLevels[0] {
		c.Gain(tu, 50)
	}
	if n := c.PerksDue(tu, Bow); n != 1 {
		t.Fatalf("perks due %d", n)
	}
	if err := c.PickPerk(tu, Bow, 0, 2); err != nil {
		t.Fatal(err)
	}
	if b := c.Bonus(tu, Bow, "rain_size"); b != 0.15 {
		t.Fatalf("wide rain bonus %v", b)
	}
	// Swap.
	if err := c.PickPerk(tu, Bow, 0, 1); err != nil || c.Bonus(tu, Bow, "rain_size") != 0 || c.Bonus(tu, Bow, "arrow_speed") != 0.15 {
		t.Fatalf("swap: %v, %+v", err, c.Weapons[Bow])
	}
	for _, bad := range [][2]int{{-1, 1}, {Perks, 1}, {0, 0}, {0, 3}} {
		if err := c.PickPerk(tu, Bow, bad[0], bad[1]); !errors.Is(err, ErrPerk) {
			t.Errorf("perk %v: %v", bad, err)
		}
	}
	if err := c.PickPerk(tu, Types, 0, 1); !errors.Is(err, ErrType) {
		t.Errorf("family: %v", err)
	}
	if err := c.PickMastery(tu, Bow, 1); !errors.Is(err, ErrLevel) {
		t.Fatalf("mastery early: %v", err)
	}
	c.Gain(tu, 1<<20)
	if err := c.PickMastery(tu, Bow, len(tu.Weapons[Bow].Masteries)+1); !errors.Is(err, ErrPerk) {
		t.Fatalf("mastery out of range: %v", err)
	}
	if err := c.PickMastery(tu, Bow, 1); err != nil || c.Weapons[Bow].Mastery != 1 {
		t.Fatalf("mastery: %v", err)
	}
}

func TestRecordRoundTrip(t *testing.T) {
	tu := Built()
	c := New()
	c.Hand = FireStaff
	c.Gain(tu, 2000)
	c.SparGain(tu, 20000)
	c.PickPerk(tu, FireStaff, 0, 2)
	c.Loadout[FireStaff] = [BarSlots]uint8{1, 8, 0, 4} // #371
	b := c.Append(nil)
	got, err := ReadRecord(b)
	if err != nil {
		t.Fatal(err)
	}
	if got != c {
		t.Fatalf("read %+v, want %+v", got, c)
	}
	// Every short record is refused, and so is one with more after it.
	for n := 0; n < len(b); n++ {
		if _, err := ReadRecord(b[:n]); !errors.Is(err, ErrRecord) {
			t.Fatalf("%d of %d bytes read: %v", n, len(b), err)
		}
	}
	if _, err := ReadRecord(append(b, 0)); !errors.Is(err, ErrRecord) {
		t.Fatal("a byte after the end was read")
	}
}

func TestRecordRefusesBadValues(t *testing.T) {
	for name, edit := range map[string]func(*Character){
		"level 0":          func(c *Character) { c.Level = 0 },
		"xp at cap":        func(c *Character) { c.Level, c.XP = MaxLevel, 3 },
		"weapon level 0":   func(c *Character) { c.Weapons[Bow].Level = 0 },
		"weapon xp at cap": func(c *Character) { c.Weapons[Bow].Level, c.Weapons[Bow].XP = MaxLevel, 1 },
		"perk 3":           func(c *Character) { c.Weapons[Bow].Perks[1] = 3 },
		"mastery too big":  func(c *Character) { c.Weapons[Bow].Mastery = MaxMasteries + 1 },
		"hand not a type":  func(c *Character) { c.Hand = Types },
		"level too big":    func(c *Character) { c.Level = MaxLevel + 1 },
		"bar skill level":  func(c *Character) { c.Loadout[Bow][2] = MaxLevel + 1 },
		"bar skill twice":  func(c *Character) { c.Loadout[Bow] = [BarSlots]uint8{4, 0, 4, 0} },
	} {
		c := New()
		edit(&c)
		if _, err := ReadRecord(c.Append(nil)); !errors.Is(err, ErrRecord) {
			t.Errorf("%s: read with %v", name, err)
		}
	}
	other := append([]byte{9}, New().Append(nil)[1:]...)
	if _, err := ReadRecord(other); err == nil || !strings.Contains(err.Error(), "form 9") {
		t.Errorf("another form: %v", err)
	}
}

// A form 1 record, from before the loadout (#371), is read with the
// default bar: all zeroes.
func TestAFormOneRecordHasTheDefaultBar(t *testing.T) {
	tu := Built()
	c := New()
	c.Hand = Bow
	c.Gain(tu, 3000)
	c.PickPerk(tu, Bow, 0, 1)
	// Form 1 is form 2 with no loadout bytes.
	u := binary.AppendUvarint
	b := u(nil, 1)
	b = u(u(u(b, uint64(c.Level)), uint64(c.XP)), uint64(c.Hand))
	b = u(b, Basics)
	for f := range c.Weapons {
		w := &c.Weapons[f]
		w.Unlocked = false // the save's upgrade unlocks them, not the record
		b = u(u(b, uint64(w.Level)), uint64(w.XP))
		b = append(append(b, w.Perks[:]...), w.Mastery)
	}
	b = u(u(b, uint64(c.SparDay)), uint64(c.SparXP))
	got, err := ReadRecord(b)
	if err != nil {
		t.Fatal(err)
	}
	if got != c {
		t.Fatalf("read %+v, want %+v", got, c)
	}
	if got.Append(nil)[0] != recordForm {
		t.Error("it is not written again as the newest form")
	}
}

func TestAMasteryTheTuningNoLongerOffersCountsAsNone(t *testing.T) {
	tu := Built()
	c := New()
	c.Hand = Bow
	c.Gain(tu, 1<<20)
	if _, ok := c.Mastered(tu, Bow); ok {
		t.Fatal("a mastery before one is picked")
	}
	if err := c.PickMastery(tu, Bow, 1); err != nil {
		t.Fatal(err)
	}
	if m, ok := c.Mastered(tu, Bow); !ok || m.Skill != "rain_of_arrows" {
		t.Fatalf("mastered %+v, %v", m, ok)
	}
	c.Weapons[Bow].Mastery = uint8(len(tu.Weapons[Bow].Masteries) + 1)
	read, err := ReadRecord(c.Append(nil))
	if err != nil {
		t.Fatalf("a record with a mastery the tuning does not offer: %v", err)
	}
	if _, ok := read.Mastered(tu, Bow); ok {
		t.Error("a mastery the tuning does not offer counts")
	}
}

func TestReadRefusesBadTuning(t *testing.T) {
	good, err := builtText()
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ from, to, want string }{
		"short curve":    {`[250, 330, 370, 400, 420, 520, 560, 600, 620]`, `[250, 330]`, "keeper_xp_to_next"},
		"perk twice":     {`"perk_levels": [3, 5, 7, 9]`, `"perk_levels": [3, 5, 5, 9]`, "perk_levels[3]"},
		"perk on skill":  {`"perk_levels": [3, 5, 7, 9]`, `"perk_levels": [3, 4, 7, 9]`, "level 4 already"},
		"unknown field":  {`"mastery_level": 10`, `"mastery_level": 10, "masterie": 1`, "unknown field"},
		"weapons order":  {`"id": "bow"`, `"id": "boww"`, `want "bow"`},
		"zero amount":    {`"amount": 0.15`, `"amount": 0`, "amount 0"},
		"no version":     {`"$schema_version": 1,`, ``, "$schema_version"},
		"negative award": {`"enemy": 10`, `"enemy": -1`, "awards: enemy"},
		"weapon harm":    {`"weapon_harm": 0.06`, `"weapon_harm": 0.5`, "level_power: weapon_harm"},
		"keeper harm":    {`"keeper_harm": 0.01`, `"keeper_harm": -0.01`, "level_power: keeper_harm"},
		"keeper health":  {`"keeper_health": 8`, `"keeper_health": 51`, "level_power: keeper_health"},
		"no power":       {`"level_power": {"weapon_harm": 0.06, "keeper_harm": 0.01, "keeper_health": 8, "below_enemy": 0.15, "least_harm": 0.25},`, ``, "level_power"},
		"below enemy":    {`"below_enemy": 0.15`, `"below_enemy": 0.6`, "level_power: below_enemy"},
		"least harm":     {`"least_harm": 0.25`, `"least_harm": 0`, "level_power: least_harm"},
		"daily negative": {`"daily_first_clear": 100`, `"daily_first_clear": -5`, "awards: daily_first_clear"},
		"no daily": {`,
    "daily_first_clear": 100`, ``, "daily_first_clear"},
	} {
		b := strings.Replace(good, c.from, c.to, 1)
		if b == good {
			t.Fatalf("%s: %q is not in the file", name, c.from)
		}
		_, err := Read("progress.json", []byte(b))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// Levels give power (#367 part 1): about 6% harm a weapon level, a small
// bonus a keeper level, and health. A level 10 keeper with a level 10
// weapon does about 1.6 times the harm, and with the best gear about 2
// times (gear adds up to +37.5%, multiplied in by the server).
func TestLevelPower(t *testing.T) {
	tu := Built()
	c := New()
	if h := tu.Harm(c, Bow); h != 1 {
		t.Errorf("a new keeper's harm is x%v, want x1", h)
	}
	if tu.Health(c.Level) != 0 {
		t.Errorf("a new keeper has +%d health, want +0", tu.Health(c.Level))
	}
	c.Level, c.Weapons[Bow].Level = MaxLevel, MaxLevel
	if h := tu.Harm(c, Bow); math.Abs(h-1.63) > 1e-9 {
		t.Errorf("level 10 with a level 10 Bow: x%v, want x1.63", h)
	}
	if h := tu.Harm(c, FireStaff); math.Abs(h-1.09) > 1e-9 {
		t.Errorf("level 10 keeper with a level 1 Fire Staff: x%v, want x1.09: the weapon's level is its own", h)
	}
	if got := tu.Health(MaxLevel); got != 72 {
		t.Errorf("keeper level 10 adds %d health, want 72", got)
	}
	if got := tu.Health(MaxLevel + 5); got != 72 {
		t.Errorf("a level past the cap adds %d health, want the cap's 72", got)
	}
	if h := tu.Harm(c, Types); math.Abs(h-1.09) > 1e-9 {
		t.Errorf("no family: x%v, want the keeper's x1.09", h)
	}
	if best := tu.Harm(c, Bow) * 1.375; best < 1.9 || best > 2.4 {
		t.Errorf("level 10 in the best gear: x%.2f, want about 2", best)
	}
}

// Heals and wards grow with the weapon level only (#371, S3; the
// decision on #367): the same 6% a level as harm, and nothing for the
// keeper level.
func TestHealPower(t *testing.T) {
	tu := Built()
	c := New()
	if h := tu.Heal(c, EmberCenser); h != 1 {
		t.Errorf("a new keeper heals x%v, want x1", h)
	}
	c.Level = MaxLevel
	if h := tu.Heal(c, EmberCenser); h != 1 {
		t.Errorf("a level 10 keeper with a level 1 Censer heals x%v, want x1: the keeper level adds no heal", h)
	}
	c.Weapons[EmberCenser].Level = MaxLevel
	if h := tu.Heal(c, EmberCenser); math.Abs(h-1.54) > 1e-9 {
		t.Errorf("a level 10 Censer heals x%v, want x1.54", h)
	}
	if h, harm := tu.Heal(c, EmberCenser), tu.Harm(c, EmberCenser); h >= harm {
		t.Errorf("heal x%v is not below harm x%v: the keeper level adds harm only", h, harm)
	}
	if h := tu.Heal(c, Types); h != 1 {
		t.Errorf("no family heals x%v, want x1", h)
	}
}

// Enemy levels (#367 part 2): 15% less harm for each keeper level under
// the enemy's, never less than 25%; none at or above it, or against a
// thing with no level.
func TestHarmAgainstAnEnemyLevel(t *testing.T) {
	tu := Built()
	for _, c := range []struct {
		keeper, enemy int
		want          float64
	}{{1, 1, 1}, {5, 3, 1}, {3, 4, 0.85}, {1, 3, 0.7}, {6, 10, 0.4}, {1, 6, 0.25}, {1, 10, 0.25}, {10, 0, 1}, {0, 2, 0.85}} {
		if got := tu.Against(c.keeper, c.enemy); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("keeper level %d against enemy level %d: x%v, want x%v", c.keeper, c.enemy, got, c.want)
		}
	}
}

// data gives the built-in progress.json as text.
func builtText() (string, error) {
	b, err := embedded.Progress.ReadFile(File)
	return string(b), err
}
