package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/logfile"
	"github.com/TysonLabs/emberkeep/internal/version"
)

// The game keeps a log of each run in a file: on Windows it has no console,
// and what went wrong on a player's computer cannot be found again without
// one. See docs/logs.md.

// LogEnv is the environment variable that says where the game's log goes.
// The launcher sets it. The -log option comes before it.
const LogEnv = logfile.GameEnv

// glog is the log of this run. It is nil when no log is kept; a nil log
// takes everything and keeps nothing.
var glog *logfile.Log

// logPath gives where the log goes: what -log says, then what the
// environment says, then game.log in the logs folder of the Emberkeep
// folder. "none" is no log.
func logPath(option string) string {
	byDefault := logfile.None
	if base, err := os.UserConfigDir(); err == nil {
		byDefault = filepath.Join(logfile.Dir(filepath.Join(base, "Emberkeep")), "game.log")
	}
	return logfile.Path(option, LogEnv, byDefault)
}

// startLog opens the log and writes how the game was started. A log that
// cannot be opened is said once and the game goes on.
func startLog(path string) {
	if path == "" {
		return
	}
	l, err := logfile.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep: no log is kept:", err)
		return
	}
	glog = l
	glog.Crashes()
	glog.Start("emberkeep", version.Version)
	glog.Printf("started with: %s", startedWith())
	sayCodexWrong()
}

// option gives one option as the log shows it.
func option(name, value string) string {
	if name == "password" {
		value = "(not logged)"
	}
	return "-" + name + "=" + value
}

// startedWith gives the options the game was started with. A password is
// never one of them.
func startedWith() string {
	var set []string
	flag.Visit(func(f *flag.Flag) { set = append(set, option(f.Name, f.Value.String())) })
	if len(set) == 0 {
		return "no options"
	}
	return strings.Join(set, " ")
}

// logGraphics sends what the graphics library says to the log: all of it
// while the window opens, which names the graphics card and its driver,
// and after that only what is a warning or worse.
func logGraphics(opening bool) {
	if glog == nil {
		return
	}
	level := rl.LogWarning
	if opening {
		level = rl.LogInfo
	}
	rl.SetTraceLogCallback(func(kind int, msg string) {
		glog.Printf("graphics: %s", msg)
	})
	rl.SetTraceLogLevel(level)
}

// loadWatch watches the land being drawn at the start, and says so in the
// log if it stops before it is done.
type loadWatch struct {
	chunks [][3]int        // every chunk that is to come, nearest first
	came   map[[3]int]bool // those that have
	done   bool

	began   time.Time
	last    int       // how many had come at the last look
	changed time.Time // when that number last changed
	said    time.Time // when progress was last logged
	stopped bool      // the land has stopped coming, and the log says so

	uploads uploads // what has gone to the graphics card
	waiting int     // meshes finished and not taken yet, at the last look
}

const (
	// progressEvery is how often the log says how far loading is.
	progressEvery = 5 * time.Second
	// stallAfter is how long loading may stand still before it is a fault.
	stallAfter = 10 * time.Second
)

func newLoadWatch(chunks [][3]int, now time.Time) *loadWatch {
	return &loadWatch{chunks: chunks, came: make(map[[3]int]bool, len(chunks)), began: now, changed: now, said: now}
}

// took notes that a chunk has come from the mesher.
func (w *loadWatch) took(c [3]int) { w.came[c] = true }

// sent notes a frame's uploads, and how many finished meshes still wait.
// Many waiting says that the graphics card holds loading up, not the
// mesher.
func (w *loadWatch) sent(u uploads, waiting int) {
	w.uploads.add(u)
	w.waiting = waiting
}

// missing gives how many chunks have not come, and the nearest few.
func (w *loadWatch) missing(few int) (n int, first [][3]int) {
	for _, c := range w.chunks {
		if !w.came[c] {
			if n++; len(first) < few {
				first = append(first, c)
			}
		}
	}
	return n, first
}

// look is told, each frame, how many chunks are counted as loaded. It
// reports whether loading has stopped short.
func (w *loadWatch) look(loaded, faces int, now time.Time) bool {
	if w.done {
		return false
	}
	total := len(w.chunks)
	if loaded == total {
		w.done, w.stopped = true, false
		glog.Printf("the land is loaded: %d chunks, %d faces, %.1f s", total, faces, now.Sub(w.began).Seconds())
		glog.Printf("loading: %v", w.uploads)
		return false
	}
	if loaded != w.last {
		if w.stopped {
			glog.Printf("loading goes on again: %d of %d chunks", loaded, total)
		}
		w.last, w.changed, w.stopped = loaded, now, false
	}
	if now.Sub(w.said) >= progressEvery {
		w.said = now
		glog.Printf("loading: %d of %d chunks, %d faces; %d finished meshes wait; %v", loaded, total, faces, w.waiting, w.uploads)
	}
	if !w.stopped && now.Sub(w.changed) >= stallAfter {
		w.stopped = true
		n, first := w.missing(20)
		glog.Printf("WARNING: loading has stood still for %.0f s at %d of %d chunks, %d faces", now.Sub(w.changed).Seconds(), loaded, total, faces)
		glog.Printf("WARNING: %d chunks have not come from the mesher (counted %d, came %d); the nearest: %v", n, loaded, len(w.came), first)
		glog.Printf("where every part of the game is now:")
		glog.Stacks()
	}
	return w.stopped
}

// pulse says, once a minute, that the game is running and how.
type pulse struct{ last time.Time }

func (p *pulse) beat(g *game, sc *scene, now time.Time) {
	if glog == nil || now.Sub(p.last) < time.Minute {
		return
	}
	if !p.last.IsZero() {
		glog.Printf("running: %d frames a second, %d faces, %d drawn, %d other players, at %.0f %.0f %.0f",
			rl.GetFPS(), sc.faces, sc.drawn, len(g.others), g.player.Pos[0], g.player.Pos[1], g.player.Pos[2])
	}
	p.last = now
}
