package combos

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

// The file in the program is read, every boss has a combo with a delayed blow
// (the Drowned Gardener's gaps are its own), and starts with a single one.
func TestTheBuiltMoves(t *testing.T) {
	t.Parallel()
	if n := len(Built().Bosses); n != 12 {
		t.Errorf("%d bosses have moves, want 12", n)
	}
	for _, b := range Built().Bosses {
		late := false
		for _, half := range []bool{false, true} {
			for _, m := range b.Moves(half) {
				for _, s := range m.Steps {
					late = late || s.Delay > 0 || s.Gaps
				}
			}
		}
		if !late {
			t.Errorf("%s has no delayed blow", b.Creature)
		}
	}
}

// A file that breaks a rule of the combos is refused.
func TestReadRefuses(t *testing.T) {
	t.Parallel()
	raw, err := data.World.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ old, new, want string }{
		{`"rest_s": 3.2`, `"rest_s": 1.1`, "rest_s"},
		{`"roar_s": 1.5`, `"roar_s": 0.5`, "roar_s"},
		{`"delay_s": 0.5`, `"delay_s": 2`, "delay_s"},
		{`"after_s": 0.4`, `"after_s": 9`, "after_s"},
		{`"harm": 0.45`, `"harm": 2`, "harm"},
		{`"attack": 29`, `"attack": 9999`, "9999"},
		{`"attack": 29`, `"attack": 42`, "not one of its attacks"},
		{`"creature": "swamp_bear"`, `"creature": "swamp_beer"`, "swamp_beer"},
		{`"aim": true`, `"aims": true`, "aims"},
		{`"creature": "swamp_bear"`, `"creature": "mossy_ruin_golem"`, "once"},
	} {
		s := strings.Replace(string(raw), c.old, c.new, 1)
		if s == string(raw) {
			t.Fatalf("%s is not in the file", c.old)
		}
		if _, err := Read(File, []byte(s)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error that names %s", c.new, err, c.want)
		}
	}
}
