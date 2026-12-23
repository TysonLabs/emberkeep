// Command soundtool works on Emberkeep's sounds without the game and
// without a loudspeaker (docs/soundtool.md): it renders recipes to files,
// draws them, checks their numbers, compares them, and writes the page on
// which people listen to them and vote.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `usage: soundtool COMMAND [flags] [NAMES]

  render  -out DIR           write each sound as a .wav
  sheet   -out FILE.png      draw labelled spectrograms
  check   [-v]               find clipping, clicks, silence and the like; it fails on any
  compare [-against DATA]    put two sounds, or two data folders, side by side
  listen  -out FILE.html     write a page to listen on and vote keep or redo
  scene   -out DIR FILES     play scene files through the game's mixer, each to a .wav

NAMES are recipes (hits.stone), families (hits), patterns ('hits.s*'),
one variation (hits.stone@2), .wav files or scene files (.json); none is every recipe.
Every command takes -data DIR, to read another data folder than the
built-in one, and -variations N, for N of each and not as many as its
event plays. soundtool COMMAND -h lists the rest.`

// errFound is what check ends with when it has already said what is wrong.
var errFound = errors.New("")

func main() {
	err := run(os.Args[1:], os.Stdout)
	switch {
	case err == nil || errors.Is(err, flag.ErrHelp):
	case errors.Is(err, errFound):
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, "soundtool:", err)
		os.Exit(2)
	}
}

func run(args []string, w io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	fs := flag.NewFlagSet("soundtool "+args[0], flag.ContinueOnError)
	from := fs.String("data", "", "a data folder to read; the built-in one if not given")
	vars := fs.Int("variations", 0, "how many variations of each; 0 is as many as its event plays")
	var out, against, title *string
	var long *bool
	switch args[0] {
	case "render":
		out = fs.String("out", "", "the folder to write to")
	case "sheet":
		out = fs.String("out", "", "the picture to write; more than one page adds -2, -3 to its name")
	case "check":
		long = fs.Bool("v", false, "list the numbers of every sound too")
	case "compare":
		against = fs.String("against", "", "an older data folder: lists the sounds that differ from it")
		out = fs.String("out", "", "also draw them, to this .png")
	case "listen":
		out = fs.String("out", "", "the page to write")
		title = fs.String("title", "Emberkeep sounds", "the page's title; votes are kept by it")
	case "scene":
		out = fs.String("out", "", "the folder to write to")
	default:
		return fmt.Errorf("no command %q\n%s", args[0], usage)
	}
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if out != nil && *out == "" && args[0] != "compare" {
		return fmt.Errorf("%s needs -out", args[0])
	}
	b, err := open(*from)
	if err != nil {
		return err
	}
	if args[0] == "compare" {
		return compare(b, *against, fs.Args(), *vars, *out, w)
	}
	if args[0] == "scene" {
		return scenes(b, fs.Args(), *out, w)
	}
	items, err := b.pick(fs.Args(), *vars)
	if err != nil {
		return err
	}
	switch args[0] {
	case "render":
		return renderAll(items, *out, w)
	case "sheet":
		return sheet(items, *out, w)
	case "check":
		return check(items, *long, w)
	}
	return listen(items, *title, *out, w)
}
