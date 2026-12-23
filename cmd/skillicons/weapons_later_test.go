package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// The four pictures load, are what the code draws, and have the slot
// icons' clear corners and dark outline, so they can stand beside them.
func TestTheLaterWeaponsPictures(t *testing.T) {
	taken := map[string]bool{}
	for _, ic := range Icons {
		taken[ic.ID] = true
	}
	for _, ic := range LaterWeapons {
		if taken[ic.ID] {
			t.Errorf("two pictures are called %s", ic.ID)
		}
		taken[ic.ID] = true
		want := ic.Draw()
		path := filepath.Join("..", "emberkeep", "art", ic.ID+"_48.png")
		if os.Getenv("WRITE_ICONS") != "" {
			if err := writePNG(path, want); err != nil {
				t.Fatal(err)
			}
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", ic.ID, err)
		}
		if got.Bounds() != want.Bounds() {
			t.Fatalf("%s is %v, want %v", ic.ID, got.Bounds(), want.Bounds())
		}
		lit := 0
		for y := range Size {
			for x := range Size {
				c := want.NRGBAAt(x, y)
				if g := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA); g != c && (g.A != 0 || c.A != 0) {
					t.Fatalf("%s differs at %d,%d: run it with WRITE_ICONS=1", ic.ID, x, y)
				}
				if c.A == 0 || c == palette[ink] {
					continue
				}
				lit++
				if x == 0 || y == 0 || x == Size-1 || y == Size-1 {
					t.Errorf("%s has a colour at its edge at %d,%d, with no outline", ic.ID, x, y)
				}
			}
		}
		if want.NRGBAAt(0, 0).A != 0 || lit < Size*Size/4 {
			t.Errorf("%s: a clear corner %v, %d pixels lit", ic.ID, want.NRGBAAt(0, 0).A == 0, lit)
		}
	}
	if path := os.Getenv("ICON_SHEET"); path != "" {
		if err := writePNG(path, laterSheet()); err != nil {
			t.Fatal(err)
		}
	}
}

// laterSheet lays the four out at 8×, and under them at 1× on the slot's
// dark fill and on a light one.
func laterSheet() image.Image {
	const scale, cell = 8, (Size + 4) * 8
	img := image.NewNRGBA(image.Rect(0, 0, cell*len(LaterWeapons), cell+Size+16))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.NRGBA{0x2A, 0x26, 0x30, 0xFF}}, image.Point{}, draw.Src)
	for i, ic := range LaterWeapons {
		src := ic.Draw()
		for y := range Size * scale {
			for x := range Size * scale {
				if c := src.NRGBAAt(x/scale, y/scale); c.A != 0 {
					img.SetNRGBA(i*cell+16+x, 16+y, c)
				}
			}
		}
		at := image.Rect(i*cell+16, cell+8, i*cell+16+Size, cell+8+Size)
		draw.Draw(img, at, src, image.Point{}, draw.Over)
		at = at.Add(image.Pt(Size+16, 0))
		draw.Draw(img, at, &image.Uniform{color.NRGBA{0xD8, 0xCF, 0xBE, 0xFF}}, image.Point{}, draw.Src)
		draw.Draw(img, at, src, image.Point{}, draw.Over)
	}
	return img
}
