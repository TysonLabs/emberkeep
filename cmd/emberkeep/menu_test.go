package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestEveryViewSaysEscOpensTheMenu(t *testing.T) {
	for _, c := range []struct {
		name string
		game game
	}{
		{"on foot", game{}},
		{"flying", game{flying: true}},
	} {
		help := c.game.controlHelp()
		if !strings.Contains(help, "Esc menu") {
			t.Errorf("%s help does not say Esc menu: %q", c.name, help)
		}
	}
}

// The first line of the debug text fills a window 1920 wide (1870 of its
// pixels), so the block is named in the second line, which has room.
func TestTheBlockIsNamedWhereTheDebugTextHasRoom(t *testing.T) {
	const fits = 250 // letters of 18 pixels high in 1920
	first := (&game{mode: fighting}).controlHelp()
	for _, line := range []string{first, fightHelp} {
		if len(line) > fits {
			t.Errorf("a line of %d letters runs out of the window: %q", len(line), line)
		}
	}
	if !strings.Contains(fightHelp, "Hold right click block") || !strings.Contains(first, "R drink a potion") {
		t.Errorf("the debug text leaves out the block or the potion: %q, %q", first, fightHelp)
	}
}

func TestEscOpensTheMenuAndClosesTheInnermostThing(t *testing.T) {
	g := fighter()
	g.escape()
	if !g.menu.open || g.menu.row != rowResume || !g.inMenu() {
		t.Fatalf("Esc in play: open %v on row %d", g.menu.open, g.menu.row)
	}
	g.choose(rowExit)
	if !g.menu.asking || g.menu.leave {
		t.Fatal("Save and Exit did not ask first, with Stay on the keys")
	}
	g.escape()
	if g.menu.asking || !g.menu.open || g.menu.row != rowExit {
		t.Errorf("Esc in the question: asking %v, open %v, row %d; want back on Save and Exit", g.menu.asking, g.menu.open, g.menu.row)
	}
	g.escape()
	if g.menu.open || g.inMenu() {
		t.Error("Esc in the menu did not go back to play")
	}
	if !g.changingMode {
		t.Error("the click that closes the menu could also be a blow")
	}
	if g.menu.quit {
		t.Error("Esc ended the game")
	}
}

func TestEscClosesTheHearthMenuFirst(t *testing.T) {
	g := fighter()
	g.at.menu = true
	g.escape()
	if g.at.menu || g.menu.open {
		t.Fatalf("hearth %v, game menu %v: want both shut", g.at.menu, g.menu.open)
	}
	g.escape()
	if !g.menu.open {
		t.Error("the next Esc did not open the game menu")
	}
}

func TestTheKeysMoveOverEveryRow(t *testing.T) {
	g := fighter()
	g.escape()
	g.press(menuKeys{down: true})
	if g.menu.row != rowSettings || !g.menu.keys {
		t.Fatalf("Down from Resume went to row %d, want Settings", g.menu.row)
	}
	g.press(menuKeys{down: true})
	if g.menu.row != rowExit {
		t.Fatalf("Down from Settings went to row %d, want Save and Exit", g.menu.row)
	}
	g.press(menuKeys{down: true})
	if g.menu.row != rowResume {
		t.Errorf("Down from the last row went to %d, want Resume", g.menu.row)
	}
	g.press(menuKeys{back: true})
	if g.menu.row != rowExit {
		t.Errorf("Shift+Tab from Resume went to %d", g.menu.row)
	}
	for i := 0; i < 2; i++ { // Save and Exit up to Resume
		g.press(menuKeys{up: true})
	}
	g.press(menuKeys{choose: true})
	if g.menu.open {
		t.Error("Enter on Resume did not go back to play")
	}
}

func TestARowNotBuiltIsSkipped(t *testing.T) {
	was := menuRow[rowSettings].works
	menuRow[rowSettings].works = false
	defer func() { menuRow[rowSettings].works = was }()
	if got := nextRow(rowResume, 1, (&game{}).rowShown); got != rowExit {
		t.Errorf("Down past Resume went to row %d, want Save and Exit", got)
	}
	g := fighter()
	g.escape()
	g.choose(rowSettings)
	if g.menu.pane != paneHub || g.menu.row != rowResume {
		t.Error("a row not built yet could be chosen")
	}
}

func TestOnlyAltEnterDoesNotChooseAGameMenuItem(t *testing.T) {
	for _, c := range []struct {
		alt, keypad bool
	}{{false, false}, {false, true}, {true, false}, {true, true}} {
		g := fighter()
		g.escape() // Resume has the keys; choosing it closes the menu.
		g.press(menuKeys{choose: enterChooses(c.alt, !c.keypad, c.keypad)})
		if gotOpen := g.menu.open; gotOpen != c.alt {
			t.Errorf("Alt %v, keypad %v: menu open %v, want %v", c.alt, c.keypad, gotOpen, c.alt)
		}
	}
}

func TestLeavingNeedsTheSecondChoice(t *testing.T) {
	g := fighter()
	g.escape()
	g.press(menuKeys{up: true})
	g.press(menuKeys{choose: true})
	g.press(menuKeys{choose: true}) // Enter right away keeps the player in
	if g.menu.quit || g.menu.asking || !g.menu.open || g.menu.row != rowExit {
		t.Fatalf("Enter on Stay: quit %v, asking %v", g.menu.quit, g.menu.asking)
	}
	g.press(menuKeys{choose: true})
	g.press(menuKeys{right: true})
	if !g.menu.leave {
		t.Fatal("Right did not move to leaving")
	}
	g.press(menuKeys{choose: true})
	if !g.menu.quit {
		t.Error("choosing Save and Exit did not end the game")
	}
}

func TestTheMenuFreesTheMouse(t *testing.T) {
	g := fighter()
	if !g.wantsMouse(true, false) {
		t.Fatal("the mouse is free with the view toggled to it")
	}
	g.escape()
	if g.wantsMouse(true, false) {
		t.Error("the mouse turns the view behind the menu")
	}
	g.escape()
	if !g.wantsMouse(true, false) {
		t.Error("closing the menu did not give the mouse back")
	}
}

func TestWhereThePlayerPlays(t *testing.T) {
	for _, c := range []struct {
		join string
		want where
	}{
		{"", aloneNoSave},
		{"127.0.0.1:27400", aloneSaved},
		{"localhost:27400", aloneSaved},
		{"[::1]:27400", aloneSaved},
		{"127.0.0.1", aloneSaved},
		{"192.168.1.20", friends},
		{"castle.example:27400", friends},
	} {
		if got := playingWhere(c.join); got != c.want {
			t.Errorf("%q: %d, want %d", c.join, got, c.want)
		}
	}
	if aloneNoSave.exitLabel() != "Exit" || aloneSaved.exitLabel() != "Save and Exit" {
		t.Error("the leaving row is not named for whether the world is saved")
	}
	if _, line := aloneNoSave.question(); line != "This world won't be saved." {
		t.Errorf("an unsaved world says %q", line)
	}
	if friends.about(proto.Land) != "On a friend's server" || aloneSaved.about(proto.Grounds) != "Playing alone · Training grounds" {
		t.Error("the strip says the wrong place")
	}
}

// Red means that something is lost: only a world that is not saved.
func TestLeavingIsRedOnlyWhenTheWorldIsLost(t *testing.T) {
	for w, want := range map[where]ui.Kind{aloneNoSave: ui.Destructive, aloneSaved: ui.Quiet, friends: ui.Quiet} {
		if got := w.exitKind(); got != want {
			t.Errorf("%s: kind %v, want %v", w.exitLabel(), got, want)
		}
	}
}

// A page has one main button: Join when a friend asked, or Start!.
func TestStartIsQuietBesideJoin(t *testing.T) {
	if startKind(false) != ui.Primary || startKind(true) != ui.Quiet {
		t.Error("Start! is not the one main button, or is one beside Join")
	}
}

func TestMenuRowsShrinkToFitTheWindow(t *testing.T) {
	for _, c := range []struct{ screen, want float32 }{{720, ui.RowHeight}, {1440, ui.RowHeight}, {640, 49.14}, {600, menuRowLeast}} {
		if got := menuRowHeight(c.screen, 7); !near(float64(got), float64(c.want), 0.1) {
			t.Errorf("at %v tall a row is %v, want %v", c.screen, got, c.want)
		}
	}
}

func TestAScreenshotSizeIsAWindowTheGameCanHave(t *testing.T) {
	for s, ok := range map[string]bool{"1920x1080": true, "1024x600": true, "3840x2160": true, "1023x600": false, "1920": false, "x1080": false, "1920x": false, "4000x2000": false, "a×b": false, "1920x1080x2": false} {
		w, h, got := parseSize(s)
		if got != ok || (ok && (w < 1024 || h < 600)) {
			t.Errorf("parseSize(%q) = %d, %d, %v", s, w, h, got)
		}
	}
}
