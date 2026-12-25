package main

import (
	"math"
	"path/filepath"
	"time"

	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// What a player's game writes for a playtest besides the marks (#622,
// docs/playtest-journal.md): the moments it was slow on this computer, and,
// for a world of its own server, the world's journal.

const (
	slowLook    = 5.0 // seconds looked at together
	slowSettle  = 5.0 // seconds after a world came, or the window was behind another
	slowFPS     = 30
	slowFrameMS = 100
)

// slowWatch finds the moments the game was slow.
type slowWatch struct {
	out     *journal.Writer // nil until the first of them
	path    string          // the file, or "" for a picture and a test
	settled float64         // how long it has been a fair time to look
	secs    float64
	worst   float64
	frames  int
}

// pass takes one frame of dt seconds. It gives how slow the last seconds
// were when they are full and were slow. fair says that the frame is one to
// look at: the world is there, and the window is in front.
func (w *slowWatch) pass(dt float64, fair bool) (journal.Slow, bool) {
	if !fair {
		w.settled, w.secs, w.worst, w.frames = 0, 0, 0, 0
		return journal.Slow{}, false
	}
	if w.settled < slowSettle {
		w.settled += dt
		return journal.Slow{}, false
	}
	w.secs += dt
	w.worst = math.Max(w.worst, dt)
	w.frames++
	if w.secs < slowLook {
		return journal.Slow{}, false
	}
	e := journal.Slow{
		Event: journal.EventSlow, Secs: math.Round(w.secs*10) / 10,
		FPS: int(math.Round(float64(w.frames) / w.secs)), WorstMS: int(math.Round(w.worst * 1000)),
	}
	w.secs, w.worst, w.frames = 0, 0, 0
	return e, e.FPS < slowFPS || e.WorstMS >= slowFrameMS
}

// passSlow writes the last seconds down if the game was slow in them.
func (g *game) passSlow(dt float64, fair bool) {
	w := &g.slow
	e, slow := w.pass(dt, fair && g.settings.playtestKept())
	if !slow || w.path == "" {
		return
	}
	if w.out == nil {
		w.out = journal.Open(w.path, glog.Printf)
	}
	e.At, e.Seed, e.Keeper = time.Now(), g.land.Seed, journalKeeper()
	e.Realm, e.Place, e.Pos = realmWord(g.at.realm), g.placeNow(), g.player.Pos
	if g.sclock.known {
		e.Server = g.sclock.server(g.now())
	}
	w.out.Line(e)
}

func (g *game) endSlow() { g.slow.out.Close(time.Second) }

// playtestFile gives a file in the player's own playtest folder, or "" if
// there is no place for it.
func playtestFile(name string) string {
	p := settingsPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), journal.Folder, name)
}

// ownJournal is the file of the journal of a world whose server is in this
// program, or "" for none. Such a world has no folder, so it is in the
// player's own.
var ownJournal string

// ownJournalEnd ends that journal. It is called when the link is closed.
var ownJournalEnd = func() {}

// keepOwnJournal has the server in this program keep its journal.
func keepOwnJournal(s *server.Server) {
	if ownJournal == "" {
		return
	}
	out := journal.Open(ownJournal, glog.Printf)
	s.KeepJournal(out)
	ownJournalEnd = func() {
		s.EndJournal()
		out.Close(3 * time.Second)
	}
}
