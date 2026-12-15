package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

func TestCopiesByHandAndPuttingOneBack(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 15, 17, 30, 0, 0, time.UTC)
	world := worldDir(dir)
	save := filepath.Join(world, "world.emberkeep")
	write := func(what string) {
		os.MkdirAll(world, 0o755)
		os.WriteFile(save, []byte(what), 0o600)
		os.WriteFile(save+".bak", []byte(what+", before"), 0o600)
	}
	// No world: nothing to copy, nothing to put back.
	if name, err := copyWorld(dir, byHand, at); name != "" || err != nil {
		t.Fatalf("with no world: %q, %v", name, err)
	}
	write("the castle")
	hosted(dir, "0.2.0")
	first, err := copyWorld(dir, byHand, at)
	if err != nil || first != "world-20261215-173000-by-hand" {
		t.Fatalf("a copy by hand: %q, %v", first, err)
	}
	// The same second again: the copy that is there is not written over.
	if _, err := copyWorld(dir, byHand, at); !errors.Is(err, fs.ErrExist) {
		t.Errorf("a second copy in the same second: %v", err)
	}
	write("the castle, fallen")
	undo, err := restoreWorld(dir, first, at.Add(time.Hour))
	if err != nil || undo != "world-20261215-183000-before-restore" {
		t.Fatalf("putting it back: %q, %v", undo, err)
	}
	if data, _ := os.ReadFile(save); string(data) != "the castle" {
		t.Errorf("the world is %q", data)
	}
	if data, _ := os.ReadFile(save + ".bak"); string(data) != "the castle, before" {
		t.Errorf("the save before is %q", data)
	}
	// The restore can be undone, the copy put back is still there, the
	// note of the version stays, and nothing half-made is left.
	if data, _ := os.ReadFile(filepath.Join(backupsDir(dir), undo, "world.emberkeep")); string(data) != "the castle, fallen" {
		t.Errorf("the world before the restore was kept as %q", data)
	}
	if data, _ := os.ReadFile(filepath.Join(backupsDir(dir), first, "world.emberkeep")); string(data) != "the castle" {
		t.Error("the copy that was put back is gone")
	}
	if hostedBy(world) != "0.2.0" {
		t.Error("the note of the version is gone")
	}
	entries, _ := os.ReadDir(world)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".restore-") {
			t.Errorf("%s was left in the world", e.Name())
		}
	}
	if _, err := restoreWorld(dir, undo, at.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(save); string(data) != "the castle, fallen" {
		t.Errorf("after undoing the restore the world is %q", data)
	}
	// What is not a copy is not put back, and the world is not touched.
	os.MkdirAll(filepath.Join(backupsDir(dir), "world-20261215-173000-by-hand-2"), 0o755)
	os.MkdirAll(filepath.Join(backupsDir(dir), "world-20270101-000000-by-hand"), 0o755) // empty
	for _, name := range []string{"", "..", "../world", "world-20261215-173000-by-hand-2", "world-20270101-000000-by-hand", "world-20990101-000000-by-hand"} {
		if _, err := restoreWorld(dir, name, at.Add(3*time.Hour)); err == nil {
			t.Errorf("%q was put back", name)
		}
	}
	if data, _ := os.ReadFile(save); string(data) != "the castle, fallen" {
		t.Errorf("a restore that was refused changed the world to %q", data)
	}
	// With no world left, a copy can still be put back.
	os.Remove(save)
	os.Remove(save + ".bak")
	if undo, err := restoreWorld(dir, first, at.Add(4*time.Hour)); err != nil || undo != "" {
		t.Errorf("putting back into an empty folder: %q, %v", undo, err)
	}
	if data, _ := os.ReadFile(save); string(data) != "the castle" {
		t.Errorf("the world is %q", data)
	}
}

func TestCopiesOfEachKindAreKeptApart(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 15, 17, 30, 0, 0, time.UTC)
	os.MkdirAll(worldDir(dir), 0o755)
	os.WriteFile(filepath.Join(worldDir(dir), "world.emberkeep"), []byte("w"), 0o600)
	for i := 0; i < 3; i++ {
		if _, err := copyWorld(dir, fmt.Sprintf("before-0.%d.0", i+1), at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	// A child who presses BACK UP NOW many times does not push out the
	// copies made before a version.
	for i := 0; i < 9; i++ {
		if _, err := copyWorld(dir, byHand, at.Add(time.Hour+time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	versions, hands := 0, 0
	for _, name := range backups(dir) {
		if byVersion(name) {
			versions++
		} else {
			hands++
		}
	}
	if versions != 3 || hands != backupsKept {
		t.Errorf("%d copies before a version and %d others are kept", versions, hands)
	}
}

func TestWhatACopyIsCalled(t *testing.T) {
	east := time.FixedZone("east", 2*3600)
	for name, want := range map[string]string{
		"world-20261215-173000-before-0.2.0":   "Dec 15, 7:30 PM  -  before version 0.2.0",
		"world-20261231-233000-by-hand":        "Jan 1, 1:30 AM  -  you made it",
		"world-20261215-173000-before-restore": "Dec 15, 7:30 PM  -  before a copy was put back",
		"world-20269999-999999-by-hand":        "20269999-999999  -  you made it",
		"something else":                       "something else",
	} {
		if got := describe(name, east); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

func TestTheCopyBeingRestoredIsNotRemovedByRetention(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 15, 17, 30, 0, 0, time.UTC)
	world := worldDir(dir)
	save := filepath.Join(world, "world.emberkeep")
	if err := os.MkdirAll(world, 0o755); err != nil {
		t.Fatal(err)
	}
	var oldest string
	for i := 0; i < backupsKept; i++ {
		want := fmt.Sprintf("world %d", i)
		if err := os.WriteFile(save, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
		name, err := copyWorld(dir, byHand, at.Add(time.Duration(i)*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			oldest = name
		}
	}
	if err := os.WriteFile(save, []byte("world now"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := restoreWorld(dir, oldest, at.Add(time.Hour)); err != nil {
		t.Fatalf("restoring the fifth visible copy: %v", err)
	}
	if data, err := os.ReadFile(save); err != nil || string(data) != "world 0" {
		t.Errorf("the restored world is %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(backupsDir(dir), oldest, "world.emberkeep")); err != nil || string(data) != "world 0" {
		t.Errorf("the copy put back was removed: %q, %v", data, err)
	}
}
