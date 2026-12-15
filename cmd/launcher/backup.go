package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// A copy of the hosted world, made before a server of another version
// first opens it. A new version reads an old save; if it ever read one
// wrongly, the copy is the way back.
//
//	Emberkeep/
//	  world/.hosted              the version that last hosted this world
//	  backups/world-20261215-173000-before-0.2.0/   a copy, and what it was made before

const (
	hostedNote  = ".hosted"
	backupsKept = 5         // how many copies are kept; the oldest go
	backupMax   = 512 << 20 // a file larger than this is not a save, and is not copied
)

var backupForm = regexp.MustCompile(`^world-[0-9]{8}-[0-9]{6}-before-[0-9]+\.[0-9]+\.[0-9]+$`)

func backupsDir(dir string) string { return filepath.Join(dir, "backups") }

// saves lists the files of a world that a copy holds: the files at the
// top of the folder, but for logs and the launcher's own note.
func saves(world string) []string {
	entries, _ := os.ReadDir(world)
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".log") {
			continue
		}
		if info, err := e.Info(); err == nil && info.Size() <= backupMax {
			out = append(out, name)
		}
	}
	return out
}

// hostedBy gives the version that last hosted a world, and "" if that is
// not known.
func hostedBy(world string) string {
	data, _ := os.ReadFile(filepath.Join(world, hostedNote))
	return strings.TrimSpace(string(data))
}

// backups lists the copies there are, the newest first.
func backups(dir string) []string {
	entries, _ := os.ReadDir(backupsDir(dir))
	var out []string
	for _, e := range entries {
		if e.IsDir() && backupForm.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(out))) // the names begin with the date
	return out
}

// backupWorld copies the hosted world aside if a server of this version
// has not hosted it yet. It gives the name of the copy, or "" when none
// was needed: no world yet, or this version has hosted it before. An
// error means there is a world and it could not be copied.
func backupWorld(dir, version string, now time.Time) (string, error) {
	world := worldDir(dir)
	files := saves(world)
	if len(files) == 0 || hostedBy(world) == version {
		return "", nil
	}
	name := fmt.Sprintf("world-%s-before-%s", now.UTC().Format("20060102-150405"), version)
	if !backupForm.MatchString(name) {
		return "", fmt.Errorf("%q is not a version", version)
	}
	to := filepath.Join(backupsDir(dir), name)
	if err := os.MkdirAll(backupsDir(dir), 0o755); err != nil {
		return "", err
	}
	// The folder must be new: a copy is never written into, or cleared
	// away with, one that is there already.
	if err := os.Mkdir(to, 0o755); err != nil {
		return "", err
	}
	for _, f := range files {
		if err := copyAside(filepath.Join(world, f), filepath.Join(to, f)); err != nil {
			// Half a copy is no copy.
			for _, g := range files {
				os.Remove(filepath.Join(to, g))
			}
			os.Remove(to)
			return "", err
		}
	}
	// The oldest copies go. Only the files in a copy are removed, and a
	// copy's folder only when it is then empty.
	kept := 0
	for _, old := range backups(dir) {
		if kept++; kept <= backupsKept || old == name {
			continue // the copy just made stays, whatever the clock says
		}
		gone := filepath.Join(backupsDir(dir), old)
		entries, _ := os.ReadDir(gone)
		for _, e := range entries {
			if e.Type().IsRegular() {
				os.Remove(filepath.Join(gone, e.Name()))
			}
		}
		os.Remove(gone)
	}
	return name, nil
}

// hosted notes that a server of a version has opened the world.
func hosted(dir, version string) error {
	if err := os.MkdirAll(worldDir(dir), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(worldDir(dir), hostedNote), []byte(version+"\n"), 0o644)
}

// copyAside copies one file, whole or not at all.
func copyAside(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if serr := out.Sync(); err == nil {
		err = serr
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(to)
	}
	return err
}
