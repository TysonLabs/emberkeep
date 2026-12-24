package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/server"
)

func quiet(string, ...any) {}

func TestOpeningAWorld(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "worlds", "ours")
	// A folder with no world: a new one is made, with the seed asked for.
	s, path, err := open(dir, 7, 1, quiet)
	if err != nil {
		t.Fatal(err)
	}
	if s.Land().Seed != 7 || s.Capacity() != 1 || filepath.Base(path) != worldFile {
		t.Fatalf("a new world: seed %d, capacity %d, at %s", s.Land().Seed, s.Capacity(), path)
	}
	if err := s.Snapshot().SaveFile(path); err != nil {
		t.Fatal(err)
	}
	// The next start loads it, whatever seed is asked for.
	again, _, err := open(dir, 99, 0, quiet)
	if err != nil || again.Land().Seed != 7 || !again.World().Same(s.World()) {
		t.Fatalf("the second start: %v", err)
	}
	// With no seed asked for, one is picked, and it is not zero.
	if r, _, err := open(t.TempDir(), 0, 1, quiet); err != nil || r.Land().Seed == 0 {
		t.Errorf("a seed picked at random: %v", err)
	}
	if _, _, err := open(t.TempDir(), 1<<32, 1, quiet); err == nil {
		t.Error("a seed over 32 bits was allowed")
	}
	if _, _, err := open(t.TempDir(), 1, 99, quiet); err == nil {
		t.Error("a capacity of 99 was allowed")
	}

	// A world that cannot be read is never replaced by a new one.
	os.WriteFile(path, []byte("this is not a world"), 0o644)
	if _, _, err := open(dir, 7, 1, quiet); err == nil || !strings.Contains(err.Error(), ".bak") {
		t.Errorf("a damaged world: %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "this is not a world" {
		t.Error("a damaged world was written over")
	}
	// Nor is one made when only the file from the save before is there.
	os.Rename(path, path+".bak")
	if _, _, err := open(dir, 7, 1, quiet); err == nil || !strings.Contains(err.Error(), "half way") {
		t.Errorf("only a .bak file: %v", err)
	}
	if got := addresses(27400); len(got) > 0 && !strings.HasSuffix(got[0], ":27400") {
		t.Errorf("this computer's addresses: %v", got)
	}
}

// A world saved by an older Emberkeep (form 17, before the world
// was made in fine detail) is not opened and not written over: the host is told to
// start a new world, on the last line, which the launcher shows.
func TestAnOldWorldIsNotOpened(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, worldFile)
	var old bytes.Buffer
	old.WriteString("EMBERKEEP-WORLD\n")
	z := gzip.NewWriter(&old)
	for _, v := range []uint64{17, 7, 1, 0, 0} {
		z.Write(binary.AppendUvarint(nil, v))
	}
	z.Close()
	os.WriteFile(path, old.Bytes(), 0o644)
	_, _, err := open(dir, 7, 1, quiet)
	if err == nil {
		t.Fatal("an old world was opened")
	}
	lines := strings.Split(err.Error(), "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, "New world") || !strings.Contains(last, "safe") || len(last) > 200 {
		t.Errorf("the last line does not say, in 200 letters, that the world is safe and how to start a new one: %q", last)
	}
	if !strings.Contains(err.Error(), worldFile+".bak out of "+dir) {
		t.Errorf("a host with no launcher is not told what to move: %q", err)
	}
	if data, _ := os.ReadFile(path); !bytes.Equal(data, old.Bytes()) {
		t.Error("an old world was written over")
	}
}

// A world saved by a newer Emberkeep is not opened and not written over:
// the host is told to update, on the last line, which the launcher shows
// (#441).
func TestANewerWorldIsNotOpened(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, worldFile)
	var newer bytes.Buffer
	newer.WriteString("EMBERKEEP-WORLD\n")
	z := gzip.NewWriter(&newer)
	for _, v := range []uint64{server.SaveForm + 1, 7, 1, 0, 0} {
		z.Write(binary.AppendUvarint(nil, v))
	}
	z.Close()
	os.WriteFile(path, newer.Bytes(), 0o644)
	_, _, err := open(dir, 7, 1, quiet)
	if err == nil {
		t.Fatal("a newer world was opened")
	}
	lines := strings.Split(err.Error(), "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, "Update Emberkeep") {
		t.Errorf("the last line does not say to update: %q", last)
	}
	if data, _ := os.ReadFile(path); !bytes.Equal(data, newer.Bytes()) {
		t.Error("a newer world was written over")
	}
}
