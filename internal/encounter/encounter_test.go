package encounter

import (
	"io/fs"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// The game's pockets are the epic's (#567): 5 to 10 Barf Blobs and 1 or 2
// Bog Goblin Mages, back in 3 to 5 minutes, in a zone of zones.json.
func TestTheShippedPocketsAreTheEpics(t *testing.T) {
	b := Built()
	for i, want := range []struct {
		id    string
		count [2]int
	}{{"barf_blob", [2]int{5, 10}}, {"bog_goblin_mage", [2]int{1, 2}}} {
		if c := b.Of(Pocket)[i]; c.ID != want.id || c.Count != want.count {
			t.Errorf("a pocket has %s %v, want %s %v", c.ID, c.Count, want.id, want.count)
		}
	}
	if b.Of(Roam)[0].ID != "swamp_bear" || b.Of(Arena)[0].ID != "barf_hound" || b.Of("den") != nil {
		t.Errorf("roam %v, arena %v", b.Roam, b.Arena)
	}
	if b.Respawn != [2]float64{180, 300} {
		t.Errorf("respawn %v, want 3 to 5 minutes", b.Respawn)
	}
	if b.Party(0) != 1 || b.Party(1) != 1 || b.Party(9) != b.PartyHealth[3] {
		t.Error("Party is not the file's for 1 to 4")
	}
	raw, _ := fs.ReadFile(data.World, zonefile.Name)
	zones, errs := zonefile.Read(zonefile.Name, raw)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if errs := b.CheckZone(Name, zones); len(errs) > 0 {
		t.Error(errs)
	}
	low := *b
	low.Arena = []Creature{{ID: "barf_hound", Levels: [2]int{7, 9}}}
	if errs := low.CheckZone(Name, zones); len(errs) != 1 || !strings.Contains(errs[0].Error(), "outside the zone's") {
		t.Errorf("levels past the zone's: %v", errs)
	}
}

// Every mistake is refused with a message that names the file.
func TestTheReaderRefusesMistakes(t *testing.T) {
	good, err := fs.ReadFile(data.World, Name)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][3]string{
		{`"$schema_version": 1`, `"$schema_version": 2`, "version"},
		{`"leash": 12,`, ``, "leash"},
		{`"leash"`, `"leesh"`, "leesh"},
		{`"leash": 12`, `"leash": 65`, "leash 65"},
		{`"zone": "bubbling_bog"`, `"zone": "The Bog"`, `zone "The Bog"`},
		{`"clear_reach": 64`, `"clear_reach": 30`, "clear_reach 30"},
		{`"wake_reach": 80`, `"wake_reach": 70`, "wake_reach 70"},
		{`"wake_reach": 80`, `"wake_reach": 400`, "wake_reach 400"},
		{`"sleep_after_s": 10`, `"sleep_after_s": -1`, "sleep_after_s"},
		{`"heal_after_s": 10`, `"heal_after_s": -1`, "heal_after_s"},
		{`[180, 300]`, `[300, 180]`, "respawn_s"},
		{`"pause"`, `"wait"`, "on_return"},
		{`"most_awake": 60`, `"most_awake": 121`, "most_awake"},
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
		{`"health": 1`, `"health": 0`, "health"},
		{`"harm": 1`, `"harm": 0`, "harm"},
		{`"xp_share": 0.2`, `"xp_share": -1`, "xp_share"},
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

func TestASiteIsACircleWithARole(t *testing.T) {
	for _, c := range []struct {
		s    Site
		want bool
	}{
		{Site{"a", Pocket, 1, 1, 10}, true}, {Site{"a", Roam, 1, 1, 10}, true}, {Site{"a", Arena, 1, 1, 10}, true},
		{Site{"a", "den", 1, 1, 10}, false}, {Site{"a", Pocket, 1, 1, 0}, false},
		{Site{"a", Pocket, math.NaN(), 1, 10}, false}, {Site{"a", Pocket, 1, math.Inf(1), 10}, false}, {Site{"a", Pocket, 1, 1, 1e6}, false},
	} {
		if got := c.s.Usable(); got != c.want {
			t.Errorf("%+v: usable %v", c.s, got)
		}
	}
}
