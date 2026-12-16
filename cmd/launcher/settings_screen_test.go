package main

import (
	"os/exec"
	"testing"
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
	if u.tab != tabFiles {
		t.Error("Settings did not open at the tab last used")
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
