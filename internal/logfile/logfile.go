// Package logfile keeps what a program says in a file, so that it can be
// read after the program has gone: the game on Windows has no console, and
// what a player saw go wrong cannot be found again without it.
//
// A log is one file. When a program starts, the log of the run before is
// kept under another name, game.log as game.1.log, and so on up to a
// number of runs. A log stops growing at a size, so a program that says
// the same thing for ever does not fill the disk.
//
// It does not use the graphics library.
package logfile

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strings"
	"sync"
	"time"
)

const (
	// Keep is how many logs of earlier runs are kept.
	Keep = 5
	// Max is the most bytes one log holds.
	Max = 8 << 20
	// fullLine is kept inside Max, not added after the log has reached Max.
	fullLine = "the log is full: nothing more is kept from this run\n"
)

// Log is a log file. A nil Log takes everything and keeps nothing, so a
// program that could not open its log goes on without one.
type Log struct {
	mu   sync.Mutex
	f    *os.File
	also io.Writer // what is written is passed on here too; may be nil
	left int64
	full bool
	now  func() time.Time
}

// older gives the name the log of n runs ago is kept under.
func older(path string, n int) string {
	ext := filepath.Ext(path)
	return fmt.Sprintf("%s.%d%s", strings.TrimSuffix(path, ext), n, ext)
}

// Open starts a new log at a path, and keeps the logs of the runs before.
// The folder is made if it is not there.
//
// If the log before cannot be given its other name, which is so on Windows
// while another copy of the program still writes it, the new log is added
// to the end of the same file: both are then in one file, each line whole.
func Open(path string) (*Log, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); err == nil {
		os.Remove(older(path, Keep))
		for n := Keep - 1; n >= 1; n-- {
			os.Rename(older(path, n), older(path, n+1))
		}
		os.Rename(path, older(path, 1))
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &Log{f: f, left: Max, now: time.Now}, nil
}

// Also passes everything that is logged on to another writer too.
func (l *Log) Also(w io.Writer) {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.also = w
	l.mu.Unlock()
}

// Write adds bytes to the log as they are. It never fails: a log that
// cannot be written must not stop the program.
func (l *Log) Write(p []byte) (int, error) {
	if l == nil {
		return len(p), nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.write(p)
	return len(p), nil
}

func (l *Log) write(p []byte) {
	if l.also != nil {
		l.also.Write(p)
	}
	if l.f == nil || l.full {
		return
	}
	// Leave room for the notice that explains why the rest of this write,
	// and all later writes, were not kept. The notice is part of the size
	// limit too.
	if int64(len(p)+len(fullLine)) > l.left {
		l.full = true
		if int64(len(fullLine)) <= l.left {
			n, _ := l.f.WriteString(fullLine)
			l.left -= int64(n)
		}
		return
	}
	n, _ := l.f.Write(p)
	l.left -= int64(n)
}

// Printf adds one line, with the time in front. A line is at most 4,000
// letters, and has no line ends inside it.
func (l *Log) Printf(format string, args ...any) {
	if l == nil {
		return
	}
	msg := fmt.Sprintf(format, args...)
	if len(msg) > 4000 {
		msg = msg[:4000] + "..."
	}
	msg = strings.NewReplacer("\r", " ", "\n", " ").Replace(msg)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.write([]byte(l.now().Format("2006/01/02 15:04:05.000 ") + msg + "\n"))
}

// Start writes the first lines of a run: what the program is, and what it
// runs on.
func (l *Log) Start(program, version string) {
	l.Printf("%s %s started: %s %s, %d cores, %s, process %d", program, version,
		runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version(), os.Getpid())
}

// Crashes sends what the program prints when it fails outright, with where
// every part of it was, to the log as well as to standard error.
func (l *Log) Crashes() {
	if l == nil || l.f == nil {
		return
	}
	debug.SetCrashOutput(l.f, debug.CrashOptions{})
}

// Stacks writes where every part of the program is now. It is for a
// program that has stopped making progress.
func (l *Log) Stacks() {
	if l == nil {
		return
	}
	var b strings.Builder
	pprof.Lookup("goroutine").WriteTo(&b, 1)
	text := b.String()
	if len(text) > 256<<10 {
		text = text[:256<<10] + "\n(cut short)\n"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.write([]byte(text))
}

// Close ends the log.
func (l *Log) Close() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f != nil {
		l.f.Close()
		l.f = nil
	}
}

// Dir gives the folder logs are kept in, inside a program's own folder.
func Dir(home string) string { return filepath.Join(home, "logs") }

// The environment variables that say where the game and the server keep
// their logs. The launcher sets them, so that every log is in one folder.
// A program's -log option comes before its variable.
const (
	GameEnv   = "EMBERKEEP_LOG"
	ServerEnv = "EMBERKEEP_SERVER_LOG"
)

// None is the path that means: keep no log.
const None = "none"

// Path gives where a program's log goes: what its option says, then what
// its environment variable says, then a default. It gives "" for no log.
func Path(option, env, byDefault string) string {
	path := option
	if path == "" {
		path = os.Getenv(env)
	}
	if path == "" {
		path = byDefault
	}
	if path == None {
		return ""
	}
	return path
}
