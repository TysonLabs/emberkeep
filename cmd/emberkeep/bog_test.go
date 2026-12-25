package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The -bog flag makes a bog for a picture or a measurement only, never for
// play or another's server.
func TestBogPreviewIsForPictures(t *testing.T) {
	oldZones := pictureZones
	defer func() { worldgen.PreviewBog(nil); pictureZones = oldZones }()
	for _, c := range []struct {
		name, dir string
		picture   bool
		join      string
		ok        bool
	}{
		{"play", "testdata/bog", false, "", false},
		{"a server", "testdata/bog", true, "10.0.0.1", false},
		{"no bog in the file", "testdata/mapzones", true, "", false},
		{"no file", "testdata/nothing", true, "", false},
		{"a picture", "testdata/bog", true, "", true},
	} {
		if err := previewBog(c.dir, c.picture, c.join, 1); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
		if got := worldgen.New(1, 1).Bog() != nil; got != c.ok {
			t.Errorf("%s: a new land has a bog: %v", c.name, got)
		}
	}
	// Its hexagons lie on fogged land that can never be a player's.
	for _, h := range worldgen.New(1, 1).Bog().Hexes {
		if k := worldgen.New(1, worldgen.MaxPlayers).WithBog(hexgrid.Hex{Q: 9, R: 9}).Kind(h); k != worldgen.Fog {
			t.Errorf("%v is %v", h, k)
		}
	}
}

// The lanterns' glass is pale gold: far from the two oranges of a danger
// telegraph, #FF8A24 and #FF5A1F.
func TestBogLanternIsNoTelegraph(t *testing.T) {
	px := atlas.TilePixels(atlas.Image(nil), world.TileBogLantern)
	for i := 0; i < len(px); i += 4 {
		if r, g, b := px[i], px[i+1], px[i+2]; r > 200 && (g < 200 || b < 110) {
			t.Fatalf("a pixel of the glass is #%02X%02X%02X", r, g, b)
		}
	}
}

func TestBogPreviewRejectsBrokenRoutes(t *testing.T) {
	oldZones := pictureZones
	defer func() { worldgen.PreviewBog(nil); pictureZones = oldZones }()
	data, err := os.ReadFile("testdata/bog/world/zones.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Mkdir(dir+"/world", 0755); err != nil {
		t.Fatal(err)
	}
	plot := hexgrid.Place(1) // player 1's
	for _, hexes := range []string{"[0, 0]", fmt.Sprintf("[%d, %d]", plot.Q, plot.R), "[1, 3], [4, -2]"} {
		body := strings.Replace(string(data), "[1, 3], [2, 2]", hexes, 1)
		if err := os.WriteFile(dir+"/world/zones.json", []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
		if err := previewBog(dir, true, "", 1); err == nil {
			t.Errorf("accepted %s", hexes)
		}
	}
}
