package codex_test

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/codex"
)

// A mix or an Echo that says too little is left out, and why is said.
func TestAHintThatSaysTooLittle(t *testing.T) {
	entry := func(rest string) string {
		return `{"$schema_version":1,"category":{"id":"mixes","name":"Mixes"},"entries":[{"id":"soup","name":"Soup","body":"Stir.",` + rest + `}]}`
	}
	const mix = `"mix":{"first":{"weapon":"pot","skills":["boil"]},"second":{"weapon":"spoon","skills":["basic"]}}`
	for name, c := range map[string]struct{ rest, says string }{
		"whole":           {mix + `,"unlock":{"type":"find_mix","target":"soup"},"locked_hint":"What is hot?"`, ""},
		"an Echo":         {`"echo":{"creature":"newt"},"unlock":{"type":"learn_echo","target":"soup"},"locked_hint":"Hop."`, ""},
		"no riddle":       {mix + `,"unlock":{"type":"find_mix","target":"soup"}`, "riddle"},
		"another target":  {mix + `,"unlock":{"type":"find_mix","target":"stew"},"locked_hint":"x"`, "own id"},
		"no halves":       {`"unlock":{"type":"find_mix","target":"soup"},"locked_hint":"x"`, "mix"},
		"found by itself": {mix + `,"unlock":{"type":"start"},"locked_hint":"x"`, "mix"},
		"no skills":       {`"mix":{"first":{"weapon":"pot","skills":["boil"]},"second":{"weapon":"spoon"}},"unlock":{"type":"find_mix","target":"soup"},"locked_hint":"x"`, "skills"},
		"no creature":     {`"echo":{},"unlock":{"type":"learn_echo","target":"soup"},"locked_hint":"x"`, "creature"},
	} {
		b, errs := book(t, map[string]string{"a.json": entry(c.rest)})
		if c.says == "" {
			if len(errs) > 0 || b.Entry("soup") == nil || !b.Entry("soup").Hinted() {
				t.Errorf("%s: %v", name, errs)
			}
			continue
		}
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), c.says) {
			t.Errorf("%s: %v, want %q", name, errs, c.says)
		}
	}
}

func TestDropLeavesOutEntriesAndEmptyCategories(t *testing.T) {
	b, _ := book(t, map[string]string{"a.json": good})
	b.Drop(func(e *codex.Entry) bool { return e.ID == "bow" })
	if b.Entry("bow") != nil || len(b.Categories[0].Entries) != 2 || b.Entry("fist").Index() != 1 {
		t.Error("the bow is not left out")
	}
	b.Drop(func(*codex.Entry) bool { return true })
	if len(b.Categories) != 0 {
		t.Error("an empty category is shown")
	}
}

// A name as long as the game allows must not make a record that does not
// read: that would stop the world from loading.
func TestALongNameStillReads(t *testing.T) {
	f, _ := codex.Firsts{}.With("soup", strings.Repeat("ö", 24)+", with "+strings.Repeat("ö", 24))
	got, _, err := codex.ReadFirsts(f.Append(nil))
	if err != nil || len(got) != 1 || !strings.HasPrefix(got[0].Who, strings.Repeat("ö", 24)) {
		t.Errorf("read %v, %v", got, err)
	}
}
