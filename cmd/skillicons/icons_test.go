package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The committed icons are what this command draws, so the art can be
// made again and a change to it is a change to the code.
func TestTheCommittedIconsAreWhatItDraws(t *testing.T) {
	for _, ic := range slices.Concat(Icons, SatchelFirst) {
		path := filepath.Join("..", "emberkeep", "art", ic.ID+"_48.png")
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v (run go run ./cmd/skillicons)", ic.ID, err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", ic.ID, err)
		}
		want := ic.Draw()
		if img.Bounds() != want.Bounds() {
			t.Fatalf("%s is %v, want %v", ic.ID, img.Bounds(), want.Bounds())
		}
		for y := 0; y < Size; y++ {
			for x := 0; x < Size; x++ {
				r, g, bl, a := img.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if a == 0 && wa == 0 {
					continue
				}
				if r != wr || g != wg || bl != wb || a != wa {
					t.Fatalf("%s differs at %d,%d: run go run ./cmd/skillicons", ic.ID, x, y)
				}
			}
		}
	}
}

// There is one icon for each skill of levels 2 to 8 of every weapon,
// by its id and name in data/weapons/weapons.json, in the same order.
func TestAnIconForEachSkill(t *testing.T) {
	var want []Icon
	for f := progress.Type(0); f < progress.Types; f++ {
		for _, s := range combat.Of(f).Skills[1:] {
			want = append(want, Icon{ID: s.ID, Name: s.Name})
		}
	}
	if len(want) != len(Icons) {
		t.Fatalf("%d skills, %d icons", len(want), len(Icons))
	}
	for i, ic := range Icons {
		if ic.ID != want[i].ID || ic.Name != want[i].Name {
			t.Errorf("icon %d is %s (%s), want %s (%s)", i, ic.ID, ic.Name, want[i].ID, want[i].Name)
		}
	}
}

// Every icon keeps a clear corner and a dark outline round what it draws,
// as the approved slot icons have, and draws inside its square.
func TestIconsAreOutlined(t *testing.T) {
	for _, ic := range slices.Concat(Icons, SatchelFirst) {
		img := ic.Draw()
		if img.NRGBAAt(0, 0).A != 0 {
			t.Errorf("%s has no clear corner", ic.ID)
		}
		lit := 0
		for y := 0; y < Size; y++ {
			for x := 0; x < Size; x++ {
				c := img.NRGBAAt(x, y)
				if c.A == 0 || c == palette[ink] {
					continue
				}
				lit++
				for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					nx, ny := x+d[0], y+d[1]
					if nx < 0 || ny < 0 || nx >= Size || ny >= Size {
						t.Errorf("%s draws to its edge at %d,%d", ic.ID, x, y)
						continue
					}
					if img.NRGBAAt(nx, ny).A == 0 {
						t.Fatalf("%s: %d,%d touches the clear with no outline", ic.ID, x, y)
					}
				}
			}
		}
		if lit < Size*Size/8 {
			t.Errorf("%s fills only %d pixels", ic.ID, lit)
		}
	}
}
