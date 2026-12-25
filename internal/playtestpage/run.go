// Package playtestpage makes one page of a playtest: it reads the journals of
// worlds and the marks of players, and writes an HTML file that stands alone
// (#622, docs/playtest-journal.md). It is the word "page" of cmd/playtest:
//
//	go run ./cmd/playtest page                    # what this computer kept, to playtest.html
//	go run ./cmd/playtest page -o out.html DIR... # what these folders keep
//	go run ./cmd/playtest page -delete            # delete it, after a list and a question
package playtestpage

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/journal"
)

// Home gives the Emberkeep folder of this computer's player, or "".
func Home() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "Emberkeep")
}

// Run does what the words after "page" ask for. With no folder in them it
// reads those under home.
func Run(args []string, home string, now time.Time, in io.Reader, say io.Writer) error {
	flags := flag.NewFlagSet("playtest page", flag.ContinueOnError)
	flags.SetOutput(say)
	to := flags.String("o", "playtest.html", "the page to write")
	days := flags.Int("days", 7, "how many days back the page goes; 0 for all that is kept")
	remove := flags.Bool("delete", false, "delete what is kept, after a list and a question, and write no page")
	flags.Usage = func() {
		fmt.Fprintln(say, "playtest page [-o page.html] [-days 7] [-delete] [folder ...]\n\nA folder is a world's folder, or a player's playtest folder. With none, those of this computer are read.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	asked := flags.Args()
	if len(asked) == 0 {
		asked = ownFolders(home)
	}
	var folders []string
	for _, dir := range asked {
		if at, ok := playtestFolder(dir); ok {
			folders = append(folders, at)
		} else if flags.NArg() > 0 {
			return fmt.Errorf("there is no playtest journal and no mark in %s", dir)
		}
	}
	if len(folders) == 0 {
		return fmt.Errorf("nothing is kept yet. Turn on Playtest marks in the game: Esc, Settings, Playtest")
	}
	if *remove {
		return deleteAll(folders, in, say)
	}
	var since time.Time
	if *days > 0 {
		since = now.AddDate(0, 0, -*days)
	}
	kept, err := readFolders(folders)
	if err != nil {
		return err
	}
	p := makePage(kept, since, now)
	f, err := os.Create(*to)
	if err != nil {
		return err
	}
	if err := pageHTML.Execute(f, p); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Fprintf(say, "%s and %s are in %s\n", plural(len(p.Sessions), "session"), plural(p.Marks, "mark"), *to)
	return nil
}

// ownFolders gives where this computer may keep something: the player's own,
// and each world of the launcher.
func ownFolders(home string) []string {
	if home == "" {
		return nil
	}
	out := []string{home, filepath.Join(home, "world")}
	worlds := filepath.Join(home, "worlds")
	entries, _ := os.ReadDir(worlds)
	for _, entry := range entries {
		if entry.IsDir() {
			path := filepath.Join(worlds, entry.Name(), "world")
			if info, err := os.Lstat(path); err == nil && info.IsDir() {
				out = append(out, path)
			}
		}
	}
	return out
}

// files are the names a playtest folder has, besides the pictures.
func files() []string {
	var out []string
	for _, name := range []string{journal.WorldFile, journal.MarksFile, journal.MomentsFile} {
		out = append(out, journal.Older(name), name)
	}
	return out
}

// playtestFolder gives the folder with the files, which is dir or the one
// named playtest in it.
func playtestFolder(dir string) (string, bool) {
	for _, at := range []string{filepath.Join(dir, journal.Folder), dir} {
		if info, err := os.Lstat(at); err != nil || !info.IsDir() {
			continue
		}
		for _, name := range files() {
			if info, err := os.Lstat(filepath.Join(at, name)); err == nil && info.Mode().IsRegular() {
				return at, true
			}
		}
	}
	return "", false
}

// deleteAll deletes the files of the journal in the folders, and nothing else
// that is there, when the answer is yes.
func deleteAll(folders []string, in io.Reader, say io.Writer) error {
	gone := map[string]os.FileInfo{}
	for _, dir := range folders {
		pictures, err := journal.Pictures(dir)
		if err != nil {
			return err
		}
		paths := pictures
		for _, name := range files() {
			paths = append(paths, filepath.Join(dir, name))
		}
		for _, path := range paths {
			if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
				gone[path] = info
			}
		}
		fmt.Fprintf(say, "%s, with %d pictures\n", dir, len(pictures))
	}
	fmt.Fprintf(say, "Delete these %d files? Stop the game and the server first. Type yes: ", len(gone))
	answer, _ := bufio.NewReader(in).ReadString('\n')
	if strings.TrimSpace(answer) != "yes" {
		fmt.Fprintln(say, "Nothing is deleted.")
		return nil
	}
	for path, before := range gone {
		current, err := os.Lstat(path)
		if err != nil || !os.SameFile(before, current) || current.Size() != before.Size() || !current.ModTime().Equal(before.ModTime()) {
			return fmt.Errorf("%s changed during confirmation", path)
		}
	}
	for path := range gone {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	for _, dir := range folders {
		if filepath.Base(dir) == journal.Folder {
			os.Remove(dir)
		} // only if it is empty
	}
	fmt.Fprintln(say, "Deleted.")
	return nil
}
