package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// The window reads the models folder again when a file in it changes, so
// that a character shows as soon as a voxel editor saves it.

// maxWatched is the most files looked at; a folder with more is not a
// models folder.
const maxWatched = 2048

// stamp sums up the files of a models folder: the name, size and time of
// each file in each folder inside it. Two stamps differ when a file was
// added, taken away or written. A folder that is not there has the stamp "".
func stamp(dir string) string {
	folders, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var lines []string
	add := func(path string, e os.DirEntry) bool {
		info, err := e.Info() // does not follow a link
		if err != nil {
			return true
		}
		lines = append(lines, fmt.Sprintf("%s\x00%d\x00%d", path, info.Size(), info.ModTime().UnixNano()))
		return len(lines) < maxWatched
	}
scan:
	for _, f := range folders {
		if !f.IsDir() {
			continue
		}
		// A folder is in the stamp by its name alone. Its own time is left
		// out: Windows changes it a moment after a file in it is written,
		// which would look like a second change. The files show every change.
		lines = append(lines, f.Name()+"\x00folder")
		if len(lines) >= maxWatched {
			break
		}
		files, err := os.ReadDir(filepath.Join(dir, f.Name()))
		if err != nil {
			continue
		}
		for _, e := range files {
			if e.IsDir() {
				continue
			}
			if !add(f.Name()+"/"+e.Name(), e) {
				break scan
			}
		}
	}
	sort.Strings(lines)
	h := sha256.New()
	for _, l := range lines {
		h.Write([]byte(l))
		h.Write([]byte{'\n'})
	}
	return fmt.Sprintf("%d:%x", len(lines), h.Sum(nil))
}

// watcher decides when to read the folder again. An editor writes a file
// a piece at a time, so the folder is read only when it has changed and
// then stayed the same from one look to the next.
type watcher struct {
	loaded string // the stamp of what is loaded
	last   string // the stamp at the last look
}

// settled takes the folder's stamp now, and says whether to read it again.
func (w *watcher) settled(now string) bool {
	still := now == w.last
	w.last = now
	if still && now != w.loaded {
		w.loaded = now
		return true
	}
	return false
}

// keep finds a character again after the folder was read again: by its
// name, or failing that the one in the same place, or the last.
func keep(name string, names []string, was int) int {
	// The same place first, when it still has the name: two characters may
	// share a name, and the first of them is not always the one chosen.
	if was >= 0 && was < len(names) && names[was] == name {
		return was
	}
	for i, n := range names {
		if n == name {
			return i
		}
	}
	return max(0, min(was, len(names)-1))
}
