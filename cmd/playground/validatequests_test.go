package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The quests of a data folder are checked with the game's reader, each file
// and against each other (#461), and as a whole set (#465).
func TestTheQuestsAreChecked(t *testing.T) {
	dir := t.TempDir()
	to := filepath.Join(dir, "quests")
	if err := os.Mkdir(to, 0o755); err != nil {
		t.Fatal(err)
	}
	from := filepath.Join("..", "..", "internal", "questcheck", "testdata", "quests")
	for _, name := range []string{"cast.json", "big_spoon.json"} {
		b, err := os.ReadFile(filepath.Join(from, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(to, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if v := validate(dir); len(v.problems) != 0 || len(v.unchecked) != 0 || v.checked != 2 || len(v.advice) != 0 {
		t.Fatalf("the samples: %+v", v)
	}
	path := filepath.Join(to, "big_spoon.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, from, to, problem, advice string }{
		{"a giver nobody knows", `"giver": "cook"`, `"giver": "baker"`, `"baker" is not in the cast`, ""},
		{"a talk that nobody opens", `"kind": "use", "objective": "Ring the soup bell.", "icon": "bell", "after": "lunch",`, `"kind": "use", "objective": "Ring the soup bell.", "icon": "bell",`, `big_spoon.json: talks[5]: nothing opens the talk "lunch"`, ""},
		{"a hard word", `Ring the soup bell.`, `Activate the soup bell.`, "", "steps[3].objective"},
	} {
		if !strings.Contains(string(b), c.from) {
			t.Fatalf("%s: the sample has no %s", c.name, c.from)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(b), c.from, c.to, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		v := validate(dir)
		one := func(l []string, want string) bool {
			return want == "" && len(l) == 0 || want != "" && len(l) == 1 && strings.Contains(l[0], want)
		}
		if !one(v.problems, c.problem) || !one(v.advice, c.advice) {
			t.Errorf("%s: problems %q, advice %q", c.name, v.problems, v.advice)
		}
	}
	// A step in a set piece that has no file (#462).
	in := strings.Replace(string(b), `"objective": "Ring the soup bell.",`, `"in": "attic", "objective": "Ring the soup bell.",`, 1)
	if err := os.WriteFile(path, []byte(in), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := validate(dir); !strings.Contains(strings.Join(v.problems, "\n"), "there is no scene scenes/attic.json") {
		t.Errorf("a set piece with no file: %q", v.problems)
	}
}

// The looks of the quests' things are read, and a piece that is nowhere is a
// problem.
func TestValidateReadsTheLooksOfThings(t *testing.T) {
	dir := t.TempDir()
	to := filepath.Join(dir, "questprops")
	if err := os.MkdirAll(to, 0o755); err != nil {
		t.Fatal(err)
	}
	for piece, want := range map[string]int{"lesson_twig": 0, "no_such_piece": 1} {
		text := `{"$schema_version": 1, "models": {"twig": {"here": [{"piece": "` + piece + `"}]}}}`
		if err := os.WriteFile(filepath.Join(to, "x.json"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		v := validate(dir)
		if len(v.problems) != want || len(v.unchecked) != 0 {
			t.Errorf("%s: problems %q, unchecked %q", piece, v.problems, v.unchecked)
		}
	}
}
