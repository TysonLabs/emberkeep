package codex_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/codex"
)

func TestTheGamesCodexLoadsWhole(t *testing.T) {
	b, errs := codex.Load(data.Codex, "codex")
	for _, err := range errs {
		t.Error(err)
	}
	if len(b.Categories) == 0 {
		t.Fatal("no categories")
	}
	last := -1 << 31
	for _, c := range b.Categories {
		if c.Order < last {
			t.Errorf("%s is out of order", c.ID)
		}
		last = c.Order
		if len(c.Entries) == 0 {
			t.Errorf("%s is shown with no entries", c.ID)
		}
	}
	for _, id := range []string{"sword_and_shield", "family_melee", "training_dummy", "block_planks", "place_training_grounds"} {
		if b.Entry(id) == nil {
			t.Errorf("%s is missing", id)
		}
	}
}

func book(t *testing.T, files map[string]string) (*codex.Book, []error) {
	t.Helper()
	fsys := fstest.MapFS{}
	for name, text := range files {
		fsys["c/"+name] = &fstest.MapFile{Data: []byte(text)}
	}
	return codex.Load(fsys, "c")
}

const good = `{"$schema_version":1,"category":{"id":"weapons","name":"Weapons","order":1},"entries":[
 {"id":"bow","name":"Bow","body":"Long shots.","chips":["Ranged"],"unlock":{"type":"hold_weapon","target":"bow"},"order":2},
 {"id":"axe","name":"Axe","body":"Heavy blows.","unlock":{"type":"hold_weapon","target":"axe"},"see_also":["bow"],"order":1},
 {"id":"fist","name":"Fist","body":"Always there.","unlock":{"type":"start"},"order":3}]}`

func TestABadEntryIsLeftOutAndSaid(t *testing.T) {
	b, errs := book(t, map[string]string{
		"a.json": good,
		"b.json": `{"$schema_version":1,"category":{"id":"places","name":"Places","order":2},"entries":[
			{"id":"bow","name":"Bow again","body":"x","unlock":{"type":"start"}},
			{"id":"cave","name":"Cave","body":"x","unlock":{"type":"dig_hole","target":"cave"}},
			{"id":"hill","name":"Hill","body":"x","unlock":{"type":"enter_place","target":"hill"},"see_also":["nowhere"]},
			{"id":"vale","name":"Vale","body":"x","unlock":{"type":"enter_place","target":"vale"},"see_also":["hill"]},
			{"id":"Bad Id","name":"Bad","body":"x","unlock":{"type":"start"}},
			{"id":"nameless","body":"x","unlock":{"type":"start"}},
			{"id":"aimless","name":"Aimless","body":"x","unlock":{"type":"enter_place"}}]}`,
		"c.json": `{"$schema_version":2,"category":{"id":"seasons","name":"Seasons"},"entries":[]}`,
		"d.json": `{not json`,
		"e.json": `{"$schema_version":1,"category":{"id":"empty","name":"Empty"},"entries":[]}`,
	})
	// bow twice, the unknown unlock, hill, vale (which pointed at hill),
	// the bad id, the nameless, the aimless, the version and the broken file.
	if len(errs) != 9 {
		t.Errorf("%d errors, want 9:", len(errs))
		for _, err := range errs {
			t.Log(err)
		}
	}
	if len(b.Categories) != 1 || b.Categories[0].ID != "weapons" {
		t.Fatalf("categories shown: %v", b.Categories)
	}
	var ids []string
	for _, e := range b.Categories[0].Entries {
		ids = append(ids, e.ID)
	}
	if strings.Join(ids, " ") != "axe bow fist" {
		t.Errorf("weapons in order: %v", ids)
	}
	if b.Entry("bow").Name != "Bow" || b.Entry("hill") != nil || b.Entry("vale") != nil {
		t.Error("a bad entry took the place of a good one, or stayed")
	}
}

func TestEntriesAreFoundByMeetingThem(t *testing.T) {
	b, _ := book(t, map[string]string{"a.json": good})
	f := codex.Found{}
	if got := b.Begin(f); len(got) != 1 || got[0].ID != "fist" {
		t.Errorf("found at the start: %v", got)
	}
	if got := b.Meet(f, codex.HoldWeapon, "bow"); len(got) != 1 || got[0].ID != "bow" {
		t.Errorf("holding a bow found %v", got)
	}
	if got := b.Meet(f, codex.HoldWeapon, "bow"); len(got) != 0 {
		t.Error("a bow was found twice")
	}
	if got := b.Meet(f, codex.EnterPlace, "axe"); len(got) != 0 {
		t.Error("the wrong kind of meeting found an entry")
	}
	if n, all := b.Categories[0].Count(f); n != 2 || all != 3 {
		t.Errorf("count %d of %d", n, all)
	}
}

func TestSearchNeverFindsALockedEntry(t *testing.T) {
	b, _ := book(t, map[string]string{"a.json": good})
	f := codex.Found{}
	b.Meet(f, codex.HoldWeapon, "bow")
	if got := b.Search(f, "AXE"); len(got) != 0 {
		t.Error("search found the locked axe")
	}
	if got := b.Search(f, "heavy"); len(got) != 0 {
		t.Error("search found the locked axe by its words")
	}
	if got := b.Search(f, "ranged"); len(got) != 1 || got[0].ID != "bow" {
		t.Errorf("searching a chip found %v", got)
	}
	if got := b.Search(f, "  LONG "); len(got) != 1 {
		t.Errorf("search minded capitals or spaces: %v", got)
	}
	if b.Search(f, "") != nil {
		t.Error("empty text found something")
	}
}
