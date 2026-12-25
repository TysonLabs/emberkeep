package main

import (
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The -crags flag makes the crags for a picture or a measurement only, never
// for play or another's server.
func TestCragsPreviewIsForPictures(t *testing.T) {
	noPreview(t)
	for _, c := range []struct {
		name, dir string
		picture   bool
		join      string
		players   int
		ok        bool
	}{
		{"play", "testdata/crags", false, "", 1, false},
		{"a server", "testdata/crags", true, "10.0.0.1", 1, false},
		{"no crags in the file", "testdata/bog", true, "", 1, false},
		{"a player on them", "testdata/crags", true, "", worldgen.MaxPlayers, false},
		{"a picture", "testdata/crags", true, "", 1, true},
	} {
		if err := previewCrags(c.dir, c.picture, c.join, c.players); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
		// A new world of play has the zone in its own place (#549).
		if l := worldgen.Fresh(1, 1); l.Crags() == nil || (l != worldgen.FreshHome(1, 1)) != c.ok {
			t.Errorf("%s: a new land is %+v", c.name, l)
		}
	}
	// The meadow of the same folder lies beside them, in either order.
	if err := previewMeadow("testdata/crags", true, "", 1); err != nil {
		t.Fatal(err)
	}
	l := worldgen.Fresh(1, 1)
	for h, want := range map[hexgrid.Hex]worldgen.Kind{{Q: 4, R: -2}: worldgen.Crags, {Q: 4, R: -3}: worldgen.Crags, {Q: 5, R: -3}: worldgen.Crags, {Q: 5, R: -4}: worldgen.Meadow, {Q: 4, R: -1}: worldgen.Bog} {
		if got := l.Kind(h); got != want {
			t.Errorf("%v is %v, want %v", h, got, want)
		}
	}
	data, err := os.ReadFile("testdata/crags/world/zones.json")
	if err != nil {
		t.Fatal(err)
	}
	// Keep the meadow in the active preview only. Otherwise the file reader
	// rejects the duplicate before CheckCrags can check the two previews.
	cragsOnly := strings.Replace(string(data), "[[5, -4]]", "[]", 1)
	for _, hexes := range []string{"[-2, 1], [-2, 0], [-3, 1]", "[4, -2], [1, 3]", "[4, -1]", "[5, -4]"} {
		dir := t.TempDir()
		if err := os.Mkdir(dir+"/world", 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir+"/world/zones.json", []byte(strings.Replace(cragsOnly, "[4, -2], [4, -3], [5, -3]", hexes, 1)), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := previewZone(dir, true, "", "goblin_crags"); err != nil {
			t.Fatalf("%s: invalid preview file: %v", hexes, err)
		}
		if err := previewCrags(dir, true, "", 1); err == nil {
			t.Errorf("accepted %s", hexes)
		}
	}
}

// Nothing in the crags looks like a danger telegraph, #FF8A24 or #FF5A1F: no
// tile of theirs, terracotta and embers too, and no flame.
func TestCragsAreNoTelegraph(t *testing.T) {
	img := atlas.Image(nil)
	for tile := world.TileCragEarth; tile <= world.TileStakeTip; tile++ {
		px := atlas.TilePixels(img, tile)
		for i := 0; i < len(px); i += 4 {
			if r, g, b := px[i], px[i+1], px[i+2]; r > 200 && (g < 200 || b < 110) {
				t.Errorf("a pixel of tile %d is #%02X%02X%02X", tile, r, g, b)
				break
			}
		}
	}
	for _, c := range cragsFlame {
		if c.G < 200 || c.B < 110 {
			t.Errorf("a flame is #%02X%02X%02X", c.R, c.G, c.B)
		}
	}
}

// Every fire and glint is in the crags, and the glints are the quarry's.
func TestCragsThingsAreInTheCrags(t *testing.T) {
	l := worldgen.New(1, 1).WithCrags(hexgrid.Hex{Q: 4, R: -2}, hexgrid.Hex{Q: 4, R: -3}, hexgrid.Hex{Q: 5, R: -3})
	v := newCragsView(l, l.Crags())
	if len(v.fires) < 3 || len(v.glints) < 30 {
		t.Fatalf("%d fires, %d glints", len(v.fires), len(v.glints))
	}
	for _, f := range append(v.fires, v.glints...) {
		if l.Kind(l.Grid().At(f.at[0], f.at[2])) != worldgen.Crags {
			t.Errorf("a light is at %v", f.at)
		}
	}
}
