package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/lan"
)

// windowEnv runs the test that needs a window, which a build computer may
// not have:
//
//	EMBERKEEP_WINDOW_TEST=1 go test ./cmd/launcher -run TestTwoEnters
//
// With a folder in EMBERKEEP_WINDOW_PICTURES it saves what it saw.
const (
	windowEnv   = "EMBERKEEP_WINDOW_TEST"
	picturesEnv = "EMBERKEEP_WINDOW_PICTURES"
)

// The Enter that asks a question must not also answer it. The keyboard was
// on the part by its number, and YES got the number of the button that
// asked (Astra's review of #541).
func TestTwoEntersNeverAnswerYes(t *testing.T) {
	if os.Getenv(windowEnv) == "" {
		t.Skip("set " + windowEnv + "=1 to press keys in a real window")
	}
	// A window belongs to the main thread, which a test does not have.
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), actEnv+"=window")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// pressKeys is the launcher in a hidden window with its keys pressed.
func pressKeys() {
	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, format+"\n", a...)
		os.Exit(1)
	}
	dir, err := os.MkdirTemp("", "launcher-keys")
	if err != nil {
		fail("%v", err)
	}
	defer os.RemoveAll(dir)
	os.Setenv(actEnv, "busy") // a program it starts by mistake ends at once: it is this one
	portBusy = func(string) bool { return false }
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHidden | rl.FlagWindowUndecorated)
	rl.InitWindow(kit.MinWidth, kit.MinHeight, "Emberkeep test")
	defer rl.CloseWindow()

	f := &flow{}
	f.set(status{stage: ready, version: "0.2.0", path: os.Args[0], server: os.Args[0]})
	u := newUI(f, dir)
	u.firstRun = false
	u.kit = kit.Load(1)
	u.kit.Use(slate)
	u.art = loadArt()
	frame := func() {
		rl.BeginDrawing()
		u.frame()
		rl.EndDrawing()
	}
	press := func(key int32) {
		for _, kind := range []uint32{2, 1} { // raylib's INPUT_KEY_DOWN, INPUT_KEY_UP
			rl.PlayAutomationEvent(rl.AutomationEvent{Type: kind, Params: [4]int32{key}})
			frame()
		}
	}
	shot := func(name string) {
		if to := os.Getenv(picturesEnv); to != "" {
			frame()
			frame() // what is read back is the frame before
			img := rl.LoadImageFromScreen()
			rl.ExportImage(*img, filepath.Join(to, name+".png"))
			rl.UnloadImage(img)
		}
	}
	// ask goes with Tab to the part that asks, and presses Enter once.
	ask := func(what string, tabs int, asked func() bool) {
		frame()
		for range tabs {
			press(rl.KeyTab)
		}
		press(rl.KeyEnter)
		if !asked() {
			fail("part %d of the screen is not %s", tabs, what)
		}
	}

	hosted := &proc{}
	hosting := func() {
		u.srv, u.info = hosted, &served{listening: true, addrs: []string{"192.168.1.20:27400"}}
		u.ff.stopAsk = false
		u.show(atHosting)
	}
	for _, answer := range []int32{rl.KeyEnter, rl.KeyEscape} {
		hosting()
		ask("STOP HOSTING", 3, func() bool { return u.ff.stopAsk }) // after COPY and PLAY
		shot("stop")
		press(answer)
		if u.srv != hosted || u.ff.stopAsk || u.at != atHosting {
			fail("STOP HOSTING, then key %d: server %v, asked %v, screen %d", answer, u.srv != nil, u.ff.stopAsk, u.at)
		}
	}
	u.info.addrs = nil
	shot("hosting-apart")

	// A server for one player: Friends does not offer it.
	u.solo, u.game = true, hosted
	u.goTo(spotFriends)
	shot("friends-solo")
	u.srv, u.info, u.solo, u.game = nil, nil, false, nil

	land := worldDir(dir)
	if err := os.MkdirAll(land, 0o755); err != nil {
		fail("%v", err)
	}
	file := filepath.Join(land, "land.world")
	os.WriteFile(file, []byte("old"), 0o644)
	if _, err := copyWorld(dir, byHand, time.Now()); err != nil {
		fail("%v", err)
	}
	os.WriteFile(file, []byte("new"), 0o644)
	for _, answer := range []int32{rl.KeyEnter, rl.KeyEscape} {
		u.show(atWorlds)
		u.showBackups(u.world)
		ask("PUT BACK", 1, func() bool { return u.restoring != "" })
		shot("restore")
		press(answer)
		if b, _ := os.ReadFile(file); u.restoring != "" || u.at != atBackups || string(b) != "new" {
			fail("PUT BACK, then key %d: asked %q, screen %d, world %q, %q", answer, u.restoring, u.at, b, u.msg)
		}
	}

	u.worlds = append(u.worlds, world{ID: "w1", Name: "Stonehaven"})
	for _, answer := range []int32{rl.KeyEnter, rl.KeyEscape} {
		u.show(atWorlds)
		u.world, u.drawer = "w1", true
		// After Close, the step to the other world, RENAME and BACKUPS.
		ask("REMOVE", 5, func() bool { return u.removing })
		shot("remove")
		press(answer)
		if u.removing || len(u.worlds) != 2 {
			fail("REMOVE, then key %d: asked %v, worlds %v", answer, u.removing, u.worlds)
		}
	}

	// SAVE's place is taken by another part, such as HOST A GAME: a second
	// Enter must start nothing. Nor may it join a game that has just come
	// up before the one the keyboard was on (Astra's review of 2.7.0).
	still := func(what string) {
		press(rl.KeyEnter)
		if u.srv != nil || u.game != nil || u.waiting || u.joining != "" {
			fail("%s, then Enter: server %v, game %v, joining %q", what, u.srv != nil, u.game != nil, u.joining)
		}
	}
	u.goTo(spotFriends)
	u.recent = []recent{{Addr: "10.0.0.1", Name: "Ann's game"}}
	u.openGrown()
	u.addr.text = "10.0.0.2"
	ask("SAVE", 5, func() bool { return !u.ff.grown && len(u.recent) == 2 })
	still("SAVE")
	u.show(atHome)
	u.goTo(spotFriends)
	frame()
	press(rl.KeyTab) // JOIN of the first game
	u.found = []lan.Found{found("Bo", "Pine Hollow", "10.0.0.9:27400")}
	u.leaveCard() // as meet does
	still("a game that came up")
	u.found, u.recent = nil, nil

	// The widest name a world can have, with the password field open.
	u.goTo(spotFriends)
	u.world = "w1"
	u.worlds[1].Name = "WWWWWWWWWWWWWWWWWWWWWWWW"
	u.recent = nil
	for i := range recentKept {
		u.recent = append(u.recent, recent{Addr: fmt.Sprintf("10.0.0.%d", i+1), At: time.Now().Unix()})
	}
	u.recent = nameGames(u.recent)
	u.ff.hostPassOpen = true
	shot("friends-long")
	u.openGrown()
	shot("address-long")
}
