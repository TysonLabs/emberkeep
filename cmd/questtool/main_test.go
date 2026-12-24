package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheTool(t *testing.T) {
	sample := filepath.Join("..", "..", "internal", "questcheck", "testdata")
	out := filepath.Join(t.TempDir(), "map.svg")
	bad := t.TempDir()
	if err := os.Mkdir(filepath.Join(bad, "quests"), 0o755); err != nil {
		t.Fatal(err)
	}
	copyWith := func(name, from, to string) {
		b, err := os.ReadFile(filepath.Join(sample, "quests", name))
		if err == nil {
			err = os.WriteFile(filepath.Join(bad, "quests", name), bytes.Replace(b, []byte(from), []byte(to), 1), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	copyWith("cast.json", "", "")
	copyWith("big_spoon.json", `"after": "lunch",`, "")
	lost := t.TempDir() // a step in a set piece that has no file (#462)
	if err := os.CopyFS(lost, os.DirFS(sample)); err != nil {
		t.Fatal(err)
	}
	spoon := filepath.Join(lost, "quests", "big_spoon.json")
	b, err := os.ReadFile(spoon)
	if err == nil {
		b = bytes.Replace(b, []byte(`"objective":`), []byte(`"in": "attic", "objective":`), 1)
		err = os.WriteFile(spoon, b, 0o644)
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{nil, 2, "usage"},
		{[]string{"dance"}, 2, "usage"},
		{[]string{"map"}, 2, "usage"},
		{[]string{"check", "-quick"}, 0, "OK: the built-in quests"},
		{[]string{"check", "-quick", "-data", sample}, 0, "1 quests, 0 things to look at"},
		{[]string{"check", "-quick", "-data", bad}, 1, `problem: quests/big_spoon.json: talks[5]: nothing opens the talk "lunch"`},
		{[]string{"check", "-quick", "-data", lost}, 1, "there is no scene scenes/attic.json"},
		{[]string{"check", "-quick", "-data", t.TempDir()}, 1, "problem: quests: no cast.json"},
		{[]string{"map", "-data", sample, "-out", out}, 0, "1 quests"},
	} {
		var b bytes.Buffer
		if code := run(c.args, &b, &b); code != c.code || !strings.Contains(b.String(), c.want) {
			t.Errorf("questtool %v: code %d, want %d, and it said:\n%s", c.args, code, c.code, b.String())
		}
	}
	if b, err := os.ReadFile(out); err != nil || !bytes.HasPrefix(b, []byte("<svg")) {
		t.Errorf("the map: %v", err)
	}
}
