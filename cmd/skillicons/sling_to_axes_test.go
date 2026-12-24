package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// The four icons are what their code draws, with a clear corner, a dark
// outline and nothing cut off at the edge. To write them again:
//
//	WRITE_ICONS=1 go test -run TestTheSlingToTheAxes ./cmd/skillicons
func TestTheSlingToTheAxes(t *testing.T) {
	seen := map[string]bool{}
	for _, ic := range slingToAxes {
		path := filepath.Join("..", "emberkeep", "art", ic.ID+"_48.png")
		if os.Getenv("WRITE_ICONS") != "" {
			if err := writePNG(path, ic.Draw()); err != nil {
				t.Fatal(err)
			}
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", ic.ID, err)
		}
		want := ic.Draw()
		if img.Bounds() != image.Rect(0, 0, Size, Size) {
			t.Fatalf("%s is %v", ic.ID, img.Bounds())
		}
		if want.NRGBAAt(0, 0).A != 0 {
			t.Errorf("%s has no clear corner", ic.ID)
		}
		lit := 0
		for y := range Size {
			for x := range Size {
				c := want.NRGBAAt(x, y)
				r, g, bl, a := img.At(x, y).RGBA()
				if wr, wg, wb, wa := c.RGBA(); r != wr || g != wg || bl != wb || a != wa {
					t.Fatalf("%s differs at %d,%d: write it again with WRITE_ICONS=1", ic.ID, x, y)
				}
				if c.A == 0 || c == palette[ink] {
					continue
				}
				lit++
				if x == 0 || y == 0 || x == Size-1 || y == Size-1 {
					t.Errorf("%s draws to its edge at %d,%d", ic.ID, x, y)
				}
			}
		}
		if lit < Size*Size/8 {
			t.Errorf("%s fills only %d pixels", ic.ID, lit)
		}
		if seen[string(b)] {
			t.Errorf("%s is the picture of another weapon", ic.ID)
		}
		seen[string(b)] = true
	}
}
