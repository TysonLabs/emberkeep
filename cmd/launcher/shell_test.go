package main

import (
	"os"
	"path/filepath"
	"testing"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/update"
)

func TestEveryScreenIsInOnePlace(t *testing.T) {
	want := map[screen]spot{
		atHome: spotHome, atWorlds: spotWorlds, atWorldName: spotWorlds, atBackups: spotWorlds,
		atJoin: spotFriends, atHost: spotFriends, atHosting: spotFriends, atNews: spotNews,
		atFiles: spotSettings,
	}
	if spotNames[spotNews] != "What's new" || spotNews != spotFriends+1 || spotSettings != spotNews+1 {
		t.Error("What's new is not between Friends and Settings")
	}
	for at, p := range want {
		if got := spotOf(at); got != p {
			t.Errorf("screen %d is in %s, want %s", at, spotNames[got], spotNames[p])
		}
	}
}

func TestGoingToAPlacePutsAQuestionAway(t *testing.T) {
	u := readyUI(t, false)
	u.show(atWorlds)
	u.removing, u.restoring = true, "copy"
	u.say("something", true)
	u.goTo(spotSettings)
	if u.at != atFiles || u.removing || u.restoring != "" || u.msg != "" {
		t.Errorf("at %d, removing %v, restoring %q, msg %q", u.at, u.removing, u.restoring, u.msg)
	}
	u.goTo(spotFriends)
	if u.at != atJoin {
		t.Errorf("Friends with no server opened screen %d, want Join", u.at)
	}
	u.srv = &proc{}
	u.goTo(spotFriends)
	if u.at != atHosting {
		t.Errorf("Friends while hosting opened screen %d, want the hosting screen", u.at)
	}
}

func TestEsc(t *testing.T) {
	u := readyUI(t, false)
	u.show(atWorlds)
	u.removing = true
	u.escape()
	if u.removing || u.at != atWorlds { // the question goes first, and the screen stays
		t.Fatalf("Esc on a question: removing %v, at %d", u.removing, u.at)
	}
	u.escape()
	if u.at != atHome || u.quit {
		t.Fatalf("Esc on Worlds: at %d, quit %v", u.at, u.quit)
	}
	u.game = &proc{}
	u.escape()
	if u.quit {
		t.Fatal("Esc on Home ended the launcher while the game runs")
	}
	u.game, u.srv = nil, &proc{}
	u.escape()
	if u.quit {
		t.Fatal("Esc on Home ended the launcher while it hosts: only closing the window saves the world")
	}
	u.srv = nil
	u.escape()
	if !u.quit {
		t.Error("Esc on Home with nothing running did not end the launcher")
	}
}

func TestTheVersionLine(t *testing.T) {
	for _, c := range []struct {
		s     status
		idle  bool
		words string
		dot   [4]uint8
		retry bool
	}{
		{status{stage: ready, version: "0.1.1"}, true, "Version 0.1.1 · Up to date", [4]uint8{kit.Good.R, kit.Good.G, kit.Good.B, 255}, false},
		{status{stage: downloading, version: "0.1.2", done: 62, of: 100}, true, "Getting version 0.1.2 · 62%", [4]uint8{kit.Gold.R, kit.Gold.G, kit.Gold.B, 255}, false},
		{status{stage: ready, version: "0.1.1", behind: "Offline"}, true, "Offline · Playing 0.1.1", [4]uint8{kit.TextDim.R, kit.TextDim.G, kit.TextDim.B, 255}, false},
		{status{stage: ready, version: "0.1.1", rejected: "0.1.2"}, true, "Update failed · Try again", [4]uint8{kit.Danger.R, kit.Danger.G, kit.Danger.B, 255}, true},
		{status{stage: ready, version: "0.1.1", rejected: "0.1.2"}, false, "Update failed · Try again", [4]uint8{kit.Danger.R, kit.Danger.G, kit.Danger.B, 255}, false},
		{status{stage: failed}, true, "Update failed · Try again", [4]uint8{kit.Danger.R, kit.Danger.G, kit.Danger.B, 255}, true},
		{status{stage: checking}, true, "Looking for updates…", [4]uint8{kit.TextDim.R, kit.TextDim.G, kit.TextDim.B, 255}, false},
	} {
		words, dot, retry := versionLine(c.s, c.idle)
		if words != c.words || [4]uint8{dot.R, dot.G, dot.B, dot.A} != c.dot || retry != c.retry {
			t.Errorf("%+v: %q %v %v", c.s, words, dot, retry)
		}
	}
}

func TestGoingBackNeverCallsTheRejectedVersionUpToDate(t *testing.T) {
	dir := t.TempDir()
	game := update.FileName(update.Client, "windows", "amd64")
	for _, version := range []string{"0.1.0", "0.2.0"} {
		versionDir := filepath.Join(dir, "versions", version)
		if err := os.MkdirAll(versionDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(versionDir, game), []byte(version), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, version := range map[string]string{"current": "0.2.0\n", "previous": "0.1.0\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(version), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f := &flow{store: update.Store{Dir: dir}, os: "windows", arch: "amd64"}
	f.set(status{stage: ready, version: "0.2.0", path: filepath.Join(dir, "versions", "0.2.0", game)})
	u := newUI(f, dir)

	// Leave f.ctx nil so no later check can hide the status goBack publishes.
	if !u.goBack("0.2.0") {
		t.Fatal("the installed version was not gone back from")
	}
	s := f.status()
	words, _, _ := versionLine(s, true)
	if s.version != "0.1.0" || s.rejected != "0.2.0" || words != "Update failed · Try again" {
		t.Fatalf("after going back: status %+v, version line %q", s, words)
	}
}

func TestTheRailAndThePictureSize(t *testing.T) {
	if sideWidth(1099) != sideRail || sideWidth(1100) != sideWide {
		t.Error("the sidebar becomes a rail below 1100 design units")
	}
	if w, h, ok := snapSize("1024x600"); !ok || w != 1024 || h != 600 {
		t.Error("1024x600")
	}
	for _, bad := range []string{"", "800x600", "big", "1280"} {
		if _, _, ok := snapSize(bad); ok {
			t.Errorf("%q was taken", bad)
		}
	}
}
