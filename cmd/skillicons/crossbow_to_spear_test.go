package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// The four icons made ahead load, are what the code draws, are outlined,
// and keep a clear corner, as the icons in use do.
func TestTheCrossbowToTheSpear(t *testing.T) {
	for _, ic := range crossbowToSpear {
		path := filepath.Join("..", "emberkeep", "art", ic.ID+"_48.png")
		want := ic.Draw()
		if os.Getenv("WRITE_WEAPON_ICONS") != "" {
			if err := writePNG(path, want); err != nil {
				t.Fatal(err)
			}
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: %v", ic.ID, err)
		}
		if img.Bounds() != want.Bounds() {
			t.Fatalf("%s is %v, want %v", ic.ID, img.Bounds(), want.Bounds())
		}
		lit := 0
		for y := range Size {
			for x := range Size {
				c := want.NRGBAAt(x, y)
				r, g, b, a := img.At(x, y).RGBA()
				if wr, wg, wb, wa := c.RGBA(); r != wr || g != wg || b != wb || a != wa {
					t.Fatalf("%s differs at %d,%d: write it again (see crossbowToSpear)", ic.ID, x, y)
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
		if want.NRGBAAt(0, 0).A != 0 {
			t.Errorf("%s has no clear corner", ic.ID)
		}
		if lit < Size*Size/8 {
			t.Errorf("%s fills only %d pixels", ic.ID, lit)
		}
	}
}
