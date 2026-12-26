package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/prefs"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestTheReducedMotionDescriptionIsInTheGuide(t *testing.T) {
	doc, err := os.ReadFile("../../docs/ui.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(doc), reducedMotionDescription) {
		t.Error("the UI guide does not pin the Settings pane's Reduced motion description")
	}
}

func TestSettingsOpensAPaneAndEscGoesBack(t *testing.T) {
	g := fighter()
	g.escape()
	g.choose(rowSettings)
	if g.menu.pane != paneSettings || !g.menu.open {
		t.Fatalf("Settings opened pane %d", g.menu.pane)
	}
	g.escape()
	if g.menu.pane != paneHub || g.menu.row != rowSettings || !g.menu.open {
		t.Errorf("Esc in Settings: pane %d, row %d, open %v; want the hub on Settings", g.menu.pane, g.menu.row, g.menu.open)
	}
}

func TestTheKeysChangeReducedMotion(t *testing.T) {
	g := fighter()
	g.escape()
	g.choose(rowSettings)
	if g.settings.ReducedMotion {
		t.Fatal("reduced motion is on by default")
	}
	g.press(menuKeys{choose: true})
	if !g.settings.ReducedMotion || !g.menu.keys {
		t.Fatal("Enter did not turn reduced motion on")
	}
	g.press(menuKeys{space: true})
	if g.settings.ReducedMotion {
		t.Fatal("Space did not turn reduced motion off")
	}
	g.press(menuKeys{right: true})
	g.press(menuKeys{right: true})
	if !g.settings.ReducedMotion {
		t.Fatal("Right did not pick On")
	}
	g.press(menuKeys{left: true})
	if g.settings.ReducedMotion {
		t.Fatal("Left did not pick Off")
	}
	// Moving round the five rows comes back and changes nothing.
	g.press(menuKeys{down: true})
	g.press(menuKeys{down: true})
	g.press(menuKeys{down: true})
	g.press(menuKeys{down: true})
	g.press(menuKeys{next: true})
	if g.menu.set.row != onPages {
		t.Fatalf("past the last row: row %d, want the buttons that pick the page", g.menu.set.row)
	}
	g.press(menuKeys{next: true})
	if g.menu.set.row != setReducedMotion || g.settings.ReducedMotion {
		t.Errorf("moving: row %d, reduced motion %v", g.menu.set.row, g.settings.ReducedMotion)
	}
}

// A file from before #641 still has the view the player last used. It is
// read, everything else in it is kept, and the next change leaves it out.
func TestAnOldFilesViewIsLeftOutAndTheRestIsKept(t *testing.T) {
	for _, view := range []string{"true", "false"} {
		path := filepath.Join(t.TempDir(), settingsFile)
		old := `{"reduced_motion":true,"windowed":true,"screen_shake_off":true,"third_person":` + view + `,"seen_sparring_card":true,"effects":"low","detail":"medium","ui_size":"large","sound":{"overall":40}}`
		if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
			t.Fatal(err)
		}
		g := fighter()
		g.keepAt, g.settings = path, loadSettings(path)
		check := func(got settings) {
			t.Helper()
			if !got.ReducedMotion || !got.Windowed || !got.SeenSparringCard || got.quality() != impact.Low ||
				g.chosen(setDetail) != 2 || g.chosen(setUISize) != int(uiLarge) || got.Sound.Overall.percent != 40 {
				t.Errorf("third_person %s: the file gives %+v", view, got)
			}
		}
		check(g.settings)
		if !g.settings.NoShake {
			t.Error("Screen shake off was lost")
		}
		g.setReducedMotion(false)
		g.setReducedMotion(true)
		b, err := os.ReadFile(path)
		if err != nil || strings.Contains(string(b), "third_person") {
			t.Errorf("the file is now %q, %v", b, err)
		}
		check(loadSettings(path))
	}
}

func TestReducedMotionStopsShakeAndHitStop(t *testing.T) {
	g := fighter()
	g.things = map[int]*seen{7: {health: 100, most: 100, struck: neverHit}}
	g.setReducedMotion(true)
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 90})
	if g.impact.Now() != 0 || g.impact.Holding() != 0 {
		t.Errorf("with reduced motion a hit shakes %v px and holds %v s", g.impact.Now(), g.impact.Holding())
	}
	g.feel(impact.Ground)
	if g.impact.Now() != 0 || g.impact.Pass(0.1) != 0.1 {
		t.Error("with reduced motion a slam on the ground is felt")
	}
	// Turned on during a shake, it stops the shake at once.
	g.setReducedMotion(false)
	g.feel(impact.Heavy)
	if g.impact.Now() == 0 {
		t.Fatal("with reduced motion off a slam is not felt")
	}
	g.setReducedMotion(true)
	if g.impact.Now() != 0 || g.impact.Holding() != 0 {
		t.Error("turning reduced motion on left a shake under way")
	}
}

func TestTheMenuFadesIn(t *testing.T) {
	g := fighter()
	g.escape()
	if got := g.menu.shown(); got != 0 {
		t.Fatalf("the menu shows %v as Esc opens it", got)
	}
	g.menu.pass(menuFade/2, false)
	if got := g.menu.shown(); !near(float64(got), 0.5, 1e-6) {
		t.Errorf("halfway through the fade the menu shows %v", got)
	}
	g.menu.pass(menuFade, false)
	if got := g.menu.shown(); got != 1 {
		t.Errorf("after the fade the menu shows %v", got)
	}
	// A pane opened from the hub does not fade again.
	g.choose(rowSettings)
	if g.menu.shown() != 1 {
		t.Error("a pane faded in again")
	}
	// Back to the hub, closed, and faded out: the next Esc fades in again.
	g.escape()
	g.escape()
	g.menu.pass(menuFade, false)
	g.escape()
	if !g.menu.open || g.menu.closing || g.menu.shown() != 0 {
		t.Errorf("open again: %v, closing %v, shown %v", g.menu.open, g.menu.closing, g.menu.shown())
	}
}

func TestTheMenuFadesOutAndTheGameHasItsInputBack(t *testing.T) {
	g := fighter()
	g.escape()
	g.menu.pass(menuFade, false)
	g.escape() // Esc in the hub goes back to play
	if g.menu.open || g.inMenu() {
		t.Fatal("the closed menu still holds the game")
	}
	if !g.menu.closing || !g.menu.drawn() || g.menu.shown() != 1 {
		t.Fatalf("closing %v, drawn %v, shown %v: want a fade out from whole", g.menu.closing, g.menu.drawn(), g.menu.shown())
	}
	if !g.changingMode {
		t.Error("the key or click that closed the menu could also be a blow")
	}
	if g.wantsMouse(true, false) != true {
		t.Error("the mouse is not given back while the menu fades out")
	}
	// The keys during the fade are the game's, not the menu's.
	row := g.menu.row
	g.press(menuKeys{down: true, choose: true})
	if g.menu.row != row || g.menu.open || g.menu.asking || g.menu.quit || g.menu.keys {
		t.Errorf("a key reached the menu fading out: row %d, open %v, asking %v", g.menu.row, g.menu.open, g.menu.asking)
	}
	g.choose(rowExit) // a click on a row cannot reach it either
	if g.menu.asking || g.menu.open {
		t.Error("a click on a row reached the menu fading out")
	}
	g.menu.pass(menuFade/2, false)
	if got := g.menu.shown(); !near(float64(got), 0.5, 1e-6) {
		t.Errorf("halfway through the fade out the menu shows %v", got)
	}
	g.menu.pass(menuFade, false)
	if g.menu.closing || g.menu.drawn() || g.menu.shown() != 0 {
		t.Errorf("after the fade out: closing %v, drawn %v, shown %v", g.menu.closing, g.menu.drawn(), g.menu.shown())
	}
}

func TestResumeFadesOutLikeEsc(t *testing.T) {
	g := fighter()
	g.escape()
	g.menu.pass(menuFade, false)
	g.choose(rowResume)
	if g.menu.open || !g.menu.closing || !g.changingMode {
		t.Errorf("Resume: open %v, closing %v, settled %v", g.menu.open, g.menu.closing, g.changingMode)
	}
}

func TestEscDuringTheFadeOutOpensTheMenuFromWhereItIs(t *testing.T) {
	g := fighter()
	g.escape()
	g.menu.pass(menuFade, false)
	g.choose(rowSettings)
	g.escape() // back to the hub
	g.escape() // closed
	g.menu.pass(menuFade/4, false)
	g.escape()
	if !g.menu.open || g.menu.closing || g.menu.row != rowResume || g.menu.pane != paneHub {
		t.Fatalf("open %v, closing %v, row %d, pane %d", g.menu.open, g.menu.closing, g.menu.row, g.menu.pane)
	}
	if got := g.menu.shown(); !near(float64(got), 0.75, 1e-6) {
		t.Errorf("the menu opened again at %v, want 0.75 where the fade out was", got)
	}
}

func TestAMenuClosedBeforeItShowedDoesNotFadeOut(t *testing.T) {
	g := fighter()
	g.escape()
	g.escape()
	if g.menu.closing || g.menu.drawn() {
		t.Error("a menu that never showed fades out")
	}
}

func TestAnotherMenuEndsTheFadeOut(t *testing.T) {
	g := fighter()
	g.escape()
	g.menu.pass(menuFade, false)
	g.escape()
	g.at.menu = true // the hearth's menu opened on T
	g.menu.pass(0.001, g.inMenu())
	if g.menu.closing || g.menu.drawn() {
		t.Error("the game menu still fades out over the hearth's menu")
	}
}

func TestReducedMotionOpensTheMenuAtOnce(t *testing.T) {
	g := fighter()
	g.settings.ReducedMotion = true
	g.escape()
	if got := g.menu.shown(); got != 1 {
		t.Errorf("with reduced motion the menu shows %v as it opens", got)
	}
}

func TestReducedMotionClosesTheMenuAtOnce(t *testing.T) {
	g := fighter()
	g.settings.ReducedMotion = true
	g.escape()
	g.escape()
	if g.menu.open || g.menu.closing || g.menu.drawn() {
		t.Errorf("with reduced motion: open %v, closing %v", g.menu.open, g.menu.closing)
	}
}

func TestSettingsAreKeptBetweenGames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Emberkeep", settingsFile)
	if got := loadSettings(path); got != (settings{}) {
		t.Fatalf("no file gives %+v, want the defaults", got)
	}
	g := fighter()
	g.keepAt = path
	g.setReducedMotion(true)
	if got := loadSettings(path); !got.ReducedMotion {
		t.Fatal("turning reduced motion on was not kept")
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != `{"reduced_motion":true,"screen_shake_off":false,"seen_sparring_card":false}` {
		t.Errorf("the file holds %q, %v", b, err)
	}
	if _, err := os.Stat(path + ".new"); !os.IsNotExist(err) {
		t.Error("the file being written was left behind")
	}
	g.setReducedMotion(false)
	if got := loadSettings(path); got.ReducedMotion {
		t.Error("turning reduced motion off was not kept")
	}
}

func TestABrokenSettingsFileGivesTheDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), settingsFile)
	for _, body := range []string{"", "{", "not json", `{"reduced_motion":"yes"}`, "[]"} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings(path); got != (settings{}) {
			t.Errorf("%q gives %+v, want the defaults", body, got)
		}
	}
	if got := loadSettings(""); got != (settings{}) {
		t.Errorf("no folder gives %+v", got)
	}
}

func TestAPictureSavesNoSettings(t *testing.T) {
	g := fighter() // keepAt is "", as for -screenshot
	g.setReducedMotion(true)
	if err := saveSettings("", g.settings); err != nil {
		t.Errorf("saving with no path: %v", err)
	}
}

// The launcher writes the game's settings file: every choice it can make is
// one the game reads as the same choice, and the two start alike.
func TestTheGameReadsWhatTheLauncherChose(t *testing.T) {
	path := filepath.Join(t.TempDir(), settingsFile)
	same := func(when string) {
		t.Helper()
		g, l := loadSettings(path), prefs.Load(path)
		if g.Windowed != l.Windowed || g.ReducedMotion != l.ReducedMotion ||
			int(g.quality()) != l.Effects || detailChoice(g.detailQuality()) != l.Detail {
			t.Errorf("%s: the game reads %+v, the launcher shows %+v", when, g, l)
		}
	}
	same("no file")
	for i := range prefs.DetailWords {
		if err := prefs.SetDetail(path, i); err != nil {
			t.Fatal(err)
		}
		if got := detailChoice(loadSettings(path).detailQuality()); got != i {
			t.Errorf("Detail %s is read as button %d", prefs.DetailWords[i], got)
		}
	}
	for i := range prefs.EffectsWords {
		if err := prefs.SetEffects(path, i); err != nil {
			t.Fatal(err)
		}
		if got := int(loadSettings(path).quality()); got != i {
			t.Errorf("Effects %s is read as button %d", prefs.EffectsWords[i], got)
		}
	}
	for _, set := range []func(string, bool) error{prefs.SetWindowed, prefs.SetReducedMotion} {
		if err := set(path, true); err != nil {
			t.Fatal(err)
		}
		same("after a change")
	}
}

func TestFullScreenIsKeptForTheNextGame(t *testing.T) {
	path := filepath.Join(t.TempDir(), settingsFile)
	g := &game{keepAt: path, settings: loadSettings(path)}
	if g.settings.Windowed {
		t.Fatal("a new game starts in a window")
	}
	g.setWindowed(false) // as each frame does: nothing changed, so nothing is written
	if _, err := os.Stat(path); err == nil {
		t.Error("the file was written with no change")
	}
	g.setWindowed(true)
	if !prefs.Load(path).Windowed {
		t.Error("F11 to a window was not kept")
	}
	g.setWindowed(false)
	if prefs.Load(path).Windowed {
		t.Error("F11 back to full screen was not kept")
	}
}
