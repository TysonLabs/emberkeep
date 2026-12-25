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
