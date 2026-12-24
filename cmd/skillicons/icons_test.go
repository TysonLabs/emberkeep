package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The committed icons are what this command draws, so the art can be
// made again and a change to it is a change to the code.
func TestTheCommittedIconsAreWhatItDraws(t *testing.T) {
	type drawn struct {
		ID   string
		Draw func() *image.NRGBA
	}
	var all []drawn
	for _, ic := range Icons {
		all = append(all, drawn{ic.ID, ic.Draw})
	}
	for _, icons := range laterIcons {
		for _, ic := range icons {
			all = append(all, drawn{ic.ID, ic.Draw})
		}
	}
	for _, ic := range all {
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

// There is one icon for each skill of levels 2 to 8 of the first four
// weapons, by its id and name in data/weapons, in the same order. A later
// weapon has one for its basic attack and one for every skill, from its own
// file (iconsOf).
func TestAnIconForEachSkill(t *testing.T) {
	var want []Icon
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		if f < progress.Basics {
			for _, s := range w.Skills[1:] {
				want = append(want, Icon{ID: s.ID, Name: s.Name})
			}
			continue
		}
		mine := []Icon{{ID: f.ID() + "_basic", Name: w.Basic.Name}}
		for _, s := range w.Skills {
			mine = append(mine, Icon{ID: s.ID, Name: s.Name})
		}
		var have []Icon
		for _, ic := range laterIcons[f.ID()] {
			have = append(have, ic.Icon)
		}
		theSame(t, f.ID(), have, mine)
	}
	theSame(t, "the first four", Icons, want)
}

func theSame(t *testing.T, of string, have, want []Icon) {
	t.Helper()
	if len(want) != len(have) {
		t.Errorf("%s: %d skills, %d icons", of, len(want), len(have))
		return
	}
	for i, ic := range have {
		if ic.ID != want[i].ID || ic.Name != want[i].Name {
			t.Errorf("%s: icon %d is %s (%s), want %s (%s)", of, i, ic.ID, ic.Name, want[i].ID, want[i].Name)
		}
	}
}

// Every icon keeps a clear corner and a dark outline round what it draws,
// as the approved slot icons have, and draws inside its square.
func TestIconsAreOutlined(t *testing.T) {
	for _, ic := range Icons {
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
