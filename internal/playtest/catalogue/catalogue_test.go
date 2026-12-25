package catalogue

import (
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

func cataEvery(t *testing.T) []Entry {
	t.Helper()
	a, err := All()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// Every scene passes Check, reads back from its file, and is found by its id
// and its short word.
func TestEverySceneLoads(t *testing.T) {
	a := cataEvery(t)
	ids, groups := map[string]bool{}, map[string]int{}
	for _, e := range a {
		s := e.Scene
		groups[e.Group]++
		if ids[s.ID] || s.ID != flat(s.ID) {
			t.Errorf("%s: there twice, or no plain id", s.ID)
		}
		ids[s.ID] = true
		if err := s.Check(); err != nil {
			t.Errorf("%s: %v", s.ID, err)
		}
		if len(s.Ask) < 1 {
			t.Errorf("%s asks nothing", s.ID)
		}
		b, err := s.JSON()
		if err == nil {
			_, err = playtest.Read(s.ID+".json", b)
		}
		if err != nil {
			t.Errorf("%s does not read back: %v", s.ID, err)
		}
		for _, w := range []string{s.ID, e.Short} {
			if w == "" {
				continue
			}
			if got, err := Find(w); err != nil || got.Scene.ID != s.ID {
				t.Errorf("%q does not start %s: %v", w, s.ID, err)
			}
		}
	}
	t.Logf("%d scenes: %v", len(a), groups)
}

// Nothing of the game's lists is left out.
func TestTheWholeGameHasScenes(t *testing.T) {
	ids := map[string]bool{}
	for _, e := range cataEvery(t) {
		ids[e.Scene.ID] = true
	}
	want := func(id string) {
		if !ids[id] {
			t.Errorf("there is no scene %s", id)
		}
	}
	for _, z := range encounter.Built() {
		for _, role := range playtest.Roles {
			if len(z.Of(role)) > 0 && !slices.ContainsFunc(cataEvery(t), func(e Entry) bool {
				p := e.Scene.Place
				return p != nil && p.Zone == z.Zone && p.Site == role
			}) {
				t.Errorf("%s: no scene at its %s", z.Zone, role)
			}
		}
	}
	for _, d := range everyDungeon() {
		want(d.ID)
	}
	for _, id := range []string{"crystal_troll", "crystal_troll_2_under", "crystal_troll_5_under", "nature_elemental", "home_stage_0", "home_stage_4"} {
		want(id)
	}
	for _, w := range progress.AllBuilt() {
		for _, l := range []string{"1", "5", "10"} {
			want(w.ID() + "_pack_" + l)
			want(w.ID() + "_dummy_" + l)
		}
	}
	for _, q := range quest.Built().Quests {
		want("quest_" + q.ID)
	}
}

func TestACommandChangesAScene(t *testing.T) {
	s, err := Parse("troll level=4 weapon=bow gear=best hour=20 noharm")
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "crystal_troll" || s.Level != 4 || s.Weapons[0].ID != "bow" || s.WeaponLevel(s.Weapons[0]) != 4 || *s.Hour != 20 || !s.NoHarm {
		t.Errorf("got %+v", s)
	}
	if !slices.ContainsFunc(s.Gear, func(p playtest.Piece) bool {
		return p.Weapon == "bow" && p.Tier == "crag_crystal" && p.Rarity == "epic" && p.Perk != ""
	}) {
		t.Errorf("no best bow in %+v", s.Gear)
	}
	was, _ := Find("troll")
	if len(was.Scene.Gear) == 0 || !strings.HasPrefix(was.Scene.Do, "Walk ahead") {
		t.Errorf("the file's troll has %d pieces of gear, and says %q", len(was.Scene.Gear), was.Scene.Do)
	}
	if was.Scene.Level == 4 || was.Scene.NoHarm {
		t.Error("the list's own scene was changed")
	}
	for command, id := range map[string]string{"small fire": "quest_small_fire", "Crystal-Troll": "crystal_troll", "bow dummy 10": "bow_dummy_10", "bow": "bow_pack_5", "home 3": "home_stage_3"} {
		if s, err := Parse(command); err != nil || s.ID != id {
			t.Errorf("%q gave %q, %v: want %s", command, s.ID, err, id)
		}
	}
	s, err = Parse("meadow creature=swamp_bear count=2 foe=7")
	if err != nil || s.Place.Zone != "bubbling_bog" || s.Creatures[0] != (playtest.Creature{ID: "swamp_bear", Count: 2, Level: 7}) {
		t.Errorf("got %+v at %+v, %v", s.Creatures, s.Place, err)
	}
}

// A wrong word is refused, and the answer has the word that was meant.
func TestAWrongWordGivesTheNearest(t *testing.T) {
	for command, want := range map[string]string{
		"trol": "troll", "troll wepon=bow": "weapon", "troll weapon=bwo": "bow",
		"troll level=eleven": "whole number", "troll level=11": "1 to 10", "troll level=": "wants a value",
		"troll level=1 level=2": "twice", "troll gear=gold": "usual", "crystal": "crystal_troll_2_under",
		"troll creature=swamp_bare": "swamp_bear", "troll quest=smal_fire": "small_fire", "": "list",
		"troll hour=25": "hour", "troll noharm=no": "no value", "troll party=x": "whole number", "crags count=2": "creature=",
	} {
		if s, err := Parse(command); err == nil {
			t.Errorf("%q was taken: %s", command, s.Name)
		} else if !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %q does not say %q", command, err, want)
		}
	}
}

func TestSearch(t *testing.T) {
	got, err := Search("bow dummy")
	if err != nil || len(got) < 3 {
		t.Errorf("got %d scenes, %v", len(got), err)
	}
	if all, _ := Search(""); len(all) != len(cataEvery(t)) {
		t.Errorf("no words gave %d scenes", len(all))
	}
}

func TestExplicitNumbersAreNotDefaults(t *testing.T) {
	for _, change := range []string{"count=many", "foe=high", "count=0", "foe=0", "party=0"} {
		key, _, _ := strings.Cut(change, "=")
		if _, err := Parse("troll " + change); err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("%s gave %v", change, err)
		}
	}
}

func TestQuestChangesKeepRewardsLocked(t *testing.T) {
	for _, cmd := range []string{"quest small fire level=4", "quest one boot gear=best", "troll quest=one_boot step=3", "bow quest=small_fire"} {
		s, err := Parse(cmd)
		if err != nil {
			t.Fatal(cmd, err)
		}
		for _, w := range s.Weapons {
			if s.Quest == "small_fire" || w.ID != "sword_shield" && w.ID != "herb_satchel" {
				t.Errorf("%s gave %s", cmd, w.ID)
			}
		}
	}
	s, err := Parse("bow quest=one_boot weaponlevel=3")
	if err != nil || len(s.Weapons) == 0 || s.Weapons[0].Level != 3 {
		t.Errorf("weaponlevel lost after changing quest: %v, %v", s.Weapons, err)
	}
	for _, cmd := range []string{"quest small fire weaponlevel=2", "quest one boot weapon=crossbow", "quest one boot weapon=warding_bell"} {
		if _, err := Parse(cmd); err == nil {
			t.Errorf("accepted %s", cmd)
		}
	}
}

func TestMalformedWordsAreRefused(t *testing.T) {
	for _, cmd := range []string{"troll !!!", "troll weapon==bow", "troll quest=one_boot=", "troll creature=swamp_bear!"} {
		if _, err := Parse(cmd); err == nil {
			t.Errorf("accepted %s", cmd)
		}
	}
}

func TestPartyIsForEncounterSites(t *testing.T) {
	if _, err := Parse("nature_elemental party=3"); err == nil || !strings.Contains(err.Error(), "party") {
		t.Errorf("got %v", err)
	}
}
