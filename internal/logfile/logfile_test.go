package logfile

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestALogKeepsTheRunsBefore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "game.log")
	for run := 1; run <= Keep+3; run++ {
		l, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		l.Printf("run %d", run)
		l.Close()
	}
	// The newest run is in the log; the five before it under their numbers.
	if got := read(t, path); !strings.HasSuffix(got, "run 8\n") {
		t.Errorf("the log holds %q", got)
	}
	for n := 1; n <= Keep; n++ {
		if got := read(t, older(path, n)); !strings.Contains(got, "run "+string(rune('0'+8-n))+"\n") {
			t.Errorf("%s holds %q", filepath.Base(older(path, n)), got)
		}
	}
	if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != Keep+1 {
		t.Errorf("%d files are kept", len(files))
	}
	if older(path, 2) != filepath.Join(filepath.Dir(path), "game.2.log") {
		t.Errorf("an older log is named %s", older(path, 2))
	}
}

func TestLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.log")
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	l.now = func() time.Time { return time.Date(2026, 12, 15, 9, 8, 7, 6e6, time.UTC) }
	var also bytes.Buffer
	l.Also(&also)
	l.Printf("joined %s as player %d", "10.0.0.9:27400", 2)
	l.Printf("two\nlines\r\nin one")
	l.Printf("%s", strings.Repeat("x", 9000))
	l.Start("emberkeep", "0.1.0")
	l.Stacks()
	l.Close()
	l.Printf("after the end") // kept nowhere, and no fault
	got := read(t, path)
	lines := strings.Split(got, "\n")
	if lines[0] != "2026/12/15 09:08:07.006 joined 10.0.0.9:27400 as player 2" {
		t.Errorf("the first line is %q", lines[0])
	}
	if !strings.HasSuffix(lines[1], " two lines  in one") {
		t.Errorf("line ends inside a line: %q", lines[1])
	}
	if len(lines[2]) > 4100 || !strings.HasSuffix(lines[2], "...") {
		t.Errorf("a long line is %d letters", len(lines[2]))
	}
	if !strings.Contains(lines[3], "emberkeep 0.1.0 started: ") || !strings.Contains(lines[3], " cores, ") {
		t.Errorf("the start line is %q", lines[3])
	}
	if !strings.Contains(got, "goroutine profile:") || !strings.Contains(got, "TestLines") {
		t.Error("the log does not say where the program was")
	}
	if !strings.HasPrefix(also.String(), lines[0]+"\n") {
		t.Error("what was logged was not passed on")
	}
}

func TestALogStopsAtItsSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.log")
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	l.left = 1000
	for i := 0; i < 100; i++ {
		l.Printf("%s", strings.Repeat("y", 100))
	}
	l.Write([]byte("extra\n"))
	l.Close()
	got := read(t, path)
	if len(got) > 1100 || strings.Count(got, "the log is full") != 1 || strings.Contains(got, "extra") {
		t.Errorf("a log of %d bytes, said full %d times", len(got), strings.Count(got, "the log is full"))
	}
}

func TestTheFullNoticeIsInsideTheSizeLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.log")
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const limit = 100
	l.left = limit
	l.Write(bytes.Repeat([]byte{'x'}, 90))
	l.Write([]byte("one write too many"))
	l.Close()
	got := read(t, path)
	if len(got) > limit {
		t.Errorf("the %d-byte log grew to %d bytes", limit, len(got))
	}
	if strings.Count(got, fullLine) != 1 {
		t.Errorf("the log does not end with one full notice: %q", got)
	}
}

func TestNoLog(t *testing.T) {
	var l *Log
	l.Printf("nothing")
	l.Start("x", "y")
	l.Write([]byte("z"))
	l.Also(nil)
	l.Stacks()
	l.Crashes()
	l.Close()
	// A log that cannot be opened is an error, not a fault.
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "file"), nil, 0o644)
	if _, err := Open(filepath.Join(dir, "file", "game.log")); err == nil {
		t.Error("a log was opened inside a file")
	}
}

func TestTwoRunsAtOnce(t *testing.T) {
	// The second does not lose what the first has written or writes later.
	path := filepath.Join(t.TempDir(), "game.log")
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a.Printf("first, before")
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	b.Printf("second")
	a.Printf("first, after")
	a.Close()
	b.Close()
	all := read(t, path)
	if one, err := os.ReadFile(older(path, 1)); err == nil {
		all += string(one)
	}
	for _, want := range []string{"first, before", "second", "first, after"} {
		if strings.Count(all, want) != 1 {
			t.Errorf("%q is kept %d times", want, strings.Count(all, want))
		}
	}
}
