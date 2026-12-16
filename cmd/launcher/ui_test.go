package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// These tests press the launcher's buttons without a window: the test
// program stands in for the game and the server (see TestMain).

func readyUI(t *testing.T, server bool) *ui {
	t.Helper()
	f := &flow{}
	st := status{stage: ready, version: "0.2.0", path: os.Args[0]}
	if server {
		st.server = os.Args[0]
	}
	f.set(st)
	return newUI(f, t.TempDir())
}

func (u *ui) settle(t *testing.T, what string, ok func() bool) {
	t.Helper()
	wait(t, what, func() bool { u.watch(); return ok() })
}

func TestPlayingAlone(t *testing.T) {
	t.Setenv(actEnv, "game")
	u := readyUI(t, false)
	if u.name.text != "Player" || u.focus != &u.name {
		t.Fatalf("a first run starts with the name %q", u.name.text)
	}
	u.name.text = "  Ann  "
	u.play("", "")
	if u.game == nil {
		t.Fatalf("the game was not started: %q", u.msg)
	}
	// While it runs it is not started again.
	running := u.game
	u.play("", "")
	if u.game != running {
		t.Error("a second game was started")
	}
	u.settle(t, "the game to end", func() bool { return u.game == nil })
	if u.msgBad || u.msg != "" {
		t.Errorf("after a game that was closed: %q", u.msg)
	}
	if said := running.said.lastLine(); said != "-name Ann|" {
		t.Errorf("the game was started with %q", said)
	}
	if got := loadSettings(u.dir); got.Name != "Ann" {
		t.Errorf("the name was remembered as %q", got.Name)
	}
	// A name a server would not take starts nothing.
	u.name.text = "Ann!"
	if u.play("", ""); u.game != nil {
		t.Error("a game was started with a name that is not one")
	}
	// Nor does a launcher that has no game yet.
	u.name.text = "Ann"
	u.f.set(status{stage: downloading})
	if u.play("", ""); u.game != nil {
		t.Error("a game was started before there was one")
	}
}

func TestJoiningAGameThatRefuses(t *testing.T) {
	t.Setenv(actEnv, "refused")
	u := readyUI(t, false)
	u.addr.text = " 10.0.0.9 "
	u.play("10.0.0.9:27400", "wrong")
	u.settle(t, "the game to end", func() bool { return u.game == nil })
	if !u.msgBad || u.msg != "The game stopped: the server said: the password is wrong" {
		t.Errorf("the player is told %q", u.msg)
	}
	// The address is remembered; the password is not.
	saved, _ := os.ReadFile(u.dir + "/" + settingsFile)
	if got := loadSettings(u.dir); got.Join != "10.0.0.9" || strings.Contains(string(saved), "wrong") {
		t.Errorf("remembered: %s", saved)
	}
}

func TestTheServersJoinedAreRemembered(t *testing.T) {
	// A server that refuses is not one the player has joined.
	t.Setenv(actEnv, "refused")
	u := readyUI(t, false)
	u.addr.text, u.joinPass.text = " 10.0.0.9 ", "wrong"
	u.join()
	if u.game == nil || u.joining != "10.0.0.9" {
		t.Fatalf("the game was not started: %q, joining %q", u.msg, u.joining)
	}
	u.settle(t, "the game to end", func() bool { return u.game == nil })
	if len(u.recent) != 0 || u.joining != "" || len(loadSettings(u.dir).Recent) != 0 {
		t.Errorf("a server that refused is remembered: %+v", u.recent)
	}
	// One that lets the game in is, also when the game then loses it.
	for i, act := range []string{"joined", "dropped", "joined"} {
		t.Setenv(actEnv, act)
		u.addr.text = []string{"10.0.0.9", "play.example.org:27500", "10.0.0.9"}[i]
		u.join()
		u.settle(t, "the game to end", func() bool { return u.game == nil })
		if len(u.recent) == 0 || u.recent[0].Addr != u.addr.text || u.joining != "" {
			t.Fatalf("after a game that %s on %s the list is %+v", act, u.addr.text, u.recent)
		}
	}
	saved, _ := os.ReadFile(u.dir + "/" + settingsFile)
	got := loadSettings(u.dir).Recent
	if len(got) != 2 || got[0].Addr != "10.0.0.9" || got[1].Addr != "play.example.org:27500" || got[0].At < got[1].At || got[1].At == 0 {
		t.Errorf("remembered: %s", saved)
	}
	if strings.Contains(string(saved), "wrong") {
		t.Errorf("the password was kept: %s", saved)
	}
	// The next run has the list.
	if again := newUI(u.f, u.dir); !reflect.DeepEqual(again.recent, got) {
		t.Errorf("the next run starts with %+v", again.recent)
	}
	// What is typed is no address: nothing starts.
	u.addr.text = ""
	if u.join(); u.game != nil {
		t.Error("a game was started for what is no address")
	}
	// A game played alone, or on this computer's own server, adds nothing.
	t.Setenv(actEnv, "joined")
	u.addr.text = "10.0.0.50"
	u.play(local(), "")
	u.settle(t, "the game to end", func() bool { return u.game == nil })
	if len(u.recent) != 2 {
		t.Errorf("a game on this computer's own server is remembered: %+v", u.recent)
	}
}

func TestSelectingARecentServerClearsTheOtherServersPassword(t *testing.T) {
	u := readyUI(t, false)
	u.addr.text, u.joinPass.text = "first.example.org", "first-server-secret"

	u.selectRecent("second.example.org")

	if u.addr.text != "second.example.org" || u.joinPass.text != "" || u.focus != &u.joinPass {
		t.Errorf("selected address %q, password %q, focus %p", u.addr.text, u.joinPass.text, u.focus)
	}
	// A click on the server already typed keeps what was typed for it.
	u.joinPass.text = "second-server-secret"
	u.selectRecent("Second.example.org")
	if u.joinPass.text != "second-server-secret" || u.addr.text != "Second.example.org" {
		t.Errorf("the same server again: address %q, password %q", u.addr.text, u.joinPass.text)
	}
}

func TestHostingAGame(t *testing.T) {
	t.Setenv(actEnv, "server")
	u := readyUI(t, true)
	u.show(atHost)
	u.hostPass.text = "hearth"
	u.host(u.hostPass.text)
	if u.at != atHosting || u.srv == nil {
		t.Fatalf("the server was not started: %q", u.msg)
	}
	hosted := u.srv
	if u.host(u.hostPass.text); u.srv != hosted {
		t.Error("a second server was started")
	}
	u.settle(t, "the server to listen", func() bool { l, _ := u.info.state(); return l })

	// The host plays on their own server, with its password.
	t.Setenv(actEnv, "game")
	u.play(local(), u.hostPass.text)
	game := u.game
	if game == nil {
		t.Fatalf("the game was not started: %q", u.msg)
	}
	u.settle(t, "the game to end", func() bool { return u.game == nil })
	if said := game.said.lastLine(); !strings.HasPrefix(said, "-name Player -join 127.0.0.1:27400 -key ") || !strings.HasSuffix(said, "|hearth") {
		t.Errorf("the game was started with %q", said)
	}
	if u.srv != hosted || u.at != atHosting {
		t.Fatal("the server stopped when the game was closed")
	}
	u.stopServer()
	if u.srv != nil || u.msgBad || u.msg != "The server saved the world and stopped." {
		t.Errorf("after stopping: %q", u.msg)
	}
	if over, _ := hosted.ended(); !over {
		t.Error("the server is still running")
	}
	u.stopServer() // with none running: nothing happens

	t.Run("a server that stops by itself", func(t *testing.T) {
		t.Setenv(actEnv, "busy")
		u := readyUI(t, true)
		u.show(atHost)
		u.host(u.hostPass.text)
		u.settle(t, "the server to end", func() bool { return u.srv == nil })
		if u.at != atHost || !u.msgBad || !strings.Contains(u.msg, "address already in use") {
			t.Errorf("on screen %d the player is told %q", u.at, u.msg)
		}
	})
	t.Run("with no server program", func(t *testing.T) {
		u := readyUI(t, false)
		if u.host(u.hostPass.text); u.srv != nil || u.at != atHome {
			t.Error("a server was started from nothing")
		}
	})
}
