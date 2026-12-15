package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// The folder the game's files are kept in is the player's to choose. The
// launcher's own folder still holds the settings, the logs, the hosted
// world and its copies: only the versions of the game move.

const pathMax = 240 // the letters a folder's path can have

// errBusy is the error of a move asked for while the launcher looks for
// or downloads a version.
var errBusy = errors.New("the launcher is looking for the newest version: try again when it has ended")

// place gives the folder the game is moved to for what the player typed.
// A path that begins with "~" is in the player's own folder. The game
// goes in a folder named Emberkeep: if the folder typed is not named so,
// one is made inside it, so the game's files never lie loose among the
// player's own.
func place(typed string) (string, error) {
	typed = strings.TrimSpace(typed)
	if typed == "~" || strings.HasPrefix(typed, "~/") || strings.HasPrefix(typed, `~\`) {
		own, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		typed = filepath.Join(own, typed[1:])
	}
	if !filepath.IsAbs(typed) {
		return "", errors.New("type the whole path of a folder, such as " + example())
	}
	dir := filepath.Clean(typed)
	if !strings.EqualFold(filepath.Base(dir), "Emberkeep") {
		dir = filepath.Join(dir, "Emberkeep")
	}
	return dir, nil
}

func example() string {
	if filepath.Separator == '\\' {
		return `D:\Games`
	}
	return "/Volumes/Games"
}

// samePlace says whether two names identify the same existing folder. It
// also works for symlinks and differently-cased names on filesystems where
// names are case-insensitive.
func samePlace(a, b string) bool {
	aInfo, aErr := os.Stat(a)
	bInfo, bErr := os.Stat(b)
	return aErr == nil && bErr == nil && os.SameFile(aInfo, bInfo)
}

// filesDir gives the folder the game's files are kept in: the one in the
// settings if it can be used, and the launcher's own folder if not.
func filesDir(dir string, set settings) string {
	if set.Files == "" {
		return dir
	}
	if err := os.MkdirAll(set.Files, 0o755); err != nil {
		llog.Printf("the folder for the game, %s, cannot be used (%v): the game is kept in %s this time", set.Files, err, dir)
		return dir
	}
	return set.Files
}

// move takes the game's files to another folder. keep is called when the
// files are there, to note the new folder for the next start; only when
// it ends well is the new folder used and the old one cleared. A move is
// not made during a check.
func (f *flow) move(dir string, keep func(dir string) error) error {
	f.mu.Lock()
	if f.running {
		f.mu.Unlock()
		return errBusy
	}
	f.running = true // no check begins while the files move
	from := f.store
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.running = false
		rerun, next := f.rerun, f.ctx
		f.rerun = false
		f.mu.Unlock()
		if rerun && next != nil {
			go f.run(next)
		}
	}()
	to, err := from.MoveTo(dir)
	if err != nil {
		return err
	}
	if err := keep(to.Dir); err != nil {
		to.Leave()
		return err
	}
	f.mu.Lock()
	f.store = to
	f.mu.Unlock()
	n := from.Leave()
	llog.Printf("the game was moved from %s to %s; %d files were removed from the old folder", from.Dir, to.Dir, n)
	s := f.status()
	if v, path, ok := f.installed(); ok {
		s.version, s.path, s.server = v, path, f.serverPath()
	}
	f.set(s)
	return nil
}

// moveTo moves the game to the folder typed on the files screen.
func (u *ui) moveTo() {
	if u.game != nil || u.srv != nil {
		u.say("Close the game and stop the server before the game is moved.", true)
		return
	}
	dir, err := place(u.path.text)
	if err != nil {
		u.say(err.Error(), true)
		return
	}
	was := u.files
	keep := func(to string) error {
		u.files = to
		if samePlace(to, u.dir) {
			u.files = "" // the launcher's own folder is where the game is kept unless another is noted
		}
		if err := u.save(); err != nil {
			u.files = was
			return err
		}
		return nil
	}
	if samePlace(dir, u.f.store.Dir) {
		// This happens when an unavailable configured disk made this start
		// fall back to the launcher's folder. There is nothing to copy, but
		// the player must still be able to make that choice permanent.
		err = keep(dir)
	} else {
		err = u.f.move(dir, keep)
	}
	switch {
	case errors.Is(err, update.ErrSpace):
		u.say("There is not enough room on that disk for the game.", true)
	case errors.Is(err, errBusy):
		u.say(strings.ToUpper(err.Error()[:1])+err.Error()[1:]+".", true)
	case err != nil:
		llog.Printf("the game could not be moved to %s: %v", dir, err)
		u.say("The game could not be moved there: "+err.Error(), true)
	default:
		u.path.text = ""
		u.say("The game is now kept in "+dir+".", false)
	}
}

// about says, for the files screen, what is kept and how much room there is.
func (u *ui) about(now time.Time) string {
	// Counting the files each frame would be wasteful: once a second.
	if now.Sub(u.aboutAt) < time.Second && u.aboutOf == u.f.store.Dir {
		return u.aboutText
	}
	st := u.f.store
	text := "No version is installed yet."
	if v := st.Current(); v != "" {
		text = fmt.Sprintf("Version %s. The game's files take %.0f MB.", v, float64(st.Size())/(1<<20))
	}
	if room, err := update.Free(st.Dir); err == nil {
		text += fmt.Sprintf(" This disk has %.1f GB of room.", float64(room)/(1<<30))
	}
	u.aboutAt, u.aboutOf, u.aboutText = now, st.Dir, text
	return text
}
