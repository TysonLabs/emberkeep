package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestTheWorldIsCopiedBeforeANewVersionHostsIt(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 15, 17, 30, 0, 0, time.UTC)
	// No world yet: nothing to copy.
	if name, err := backupWorld(dir, "0.1.0", at); name != "" || err != nil {
		t.Fatalf("with no world: %q, %v", name, err)
	}
	world := worldDir(dir)
	os.MkdirAll(filepath.Join(world, "old"), 0o755)
	for name, data := range map[string]string{"world.emberkeep": "the world", "world.emberkeep.bak": "the world before", "server.log": "a long log", "old/x": "not a save"} {
		os.WriteFile(filepath.Join(world, name), []byte(data), 0o600)
	}
	// A world from before the launcher kept the note: copied once.
	name, err := backupWorld(dir, "0.1.0", at)
	if err != nil || name != "world-20261215-173000-before-0.1.0" {
		t.Fatalf("the first copy: %q, %v", name, err)
	}
	copyDir := filepath.Join(backupsDir(dir), name)
	entries, _ := os.ReadDir(copyDir)
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if !reflect.DeepEqual(got, []string{"world.emberkeep", "world.emberkeep.bak"}) {
		t.Errorf("the copy holds %v", got)
	}
	if data, _ := os.ReadFile(filepath.Join(copyDir, "world.emberkeep")); string(data) != "the world" {
		t.Error("the copy is not the world")
	}
	if err := hosted(dir, "0.1.0"); err != nil {
		t.Fatal(err)
	}
	// The same version hosts again: no copy. The note is not in a copy.
	if name, err := backupWorld(dir, "0.1.0", at.Add(time.Hour)); name != "" || err != nil {
		t.Errorf("the same version again: %q, %v", name, err)
	}
	// Each new version copies; five are kept, and other things in the
	// folder are not touched.
	os.MkdirAll(filepath.Join(backupsDir(dir), "my own copy"), 0o755)
	for i, v := range []string{"0.2.0", "0.3.0", "0.4.0", "0.5.0", "0.6.0", "0.7.0"} {
		if name, err := backupWorld(dir, v, at.Add(time.Duration(i+1)*24*time.Hour)); name == "" || err != nil {
			t.Fatalf("before %s: %q, %v", v, name, err)
		}
		hosted(dir, v)
	}
	list := backups(dir)
	if len(list) != backupsKept || list[0] != "world-20261221-173000-before-0.7.0" || list[4] != "world-20261217-173000-before-0.3.0" {
		t.Errorf("the copies kept: %v", list)
	}
	if _, err := os.Stat(filepath.Join(backupsDir(dir), "my own copy")); err != nil {
		t.Error("a folder that is not a copy was removed")
	}
	if data, _ := os.ReadFile(filepath.Join(world, "world.emberkeep")); string(data) != "the world" {
		t.Error("the world itself was changed")
	}
	// What is not a version makes no folder.
	hosted(dir, "0.7.0")
	if name, err := backupWorld(dir, "../../x", at); name != "" || err == nil {
		t.Errorf("a version that is none: %q, %v", name, err)
	}
	// A copy made with a clock that went back is still kept. A second
	// copy in the same second does not write over the first, nor remove it.
	first, err := backupWorld(dir, "0.8.0", at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := backupWorld(dir, "0.8.0", at); err == nil {
		t.Error("a copy was written over")
	}
	if data, _ := os.ReadFile(filepath.Join(backupsDir(dir), first, "world.emberkeep")); string(data) != "the world" {
		t.Error("the first copy is gone")
	}
}
