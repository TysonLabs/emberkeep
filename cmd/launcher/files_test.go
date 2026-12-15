package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/update"
)

func TestTheFolderTheGameIsMovedTo(t *testing.T) {
	root := t.TempDir()
	own, _ := os.UserHomeDir()
	for typed, want := range map[string]string{
		filepath.Join(root, "Games"):               filepath.Join(root, "Games", "Emberkeep"),
		filepath.Join(root, "Games", "Emberkeep"):  filepath.Join(root, "Games", "Emberkeep"),
		filepath.Join(root, "Games", "emberkeep"):  filepath.Join(root, "Games", "emberkeep"),
		"  " + filepath.Join(root, "a", "..", "b"): filepath.Join(root, "b", "Emberkeep"),
		"~":       filepath.Join(own, "Emberkeep"),
		"~/Games": filepath.Join(own, "Games", "Emberkeep"),
	} {
		if got, err := place(typed); err != nil || got != want {
			t.Errorf("%q: %q, %v; want %q", typed, got, err, want)
		}
	}
	for _, typed := range []string{"", "Games", "./Games", "~other/Games"} {
		if got, err := place(typed); err == nil {
			t.Errorf("%q was taken as %q", typed, got)
		}
	}
}

func TestTheGameIsMovedAndFoundAgainAtTheNextStart(t *testing.T) {
	f, s, _ := newFlow(t)
	upTo(t, f, s, "0.1.0", "0.2.0")
	old := f.store
	dir := filepath.Join(t.TempDir(), "launcher's folder")
	os.MkdirAll(dir, 0o755)
	u := newUI(f, dir)
	to := filepath.Join(t.TempDir(), "Games")

	// Not while a game runs.
	u.game = &proc{}
	u.path.text = to
	u.moveTo()
	if !u.msgBad || f.store.Dir != old.Dir {
		t.Fatalf("with a game running: %q", u.msg)
	}
	u.game = nil
	// Not during a check.
	f.running = true
	u.moveTo()
	if !u.msgBad || !strings.Contains(u.msg, "try again") || f.store.Dir != old.Dir {
		t.Fatalf("during a check: %q", u.msg)
	}
	f.running = false
	// Not to a path that is not whole.
	u.path.text = "Games"
	u.moveTo()
	if !u.msgBad || f.store.Dir != old.Dir {
		t.Fatalf("to half a path: %q", u.msg)
	}

	u.path.text = to
	u.moveTo()
	want := filepath.Join(to, "Emberkeep")
	if u.msgBad || f.store.Dir != want || u.files != want || u.path.text != "" {
		t.Fatalf("the move: %q; kept in %s, noted %q", u.msg, f.store.Dir, u.files)
	}
	st := f.status()
	if data, _ := os.ReadFile(st.path); st.stage != ready || st.version != "0.2.0" || !strings.HasPrefix(st.path, want) || string(data) != "the game, 0.2.0" {
		t.Errorf("after the move: %+v", st)
	}
	if old.Current() != "" || old.Size() != 0 {
		t.Error("the old folder still holds a game")
	}
	if f.running {
		t.Error("the launcher still thinks a check runs")
	}
	// The next start finds it there, and a check there downloads nothing.
	set := loadSettings(dir)
	if set.Files != want || filesDir(dir, set) != want {
		t.Fatalf("the settings say %q", set.Files)
	}
	game := update.FileName(update.Client, "windows", "amd64")
	asked := s.asked[game]
	f.run(context.Background())
	if s.asked[game] != asked {
		t.Error("the game was downloaded again after the move")
	}
	if st := f.status(); st.stage != ready || !strings.Contains(st.note, "is the newest") || !strings.HasPrefix(st.path, want) {
		t.Errorf("a check after the move: %+v", st)
	}
	// A newer version goes to the new folder.
	upTo(t, f, s, "0.3.0")
	if st := f.status(); !strings.HasPrefix(st.path, want) || old.Current() != "" {
		t.Errorf("an update after the move went to %s", st.path)
	}
	// Moving back to the launcher's own folder forgets the note.
	u2 := newUI(f, old.Dir)
	u2.files = want
	u2.path.text = old.Dir
	u2.moveTo()
	if u2.msgBad || f.store.Dir != old.Dir || u2.files != "" || loadSettings(old.Dir).Files != "" {
		t.Errorf("moving back: %q; kept in %s, noted %q", u2.msg, f.store.Dir, u2.files)
	}
}

func TestAMoveThatCannotBeNotedIsUndone(t *testing.T) {
	f, s, _ := newFlow(t)
	upTo(t, f, s, "0.2.0")
	old := f.store
	to := filepath.Join(t.TempDir(), "Emberkeep")
	err := f.move(to, func(string) error { return errors.New("the settings cannot be written") })
	if err == nil || f.store.Dir != old.Dir || old.Current() != "0.2.0" {
		t.Fatalf("a move that could not be noted: %v; kept in %s", err, f.store.Dir)
	}
	if _, err := os.Stat(filepath.Join(to, "current")); err == nil {
		t.Error("the new folder was left with a game")
	}
	if f.running {
		t.Error("the launcher still thinks a check runs")
	}
}

func TestAFolderInTheSettingsThatCannotBeUsed(t *testing.T) {
	dir := t.TempDir()
	// What is not a whole path is not believed.
	os.WriteFile(filepath.Join(dir, settingsFile), []byte(`{"name":"A","files":"../elsewhere"}`), 0o644)
	if set := loadSettings(dir); set.Files != "" || filesDir(dir, set) != dir {
		t.Errorf("half a path in the settings: %q", set.Files)
	}
	// A folder that cannot be made: the launcher's own is used this time.
	blocker := filepath.Join(dir, "a file")
	os.WriteFile(blocker, nil, 0o644)
	if got := filesDir(dir, settings{Files: filepath.Join(blocker, "Emberkeep")}); got != dir {
		t.Errorf("a folder that cannot be made: %q", got)
	}
}

func TestTheFallbackFolderCanBeMadePermanent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Emberkeep")
	versionDir := filepath.Join(dir, "versions", "0.2.0")
	if err := os.MkdirAll(versionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	game := filepath.Join(versionDir, update.FileName(update.Client, "windows", "amd64"))
	if err := os.WriteFile(game, []byte("the game"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "current"), []byte("0.2.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	unavailable := filepath.Join(t.TempDir(), "unavailable", "Emberkeep")
	if err := (settings{Files: unavailable}).save(dir); err != nil {
		t.Fatal(err)
	}
	f := &flow{store: update.Store{Dir: dir}, os: "windows", arch: "amd64"}
	f.set(status{stage: ready, version: "0.2.0", path: game})
	u := newUI(f, dir)
	u.path.text = dir
	u.moveTo()

	if u.msgBad || u.files != "" || loadSettings(dir).Files != "" {
		t.Fatalf("making the fallback permanent: %q; noted %q", u.msg, u.files)
	}
	if data, err := os.ReadFile(game); err != nil || string(data) != "the game" {
		t.Fatalf("the game in the fallback folder changed: %q, %v", data, err)
	}
}
