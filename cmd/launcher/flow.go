package main

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// A launcher goes through these stages.
type stage int

const (
	checking    stage = iota // asking what the newest release is
	downloading              // fetching it
	ready                    // there is a game to play
	failed                   // there is no game to play
	restarting               // a newer launcher is in this one's place: start it
)

// What status.behind says when the version played may not be the newest.
const (
	offline      = "Offline"       // there was no newest version to be had
	updateFailed = "Update failed" // it was found, and could not be installed
)

// status is what the window shows.
type status struct {
	stage    stage
	note     string // one line for the player
	done, of int64  // bytes, while downloading
	version  string // of the game that will be played
	path     string // where that game is
	server   string // where the server program is; empty if there is none
	rejected string // a newer version that did not start here, and is held back
	newer    string // a version that came out since, and is not installed yet: see live.go
	behind   string // why the version played may not be the newest, in two words: "" when it is
}

// flow finds the game to play: the newest release if it can be had, and
// the one already installed if not.
type flow struct {
	store    update.Store
	source   update.Source
	keys     []ed25519.PublicKey
	os, arch string
	// launcher is the version of this launcher, and swap puts a newer
	// launcher, downloaded and checked, in this one's place. With no swap
	// the launcher never changes itself for another.
	launcher string
	swap     func(newer string) error
	// swapped says an older launcher just started this one in its place:
	// the first check does not swap again. A later one may.
	swapped bool

	// ctx is what a check started later runs under. With none, only the
	// first check is ever run.
	ctx context.Context

	mu      sync.Mutex
	st      status
	running bool // a check is under way
	rerun   bool // another check was asked for while it was under way

	discardLook bool      // a full check superseded the outstanding look
	looking     bool      // a look for a newer version is under way
	owed        bool      // the player asked for it
	told        *answer   // what it found, until the window has said it
	lookedAt    time.Time // when the last look or check ended
}

func (f *flow) status() status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.st
}

func (f *flow) set(s status) {
	f.mu.Lock()
	if s.stage != f.st.stage || (s.note != f.st.note && s.stage != downloading) {
		llog.Printf("%s", s.note)
	}
	f.st = s
	f.mu.Unlock()
}

// installed gives the game that is on disk already, if there is one.
func (f *flow) installed() (version, path string, ok bool) {
	path, ok = f.store.Path(update.FileName(update.Client, f.os, f.arch))
	return f.store.Current(), path, ok
}

// serverPath gives the server program that is on disk, or "".
func (f *flow) serverPath() string {
	path, _ := f.store.Path(update.FileName(update.Server, f.os, f.arch))
	return path
}

// fallBack ends a check that could not get the newest release: the game
// on disk is played if there is one.
func (f *flow) fallBack(behind, why string) {
	if v, path, ok := f.installed(); ok {
		f.set(status{stage: ready, version: v, path: path, server: f.serverPath(), behind: behind, note: why + " Playing version " + v + ", which is installed."})
		return
	}
	f.set(status{stage: failed, note: why})
}

// newest ends a check that has the newest version in use: the versions
// that are no longer wanted are removed. The version before is kept.
func (f *flow) newest(s status) {
	if gone := f.store.Prune(); len(gone) > 0 {
		llog.Printf("removed old versions: %s", strings.Join(gone, ", "))
	}
	f.set(s)
}

// notGot says, for the player, why a download did not end.
func notGot(err error) string {
	if errors.Is(err, update.ErrSpace) {
		return "There is not enough room on the disk for the new version. Free some room, then press CHECK FOR UPDATES in Settings."
	}
	return "The new version could not be downloaded. What came is kept, and the download goes on from there: press CHECK FOR UPDATES in Settings."
}

// repair fetches again the files of the version in use that are not as
// the release has them.
func (f *flow) repair(ctx context.Context, m *update.Manifest, wrong []update.File) {
	note := "Repairing version " + m.Version + "..."
	var total, before int64
	for _, w := range wrong {
		total += w.Size
	}
	names := make([]string, 0, len(wrong))
	f.set(status{stage: downloading, version: m.Version, of: total, note: note})
	for _, w := range wrong {
		names = append(names, w.Name)
		if _, err := f.source.Fetch(ctx, w, f.store.VersionDir(m.Version), func(done, of int64) {
			f.set(status{stage: downloading, version: m.Version, done: before + done, of: total, note: note})
		}); err != nil {
			llog.Printf("%s could not be repaired: %v", w.Name, err)
			why := "A file of version " + m.Version + " is damaged and could not be fetched again."
			if errors.Is(err, update.ErrSpace) {
				why = "A file of version " + m.Version + " is damaged, and there is not enough room on the disk to fetch it again."
			}
			// The game file may be the damaged one: say so, and let the
			// player try. Nothing is run that the launcher did not check
			// when it was downloaded.
			if _, path, ok := f.installed(); ok {
				f.set(status{stage: ready, version: m.Version, path: path, server: f.serverPath(), behind: "Damaged files", note: why + " Close the game and any server, then press CHECK FILES in Settings."})
			} else {
				f.set(status{stage: failed, note: why})
			}
			return
		}
		before += w.Size
	}
	llog.Printf("repaired version %s: %s", m.Version, strings.Join(names, ", "))
	_, path, _ := f.installed()
	f.newest(status{stage: ready, version: m.Version, path: path, server: f.serverPath(), note: fmt.Sprintf("Version %s was repaired: %d of its files were damaged or missing.", m.Version, len(wrong))})
}

// run checks for the newest release and installs it. It ends in ready or
// failed.
func (f *flow) run(ctx context.Context) {
	f.mu.Lock()
	if f.running {
		f.mu.Unlock()
		return
	}
	f.running = true
	f.discardLook, f.owed, f.told = f.looking, false, nil
	swap := f.swap
	if f.swapped {
		swap = nil
	}
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.running, f.swapped, f.lookedAt = false, false, time.Now()
		rerun, next := f.rerun, f.ctx
		f.rerun = false
		f.mu.Unlock()
		if rerun && next != nil {
			go f.run(next)
		}
	}()
	if n := f.store.Tidy(time.Now()); n > 0 {
		llog.Printf("cleared away %d things a stopped launcher left behind", n)
	}
	f.set(status{stage: checking, note: "Looking for the newest version..."})
	if len(f.keys) == 0 {
		f.fallBack(offline, "This launcher was built with no release key, so it cannot check a download.")
		return
	}
	m, err := f.source.Latest(ctx, f.keys)
	switch {
	case errors.Is(err, update.ErrSignature):
		f.fallBack(updateFailed, "The newest release is not signed by the makers of the game. It was not installed.")
		return
	case errors.Is(err, update.ErrManifest):
		f.fallBack(updateFailed, "The newest release is not put together rightly. It was not installed.")
		return
	case err != nil:
		f.fallBack(offline, "The newest version could not be looked for. Is this computer online?")
		return
	}
	// A newer launcher comes first: it may know things this one does not.
	if self, ok := m.For(update.Launcher, f.os, f.arch); ok && swap != nil {
		if c, err := update.Compare(m.Version, f.launcher); err == nil && c > 0 {
			f.set(status{stage: downloading, version: m.Version, of: self.Size, note: "Getting a newer launcher..."})
			path, err := f.source.Fetch(ctx, self, filepath.Join(f.store.Dir, "launcher", m.Version), func(done, of int64) {
				f.set(status{stage: downloading, version: m.Version, done: done, of: of, note: "Getting a newer launcher..."})
			})
			if err == nil && swap(path) == nil {
				f.set(status{stage: restarting, version: m.Version, note: "Starting the newer launcher..."})
				return
			}
			// The game can still be played with this launcher.
		}
	}
	// A version that did not start here is not put in again by itself.
	if bad := f.store.Rejected(); bad == m.Version {
		if v, path, ok := f.installed(); ok {
			f.set(status{stage: ready, version: v, path: path, server: f.serverPath(), rejected: bad, note: held(bad, v)})
			return
		}
		f.store.Forgive() // there is nothing else to play
	}
	file, ok := m.For(update.Client, f.os, f.arch)
	if !ok {
		f.fallBack(updateFailed, fmt.Sprintf("Version %s has no game for this kind of computer (%s, %s).", m.Version, f.os, f.arch))
		return
	}
	host, hosts := m.For(update.Server, f.os, f.arch)
	v, have, ok := f.installed()
	ok = ok && v == m.Version // the game of the newest version is here
	if ok {
		// The files are checked against the release each time: one that
		// is damaged is fetched again.
		wrong, _ := f.store.Check(m, f.os, f.arch)
		if len(wrong) == 0 {
			f.newest(status{stage: ready, version: v, path: have, server: f.serverPath(), note: "Version " + v + " is the newest."})
			return
		}
		f.repair(ctx, m, wrong)
		return
	}
	note := "Getting version " + m.Version + "..."
	var total int64
	if !ok {
		total = file.Size
	}
	if hosts {
		total += host.Size
	}
	f.set(status{stage: downloading, version: m.Version, of: total, note: note})
	// The server program comes first: the game is what makes a version the
	// one in use, so a version in use always has both.
	var before int64
	if hosts {
		if _, err := f.source.Fetch(ctx, host, f.store.VersionDir(m.Version), func(done, of int64) {
			f.set(status{stage: downloading, version: m.Version, done: done, of: total, note: note})
		}); err != nil {
			f.fallBack(updateFailed, notGot(err))
			return
		}
		before = host.Size
	}
	if ok {
		// Only the server program was missing. The game is not fetched
		// again: it may be running.
		f.newest(status{stage: ready, version: v, path: have, server: f.serverPath(), note: "Version " + v + " is the newest."})
		return
	}
	path, err := f.store.Install(ctx, f.source, m, file, func(done, of int64) {
		f.set(status{stage: downloading, version: m.Version, done: before + done, of: total, note: note})
	})
	switch {
	case errors.Is(err, update.ErrOlder):
		f.fallBack(offline, "The release on offer is older than the game that is installed. It was not installed.")
	case errors.Is(err, update.ErrFile):
		f.fallBack(updateFailed, "The download was not the file the release lists. It was not kept.")
	case err != nil:
		f.fallBack(updateFailed, notGot(err))
	default:
		f.newest(status{stage: ready, version: m.Version, path: path, server: f.serverPath(), note: "Version " + m.Version + " is installed."})
	}
}
