package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

func TestValidateChecksTheSoundFiles(t *testing.T) {
	recipes, err := data.Audio.ReadFile("audio/recipes/hits.json")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"audio/recipes/hits.json": recipes}
	if v := validate(dataFolder(t, files)); len(v.problems) > 0 || v.checked != 1 || len(v.unchecked) > 0 {
		t.Errorf("a good file: %q, %d checked, not checked %q", v.problems, v.checked, v.unchecked)
	}
	files["audio/events/hits.json"] = []byte(`{"$schema_version": 1, "events": {"hits.a": {"recipe": "hits.none", "group": "effects", "variations": 1, "gain": 1, "priority": 50}}}`)
	v := validate(dataFolder(t, files))
	if len(v.problems) != 1 || !strings.Contains(v.problems[0], "hits.json: hits.a: there is no recipe") {
		t.Errorf("got %q", v.problems)
	}
}
