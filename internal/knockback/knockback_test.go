package knockback

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

func TestTheBuiltInFile(t *testing.T) {
	n := Built()
	if n.Poise.On {
		t.Error("poise is on: the games do not show a stagger yet (#639)")
	}
	if !strings.Contains(n.Note, "PLACEHOLDERS") {
		t.Error("the file does not say that its numbers are placeholders")
	}
}

func TestAMistakeIsRefused(t *testing.T) {
	b, err := data.Knockback.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ old, new, says string }{
		{`"window_s": 2.2`, `"window_s": 3`, "poise.window_s 3: want 1.8 to 2.5"},
		{`"harm_factor": 1.25`, `"harm_factor": 0.5`, "poise.harm_factor"},
		{`"immune_s": 8`, `"immune_s": 0`, "poise.immune_s"},
		{`"refills_after_s": 10`, `"refills_after_s": 0`, "poise.refills_after_s"},
		{`"basic_rest_s": 1`, `"basic_rest_s": 0`, "basic_rest_s"},
		{`"great_axe": {"push_blocks": 0`, `"great_axe": {"push_blocks": 3`, "weapons.great_axe.push_blocks"},
		{`"poise": 14`, `"poise": -1`, "weapons.great_axe.poise"},
		{`"great_axe"`, `"grate_axe"`, `no "great_axe"`},
		{`"spear": {`, `"spoon": {"push_blocks": 0, "poise": 0}, "spear": {`, `"spoon" is no weapon type`},
		{`"boss": {"resists": 1,`, `"boss": {"resists": 0.5,`, "ranks.boss.resists 0.5: want 0.9 to 1"},
		{`"crag_troll"`, `"crag_trol"`, `"crag_trol" is no creature`},
		{`"swamp_bear": {"resists": 0.75`, `"swamp_bear": {"resists": 1.5`, "creatures.swamp_bear.resists"},
		{`"on": false, `, ``, `no "on"`},
	} {
		if strings.Count(string(b), c.old) != 1 {
			t.Fatalf("%s is not once in the file", c.old)
		}
		if _, err := Read(File, []byte(strings.Replace(string(b), c.old, c.new, 1))); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want %q", c.new, err, c.says)
		}
	}
}
