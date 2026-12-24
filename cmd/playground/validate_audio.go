package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/audio"
)

// audio reads the folder's sound files (docs/audio.md). They name each
// other, so they are read as a whole, or skipped when there are none. The
// sounds that the folder's clips name are checked with them, or with the
// built-in ones.
func (v *validation) audio(read map[string]bool) {
	found := false
	for _, d := range audio.Dirs {
		names, _ := filepath.Glob(filepath.Join(v.path(audio.Dir), d, "*.json"))
		for _, n := range names {
			read[audio.Dir+"/"+d+"/"+filepath.Base(n)] = true
			found = true
		}
	}
	files := os.DirFS(v.dir)
	tables, errs := audio.Built(), []error(nil)
	if found {
		tables, errs = audio.Load(files)
	} else {
		v.skipped = append(v.skipped, audio.Dir+"/")
	}
	for _, err := range append(errs, tables.CheckClips(files)...) {
		// The reader names the file by its path in the folder, with "/".
		file, rest, _ := strings.Cut(err.Error(), ": ")
		v.problems = append(v.problems, v.path(file)+": "+rest)
	}
}
