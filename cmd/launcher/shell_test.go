package main

import (
	"image/color"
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
	if spotNames[spotNews] != "What's New" || spotNews != spotFriends+1 || spotSettings != spotNews+1 {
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
		ink   color.RGBA
		retry bool
	}{
		{status{stage: ready, version: "2.6.0"}, true, "v2.6.0 · Ready", slate.Dim, false},
		{status{stage: downloading, version: "2.6.1", done: 62, of: 100}, true, "Getting v2.6.1 · 62%", slate.Gold, false},
		{status{stage: ready, version: "2.6.0", behind: offline}, true, "v2.6.0 · Offline", slate.Dim, false},
		{status{stage: ready, version: "2.6.0", rejected: "2.6.1"}, true, "Update failed", kit.Danger, true},
		{status{stage: ready, version: "2.6.0", rejected: "2.6.1"}, false, "Update failed", kit.Danger, false},
		{status{stage: failed}, true, "Update failed", kit.Danger, true},
		{status{stage: ready, version: "2.6.0", behind: updateFailed}, true, "Update failed", kit.Danger, true},
		{status{stage: ready, version: "2.6.0", newer: "2.7.0"}, true, "v2.7.0 is out", slate.Gold, true},
		{status{stage: ready, version: "2.6.0", newer: "2.7.0"}, false, "v2.7.0 is out", slate.Gold, false},
		{status{stage: failed, newer: "2.7.0"}, true, "v2.7.0 is out", slate.Gold, true},
		{status{stage: checking}, true, "Checking…", slate.Dim, false},
	} {
		words, ink, retry := versionLine(c.s, c.idle)
		if words != c.words || ink != c.ink || retry != c.retry {
			t.Errorf("%+v: %q %v %v", c.s, words, ink, retry)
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
	if s.version != "0.1.0" || s.rejected != "0.2.0" || words != "Update failed" {
		t.Fatalf("after going back: status %+v, version line %q", s, words)
	}
}

func TestTheSidebarAndThePictureSize(t *testing.T) {
	if sideWidth(1099) != sideNarrow || sideWidth(1100) != sideWide {
		t.Error("the sidebar is narrow below 1100 design units")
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

// Try again stands between the last spot and the chip in the lowest
// window.
func TestTryAgainFitsUnderTheSpots(t *testing.T) {
	last := float32(96) + float32(spots)*(itemH+6) - 6
	if top := float32(kit.MinHeight) - 112 - 12 - 44; top < last+4 {
		t.Errorf("Try again starts at %v, over the last spot that ends at %v", top, last)
	}
}

func TestSnapshotLeavesWorldAndNewsAlone(t *testing.T) {
	u := threeWorlds(t)
	if err := u.save(); err != nil {
		t.Fatal(err)
	}
	for _, screen := range []string{"worlds-remove", "news", "news-grownups"} {
		v := newUI(u.f, u.dir)
		v.preview(screen)
		if screen == "worlds-remove" && (!v.removing || v.world == firstWorld) {
			t.Fatal("missing removal preview")
		}
		if again := newUI(u.f, u.dir); again.world != firstWorld || !again.newsUnseen() {
			t.Fatal(screen, "changed launcher.json")
		}
	}
}

func TestTheKeyHintsSayWhatTheKeysDoNow(t *testing.T) {
	hint := func(u *ui, key string) string {
		for _, p := range u.keyHints() {
			if p[0] == key {
				return p[1]
			}
		}
		return ""
	}
	u := readyUI(t, false)
	u.show(atHosting)
	if hint(u, "Enter") != "Play" || hint(u, "Esc") != "Home" {
		t.Errorf("hosting: %v", u.keyHints())
	}
	u.ff.stopAsk = true
	if hint(u, "Enter") != "Stay" || hint(u, "Esc") != "Stay" {
		t.Errorf("STOP HOSTING asked: %v", u.keyHints())
	}
	u.dismissQuestions()
	u.show(atHome)
	u.newWorld()
	if hint(u, "Esc") != "Home" {
		t.Errorf("the first world, from Home: %v", u.keyHints())
	}
	u.escape()
	u.show(atWorlds)
	u.newWorld()
	if hint(u, "Esc") != "Worlds" {
		t.Errorf("a world, from Worlds: %v", u.keyHints())
	}
}
