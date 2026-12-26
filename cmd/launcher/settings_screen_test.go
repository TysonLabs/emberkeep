package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/prefs"
)

func TestSettingsTabsAndTheNewFolderRow(t *testing.T) {
	u := readyUI(t, false)
	u.goTo(spotSettings)
	if u.at != atFiles || spotOf(u.at) != spotSettings {
		t.Fatalf("Settings opened screen %d", u.at)
	}
	u.openSettings(tabFiles)
	u.startMove()
	if !u.moving || u.folder.Text != "" {
		t.Fatal("CHANGE FOLDER… did not open an empty row for the new folder")
	}
	u.path.text = "/somewhere/else"
	u.escape()
	if u.moving || u.path.text != "" || u.at != atFiles {
		t.Fatalf("Esc on the new folder row: moving %v, path %q, screen %d", u.moving, u.path.text, u.at)
	}
	u.escape()
	if u.at != atHome {
		t.Fatalf("a second Esc went to screen %d, not Home", u.at)
	}
	u.openSettings(tabFiles)
	u.startMove()
	u.path.text = "/somewhere/else"
	u.goTo(spotWorlds)
	u.goTo(spotSettings)
	if u.moving || u.path.text != "" {
		t.Error("the new folder row stayed open after going to another place")
	}
	if u.tab != tabPlayer {
		t.Error("Settings opened on the grown-ups' tab: the next player sees that first")
	}
	u.openSettings(tabPlayer)
	if u.tab != tabPlayer || u.moving {
		t.Error("the Player tab did not open")
	}
}

func TestAChosenFolderShowsInTheField(t *testing.T) {
	u := readyUI(t, false)
	u.openSettings(tabFiles)
	u.startMove()
	dir := t.TempDir()
	u.took(pick{dir: dir})
	u.syncFolder()
	if u.folder.Text != dir || u.path.text != dir {
		t.Errorf("the chosen folder: field %q, path %q, want %q", u.folder.Text, u.path.text, dir)
	}
}

func TestClosingTheNewFolderRowDiscardsAnOutstandingPicker(t *testing.T) {
	u := readyUI(t, false)
	u.openSettings(tabFiles)
	u.startMove()
	p := &picker{cmd: &exec.Cmd{}, done: make(chan pick, 1)}
	u.picker = p
	u.path.text = "/typed/first"

	u.escape()
	p.done <- pick{dir: t.TempDir()}
	u.chosen()

	if u.moving || u.picker != nil || u.path.text != "" {
		t.Fatalf("after Esc and a late picker reply: moving %v, picker %v, path %q", u.moving, u.picker != nil, u.path.text)
	}
}

func TestSettingsChangesTheGamesOwnSettings(t *testing.T) {
	u := readyUI(t, false)
	path := filepath.Join(t.TempDir(), prefs.File)
	if err := os.WriteFile(path, []byte(`{"third_person":true,"sound":{"overall":40,"music":10}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	u.keepPrefs(path)
	if u.prefs.Volume != 40 || u.prefs.Size != prefs.Auto {
		t.Fatalf("Settings shows %+v", u.prefs)
	}
	// A volume that is still being moved when another place is opened is kept.
	u.prefs.Volume, u.loud = 65, true
	u.goTo(spotHome)
	if got := prefs.Load(path); got.Volume != 65 || u.loud {
		t.Fatalf("the volume kept is %d", got.Volume)
	}
	// What the game changed while it ran is shown when it has ended.
	u.game = &proc{}
	u.followPrefs()
	if err := prefs.SetSize(path, prefs.Large); err != nil {
		t.Fatal(err)
	}
	u.game = nil
	u.followPrefs()
	if u.prefs.Volume != 65 || u.prefs.Size != prefs.Large {
		t.Errorf("after the game Settings shows %+v", u.prefs)
	}
	// One that cannot be kept is said, and the true one is shown.
	if err := os.WriteFile(path, []byte(`{"sound":`), 0o644); err != nil {
		t.Fatal(err)
	}
	u.prefs.Volume = 5
	u.keepVolume()
	if !u.msgBad || u.prefs.Volume != prefs.VolumeStart {
		t.Errorf("a broken file: %q, volume %d", u.msg, u.prefs.Volume)
	}
}

// A file from when the game had two views opens with everything else in it, and
// a change in the launcher leaves the rest as it was written (#641).
func TestAnOldFilesViewDoesNotStopTheLauncher(t *testing.T) {
	for _, view := range []string{"true", "false"} {
		u := readyUI(t, false)
		path := filepath.Join(t.TempDir(), prefs.File)
		if err := os.WriteFile(path, []byte(`{"third_person":`+view+`,"reduced_motion":true,"windowed":true,"detail":"low","effects":"off","ui_size":"large","sound":{"overall":40}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		want := prefs.Prefs{Volume: 40, Size: prefs.Large, Windowed: true, Detail: 3, Effects: 2, ReducedMotion: true}
		u.keepPrefs(path)
		if u.prefs != want {
			t.Errorf("third_person %s: Settings shows %+v, want %+v", view, u.prefs, want)
		}
		if err := prefs.SetDetail(path, 0); err != nil {
			t.Fatal(err)
		}
		want.Detail = 0
		if got := prefs.Load(path); got != want {
			t.Errorf("third_person %s: after a change %+v, want %+v", view, got, want)
		}
	}
	for _, c := range gameChoices {
		if c.title == "Camera view" {
			t.Error("the launcher still offers a camera view")
		}
	}
}

// The settings of v2.6.0 open as they are, and opening them writes nothing.
// Saved again they are the same, but that a game with no name has one: an
// older launcher reads what it knows and is not stopped by it.
func TestTheSettingsOf260OpenUnchanged(t *testing.T) {
	dir := t.TempDir()
	files := filepath.Join(t.TempDir(), "emberkeep") // a full path on every system
	inFile, err := json.Marshal(files)
	if err != nil {
		t.Fatal(err)
	}
	was := `{"name":"Ann","join":"192.168.1.20","recent":[{"addr":"192.168.1.20","at":1765800000}],"files":` + string(inFile) + `,"worlds":[{"id":"main","name":"Pine Hollow"},{"id":"w1","name":"Stonehaven"}],"world":"w1"}`
	if err := os.WriteFile(filepath.Join(dir, "launcher.json"), []byte(was), 0o644); err != nil {
		t.Fatal(err)
	}
	u := newUI(&flow{}, dir)
	if u.firstRun || u.name.text != "Ann" || u.world != "w1" || u.named("w1") != "Stonehaven" || len(u.worlds) != 2 || u.files != files || len(u.recent) != 1 || u.noWorld() {
		t.Fatalf("2.6.0's settings opened as %+v", u)
	}
	if worldHome(dir, "main") != dir || worldHome(dir, "w1") != filepath.Join(dir, "worlds", "w1") {
		t.Error("the worlds are looked for in another place")
	}
	if b, err := os.ReadFile(filepath.Join(dir, "launcher.json")); err != nil || string(b) != was {
		t.Fatalf("opening the settings wrote them: %s, %v", b, err)
	}
	if err := u.save(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "launcher.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(was, `"at":1765800000`, `"at":1765800000,"name":"Friend's game 1"`, 1)
	if got := compact(t, b); got != want {
		t.Errorf("saved again it is\n%s\nwant\n%s", got, want)
	}
}

func compact(t *testing.T, b []byte) string {
	t.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, b); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestStartingGameFinishesVolumeDrag(t *testing.T) {
	t.Setenv(actEnv, "game")
	u := readyUI(t, false)
	u.keepPrefs(filepath.Join(u.dir, prefs.File))
	u.prefs.Volume, u.loud = 35, true
	u.play(local(), "")
	u.settle(t, "game exit", func() bool { return u.game == nil })
	if u.loud || prefs.Load(u.prefsPath).Volume != 35 {
		t.Fatal("the pending slider change outlived launch")
	}
}

func TestTheGameTabKeepsEachChoice(t *testing.T) {
	path := filepath.Join(t.TempDir(), prefs.File)
	for _, c := range gameChoices {
		if at := c.get(prefs.Load(path)); at < 0 || at >= len(c.names) {
			t.Errorf("%s starts at button %d of %d", c.title, at, len(c.names))
		}
		for i := range c.names {
			if err := c.set(path, i); err != nil {
				t.Fatal(err)
			}
			if got := c.get(prefs.Load(path)); got != i {
				t.Errorf("%s: %s was kept as button %d", c.title, c.names[i], got)
			}
		}
	}
}
