package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Copies of the world. One is made before a server of another version
// first opens the world, one before a copy is put back, and one whenever
// the player asks. A new version reads an old save; if it ever read one
// wrongly, or a build went wrong, a copy is the way back.
//
//	Emberkeep/
//	  world/.hosted              the version that last opened this world
//	  backups/world-20261215-173000-before-0.2.0/   made before version 0.2.0 opened it
//	  backups/world-20261216-090000-by-hand/        made with BACK UP NOW
//	  backups/world-20261216-091500-before-restore/ the world as it was before a copy was put back

const (
	hostedNote  = ".hosted"
	backupsKept = 5         // how many copies of each kind are kept; the oldest go
	backupMax   = 512 << 20 // a file larger than this is not a save, and is not copied

	byHand        = "by-hand"
	beforeRestore = "before-restore"
	stamp         = "20060102-150405"
)

var backupForm = regexp.MustCompile(`^world-([0-9]{8}-[0-9]{6})-(before-[0-9]+\.[0-9]+\.[0-9]+|before-restore|by-hand)$`)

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

// hostedBy gives the version that last opened a world, and "" if that is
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

// byVersion says whether a copy was made before a version opened the
// world, and not for the player or before a restore.
func byVersion(name string) bool {
	m := backupForm.FindStringSubmatch(name)
	return m != nil && m[2] != byHand && m[2] != beforeRestore
}

// describe says, for the player, when a copy was made and why.
func describe(name string, in *time.Location) string {
	m := backupForm.FindStringSubmatch(name)
	if m == nil {
		return name
	}
	when := m[1]
	if at, err := time.ParseInLocation(stamp, m[1], time.UTC); err == nil {
		when = at.In(in).Format("Jan 2, 3:04 PM")
	}
	switch m[2] {
	case byHand:
		return when + "  -  you made it"
	case beforeRestore:
		return when + "  -  before a copy was put back"
	}
	return when + "  -  before version " + strings.TrimPrefix(m[2], "before-")
}

// backupWorld copies the world aside if a server of this version has not
// opened it yet. It gives the name of the copy, or "" when none was
// needed: no world yet, or this version has opened it before. An error
// means there is a world and it could not be copied.
func backupWorld(dir, version string, now time.Time) (string, error) {
	world := worldDir(dir)
	if len(saves(world)) == 0 || hostedBy(world) == version {
		return "", nil
	}
	return copyWorld(dir, "before-"+version, now)
}

// copyWorld copies the world aside. why is the end of the copy's name. It
// gives the name of the copy, and "" if there is no world to copy.
func copyWorld(dir, why string, now time.Time, keep ...string) (string, error) {
	world := worldDir(dir)
	files := saves(world)
	if len(files) == 0 {
		return "", nil
	}
	name := "world-" + now.UTC().Format(stamp) + "-" + why
	if !backupForm.MatchString(name) {
		return "", fmt.Errorf("%q cannot name a copy", why)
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
	// The oldest copies go: five are kept of those made before a version,
	// and five of the others, so that neither kind pushes the other out.
	// Only the files in a copy are removed, and a copy's folder only when
	// it is then empty.
	keptForNow := make(map[string]bool, len(keep))
	for _, old := range keep {
		keptForNow[old] = true
	}
	kept := map[bool]int{}
	for _, old := range backups(dir) {
		kind := byVersion(old)
		if kept[kind]++; kept[kind] <= backupsKept || old == name || keptForNow[old] {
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

// restoreWorld puts a copy back as the world. The world as it is now is
// copied aside first, so a restore can itself be undone; it gives the
// name of that copy. The copy that is put back stays where it is.
func restoreWorld(dir, name string, now time.Time) (string, error) {
	if !backupForm.MatchString(name) {
		return "", fmt.Errorf("%q is not a copy of the world", name)
	}
	from := filepath.Join(backupsDir(dir), name)
	files := saves(from)
	if len(files) == 0 {
		return "", errors.New("that copy holds no world")
	}
	// The safety copy participates in retention, but the selected copy
	// must remain until it has been read (and remains afterwards too).
	undo, err := copyWorld(dir, beforeRestore, now, name)
	if err != nil {
		return "", fmt.Errorf("the world as it is now could not be copied first: %w", err)
	}
	world := worldDir(dir)
	if err := os.MkdirAll(world, 0o755); err != nil {
		return undo, err
	}
	// Each file is written under another name and put in place in one
	// step, so a restore that stops never leaves half a file.
	for _, f := range files {
		tmp := filepath.Join(world, ".restore-"+f)
		os.Remove(tmp) // of a restore that stopped
		if err := copyAside(filepath.Join(from, f), tmp); err != nil {
			return undo, err
		}
		if err := os.Rename(tmp, filepath.Join(world, f)); err != nil {
			os.Remove(tmp)
			return undo, err
		}
	}
	return undo, nil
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
