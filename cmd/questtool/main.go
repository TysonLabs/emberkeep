// Command questtool is for those who write quests (docs/quests.md). It
// draws nothing on the screen and needs no graphics library.
//
//	questtool check [-data DIR] [-quick]
//
// checks every quest of a data folder: the form of each file, that each
// quest can be taken and finished, that every place, creature and reward is
// in the game, that a keeper can walk to each place, and the text. A
// "problem" is a broken quest, and the exit code is 1. "look at" is advice.
// -quick leaves out the walk, which takes a few seconds.
//
//	questtool map [-data DIR] -out quests.svg
//
// draws every quest and what it opens.
//
// With no -data it looks at the source's own data folder, or at the quests
// built into the tool when it is not run in the source.
package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questcheck"
	"github.com/TysonLabs/emberkeep/internal/questcheck/ground"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

const usage = `usage:
  questtool check [-data DIR] [-quick]
  questtool map [-data DIR] -out quests.svg`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run runs the command and gives its exit code: 0 for good, 1 for a problem
// in the quests, 2 when it is used wrong.
func run(args []string, out, errs io.Writer) int {
	wrong := func() int { fmt.Fprintln(errs, usage); return 2 }
	if len(args) == 0 {
		return wrong()
	}
	set := flag.NewFlagSet(args[0], flag.ContinueOnError)
	set.SetOutput(errs)
	dir := set.String("data", "", "the data folder, with quests/ in it")
	quick := false
	file := ""
	switch args[0] {
	case "check":
		set.BoolVar(&quick, "quick", false, "leave out the walk to every place")
	case "map":
		set.StringVar(&file, "out", "", "the picture to write, an .svg")
	default:
		return wrong()
	}
	if set.Parse(args[1:]) != nil || set.NArg() > 0 || args[0] == "map" && file == "" {
		return wrong()
	}
	files, where := source(*dir)
	book, faults := quest.Load(files, quest.Dir)
	if len(faults) > 0 {
		for _, err := range faults {
			for _, l := range strictjson.Lines(err) {
				fmt.Fprintln(out, "problem:", l)
			}
		}
		fmt.Fprintf(out, "FAIL: %s: the quests do not read\n", where)
		return 1
	}
	if args[0] == "map" {
		if err := os.WriteFile(file, questcheck.Map(book), 0o644); err != nil {
			fmt.Fprintln(errs, "questtool:", err)
			return 1
		}
		fmt.Fprintf(out, "wrote %s: %d quests\n", file, len(book.Quests))
		return 0
	}
	known, err := questcheck.Game()
	if err == nil && !quick {
		known.Ground, err = ground.New()
	}
	if err != nil {
		fmt.Fprintln(errs, "questtool:", err)
		return 1
	}
	found := questcheck.Check(book, known)
	bad := len(questcheck.Faults(found))
	for _, err := range book.CheckStages(quest.Dir) { // the set pieces (#462)
		fmt.Fprintln(out, "problem:", err)
		bad++
	}
	for _, f := range found {
		word := "problem:"
		if f.Advice {
			word = "look at:"
		}
		fmt.Fprintln(out, word, f)
	}
	for _, l := range known.Unchecked() {
		fmt.Fprintf(out, "not checked: %s: the game has no list of them yet\n", l)
	}
	if bad > 0 {
		fmt.Fprintf(out, "FAIL: %s: %d problems in %d quests\n", where, bad, len(book.Quests))
		return 1
	}
	fmt.Fprintf(out, "OK: %s: %d quests, %d things to look at\n", where, len(book.Quests), len(found))
	return 0
}

// source gives the files of a data folder: dir, or the source's.
func source(dir string) (fs.FS, string) {
	if dir == "" {
		if m, _ := filepath.Glob(filepath.Join("data", quest.Dir, quest.CastFile)); len(m) == 0 {
			return data.Quests, "the built-in quests"
		}
		dir = "data"
	}
	return os.DirFS(dir), dir
}
