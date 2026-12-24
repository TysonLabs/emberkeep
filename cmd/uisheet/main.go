// Command uisheet draws every part of the UI kit in every state and saves
// the picture: the sheet in docs/ui.md. It is how a change to the kit is
// looked at.
//
//	go run ./cmd/uisheet -out sheet.png
//	go run ./cmd/uisheet -out sheet-150.png -scale 1.5
//	go run ./cmd/uisheet            (a window, to try the parts by hand)
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

func run() error {
	out := flag.String("out", "", "save the sheet to this PNG file and exit (default: stay open)")
	scale := flag.Float64("scale", 1, "the UI scale, from 1 to 3")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flag.Arg(0))
	}
	s := ui.ClampScale(float32(*scale))
	rl.SetTraceLogLevel(rl.LogWarning)
	flags := uint32(rl.FlagVsyncHint | rl.FlagMsaa4xHint)
	if *out != "" {
		flags |= rl.FlagWindowHidden // a picture shows nobody a window, as the game's -screenshot
	}
	rl.SetConfigFlags(flags)
	rl.InitWindow(int32(ui.SheetW*s), int32(ui.SheetH*s), "Emberkeep UI kit")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window")
	}
	rl.SetTargetFPS(60)
	k := ui.Load(s)
	defer k.Unload()
	for frames := 0; !rl.WindowShouldClose(); frames++ {
		rl.BeginDrawing()
		k.Begin()
		k.Sheet()
		k.End()
		rl.EndDrawing()
		if *out != "" && frames > 3 {
			img := rl.LoadImageFromScreen()
			saved := rl.ExportImage(*img, *out)
			rl.UnloadImage(img)
			if !saved {
				return fmt.Errorf("could not save the picture to %s", *out)
			}
			return nil
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "uisheet:", err)
		os.Exit(1)
	}
}
