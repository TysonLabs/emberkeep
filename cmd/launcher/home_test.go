package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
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

func TestHomeFitsEveryWindow(t *testing.T) {
	for _, c := range [][2]float32{{1280, 720}, {1024, 600}, {1100, 680}, {1099, 900}, {1706, 720}, {2048, 1152}} {
		z := homeLayout(c[0], c[1])
		inside := func(what string, r, box kit.Rect) {
			if r.X < box.X || r.Y < box.Y || r.X+r.W > box.X+box.W || r.Y+r.H > box.Y+box.H {
				t.Errorf("%v: %s %v is not inside %v", c, what, r, box)
			}
		}
		inside("the card", z.card, kit.Rect{X: sideWidth(c[0]), Y: c[1] * 0.4, W: c[0] - sideWidth(c[0]), H: c[1] * 0.6})
		words := kit.Rect{X: z.left, Y: z.card.Y, W: z.wide, H: z.card.H}
		for what, r := range map[string]kit.Rect{"PLAY": z.play, "Play with Family": z.family, "the news": z.pill} {
			inside(what, r, words)
		}
		inside("the picture", z.picture, z.card)
		if z.picture.X < z.left+z.wide || z.play.X+z.play.W > z.family.X || z.play.Y+z.play.H > z.pill.Y || z.played+20 > z.play.Y || z.title+float32(z.titleSize) > z.played {
			t.Errorf("%v: parts of Home overlap: %+v", c, z)
		}
	}
}

func TestHomeNeverShowsAnAddress(t *testing.T) {
	u := readyUI(t, false)
	for said, want := range map[string]string{
		"The game stopped: dial tcp 192.168.1.20:27400: connection refused": "The game stopped: dial tcp that game: connection refused",
		"No answer from 10.0.0.9":                "No answer from that game",
		"No answer from [fe80::1%en0]:27400":     "No answer from that game",
		"No answer from family.example:27400":    "No answer from that game",
		"Version 2.6.0 of the world, at 5:40 PM": "Version 2.6.0 of the world, at 5:40 PM",
	} {
		u.say(said, true)
		if line, _ := u.homeLine(u.f.status()); line != want {
			t.Errorf("Home says %q, want %q", line, want)
		}
	}
	// With nothing to say, Home says nothing: no notice leads it.
	u.say("", false)
	if line, _ := u.homeLine(u.f.status()); line != "" {
		t.Errorf("Home says %q", line)
	}
}

func TestTheFirstWorldIsMadeFromHome(t *testing.T) {
	u := readyUI(t, false)
	if !u.noWorld() {
		t.Fatal("a new launcher has a world")
	}
	u.newWorld()
	if u.at != atWorldName || !u.starting {
		t.Fatalf("New world opened screen %d", u.at)
	}
	u.escape()
	if u.at != atHome {
		t.Fatalf("Esc went to screen %d, want Home", u.at)
	}
	u.newWorld()
	u.wname.text = "Pine Hollow"
	u.nameWorld()
	if u.at != atHome || u.noWorld() || len(u.worlds) != 1 || u.world != firstWorld || u.named(firstWorld) != "Pine Hollow" {
		t.Fatalf("after the name: screen %d, worlds %v, chosen %q", u.at, u.worlds, u.world)
	}
	if again := newUI(u.f, u.dir); again.noWorld() || again.named(firstWorld) != "Pine Hollow" {
		t.Error("the first world was not kept")
	}
	// A player who has a world from before, never renamed, goes on with it.
	old := readyUI(t, false)
	saves := worldDir(worldHome(old.dir, firstWorld))
	if err := os.MkdirAll(saves, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(saves, saveFile), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if old.noWorld() {
		t.Error("a saved world was taken for none")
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

func TestTheNameCardFits(t *testing.T) {
	for _, c := range [][2]float32{{1280, 720}, {1024, 600}, {2048, 1152}} {
		for _, first := range []bool{true, false} {
			r := nameCardAt(c[0], c[1], first)
			if r.X < 0 || r.Y < 0 || r.X+r.W > c[0] || r.Y+r.H > c[1]-20 {
				t.Errorf("%v, first %v: %v", c, first, r)
			}
		}
	}
}

func TestPlayerChipDismissesHiddenQuestions(t *testing.T) {
	u := readyUI(t, false)
	u.firstRun = false
	u.show(atHosting)
	u.ff.stopAsk = true
	u.openName()
	u.escape()
	if u.at != atHome || u.ff.stopAsk {
		t.Fatal("Esc answered a hidden question")
	}
	u.openSettings(tabFiles)
	u.startMove()
	u.openName()
	u.escape()
	if u.at != atHome || u.moving {
		t.Fatal("Esc closed the hidden folder row")
	}
}

func TestHomeHidesFailedLookup(t *testing.T) {
	u := readyUI(t, false)
	u.say("The game stopped: could not reach the server at family.example:80: dial tcp: lookup family.example: no such host", true)
	if line, _ := u.homeLine(status{}); strings.Contains(line, "family.example") {
		t.Fatal(line)
	}
}

func TestUnplayedDefaultNameSurvivesRestart(t *testing.T) {
	u := readyUI(t, false)
	if err := u.save(); err != nil {
		t.Fatal(err)
	}
	u = newUI(u.f, u.dir)
	if !u.noWorld() {
		t.Fatal("saving a player created a world")
	}
	u.newWorld()
	u.wname.text = firstName
	u.nameWorld()
	again := newUI(u.f, u.dir)
	if again.noWorld() {
		t.Fatal("the named world became a placeholder")
	}
	again.newWorld()
	if again.renaming {
		t.Fatal("New world would rename the existing world")
	}
}
