package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestReducedMotionDescriptionIncludesFirstPerson(t *testing.T) {
	if !strings.Contains(reducedMotionDescription, "first-person arm motion") {
		t.Errorf("the Settings pane says %q", reducedMotionDescription)
	}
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
	// With one setting, moving stays on it and changes nothing.
	g.press(menuKeys{down: true})
	g.press(menuKeys{next: true})
	g.press(menuKeys{up: true})
	if g.menu.set.row != setReducedMotion || g.settings.ReducedMotion {
		t.Errorf("moving: row %d, reduced motion %v", g.menu.set.row, g.settings.ReducedMotion)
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
	g.menu.pass(menuFade / 2)
	if got := g.menu.shown(); !near(float64(got), 0.5, 1e-6) {
		t.Errorf("halfway through the fade the menu shows %v", got)
	}
	g.menu.pass(menuFade)
	if got := g.menu.shown(); got != 1 {
		t.Errorf("after the fade the menu shows %v", got)
	}
	// A pane opened from the hub does not fade again.
	g.choose(rowProgress)
	if g.menu.shown() != 1 {
		t.Error("a pane faded in again")
	}
	// Closing is at once, and the next Esc fades in again.
	g.escape()
	g.escape()
	g.escape()
	if !g.menu.open || g.menu.shown() != 0 {
		t.Errorf("open again: %v, shown %v", g.menu.open, g.menu.shown())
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
	if err != nil || string(b) != `{"reduced_motion":true}` {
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
