package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestWindowFlags(t *testing.T) {
	for _, c := range []struct {
		name                string
		player, bench, show bool
		hidden, vsync       bool
	}{
		{"a player's window is never hidden", true, false, false, false, true},
		{"a picture is hidden", false, false, false, true, true},
		{"a measurement is hidden and does not wait", false, true, false, true, false},
		{"a picture shown on request", false, false, true, false, true},
		{"a measurement shown on request", false, true, true, false, false},
	} {
		f := windowFlags(c.player, c.bench, c.show)
		if got := f&rl.FlagWindowHidden != 0; got != c.hidden {
			t.Errorf("%s: hidden %v", c.name, got)
		}
		if got := f&rl.FlagVsyncHint != 0; got != c.vsync {
			t.Errorf("%s: vsync %v", c.name, got)
		}
		if got := f&rl.FlagWindowResizable != 0; got != c.player {
			t.Errorf("%s: resizable %v", c.name, got)
		}
	}
}
