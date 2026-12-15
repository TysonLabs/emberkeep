package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// swappedEnv is set for a launcher that was started by an older one that
// had just put it in its own place. Such a launcher does not swap again:
// if something is wrong, the two do not start each other for ever.
const swappedEnv = "EMBERKEEP_LAUNCHER_SWAPPED"

// oldName is the name a launcher is given while a newer one takes its
// place. A running program can be given a new name on every system, but
// not always be deleted.
func oldName(exe string) string { return exe + ".old" }

// replaceWith puts a newer launcher where this one is. The one that was
// there is kept under another name until the next start. If the newer one
// cannot be put there, the old one is put back.
func replaceWith(exe, newer string) error {
	in, err := os.Open(newer)
	if err != nil {
		return err
	}
	defer in.Close()
	// The newer launcher is written beside the old one first, whole.
	tmp, err := os.CreateTemp(filepath.Dir(exe), ".launcher-new-*")
	if err != nil {
		return err
	}
	_, werr := io.Copy(tmp, in)
	if werr == nil {
		werr = tmp.Chmod(0o755)
	}
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(tmp.Name())
		return werr
	}
	old := oldName(exe)
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), exe); err != nil {
		os.Rename(old, exe)
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// self gives where this launcher's own file is.
func self() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// startAgain runs the launcher that is now in this one's place, with the
// same arguments.
func startAgain(exe string) error {
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = append(os.Environ(), swappedEnv+"=1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Start()
}
