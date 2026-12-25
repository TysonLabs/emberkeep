package worldmap

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestSameLandSamePicture(t *testing.T) {
	a, b := Draw(worldgen.New(7, 12)), Draw(worldgen.New(7, 12))
	if a.Bounds().Dx() != Width || a.Bounds().Dy() != Height {
		t.Fatalf("the picture is %v, not %dx%d", a.Bounds(), Width, Height)
	}
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Error("the same land drew two different pictures")
	}
	if c := Draw(worldgen.New(8, 12)); bytes.Equal(a.Pix, c.Pix) {
		t.Error("two seeds drew the same picture")
	}
	for i := 3; i < len(a.Pix); i += 4 {
		if a.Pix[i] != 255 {
			t.Fatal("a picture has a pixel that is not opaque")
		}
	}
}

// An Old land is shown as it always was, so its picture does not change.
func TestAnOldLandsView(t *testing.T) {
	for _, l := range []worldgen.Land{worldgen.New(7, 1), worldgen.FreshOld(7, 18)} {
		if got, want := viewOf(l), (view{896, 896, 3.75}); got != want {
			t.Errorf("the view is %v, want %v", got, want)
		}
	}
}

// A Home land's picture has the whole of every hexagon that is not fogged,
// the mountain in the north too, and nothing moves in it when keepers come.
func TestAHomeLandIsWholeInItsPicture(t *testing.T) {
	one := viewOf(worldgen.FreshHome(7, 1))
	for _, players := range []int{1, 4, worldgen.MaxPlayers} {
		l := worldgen.FreshHome(7, players)
		v, g := viewOf(l), l.Grid()
		if v != one {
			t.Errorf("%d players: the view is %v, not %v", players, v, one)
		}
		for _, h := range l.Hexes() {
			if l.Kind(h) == worldgen.Fog {
				continue
			}
			for _, c := range g.Corners(h) {
				x, y := (c[0]-v.x)/v.per+Width/2, (c[1]-v.z)/v.per+Height/2
				if x < 1 || y < 1 || x > Width-1 || y > Height-1 {
					t.Fatalf("a corner of %v is at %.0f, %.0f", h, x, y)
				}
			}
		}
	}
}
