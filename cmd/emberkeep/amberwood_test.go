package main

import (
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func noAmberPreview(t *testing.T) {
	noPreview(t)
	t.Cleanup(func() { worldgen.PreviewAmberwood(nil); worldgen.PreviewCrags(nil) })
}

// The -amberwood flag makes the wood for a picture or a measurement only,
// never for play or another's server.
func TestAmberwoodPreviewIsForPictures(t *testing.T) {
	noAmberPreview(t)
	if err := previewBog("testdata/amberwood", true, "", 1); err != nil { // the game's own lies there
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, dir string
		picture   bool
		join      string
		ok        bool
	}{
		{"play", "testdata/amberwood", false, "", false},
		{"a server", "testdata/amberwood", true, "10.0.0.1", false},
		{"no wood in the file", "testdata/bog", true, "", false},
		{"a picture", "testdata/amberwood", true, "", true},
	} {
		if err := previewAmberwood(c.dir, c.picture, c.join, 1); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
		if got := worldgen.Fresh(1, 1).Amberwood() != nil; got != c.ok {
			t.Errorf("%s: a new land has the wood: %v", c.name, got)
		}
	}
}

// The wood may not lie on the Heart, a player's hexagon or another zone, and
// it is one piece.
func TestAmberwoodPreviewPlaces(t *testing.T) {
	noAmberPreview(t)
	data, err := os.ReadFile("testdata/amberwood/world/zones.json")
	if err != nil {
		t.Fatal(err)
	}
	const own = "[3, 1], [4, 0], [4, -1]"
	for hexes, ok := range map[string]bool{own: true, "[1, -3], [2, -3]": false, "[1, -4]": false, "[3, 1], [4, -2]": false} {
		dir := t.TempDir()
		if err := os.Mkdir(dir+"/world", 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir+"/world/zones.json", []byte(strings.Replace(string(data), own, hexes, 1)), 0644); err != nil {
			t.Fatal(err)
		}
		if err := previewBog(dir, true, "", 18); err != nil {
			t.Fatal(err)
		}
		if err := previewAmberwood(dir, true, "", 18); (err == nil) != ok {
			t.Errorf("%s: %v", hexes, err)
		}
	}
	worldgen.PreviewBog(nil) // back on the game's own
	if err := previewAmberwood("testdata/amberwood", true, "", 1); err == nil {
		t.Error("the wood lies on the bog")
	}
}

// Every leaf, drift and light is in the wood, and a leaf falls to the ground.
func TestAmberwoodThingsAreInTheWood(t *testing.T) {
	l := worldgen.New(1, 1).WithAmberwood(hexgrid.Hex{Q: 3, R: 1}, hexgrid.Hex{Q: 4, R: 0})
	p := l.Amberwood()
	v := newAmberView(l, p)
	if len(v.leaves) < 200 || len(v.mists) < 10 || len(v.lights) < 40 {
		t.Fatalf("%d leaves, %d drifts, %d lights", len(v.leaves), len(v.mists), len(v.lights))
	}
	for i := range v.leaves {
		for _, at := range []float64{0, 5, 1234} {
			n := &v.leaves[i]
			x, y, z, show := leafAt(n, at)
			if !p.In(x, z) || y < n.at[1] || y > n.at[1]+n.size || show < 0 || show > 1 {
				t.Fatalf("a leaf is at %.1f, %.1f, %.1f, shown %.2f", x, y, z, show)
			}
		}
	}
	for _, m := range append(v.mists, v.lights...) {
		if !p.In(m.at[0], m.at[2]) {
			t.Errorf("a drift or a light is at %v", m.at)
		}
	}
}

// dangerous is the rule of cmd/internal/impact for a colour a player may
// take for a danger mark: a bright and strong red or orange.
func dangerous(r, g, b float64) bool {
	hi, lo := max(r, g, b), min(r, g, b)
	if hi != r || hi < 0.7*255 || hi-lo < 0.5*hi {
		return false
	}
	hue := 60 * (g - b) / (hi - lo)
	return hue <= 33 && hue >= -20
}

// No pixel of the wood's tiles and nothing it draws may read as danger
// (#FF8A24, #FF5A1F), at any brightness, so a telegraph stands out on it.
func TestAmberwoodIsNoDangerColour(t *testing.T) {
	if !dangerous(0xFF, 0x8A, 0x24) || !dangerous(0xFF, 0x5A, 0x1F) {
		t.Fatal("the rule does not know the danger colours")
	}
	img := atlas.Image(nil)
	for tile := world.TileAmberLitter; tile <= world.TileAmberFern; tile++ {
		px := atlas.TilePixels(img, tile)
		for i := 0; i < len(px); i += 4 {
			if r, g, b := float64(px[i]), float64(px[i+1]), float64(px[i+2]); dangerous(r, g, b) {
				t.Errorf("tile %d has the colour %.0f, %.0f, %.0f", tile, r, g, b)
				break
			}
		}
	}
	for _, c := range [][3]float64{amberLeafTones[0], amberLeafTones[1], {float64(amberGlow.R), float64(amberGlow.G), float64(amberGlow.B)}} {
		if dangerous(c[0], c[1], c[2]) {
			t.Errorf("%v reads as danger", c)
		}
	}
}

func TestAmberwoodReducedMotionWithoutLife(t *testing.T) {
	s := scene{still: true}
	for _, fixed := range []float64{-1, 12} {
		if got := s.amberTime(5, fixed); got != 0 {
			t.Errorf("reduced motion advances to %v", got)
		}
	}
}

func TestAmberwoodLeafColoursByHour(t *testing.T) {
	day := daytime.Built()
	for minute := range 24 * 60 {
		hour := float64(minute) / 60
		for _, tone := range amberLeafTones {
			c := amberLeafColour(tone, day.At(hour).Tint())
			if dangerous(float64(c.R), float64(c.G), float64(c.B)) {
				t.Fatalf("at hour %v leaf %v reads as danger", hour, c)
			}
		}
	}
}
