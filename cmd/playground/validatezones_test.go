package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// The zones (#549) are checked: each mistake names the file and the zone,
// and each has its own line. The quests and dungeons they name are the
// folder's, or the game's when the folder has none.
func TestTheZonesFileIsChecked(t *testing.T) {
	const name = "world/zones.json"
	good := shipped(t, name)
	swap := func(b []byte, from, to string) []byte {
		t.Helper()
		out := bytes.Replace(b, []byte(from), []byte(to), 1)
		if bytes.Equal(out, b) {
			t.Fatalf("%s is not in the file", from)
		}
		return out
	}
	linked := swap(good, `"quests": []`, `"quests": ["small_fire"]`)
	for what, c := range map[string]struct {
		files map[string][]byte
		want  []string // one for each problem, in order
	}{
		"as shipped":          {map[string][]byte{name: good}, nil},
		"a quest of the game": {map[string][]byte{name: linked}, nil},
		"an unknown quest":    {map[string][]byte{name: swap(good, `"quests": []`, `"quests": ["wake_the_hearth"]`)}, []string{`(mossy_meadowlands): there is no quest "wake_the_hearth"`}},
		"an unknown dungeon":  {map[string][]byte{name: swap(good, `"root_cellar"`, `"cellar"`)}, []string{`(mossy_meadowlands): there is no dungeon "cellar"`}},
		"two mistakes":        {map[string][]byte{name: swap(swap(good, `[1, 3]`, `[3, 1]`), `"hexes": []`, `"hexes": [[0, 9]]`)}, []string{"levels [3, 1]", "hex [0, 9]"}},
		"the folder's own dungeons": {map[string][]byte{name: good,
			"dungeons/spring.json": swap(shipped(t, "dungeons/spring.json"), `"id": "root_cellar"`, `"id": "wet_cellar"`)}, []string{`there is no dungeon "root_cellar"`}},
	} {
		dir := dataFolder(t, c.files)
		v := validate(dir)
		if len(v.problems) != len(c.want) || v.checked != len(c.files) {
			t.Errorf("%s: problems %q, checked %d, want %q", what, v.problems, v.checked, c.want)
			continue
		}
		for i, p := range v.problems {
			if !strings.HasPrefix(p, filepath.Join(dir, "world", "zones.json")+": zones[1] ") || !strings.Contains(p, c.want[i]) {
				t.Errorf("%s: %q, want the file and %q", what, p, c.want[i])
			}
		}
	}
}

// The encounter pockets (#567) are checked, and against the folder's zones.
func TestTheEncountersFileIsChecked(t *testing.T) {
	const name = "world/encounters.json"
	good := shipped(t, name)
	swap := func(b []byte, from, to string) []byte {
		t.Helper()
		out := bytes.Replace(b, []byte(from), []byte(to), 1)
		if bytes.Equal(out, b) {
			t.Fatalf("%s is not in the file", from)
		}
		return out
	}
	zones := shipped(t, "world/zones.json")
	for what, c := range map[string]struct {
		files map[string][]byte
		want  string
	}{
		"as shipped":          {map[string][]byte{name: good}, ""},
		"a mistake":           {map[string][]byte{name: swap(good, `"pause"`, `"stop"`)}, `on_return "stop"`},
		"a zone twice":        {map[string][]byte{name: swap(good, `"bubbling_bog"`, `"mossy_meadowlands"`)}, `"mossy_meadowlands" is there twice`},
		"the second's levels": {map[string][]byte{name: swap(good, `"levels": [3, 3]`, `"levels": [3, 4]`)}, `mossy_meadowlands: arena[1] (mossy_ruin_golem): levels [3, 4] are outside`},
		"no such zone":        {map[string][]byte{name: swap(good, `"bubbling_bog"`, `"dry_bog"`)}, `no zone "dry_bog"`},
		"the folder's zones":  {map[string][]byte{name: good, "world/zones.json": swap(zones, `"bubbling_bog"`, `"wet_bog"`)}, `no zone "bubbling_bog"`},
	} {
		v := validate(dataFolder(t, c.files))
		switch {
		case c.want == "" && len(v.problems) > 0:
			t.Errorf("%s: problems %q", what, v.problems)
		case c.want != "" && (len(v.problems) != 1 || !strings.Contains(v.problems[0], c.want) || !strings.Contains(v.problems[0], "encounters.json")):
			t.Errorf("%s: problems %q, want one of encounters.json with %q", what, v.problems, c.want)
		}
	}
}

// The Home Keep's stages (#549) are checked, and against the folder's
// dungeons.
func TestTheHomeKeepsFileIsChecked(t *testing.T) {
	const name = "world/home_keep.json"
	good, dungeons := shipped(t, name), shipped(t, "dungeons/spring.json")
	other := bytes.Replace(dungeons, []byte(`"id": "root_cellar"`), []byte(`"id": "wet_cellar"`), 1)
	for what, c := range map[string]struct {
		files map[string][]byte
		want  string
	}{
		"as shipped":         {map[string][]byte{name: good}, ""},
		"with the dungeons":  {map[string][]byte{name: good, "dungeons/spring.json": dungeons}, ""},
		"an unknown dungeon": {map[string][]byte{name: bytes.Replace(good, []byte(`"glasshouse"`), []byte(`"glass"`), 1)}, `home_keep.json: stage 2: there is no dungeon "glass"`},
		"the folder's own":   {map[string][]byte{name: good, "dungeons/spring.json": other}, `home_keep.json: stage 1: there is no dungeon "root_cellar"`},
	} {
		v := validate(dataFolder(t, c.files))
		if v.checked != len(c.files) {
			t.Errorf("%s: checked %d", what, v.checked)
		}
		switch {
		case c.want == "" && len(v.problems) > 0:
			t.Errorf("%s: problems %q", what, v.problems)
		case c.want != "" && (len(v.problems) != 1 || !strings.Contains(v.problems[0], c.want)):
			t.Errorf("%s: problems %q, want one with %q", what, v.problems, c.want)
		}
	}
}
