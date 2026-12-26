package survival

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
)

// The locked decisions 7 to 13 of #670.
func TestTheNumbersAreTheOnesDecided(t *testing.T) {
	b := Built()
	p, o, r := b.Potion, b.Orb, b.Rest
	if p.Charges != 4 || len(p.More) != 2 || p.Heal != 0.35 || p.SlowHeal != 0.15 || p.Slow != 3 || p.Wait != 1 {
		t.Errorf("potion %+v", p)
	}
	if o.Chance != 0.15 || o.Elite != 0.35 || o.HurtBelow != 0.6 || o.HurtTimes != 2 || o.Reach != 2.5 || o.Heal != 0.15 || o.Lasts != 30 || o.Notch != [2]int{2, 3} {
		t.Errorf("orb %+v", o)
	}
	if r.After != 5 || r.Share != 0.08 {
		t.Errorf("rest %+v", r)
	}
}

func TestChargesComeFromDeeds(t *testing.T) {
	for _, c := range []struct {
		d    dungeon.Deeds
		want int
	}{
		{dungeon.Deeds{}, 4},
		{dungeon.Deeds{Cleared: []string{"root_cellar"}}, 5},
		{dungeon.Deeds{Cleared: []string{"a", "b", "c", "end"}}, 5},
		{dungeon.Deeds{Cleared: []string{"a", "b", "c", "end"}, Hearth: 1}, 6},
	} {
		if got := Built().Potion.Most(c.d); got != c.want {
			t.Errorf("%+v: %d charges, want %d", c.d, got, c.want)
		}
	}
}

func TestPassed(t *testing.T) {
	for _, c := range [][3]int{{100, 100, 0}, {76, 100, 0}, {75, 100, 1}, {51, 100, 1}, {40, 100, 2}, {25, 100, 3}, {0, 100, 3}} {
		if got := Passed(c[0], c[1]); got != c[2] {
			t.Errorf("%d of %d: %d notches, want %d", c[0], c[1], got, c[2])
		}
	}
}

func TestABadFileIsRefused(t *testing.T) {
	b, err := data.World.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][3]string{
		{`"charges": 4`, `"charges": 7`, "potion.more"},
		{`"heal": 0.35`, `"heal": 35`, "potion.heal"},
		{`{"dungeons": 1}`, `{}`, "potion.more[0]"},
		{`{"hearth": 1}`, `{"hearth": 2}`, "potion.more[1]"},
		{`"chance": 0.15`, `"chance": 0.5`, "orb.elite_chance"},
		{`"most_live": 12`, `"most_live": 5`, "orb.most_live"},
		{`"after_s": 5`, `"after_s": 0`, "rest.after_s"},
		{`"rest": {`, `"rest": {"x": 1, `, "x"},
	} {
		s := strings.Replace(string(b), c[0], c[1], 1)
		if s == string(b) {
			t.Fatalf("%q is not in the file", c[0])
		}
		if _, err := Read(File, []byte(s)); err == nil || !strings.Contains(err.Error(), c[2]) {
			t.Errorf("%s: %v, want an error of %s", c[1], err, c[2])
		}
	}
}
