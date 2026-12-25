package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// port makes the launcher believe, for one test, that a server does or
// does not answer on this computer already.
func port(t *testing.T, busy bool) {
	t.Helper()
	old := portBusy
	portBusy = func(string) bool { return busy }
	t.Cleanup(func() { portBusy = old })
}

func TestAGamePlayedAloneIsPlayedOnAServerOfItsOwn(t *testing.T) {
	port(t, false)
	t.Setenv(actEnv, "server")
	u := readyUI(t, true)
	u.alone()
	if u.srv == nil || !u.solo || !u.waiting || u.game != nil || u.at != atHome {
		t.Fatalf("after PLAY ALONE: server %v, solo %v, waiting %v: %q", u.srv != nil, u.solo, u.waiting, u.msg)
	}
	srv := u.srv
	// Pressed again while the world opens: nothing more is started.
	if u.alone(); u.srv != srv || u.game != nil {
		t.Error("a second press started something")
	}
	t.Setenv(actEnv, "game")
	var game *proc
	u.settle(t, "the game to start", func() bool { game = u.game; return game != nil })
	if u.waiting || u.srv != srv {
		t.Error("the game started without its server")
	}
	u.settle(t, "the game to end and the server to stop", func() bool { return u.game == nil && u.srv == nil })
	if said := game.said.lastLine(); !strings.HasPrefix(said, "-name Player -join 127.0.0.1:27400 -key ") || !strings.HasSuffix(said, "|") {
		t.Errorf("the game was started with %q", said)
	}
	if over, _ := srv.ended(); !over {
		t.Error("the server still runs")
	}
	// The server listened on this computer only, with no password, and was
	// asked to stop: it saved.
	ended, err := os.ReadFile(filepath.Join(worldDir(u.dir), "ended"))
	if err != nil || !strings.Contains(string(ended), "-stop-with-stdin -addr 127.0.0.1:27400\n") || !strings.HasSuffix(string(ended), "\n") {
		t.Errorf("the server was started with %q, %v", ended, err)
	}
	if _, err := os.Stat(filepath.Join(worldDir(u.dir), "journal")); err == nil {
		t.Error("a playtest journal is kept with the setting off") // #622
	}
	if u.solo || u.waiting || u.msgBad || u.msg != "Your world is saved." || u.at != atHome {
		t.Errorf("afterwards: solo %v, %q", u.solo, u.msg)
	}
	if hostedBy(worldDir(u.dir)) != "0.2.0" {
		t.Error("the version that opened the world was not noted")
	}
}

func TestPlayingAloneWhenThereIsAServerAlready(t *testing.T) {
	// One that this launcher hosts: the game is played there.
	port(t, true)
	t.Setenv(actEnv, "server")
	u := readyUI(t, true)
	u.hostPass.text = "hearth"
	u.host(u.hostPass.text)
	hosted := u.srv
	u.settle(t, "the server to listen", func() bool { l, _ := u.info.state(); return l })
	t.Setenv(actEnv, "game")
	u.alone()
	game := u.game
	if game == nil || u.solo || u.srv != hosted {
		t.Fatalf("PLAY ALONE while hosting: %q", u.msg)
	}
	u.settle(t, "the game to end", func() bool { return u.game == nil })
	if said := game.said.lastLine(); !strings.Contains(said, "-join 127.0.0.1:27400") || !strings.HasSuffix(said, "|hearth") {
		t.Errorf("the game was started with %q", said)
	}
	if u.srv != hosted {
		t.Error("the hosted server was stopped when the game was closed")
	}
	u.stopServer()

	// One that something else runs: nothing is started, and the world is
	// not opened a second time.
	u = readyUI(t, true)
	u.alone()
	if u.srv != nil || u.game != nil || !u.msgBad || !strings.Contains(u.msg, "already open") {
		t.Errorf("with another server on this computer: %q", u.msg)
	}
}

func TestPlayingAloneWhenTheWorldCannotBeOpened(t *testing.T) {
	port(t, false)
	t.Setenv(actEnv, "busy") // a server that ends at once with an error
	u := readyUI(t, true)
	u.alone()
	u.settle(t, "the server to end", func() bool { return u.srv == nil })
	if u.game != nil || u.solo || u.waiting || !u.msgBad || u.at != atHome {
		t.Errorf("after a server that could not start: solo %v, waiting %v, %q", u.solo, u.waiting, u.msg)
	}
	// It can be tried again.
	t.Setenv(actEnv, "server")
	if u.alone(); u.srv == nil {
		t.Errorf("a second try started nothing: %q", u.msg)
	}
	u.endSolo()

	// A version with no server program plays as before, and says that
	// nothing is saved.
	t.Setenv(actEnv, "game")
	u = readyUI(t, false)
	u.alone()
	if u.game == nil || u.srv != nil || !strings.Contains(u.msg, "cannot save") {
		t.Errorf("with no server program: %q", u.msg)
	}
	u.settle(t, "the game to end", func() bool { return u.game == nil })
}

func TestTheWindowForChoosingAFolder(t *testing.T) {
	none := func(string) (string, error) { return "", errors.New("not found") }
	has := func(which string) func(string) (string, error) {
		return func(name string) (string, error) {
			if name == which {
				return "/usr/bin/" + name, nil
			}
			return "", errors.New("not found")
		}
	}
	name, args, err := pickCommand("darwin", "", none)
	if err != nil || name != "/usr/bin/osascript" || len(args) != 2 || !strings.Contains(args[1], "choose folder") {
		t.Errorf("on a Mac: %s %q, %v", name, args, err)
	}
	name, args, err = pickCommand("windows", `D:\Win`, none)
	if err != nil || !strings.HasPrefix(name, `D:\Win`) || !strings.HasSuffix(name, "powershell.exe") || args[len(args)-1] != windowsPick || args[len(args)-2] != "-Command" {
		t.Errorf("on Windows: %s %q, %v", name, args, err)
	}
	if name, _, err = pickCommand("windows", "", none); err != nil || !strings.Contains(name, "Windows") {
		t.Errorf("on Windows with no SystemRoot: %s, %v", name, err)
	}
	if name, args, err = pickCommand("linux", "", has("zenity")); err != nil || name != "/usr/bin/zenity" || args[1] != "--directory" {
		t.Errorf("with zenity: %s %q, %v", name, args, err)
	}
	if name, _, err = pickCommand("linux", "", has("kdialog")); err != nil || name != "/usr/bin/kdialog" {
		t.Errorf("with kdialog: %s, %v", name, err)
	}
	if _, _, err = pickCommand("linux", "", none); !errors.Is(err, errNoPicker) {
		t.Errorf("with neither: %v", err)
	}

	root := t.TempDir()
	for out, want := range map[string]string{
		root + "/Games/\n":                    filepath.Join(root, "Games"),
		"\ufeff" + root + "\r\n":              root,
		root + "\nsomething else\n":           root,
		"":                                    "",
		"\n":                                  "",
		"Games":                               "",
		"User canceled.":                      "",
		root + strings.Repeat("x", 4*pathMax): "",
	} {
		if got := picked([]byte(out)); got != want {
			t.Errorf("%q was read as %q, want %q", out, got, want)
		}
	}

	// The folder goes in the field; MOVE is still the player's to press.
	u := readyUI(t, true)
	u.took(pick{dir: filepath.Join(root, "Games")})
	if u.path.text != filepath.Join(root, "Games") || u.msgBad || !strings.Contains(u.msg, filepath.Join(root, "Games", "Emberkeep")) {
		t.Errorf("a chosen folder: field %q, %q", u.path.text, u.msg)
	}
	u.path.text = "kept"
	u.took(pick{})
	if u.path.text != "kept" || u.msg != "" {
		t.Errorf("a window closed without a choice: field %q, %q", u.path.text, u.msg)
	}
	// The answer is taken when it comes, and the window can be opened again.
	u.picker = &picker{done: make(chan pick, 1)}
	u.chosen()
	if u.picker == nil {
		t.Fatal("the window was forgotten before it answered")
	}
	u.picker.done <- pick{dir: root}
	u.chosen()
	if u.picker != nil || u.path.text != root {
		t.Errorf("after the answer: field %q", u.path.text)
	}
}

func TestPuttingACopyBackFromTheWindow(t *testing.T) {
	port(t, false)
	t.Setenv(actEnv, "server")
	u := readyUI(t, true)
	save := filepath.Join(worldDir(u.dir), "world.emberkeep")
	os.MkdirAll(worldDir(u.dir), 0o755)

	// No world yet.
	u.backUpNow()
	if u.msgBad || !strings.Contains(u.msg, "no world yet") || len(backups(u.dir)) != 0 {
		t.Fatalf("BACK UP NOW with no world: %q", u.msg)
	}
	os.WriteFile(save, []byte("the castle"), 0o600)
	u.backUpNow()
	list := backups(u.dir)
	if u.msgBad || len(list) != 1 {
		t.Fatalf("BACK UP NOW: %q, %v", u.msg, list)
	}
	// Pressed again at once: the child is not shown an error. In the same
	// second it makes no copy ("a moment ago"); on a slow machine the clock
	// may tick between the presses, and then it makes a second copy by hand.
	u.backUpNow()
	again := len(backups(u.dir)) - len(list)
	if u.msgBad || again < 0 || again > 1 || (again == 0) != strings.Contains(u.msg, "a moment ago") {
		t.Errorf("BACK UP NOW twice: %q, %d more copies", u.msg, again)
	}
	os.WriteFile(save, []byte("the castle, fallen"), 0o600)

	u.at = atHost
	u.showBackups(u.world)
	if u.at != atBackups || u.backTo != atHost {
		t.Fatalf("the screen: %v, back to %v", u.at, u.backTo)
	}
	// Not while a server has the world open: it would save over it.
	u.host(u.hostPass.text)
	u.restoring = list[0]
	u.restore()
	if !u.msgBad || !strings.Contains(u.msg, "Stop your server") || u.restoring != "" {
		t.Errorf("with a server running: %q", u.msg)
	}
	u.stopServer()
	port(t, true)
	u.restoring = list[0]
	u.restore()
	if !u.msgBad || !strings.Contains(u.msg, "A server is running") {
		t.Errorf("with another server running: %q", u.msg)
	}
	if data, _ := os.ReadFile(save); string(data) != "the castle, fallen" {
		t.Fatalf("a restore that was refused changed the world to %q", data)
	}
	port(t, false)
	u.askedAt = time.Now() // an answer from a moment ago does not hold a restore back
	u.askedBusy = true
	u.restoring = list[0]
	u.restore()
	if data, _ := os.ReadFile(save); u.msgBad || string(data) != "the castle" || !strings.Contains(u.msg, "you made it") {
		t.Errorf("the restore: %q, the world is %q", u.msg, data)
	}
	// The copy by hand (two if the clock ticked between the presses), the
	// one made before the server opened the world, and the one made before
	// the restore.
	if got := backups(u.dir); len(got) != 3+again {
		t.Errorf("after the restore the copies are %v", got)
	}
	// With nothing chosen, nothing happens.
	u.say("", false)
	u.restore()
	if u.msg != "" {
		t.Errorf("a restore of nothing: %q", u.msg)
	}
}
