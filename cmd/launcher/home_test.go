package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheFirstStartAsksForAName(t *testing.T) {
	u := readyUI(t, false)
	if !u.firstRun {
		t.Fatal("a launcher with no kept name is not on its first start")
	}
	u.startUp()
	if u.at != atName || u.nameCard.Text != "" {
		t.Fatalf("first start: screen %d, name %q", u.at, u.nameCard.Text)
	}
	u.nameCard.Text = "no!"
	u.takeName()
	if u.at != atName || !u.firstRun {
		t.Fatal("a name that is not allowed was taken")
	}
	u.nameCard.Text = "  Ardyn  "
	u.takeName()
	if u.at != atHome || u.firstRun || u.name.text != "Ardyn" {
		t.Fatalf("after START: screen %d, first %v, name %q", u.at, u.firstRun, u.name.text)
	}
	again := newUI(u.f, u.dir)
	if again.firstRun || again.name.text != "Ardyn" {
		t.Errorf("the name was not kept: first %v, name %q", again.firstRun, again.name.text)
	}
}

func TestHomeHostsWithoutAPasswordKeptFromFriends(t *testing.T) {
	t.Setenv(actEnv, "server")
	u := readyUI(t, true)
	u.hostPass.text, u.ff.hostPass.Text = "friends-secret", "friends-secret"

	u.hostFromHome()
	if u.srv == nil || u.at != atHosting || u.hostPass.text != "" || u.ff.hostPass.Text != "" {
		t.Fatalf("Home hosted with server %v, screen %d, password %q", u.srv != nil, u.at, u.hostPass.text)
	}
	u.stopServer()
	started, err := os.ReadFile(filepath.Join(worldDir(u.dir), "ended"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(started), "friends-secret") {
		t.Errorf("Home passed the Friends password to the server: %q", started)
	}
}

func TestEscOnTheFirstStartQuitsAndOnTheNameCardGoesHome(t *testing.T) {
	u := readyUI(t, false)
	u.startUp()
	u.escape()
	if !u.quit {
		t.Error("Esc on the first start did not end the launcher")
	}
	u = readyUI(t, false)
	u.firstRun = false
	u.openName()
	if u.nameCard.Text != "Player" {
		t.Errorf("changing the name starts from %q, want the name kept", u.nameCard.Text)
	}
	u.escape()
	if u.quit || u.at != atHome || u.name.text != "Player" {
		t.Errorf("Esc on the name card: quit %v, screen %d, name %q", u.quit, u.at, u.name.text)
	}
}

func TestEnterThatOpensTheNameCardDoesNotAlsoSaveIt(t *testing.T) {
	u := readyUI(t, false)
	u.firstRun = false
	u.openName()
	u.nameCard.Text = "A New Name"

	// This is the Enter which activated the focused player chip. The card
	// is drawn later in the same frame and must not reuse it as SAVE.
	u.nameAction(false, true)
	if u.at != atName || u.name.text != "Player" {
		t.Fatalf("the opening Enter also saved: screen %d, name %q", u.at, u.name.text)
	}
	u.nameAction(false, true)
	if u.at != atHome || u.name.text != "A New Name" {
		t.Fatalf("a later Enter did not save: screen %d, name %q", u.at, u.name.text)
	}
}

func TestFirstStartStaysOnTheNameCardWhenItCannotKeepTheName(t *testing.T) {
	u := readyUI(t, false)
	u.startUp()
	u.nameCard.Text = "Ardyn"

	// A file cannot contain launcher.json. This deterministically models
	// the same save failure as a full or read-only data volume.
	blocked := filepath.Join(t.TempDir(), "not-a-folder")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	u.dir = blocked
	u.takeName()
	if u.at != atName || !u.firstRun || u.name.text != "Player" {
		t.Fatalf("after the save failed: screen %d, first %v, name %q", u.at, u.firstRun, u.name.text)
	}
	if !u.msgBad || u.msg == "" {
		t.Fatal("the player was not told that the name could not be saved")
	}
}

func TestWhatPlaySays(t *testing.T) {
	u := readyUI(t, false)
	for _, c := range []struct {
		set   func()
		label string
		can   bool
	}{
		{func() {}, "PLAY", true},
		{func() { u.f.set(status{stage: downloading, version: "0.3.0"}) }, "GETTING THE UPDATE…", false},
		{func() { u.f.set(status{stage: checking}) }, "LOOKING FOR UPDATES…", false},
		{func() { u.f.set(status{stage: failed}) }, "PLAY", false},
		{func() { u.f.set(status{stage: ready, version: "0.2.0", path: os.Args[0]}); u.waiting = true }, "OPENING YOUR WORLD…", false},
		{func() { u.waiting, u.game = false, &proc{} }, "PLAYING…", false},
		{func() { u.game = nil; u.name.text = "" }, "PLAY", false},
	} {
		c.set()
		if label, can := u.playLabel(u.f.status()); label != c.label || can != c.can {
			t.Errorf("PLAY says %q (%v), want %q (%v)", label, can, c.label, c.can)
		}
	}
}

func TestTheContinueCardGrowsWithTheWindow(t *testing.T) {
	for _, c := range []struct {
		h       float32
		compact bool
		want    float32
	}{{720, false, 384}, {600, true, 312}, {500, true, 240}, {1080, false, 480}, {600, false, 300}} {
		if got := homeCard(c.h, c.compact); got != c.want {
			t.Errorf("homeCard(%v, %v) = %v, want %v", c.h, c.compact, got, c.want)
		}
	}
}

func TestWhenAWorldWasLastPlayed(t *testing.T) {
	dir := t.TempDir()
	if !lastPlayed(dir, firstWorld).IsZero() {
		t.Fatal("a world with no saves was played")
	}
	saves := worldDir(worldHome(dir, firstWorld))
	if err := os.MkdirAll(filepath.Join(saves, "chunks"), 0o755); err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 12, 15, 17, 40, 0, 0, time.Local)
	file := filepath.Join(saves, "chunks", "a")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, when, when); err != nil {
		t.Fatal(err)
	}
	if got := lastPlayed(dir, firstWorld); !got.Equal(when) {
		t.Errorf("last played %v, want %v", got, when)
	}
	now := time.Date(2026, 12, 15, 20, 0, 0, 0, time.Local)
	if got := playedWords(when, now); got != "Last played today, 5:40 PM" {
		t.Errorf("%q", got)
	}
	if got := playedWords(time.Time{}, now); got != "Not played yet" {
		t.Errorf("%q", got)
	}
}

func TestHomeHasNoFieldToTypeIn(t *testing.T) {
	u := readyUI(t, false)
	u.show(atHome)
	if len(u.fields()) != 0 {
		t.Error("Home has a field of today: Tab would move it, not the buttons")
	}
}
