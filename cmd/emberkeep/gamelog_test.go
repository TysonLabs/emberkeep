package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/logfile"
)

// withLog keeps the game's log in a file for one test, and gives a way to
// read it.
func withLog(t *testing.T) func() string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "game.log")
	l, err := logfile.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	old := glog
	glog = l
	t.Cleanup(func() { glog.Close(); glog = old })
	return func() string { b, _ := os.ReadFile(path); return string(b) }
}

func TestLoadingThatStops(t *testing.T) {
	read := withLog(t)
	chunks := [][3]int{{0, 0, 0}, {1, 0, 0}, {2, 0, 0}, {3, 0, 0}}
	t0 := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	at := func(s float64) time.Time { return t0.Add(time.Duration(s * float64(time.Second))) }
	w := newLoadWatch(chunks, t0)

	w.took(chunks[0])
	w.took(chunks[2])
	if w.look(2, 100, at(1)) {
		t.Fatal("loading that has just moved on is said to have stopped")
	}
	// It stands still: nothing is said for ten seconds, but how far it is.
	if w.look(2, 100, at(6)) || !strings.Contains(read(), "loading: 2 of 4 chunks, 100 faces") {
		t.Fatalf("after 6 s: %q", read())
	}
	if w.look(2, 100, at(10.5)) {
		t.Fatal("9.5 s without a chunk is a stop")
	}
	if !w.look(2, 100, at(11)) {
		t.Fatal("10 s without a chunk is not a stop")
	}
	got := read()
	for _, want := range []string{
		"WARNING: loading has stood still for 10 s at 2 of 4 chunks, 100 faces",
		"2 chunks have not come from the mesher (counted 2, came 2); the nearest: [[1 0 0] [3 0 0]]",
		"goroutine profile:",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the log does not hold %q:\n%s", want, got)
		}
	}
	// It is said once, however long it lasts.
	for s := 12.0; s < 60; s++ {
		if !w.look(2, 100, at(s)) {
			t.Fatal("a stop that lasts is no longer a stop")
		}
	}
	if n := strings.Count(read(), "loading has stood still"); n != 1 {
		t.Errorf("the stop was said %d times", n)
	}
	// It goes on, and ends.
	w.took(chunks[1])
	if w.look(3, 150, at(61)) || !strings.Contains(read(), "loading goes on again: 3 of 4 chunks") {
		t.Error("loading that goes on again is not said")
	}
	w.took(chunks[3])
	if w.look(4, 200, at(62)) || !strings.Contains(read(), "the land is loaded: 4 chunks, 200 faces, 62.0 s") {
		t.Errorf("the end of loading: %q", read())
	}
	before := read()
	if w.look(4, 200, at(500)) || read() != before {
		t.Error("something is said after loading has ended")
	}
}

func TestLoadingThatDoesNotStop(t *testing.T) {
	read := withLog(t)
	chunks := make([][3]int, 100)
	for i := range chunks {
		chunks[i] = [3]int{i, 0, 0}
	}
	t0 := time.Now()
	w := newLoadWatch(chunks, t0)
	for i := range chunks { // one chunk every 9 seconds is slow, and is not a stop
		w.took(chunks[i])
		if w.look(i+1, i, t0.Add(time.Duration(i*9)*time.Second)) {
			t.Fatalf("slow loading is said to have stopped at %d", i)
		}
	}
	if strings.Contains(read(), "WARNING") {
		t.Error("a warning was logged for slow loading")
	}
	// A count that is more than the chunks that came is a stop too: this
	// is the fault the watch is for.
	w = newLoadWatch(chunks[:3], t0)
	w.took(chunks[0])
	w.took(chunks[1])
	w.took(chunks[2])
	w.look(2, 0, t0)
	if !w.look(2, 0, t0.Add(11*time.Second)) || !strings.Contains(read(), "0 chunks have not come from the mesher (counted 2, came 3)") {
		t.Errorf("a count that does not match what came: %q", read())
	}
}

func TestWhereTheLogGoes(t *testing.T) {
	t.Setenv(LogEnv, "")
	if got := logPath("x.log"); got != "x.log" {
		t.Errorf("with -log: %q", got)
	}
	if got := logPath(""); filepath.Base(got) != "game.log" || filepath.Base(filepath.Dir(got)) != "logs" || filepath.Base(filepath.Dir(filepath.Dir(got))) != "Emberkeep" {
		t.Errorf("by default: %q", got)
	}
	t.Setenv(LogEnv, "from-env.log")
	if got := logPath(""); got != "from-env.log" {
		t.Errorf("with the environment: %q", got)
	}
	if got := logPath("x.log"); got != "x.log" {
		t.Errorf("-log does not come before the environment: %q", got)
	}
	t.Setenv(LogEnv, "none")
	if logPath("") != "" || logPath("none") != "" {
		t.Error("none is not no log")
	}
	// With no log, the game says nothing and does not fall over.
	old := glog
	glog = nil
	defer func() { glog = old }()
	w := newLoadWatch([][3]int{{0, 0, 0}}, time.Now())
	if !w.look(0, 0, time.Now().Add(time.Minute)) {
		t.Error("with no log a stop is not seen")
	}
	startLog("")
	if glog != nil {
		t.Error("a log was opened at no path")
	}
}

func TestAPasswordIsNotLogged(t *testing.T) {
	if got := option("password", "hearth"); got != "-password=(not logged)" {
		t.Errorf("a password is logged as %q", got)
	}
	if got := option("name", "Ann"); got != "-name=Ann" {
		t.Errorf("a name is logged as %q", got)
	}
	// The option the game takes a password in has that name.
	src, err := os.ReadFile("main.go")
	if err != nil || !strings.Contains(string(src), `flag.String("password", `) {
		t.Errorf("the game's password option is not named password (%v)", err)
	}
}
