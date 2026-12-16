package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheWindowIsKeptBetweenRuns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Emberkeep", windowFile)
	if _, ok := loadWindow(path); ok {
		t.Fatal("a window is read from no file")
	}
	want := windowState{X: 120, Y: 80, Width: 1600, Height: 900, Maximised: true}
	if err := saveWindow(path, want); err != nil {
		t.Fatal(err)
	}
	if got, ok := loadWindow(path); !ok || got != want {
		t.Errorf("read back %+v %v, want %+v", got, ok, want)
	}
	if _, err := os.Stat(path + ".new"); !os.IsNotExist(err) {
		t.Error("the file being written is left behind")
	}
	// A file that cannot be used is passed over, and the game opens as new.
	for _, body := range []string{
		"not json",
		`{"x":0,"y":0,"width":800,"height":500}`,    // smaller than the least window
		`{"x":0,"y":0,"width":100000,"height":900}`, // far too large
		`{"x":0,"y":0,"width":1600,"height":-900}`,  // not a size
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if w, ok := loadWindow(path); ok {
			t.Errorf("%s is read as %+v", body, w)
		}
	}
	if _, ok := loadWindow(""); ok {
		t.Error("a window is read with no folder")
	}
	if err := saveWindow("", want); err != nil {
		t.Error("with no folder, keeping the window fails:", err)
	}
}

func TestAWindowOffEveryScreenOpensCentred(t *testing.T) {
	two := []screen{{0, 0, 1920, 1080}, {1920, 0, 2560, 1440}}
	w := windowState{Width: 1280, Height: 720}
	for _, c := range []struct {
		x, y int
		on   bool
	}{
		{100, 100, true},
		{3000, 200, true},  // on the second screen
		{1800, 50, true},   // across both
		{5000, 100, false}, // right of both: the second screen is gone
		{-1300, 100, false},
		{100, -400, false}, // the title bar is above the screen
		{100, 1060, false}, // below it
	} {
		w.X, w.Y = c.x, c.y
		if got := onAScreen(w, two); got != c.on {
			t.Errorf("a window at %d, %d is on a screen: %v, want %v", c.x, c.y, got, c.on)
		}
	}
	if onAScreen(windowState{Width: 1280, Height: 720}, nil) {
		t.Error("a window is on a screen when there is none")
	}
}

func TestARestoredMaximisedWindowIsRememberedBeforeTheFirstFrame(t *testing.T) {
	want := windowState{X: 120, Y: 80, Width: 1600, Height: 900, Maximised: true}
	var ww windowWatch
	ww.remember(want)
	ww.full = true // following is paused while the restored window is full screen
	if got := ww.kept(); got != want {
		t.Errorf("kept %+v, want the restored state %+v", got, want)
	}
	if ww.plain.Maximised {
		t.Error("the plain window includes the separate maximised state")
	}
}

func TestABenchmarkWindowIgnoresTheFullScreenShortcut(t *testing.T) {
	want := windowState{X: 120, Y: 80, Width: 1280, Height: 720}
	ww := windowWatch{plain: want}
	ww.followFrame(false, true)
	if ww.full || ww.plain != want {
		t.Errorf("the fixed window changed: full %v, state %+v", ww.full, ww.plain)
	}
}
