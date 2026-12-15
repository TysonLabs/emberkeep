package main

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// A launcher goes through these stages.
type stage int

const (
	checking    stage = iota // asking what the newest release is
	downloading              // fetching it
	ready                    // there is a game to play
	failed                   // there is no game to play
)

// status is what the window shows.
type status struct {
	stage    stage
	note     string // one line for the player
	done, of int64  // bytes, while downloading
	version  string // of the game that will be played
	path     string // where that game is
}

// flow finds the game to play: the newest release if it can be had, and
// the one already installed if not.
type flow struct {
	store    update.Store
	source   update.Source
	keys     []ed25519.PublicKey
	os, arch string

	mu sync.Mutex
	st status
}

func (f *flow) status() status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.st
}

func (f *flow) set(s status) {
	f.mu.Lock()
	f.st = s
	f.mu.Unlock()
}

// installed gives the game that is on disk already, if there is one.
func (f *flow) installed() (version, path string, ok bool) {
	path, ok = f.store.Path(update.FileName(update.Client, f.os, f.arch))
	return f.store.Current(), path, ok
}

// fallBack ends a check that could not get the newest release: the game
// on disk is played if there is one.
func (f *flow) fallBack(why string) {
	if v, path, ok := f.installed(); ok {
		f.set(status{stage: ready, version: v, path: path, note: why + " Playing version " + v + ", which is installed."})
		return
	}
	f.set(status{stage: failed, note: why})
}

// run checks for the newest release and installs it. It ends in ready or
// failed.
func (f *flow) run(ctx context.Context) {
	f.set(status{stage: checking, note: "Looking for the newest version..."})
	if len(f.keys) == 0 {
		f.fallBack("This launcher was built with no release key, so it cannot check a download.")
		return
	}
	m, err := f.source.Latest(ctx, f.keys)
	switch {
	case errors.Is(err, update.ErrSignature):
		f.fallBack("The newest release is not signed by the makers of the game. It was not installed.")
		return
	case errors.Is(err, update.ErrManifest):
		f.fallBack("The newest release is not put together rightly. It was not installed.")
		return
	case err != nil:
		f.fallBack("The newest version could not be looked for. Is this computer online?")
		return
	}
	file, ok := m.For(update.Client, f.os, f.arch)
	if !ok {
		f.fallBack(fmt.Sprintf("Version %s has no game for this kind of computer (%s, %s).", m.Version, f.os, f.arch))
		return
	}
	if v, path, ok := f.installed(); ok && v == m.Version {
		f.set(status{stage: ready, version: v, path: path, note: "Version " + v + " is the newest."})
		return
	}
	f.set(status{stage: downloading, version: m.Version, of: file.Size, note: "Getting version " + m.Version + "..."})
	path, err := f.store.Install(ctx, f.source, m, file, func(done, of int64) {
		f.set(status{stage: downloading, version: m.Version, done: done, of: of, note: "Getting version " + m.Version + "..."})
	})
	switch {
	case errors.Is(err, update.ErrOlder):
		f.fallBack("The release on offer is older than the game that is installed. It was not installed.")
	case errors.Is(err, update.ErrFile):
		f.fallBack("The download was not the file the release lists. It was not kept.")
	case err != nil:
		f.fallBack("The new version could not be downloaded.")
	default:
		f.set(status{stage: ready, version: m.Version, path: path, note: "Version " + m.Version + " is installed."})
	}
}
