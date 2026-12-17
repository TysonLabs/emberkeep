package main

import (
	"path/filepath"
	"testing"
)

func TestAPictureIsNamedForWhatItShows(t *testing.T) {
	none := func(string) bool { return false }
	got := pictureName("out", []string{"Ironbound, mid-game gear", "ready sprint", "first person", "332ms"}, none)
	if want := filepath.Join("out", "ironbound-mid-game-gear-ready-sprint-first-person-332ms.png"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got := pictureName("", []string{"", "  "}, none); got != "picture.png" {
		t.Errorf("no words: %s", got)
	}
}

func TestAPictureNeverWritesOverAnother(t *testing.T) {
	taken := map[string]bool{"slash.png": true, "slash-2.png": true}
	if got := pictureName("", []string{"slash"}, func(p string) bool { return taken[p] }); got != "slash-3.png" {
		t.Errorf("got %s, want slash-3.png", got)
	}
}
