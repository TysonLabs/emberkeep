package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/logfile"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/update"
	"github.com/TysonLabs/emberkeep/internal/wire"
)

// The test program stands in for the game and the server: started with
// actEnv set, it does what that says and ends.
const actEnv = "LAUNCHER_TEST_ACT"

func TestMain(m *testing.M) {
	switch os.Getenv(actEnv) {
	case "":
		os.Exit(m.Run())
	case "window": // a launcher whose keys are pressed: see keys_test.go
		pressKeys()
	case "server": // as the server program: says where it listens, stops with its standard input
		// The server program writes its log to standard output.
		fmt.Fprintln(os.Stdout, "2026/12/15 10:00:00 "+host.SaysListening+"[::]:27400")
		fmt.Fprintln(os.Stdout, "2026/12/15 10:00:00 "+host.SaysJoinAt+"192.168.1.20:27400")
		io.Copy(io.Discard, os.Stdin)
		// What it was started with, for the test to read.
		os.WriteFile(filepath.Join(os.Args[2], "ended"), []byte(strings.Join(os.Args[1:], " ")+"\n"+os.Getenv(host.PasswordEnv)), 0o644)
		if os.Getenv(journal.ServerEnv) == "1" {
			os.WriteFile(filepath.Join(os.Args[2], "journal"), nil, 0o644)
		}
		fmt.Fprintln(os.Stdout, "2026/12/15 10:00:09 stopped")
	case "deaf": // a server that does not stop
		fmt.Fprintln(os.Stdout, "2026/12/15 10:00:00 "+host.SaysListening+"[::]:27400")
		time.Sleep(time.Minute)
	case "busy": // a server that cannot listen
		fmt.Fprintln(os.Stderr, "emberkeep-server: listen tcp :27400: bind: address already in use")
		os.Exit(1)
	case "refused": // a game the server did not let in
		fmt.Fprintln(os.Stderr, "emberkeep: the server said: the password is wrong")
		os.Exit(client.ExitOutside)
	case "older": // a game that is older than the server it tried to join
		fmt.Fprintln(os.Stderr, "emberkeep:", client.Refused{Reason: wire.Version, Server: proto.Version + 1})
		os.Exit(client.ExitOutside)
	case "crash": // a game that does not start
		fmt.Fprintln(os.Stderr, "panic: runtime error: invalid memory address or nil pointer dereference")
		os.Exit(2)
	case "joined": // a game a server let in, played and closed
		fmt.Fprintln(os.Stderr, client.JoinedLine("10.0.0.9:27400"))
	case "dropped": // a game a server let in, and then lost
		fmt.Fprintln(os.Stderr, client.JoinedLine("10.0.0.9:27400"))
		fmt.Fprintln(os.Stderr, "emberkeep: the server went away")
		os.Exit(1)
	case "game": // a game that is played and closed
		fmt.Fprintln(os.Stderr, strings.Join(os.Args[1:], " ")+"|"+os.Getenv(host.PasswordEnv))
	case "logs": // a program that says where it was told to keep its logs
		fmt.Fprintln(os.Stderr, "game:"+os.Getenv(logfile.GameEnv)+" server:"+os.Getenv(logfile.ServerEnv))
	}
	os.Exit(0)
}

func wait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for began := time.Now(); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Since(began) > 10*time.Second {
			t.Fatalf("waited too long for %s", what)
		}
	}
}

func TestTyping(t *testing.T) {
	for _, c := range []struct {
		text, typed string
		back, max   int
		want        string
	}{
		{"", "Ann", 0, 24, "Ann"},
		{"Ann", "", 1, 24, "An"},
		{"", "", 3, 24, ""},
		{"Ann", "a", 1, 24, "Ana"}, // backspace first, then the letter
		{"abc", "defgh", 0, 5, "abcde"},
		{"", "a\tb\x00c\ndée", 0, 24, "abcde"}, // only what can be shown
	} {
		if got := typeInto(c.text, []rune(c.typed), c.back, c.max); got != c.want {
			t.Errorf("typeInto(%q, %q, %d, %d) = %q, want %q", c.text, c.typed, c.back, c.max, got, c.want)
		}
	}
}

func TestSettings(t *testing.T) {
	dir := t.TempDir()
	if got := loadSettings(dir); !reflect.DeepEqual(got, settings{}) {
		t.Errorf("with no file: %+v", got)
	}
	want := settings{Name: "Ann", Join: "192.168.1.20", Recent: []recent{{Addr: "192.168.1.20", At: 1765800000}, {Addr: "play.example.org:27500", At: 1765000000}}}
	if err := want.save(dir); err != nil {
		t.Fatal(err)
	}
	// What is read always has the list of worlds: the first one at least.
	want.Worlds, want.World = []world{{firstWorld, firstName}}, firstWorld
	if got := loadSettings(dir); !reflect.DeepEqual(got, want) {
		t.Errorf("saved %+v, loaded %+v", want, got)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".launcher-*")); len(left) != 0 {
		t.Errorf("a temporary file was left: %v", left)
	}
	// A file somebody changed by hand is cut to what a field can hold.
	long, _ := json.Marshal(settings{Name: strings.Repeat("n", 500) + "\x07", Join: strings.Repeat("a", 500)})
	os.WriteFile(filepath.Join(dir, settingsFile), long, 0o644)
	if got := loadSettings(dir); len(got.Name) != nameMax || len(got.Join) != addrMax {
		t.Errorf("a long file gave a name of %d and an address of %d", len(got.Name), len(got.Join))
	}
	os.WriteFile(filepath.Join(dir, settingsFile), []byte("{not json"), 0o644)
	if got := loadSettings(dir); !reflect.DeepEqual(got, settings{}) {
		t.Errorf("a broken file gave %+v", got)
	}
}

func TestHowTheGameIsStarted(t *testing.T) {
	dir := t.TempDir()
	if got := strings.Join(gameArgs(dir, choice{name: "Ann"}), " "); got != "-name Ann" {
		t.Errorf("alone: %q", got)
	}
	got := gameArgs(dir, choice{name: "Ann B", join: "10.0.0.9:27400", password: "hearth"})
	want := []string{"-name", "Ann B", "-join", "10.0.0.9:27400", "-key", filepath.Join(dir, "player.key")}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("joining: %q", got)
	}
	// The password goes in the environment, and one this program was
	// given itself is not passed on.
	t.Setenv(host.PasswordEnv, "the launcher's own")
	count := func(env []string) (n int, value string) {
		for _, v := range env {
			if strings.HasPrefix(v, host.PasswordEnv+"=") {
				n, value = n+1, strings.TrimPrefix(v, host.PasswordEnv+"=")
			}
		}
		return n, value
	}
	if n, v := count(environment("hearth", "", "")); n != 1 || v != "hearth" {
		t.Errorf("with a password: %d of them, %q", n, v)
	}
	if n, _ := count(environment("", "", "")); n != 0 {
		t.Errorf("with no password, %d are passed on", n)
	}

	t.Setenv(actEnv, "game")
	g, err := startGame(os.Args[0], dir, choice{name: "Ann", join: "10.0.0.9:27400", password: "hearth"})
	if err != nil {
		t.Fatal(err)
	}
	wait(t, "the game to end", func() bool { over, _ := g.ended(); return over })
	if _, err := g.ended(); err != nil {
		t.Errorf("a game that was closed ended with %v", err)
	}
	if said := g.said.lastLine(); !strings.HasPrefix(said, "-name Ann -join 10.0.0.9:27400 -key ") || !strings.HasSuffix(said, "|hearth") {
		t.Errorf("the game was started with %q", said)
	}
}

func TestAGameThatIsRefused(t *testing.T) {
	t.Setenv(actEnv, "refused")
	g, err := startGame(os.Args[0], t.TempDir(), choice{name: "Ann", join: "10.0.0.9:27400"})
	if err != nil {
		t.Fatal(err)
	}
	wait(t, "the game to end", func() bool { over, _ := g.ended(); return over })
	if _, err := g.ended(); err == nil {
		t.Fatal("a game that was refused ended well")
	}
	if got := g.why("The game"); got != "The game stopped: the server said: the password is wrong" {
		t.Errorf("why: %q", got)
	}
	if _, err := startGame(filepath.Join(t.TempDir(), "no such game"), t.TempDir(), choice{}); err == nil {
		t.Error("a game that is not there was started")
	}
}

func TestAServerTheLauncherStarts(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(actEnv, "server")
	p, info, err := startServer(os.Args[0], dir, dir, "hearth", "", true)
	if err != nil {
		t.Fatal(err)
	}
	wait(t, "the server to listen", func() bool { l, a := info.state(); return l && len(a) == 1 })
	if _, addrs := info.state(); addrs[0] != "192.168.1.20:27400" {
		t.Errorf("players join at %q", addrs)
	}
	if over, _ := p.ended(); over {
		t.Fatal("the server ended by itself")
	}
	if err := p.stop(10 * time.Second); err != nil {
		t.Fatalf("stopping: %v", err)
	}
	// It was told where the world is and to stop with its input, and was
	// given the password out of sight.
	got, err := os.ReadFile(filepath.Join(worldDir(dir), "ended"))
	if want := "-dir " + worldDir(dir) + " -stop-with-stdin\nhearth"; err != nil || string(got) != want {
		t.Errorf("the server was started with %q (%v), want %q", got, err, want)
	}
	if _, err := os.Stat(filepath.Join(worldDir(dir), "journal")); err != nil {
		t.Error("the server was not told to keep a playtest journal")
	}

	t.Run("that does not stop", func(t *testing.T) {
		t.Setenv(actEnv, "deaf")
		p, info, err := startServer(os.Args[0], t.TempDir(), t.TempDir(), "", "", false)
		if err != nil {
			t.Fatal(err)
		}
		wait(t, "the server to listen", func() bool { l, _ := info.state(); return l })
		began := time.Now()
		if err := p.stop(200 * time.Millisecond); err == nil {
			t.Error("a server that did not stop was said to have stopped")
		}
		if over, _ := p.ended(); !over || time.Since(began) > 10*time.Second {
			t.Error("a server that did not stop was not ended")
		}
	})
	t.Run("that cannot listen", func(t *testing.T) {
		t.Setenv(actEnv, "busy")
		p, info, err := startServer(os.Args[0], t.TempDir(), t.TempDir(), "", "", false)
		if err != nil {
			t.Fatal(err)
		}
		wait(t, "the server to end", func() bool { over, _ := p.ended(); return over })
		if l, _ := info.state(); l {
			t.Error("it is said to listen")
		}
		if got := p.why("The server"); got != "The server stopped: listen tcp :27400: bind: address already in use" {
			t.Errorf("why: %q", got)
		}
	})
}

func TestWhatAServerSays(t *testing.T) {
	var s served
	for _, line := range []string{
		"2026/12/15 10:00:00 emberkeep-server 0.2.0, protocol 2",
		"2026/12/15 10:00:01 " + host.SaysListening + "[::]:27400",
		"2026/12/15 10:00:01 " + host.SaysJoinAt + "192.168.1.20:27400",
		"2026/12/15 10:00:01 " + host.SaysJoinAt + "10.0.0.4:27400",
		"2026/12/15 10:00:01 " + host.SaysJoinAt,
		"2026/12/15 10:00:01 " + host.SaysJoinAt + strings.Repeat("9", 500),
		"2026/12/15 10:00:01 " + host.SaysJoinAt + "a",
		"2026/12/15 10:00:01 " + host.SaysJoinAt + "b",
		"2026/12/15 10:00:01 " + host.SaysJoinAt + "c",
	} {
		s.hear(line)
	}
	listening, addrs := s.state()
	if !listening || len(addrs) != 4 || addrs[1] != "10.0.0.4:27400" || len(addrs[2]) != addrMax {
		t.Errorf("listening %v at %q", listening, addrs)
	}
	// A line that comes in pieces is one line; a line with no end is let go.
	var got []string
	tl := &tail{each: func(l string) { got = append(got, l) }}
	tl.Write([]byte("one\ntw"))
	tl.Write([]byte("o\n\n  three  \n"))
	tl.Write([]byte(strings.Repeat("x", 9000)))
	tl.Write([]byte("\nfour\n"))
	if strings.Join(got, "|") != "one|two|three|four" || tl.lastLine() != "four" {
		t.Errorf("lines: %q, last %q", got, tl.lastLine())
	}
}

func TestALauncherTakesANewersPlace(t *testing.T) {
	dir := t.TempDir()
	exe, newer := filepath.Join(dir, "launcher"), filepath.Join(dir, "downloaded")
	read := func(path string) string { b, _ := os.ReadFile(path); return string(b) }
	os.WriteFile(exe, []byte("launcher 1"), 0o755)
	os.WriteFile(newer, []byte("launcher 2"), 0o644)
	if err := replaceWith(exe, newer); err != nil {
		t.Fatal(err)
	}
	if read(exe) != "launcher 2" || read(oldName(exe)) != "launcher 1" {
		t.Errorf("after one: %q in place, %q kept", read(exe), read(oldName(exe)))
	}
	if info, _ := os.Stat(exe); info.Mode().Perm()&0o100 == 0 && os.PathSeparator == '/' {
		t.Errorf("the new launcher cannot be run: %v", info.Mode())
	}
	// Again, with the one before still kept.
	os.WriteFile(newer, []byte("launcher 3"), 0o644)
	if err := replaceWith(exe, newer); err != nil {
		t.Fatal(err)
	}
	if read(exe) != "launcher 3" || read(oldName(exe)) != "launcher 2" {
		t.Errorf("after two: %q in place, %q kept", read(exe), read(oldName(exe)))
	}
	// A newer launcher that is not there changes nothing.
	if err := replaceWith(exe, filepath.Join(dir, "nothing")); err == nil || read(exe) != "launcher 3" {
		t.Errorf("with nothing to put there: %v, %q in place", err, read(exe))
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".launcher-new-*")); len(left) != 0 {
		t.Errorf("a temporary file was left: %v", left)
	}
}

// publishAll puts a release on a site with a file of each kind given, for
// a Windows PC.
func (s *site) publishAll(version string, kinds map[string]string) {
	m := update.Manifest{Version: version}
	s.files = map[string]string{}
	for _, kind := range []string{update.Client, update.Server, update.Launcher} {
		data, ok := kinds[kind]
		if !ok {
			continue
		}
		sum := sha256.Sum256([]byte(data))
		name := update.FileName(kind, "windows", "amd64")
		m.Files = append(m.Files, update.File{Name: name, Kind: kind, OS: "windows", Arch: "amd64", Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])})
		s.files[name] = data
	}
	data, _ := json.Marshal(m)
	s.files["manifest.json"], s.files["manifest.json.sig"] = string(data), string(update.Sign(data, priv))
}

func TestTheServerComesWithTheGame(t *testing.T) {
	f, s, _ := newFlow(t)
	ctx := context.Background()
	game, srv := update.FileName(update.Client, "windows", "amd64"), update.FileName(update.Server, "windows", "amd64")
	read := func(path string) string { b, _ := os.ReadFile(path); return string(b) }

	// A release with no server program: the game is played, and nothing hosts.
	s.publish("0.1.0", "game 1", priv)
	f.run(ctx)
	if st := f.status(); st.stage != ready || st.server != "" {
		t.Fatalf("with no server in the release: %+v", st)
	}
	s.publishAll("0.2.0", map[string]string{update.Client: "game 2", update.Server: "server 2"})
	f.run(ctx)
	st := f.status()
	if st.stage != ready || st.version != "0.2.0" || read(st.path) != "game 2" || read(st.server) != "server 2" {
		t.Fatalf("with a server in the release: %+v", st)
	}
	if filepath.Dir(st.path) != filepath.Dir(st.server) {
		t.Errorf("the game is in %s and its server in %s", filepath.Dir(st.path), filepath.Dir(st.server))
	}
	// Nothing new: nothing is downloaded.
	before := s.asked[game] + s.asked[srv]
	f.run(ctx)
	if s.asked[game]+s.asked[srv] != before || f.status().server == "" {
		t.Errorf("a second run downloaded again, or lost the server: %+v", f.status())
	}
	// The server program is gone (an older launcher installed this
	// version without it): it is fetched, and the game is not.
	os.Remove(st.server)
	games := s.asked[game]
	f.run(ctx)
	if st := f.status(); st.stage != ready || read(st.server) != "server 2" || s.asked[game] != games {
		t.Errorf("a missing server: %+v, the game asked for %d more times", st, s.asked[game]-games)
	}
	// A server that is not the file the release lists: the new version is
	// not installed at all, and the one before is played.
	s.publishAll("0.3.0", map[string]string{update.Client: "game 3", update.Server: "server 3"})
	s.files[srv] = "server ?"
	f.run(ctx)
	if st := f.status(); st.stage != ready || st.version != "0.2.0" || read(st.server) != "server 2" || f.store.Current() != "0.2.0" {
		t.Errorf("a server that was changed on the way: %+v", st)
	}
}

func TestANewerLauncher(t *testing.T) {
	self := update.FileName(update.Launcher, "windows", "amd64")
	game := update.FileName(update.Client, "windows", "amd64")
	all := map[string]string{update.Client: "game 2", update.Launcher: "launcher 2"}
	read := func(path string) string { b, _ := os.ReadFile(path); return string(b) }
	ctx := context.Background()

	t.Run("takes this one's place", func(t *testing.T) {
		f, s, _ := newFlow(t)
		var got string
		f.launcher, f.swap = "0.1.0", func(newer string) error { got = read(newer); return nil }
		s.publishAll("0.2.0", all)
		f.run(ctx)
		if st := f.status(); st.stage != restarting || got != "launcher 2" || s.asked[game] != 0 {
			t.Errorf("%+v; swapped in %q; the game was asked for %d times", st, got, s.asked[game])
		}
	})
	t.Run("of the same version, or an older one, does not", func(t *testing.T) {
		for _, mine := range []string{"0.2.0", "0.3.0"} {
			f, s, _ := newFlow(t)
			f.launcher, f.swap = mine, func(string) error { t.Errorf("launcher %s swapped", mine); return nil }
			s.publishAll("0.2.0", all)
			f.run(ctx)
			if st := f.status(); st.stage != ready || s.asked[self] != 0 {
				t.Errorf("launcher %s: %+v", mine, st)
			}
		}
	})
	t.Run("is not taken by a launcher that does not swap", func(t *testing.T) {
		f, s, _ := newFlow(t)
		f.launcher = "0.1.0"
		s.publishAll("0.2.0", all)
		f.run(ctx)
		if st := f.status(); st.stage != ready || s.asked[self] != 0 {
			t.Errorf("%+v; the launcher was asked for %d times", st, s.asked[self])
		}
	})
	t.Run("that cannot be put in place leaves the game to play", func(t *testing.T) {
		f, s, _ := newFlow(t)
		f.launcher, f.swap = "0.1.0", func(string) error { return errors.New("the folder cannot be written") }
		s.publishAll("0.2.0", all)
		f.run(ctx)
		if st := f.status(); st.stage != ready || st.version != "0.2.0" {
			t.Errorf("%+v", st)
		}
	})
	t.Run("that was changed on the way is not used", func(t *testing.T) {
		f, s, _ := newFlow(t)
		f.launcher, f.swap = "0.1.0", func(string) error { t.Error("a launcher that is not the release's was swapped in"); return nil }
		s.publishAll("0.2.0", all)
		s.files[self] = "launcher ?"
		f.run(ctx)
		if st := f.status(); st.stage != ready {
			t.Errorf("%+v", st)
		}
	})
}

func TestWhereTheLogsGo(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(logfile.GameEnv, "")
	t.Setenv(logfile.ServerEnv, "")
	kept, err := logfile.Open(logOf(dir, "launcher.log"))
	if err != nil {
		t.Fatal(err)
	}
	llog = kept
	defer func() { llog.Close(); llog = nil }()

	// A game is told to keep its log beside the launcher's, and what it
	// prints when it fails is kept in the launcher's log.
	t.Setenv(actEnv, "logs")
	p, err := startGame(os.Args[0], dir, choice{name: "Ann", password: "hearth"})
	if err != nil {
		t.Fatal(err)
	}
	wait(t, "the game to end", func() bool { over, _ := p.ended(); return over })
	want := "game:" + filepath.Join(dir, "logs", "game.log") + " server:"
	if got := p.said.lastLine(); got != want {
		t.Errorf("the game was told %q, want %q", got, want)
	}
	if got, _ := os.ReadFile(logOf(dir, "launcher.log")); !strings.Contains(string(got), want) || strings.Contains(string(got), "hearth") {
		t.Errorf("the launcher's log holds %q", got)
	}
	// A server likewise.
	s, _, err := startServer(os.Args[0], dir, dir, "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	wait(t, "the server to end", func() bool { over, _ := s.ended(); return over })
	if got, want := s.said.lastLine(), "game: server:"+filepath.Join(dir, "logs", "server.log"); got != want {
		t.Errorf("the server was told %q, want %q", got, want)
	}
	// Where a player has said where a log goes, that is kept.
	t.Setenv(logfile.GameEnv, "mine.log")
	for _, v := range environment("", logfile.GameEnv, "theirs.log") {
		if v == logfile.GameEnv+"=theirs.log" {
			t.Error("the player's own choice of log was put aside")
		}
	}
	// What the flow says is in the log, but not each step of a download.
	f := &flow{}
	f.set(status{stage: downloading, note: "Getting version 0.2.0."})
	f.set(status{stage: downloading, note: "Getting version 0.2.0: half way."})
	f.set(status{stage: ready, note: "Version 0.2.0 is ready."})
	got, _ := os.ReadFile(logOf(dir, "launcher.log"))
	if !strings.Contains(string(got), "Getting version 0.2.0.\n") || strings.Contains(string(got), "half way") || !strings.Contains(string(got), "Version 0.2.0 is ready.") {
		t.Errorf("the launcher's log holds %q", got)
	}
}

func TestServersJoinedBefore(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	var list []recent
	for i, a := range []string{"10.0.0.1", "play.example.org", " 10.0.0.2 ", "PLAY.example.org", ""} {
		list = addRecent(list, a, now.Add(time.Duration(i)*time.Minute))
	}
	// The latest first, each server once, with the address as last typed.
	want := []recent{{Addr: "PLAY.example.org", At: now.Unix() + 180}, {Addr: "10.0.0.2", At: now.Unix() + 120}, {Addr: "10.0.0.1", At: now.Unix()}}
	if !reflect.DeepEqual(list, want) {
		t.Errorf("the list is %+v", list)
	}
	// No more than are kept; the oldest goes.
	for i := 0; i < recentKept+3; i++ {
		list = addRecent(list, fmt.Sprintf("host%d", i), now)
	}
	if len(list) != recentKept || list[0].Addr != fmt.Sprintf("host%d", recentKept+2) || list[recentKept-1].Addr != "host3" {
		t.Errorf("a full list is %+v", list)
	}
	if recentShown > recentKept {
		t.Error("more servers are shown than are kept")
	}
	// A file somebody changed by hand.
	var many []recent
	for i := 0; i < 40; i++ {
		many = append(many, recent{Addr: fmt.Sprintf("h%d", i%20), At: int64(i)})
	}
	many = append([]recent{{Addr: "  "}, {Addr: strings.Repeat("a", 500) + "\x07"}, {Addr: "H0", At: 9}}, many...)
	got := tidy(many)
	if len(got) != recentKept || len(got[0].Addr) != addrMax || got[1] != (recent{Addr: "H0", At: 9}) || got[2] != (recent{Addr: "h1", At: 1}) {
		t.Errorf("a list changed by hand became %+v", got)
	}
	if tidy(nil) != nil {
		t.Error("no list became a list")
	}

	day := 24 * time.Hour
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{now, "today"}, {now.Add(-9 * time.Hour), "today"}, {now.Add(-11 * time.Hour), "yesterday"},
		{now.Add(-day), "yesterday"}, {now.Add(-2 * day), "2 days ago"}, {now.Add(-59 * day), "59 days ago"},
		{now.Add(-60 * day), "long ago"}, {now.Add(3 * day), "today"},
	} {
		if got := ago(c.at.Unix(), now); got != c.want {
			t.Errorf("%v before is %q, want %q", now.Sub(c.at), got, c.want)
		}
	}
	if ago(0, now) != "" || ago(-5, now) != "" {
		t.Error("no time has words")
	}
	// The day changes at the player's midnight, also when a day is 23 hours long.
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no time zones on this computer")
	}
	spring := time.Date(2026, 3, 9, 0, 30, 0, 0, ny) // the day after the clocks went forward
	if got := ago(spring.Add(-time.Hour).Unix(), spring); got != "yesterday" {
		t.Errorf("an hour before, across midnight, is %q", got)
	}
	if got := ago(spring.Add(-47*time.Hour).Unix(), spring); got != "2 days ago" {
		t.Errorf("47 hours before, across a short day, is %q", got)
	}
}
