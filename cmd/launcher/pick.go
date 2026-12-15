package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Choosing a folder in the system's own window for it: the one every
// other program on the computer shows. The launcher asks a program that
// comes with the system to show it, and reads the folder it prints.
//
// Nothing the player types goes into these commands: every word of them
// is fixed.

// pickPrompt is what the window says.
const pickPrompt = "Choose where to keep Emberkeep"

// errNoPicker is the error of a computer with no program to show the
// window with.
var errNoPicker = errors.New("this computer has no window for choosing a folder")

// windowsPick is the script Windows PowerShell runs. The window is put on
// top, and the folder is printed in UTF-8.
const windowsPick = `Add-Type -AssemblyName System.Windows.Forms
$d = New-Object System.Windows.Forms.FolderBrowserDialog
$d.Description = '` + pickPrompt + `'
$d.ShowNewFolderButton = $true
$top = New-Object System.Windows.Forms.Form
$top.TopMost = $true
if ($d.ShowDialog($top) -eq [System.Windows.Forms.DialogResult]::OK) {
  [Console]::OutputEncoding = [System.Text.Encoding]::UTF8
  [Console]::Out.Write($d.SelectedPath)
}`

// pickCommand gives the program that shows the window on a kind of
// computer, and what it is started with. find says where a program is, as
// exec.LookPath does.
func pickCommand(goos, systemRoot string, find func(string) (string, error)) (string, []string, error) {
	switch goos {
	case "darwin":
		return "/usr/bin/osascript", []string{"-e", `POSIX path of (choose folder with prompt "` + pickPrompt + `")`}, nil
	case "windows":
		if systemRoot == "" {
			systemRoot = `C:\Windows`
		}
		return filepath.Join(systemRoot, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
			[]string{"-NoProfile", "-NonInteractive", "-STA", "-Command", windowsPick}, nil
	}
	if path, err := find("zenity"); err == nil {
		return path, []string{"--file-selection", "--directory", "--title=" + pickPrompt}, nil
	}
	if path, err := find("kdialog"); err == nil {
		return path, []string{"--title", pickPrompt, "--getexistingdirectory"}, nil
	}
	return "", nil, errNoPicker
}

// picked reads the folder a window printed. A window that was closed
// without a choice prints nothing: that gives "".
func picked(out []byte) string {
	text := strings.TrimSpace(strings.TrimPrefix(string(out), "\ufeff"))
	if i := strings.IndexAny(text, "\r\n"); i >= 0 {
		text = text[:i]
	}
	if !filepath.IsAbs(text) || len(text) > 4*pathMax {
		return ""
	}
	return filepath.Clean(text)
}

// choice of a folder, when the window has closed.
type pick struct {
	dir string // "" if none was chosen
	err error  // the window could not be shown
}

// picker is a window that is open.
type picker struct {
	cmd  *exec.Cmd
	done chan pick
}

// openPicker shows the window. The answer comes on done.
func openPicker() (*picker, error) {
	name, args, err := pickCommand(runtime.GOOS, os.Getenv("SystemRoot"), exec.LookPath)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(name, args...)
	quiet(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &picker{cmd: cmd, done: make(chan pick, 1)}
	go func() {
		// A window that was closed without a choice ends with an error on
		// some systems: what counts is whether a folder was printed.
		cmd.Wait()
		p.done <- pick{dir: picked(out.Bytes())}
	}()
	return p, nil
}

// close takes the window away, when the launcher is closed first.
func (p *picker) close() {
	if p != nil && p.cmd.Process != nil {
		p.cmd.Process.Kill()
	}
}

// choose opens the window for the folder to move the game to.
func (u *ui) choose() {
	if u.picker != nil {
		return
	}
	p, err := openPicker()
	if err != nil {
		llog.Printf("the window for choosing a folder could not be shown: %v", err)
		u.say("The window for choosing a folder could not be opened. Type or paste the folder's path instead.", true)
		return
	}
	u.picker = p
	u.say("Choose a folder in the window that opened.", false)
}

// chosen takes the answer of the window, if it has one.
func (u *ui) chosen() {
	if u.picker == nil {
		return
	}
	select {
	case got := <-u.picker.done:
		u.picker = nil
		u.took(got)
	default:
	}
}

// took puts a chosen folder in the field, and says what MOVE will do.
func (u *ui) took(got pick) {
	if got.dir == "" {
		u.say("", false)
		return
	}
	dir, err := place(got.dir)
	if err != nil {
		u.say(err.Error(), true)
		return
	}
	u.path.text = got.dir
	u.say("Press MOVE to keep the game in "+dir+".", false)
}
