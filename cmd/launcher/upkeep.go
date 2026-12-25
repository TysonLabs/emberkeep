package main

import (
	"errors"
	"os/exec"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/client"
)

// What the launcher does when a game ends, beyond saying so: it goes back
// a version when a new one does not start, and looks for an update when a
// server turned the game away for being old.

// startWindow is how long a game must run to count as one that starts. A
// game of a version that has never run, and ends with an error sooner
// than this, did not start.
const startWindow = 20 * time.Second

// ending is how a game ended, as the launcher takes it.
type ending int

const (
	endedWell      ending = iota // no error
	endedOutside                 // the game worked: a server could not be joined, or was lost
	endedOlder                   // as endedOutside, and the server is newer than the game
	endedUnstarted               // a version that has never run did not start
	endedBadly                   // any other error
)

// judge says how a game ended. err is how its process ended, ran is how
// long it ran, proven says a game of its version has run before, and last
// is the last line it printed.
func judge(err error, ran time.Duration, proven bool, last string) ending {
	if err == nil {
		return endedWell
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == client.ExitOutside {
		if client.SaysOlderGame(last) {
			return endedOlder
		}
		return endedOutside
	}
	if !proven && ran < startWindow {
		return endedUnstarted
	}
	return endedBadly
}

// goBack takes the version in use for one that does not start here, and
// goes back to the version before it. It says what it did, and reports
// whether it went back.
func (u *ui) goBack(version string) bool {
	prev, err := u.f.store.Reject(version)
	if err != nil {
		return false // there is no version before: the error is shown as it is
	}
	llog.Printf("version %s did not start: going back to version %s", version, prev)
	u.say("Version "+version+" did not start on this computer. The launcher went back to version "+prev+". Press PLAY.", true)
	// Reject changes the version in use before the check below starts. Keep
	// the status in step with the store so the shell cannot call the rejected
	// version up to date in the meantime (or forever when later checks are
	// unavailable).
	if v, path, ok := u.f.installed(); ok {
		u.f.set(status{stage: ready, version: v, path: path, server: u.f.serverPath(), rejected: version, note: held(version, v)})
	}
	// A check can start a newer launcher in this one's place, which would
	// stop a server that others play on. keepUp looks instead, and what it
	// finds is offered when the server has stopped.
	if !u.hosting() {
		u.f.again()
	}
	return true
}

// olderGame looks for a newer version when a server turned the game away
// for being old. While others play on a server of this launcher it only
// looks: a check can start a newer launcher, which would stop that server.
func (u *ui) olderGame() {
	u.say("The server is newer than this game. Looking for a newer version...", true)
	if u.hosting() {
		u.f.look(true)
		return
	}
	u.f.again()
}

// tryAgain forgets that a version did not start, and gets it again.
func (u *ui) tryAgain() {
	if err := u.f.store.Forgive(); err != nil {
		u.say("That could not be done: "+err.Error(), true)
		return
	}
	llog.Printf("the version that did not start is tried again")
	u.say("", false)
	u.f.again()
}

// again runs the check for the newest version once more. A request made
// during a check is remembered and runs when that check ends. It does
// nothing in a launcher that was given no way to run later checks.
func (f *flow) again() {
	f.mu.Lock()
	busy, ctx := f.running, f.ctx
	if busy && ctx != nil {
		f.rerun = true
	}
	f.mu.Unlock()
	if busy || ctx == nil {
		return
	}
	go f.run(ctx)
}

// rest waits for a check that is under way to end, but no longer than most:
// a download that was stopped keeps what came, and a newer launcher that is
// being put in place is put there whole.
func (f *flow) rest(most time.Duration) {
	for end := time.Now().Add(most); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		f.mu.Lock()
		running := f.running
		f.mu.Unlock()
		if !running {
			return
		}
	}
}

// held says, for the player, that a version is held back.
func held(rejected, playing string) string {
	return strings.TrimSpace("Version " + rejected + " did not start on this computer, so version " + playing +
		" is played. A newer version will be tried when there is one.")
}
