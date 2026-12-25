package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The -mountain flag makes the mountain for a picture or a measurement only,
// never for play or another's server.
func TestMountainPreviewIsForPictures(t *testing.T) {
	oldZones := pictureZones
	defer func() { worldgen.PreviewMountain(nil); pictureZones = oldZones }()
	for _, c := range []struct {
		name, dir string
		picture   bool
		join      string
		ok        bool
	}{
		{"play", "testdata/mountain", false, "", false},
		{"a server", "testdata/mountain", true, "10.0.0.1", false},
		{"no mountain in the file", "testdata/mapzones", true, "", false},
		{"no file", "testdata/nothing", true, "", false},
		{"a picture", "testdata/mountain", true, "", true},
	} {
		if err := previewMountain(c.dir, c.picture, c.join, 1); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
		if got := worldgen.New(1, 1).Mountain() != nil; got != c.ok {
			t.Errorf("%s: a new land has a mountain: %v", c.name, got)
		}
	}
	h := worldgen.New(1, 1).Mountain().Hexes[0]
	if hexgrid.Index(h) <= worldgen.MaxPlayers || h.InHeart() {
		t.Errorf("%v is a plot or the Heart's", h)
	}
}

// Everything that glows on the mountain, and every ember drawn over it, is
// amber-gold: yellower than both oranges of a danger mark, #FF8A24 (hue 28)
// and #FF5A1F (hue 16).
func TestMountainEmbersAreNoTelegraph(t *testing.T) {
	t.Parallel()
	hue := func(r, g, b float64) float64 { // of a warm colour, in degrees
		most, least := max(r, g, b), min(r, g, b)
		return 60 * (g - least) / (most - least)
	}
	img := atlas.Image(nil)
	for _, tile := range []world.Tile{world.TileEmberVent, world.TileEmberCrack, world.TileDragonEye, world.TileFireBowl} {
		px, bright := atlas.TilePixels(img, tile), 0
		for i := 0; i < len(px); i += 4 {
			r, g, b := float64(px[i]), float64(px[i+1]), float64(px[i+2])
			if r < 150 {
				continue
			}
			if bright++; r < g || hue(r, g, b) < 38 {
				t.Fatalf("%v: a pixel is #%02X%02X%02X", tile, px[i], px[i+1], px[i+2])
			}
		}
		if bright == 0 {
			t.Errorf("tile %v does not glow", tile)
		}
	}
	for _, c := range append(mountainFlame[:], mountainEmber) {
		if h := hue(float64(c.R), float64(c.G), float64(c.B)); math.IsNaN(h) || h < 38 {
			t.Errorf("an ember's hue is %.0f", h)
		}
	}
}
