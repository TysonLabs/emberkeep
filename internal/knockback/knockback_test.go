package knockback

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

func TestTheBuiltInFile(t *testing.T) {
	n := Built()
	if !n.Poise.On {
		t.Error("poise is off")
	}
	if !strings.Contains(n.Note, "FIRST GUESSES") {
		t.Error("the file does not say that its numbers are first guesses")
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
		{`"parry_share": 0.34`, `"parry_share": 1.5`, "poise.parry_share"},
		{`"timed_poise": 100`, `"timed_poise": -1`, "ranks.end_boss.timed_poise"},
		{`"basic_rest_s": 1`, `"basic_rest_s": 0`, "basic_rest_s"},
		{`"great_axe": {"push_blocks": 0`, `"great_axe": {"push_blocks": 3`, "weapons.great_axe.push_blocks"},
		{`"poise": 22`, `"poise": -1`, "weapons.great_axe.poise"},
		{`"big_chop": 12`, `"big_chop": -1`, "weapons.great_axe.heavy.big_chop"},
		{`"big_chop"`, `"big_chip"`, `it has no "big_chip"`},
		{`"spear": {"push_blocks": 0, "poise": 15, "heavy": {`, `"spear": {"push_blocks": 0, "poise": 15, "heavy": {"shield_slam": 1, `, `it has no "shield_slam"`},
		{`"great_axe"`, `"grate_axe"`, `no "great_axe"`},
		{`"spear": {`, `"spoon": {"push_blocks": 0, "poise": 0}, "spear": {`, `"spoon" is no weapon type`},
		{`"boss": {"resists": 1,`, `"boss": {"resists": 0.5,`, "ranks.boss.resists 0.5: want 0.9 to 1"},
		{`"crag_troll"`, `"crag_trol"`, `"crag_trol" is no creature`},
		{`"swamp_bear": {"resists": 0.75`, `"swamp_bear": {"resists": 1.5`, "creatures.swamp_bear.resists"},
		{`"on": true, `, ``, `no "on"`},
	} {
		if strings.Count(string(b), c.old) != 1 {
			t.Fatalf("%s is not once in the file", c.old)
		}
		if _, err := Read(File, []byte(strings.Replace(string(b), c.old, c.new, 1))); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want %q", c.new, err, c.says)
		}
	}
}
