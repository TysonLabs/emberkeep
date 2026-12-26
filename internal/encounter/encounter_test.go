package encounter

import (
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// built gives the game's tuning of a zone.
func built(t *testing.T, zone string) *Tuning {
	t.Helper()
	for _, of := range Built() {
		if of.Zone == zone {
			return of
		}
	}
	t.Fatalf("no pockets in %s", zone)
	return nil
}

// The bog's pockets are the epic's (#567): 5 to 10 Barf Blobs and 1 or 2
// Bog Goblin Mages, back in 60 to 90 seconds, in a zone of zones.json.
func TestTheShippedPocketsAreTheEpics(t *testing.T) {
	b := built(t, "bubbling_bog")
	for i, want := range []struct {
		id    string
		count [2]int
	}{{"barf_blob", [2]int{5, 10}}, {"bog_goblin_mage", [2]int{1, 2}}} {
		if c := b.Of(Pocket)[i]; c.ID != want.id || c.Count != want.count {
			t.Errorf("a pocket has %s %v, want %s %v", c.ID, c.Count, want.id, want.count)
		}
	}
	if b.Of(Roam)[0].ID != "swamp_bear" || b.Of(Arena)[0].ID != "barf_hound" || b.Of("den") != nil ||
		b.Conservatory != nil || b.Stream != nil || b.FirstPockets != nil {
		t.Errorf("roam %v, arena %v", b.Roam, b.Arena)
	}
	if b.Respawn != [2]float64{60, 90} {
		t.Errorf("respawn %v, want 60 to 90 seconds", b.Respawn)
	}
	if b.Party(0) != 1 || b.Party(1) != 1 || b.Party(9) != b.PartyHealth[3] {
		t.Error("Party is not the file's for 1 to 4")
	}
	raw, _ := fs.ReadFile(data.World, zonefile.Name)
	zones, errs := zonefile.Read(zonefile.Name, raw)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for _, of := range Built() {
		if errs := of.CheckZone(Name, zones); len(errs) > 0 {
			t.Error(errs)
		}
	}
	low := *b
	low.Arena = []Creature{{ID: "barf_hound", Levels: [2]int{7, 9}}}
	if errs := low.CheckZone(Name, zones); len(errs) != 1 || !strings.Contains(errs[0].Error(), "outside the zone's") {
		t.Errorf("levels past the zone's: %v", errs)
	}
}

// The meadow's are its epic's (#570): 5 to 8 Sproutlings and 1 or 2 Acorn
// Slingers, a roaming Brambleback, a Mossy Ruin Golem, moths and vines in the
// conservatory and snakes by the streams, no more of any by night, and gentle
// first pockets.
func TestTheShippedMeadowIsTheEpics(t *testing.T) {
	m := built(t, "mossy_meadowlands")
	ids := func(of []Creature) (out string) {
		for _, c := range of {
			out += fmt.Sprintf("%s %d-%d ", c.ID, c.Count[0], c.Count[1])
			if c.NightExtra != 0 {
				t.Errorf("%s has %d more by night", c.ID, c.NightExtra)
			}
		}
		return strings.TrimSpace(out)
	}
	for role, want := range map[string]string{
		Pocket: "sproutling 5-8 acorn_slinger 1-2", Roam: "brambleback 1-1", Arena: "mossy_ruin_golem 1-1",
		Conservatory: "glasswing_moth 2-3 vine_lash 1-2", Stream: "meadow_snake 1-2",
	} {
		if got := ids(m.Of(role)); got != want {
			t.Errorf("%s: %q, want %q", role, got, want)
		}
	}
	if m.FirstPockets == nil {
		t.Fatal("the first pockets are as the others")
	}
	if n := m.FirstPockets.Sites; ids(m.OfPocket(n-1)) == ids(m.OfPocket(n)) || ids(m.OfPocket(n)) != ids(m.Pocket) {
		t.Errorf("of %d first pockets the last has %q and the next %q", n, ids(m.OfPocket(n-1)), ids(m.OfPocket(n)))
	}
	for _, c := range m.OfPocket(0) {
		if c.Levels != [2]int{1, 1} || c.Health >= 2 || c.Harm >= 1 {
			t.Errorf("the first pockets' %s is not gentle", c.ID)
		}
	}
}

// The crags' are their epic's (#575): packs of 5 to 10 goblins, most of them
// Scavengers, with exactly one Shaman; a roaming Crag Troll; the Crystal Troll
// Boss; back in 60 to 90 seconds, each creature at its own level of 4 to 6.
func TestTheShippedCragsAreTheEpics(t *testing.T) {
	c := built(t, "goblin_crags")
	type row struct {
		id     string
		count  [2]int
		levels [2]int
	}
	for role, want := range map[string][]row{
		Pocket: {{"goblin_scavenger", [2]int{3, 7}, [2]int{4, 4}}, {"goblin_sapper", [2]int{1, 2}, [2]int{5, 5}}, {"goblin_shaman", [2]int{1, 1}, [2]int{5, 5}}},
		Roam:   {{"crag_troll", [2]int{1, 1}, [2]int{5, 6}}},
		Arena:  {{"crystal_troll_boss", [2]int{1, 1}, [2]int{6, 6}}},
	} {
		var got []row
		for _, x := range c.Of(role) {
			got = append(got, row{x.ID, x.Count, x.Levels})
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", role, got, want)
		}
	}
	least, most := 0, 0
	for _, x := range c.Pocket {
		least, most = least+x.Count[0], most+x.Count[1]
	}
	if least != 5 || most != 10 {
		t.Errorf("a pack is %d to %d goblins", least, most)
	}
	if c.Respawn != [2]float64{60, 90} || c.Conservatory != nil || c.Stream != nil || c.FirstPockets != nil {
		t.Errorf("respawn %v, conservatory %v, stream %v, first pockets %v", c.Respawn, c.Conservatory, c.Stream, c.FirstPockets)
	}
}

// The Amberwood's are its epic's (#576): 5 to 8 myconids of level 7, up to two
// more by night, with 1 or 2 of scarecrows of level 8 and wisps of level 7 or 8
// together, and so 6 to 10 in all, by night too; a roaming treant of level 8 or 9; the owlbear
// of level 9; back in 60 to 90 seconds.
func TestTheShippedAmberwoodIsTheEpics(t *testing.T) {
	a := built(t, "whispering_amberwood")
	for role, want := range map[string]string{
		Pocket: "lantern_myconid 5-8 +2 at 7-7 hollow_scarecrow 1-2 +0 at 8-8 leader shrine_wisp 1-2 +0 at 7-8 leader", Roam: "amber_treant 1-1 +0 at 8-9", Arena: "elder_owlbear 1-1 +0 at 9-9",
	} {
		got := ""
		for _, c := range a.Of(role) {
			got += fmt.Sprintf(" %s %d-%d +%d at %d-%d", c.ID, c.Count[0], c.Count[1], c.NightExtra, c.Levels[0], c.Levels[1])
			if c.Share != "" {
				got += " " + c.Share
			}
		}
		if got != " "+want {
			t.Errorf("%s: %q, want %q", role, got, want)
		}
	}
	if a.Respawn != [2]float64{60, 90} || a.OnReturn != "pause" || a.Conservatory != nil || a.Stream != nil || a.FirstPockets != nil {
		t.Errorf("respawn %v, on return %q, conservatory %v, stream %v, first pockets %v", a.Respawn, a.OnReturn, a.Conservatory, a.Stream, a.FirstPockets)
	}
}

// The mountain's are its epic's (#578): a guard of 2 to 4 warriors, 1 or 2 mages
// and a phantom on the bridge; 4 to 7 hatchlings at a vent; one gargoyle under
// the wall, the only creature with a notice; the knight in the courtyard; 3 or
// 4 warriors with 1 or 2 mages in a pack of the chasm; back in 60 to 90
// seconds, and never more than 50 out.
func TestTheShippedMountainIsTheEpics(t *testing.T) {
	m := built(t, "dragons_mountain_keep")
	for role, want := range map[string]string{
		Bridge: "skeleton_warrior 2-4 +1 at 9-9 for 0.06 skeleton_mage 1-2 +0 at 9-9 for 0.12 keep_phantom 1-1 +0 at 9-9 for 0.12",
		Pocket: "skeleton_warrior 3-4 +1 at 9-9 for 0.06 skeleton_mage 1-2 +0 at 9-9 for 0.12",
		Vent:   "cinder_hatchling 4-7 +1 at 9-9 for 0.05", Wall: "obsidian_gargoyle 1-1 +0 at 10-10 for 0.3", Court: "ashen_dread_knight 1-1 +0 at 10-10 for 1.5",
	} {
		got := ""
		for _, c := range m.Of(role) {
			got += fmt.Sprintf(" %s %d-%d +%d at %d-%d for %g", c.ID, c.Count[0], c.Count[1], c.NightExtra, c.Levels[0], c.Levels[1], c.XPShare)
		}
		if got != " "+want {
			t.Errorf("%s: %q, want %q", role, got, want)
		}
	}
	if m.Respawn != [2]float64{60, 90} || m.OnReturn != "pause" || m.MostAwake != 50 || m.Roam != nil || m.Arena != nil {
		t.Errorf("respawn %v, on return %q, most awake %d, roam %v, arena %v", m.Respawn, m.OnReturn, m.MostAwake, m.Roam, m.Arena)
	}
	for _, z := range Built() {
		for _, l := range z.lists() {
			for _, c := range l.creatures {
				if (c.Notice > 0) != (c.ID == "obsidian_gargoyle") {
					t.Errorf("%s: %s has the notice %v", z.Zone, c.ID, c.Notice)
				}
			}
		}
	}
}

// Every mistake is refused with a message that names the file.
func TestTheReaderRefusesMistakes(t *testing.T) {
	good, err := fs.ReadFile(data.World, Name)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][3]string{
		{`"$schema_version": 2`, `"$schema_version": 1`, "version"},
		{`"zone": "bubbling_bog"`, `"zone": "mossy_meadowlands"`, `the zone "mossy_meadowlands" is there twice`},
		{`}, {
  "note"`, `}, null, {
  "note"`, "zones[2] is null"},
		{`"stream": [`, `"strem": [`, "strem"},
		{`"sites": 2`, `"sites": 0`, "first_pockets: sites 0"},
		{`"leash": 18,`, ``, "leash"},
		{`"leash"`, `"leesh"`, "leesh"},
		{`"alert_s": 0.6`, `"alert_s": 0.3`, "alert_s 0.3"},
		{`"leash": 27`, `"leash": 29`, "aggro: leash 29"},
		{`"fast_notice": 10`, `"notice": 14, "fast_notice": 10`, "aggro: notice"},
		{`"leash": 18`, `"leash": 65`, "leash 65"},
		{`"zone": "bubbling_bog"`, `"zone": "The Bog"`, `zone "The Bog"`},
		{`"clear_reach": 28`, `"clear_reach": 20`, "clear_reach 20"},
		{`"wake_reach": 40`, `"wake_reach": 30`, "wake_reach 30"},
		{`"wake_reach": 40`, `"wake_reach": 400`, "wake_reach 400"},
		{`"sleep_after_s": 10`, `"sleep_after_s": -1`, "sleep_after_s"},
		{`"heal_after_s": 10`, `"heal_after_s": -1`, "heal_after_s"},
		{`"respawn_s": [60, 90]`, `"respawn_s": [90, 60]`, "respawn_s [90, 60]"},
		{`"boss_respawn_s": [180, 300]`, `"boss_respawn_s": [300, 180]`, "boss_respawn_s [300, 180]"},
		{`"free": 1`, `"free": -1`, "above_band: free"},
		{`"each": 0.25`, `"each": 1.5`, "above_band: each"},
		{`"least": 0.25`, `"least": -0.5`, "above_band: least"},
		{`"loot_chance": 0.9`, `"loot_chance": 1.5`, "loot_chance"},
		{`"loot_chance": 0.9`, `"loot_chance": 0`, "loot_chance"},
		{`"loot": "common", "loot_chance"`, `"loot": "none", "loot_chance"`, "it has no loot"},
		{`"pause"`, `"wait"`, "on_return"},
		{`"most_awake": 60`, fmt.Sprintf(`"most_awake": %d`, MaxAwake+1), "most_awake"},
		{`"most_awake": 60`, `"most_awake": 11`, "could never come out"},
		{`[1, 1.5, 2, 2.5]`, `[1, 1.5, 1.2, 2.5]`, "party_health[2]"},
		{`"night_speed": 0.9`, `"night_speed": 0`, "night_speed"},
		{`"speed": 0.5`, `"speed": 0`, "stroll speed"},
		{`"rest_s": [2, 5]`, `"rest_s": [5, 2]`, "rest_s"},
		{`"creature": "barf_blob"`, `"creature": "Barf Blob"`, "creature: want"},
		{`"creature": "bog_goblin_mage"`, `"creature": "barf_blob"`, "twice"},
		{`"count": [5, 10]`, `"count": [5, 21]`, "count [5, 21]"},
		{`"night_extra": 1`, `"night_extra": -1`, "night_extra"},
		{`"levels": [7, 7]`, `"levels": [7, 11]`, "levels [7, 11]"},
		{`"health": 1.5`, `"health": 0`, "health"},
		{`"notice": 14`, `"notice": 0.5`, "notice 0.5"},
		{`"notice": 7`, `"notice": 65`, "notice 65"},
		{`"harm": 1`, `"harm": 0`, "harm"},
		{`"xp_share": 0.05`, `"xp_share": -1`, "xp_share"},
		{`"loot": "strong"`, `"loot": "key"`, "loot"},
	} {
		b := strings.Replace(string(good), c[0], c[1], 1)
		if b == string(good) {
			t.Fatalf("%s is not in the file", c[0])
		}
		f, errs := Read("x.json", []byte(b))
		if f != nil || len(errs) == 0 || !strings.HasPrefix(errs[0].Error(), "x.json: ") || !strings.Contains(errs[0].Error(), c[2]) {
			t.Errorf("%s as %s: %v, want %q", c[0], c[1], errs, c[2])
		}
	}
}

// Each zone may ask for as many awake as the server lets out in all: it is
// the server that holds them to it together.
func TestTheZonesMayAskForMoreThanAllTogether(t *testing.T) {
	good, err := fs.ReadFile(data.World, Name)
	if err != nil {
		t.Fatal(err)
	}
	b := strings.ReplaceAll(string(good), `"most_awake": 60`, fmt.Sprintf(`"most_awake": %d`, MaxAwake))
	all, errs := Read("x.json", []byte(b))
	if len(errs) > 0 || len(all) < 2 || all[0].MostAwake != MaxAwake || all[1].MostAwake != MaxAwake {
		t.Errorf("%d zones, %v", len(all), errs)
	}
}

// A role with no creatures is left out, not empty, and a zone has one or more.
func TestARoleMayBeLeftOut(t *testing.T) {
	const zone = `{"zone": "dry_bog", "clear_reach": 28, "wake_reach": 40, "sleep_after_s": 10, "heal_after_s": 10, "notice": 10, "give_up_s": 3, "leash": 12,
		"join_reach": 16, "respawn_s": [180, 300], "on_return": "pause", "most_awake": 60, "party_health": [1, 1.5, 2, 2.5],
		"night_speed": 0.9, "stroll": {"speed": 0.5, "rest_s": [2, 5]}%s}`
	const snake = `[{"creature": "snake", "count": [1, 2], "night_extra": 0, "levels": [1, 2], "health": 1, "harm": 1, "xp_share": 0.3, "loot": "none"}]`
	for what, c := range map[string]struct{ zones, want string }{
		"only a stream":       {fmt.Sprintf(zone, `, "stream": `+snake), ""},
		"no role":             {fmt.Sprintf(zone, ""), "one role or more"},
		"an empty role":       {fmt.Sprintf(zone, `, "roam": [], "stream": `+snake), "roam: want a creature or more"},
		"first pockets alone": {fmt.Sprintf(zone, `, "first_pockets": {"sites": 1, "pocket": `+snake+`}`), "want pocket too"},
		"empty first pockets": {fmt.Sprintf(zone, `, "pocket": `+snake+`, "first_pockets": {"sites": 1, "pocket": []}`), "first_pockets: want a creature"},
		"no zone":             {"", "want a zone or more"},
	} {
		all, errs := Read("x.json", []byte(`{"$schema_version": 2, "zones": [`+c.zones+`]}`))
		switch {
		case c.want == "" && (len(errs) > 0 || len(all) != 1 || all[0].Of(Stream) == nil || all[0].Of(Pocket) != nil):
			t.Errorf("%s: %v", what, errs)
		case c.want != "" && (len(errs) != 1 || !strings.Contains(errs[0].Error(), c.want)):
			t.Errorf("%s: %v, want %q", what, errs, c.want)
		}
	}
}

// Creatures with one share have one count: most_awake counts it once. A share
// of one creature, of two counts or with a name of the wrong form is refused.
func TestAShareHasOneCount(t *testing.T) {
	const zone = `{"$schema_version": 2, "zones": [{"zone": "dry_bog", "clear_reach": 28, "wake_reach": 40, "sleep_after_s": 10, "heal_after_s": 10, "notice": 10, "give_up_s": 3, "leash": 12,
		"join_reach": 16, "respawn_s": [180, 300], "on_return": "pause", "most_awake": %d, "party_health": [1, 1.5, 2, 2.5],
		"night_speed": 0.9, "stroll": {"speed": 0.5, "rest_s": [2, 5]}, "pocket": [%s]}]}`
	one := func(id, share string, least, most, night int) string {
		return fmt.Sprintf(`{"creature": %q, "share": %q, "count": [%d, %d], "night_extra": %d, "levels": [1, 2], "health": 1, "harm": 1, "xp_share": 0.3, "loot": "none"}`,
			id, share, least, most, night)
	}
	for what, c := range map[string]struct {
		awake int
		list  []string
		want  string
	}{
		"a share of three":     {3, []string{one("snake", "", 1, 1, 0), one("frog", "lead", 1, 2, 1), one("newt", "lead", 1, 2, 1), one("toad", "lead", 1, 2, 1)}, ""},
		"one too many":         {2, []string{one("snake", "", 1, 1, 0), one("frog", "lead", 1, 2, 0), one("newt", "lead", 1, 2, 0)}, "pocket: up to 3 creatures"},
		"two shares":           {3, []string{one("snake", "a", 1, 2, 0), one("frog", "b", 1, 2, 0), one("newt", "a", 1, 2, 0), one("toad", "b", 1, 2, 0)}, "pocket: up to 4 creatures"},
		"alone":                {9, []string{one("snake", "", 1, 2, 0), one("frog", "lead", 1, 2, 0)}, `pocket[2] (frog): share "lead": no other creature`},
		"another count":        {9, []string{one("snake", "lead", 1, 2, 0), one("frog", "lead", 1, 3, 0)}, `pocket[2] (frog): count [1, 3] and night_extra 0: want those of snake`},
		"another night_extra":  {9, []string{one("snake", "lead", 1, 2, 0), one("frog", "lead", 1, 2, 1)}, `pocket[2] (frog): count [1, 2] and night_extra 1: want those of snake`},
		"one by the party":     {9, []string{strings.Replace(one("snake", "lead", 1, 2, 0), `"share"`, `"by_party": true, "share"`, 1), one("frog", "lead", 1, 2, 0)}, `pocket[2] (frog): by_party false: want that of snake`},
		"a name of wrong form": {9, []string{one("snake", "A Lead", 1, 2, 0), one("frog", "A Lead", 1, 2, 0)}, `pocket[1] (snake): share "A Lead"`},
	} {
		_, errs := Read("x.json", fmt.Appendf(nil, zone, c.awake, strings.Join(c.list, ", ")))
		if c.want == "" && len(errs) > 0 || c.want != "" && (len(errs) == 0 || !strings.Contains(errs[0].Error(), c.want)) {
			t.Errorf("%s: %v, want %q", what, errs, c.want)
		}
	}
}

// How many come by the party (#578): the least for one keeper, the most for
// four or more, and never fewer for one more.
func TestACountByTheParty(t *testing.T) {
	for _, c := range []struct {
		count [2]int
		want  [6]int // for 0 to 5 keepers
	}{
		{[2]int{2, 4}, [6]int{2, 2, 3, 3, 4, 4}}, {[2]int{1, 2}, [6]int{1, 1, 1, 2, 2, 2}},
		{[2]int{1, 1}, [6]int{1, 1, 1, 1, 1, 1}}, {[2]int{1, 7}, [6]int{1, 1, 3, 5, 7, 7}},
	} {
		k := Creature{Count: c.count, ByParty: true}
		for n, want := range c.want {
			if got := k.CountFor(n); got != want {
				t.Errorf("%v for %d keepers: %d, want %d", c.count, n, got, want)
			}
		}
	}
}

func TestASiteIsACircleWithARole(t *testing.T) {
	for _, c := range []struct {
		s    Site
		want bool
	}{
		{Site{"a", Pocket, 1, 1, 10}, true}, {Site{"a", Roam, 1, 1, 10}, true}, {Site{"a", Arena, 1, 1, 10}, true},
		{Site{"a", Conservatory, 1, 1, 10}, true}, {Site{"a", Stream, 1, 1, 10}, true},
		{Site{"a", "den", 1, 1, 10}, false}, {Site{"a", Pocket, 1, 1, 0}, false},
		{Site{"a", Pocket, math.NaN(), 1, 10}, false}, {Site{"a", Pocket, 1, math.Inf(1), 10}, false}, {Site{"a", Pocket, 1, 1, 1e6}, false},
	} {
		if got := c.s.Usable(); got != c.want {
			t.Errorf("%+v: usable %v", c.s, got)
		}
	}
}
