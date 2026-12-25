package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"list", "troll"}, &out); err != nil || !strings.Contains(out.String(), "crystal_troll (troll)") {
		t.Errorf("list gave %v:\n%s", err, &out)
	}
	out.Reset()
	// make gives all the words as one.
	if err := run([]string{"-print", "troll level=4 weapon=bow"}, &out); err != nil || !strings.Contains(out.String(), `"level": 4`) {
		t.Errorf("-print gave %v:\n%s", err, &out)
	}
	if err := run([]string{"list", "trol1"}, &out); err == nil || !strings.Contains(err.Error(), "troll") {
		t.Errorf("a wrong word gave %v", err)
	}
	// page is a word of its own, with its own flags (#622).
	page, kept := filepath.Join(t.TempDir(), "p.html"), t.TempDir()
	line := `{"event":"start","at":"2026-01-02T03:04:05Z","t":0,"seed":1}` + "\n"
	if err := os.WriteFile(filepath.Join(kept, "journal.jsonl"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"page", "-days", "0", "-o", page, kept}, &out); err != nil {
		t.Errorf("page gave %v", err)
	}
	if _, err := os.Stat(page); err != nil {
		t.Error(err)
	}
}
