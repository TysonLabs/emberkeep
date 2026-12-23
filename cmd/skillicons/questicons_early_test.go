package main

import (
	"bytes"
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var (
	writeEarly = flag.Bool("write-early-icons", false, "write the icons of quests 1 to 6 to cmd/emberkeep/art/quest")
	earlySheet = flag.String("early-sheet", "", "also save a sheet of the icons of quests 1 to 6 to this PNG file")
)

var earlyDir = filepath.Join("..", "emberkeep", "art", "quest")

// The committed pictures are what this package draws.
func TestTheEarlyQuestIconsAreWhatItDraws(t *testing.T) {
	if *writeEarly {
		if err := os.MkdirAll(earlyDir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	const scale, across = 4, 9
	cell := (Size + 4) * scale
	sheet := image.NewNRGBA(image.Rect(0, 0, across*cell, (len(EarlyQuestIcons)+across-1)/across*cell))
	for i := range sheet.Pix {
		sheet.Pix[i] = [4]uint8{0x2A, 0x26, 0x30, 0xFF}[i%4]
	}
	for i, ic := range EarlyQuestIcons {
		img := ic.Draw()
		for y := 0; y < Size*scale; y++ {
			for x := 0; x < Size*scale; x++ {
				if c := img.NRGBAAt(x/scale, y/scale); c.A != 0 {
					sheet.SetNRGBA(i%across*cell+8+x, i/across*cell+8+y, c)
				}
			}
		}
		path := filepath.Join(earlyDir, ic.ID+"_48.png")
		if *writeEarly {
			if err := writePNG(path, img); err != nil {
				t.Fatal(err)
			}
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v (run with -write-early-icons)", ic.ID, err)
		}
		got, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", ic.ID, err)
		}
		if got.Bounds() != img.Bounds() {
			t.Fatalf("%s is %v, want %v", ic.ID, got.Bounds(), img.Bounds())
		}
		for y := 0; y < Size; y++ {
			for x := 0; x < Size; x++ {
				c := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
				if w := img.NRGBAAt(x, y); c != w && (c.A != 0 || w.A != 0) {
					t.Fatalf("%s differs at %d,%d: run with -write-early-icons", ic.ID, x, y)
				}
			}
		}
	}
	if *earlySheet != "" {
		if err := writePNG(*earlySheet, sheet); err != nil {
			t.Fatal(err)
		}
	}
}

// Every icon that the scripts of quests 1 to 6 name has a picture, and no
// picture is drawn that none of them names.
func TestAnIconForEachStepOfTheEarlyQuests(t *testing.T) {
	have := map[string]bool{}
	for _, ic := range EarlyQuestIcons {
		if have[ic.ID] {
			t.Errorf("%s is drawn twice", ic.ID)
		}
		have[ic.ID] = true
	}
	for _, id := range EarlyQuestSkills {
		have[id] = true
		if _, err := os.Stat(filepath.Join("..", "emberkeep", "art", id+"_48.png")); err != nil {
			t.Error(err)
		}
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "docs", "quests", "scripts", "0[1-6]-*.md"))
	if err != nil || len(files) != 6 {
		t.Fatalf("%d scripts of quests 1 to 6: %v", len(files), err)
	}
	named := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile("\\*\\*Icon:\\*\\* `([a-z_0-9]+)`").FindAllStringSubmatch(string(b), -1) {
			named[m[1]] = true
			if !have[m[1]] {
				t.Errorf("%s names the icon %s, which has no picture", filepath.Base(f), m[1])
			}
		}
	}
	for id := range have {
		if !named[id] {
			t.Errorf("no script names %s", id)
		}
	}
}

// Drawn inside its square, with the dark outline all round.
func TestTheEarlyQuestIconsAreOutlined(t *testing.T) {
	for _, ic := range EarlyQuestIcons {
		img, lit := ic.Draw(), 0
		for y := 0; y < Size; y++ {
			for x := 0; x < Size; x++ {
				c := img.NRGBAAt(x, y)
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
	}
}
