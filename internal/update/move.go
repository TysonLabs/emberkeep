package update

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Moving the store to another folder: the folder the game's files are
// kept in is the player's to choose.
//
// Only the launcher's own files move: the release programs and the ".ran"
// mark in each version's folder, and the small files that say which
// version is in use. Anything else in either folder is left where it is.

// ErrPlace is the error of a folder the store cannot be moved to.
var ErrPlace = errors.New("update: the game cannot be kept in that folder")

// notes are the store's small files.
var notes = []string{"current", "previous", "rejected"}

// own lists the files of the store that are the launcher's, as paths
// under the store's folder, and their sizes together.
func (st Store) own() (files []string, size int64) {
	versions, _ := os.ReadDir(filepath.Join(st.Dir, "versions"))
	for _, v := range versions {
		if !v.IsDir() || !versionForm.MatchString(v.Name()) {
			continue
		}
		entries, _ := os.ReadDir(st.versionDir(v.Name()))
		for _, e := range entries {
			if !e.Type().IsRegular() || !(releaseForm.MatchString(e.Name()) || e.Name() == ranName) {
				continue
			}
			if info, err := e.Info(); err == nil {
				files = append(files, filepath.Join("versions", v.Name(), e.Name()))
				size += info.Size()
			}
		}
	}
	return files, size
}

// Size gives how many bytes the game's files take.
func (st Store) Size() int64 {
	_, size := st.own()
	return size
}

// within says whether a path is a folder or inside it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// inFolder says whether a path that exists is a folder or inside it, by
// what the folders are and not by how their names are written.
func inFolder(path, dir string) bool {
	want, err := os.Stat(dir)
	if err != nil {
		return false
	}
	for at := path; ; at = filepath.Dir(at) {
		if got, err := os.Stat(at); err == nil && os.SameFile(got, want) {
			return true
		}
		if filepath.Dir(at) == at {
			return false
		}
	}
}

// copyFile copies a file to a place, whole or not at all, and checks that
// what was written is what was read.
func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(to), ".download-*")
	if err != nil {
		return err
	}
	read, wrote := sha256.New(), sha256.New()
	_, err = io.Copy(io.MultiWriter(tmp, wrote), io.TeeReader(in, read))
	if err == nil {
		err = tmp.Chmod(info.Mode().Perm())
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		// Read it back: a disk that is failing is found out now.
		back, oerr := os.Open(tmp.Name())
		if oerr != nil {
			err = oerr
		} else {
			wrote.Reset()
			_, err = io.Copy(wrote, back)
			back.Close()
			if err == nil && string(wrote.Sum(nil)) != string(read.Sum(nil)) {
				err = fmt.Errorf("%w: %s was not copied rightly", ErrPlace, filepath.Base(from))
			}
		}
	}
	if err == nil {
		err = os.Rename(tmp.Name(), to)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// MoveTo copies the store to another folder and gives the store there.
// The store it is called on is not changed: when the new place is in use,
// call Leave on the old one. If the copy fails, what was copied is taken
// away again and the error says why.
//
// The folder must be given whole, from the root. It may not be the
// store's own folder, nor inside its versions. It is made if it is not
// there. Files already in it that are not the launcher's are not touched.
func (st Store) MoveTo(dir string) (Store, error) {
	if !filepath.IsAbs(dir) {
		return Store{}, fmt.Errorf("%w: give the whole path, from the root", ErrPlace)
	}
	dir = filepath.Clean(dir)
	old, err := filepath.Abs(st.Dir)
	if err != nil {
		return Store{}, err
	}
	if dir == old || within(dir, filepath.Join(old, "versions")) || within(dir, filepath.Join(old, "launcher")) {
		return Store{}, fmt.Errorf("%w: it is where the game is now", ErrPlace)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Store{}, fmt.Errorf("%w: %v", ErrPlace, err)
	}
	// The same folder under another name: other letter case on a disk
	// that does not tell cases apart, or a link. A copy onto itself would
	// end with the game removed.
	for _, own := range []string{old, filepath.Join(old, "versions"), filepath.Join(old, "launcher")} {
		if inFolder(dir, own) {
			return Store{}, fmt.Errorf("%w: it is where the game is now", ErrPlace)
		}
	}
	files, size := st.own()
	if room, err := free(dir); err == nil && room < uint64(size)+SpaceMargin {
		return Store{}, fmt.Errorf("%w: it needs %d MB and the disk has %d MB", ErrSpace, (size+SpaceMargin)>>20+1, room>>20)
	}
	to := Store{Dir: dir}
	undo := func() {
		for _, f := range files {
			os.Remove(filepath.Join(dir, f))
		}
		to.emptied()
	}
	for _, f := range files {
		if err := copyFile(filepath.Join(old, f), filepath.Join(dir, f)); err != nil {
			undo()
			return Store{}, err
		}
	}
	// The small files last: with "current" there, the new place is a
	// whole store.
	for _, n := range notes {
		os.Remove(filepath.Join(dir, n)) // a note from a store that was here before
		if v := st.note(n); v != "" {
			if err := to.write(n, v); err != nil {
				for _, n := range notes {
					os.Remove(filepath.Join(dir, n))
				}
				undo()
				return Store{}, err
			}
		}
	}
	return to, nil
}

// emptied removes the store's folders that have nothing in them.
func (st Store) emptied() {
	versions, _ := os.ReadDir(filepath.Join(st.Dir, "versions"))
	for _, v := range versions {
		if v.IsDir() && versionForm.MatchString(v.Name()) {
			os.Remove(st.versionDir(v.Name())) // only when it is empty
		}
	}
	os.Remove(filepath.Join(st.Dir, "versions"))
}

// Leave removes the launcher's own files from a store that is no longer
// in use, after a move. What is not the launcher's stays, and so does the
// folder itself. It gives how many files it removed.
func (st Store) Leave() int {
	files, _ := st.own()
	n := 0
	for _, f := range files {
		if os.Remove(filepath.Join(st.Dir, f)) == nil {
			n++
		}
	}
	for _, name := range notes {
		if os.Remove(filepath.Join(st.Dir, name)) == nil {
			n++
		}
	}
	st.emptied()
	// A newer launcher that was downloaded here has been started, or will
	// be downloaded again at the new place.
	fetched := filepath.Join(st.Dir, "launcher")
	versions, _ := os.ReadDir(fetched)
	for _, v := range versions {
		if !v.IsDir() || !versionForm.MatchString(v.Name()) {
			continue
		}
		entries, _ := os.ReadDir(filepath.Join(fetched, v.Name()))
		for _, e := range entries {
			if e.Type().IsRegular() && releaseForm.MatchString(e.Name()) && os.Remove(filepath.Join(fetched, v.Name(), e.Name())) == nil {
				n++
			}
		}
		os.Remove(filepath.Join(fetched, v.Name())) // only when it is empty
	}
	os.Remove(fetched)
	return n
}
