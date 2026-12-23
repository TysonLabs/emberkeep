package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The quests of a data folder are checked with the game's reader, each file
// and against each other (#461).
func TestTheQuestsAreChecked(t *testing.T) {
	dir := t.TempDir()
	to := filepath.Join(dir, "quests")
	if err := os.Mkdir(to, 0o755); err != nil {
		t.Fatal(err)
	}
	from := filepath.Join("..", "..", "internal", "quest", "testdata", "quests")
	for _, name := range []string{"cast.json", "late_book.json", "every_kind.json"} {
		b, err := os.ReadFile(filepath.Join(from, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(to, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if v := validate(dir); len(v.problems) != 0 || len(v.unchecked) != 0 || v.checked != 3 {
		t.Fatalf("the samples: %+v", v)
	}
	path := filepath.Join(to, "late_book.json")
	b, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), `"giver": "librarian"`, `"giver": "baker"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := validate(dir); len(v.problems) != 1 || !strings.Contains(v.problems[0], `"baker" is not in the cast`) {
		t.Errorf("a giver nobody knows: %q", v.problems)
	}
}
