// Command playtest starts the game in a playtest scene (#624), by a few words:
//
//	go run ./cmd/playtest troll level=4 weapon=bow gear=best
//	go run ./cmd/playtest list bog
//	go run ./cmd/playtest page
//
// The last makes a page of what the playtests on this computer kept (#622,
// docs/playtest-journal.md).
//
// With -print it only writes the scene, as a file for data/playtest. What
// follows "--" goes to the game, for example -- -hour 12. See docs/playtesting.md.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/playtest/catalogue"
	"github.com/TysonLabs/emberkeep/internal/playtestpage"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "playtest:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) > 0 && args[0] == "page" {
		return playtestpage.Run(args[1:], playtestpage.Home(), time.Now(), os.Stdin, out)
	}
	var game []string
	if i := slices.Index(args, "--"); i >= 0 {
		args, game = args[:i], args[i+1:]
	}
	fs := flag.NewFlagSet("playtest", flag.ContinueOnError)
	print := fs.Bool("print", false, "write the scene, and do not start the game")
	if err := fs.Parse(args); err != nil {
		return err
	}
	words := strings.Fields(strings.Join(fs.Args(), " "))
	if len(words) == 0 || words[0] == "list" {
		return list(out, strings.Join(words[min(1, len(words)):], " "))
	}
	s, err := catalogue.Parse(strings.Join(words, " "))
	if err != nil {
		return err
	}
	b, err := s.JSON()
	if err != nil {
		return err
	}
	if *print {
		_, err = out.Write(b)
		return err
	}
	dir, err := os.MkdirTemp("", "emberkeep-playtest-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, s.ID+".json")
	if err := os.WriteFile(file, b, 0o600); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s\n  %s\n", s.Name, s.Do)
	for _, q := range s.Ask {
		fmt.Fprintf(out, "  ? %s\n", q)
	}
	c := exec.Command("go", append([]string{"run", "./cmd/emberkeep", "-scene", file}, game...)...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

func list(out io.Writer, words string) error {
	found, err := catalogue.Search(words)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		_, err := catalogue.Find(words) // which says the nearest names
		return err
	}
	group := ""
	for _, e := range found {
		if e.Group != group {
			group = e.Group
			fmt.Fprintf(out, "\n%s\n", group)
		}
		name := e.Scene.ID
		if e.Short != "" && e.Short != name {
			name += " (" + e.Short + ")"
		}
		fmt.Fprintf(out, "  %-44s level %-2d  %s\n", name, e.Scene.Level, e.Scene.Name)
	}
	fmt.Fprintf(out, "\n%d scenes. Changes to put behind one:\n\n%s\n", len(found), catalogue.Changes)
	return nil
}
