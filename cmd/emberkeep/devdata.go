package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
)

// The -data flag is for design: the game plays the clip files and effect
// settings in a folder on disk, and plays them again as soon as they are
// saved. It is left out of the flags the game lists, and the launcher
// never passes it, so players do not see it. See "Trying changes in the
// game" in docs/animation.md.

// devFlag is the flag's name.
const devFlag = "data"

var (
	devData    *datadir.Dir
	devTrouble string  // the mistake found in the last read, until it is mended
	devNote    string  // what the last good read did
	devNoteFor float64 // seconds the note still shows
)

// devNoteTime is how long the note of a good read shows.
const devNoteTime = 3.0

// hideDevFlag lists the game's flags without -data.
func hideDevFlag() {
	flag.Usage = func() {
		out := flag.CommandLine.Output()
		fmt.Fprintf(out, "Usage of %s:\n", os.Args[0])
		shown := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
		shown.SetOutput(out)
		flag.VisitAll(func(f *flag.Flag) {
			if f.Name == devFlag {
				return
			}
			shown.Var(f.Value, f.Name, f.Usage)
			shown.Lookup(f.Name).DefValue = f.DefValue
		})
		shown.PrintDefaults()
	}
}

// openDevData reads the folder -data names, and stops the game when it has
// a mistake: the game never starts with half of a folder.
func openDevData(path string) {
	if joinAddr != "" {
		fmt.Fprintln(os.Stderr, "emberkeep: -data plays alone: a server across a network keeps its own clips, so its hits would not match what is shown")
		os.Exit(2)
	}
	d, err := datadir.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep: -data:", err)
		os.Exit(1)
	}
	devData = d
	glog.Printf("playing the data files in %s, and reading them again when they change", path)
}

// pollDevData reads the folder again when it has changed. It runs on the
// main loop, before the server inside the game is ticked, so the server
// never reads a clip while it changes.
func pollDevData(dt float64) {
	devNoteFor = max(0, devNoteFor-dt)
	if devData == nil {
		return
	}
	read, err := devData.Poll(dt)
	switch {
	case err != nil:
		devTrouble = err.Error()
		glog.Printf("data files in %s: %v; still playing what was read before", devData.Path(), err)
	case read:
		devTrouble = ""
		devNote, devNoteFor = "Data read again from "+devData.Path(), devNoteTime
		glog.Printf("read the data files in %s again", devData.Path())
	}
}

// drawDevData shows a mistake in the folder until it is mended, and a
// short note after a good read. It is plain on purpose: only design sees it.
func drawDevData() {
	if devData == nil {
		return
	}
	var lines []string
	colour := rl.NewColor(0xFF, 0xF4, 0xDC, 255)
	if devTrouble != "" {
		colour = rl.NewColor(0xFF, 0x8A, 0x7A, 255)
		lines = append(lines, "DATA FILES NOT READ, still playing the last good ones:")
		lines = append(lines, wrap(devTrouble, 110, 6)...)
	} else if devNoteFor > 0 {
		lines = append(lines, devNote)
	}
	if len(lines) == 0 {
		return
	}
	const size, gap, x, y = 18, 22, 16, 16
	wide := int32(0)
	for _, l := range lines {
		wide = max(wide, rl.MeasureText(l, size))
	}
	rl.DrawRectangle(x-8, y-6, wide+16, int32(len(lines)*gap)+8, rl.NewColor(0x14, 0x11, 0x0F, 220))
	for i, l := range lines {
		rl.DrawText(l, x, y+int32(i*gap), size, colour)
	}
}

// wrap splits a line into lines of at most width bytes, at most most of
// them, breaking at "; " and spaces where it can.
func wrap(s string, width, most int) []string {
	var out []string
	for _, part := range strings.Split(s, "; ") {
		for len(part) > width {
			cut := strings.LastIndex(part[:width], " ")
			if cut <= 0 {
				cut = width
			}
			out = append(out, part[:cut])
			part = strings.TrimSpace(part[cut:])
		}
		out = append(out, part)
	}
	if len(out) > most {
		out = append(out[:most-1], "and more: see the log")
	}
	return out
}
