package main

import (
	"bytes"
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
)

var (
	writeKeepsakes = flag.Bool("write-keepsakes", false, "write the keepsakes' pictures to cmd/emberkeep/art/quest")
	keepsakeSheet  = flag.String("keepsake-sheet", "", "also save a sheet of the keepsakes' pictures to this PNG file")
)

// Every keepsake has a picture, it is what this package draws, and the dark
// outline goes all round it.
func TestTheKeepsakePictures(t *testing.T) {
	const scale = 6
	cell := (Size + 4) * scale
	sheet := image.NewNRGBA(image.Rect(0, 0, len(KeepsakeIcons)*cell, cell))
	for i := range sheet.Pix {
		sheet.Pix[i] = [4]uint8{0x2A, 0x26, 0x30, 0xFF}[i%4]
	}
	for i, ic := range KeepsakeIcons {
		if _, ok := gear.KeepsakeOf(ic.ID); !ok {
			t.Errorf("%s is no keepsake", ic.ID)
		}
		img, path := ic.Draw(), filepath.Join(earlyDir, ic.ID+"_48.png")
		if *writeKeepsakes {
			if err := writePNG(path, img); err != nil {
				t.Fatal(err)
			}
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v (run with -write-keepsakes)", ic.ID, err)
		}
		got, err := png.Decode(bytes.NewReader(b))
		if err != nil || got.Bounds() != img.Bounds() {
			t.Fatalf("%s: %v, %v", ic.ID, got.Bounds(), err)
		}
		lit := 0
		for y := range Size {
			for x := range Size {
				c := img.NRGBAAt(x, y)
				if g := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA); g != c && (g.A != 0 || c.A != 0) {
					t.Fatalf("%s differs at %d,%d: run with -write-keepsakes", ic.ID, x, y)
				}
				if c.A == 0 || c == palette[ink] {
					continue
				}
				if lit++; x == 0 || y == 0 || x == Size-1 || y == Size-1 {
					t.Errorf("%s draws to its edge at %d,%d", ic.ID, x, y)
				}
				for dy := range scale {
					for dx := range scale {
						sheet.SetNRGBA(i*cell+(x+2)*scale+dx, (y+2)*scale+dy, c)
					}
				}
			}
		}
		if lit < Size*Size/8 {
			t.Errorf("%s fills only %d pixels", ic.ID, lit)
		}
	}
	for _, id := range []string{"gardeners_boots", "borrowed_boo", "night_light", "lullaby", "egg_warmer", "captains_whistle"} {
		if _, err := os.Stat(filepath.Join(earlyDir, id+"_48.png")); err != nil {
			t.Error(err)
		}
	}
	if *keepsakeSheet != "" {
		if err := writePNG(*keepsakeSheet, sheet); err != nil {
			t.Fatal(err)
		}
	}
}
