// Command skillicons draws the 48 × 48 icons of the weapon skills of
// levels 2, 4, 6 and 8 (docs/skills.md, part S5), and saves them in
// cmd/emberkeep/art. They are original pixel art made for Emberkeep, in
// the palette and the dark outline of the approved slot icons, drawn by
// code so a change is a reviewed diff and the art can be made again.
//
//	go run ./cmd/skillicons                 (writes cmd/emberkeep/art/<id>_48.png)
//	                                        and those of each later weapon's skills, #469
//	go run ./cmd/skillicons -out DIR        (writes them to DIR)
//	go run ./cmd/skillicons -sheet s.png    (also a sheet of them all at 4×)
//
// A test checks that the committed PNGs are what this draws.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

func run() error {
	out := flag.String("out", filepath.Join("cmd", "emberkeep", "art"), "the folder to write the icons to")
	sheet := flag.String("sheet", "", "also save a sheet of every icon at 4× to this PNG file")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flag.Arg(0))
	}
	for _, ic := range Icons {
		if err := writePNG(filepath.Join(*out, ic.ID+"_48.png"), ic.Draw()); err != nil {
			return err
		}
	}
	for _, weapon := range slices.Sorted(maps.Keys(laterIcons)) {
		for _, ic := range laterIcons[weapon] {
			if err := writePNG(filepath.Join(*out, ic.ID+"_48.png"), ic.Draw()); err != nil {
				return err
			}
		}
	}
	if *sheet != "" {
		return writePNG(*sheet, Sheet(4))
	}
	return nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Sheet lays every icon out, a row of four for each of the first four weapons
// and then the later weapons', scaled by whole steps on the slot's dark fill, to look at them together.
func Sheet(scale int) *image.NRGBA {
	cell := Size*scale + 8*scale
	all := slices.Clone(Icons)
	for _, weapon := range slices.Sorted(maps.Keys(laterIcons)) {
		for _, ic := range laterIcons[weapon] {
			all = append(all, ic.Icon)
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, 4*cell, (len(all)+3)/4*cell))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.NRGBA{0x2A, 0x26, 0x30, 0xFF}}, image.Point{}, draw.Src)
	for i, ic := range all {
		src := ic.Draw()
		ox, oy := (i%4)*cell+4*scale, (i/4)*cell+4*scale
		for y := 0; y < Size; y++ {
			for x := 0; x < Size; x++ {
				c := src.NRGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.SetNRGBA(ox+x*scale+dx, oy+y*scale+dy, c)
					}
				}
			}
		}
	}
	return img
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "skillicons:", err)
		os.Exit(1)
	}
}
