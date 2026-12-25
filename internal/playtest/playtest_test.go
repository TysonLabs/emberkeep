package playtest

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

func TestTheGamesScenesRead(t *testing.T) {
	t.Parallel()
	all, err := Built()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("no scenes")
	}
	for _, s := range all {
		b, err := s.JSON()
		if err != nil {
			t.Fatal(err)
		}
		again, err := Read(s.ID, b)
		if err != nil || !reflect.DeepEqual(again, s) {
			t.Errorf("%s does not come back as it was: %v", s.ID, err)
		}
		for level := 1; level <= 10; level++ {
			at := s.AtLevel(level).WithWeaponInTest("bow")
			if err := at.Check(); err != nil {
				t.Errorf("%s at level %d with a bow: %v", s.ID, level, err)
			}
		}
	}
}

// WithWeaponInTest is WithWeapon on a value.
func (s Scene) WithWeaponInTest(id string) Scene { return s.WithWeapon(id) }

func TestABadSceneIsRefused(t *testing.T) {
	t.Parallel()
	good, err := data.Playtest.ReadFile("playtest/crystal_troll.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ was, is, want string }{
		{`"level": 6`, `"level": 11`, "level 11"},
		{`"level": 6`, `"level": 6, "levle": 1`, "levle"},
		{`{"id": "bow"}`, `{"id": "bwo"}`, `"bwo"`},
		{`{"id": "bow"}`, `{"id": "bow", "twists": [3]}`, "no choice 3"},
		{`{"id": "bow"}`, `{"id": "bow", "level": 1, "twists": [1]}`, "open at level"},
		{`{"id": "bow"}`, `{"id": "bow", "mastery": 1}`, "mastery is open"},
		{`{"id": "bow"}`, `{"id": "bow", "bar": [8]}`, "bar"},
		{`"goblin_crags"`, `"goblin_craggs"`, "no zone"},
		{`"arena"`, `"arenas"`, "arenas"},
		{`"zone": "goblin_crags", "site": "arena"`, `"spot": "moon"`, "moon"},
		{`"hour": 11`, `"hour": 24`, "hour"},
		{`"hour": 11`, `"party": 5`, "party"},
		{`"hour": 11`, `"home_stage": 5`, "home_stage"},
		{`"hour": 11`, `"quest": "none_such"`, "none_such"},
		{`"hour": 11`, `"step": "2"`, "of no quest"},
		{`"hour": 11`, `"essence": -1`, "essence"},
		{`"hour": 11`, `"materials": {"gold": 1}`, "gold"},
		{`"hour": 11`, `"creatures": [{"id": "dodo"}]`, "dodo"},
		{`"hour": 11`, `"creatures": [{"id": "crystal_troll_boss", "count": 21}]`, "20 at most"},
		{`"hour": 11`, `"gear": [{"slot": "head", "quality": "rare", "line": "melee"}]`, "rare"},
		{`"hour": 11`, `"gear": [{"slot": "head", "quality": "common", "line": "melee", "gild": 1}]`, "gild"},
		{`"hour": 11`, `"gear": [{"slot": "head", "quality": "common", "line": "melee"}, {"slot": "head", "quality": "common", "line": "cloth"}]`, "two pieces"},
		{`"hour": 11`, `"gear": [{"slot": "weapon", "quality": "common", "weapon": "spear"}]`, "spear"},
	} {
		b := bytes.Replace(good, []byte(c.was), []byte(c.is), 1)
		if bytes.Equal(b, good) {
			t.Fatalf("the file has no %s", c.was)
		}
		if _, err := Read("x", b); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s for %s: %v; want it refused with %q", c.is, c.was, err, c.want)
		}
	}
}

func TestTheListsAreWhatASceneAccepts(t *testing.T) {
	t.Parallel()
	troll, err := Find("crystal_troll")
	if err != nil {
		t.Fatal(err)
	}
	bosses := 0
	for _, k := range Creatures() {
		s := troll.Clone()
		s.Creatures = []Creature{{ID: k.ID, Level: k.Levels[0]}}
		if err := s.Check(); err != nil {
			t.Error(err)
		}
		if k.Boss {
			bosses++
		}
	}
	if bosses == 0 {
		t.Error("no boss among the creatures")
	}
	for _, w := range Places() {
		s := troll.Clone()
		s.Place = w.Place("", 0)
		if err := s.Check(); err != nil {
			t.Error(err)
		}
	}
}
