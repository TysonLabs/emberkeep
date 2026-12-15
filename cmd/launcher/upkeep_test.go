package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// versions gives the versions on disk in a flow's store.
func versions(t *testing.T, f *flow) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(f.store.Dir, "versions"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// upTo runs the launcher's check for each of some releases in turn.
func upTo(t *testing.T, f *flow, s *site, releases ...string) {
	t.Helper()
	for _, v := range releases {
		s.publish(v, "the game, "+v, priv)
		f.run(context.Background())
		if st := f.status(); st.stage != ready || st.version != v {
			t.Fatalf("getting %s: %+v", v, st)
		}
	}
}

func TestOldVersionsGoAndOneIsKeptToGoBackTo(t *testing.T) {
	f, s, _ := newFlow(t)
	upTo(t, f, s, "0.1.0", "0.2.0")
	if got := versions(t, f); !reflect.DeepEqual(got, []string{"0.1.0", "0.2.0"}) {
		t.Fatalf("after two releases: %v", got)
	}
	upTo(t, f, s, "0.3.0")
	if got := versions(t, f); !reflect.DeepEqual(got, []string{"0.2.0", "0.3.0"}) {
		t.Errorf("after three releases: %v", got)
	}
	// A check that cannot reach the releases removes nothing.
	old := filepath.Join(f.store.Dir, "versions", "0.0.9")
	os.MkdirAll(old, 0o755)
	s.files = nil
	f.run(context.Background())
	if _, err := os.Stat(old); err != nil || f.status().stage != ready {
		t.Errorf("with no release to be had: %v, %+v", err, f.status())
	}
}

func TestACheckClearsAwayWhatAStoppedLauncherLeft(t *testing.T) {
	f, s, _ := newFlow(t)
	upTo(t, f, s, "0.1.0")
	half := filepath.Join(f.store.VersionDir("0.1.0"), ".download-55")
	long := time.Now().Add(-2 * update.StrayAge)
	os.WriteFile(half, []byte("half a game"), 0o644)
	os.Chtimes(half, long, long)
	f.run(context.Background())
	if _, err := os.Stat(half); err == nil {
		t.Error("half a download is still there")
	}

	// And beside the launcher itself.
	dir := t.TempDir()
	exe := filepath.Join(dir, "launcher")
	mine, young, other := filepath.Join(dir, halfLauncher+"1"), filepath.Join(dir, halfLauncher+"2"), filepath.Join(dir, "notes.txt")
	for _, p := range []string{exe, mine, young, other} {
		os.WriteFile(p, []byte("x"), 0o644)
	}
	for _, p := range []string{exe, mine, other} {
		os.Chtimes(p, long, long)
	}
	if n := clearHalfLaunchers(exe, time.Now()); n != 1 {
		t.Errorf("cleared %d files", n)
	}
	for p, want := range map[string]bool{exe: true, mine: false, young: true, other: true} {
		if _, err := os.Stat(p); (err == nil) != want {
			t.Errorf("%s is there: %v", filepath.Base(p), err == nil)
		}
	}
}

// exit gives the error of a process that ended with a code.
func exit(t *testing.T, code string) error {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), actEnv+"="+code)
	err := cmd.Run()
	if err == nil {
		t.Fatalf("the %s program ended well", code)
	}
	return err
}

func TestHowAGameEnded(t *testing.T) {
	crash, refused := exit(t, "crash"), exit(t, "refused")
	older := "emberkeep: this game is older than the server: close it"
	for _, c := range []struct {
		name   string
		err    error
		ran    time.Duration
		proven bool
		last   string
		want   ending
	}{
		{"closed by the player", nil, time.Second, false, "", endedWell},
		{"a new version that crashes at once", crash, 2 * time.Second, false, "panic: x", endedUnstarted},
		{"a version that has run before crashes at once", crash, 2 * time.Second, true, "panic: x", endedBadly},
		{"a new version that crashes after a while", crash, startWindow, false, "panic: x", endedBadly},
		{"a new version that a server turned away", refused, time.Second, false, "emberkeep: the server said: the password is wrong", endedOutside},
		{"a game older than its server", refused, time.Second, false, older, endedOlder},
		{"a crash that says the words", crash, time.Minute, true, older, endedBadly},
		{"a game that could not be waited for", errors.New("wait: no child"), time.Second, false, "", endedUnstarted},
	} {
		if got := judge(c.err, c.ran, c.proven, c.last); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// settle waits for a check that the window asked for to end.
func settle(t *testing.T, f *flow) status {
	t.Helper()
	time.Sleep(20 * time.Millisecond) // the check starts on its own goroutine
	wait(t, "the check to end", func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		return !f.running
	})
	return f.status()
}

func TestACheckRequestedWhileOneIsRunningIsRemembered(t *testing.T) {
	f := &flow{ctx: context.Background(), running: true}
	f.again()
	f.mu.Lock()
	remembered := f.rerun
	f.mu.Unlock()
	if !remembered {
		t.Error("the later check was dropped")
	}
}

func TestANewVersionThatDoesNotStartIsGoneBackFrom(t *testing.T) {
	f, s, _ := newFlow(t)
	f.ctx = context.Background()
	upTo(t, f, s, "0.1.0", "0.2.0")
	u := newUI(f, f.store.Dir)
	asked := s.asked[update.FileName(update.Client, "windows", "amd64")]

	// The game crashes at once, and has never run: back to 0.1.0.
	t.Setenv(actEnv, "crash")
	g, err := startGame(os.Args[0], t.TempDir(), choice{name: "Ann"})
	if err != nil {
		t.Fatal(err)
	}
	g.version = "0.2.0"
	u.game = g
	wait(t, "the game to end", func() bool { u.watch(); return u.game == nil })
	st := settle(t, f)
	if st.stage != ready || st.version != "0.1.0" || st.rejected != "0.2.0" || !strings.Contains(st.path, "0.1.0") {
		t.Fatalf("after the crash: %+v", st)
	}
	if !u.msgBad || !strings.Contains(u.msg, "0.2.0 did not start") || !strings.Contains(st.note, "0.1.0 is played") {
		t.Errorf("the player was told %q, and the launcher says %q", u.msg, st.note)
	}
	if s.asked[update.FileName(update.Client, "windows", "amd64")] != asked {
		t.Error("the version that did not start was downloaded again")
	}
	// The same crash of the version gone back to changes nothing: there is
	// nothing before it.
	g, _ = startGame(os.Args[0], t.TempDir(), choice{name: "Ann"})
	g.version = "0.1.0"
	u.game = g
	wait(t, "the game to end", func() bool { u.watch(); return u.game == nil })
	if st = settle(t, f); st.version != "0.1.0" || !strings.Contains(u.msg, "The game stopped: panic") {
		t.Errorf("the older version crashed: %+v, told %q", st, u.msg)
	}

	// The player asks for it again.
	u.tryAgain()
	if st = settle(t, f); st.version != "0.2.0" || st.rejected != "" || f.store.Previous() != "0.1.0" {
		t.Fatalf("tried again: %+v, before it %q", st, f.store.Previous())
	}
	// A game that ran and was closed is proven: a later crash is only a crash.
	t.Setenv(actEnv, "game")
	g, _ = startGame(os.Args[0], t.TempDir(), choice{name: "Ann"})
	g.version = "0.2.0"
	u.game = g
	wait(t, "the game to end", func() bool { u.watch(); return u.game == nil })
	if !f.store.Ran("0.2.0") {
		t.Fatal("a game that was played is not noted as one that runs")
	}
	t.Setenv(actEnv, "crash")
	g, _ = startGame(os.Args[0], t.TempDir(), choice{name: "Ann"})
	g.version, g.proven = "0.2.0", f.store.Ran("0.2.0")
	u.game = g
	wait(t, "the game to end", func() bool { u.watch(); return u.game == nil })
	if st = settle(t, f); st.version != "0.2.0" || f.store.Rejected() != "" {
		t.Errorf("a proven version crashed: %+v, rejected %q", st, f.store.Rejected())
	}
}

func TestAGameFileThatCannotBeStartedIsGoneBackFrom(t *testing.T) {
	f, s, _ := newFlow(t)
	f.ctx = context.Background()
	upTo(t, f, s, "0.1.0", "0.2.0") // the "games" are text: they cannot be started
	u := newUI(f, f.store.Dir)
	u.play("", "")
	st := settle(t, f)
	if u.game != nil || st.version != "0.1.0" || st.rejected != "0.2.0" || !strings.Contains(u.msg, "went back to version 0.1.0") {
		t.Fatalf("after a game that cannot be started: %+v, told %q", st, u.msg)
	}
	u.play("", "")
	if st = settle(t, f); st.version != "0.1.0" || !strings.Contains(u.msg, "could not be started") {
		t.Errorf("the older one cannot be started either: %+v, told %q", st, u.msg)
	}
}

func TestAGameOlderThanItsServerLooksForAnUpdate(t *testing.T) {
	f, s, _ := newFlow(t)
	f.ctx = context.Background()
	upTo(t, f, s, "0.1.0")
	u := newUI(f, f.store.Dir)
	s.publish("0.2.0", "the game, 0.2.0", priv) // out since the launcher looked
	t.Setenv(actEnv, "older")
	g, err := startGame(os.Args[0], t.TempDir(), choice{name: "Ann", join: "10.0.0.9:27400"})
	if err != nil {
		t.Fatal(err)
	}
	g.version = "0.1.0"
	u.game = g
	wait(t, "the game to end", func() bool { u.watch(); return u.game == nil })
	st := settle(t, f)
	if st.stage != ready || st.version != "0.2.0" || f.store.Rejected() != "" {
		t.Fatalf("after being turned away for being old: %+v, rejected %q", st, f.store.Rejected())
	}
	if !strings.Contains(u.msg, "newer than this game") {
		t.Errorf("the player was told %q", u.msg)
	}
	// A game a server turned away for another reason is not a version
	// that does not start.
	t.Setenv(actEnv, "refused")
	g, _ = startGame(os.Args[0], t.TempDir(), choice{name: "Ann", join: "10.0.0.9:27400"})
	g.version = "0.2.0"
	u.game = g
	wait(t, "the game to end", func() bool { u.watch(); return u.game == nil })
	if st = settle(t, f); st.version != "0.2.0" || f.store.Rejected() != "" || !strings.Contains(u.msg, "the password is wrong") {
		t.Errorf("after a wrong password: %+v, rejected %q, told %q", st, f.store.Rejected(), u.msg)
	}
}
