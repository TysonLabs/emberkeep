package zones

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

func load(b []byte) (*Set, []error) { return Load(fstest.MapFS{zonefile.Name: {Data: b}}) }

// zone is a good zone with these hexes, as JSON. n makes its id and tint.
func zone(n int, hexes string) string {
	return fmt.Sprintf(`{"id": "z%d", "season": "spring", "name": "Zone", "hexes": %s, "levels": [1, 3], "tint": "#00%02xff", "icon": "leaf", "quests": [], "dungeon": "", "secrets": []}`, n, hexes, n)
}

func file(zones ...string) []byte {
	return []byte(`{"$schema_version": 1, "zones": [` + strings.Join(zones, ", ") + `]}`)
}

func TestTheShippedZones(t *testing.T) {
	var got []string
	for _, z := range Built().All() {
		got = append(got, z.Name+" "+z.Band()+" "+z.Dungeon)
		if z.Placed() || z.Season != "spring" || z.Icon == "" || z.Tint.A != 255 {
			t.Errorf("%+v", z)
		}
	}
	want := []string{
		"Mossy Meadowlands Lv 1–3 root_cellar",
		"Sunlit Glassgardens Lv 4–6 glasshouse",
		"The Bubbling Bog Lv 5–7 ",
		"Whispering Hollows Lv 7–9 old_tree_hollow",
		"The Elemental's Terrace Lv 9–10 elementals_garden",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestNoFileAndNoSetAreEmpty(t *testing.T) {
	s, errs := Load(fstest.MapFS{})
	if s == nil || len(errs) > 0 {
		t.Fatalf("no file: %v, %v", s, errs)
	}
	for _, s := range []*Set{s, nil, {}} {
		if _, ok := s.At(hexgrid.Hex{}); ok || len(s.All()) > 0 || len(s.Borders(Zone{})) > 0 {
			t.Errorf("%v is not empty", s)
		}
	}
}

func TestAWindowsFileReads(t *testing.T) {
	b, err := data.World.ReadFile(zonefile.Name)
	if err != nil {
		t.Fatal(err)
	}
	s, errs := load(bytes.ReplaceAll(b, []byte("\n"), []byte("\r\n")))
	if len(errs) > 0 || len(s.All()) != len(Built().All()) {
		t.Errorf("%d zones, %v", len(s.All()), errs)
	}
}

func TestAPlacedZoneHasItsHexesAndItsBorders(t *testing.T) {
	a, b := hexgrid.Hex{Q: 1, R: 3}, hexgrid.Hex{Q: 1, R: 4}
	s, errs := load(file(zone(1, "[]"), zone(2, "[[1, 3], [1, 4]]")))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	z, ok := s.At(b)
	if !ok || z.ID != "z2" || !z.Placed() {
		t.Fatalf("at %v: %+v, %v", b, z, ok)
	}
	if _, ok := s.At(hexgrid.Hex{Q: 2, R: 3}); ok {
		t.Error("a hex of no zone is in one")
	}
	edges := s.Borders(z)
	seen := map[[2]hexgrid.Hex]bool{}
	for _, e := range edges {
		near := e[0].Neighbours()
		if e[0] != a && e[0] != b || e[1] == a || e[1] == b || !slices.Contains(near[:], e[1]) || seen[e] {
			t.Errorf("edge %v", e)
		}
		seen[e] = true
	}
	if len(edges) != 10 {
		t.Errorf("%d outer edges, want 10", len(edges))
	}
}

func TestABandOfOneLevel(t *testing.T) {
	if got := (Zone{MinLevel: 10, MaxLevel: 10}).Band(); got != "Lv 10" {
		t.Error(got)
	}
}

func TestMistakesAreRefused(t *testing.T) {
	swap := func(from, to string) []byte {
		z := zone(1, "[]")
		if !strings.Contains(z, from) {
			t.Fatalf("%s is not in the zone", from)
		}
		return file(strings.Replace(z, from, to, 1))
	}
	for name, c := range map[string]struct {
		file []byte
		want string
	}{
		"a hex in two zones":  {file(zone(1, "[[0, 4]]"), zone(2, "[[0, 4]]")), "hex [0, 4] is already in z1"},
		"a hex twice":         {file(zone(1, "[[0, 4], [0, 4]]")), "hex [0, 4] is already in z1"},
		"a hex past the land": {file(zone(1, "[[0, 6]]")), "hex [0, 6] is outside"},
		"four hexes":          {file(zone(1, "[[0, 1], [0, 2], [0, 3], [0, 4]]")), "has 4 hexes"},
		"no hexes field":      {swap(`"hexes": [], `, ``), `no "hexes"`},
		"the same id":         {file(zone(1, "[]"), strings.Replace(zone(2, "[]"), "z2", "z1", 1)), "id: another zone has it"},
		"a bad id":            {swap(`"z1"`, `"Z 1"`), "id"},
		"no levels":           {swap(`"levels": [1, 3], `, ``), `no "levels"`},
		"one level":           {swap(`[1, 3]`, `[1]`), "levels"},
		"level 0":             {swap(`[1, 3]`, `[0, 3]`), "levels [0, 3]"},
		"levels turned round": {swap(`[1, 3]`, `[3, 1]`), "levels [3, 1]"},
		"past the last level": {swap(`[1, 3]`, `[1, 11]`), "levels [1, 11]"},
		"no name":             {swap(`"Zone"`, `""`), "name is empty"},
		"not a colour":        {swap(`"#0001ff"`, `"blue"`), "want #rrggbb"},
		"danger orange":       {swap(`"#0001ff"`, `"#FF8A24"`), "danger"},
		"orange":              {swap(`"#0001ff"`, `"#ffa500"`), "danger"},
		"red":                 {swap(`"#0001ff"`, `"#c8202c"`), "danger"},
		"the same tint":       {file(zone(1, "[]"), strings.Replace(zone(2, "[]"), "#0002ff", "#0001FF", 1)), "z1 has it"},
		"an unknown field":    {swap(`"icon"`, `"icons"`), "icons"},
		"another version":     {bytes.Replace(file(), []byte("1"), []byte("2"), 1), "$schema_version 2"},
	} {
		s, errs := load(c.file)
		if len(errs) != 1 || !strings.HasPrefix(errs[0].Error(), zonefile.Name+": ") || !strings.Contains(errs[0].Error(), c.want) {
			t.Errorf("%s: got %v, want one error with %q", name, errs, c.want)
		}
		if s == nil || len(s.All()) > 0 {
			t.Errorf("%s: the set is %v, want an empty one", name, s)
		}
	}
}

// The file's reader has the world's land as numbers of its own, as a tool
// may not reach worldgen: they are the same land.
func TestTheLandIsTheWorlds(t *testing.T) {
	full := worldgen.New(0, worldgen.MaxPlayers)
	for q := -9; q <= 9; q++ {
		for r := -9; r <= 9; r++ {
			want := full.Kind(hexgrid.Hex{Q: q, R: r}) != worldgen.Beyond
			if got := zonefile.InLand(q, r); got != want {
				t.Errorf("[%d, %d] is land: %v, want %v", q, r, got, want)
			}
		}
	}
}
