package main

import "testing"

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
