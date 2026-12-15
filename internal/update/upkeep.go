package update

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Keeping the store in order: which version was in use before, which
// version did not start, the versions that are no longer wanted, and the
// files a stopped launcher left behind.
//
// Beside "current" the store keeps two more small files:
//
//	previous   the version that was in use before the one that is now
//	rejected   a version that did not start on this computer
//
// and in a version's folder a file ".ran" once a game of that version has
// run.

// Errors of the upkeep.
var (
	ErrRejected   = errors.New("update: this version did not start on this computer")
	ErrNoPrevious = errors.New("update: there is no version before this one to go back to")
	ErrRan        = errors.New("update: this version has run on this computer")
)

// PartAge is how long the part of a download that stopped is kept to be
// gone on with.
const PartAge = 7 * 24 * time.Hour

// StrayAge is how old a half-made file must be before it is cleared away.
// A file younger than this may be another launcher's, at work now.
const StrayAge = time.Hour

const ranName = ".ran"

// note reads one of the store's small files that hold a version.
func (st Store) note(name string) string {
	data, err := os.ReadFile(filepath.Join(st.Dir, name))
	v := strings.TrimSpace(string(data))
	if err != nil || !versionForm.MatchString(v) {
		return ""
	}
	return v
}

// write puts a version in one of the store's small files, in one step.
func (st Store) write(name, version string) error {
	tmp, err := os.CreateTemp(st.Dir, ".note-*")
	if err != nil {
		return err
	}
	_, werr := tmp.WriteString(version + "\n")
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		os.Remove(tmp.Name())
		return errors.Join(werr, cerr)
	}
	if err := os.Rename(tmp.Name(), filepath.Join(st.Dir, name)); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// has says whether a version's folder holds at least one of its files.
func (st Store) has(version string) bool {
	entries, _ := os.ReadDir(st.versionDir(version))
	for _, e := range entries {
		if e.Type().IsRegular() && nameForm.MatchString(e.Name()) {
			return true
		}
	}
	return false
}

// Previous gives the version that was in use before the one that is now,
// if it is still on disk, and "" if not.
func (st Store) Previous() string {
	v := st.note("previous")
	if v == "" || v == st.Current() || !st.has(v) {
		return ""
	}
	return v
}

// Rejected gives the version that did not start on this computer, and ""
// when there is none.
func (st Store) Rejected() string { return st.note("rejected") }

// Reject marks the version in use as one that does not start on this
// computer, if it has never run, and makes the version before it the one
// in use. It gives that version. Install refuses the rejected version
// until Forgive.
func (st Store) Reject(version string) (string, error) {
	prev := st.Previous()
	if version == "" || version != st.Current() || prev == "" {
		return "", ErrNoPrevious
	}
	if st.Ran(version) {
		return "", ErrRan
	}
	if err := st.write("rejected", version); err != nil {
		return "", err
	}
	if err := st.write("current", prev); err != nil {
		os.Remove(filepath.Join(st.Dir, "rejected"))
		return "", err
	}
	os.Remove(filepath.Join(st.Dir, "previous"))
	return prev, nil
}

// Forgive forgets that a version did not start, so that it is tried again.
func (st Store) Forgive() error {
	err := os.Remove(filepath.Join(st.Dir, "rejected"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// MarkRan notes that a game of a version has run on this computer.
func (st Store) MarkRan(version string) error {
	if !versionForm.MatchString(version) || !st.has(version) {
		return ErrManifest
	}
	return os.WriteFile(filepath.Join(st.versionDir(version), ranName), nil, 0o644)
}

// Ran says whether a game of a version has run on this computer.
func (st Store) Ran(version string) bool {
	if !versionForm.MatchString(version) {
		return false
	}
	_, err := os.Stat(filepath.Join(st.versionDir(version), ranName))
	return err == nil
}

// Prune removes the versions that are older than the one in use, but for
// the one before it, which is kept to go back to. It gives the versions it
// removed, oldest first.
//
// Only the files in a version's folder are removed, never a folder inside
// it, and a folder with a name that is not a version is left alone. A file
// that cannot be removed, as a program that is running on Windows cannot,
// is left with its folder, and is tried again the next time.
func (st Store) Prune() []string {
	cur := st.Current()
	if cur == "" {
		return nil
	}
	keep := st.Previous()
	entries, _ := os.ReadDir(filepath.Join(st.Dir, "versions"))
	var removed []string
	for _, e := range entries {
		v := e.Name()
		if !e.IsDir() || !versionForm.MatchString(v) || v == keep {
			continue
		}
		if c, err := Compare(v, cur); err != nil || c >= 0 {
			continue // the one in use, or a newer one that is being put in
		}
		dir := st.versionDir(v)
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			// Release programs and the marker the launcher made are its own.
			// A player's file, and another launcher's partial download, stay.
			if !f.IsDir() && (releaseForm.MatchString(f.Name()) || f.Name() == ranName) {
				os.Remove(filepath.Join(dir, f.Name()))
			}
		}
		if os.Remove(dir) == nil {
			removed = append(removed, v)
		}
	}
	sort.Slice(removed, func(i, j int) bool { c, _ := Compare(removed[i], removed[j]); return c < 0 })
	return removed
}

// Tidy clears away what a launcher that was stopped half way left behind:
// downloads that never ended, small files that were never put in place,
// and the folder a newer launcher was fetched to. Only things at least
// StrayAge old are removed. It gives how many it removed.
func (st Store) Tidy(now time.Time) int {
	old := func(info os.FileInfo, err error) bool {
		return err == nil && now.Sub(info.ModTime()) >= StrayAge
	}
	n := 0
	stray := func(dir string, prefixes ...string) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.Type().IsRegular() {
				continue
			}
			for _, p := range prefixes {
				if strings.HasPrefix(e.Name(), p) && old(e.Info()) && os.Remove(filepath.Join(dir, e.Name())) == nil {
					n++
				}
			}
			// The part of a download is kept longer: it is there to be
			// gone on with.
			if info, err := e.Info(); strings.HasPrefix(e.Name(), ".part-") && err == nil && now.Sub(info.ModTime()) >= PartAge &&
				os.Remove(filepath.Join(dir, e.Name())) == nil {
				n++
			}
		}
	}
	stray(st.Dir, ".current-", ".note-")
	versions, _ := os.ReadDir(filepath.Join(st.Dir, "versions"))
	for _, v := range versions {
		if v.IsDir() && versionForm.MatchString(v.Name()) {
			stray(st.versionDir(v.Name()), ".download-")
		}
	}
	// A newer launcher is copied to its place before it is started, so its
	// old files are not needed again. Remove each owned file separately:
	// RemoveAll after a walk could erase a second launcher's fresh download
	// that began between the walk and the removal.
	fetched := filepath.Join(st.Dir, "launcher")
	versions, _ = os.ReadDir(fetched)
	for _, v := range versions {
		if !v.IsDir() || !versionForm.MatchString(v.Name()) {
			continue
		}
		dir := filepath.Join(fetched, v.Name())
		stray(dir, ".download-")
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			if f.Type().IsRegular() && releaseForm.MatchString(f.Name()) && old(f.Info()) && os.Remove(filepath.Join(dir, f.Name())) == nil {
				n++
			}
		}
		os.Remove(dir) // only when it is empty
	}
	os.Remove(fetched) // only when it is empty
	return n
}
