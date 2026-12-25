package homekeep

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
)

const (
	cellar     = "root_cellar"
	glasshouse = "glasshouse"
	hollow     = "old_tree_hollow"
)

// homeDeeds gives a keeper who has cleared these dungeons.
func homeDeeds(t *testing.T, cleared ...string) dungeon.Deeds {
	t.Helper()
	var d dungeon.Deeds
	for _, id := range cleared {
		var ok bool
		if d, ok = d.Clear(id); !ok {
			t.Fatalf("%q was not cleared", id)
		}
	}
	return d
}

func TestTheStageTheFamilyReaches(t *testing.T) {
	ember := homeDeeds(t, cellar, glasshouse, hollow)
	garden := homeDeeds(t, cellar, glasshouse, hollow, "elementals_garden")
	ember.Hearth = 1
	type keepers = []dungeon.Deeds
	for what, c := range map[string]struct {
		before  int
		keepers keepers
		want    int
	}{
		"nobody yet":        {0, nil, 0},
		"nothing done":      {0, keepers{{}}, 0},
		"the first dungeon": {0, keepers{homeDeeds(t, cellar)}, 1},
		"the second":        {1, keepers{homeDeeds(t, cellar, glasshouse)}, 2},
		"the third":         {2, keepers{homeDeeds(t, cellar, glasshouse, hollow)}, 3},
		"the garden cleared, the ember not placed": {3, keepers{garden}, 3},
		"the ember in a hearth":                    {3, keepers{{}, ember}, 4},
		"the third before the first waits":         {0, keepers{homeDeeds(t, hollow)}, 0},
		"the second is still missing":              {0, keepers{homeDeeds(t, cellar, hollow)}, 1},
		"the missing one brings two stages":        {1, keepers{homeDeeds(t, cellar, glasshouse, hollow)}, 3},
		"all at once":                              {0, keepers{ember}, 4},
		"brother and sister together":              {0, keepers{homeDeeds(t, glasshouse), homeDeeds(t, cellar)}, 2},
		"the keeper who did it has left":           {3, keepers{{}}, 3},
		"on from the stage it had":                 {2, keepers{homeDeeds(t, hollow)}, 3},
		"whole already":                            {4, keepers{ember}, 4},
	} {
		if got := Built().Reached(c.before, c.keepers); got != c.want {
			t.Errorf("%s: stage %d, want %d", what, got, c.want)
		}
	}
}

func TestWhatIsOpenAtEachStage(t *testing.T) {
	want := []string{"pips_welcome", "crafting", "sparring_ring", "quest_board", "workshop_plaza", "trophy_hall", "feast_hall", "lookout_path"}
	for stage, n := range []int{4, 4, 5, 6, 8} { // a stage keeps all that came before it
		var got []string
		for _, p := range Built().Opens(stage) {
			got = append(got, p.ID)
		}
		if !slices.Equal(got, want[:n]) {
			t.Errorf("stage %d opens %q, want %q", stage, got, want[:n])
		}
	}
	for place, want := range map[string]int{"sparring_ring": 0, "quest_board": 0, "workshop_plaza": 2, "trophy_hall": 3, "lookout_path": 4} {
		if got, ok := Built().At(place); !ok || got != want {
			t.Errorf("%s opens at %d, %v, want %d", place, got, ok, want)
		}
	}
	if _, ok := Built().At("throne_room"); ok {
		t.Error("a place that is not one was found")
	}
}

// The board is there from the start, and stage 1 only makes it better.
func TestTheBoardIsUpgraded(t *testing.T) {
	if u := Built().Stages[1].Upgrades; len(u) != 1 || u[0].ID != "quest_board" {
		t.Errorf("stage 1 upgrades %v, want the quest board", u)
	}
}

func TestAMistakeInTheFileIsRefused(t *testing.T) {
	good, err := data.World.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	for what, c := range map[string]struct{ from, to, want string }{
		"another version":       {`"$schema_version": 1`, `"$schema_version": 2`, "version"},
		"a misspelt field":      {`"changes"`, `"change"`, `unknown field "change"`},
		"a field left out":      {`"name": "First Warmth",`, ``, `stages[2]: no "name"`},
		"an unknown dungeon":    {`"root_cellar"`, `"mossy_meadowlands"`, `stage 1: there is no dungeon "mossy_meadowlands"`},
		"an unknown deed":       {`"do": "clear"`, `"do": "visit"`, `stage 1: do "visit"`},
		"the ember of a cellar": {`"do": "clear"`, `"do": "bring_ember"`, `stage 1: "bring_ember" does not go with "root_cellar"`},
		"the garden only won":   {`"do": "bring_ember"`, `"do": "clear"`, `stage 4: "clear" does not go with "elementals_garden"`},
		"a dungeon twice":       {`"glasshouse"`, `"root_cellar"`, `stage 2: an earlier stage needs "root_cellar" too`},
		"no needs":              {`"needs": {"do": "clear", "dungeon": "root_cellar"},`, ``, "stage 1: no needs"},
		"a start with needs":    {`"name": "The Ruined Keep",`, `"name": "The Ruined Keep", "needs": {"do": "clear", "dungeon": "root_cellar"},`, "stage 0 has needs"},
		"a wrong number":        {`"stage": 3`, `"stage": 2`, "stage 2 is where stage 3 must be"},
		"a stage too many":      {`"stages": [`, `"stages": [{"stage": 0, "name": "a", "changes": "b", "opens": [{"id": "c", "name": "d", "line": "e"}]},`, "6 stages: want 5"},
		"an empty name":         {`"name": "First Warmth"`, `"name": ""`, "stage 1: an empty name"},
		"a stage opens nothing": {`"opens": [
        {"id": "pips_welcome", "name": "Pip's welcome", "line": "Pip greets players here."},
        {"id": "crafting", "name": "Basic crafting", "line": "Basic crafting is open."},
        {"id": "sparring_ring", "name": "Sparring ring", "line": "The Sparring ring is open."},
        {"id": "quest_board", "name": "Bounty & \"What Next, Keeper?\" Board", "line": "The Bounty & \"What Next, Keeper?\" Board is a weathered camp post beside the Hearth."}
      ]`, `"opens": []`, "stage 0 opens and upgrades nothing"},
		"an upgrade of nothing": {`"upgrades": [
        {"id": "quest_board"`, `"upgrades": [
        {"id": "feast_hall"`, `stage 1: upgrades "feast_hall", which no earlier stage opens`},
		"an upgrade without a line": {`"line": "The camp post becomes a roofed Keep notice board, in the same place and with the same use."`, `"line": ""`, "stage 1: quest_board: an empty line"},
		"a place twice":             {`"id": "feast_hall"`, `"id": "crafting"`, `stage 4: the place "crafting" is there twice`},
		"a place's id is no id":     {`"id": "feast_hall"`, `"id": "Feast Hall"`, `stage 4: "Feast Hall" is not an id`},
		"a place without a line":    {`"line": "Pip greets players here."`, `"line": ""`, "stage 0: pips_welcome: an empty name or line"},
	} {
		b := bytes.Replace(good, []byte(c.from), []byte(c.to), 1)
		if bytes.Equal(b, good) {
			t.Fatalf("%s: %s is not in the file", what, c.from)
		}
		p, err := Read("home.json", b, dungeon.Built())
		if p != nil || err == nil || !strings.HasPrefix(err.Error(), "home.json: ") || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", what, err, c.want)
		}
	}
}
