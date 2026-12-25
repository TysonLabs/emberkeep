package main

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func noPreview(t *testing.T) {
	t.Cleanup(func() {
		worldgen.PreviewBog(nil)
		worldgen.PreviewMeadow(nil)
		worldgen.PreviewCrags(nil)
		worldgen.PreviewHomes(false)
	})
}

// The -meadow flag makes a meadow for a picture or a measurement only, never
// for play or another's server.
func TestMeadowPreviewIsForPictures(t *testing.T) {
	noPreview(t)
	for _, c := range []struct {
		name, dir string
		picture   bool
		join      string
		ok        bool
	}{
		{"play", "testdata/meadow", false, "", false},
		{"a server", "testdata/meadow", true, "10.0.0.1", false},
		{"no meadow in the file", "testdata/bog", true, "", false},
		{"a picture", "testdata/meadow", true, "", true},
	} {
		if err := previewMeadow(c.dir, c.picture, c.join, 1); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
		// A new world of play has the zone in its own place (#549).
		if l := worldgen.Fresh(1, 1); l.Meadow() == nil || (l != worldgen.FreshHome(1, 1)) != c.ok {
			t.Errorf("%s: a new land is %+v", c.name, l)
		}
	}
}

// Both zones can be in one picture, and neither may lie on the other or on
// the Heart.
func TestMeadowPreviewBesideTheBog(t *testing.T) {
	noPreview(t)
	if err := previewBog("testdata/meadow", true, "", 1); err != nil {
		t.Fatal(err)
	}
	if err := previewMeadow("testdata/meadow", true, "", 1); err != nil {
		t.Fatal(err)
	}
	l := worldgen.Fresh(1, 1)
	for h, want := range map[hexgrid.Hex]worldgen.Kind{{Q: 1, R: 3}: worldgen.Meadow, {Q: 2, R: 2}: worldgen.Meadow, {Q: 3, R: 1}: worldgen.Bog, {Q: 4, R: 0}: worldgen.Bog, {Q: 4, R: -1}: worldgen.Bog} {
		if got := l.Kind(h); got != want {
			t.Errorf("%v is %v, want %v", h, got, want)
		}
	}
	data, err := os.ReadFile("testdata/meadow/world/zones.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, hexes := range []string{"[0, 1]", "[1, 3], [4, -2]"} {
		dir := t.TempDir()
		if err := os.Mkdir(dir+"/world", 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir+"/world/zones.json", []byte(strings.Replace(string(data), "[1, 3], [2, 2]", hexes, 1)), 0644); err != nil {
			t.Fatal(err)
		}
		if err := previewMeadow(dir, true, "", 1); err == nil {
			t.Errorf("accepted %s", hexes)
		}
	}
	// The bog's own test hexagons lie where the meadow is.
	if err := previewBog("testdata/bog", true, "", 1); err != nil {
		t.Fatal(err)
	}
	if err := previewMeadow("testdata/meadow", true, "", 1); err == nil {
		t.Error("the meadow lies on the bog")
	}
}

// The grass round a hearth is mown, and only there; the shader is told the
// nearest hearths, and none where there are none.
func TestTendedGrass(t *testing.T) {
	l := worldgen.New(1, 2)
	x, z := l.Grid().Centre(hexgrid.Old.Place(1))
	if !mown(l.Hearths(), int(x), int(z)+12) || mown(l.Hearths(), int(x), int(z)+tendedMown+1) {
		t.Error("the mown grass does not end where it should")
	}
	if mow(meadowLong) != meadowShort || mow(meadowToadstool) != meadowNone || mow(meadowFlowers) != meadowFlowers {
		t.Error("what is left of the cover is wrong")
	}
	if neat(nil) || neat(tufts[0]) || neat(bushes[0]) || !neat(flowers[0]) {
		t.Error("only flowers stand on mown grass")
	}
	if got := tendedNear(l.Hearths(), x, z); got[0] != float32(x) || got[1] != float32(z) || got[2] != 1 {
		t.Errorf("the nearest hearth is %v", got[:3])
	}
	for i, v := range tendedNear(nil, x, z) {
		if v != 0 {
			t.Errorf("number %d is %v with no hearth", i, v)
		}
	}
	// The shader knows the grass of fine detail by the numbers from the
	// first of its four materials to the last: nothing else lies between.
	first, _ := detail.Named("ground.turf")
	last, _ := detail.Named("ground.turf_dry")
	if first == 0 || last != first+3 {
		t.Errorf("the turf's materials are %d to %d", first, last)
	}
}

// Every mote and sunbeam is in the meadow, and a beam stays in its dome.
func TestMeadowThingsAreInTheMeadow(t *testing.T) {
	l := worldgen.New(1, 1).WithMeadow(hexgrid.Hex{Q: 1, R: 3}, hexgrid.Hex{Q: 2, R: 2})
	p := l.Meadow()
	v := newMeadowView(l, p)
	if len(v.motes) < 200 || len(v.beams) < meadowBeams {
		t.Fatalf("%d motes, %d beams", len(v.motes), len(v.beams))
	}
	for i := range v.motes {
		for _, at := range []float64{0, 100, 1234} {
			if x, _, z := moteAt(&v.motes[i], at); !p.In(x, z) || math.IsNaN(x) {
				t.Fatalf("a mote is at %.1f, %.1f", x, z)
			}
		}
	}
	for _, b := range v.beams {
		if !p.In(b.foot[0], b.foot[2]) {
			t.Errorf("a beam falls at %v", b.foot)
		}
	}
}
