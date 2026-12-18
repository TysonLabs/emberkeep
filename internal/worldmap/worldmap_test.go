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
