package main

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/lan"
)

// atHomeWith gives a launcher the home network of a test: this computer.
func atHomeWith(t *testing.T, u *ui, everyone func() []netip.AddrPort) {
	t.Helper()
	u.net = &homeNet{answerOn: "127.0.0.1:0", everyone: everyone}
	t.Cleanup(u.net.close)
}

func nobody() []netip.AddrPort { return nil }

func TestAHostedGameIsFoundAndJoined(t *testing.T) {
	t.Setenv(actEnv, "server")
	dad := readyUI(t, true)
	atHomeWith(t, dad, nobody)
	dad.name.text = "Dad"
	kid := readyUI(t, false)
	atHomeWith(t, kid, func() []netip.AddrPort { return []netip.AddrPort{dad.net.host.Addr()} })

	// Nothing is told before a game is hosted, nor for a game played alone.
	if dad.meet(); dad.net.host != nil {
		t.Fatal("told without hosting")
	}
	dad.solo = true
	if !dad.serve("", loopback()) {
		t.Fatal(dad.msg)
	}
	wait(t, "the solo server", func() bool { l, _ := dad.info.state(); return l })
	if dad.meet(); dad.net.host != nil {
		t.Fatal("a game played alone was told")
	}
	dad.stopServer()
	dad.solo = false

	dad.show(atHost)
	dad.host("")
	dad.settle(t, "the game to be told", func() bool { dad.meet(); return dad.net.host != nil })

	// Friends asks while it is open, and only then.
	if kid.meet(); kid.net.seek != nil {
		t.Fatal("asked on Home")
	}
	kid.show(atJoin)
	wait(t, "the game to be found", func() bool { kid.meet(); return len(kid.found) == 1 })
	g := kid.familyGames(time.Now())[0]
	if g.name != "Dad's game" || g.line != "Open now · "+dad.named(dad.world) || !g.found || g.password {
		t.Errorf("the card: %+v", g)
	}
	if kid.show(atHome); kid.found != nil {
		kid.meet()
	}
	if kid.meet(); kid.net.seek != nil || kid.found != nil {
		t.Error("still asking on Home")
	}

	// JOIN joins it, and it is kept by its name.
	t.Setenv(actEnv, "joined")
	kid.show(atJoin)
	kid.joinCard(g)
	if kid.game == nil {
		t.Fatalf("not joined: %q", kid.msg)
	}
	if kid.meet(); kid.net.seek != nil {
		t.Error("asked while the game runs")
	}
	kid.settle(t, "the game to end", func() bool { return kid.game == nil })
	if len(kid.recent) != 1 || kid.recent[0].Name != "Dad's game" || kid.recent[0].Addr != "127.0.0.1" {
		t.Errorf("kept as %+v", kid.recent)
	}

	// STOP HOSTING ends the telling before the world is saved.
	dad.stopServer()
	if dad.net.host != nil {
		t.Error("still told after hosting")
	}
}

func TestAPortInUseDoesNotStopHosting(t *testing.T) {
	t.Setenv(actEnv, "server")
	other, err := lan.Answer("127.0.0.1:0", lan.Game{ID: "x", Host: "Ann", World: "W", Version: "1", Port: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	u := readyUI(t, true)
	atHomeWith(t, u, nobody)
	u.net.answerOn = other.Addr().String()
	u.host("")
	u.settle(t, "the server", func() bool { u.meet(); return u.net.deaf })
	if u.meet(); u.srv == nil || u.findable() {
		t.Error("hosting stopped, or the screen says that the game is found")
	}
	u.stopServer()
	if !u.findable() {
		t.Error("the next hosting does not try again")
	}
}

func found(host, world, addr string) lan.Found {
	return lan.Found{Game: lan.Game{ID: addr, Host: host, World: world, Version: "0.2.0", Port: 27400}, Addr: addr}
}

func TestWhatAFoundGameMaySay(t *testing.T) {
	u := readyUI(t, false)
	for _, c := range []struct{ host, world, name, line string }{
		{"Ann", "Pine Hollow", "Ann's game", "Open now · Pine Hollow"},
		{"  Ann  ", "\x1b[31mRed", "Ann's game", "Open now · [31mRed"},
		{"Ann", "192.168.1.9:27400", "Ann's game", "Open now"},
		{"Ann", strings.Repeat("W", 90), "Ann's game", "Open now · " + strings.Repeat("W", nameMax)},
		{"http://evil.example", "World", "", ""},
		{"\n\n", "World", "", ""},
	} {
		u.found = []lan.Found{found(c.host, c.world, "192.168.1.20:27400")}
		got := u.familyGames(time.Now())
		if c.name == "" {
			if len(got) != 0 {
				t.Errorf("%q was shown as %+v", c.host, got[0])
			}
			continue
		}
		if len(got) != 1 || got[0].name != c.name || got[0].line != c.line {
			t.Errorf("%q, %q shown as %+v", c.host, c.world, got)
		}
	}
	f := found("Ann", "Pine Hollow", "192.168.1.20:27400")
	f.Password, f.Version = true, "0.3.0"
	u.found = []lan.Found{f}
	if g := u.familyGames(time.Now())[0]; g.line != "Open now · Pine Hollow · Has a password · Version 0.3.0" {
		t.Errorf("shown as %q", g.line)
	}
}

func TestOpenGamesComeFirstAndOnce(t *testing.T) {
	u := readyUI(t, false)
	for i := range recentKept {
		u.recent = append(u.recent, recent{Addr: "10.0.0." + string(rune('1'+i)), At: 1, Name: "Saved " + string(rune('1'+i))})
	}
	u.recent[4].Name = "Ann's game"                                    // at the address her computer had before
	u.recent[6].Name, u.recent[6].Addr = "Ann's game", "games.example" // another Ann, not at home
	u.found = []lan.Found{found("Dad", "Pine Hollow", "10.0.0.3:27400"), found("Ann", "Lake", "10.0.0.99:27400")}
	games := u.familyGames(time.Now())
	var names []string
	for _, g := range games {
		names = append(names, g.name)
	}
	if got := strings.Join(names, ","); got != "Dad's game,Ann's game,Saved 1,Saved 2,Saved 4,Saved 6,Ann's game,Saved 8" {
		t.Errorf("the cards: %s", got)
	}
}

func TestAGameWithAPasswordAsksForIt(t *testing.T) {
	t.Setenv(actEnv, "game")
	u := readyUI(t, false)
	u.show(atJoin)
	u.addr.text, u.joinPass.text = "10.0.0.9", "for another"
	u.syncIn()
	f := found("Dad", "Pine Hollow", "192.168.1.20:27400")
	f.Password = true
	u.found = []lan.Found{f}
	u.joinCard(u.familyGames(time.Now())[0])
	u.syncOut()
	u.syncIn()
	if u.game != nil || !u.ff.grown || u.addr.text != "192.168.1.20" || u.joinPass.text != "" || u.ff.name.Text != "Dad's game" || !u.ff.joinPass.Typing() || u.ff.addr.Typing() {
		t.Fatalf("game %v, open %v, %q %q %q", u.game != nil, u.ff.grown, u.addr.text, u.joinPass.text, u.ff.name.Text)
	}
	// Typed, it goes to that game.
	u.ff.joinPass.Text = "hearth"
	u.syncOut()
	u.join()
	game := u.game
	if game == nil {
		t.Fatal(u.msg)
	}
	u.settle(t, "the game to end", func() bool { return u.game == nil })
	if said := game.said.lastLine(); !strings.Contains(said, "-join 192.168.1.20:27400 ") || !strings.HasSuffix(said, "|hearth") {
		t.Errorf("started with %q", said)
	}
}

func TestANameAGrownUpGaveIsKept(t *testing.T) {
	t.Setenv(actEnv, "joined")
	for was, want := range map[string]string{"Grandpa": "Grandpa", "Friend's game 1": "Dad's game"} {
		u := readyUI(t, false)
		u.show(atJoin)
		u.recent = []recent{{Addr: "192.168.1.20:27400", Name: was}}
		u.found = []lan.Found{found("Dad", "Pine Hollow", "192.168.1.20:27400")}
		u.joinCard(u.familyGames(time.Now())[0])
		u.settle(t, "the game to end", func() bool { return u.game == nil })
		if len(u.recent) != 1 || u.recent[0].Name != want || u.recent[0].At == 0 {
			t.Errorf("%q is kept as %+v", was, u.recent)
		}
	}
}
