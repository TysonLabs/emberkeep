package main

import (
	"context"
	"errors"
	"time"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// Looking for a newer version while the launcher stays open. A look only
// reads the release's list and says what it found: it downloads nothing
// and changes nothing on the disk, so it can be made while a game or a
// server runs. The update itself is begun by the player, with nothing
// running.

const (
	lookEvery = 15 * time.Minute // between looks, with the launcher open
	lookSoon  = time.Minute      // a game that ends looks again, unless the last look is newer than this
	lookLimit = time.Minute      // a look that takes longer is given up
)

// answer is what a look the player asked for found.
type answer struct {
	newer string // the version that is out, "" if there is none newer
	err   error  // why it could not be looked for
}

// look asks, on its own goroutine, whether a newer version is out. asked
// says the player pressed for it, and is owed an answer. Nothing is asked
// while a check is under way: that check finds the same.
func (f *flow) look(asked bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ctx == nil || f.running || len(f.keys) == 0 {
		return
	}
	f.owed = f.owed || asked
	if f.looking {
		return
	}
	f.looking = true
	go func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, lookLimit)
		defer cancel()
		m, err := f.source.Latest(ctx, f.keys)
		f.looked(m, err)
	}(f.ctx)
}

// looked takes what a look found into the status.
func (f *flow) looked(m *update.Manifest, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.looking, f.lookedAt = false, time.Now()
	owed := f.owed
	f.owed = false
	if f.running {
		return // a check began meanwhile: what it finds counts
	}
	if err != nil {
		llog.Printf("a newer version could not be looked for: %v", err)
	} else if f.st.stage == failed {
		// There is no game, and now there is a release to get one from.
		go f.run(f.ctx)
		return
	} else if f.st.stage == ready {
		f.compare(m)
	}
	if owed {
		f.told = &answer{newer: f.st.newer, err: err}
	}
}

// compare notes in the status whether a release is newer than the game in
// use. It is called with mu held.
func (f *flow) compare(m *update.Manifest) {
	c, err := update.Compare(m.Version, f.st.version)
	_, fits := m.For(update.Client, f.os, f.arch)
	switch {
	case err != nil || !fits:
	case c > 0 && m.Version != f.store.Rejected():
		if f.st.newer != m.Version {
			llog.Printf("version %s is out", m.Version)
		}
		f.st.newer = m.Version
	default:
		f.st.newer = "" // a release can be taken back
		if c == 0 && f.st.behind == offline {
			f.st.behind, f.st.note = "", "Version "+m.Version+" is the newest."
		}
	}
}

// due says whether the last look or check is at least this long ago. The
// wall clock is read, since the other one stands still while a computer
// sleeps. A clock that was put back makes a look due.
func (f *flow) due(now time.Time, after time.Duration) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.running || f.looking {
		return false
	}
	since := now.Round(0).Sub(f.lookedAt.Round(0))
	return since >= after || since < 0
}

// answered gives what a look the player asked for found, once.
func (f *flow) answered() *answer {
	f.mu.Lock()
	defer f.mu.Unlock()
	a := f.told
	f.told = nil
	return a
}

// busy says whether something runs that an update must wait for.
func (u *ui) busy() bool { return u.game != nil || u.srv != nil || u.waiting }

// keepUp looks for a newer version from time to time and when a game has
// ended, and tells the player what a look they asked for found.
func (u *ui) keepUp(now time.Time) {
	after := lookEvery
	if u.wasBusy && !u.busy() {
		after = lookSoon
	}
	u.wasBusy = u.busy()
	if u.f.due(now, after) {
		u.f.look(false)
	}
	a := u.f.answered()
	switch {
	case a == nil:
	case errors.Is(a.err, update.ErrSignature):
		u.say("The newest release is not signed by the makers of the game, so it is not used.", true)
	case errors.Is(a.err, update.ErrManifest):
		u.say("The newest release is not put together rightly, so it is not used.", true)
	case a.err != nil:
		u.say("The newest version could not be looked for. Is this computer online?", true)
	case a.newer != "":
		u.say(u.outNow(a.newer), false)
	default:
		u.say("There is no newer version to get.", false)
	}
}

// outNow says that a newer version is out, and how to get it.
func (u *ui) outNow(newer string) string {
	if u.busy() {
		return "Version " + newer + " is out. Close the game and stop the server to update."
	}
	if u.at == atHome {
		return "Version " + newer + " is out. Press UPDATE to get it."
	}
	return "Version " + newer + " is out. Press UPDATE on Home to get it."
}

// checkNow looks for a newer version because the player asked. With no
// game to play the whole check is run again.
func (u *ui) checkNow() {
	if u.f.status().stage == failed {
		u.f.again()
		return
	}
	u.say("Looking for a newer version…", false)
	u.f.look(true)
}

// update gets the version that is out. The status changes at once, so
// nothing can be started on the version that is about to be replaced.
func (u *ui) update() {
	f := u.f
	if u.busy() || f.ctx == nil {
		return
	}
	f.mu.Lock()
	if f.st.stage != ready || f.st.newer == "" {
		f.mu.Unlock()
		return
	}
	llog.Printf("the player asked for version %s", f.st.newer)
	f.st.stage, f.st.newer, f.st.note = checking, "", "Looking for the newest version..."
	f.mu.Unlock()
	u.say("", false)
	f.again()
}
