package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/logfile"
)

// tail takes what a program writes, passes it on, and keeps its last line.
type tail struct {
	out  io.Writer         // where it is passed on to; may be nil
	each func(line string) // told every whole line; may be nil

	mu      sync.Mutex
	partial []byte
	last    string
}

func (t *tail) Write(p []byte) (int, error) {
	if t.out != nil {
		t.out.Write(p)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.partial = append(t.partial, p...)
	for {
		i := strings.IndexByte(string(t.partial), '\n')
		if i < 0 {
			break
		}
		line := strings.TrimSpace(string(t.partial[:i]))
		t.partial = t.partial[i+1:]
		if line != "" {
			t.last = line
			if t.each != nil {
				t.each(line)
			}
		}
	}
	if len(t.partial) > 4096 { // a line with no end is not kept for ever
		t.partial = t.partial[:0]
	}
	return len(p), nil
}

// lastLine gives the last whole line, at most 200 letters of it.
func (t *tail) lastLine() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return typeInto("", []rune(t.last), 0, 200)
}

// proc is a program the launcher has started.
type proc struct {
	cmd   *exec.Cmd
	said  *tail
	stdin io.WriteCloser // for a server: closing it stops the server
	done  chan struct{}  // closed when the program has ended
	err   error          // how it ended; read after done is closed
	in    *atomic.Bool   // for a game: a server has let it in

	began   time.Time // when it was started
	version string    // the version of the game or the server
	proven  bool      // for a game: its version is noted as one that runs
}

// letIn says whether a server has let a game in.
func (p *proc) letIn() bool { return p.in != nil && p.in.Load() }

func begin(cmd *exec.Cmd, said *tail) (*proc, error) {
	quiet(cmd)
	cmd.Stderr = said
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &proc{cmd: cmd, said: said, done: make(chan struct{}), began: time.Now()}
	go func() {
		p.err = cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// ended says whether the program has ended, and how.
func (p *proc) ended() (bool, error) {
	select {
	case <-p.done:
		return true, p.err
	default:
		return false, nil
	}
}

// environment gives the environment for a game or a server: this
// program's, with the password a server asks for, or with none, and with
// where the program is to keep its log, unless that is set already.
func environment(password, logEnv, logPath string) []string {
	var env []string
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, host.PasswordEnv+"=") {
			env = append(env, v)
		}
	}
	if password != "" {
		env = append(env, host.PasswordEnv+"="+password)
	}
	if logEnv != "" && os.Getenv(logEnv) == "" {
		env = append(env, logEnv+"="+logPath)
	}
	return env
}

// llog is the launcher's own log. It is nil when none is kept.
var llog *logfile.Log

// logOf gives where a program the launcher starts keeps its log.
func logOf(dir, name string) string { return filepath.Join(logfile.Dir(dir), name) }

// openFolder shows a folder in the system's file browser.
func openFolder(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := "xdg-open"
	switch runtime.GOOS {
	case "windows":
		name = "explorer.exe"
		if root := os.Getenv("SystemRoot"); root != "" {
			name = filepath.Join(root, "explorer.exe")
		}
	case "darwin":
		name = "/usr/bin/open"
	}
	cmd := exec.Command(name, dir)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // the file browser says nothing useful when it ends
	return nil
}

// choice is how the player chose to play.
type choice struct {
	name     string
	join     string // the server's address; empty to play alone
	password string
}

// gameArgs gives the arguments the game is started with. The password is
// not one of them: it goes in the environment.
func gameArgs(dir string, c choice) []string {
	var args []string
	if c.name != "" {
		args = append(args, "-name", c.name)
	}
	if c.join != "" {
		// The player's key is kept with the game, so that a launcher told
		// to use another folder is another player.
		args = append(args, "-join", c.join, "-key", filepath.Join(dir, "player.key"))
	}
	return args
}

// startGame runs the game.
func startGame(path, dir string, c choice) (*proc, error) {
	cmd := exec.Command(path, gameArgs(dir, c)...)
	cmd.Dir = dir // the game looks for a models folder here
	cmd.Env = environment(c.password, logfile.GameEnv, logOf(dir, "game.log"))
	cmd.Stdout = os.Stdout
	// What the game prints when it fails is kept in the launcher's log.
	// One line says that a server let it in.
	in := new(atomic.Bool)
	p, err := begin(cmd, &tail{out: io.MultiWriter(os.Stderr, llog), each: func(line string) {
		if client.SaysJoined(line) {
			in.Store(true)
		}
	}})
	if err != nil {
		return nil, err
	}
	p.in = in
	return p, nil
}

// served is what a server the launcher started has said of itself.
type served struct {
	mu        sync.Mutex
	listening bool
	addrs     []string // where players on this network join
}

func (s *served) hear(line string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// A line of the server's log is a date, a time, and what it says.
	if i := strings.Index(line, host.SaysJoinAt); i >= 0 {
		if a := strings.TrimSpace(line[i+len(host.SaysJoinAt):]); a != "" && len(s.addrs) < 4 {
			s.addrs = append(s.addrs, typeInto("", []rune(a), 0, addrMax))
		}
	} else if strings.Contains(line, host.SaysListening) {
		s.listening = true
	}
}

func (s *served) state() (listening bool, addrs []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listening, append([]string(nil), s.addrs...)
}

// worldDir is where a server the launcher starts keeps its world.
func worldDir(dir string) string { return filepath.Join(dir, "world") }

// startServer runs the server program. It stops when its standard input
// is closed, which also happens if the launcher dies.
//
// addr is the address it listens on; with none it listens on every
// address of this computer, on the usual port.
//
// home is the folder of the world it opens; dir is the launcher's own,
// where the log is kept. playtest has it keep a playtest journal (#622).
func startServer(path, dir, home, password, addr string, playtest bool) (*proc, *served, error) {
	world := worldDir(home)
	if err := os.MkdirAll(world, 0o755); err != nil {
		return nil, nil, err
	}
	args := []string{"-dir", world, "-stop-with-stdin"}
	if addr != "" {
		args = append(args, "-addr", addr)
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	cmd.Env = environment(password, logfile.ServerEnv, logOf(dir, "server.log"))
	if playtest {
		cmd.Env = append(cmd.Env, journal.ServerEnv+"=1")
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	// The server writes its log to standard output and what stops it from
	// starting to standard error. Both are read as one.
	s := &served{}
	said := &tail{out: os.Stderr, each: s.hear}
	cmd.Stdout = said
	p, err := begin(cmd, said)
	if err != nil {
		stdin.Close()
		return nil, nil, err
	}
	p.stdin = stdin
	return p, s, nil
}

// stopTime is how long a server is given to save and stop.
const stopTime = 20 * time.Second

// stop asks a server to save and stop, and waits for it. A server that
// does not stop in time is ended.
func (p *proc) stop(wait time.Duration) error {
	if p.stdin != nil {
		p.stdin.Close()
	}
	select {
	case <-p.done:
		return p.err
	case <-time.After(wait):
		p.cmd.Process.Kill()
		<-p.done
		return errors.New("the server did not stop in time and was ended")
	}
}

// why says, for the player, why a program ended with an error.
func (p *proc) why(what string) string {
	line := p.said.lastLine()
	// The server's lines begin with a date and a time.
	if f := strings.Fields(line); len(f) > 2 && strings.Count(f[0], "/") == 2 && strings.Count(f[1], ":") == 2 {
		line = strings.Join(f[2:], " ")
	}
	line = strings.TrimPrefix(strings.TrimPrefix(line, "emberkeep: "), "emberkeep-server: ")
	if line == "" {
		return what + " stopped with an error."
	}
	return what + " stopped: " + line
}
